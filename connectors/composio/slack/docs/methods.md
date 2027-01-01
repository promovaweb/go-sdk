# Referência de métodos do Slack (Composio) SDK para Go

SDK da Promovaweb para você integrar o Slack pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.APITest`](methods/client.md#clientapitest): Envia uma chamada de verificação para a API do Slack através do Composio e devolve o eco dos parâmetros de teste, sem alterar nada no espaço de trabalho.
  - [`Client.AddCallParticipants`](methods/client.md#clientaddcallparticipants): Registra novos participantes em uma chamada já aberta no Slack, atualizando a lista de quem participa da reunião visível no cartão da chamada.
  - [`Client.AddChannelBookmark`](methods/client.md#clientaddchannelbookmark): Adiciona um link favorito na barra superior de um canal do Slack, ficando visível para todas as pessoas que participam daquele canal público ou privado.
  - [`Client.AddEmoji`](methods/client.md#clientaddemoji): Cadastra um novo emoji personalizado no espaço de trabalho a partir da URL de uma imagem, deixando o símbolo disponível para todos os membros em mensagens e reações.
  - [`Client.AddEmojiAlias`](methods/client.md#clientaddemojialias): Cria um apelido alternativo apontando para um emoji personalizado já existente no espaço de trabalho, visível e utilizável por todos os membros.
  - [`Client.AddEnterpriseUserToWorkspace`](methods/client.md#clientaddenterpriseusertoworkspace): Adiciona um usuário da organização Slack organização corporativa a um espaço de trabalho específico, podendo já incluí-lo em canais ou defini-lo como convidado.
  - [`Client.AddReaction`](methods/client.md#clientaddreaction): Adiciona uma reação de emoji a uma mensagem específica em um canal público, canal privado ou mensagem direta, visível para todos que têm acesso à conversa.
  - [`Client.AddRemoteFile`](methods/client.md#clientaddremotefile): Registra no Slack a referência de um arquivo hospedado em um sistema externo, sem enviar o arquivo em si, deixando-o pronto para busca e compartilhamento em canais ou DMs.
  - [`Client.AddStar`](methods/client.md#clientaddstar): Marca uma mensagem, canal, arquivo ou comentário de arquivo com estrela na conta autenticada, guardando o item na lista pessoal de salvos sem notificar outras pessoas.
  - [`Client.ArchiveConversation`](methods/client.md#clientarchiveconversation): Arquiva um canal público ou privado no Slack, bloqueando novas mensagens e removendo-o da lista ativa, enquanto preserva o histórico para consulta de quem tinha acesso.
  - [`Client.CloseDM`](methods/client.md#clientclosedm): Fecha uma conversa direta individual ou em grupo na barra lateral da conta autenticada, sem apagar o histórico nem fechar a conversa para os demais participantes.
  - [`Client.CompleteExternalFileUpload`](methods/client.md#clientcompleteexternalfileupload): Conclui o envio de um ou mais arquivos previamente reservados e os publica no canal, mensagem direta ou thread informados (ou mantém o arquivo privado se nenhum destino for passado); a publicação não pode ser desfeita automaticamente.
  - [`Client.ConvertChannelToPrivate`](methods/client.md#clientconvertchanneltoprivate): Transforma um canal público em canal privado de forma irreversível; os membros atuais continuam com acesso ao histórico e às mensagens, mas novas entradas passam a exigir convite.
  - [`Client.CreateCanvas`](methods/client.md#clientcreatecanvas): Cria um novo Documento colaborativo independente no Slack com título e conteúdo inicial; se associado a um canal, fica visível aos membros dele, e sem canal nasce restrito à conta criadora até ser compartilhado.
  - [`Client.CreateChannel`](methods/client.md#clientcreatechannel): Cria um novo canal no espaço de trabalho do Slack, público para toda a equipe por padrão ou privado quando configurado, colocando a conta criadora como primeiro membro.
  - [`Client.CreateChannelCanvas`](methods/client.md#clientcreatechannelcanvas): Cria o Documento colaborativo principal vinculado a um canal específico do Slack, ficando disponível na aba de Documento colaborativo para todos os membros daquele canal público ou privado.
  - [`Client.CreateEnterpriseChannel`](methods/client.md#clientcreateenterprisechannel): Cria um canal pela camada administrativa do Slack organização corporativa, podendo vinculá-lo a um espaço de trabalho específico ou disponibilizá-lo para toda a organização, como público ou privado.
  - [`Client.CreateEnterpriseTeam`](methods/client.md#clientcreateenterpriseteam): Cria um novo espaço de trabalho dentro de uma organização Slack organização corporativa, configurando nome, domínio próprio, descrição e política de descoberta pelos colaboradores.
  - [`Client.CreateReminder`](methods/client.md#clientcreatereminder): Agenda um lembrete disparado pelo Slackbot no momento especificado para o usuário autenticado ou para outro membro indicado, visível apenas para o destinatário.
  - [`Client.CreateSlackList`](methods/client.md#clientcreateslacklist): Cria uma nova Slack List estruturada no espaço de trabalho, do zero, em modo de tarefas ou clonando a estrutura de uma lista existente, acessível conforme as permissões configuradas depois.
  - [`Client.CreateSlackListItem`](methods/client.md#clientcreateslacklistitem): Insere um novo item (ou subtarefa ligada a um item existente) em uma Slack List, ficando visível para todas as pessoas e canais que têm acesso àquela lista.
  - [`Client.CreateUserGroup`](methods/client.md#clientcreateusergroup): Cria um grupo de usuários no espaço de trabalho com apelido de menção (como @plantao), permitindo notificar vários membros ao mesmo tempo e associar canais padrão ao grupo.
  - [`Client.CustomizeURLUnfurl`](methods/client.md#clientcustomizeurlunfurl): Substitui ou enriquece o cartão de pré-visualização de links compartilhados em uma mensagem (visível para quem lê a conversa) ou exibe um convite efêmero de autenticação visível só para quem colou o link.
  - [`Client.DeleteCanvas`](methods/client.md#clientdeletecanvas): Exclui permanentemente um Documento colaborativo do Slack, removendo o documento e todo o seu conteúdo para todos os colaboradores que tinham acesso, sem possibilidade de recuperação.
  - [`Client.DeleteChannel`](methods/client.md#clientdeletechannel): Apaga de vez um canal público ou privado do espaço de trabalho, removendo o histórico inteiro para todos os participantes sem possibilidade de recuperação.
  - [`Client.DeleteFile`](methods/client.md#clientdeletefile): Exclui permanentemente um arquivo armazenado no espaço de trabalho; depois da remoção, nenhum membro do Slack consegue mais abrir ou baixar esse anexo.
  - [`Client.DeleteFileComment`](methods/client.md#clientdeletefilecomment): Remove em definitivo um comentário específico publicado em um arquivo do Slack, retirando o texto da visualização de quem acessa o documento.
  - [`Client.DeleteMessage`](methods/client.md#clientdeletemessage): Apaga permanentemente uma mensagem de um canal público, grupo privado ou conversa direta; ela some para todos os participantes da conversa.
  - [`Client.DeleteMultipleSlackListItems`](methods/client.md#clientdeletemultipleslacklistitems): Exclui várias linhas de uma lista do Slack em uma única chamada, removendo definitivamente esses registros para todos que têm acesso à lista.
  - [`Client.DeleteReminder`](methods/client.md#clientdeletereminder): Remove definitivamente um lembrete cadastrado no Slack, impedindo que a notificação seja disparada para o destinatário configurado.
  - [`Client.DeleteScheduledMessage`](methods/client.md#clientdeletescheduledmessage): Cancela definitivamente uma mensagem agendada antes do horário de envio, evitando que ela seja publicada no canal ou na conversa direta.
  - [`Client.DeleteSlackListAccess`](methods/client.md#clientdeleteslacklistaccess): Revoga a permissão de compartilhamento de uma lista do Slack para os usuários ou canais informados, retirando o acesso deles ao conteúdo.
  - [`Client.DeleteSlackListItem`](methods/client.md#clientdeleteslacklistitem): Exclui uma única linha de uma lista do Slack de forma permanente, removendo o registro da visualização de todos os colaboradores com acesso.
  - [`Client.DeleteUserProfilePhoto`](methods/client.md#clientdeleteuserprofilephoto): Remove em definitivo a foto de perfil da conta autenticada no Slack, fazendo o avatar voltar ao padrão para todos no espaço de trabalho.
  - [`Client.DisableUserGroup`](methods/client.md#clientdisableusergroup): Desativa um grupo de usuários no espaço de trabalho, removendo o atalho de menção coletiva até que o grupo seja reativado novamente.
  - [`Client.DownloadFile`](methods/client.md#clientdownloadfile): Aciona a ferramenta de download do Slack pelo Composio e gera um endereço público temporário para obter o arquivo; qualquer pessoa com esse link pode visualizar o conteúdo até a revogação.
  - [`Client.DownloadTo`](methods/client.md#clientdownloadto): Baixa um arquivo do Slack em fluxo contínuo para o destino informado; a operação cria um link público temporário no Slack, exige confirmação explícita dessa exposição e recomenda revogar o compartilhamento público ao terminar.
  - [`Client.EditCanvas`](methods/client.md#clienteditcanvas): Altera o título ou o conteúdo de um documento colaborativo do Slack, atualizando o documento colaborativo para todas as pessoas e canais que têm acesso a ele.
  - [`Client.EnableFilePublicSharing`](methods/client.md#clientenablefilepublicsharing): Ativa o compartilhamento externo de um arquivo do Slack e gera um endereço público acessível por qualquer pessoa fora do espaço de trabalho que receber o link.
  - [`Client.EnableUserGroup`](methods/client.md#clientenableusergroup): Reativa um grupo de usuários que estava desabilitado no espaço de trabalho, devolvendo a possibilidade de mencionar todos os integrantes pelo atalho do grupo.
  - [`Client.EndCall`](methods/client.md#clientendcall): Encerra definitivamente uma chamada registrada no Slack, atualizando o status dela no canal para todos os participantes e registrando a duração informada.
  - [`Client.EndDND`](methods/client.md#clientenddnd): Encerra imediatamente o modo não perturbe da conta autenticada, voltando a liberar alertas e notificações no Slack.
  - [`Client.EndSnooze`](methods/client.md#clientendsnooze): Cancela a pausa temporária de notificações da conta autenticada, restaurando a entrega normal de avisos do Slack no ato.
  - [`Client.FetchConversationHistory`](methods/client.md#clientfetchconversationhistory): Lê uma página do histórico de mensagens de um canal público, canal privado ou conversa direta acessível à conta autenticada, sem modificar nada na conversa.
  - [`Client.FetchItemReactions`](methods/client.md#clientfetchitemreactions): Consulta todas as reações de emoji registradas em uma mensagem, arquivo ou comentário de arquivo acessível no espaço de trabalho, sem alterar nenhum item.
  - [`Client.FetchTeamInfo`](methods/client.md#clientfetchteaminfo): Obtém os dados cadastrais do espaço de trabalho do Slack conectado, como nome, domínio e identificadores da organização, apenas em modo de leitura.
  - [`Client.FetchThreadReplies`](methods/client.md#clientfetchthreadreplies): Recupera uma página com a mensagem principal e todas as respostas de uma thread específica em um canal ou conversa direta acessível, somente para leitura.
  - [`Client.FindChannels`](methods/client.md#clientfindchannels): Busca canais do espaço de trabalho visíveis para a conta autenticada usando um termo de pesquisa, com filtros por tipo, participação e status de arquivamento.
  - [`Client.FindMessages`](methods/client.md#clientfindmessages): Pesquisa mensagens no espaço de trabalho do Slack com suporte a filtros nativos de busca e paginação automática por cursor. A consulta alcança apenas conversas e canais visíveis para a conta conectada e não altera nada no Slack.
  - [`Client.FindUserByEmail`](methods/client.md#clientfinduserbyemail): Localiza um membro do espaço de trabalho do Slack pelo endereço de e-mail exato. A chamada faz apenas leitura do cadastro visível à conta conectada, sem notificar a pessoa nem modificar o perfil.
  - [`Client.FindUsers`](methods/client.md#clientfindusers): Busca membros do espaço de trabalho por e-mail ou termo livre, com filtros opcionais para correspondência exata, bots, contas desativadas, convidados e idioma. Faz somente leitura e respeita o que a conta conectada pode visualizar.
  - [`Client.GetAppPermissionScopes`](methods/client.md#clientgetapppermissionscopes): Consulta os escopos de permissão concedidos ao token conectado do Slack e permite compará-los com uma lista de escopos desejados. Ação marcada como obsoleta na documentação do pacote no Composio; para integrações novas, prefira a verificação de autenticação.
  - [`Client.GetAuditActionTypes`](methods/client.md#clientgetauditactiontypes): Lista os tipos de ação aceitos pela API de registros de auditoria do Slack em ambientes corporativos. Realiza somente leitura do catálogo oficial de eventos.
  - [`Client.GetAuditSchemas`](methods/client.md#clientgetauditschemas): Obtém as definições de esquema que descrevem o formato dos eventos e entidades registrados na auditoria do Slack. Operação exclusivamente de leitura.
  - [`Client.GetBotUser`](methods/client.md#clientgetbotuser): Consulta os detalhes de um usuário bot no espaço de trabalho do Slack, como nome, identificador do aplicativo vinculado e ícones. Apenas lê informações cadastrais do bot.
  - [`Client.GetCallInfo`](methods/client.md#clientgetcallinfo): Recupera os dados de uma chamada registrada no Slack pelo identificador, incluindo título, link de entrada, participantes e estado atual. Faz apenas leitura sem interferir na chamada.
  - [`Client.GetCanvasContent`](methods/client.md#clientgetcanvascontent): Lê o conteúdo de um Documento colaborativo do Slack acessível à conta conectada, permitindo escolher o formato de saída desejado. Apenas lê o documento, sem editar nem mudar quem tem acesso.
  - [`Client.GetCanvasLegacy`](methods/client.md#clientgetcanvaslegacy): Recupera um Documento colaborativo do Slack e seus comentários paginados pela ação anterior do conector, limitado aos documentos que o aplicativo pode abrir. Descontinuada no Composio; prefira a leitura atual de conteúdo de Documento colaborativo em código novo.
  - [`Client.GetChannelPreferences`](methods/client.md#clientgetchannelpreferences): Consulta as preferências administrativas de conversa configuradas para um canal, como regras de publicação e uso de threads visíveis ao administrador autorizado. Não altera nenhuma configuração do canal.
  - [`Client.GetChannelWorkspaceConnections`](methods/client.md#clientgetchannelworkspaceconnections): Lista os espaços de trabalho conectados a um canal compartilhado dentro da organização, com suporte a paginação por cursor. Executa apenas leitura das conexões existentes.
  - [`Client.GetConversationInfo`](methods/client.md#clientgetconversationinfo): Obtém os metadados de um canal público, canal privado, mensagem direta ou conversa em grupo acessível à conta conectada, com opção de incluir idioma e contagem de membros. Não envia mensagens nem modifica a conversa.
  - [`Client.GetFileInfo`](methods/client.md#clientgetfileinfo): Consulta metadados detalhados e comentários paginados de um arquivo hospedado no Slack que a conta conectada tem permissão para ver. Não baixa o conteúdo binário nem altera o compartilhamento do arquivo.
  - [`Client.GetMessagePermalink`](methods/client.md#clientgetmessagepermalink): Obtém o endereço permanente de uma mensagem específica dentro de um canal ou conversa do Slack. O link gerado continua respeitando as regras de visibilidade do canal para quem tentar abri-lo.
  - [`Client.GetReminder`](methods/client.md#clientgetreminder): Consulta os detalhes de um lembrete existente no Slack pelo identificador, incluindo texto, horário programado, autor e estado de conclusão. Apenas lê o registro sem alterá-lo.
  - [`Client.GetRemoteFile`](methods/client.md#clientgetremotefile): Recupera os metadados de um arquivo remoto cadastrado no Slack usando o identificador interno do Slack ou o identificador externo definido na criação. Somente leitura, sem alterar os canais onde o arquivo aparece.
  - [`Client.GetSCIMConfig`](methods/client.md#clientgetscimconfig): Consulta a configuração do provedor SCIM exposta pela organização no Slack, detalhando recursos de provisionamento e métodos de autenticação suportados. Não modifica contas nem grupos.
  - [`Client.GetSearchCapabilities`](methods/client.md#clientgetsearchcapabilities): Verifica quais recursos de busca de assistente estão disponíveis para o espaço de trabalho e para o token conectado. Realiza apenas uma checagem de capacidade sem executar pesquisas.
  - [`Client.GetSlackListItem`](methods/client.md#clientgetslacklistitem): Busca uma linha específica de uma lista do Slack acessível à conta conectada, podendo informar se o usuário autenticado acompanha atualizações daquele item. Faz somente leitura sem alterar campos da lista.
  - [`Client.GetTeamProfile`](methods/client.md#clientgetteamprofile): Obtém a definição dos campos personalizados de perfil configurados no espaço de trabalho do Slack, com filtro opcional de visibilidade. Apenas consulta o esquema de perfil da equipe.
  - [`Client.GetUnreadMessagesFromUser`](methods/client.md#clientgetunreadmessagesfromuser): Lê as mensagens diretas ainda não lidas enviadas por um usuário específico para a conta conectada, respeitando o limite opcional informado. Acessa apenas a conversa privada com essa pessoa e não envia respostas.
  - [`Client.GetUserDNDStatus`](methods/client.md#clientgetuserdndstatus): Consulta o estado de Não Perturbe do usuário autenticado ou de outro membro do espaço de trabalho, incluindo janela ativa e pausa temporária de notificações. Somente leitura, sem modificar preferências de aviso.
  - [`Client.GetUserIdentity`](methods/client.md#clientgetuseridentity): Obtém os dados básicos de identidade do usuário dono do token conectado no Slack, como nome, e-mail, foto e espaço de trabalho. Operação exclusivamente de leitura.
  - [`Client.GetUserInfo`](methods/client.md#clientgetuserinfo): Consulta os dados cadastrais completos de uma conta do Slack, incluindo nome, fuso horário, situação de administrador e, se pedido, o idioma configurado.
  - [`Client.GetUserPresence`](methods/client.md#clientgetuserpresence): Verifica se um usuário do espaço de trabalho está ativo ou ausente no Slack no momento da chamada, além de indicar se a presença foi definida manualmente.
  - [`Client.GetUserProfile`](methods/client.md#clientgetuserprofile): Obtém as informações de perfil de um usuário, como nome de exibição, cargo, foto, status atual e campos personalizados do espaço de trabalho; sem informar um usuário, lê o perfil da própria conta conectada.
  - [`Client.GetUsersDNDStatus`](methods/client.md#clientgetusersdndstatus): Consulta em lote a situação do modo Não Perturbe para uma lista de usuários do espaço de trabalho, informando se cada pessoa está com notificações pausadas e até quando.
  - [`Client.GetWorkspaceSettings`](methods/client.md#clientgetworkspacesettings): Lê as configurações administrativas de um espaço de trabalho do Slack, incluindo políticas de acesso, preferências da equipe e restrições aplicadas ao ambiente.
  - [`Client.InviteUserToWorkspace`](methods/client.md#clientinviteusertoworkspace): Envia um convite por e-mail para uma pessoa ingressar no espaço de trabalho do Slack já associada aos canais escolhidos, podendo configurar acesso de convidado e prazo de expiração. O envio do convite não pode ser desfeito por esta chamada.
  - [`Client.InviteUsersToChannel`](methods/client.md#clientinviteuserstochannel): Adiciona um ou mais usuários a um canal público ou privado existente no Slack. Quem é convidado passa a ler o histórico e participar do canal, e os membros atuais veem o aviso de entrada na conversa.
  - [`Client.InviteUsersToEnterpriseChannel`](methods/client.md#clientinviteuserstoenterprisechannel): Inclui usuários em um canal público ou privado usando a operação administrativa de convite para canais em organização corporativa. Os convidados ganham acesso imediato às mensagens e os participantes atuais recebem o registro de entrada.
  - [`Client.JoinConversation`](methods/client.md#clientjoinconversation): Faz a conta conectada ingressar em um canal existente do Slack. A conta passa a visualizar o histórico e enviar mensagens no local, e o Slack registra a entrada de forma visível para os participantes da conversa.
  - [`Client.LeaveConversation`](methods/client.md#clientleaveconversation): Remove a conta conectada de uma conversa do Slack. A partir da saída, a conta deixa de receber novas mensagens daquele canal e os demais integrantes veem o aviso de saída no histórico.
  - [`Client.LeaveConversationLegacy`](methods/client.md#clientleaveconversationlegacy): Retira a conta conectada de um canal ou conversa por meio da ação legada correspondente. Encerra a participação da conta e exibe o registro de saída aos participantes; em código novo, prefira o método principal de saída de conversa.
  - [`Client.ListAdminAppRequests`](methods/client.md#clientlistadminapprequests): Lista as solicitações pendentes de instalação de aplicativos em um espaço de trabalho ou organização organização corporativa, com suporte a paginação por cursor e filtro por aplicativos certificados.
  - [`Client.ListAdminEmojis`](methods/client.md#clientlistadminemojis): Retorna a lista administrativa paginada de emojis personalizados cadastrados na organização, incluindo metadados úteis para auditoria e gestão do catálogo.
  - [`Client.ListAllChannels`](methods/client.md#clientlistallchannels): Lista os canais do espaço de trabalho visíveis à conta conectada, permitindo filtrar por tipo de conversa, ocultar canais arquivados e avançar página a página por cursor.
  - [`Client.ListAllUsers`](methods/client.md#clientlistallusers): Percorre a lista de usuários cadastrados no espaço de trabalho do Slack, incluindo contas ativas, desativadas e bots, com paginação por cursor e opção de trazer o idioma de cada pessoa.
  - [`Client.ListApprovedAdminApps`](methods/client.md#clientlistapprovedadminapps): Lista os aplicativos já aprovados pelos administradores em um espaço de trabalho ou organização organização corporativa, com opção de restringir a aplicativos certificados e paginar os resultados.
  - [`Client.ListApprovedInviteRequests`](methods/client.md#clientlistapprovedinviterequests): Retorna os pedidos de convite para o espaço de trabalho que já foram aprovados pela administração, com suporte a paginação por cursor.
  - [`Client.ListAuthTeams`](methods/client.md#clientlistauthteams): Lista os espaços de trabalho do Slack aos quais o token conectado tem autorização de acesso, com opção de incluir os endereços dos ícones de cada equipe.
  - [`Client.ListAvailableWorkspaces`](methods/client.md#clientlistavailableworkspaces): Identifica os espaços de trabalho do organização corporativa em que o usuário informado participa e nos quais o bot conectado também está autorizado a atuar.
  - [`Client.ListCanvasesLegacy`](methods/client.md#clientlistcanvaseslegacy): Lista documentos colaborativos do Slack filtrando por usuário, canal, espaço de trabalho ou intervalo de criação. Esta ação está marcada como obsoleta na documentação do catálogo do Slack no Composio; prefira a ação substituta atual sempre que disponível.
  - [`Client.ListChannelBookmarks`](methods/client.md#clientlistchannelbookmarks): Consulta os favoritos fixados na barra superior de um canal do Slack, trazendo títulos, links e pastas visíveis aos participantes daquele canal.
  - [`Client.ListChannelIDPGroups`](methods/client.md#clientlistchannelidpgroups): Lista os grupos do provedor de identidade corporativo vinculados a um canal específico do Slack para controle automático de membros.
  - [`Client.ListConversationMembers`](methods/client.md#clientlistconversationmembers): Obtém a relação paginada dos códigos de usuários que participam de um canal público, canal privado ou mensagem direta em grupo no Slack.
  - [`Client.ListConversations`](methods/client.md#clientlistconversations): Lista as conversas de um usuário específico ou da própria conta conectada, abrangendo canais públicos, privados e mensagens diretas conforme o filtro de tipos escolhido.
  - [`Client.ListCustomEmojis`](methods/client.md#clientlistcustomemojis): Lista todos os emojis personalizados cadastrados no espaço de trabalho do Slack e, se solicitado, traz também as categorias de emojis padrão. É uma leitura que não altera nada nem notifica membros.
  - [`Client.ListDeniedInviteRequests`](methods/client.md#clientlistdeniedinviterequests): Consulta os pedidos de convite ao espaço de trabalho que foram recusados pela administração, com suporte a paginação por cursor. Somente leitura, visível apenas para quem tem permissão administrativa.
  - [`Client.ListEnterpriseTeams`](methods/client.md#clientlistenterpriseteams): Lista os espaços de trabalho vinculados a uma organização Slack organização corporativa, com paginação por cursor e limite por página. Consulta somente leitura, sem efeito nos espaços de trabalho.
  - [`Client.ListFiles`](methods/client.md#clientlistfiles): Lista arquivos compartilhados no Slack que a conta conectada tem permissão para ver, filtrando por canal, autor, tipo de arquivo e intervalo de datas. Não modifica nem baixa os arquivos.
  - [`Client.ListPendingInviteRequests`](methods/client.md#clientlistpendinginviterequests): Recupera os pedidos de convite ao espaço de trabalho que ainda aguardam aprovação administrativa, com paginação por cursor. Apenas consulta a fila atual sem aprovar nem recusar solicitações.
  - [`Client.ListPinnedItems`](methods/client.md#clientlistpinneditems): Lista todas as mensagens e arquivos fixados em um canal específico do Slack, refletindo exatamente os itens fixados visíveis aos participantes daquele canal. Somente leitura.
  - [`Client.ListReminders`](methods/client.md#clientlistreminders): Retorna os lembretes criados pelo usuário autenticado ou destinados a ele no espaço de trabalho conectado. É uma consulta privada que lê apenas os lembretes acessíveis à conta autenticada.
  - [`Client.ListRemoteFiles`](methods/client.md#clientlistremotefiles): Lista arquivos remotos cadastrados no Slack que a conta conectada pode visualizar, com filtros opcionais por canal e intervalo de criação. Somente leitura, sem alterar nem remover registros.
  - [`Client.ListRestrictedAdminApps`](methods/client.md#clientlistrestrictedadminapps): Lista os aplicativos marcados como restritos pela administração em um espaço de trabalho ou organização organização corporativa, permitindo filtrar apenas aplicativos certificados. Somente leitura.
  - [`Client.ListScheduledMessages`](methods/client.md#clientlistscheduledmessages): Consulta mensagens que ainda estão na fila de envio agendado da conta conectada, podendo filtrar por canal e janela de horário. Nenhum participante do canal é notificado e nada é enviado.
  - [`Client.ListSlackListItems`](methods/client.md#clientlistslacklistitems): Lê as linhas de uma Slack List informada, trazendo itens ativos por padrão ou itens arquivados quando solicitado, respeitando a visibilidade da conta conectada. Operação somente leitura.
  - [`Client.ListStarredItems`](methods/client.md#clientliststarreditems): Lista mensagens, arquivos e canais marcados com estrela pela conta autenticada no Slack. É uma leitura particular que não altera os favoritos nem aparece para outros usuários.
  - [`Client.ListUnreadChannelMessages`](methods/client.md#clientlistunreadchannelmessages): Busca as mensagens ainda não lidas pela conta conectada em um canal específico, com opção de incluir metadados completos. Apenas lê o histórico recente sem marcar as mensagens como lidas.
  - [`Client.ListUserGroupMembers`](methods/client.md#clientlistusergroupmembers): Retorna os identificadores de todos os usuários que fazem parte de um grupo de usuários do Slack, com opção de consultar também grupos desativados. Operação somente leitura.
  - [`Client.ListUserGroups`](methods/client.md#clientlistusergroups): Lista os grupos de usuários cadastrados no espaço de trabalho, podendo trazer a contagem de membros, os identificadores de cada integrante e grupos desativados. Não altera nenhum grupo.
  - [`Client.ListUserReactions`](methods/client.md#clientlistuserreactions): Lista os itens aos quais um usuário específico reagiu com emoji no Slack, respeitando os canais que a conta conectada pode enxergar. Leitura pura, sem alterar reações existentes.
  - [`Client.ListWorkspaceAdmins`](methods/client.md#clientlistworkspaceadmins): Lista os administradores de um espaço de trabalho específico do Slack, com suporte a paginação por cursor. Consulta administrativa somente leitura.
  - [`Client.ListWorkspaceOwners`](methods/client.md#clientlistworkspaceowners): Lista os proprietários de um espaço de trabalho do Slack, com paginação por cursor e limite configurável. Apenas consulta os papéis atuais sem alterar permissões.
  - [`Client.ListWorkspaceUsers`](methods/client.md#clientlistworkspaceusers): Lista usuários de um espaço de trabalho pela interface administrativa do Slack, com filtros opcionais para contas ativas, convidados e espaços de trabalho de contas desativadas. Operação somente leitura.
  - [`Client.LookupCanvasSections`](methods/client.md#clientlookupcanvassections): Localiza seções dentro de um documento colaborativo do Slack que correspondem a critérios de busca em JSON, retornando seus identificadores para leitura ou edição posterior. Não altera o conteúdo do documento colaborativo.
  - [`Client.OpenDM`](methods/client.md#clientopendm): Abre ou retoma uma conversa direta individual ou em grupo entre a conta conectada e os usuários indicados, criando o canal privado visível apenas aos participantes caso ainda não exista (a menos que a criação seja bloqueada). Esta ação de escrita nunca é repetida automaticamente.
  - [`Client.PinItem`](methods/client.md#clientpinitem): Fixa uma mensagem existente na lista de itens fixados do canal indicado, deixando o destaque visível para todos os membros com acesso ao canal e registrando a ação no histórico. Por ser uma operação de escrita, não há repetição automática em caso de falha.
  - [`Client.RTMConnect`](methods/client.md#clientrtmconnect): Inicia uma sessão da API de mensagens em tempo real do Slack e devolve o endereço de WebSocket junto com dados básicos do espaço de trabalho e da conta conectada, sem enviar mensagens nem alterar canais.
  - [`Client.RTMStartLegacy`](methods/client.md#clientrtmstartlegacy): Inicia uma sessão legada de mensagens em tempo real do Slack retornando o endereço de WebSocket e o estado inicial completo do espaço de trabalho. Marcado como descontinuado na documentação do pacote; prefira a conexão em tempo real mais enxuta para novas integrações.
  - [`Client.ReadAuditLogs`](methods/client.md#clientreadauditlogs): Consulta o registro de auditoria da organização no Slack, visível apenas para administradores com permissão de auditoria, permitindo filtrar eventos por autor, tipo de ação, recurso afetado e intervalo de datas.
  - [`Client.ReadThread`](methods/client.md#clientreadthread): Percorre todas as páginas de uma conversa em tópico no Slack e devolve as mensagens visíveis à conta conectada naquele canal ou mensagem direta, já ordenadas da mais antiga para a mais recente.
  - [`Client.RemoveCallParticipants`](methods/client.md#clientremovecallparticipants): Retira participantes registrados de uma chamada externa criada no Slack, atualizando a lista de presença exibida no cartão da chamada dentro dos canais onde ela foi compartilhada.
  - [`Client.RemoveEmoji`](methods/client.md#clientremoveemoji): Exclui permanentemente um emoji personalizado do espaço de trabalho, removendo-o do seletor de todos os membros; a exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de leitura.
  - [`Client.RemoveReaction`](methods/client.md#clientremovereaction): Retira uma reação de emoji adicionada pela conta autenticada em uma mensagem, arquivo ou comentário, atualizando a contagem visível para quem acessa a conversa.
  - [`Client.RemoveRemoteFile`](methods/client.md#clientremoveremotefile): Apaga de forma definitiva o registro de um arquivo remoto no Slack, fazendo com que ele deixe de aparecer nos canais e buscas para todos os usuários; o arquivo original no provedor externo permanece intacto.
  - [`Client.RemoveStar`](methods/client.md#clientremovestar): Desmarca a estrela pessoal de uma mensagem, canal, arquivo ou comentário na conta conectada, afetando apenas a lista de itens salvos desse usuário.
  - [`Client.RemoveUserFromConversation`](methods/client.md#clientremoveuserfromconversation): Retira um usuário de um canal público ou privado, revogando o acesso dele às novas mensagens da conversa e registrando a saída no histórico visível aos membros do canal.
  - [`Client.RemoveUserFromWorkspace`](methods/client.md#clientremoveuserfromworkspace): Remove definitivamente a conta de um usuário do espaço de trabalho informado, encerrando o acesso dele a todos os canais, mensagens e arquivos daquele espaço de trabalho; a ação é irreversível por esta chamada.
  - [`Client.RenameConversation`](methods/client.md#clientrenameconversation): Altera o nome de um canal público ou privado no Slack, atualizando o título exibido na barra lateral para todos os membros e publicando um aviso de renomeação na linha do tempo do canal.
  - [`Client.RenameEmoji`](methods/client.md#clientrenameemoji): Troca o código de um emoji personalizado existente no espaço de trabalho para um novo nome, passando a valer para todos os membros em novas mensagens e reações.
  - [`Client.ReplyThread`](methods/client.md#clientreplythread): Publica uma resposta em Markdown dentro de um tópico existente em um canal, grupo privado ou mensagem direta; todos os participantes do tópico veem a resposta e, se a divulgação ao canal estiver ativa, ela também aparece no fluxo principal.
  - [`Client.ReserveFileUpload`](methods/client.md#clientreservefileupload): Reserva um endereço temporário de envio e um identificador de arquivo no Slack para receber o conteúdo binário em etapas; o arquivo só fica visível em algum canal após concluir o envio e o compartilhamento.
  - [`Client.ResetUserSessions`](methods/client.md#clientresetusersessions): Encerra imediatamente as sessões ativas de um usuário no Slack (web, celular ou ambas), obrigando uma nova autenticação na próxima abertura; o desligamento das sessões ocorre na hora e não pode ser revertido.
  - [`Client.RestrictAppInstallation`](methods/client.md#clientrestrictappinstallation): Impede a instalação ou recusa a solicitação de um aplicativo no espaço de trabalho ou na organização organização corporativa, evitando que membros instalem o aplicativo sem aprovação administrativa.
  - [`Client.RevokeFilePublicSharing`](methods/client.md#clientrevokefilepublicsharing): Desativa o link público externo de um arquivo no Slack, cortando o acesso anônimo fora do espaço de trabalho enquanto mantém o arquivo acessível normalmente para quem já tem permissão interna.
  - [`Client.ScheduleMessage`](methods/client.md#clientschedulemessage): Agenda uma mensagem no Slack para entrega futura em canal, grupo privado ou mensagem direta usando os parâmetros diretos da ferramenta; ela fica oculta na fila do remetente até o horário marcado, quando passa a ser vista pelos membros do destino.
  - [`Client.SchedulePost`](methods/client.md#clientschedulepost): Agenda uma mensagem em Markdown para envio futuro em até 120 dias, validando o horário em UTC e recusando menções em massa por padrão; a mensagem só fica visível aos membros do canal ou conversa direta no instante agendado.
  - [`Client.SearchAll`](methods/client.md#clientsearchall): Pesquisa simultaneamente mensagens e arquivos do espaço de trabalho que a conta conectada tem permissão para visualizar, aceitando modificadores de busca do Slack e ordenação por relevância ou data.
  - [`Client.SearchContext`](methods/client.md#clientsearchcontext): Executa busca contextual em tempo real por palavras-chave ou linguagem natural sobre mensagens, arquivos, canais e usuários acessíveis à conta conectada, podendo incluir mensagens vizinhas para preservar o contexto.
  - [`Client.SearchEnterpriseChannels`](methods/client.md#clientsearchenterprisechannels): Busca canais administrativos em toda a organização organização corporativa com filtros por nome, espaços de trabalho, organizações conectadas e tipo de canal, respeitando o escopo administrativo da conta conectada.
  - [`Client.SearchFiles`](methods/client.md#clientsearchfiles): Pesquisa arquivos compartilhados no espaço de trabalho que estão acessíveis à conta conectada, filtrando por termos e modificadores de busca do Slack com paginação e ordenação configuráveis.
  - [`Client.SearchMessages`](methods/client.md#clientsearchmessages): Pesquisa mensagens nos canais e conversas visíveis à conta conectada, com suporte a filtros do Slack por canal, autor ou período e controle de paginação manual ou automática.
  - [`Client.SendEphemeralMessage`](methods/client.md#clientsendephemeralmessage): Envia uma mensagem temporária em um canal ou tópico que aparece apenas para o usuário informado, sem ser exibida aos demais membros nem salva no histórico permanente do Slack.
  - [`Client.SendMeMessage`](methods/client.md#clientsendmemessage): Publica uma mensagem em terceira pessoa, no estilo de ação do usuário, dentro de um canal público, grupo privado ou conversa direta. Todos os participantes do destino enxergam a ação no histórico na hora, e o envio não pode ser revertido nem reenviado automaticamente.
  - [`Client.SendMessage`](methods/client.md#clientsendmessage): Envia uma mensagem formatada em Markdown ou em blocos interativos para um canal público, canal privado ou conversa direta, com opção de responder em uma thread e replicar a resposta no fluxo principal. Todo integrante da conversa vê o conteúdo imediatamente, sem desfazimento nem retentativa automática.
  - [`Client.SendMessageLegacy`](methods/client.md#clientsendmessagelegacy): Publica uma mensagem em canal público, privado ou conversa direta pela rota antiga de envio, que ainda aceita anexos secundários legados e ajustes manuais de interpretação de texto. Quem faz parte do destino visualiza o texto imediatamente; o recurso está marcado como descontinuado e deve ser substituído pelo método atual de envio em códigos novos.
  - [`Client.SetAdminUser`](methods/client.md#clientsetadminuser): Promove um membro comum a administrador de um espaço de trabalho dentro de uma organização organização corporativa. A conta indicada recebe privilégios administrativos sobre canais, usuários e ajustes daquele espaço de trabalho, em uma alteração que não é desfeita de forma automática.
  - [`Client.SetCanvasAccess`](methods/client.md#clientsetcanvasaccess): Define o nível de permissão de acesso em um documento colaborativo do Slack para até vinte usuários e até vinte canais de uma vez. As pessoas e os integrantes dos canais incluídos passam a visualizar ou editar o documento conforme o nível escolhido.
  - [`Client.SetChannelWorkspaces`](methods/client.md#clientsetchannelworkspaces): Configura em quais espaços de trabalho de uma organização organização corporativa um canal fica compartilhado, podendo também convertê-lo em canal aberto a toda a organização. Membros dos espaços de trabalho adicionados passam a ver e acessar o canal, enquanto os removidos deixam de visualizá-lo.
  - [`Client.SetConversationPrefs`](methods/client.md#clientsetconversationprefs): Grava as preferências administrativas de um canal no organização corporativa, como regras de quem pode publicar mensagens ou responder em threads, a partir de um objeto JSON serializado. As novas regras passam a valer na hora para todos os membros do canal.
  - [`Client.SetConversationPurpose`](methods/client.md#clientsetconversationpurpose): Substitui o texto de propósito exibido nos detalhes de um canal público, privado ou conversa em grupo. Todos os participantes passam a ver a nova descrição ao consultar as informações da conversa, e o Slack registra a alteração no histórico.
  - [`Client.SetConversationTopic`](methods/client.md#clientsetconversationtopic): Atualiza o tópico exibido no cabeçalho de um canal público, privado ou conversa direta. O novo texto aparece imediatamente no topo da janela para todos os integrantes da conversa e deixa um registro da mudança no histórico.
  - [`Client.SetDNDDuration`](methods/client.md#clientsetdndduration): Ativa o modo Não Perturbe da conta autenticada pelo total de minutos especificado a partir de agora. As notificações ficam pausadas durante esse período e o ícone de silêncio fica visível para os demais membros do espaço de trabalho.
  - [`Client.SetDefaultChannels`](methods/client.md#clientsetdefaultchannels): Redefine a lista de canais padrão nos quais novos membros são inseridos automaticamente ao entrar em um espaço de trabalho do organização corporativa. A configuração passa a valer imediatamente para todo novo usuário adicionado àquele espaço de trabalho.
  - [`Client.SetProfilePhoto`](methods/client.md#clientsetprofilephoto): Substitui a foto de perfil da conta autenticada no Slack a partir da referência de imagem enviada, permitindo definir um recorte quadrado com coordenadas e dimensão. A nova foto fica visível imediatamente para todos os colegas do espaço de trabalho.
  - [`Client.SetReadCursor`](methods/client.md#clientsetreadcursor): Move o cursor de leitura da conta autenticada em um canal público, privado ou conversa direta até o instante da mensagem informada. Mensagens anteriores deixam de aparecer como não lidas para esse usuário, sem alterar o estado de leitura dos demais participantes.
  - [`Client.SetSlackListAccess`](methods/client.md#clientsetslacklistaccess): Define o nível de compartilhamento de uma lista do Slack para usuários e canais específicos. As contas indicadas e os membros dos canais informados passam a consultar ou editar os itens da lista segundo a permissão atribuída.
  - [`Client.SetStatusLegacy`](methods/client.md#clientsetstatuslegacy): Atualiza campos do perfil de um usuário, incluindo texto e emoji de status, pela rota legada de edição de perfil. As alterações ficam visíveis imediatamente no perfil visto pelos colegas do espaço de trabalho; em novas implementações, prefira o método atual de atualização de perfil de usuário.
  - [`Client.SetUserActiveLegacy`](methods/client.md#clientsetuseractivelegacy): Marca a conta autenticada como ativa no Slack, atualizando o indicador de disponibilidade exibido para todo o espaço de trabalho. Esta operação está descontinuada na documentação do Composio e deve ser trocada pelo método atual de definição de presença.
  - [`Client.SetUserPresence`](methods/client.md#clientsetuserpresence): Define manualmente o estado de presença do usuário autenticado, alternando entre modo automático e ausente. A mudança reflete na hora no indicador de disponibilidade visto por todos os integrantes do espaço de trabalho.
  - [`Client.SetUserPresenceLegacy`](methods/client.md#clientsetuserpresencelegacy): Altera manualmente a presença do usuário autenticado por meio da ferramenta legada de presença do Slack, atualizando o sinal de disponibilidade exibido ao espaço de trabalho. Em código novo, prefira o método principal de definição de presença.
  - [`Client.SetUserProfile`](methods/client.md#clientsetuserprofile): Grava alterações em um ou mais campos do perfil de um usuário, atualizando por padrão a conta autenticada ou outro membro quando houver permissão administrativa. Os novos dados, como cargo, status ou campos personalizados, passam a aparecer no diretório para todo o espaço de trabalho.
  - [`Client.SetWorkspaceDescription`](methods/client.md#clientsetworkspacedescription): Substitui a descrição institucional de um espaço de trabalho em uma organização organização corporativa. O texto gravado passa a ser exibido a todos os membros e administradores nas telas de informação e diretório de espaços de trabalho.
  - [`Client.SetWorkspaceIcon`](methods/client.md#clientsetworkspaceicon): Troca o ícone de um espaço de trabalho do organização corporativa usando uma imagem hospedada em endereço acessível publicamente. O novo ícone substitui o anterior na barra lateral e nos cabeçalhos exibidos a todos os membros do espaço de trabalho.
  - [`Client.SetWorkspaceName`](methods/client.md#clientsetworkspacename): Renomeia um espaço de trabalho dentro de uma organização organização corporativa. O novo nome passa a aparecer na barra lateral, nos convites e nas configurações visíveis para todos os integrantes.
  - [`Client.SetWorkspaceOwner`](methods/client.md#clientsetworkspaceowner): Promove um usuário ao papel de proprietário de um espaço de trabalho no organização corporativa. A conta indicada passa a ter controle total sobre segurança, integrações, cobrança e administradores daquele espaço de trabalho, e a ação não pode ser desfeita automaticamente.
  - [`Client.ShareRemoteFile`](methods/client.md#clientshareremotefile): Compartilha um arquivo remoto previamente registrado no Slack nos canais informados em lista separada por vírgulas, usando o identificador do arquivo no Slack ou o identificador externo da aplicação. Todos os membros desses canais passam a enxergar o cartão e o link do arquivo, sem desfazimento nem retentativa automática.
  - [`Client.StartCall`](methods/client.md#clientstartcall): Registra o início de uma chamada externa no Slack com link de entrada e identificador único do provedor.
  - [`Client.TestAuth`](methods/client.md#clienttestauth): Verifica se as credenciais da conta conectada do Slack continuam válidas e prontas para uso.
  - [`Client.UnarchiveChannel`](methods/client.md#clientunarchivechannel): Reativa um canal arquivado no Slack para que volte a receber mensagens e interações.
  - [`Client.UnpinItem`](methods/client.md#clientunpinitem): Remove a fixação de uma mensagem destacada em um canal público, privado ou conversa direta.
  - [`Client.UpdateCallInfo`](methods/client.md#clientupdatecallinfo): Altera o título ou os links de acesso de uma chamada externa já cadastrada no Slack.
  - [`Client.UpdateMessage`](methods/client.md#clientupdatemessage): Substitui o texto, os blocos ou os anexos de uma mensagem já enviada em um canal ou conversa.
  - [`Client.UpdateRemoteFile`](methods/client.md#clientupdateremotefile): Atualiza os metadados de um arquivo remoto registrado no Slack, como título, endereço externo e texto indexável.
  - [`Client.UpdateSlackList`](methods/client.md#clientupdateslacklist): Modifica o nome, a descrição ou o modo de lista de tarefas de uma lista nativa do Slack.
  - [`Client.UpdateSlackListItem`](methods/client.md#clientupdateslacklistitem): Grava novos valores em células de um ou mais itens pertencentes a uma lista do Slack.
  - [`Client.UpdateUserGroup`](methods/client.md#clientupdateusergroup): Altera nome, identificador de menção, descrição e canais padrão de um grupo de usuários no Slack.
  - [`Client.UpdateUserGroupMembers`](methods/client.md#clientupdateusergroupmembers): Substitui por completo a lista de integrantes de um grupo de usuários do Slack.
  - [`Client.UploadFile`](methods/client.md#clientuploadfile): Envia ou cria um arquivo diretamente no Slack, podendo compartilhá-lo em um canal ou thread específica.
  - [`Client.UploadStream`](methods/client.md#clientuploadstream): Transfere um arquivo em fluxo contínuo usando a reserva de endereço temporário do Slack e conclui o compartilhamento nos canais informados.
  - [`Client.Version`](methods/client.md#clientversion): Informa a versão do conjunto de ferramentas do Slack atualmente fixada nesta instância do cliente.
  - [`Client.WhoAmI`](methods/client.md#clientwhoami): Consulta os dados de identidade da conta do Slack associada à conexão atual no Composio.
  - [`Client.WriteMessage`](methods/client.md#clientwritemessage): Publica uma mensagem formatada em Markdown em um canal, grupo privado ou conversa direta, abrindo a conversa automaticamente quando recebe destinatários individuais.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do Slack enviado em todas as operações do cliente.
  - [`WithUserID`](#withuserid): Define o identificador padrão do usuário final no Composio associado às execuções do cliente.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do conjunto de ferramentas do Slack usada nas chamadas do cliente.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Cria um cliente tipado do Slack apoiado em uma conexão existente do Composio.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa a conexão do Composio e o cliente do Slack lendo as variáveis de ambiente configuradas.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do Slack enviado em todas as operações do cliente.

**Quando usar:** Necessário ao operar em um ambiente com múltiplas conexões de workspace no Composio para fixar qual conta cada instância do cliente deve usar.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada no Composio correspondente ao workspace do Slack. |

**Retorno:** `Option`. Uma opção de configuração validada na criação do cliente, que rejeita valores vazios.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
sc, err := slack.NewClient(base, slack.WithConnectedAccountID("ca_exemplo_123"))
if err != nil {
	return err
}
fmt.Println(sc.Version())
```

### WithUserID

Define o identificador padrão do usuário final no Composio associado às execuções do cliente.

**Quando usar:** Indicado em aplicações multiusuário onde o Composio resolve a conta conectada do Slack a partir do identificador de cada usuário.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador único do usuário final cadastrado no Composio. |

**Retorno:** `Option`. Uma opção de configuração que aplica o identificador no cliente e falha se o texto estiver em branco.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
sc, err := slack.NewClient(base, slack.WithUserID("user_exemplo_456"))
if err != nil {
	return err
}
fmt.Println(sc.Version())
```

### WithVersion

Substitui a versão padrão fixada do conjunto de ferramentas do Slack usada nas chamadas do cliente.

**Quando usar:** Útil para testar uma versão mais recente do conjunto de ferramentas do Composio ou manter compatibilidade com uma revisão específica.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Identificador da versão do conjunto de ferramentas do Slack no Composio. |

**Retorno:** `Option`. Uma opção de configuração que sobrescreve a versão ativa do cliente e rejeita valores vazios.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
sc, err := slack.NewClient(base, slack.WithVersion("20261211_01"))
if err != nil {
	return err
}
fmt.Println(sc.Version())
```

## Funções auxiliares

### NewClient

Cria um cliente tipado do Slack apoiado em uma conexão existente do Composio.

**Quando usar:** Recomendado quando a aplicação já inicializou um cliente base do Composio e deseja reutilizá-lo com opções explícitas de conta conectada, usuário ou versão.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Conexão base do Composio já autenticada que transportará todas as chamadas. |
| `opts` | `...Option` | Não | Lista opcional de configurações para definir conta conectada padrão, usuário final ou versão das ferramentas. |

**Retorno:** `(*Client, error)`. A instância configurada do cliente do Slack ou um erro caso a conexão base seja nula ou alguma opção seja inválida.

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
sc, err := slack.NewClient(
	base,
	slack.WithConnectedAccountID("ca_exemplo_123"),
	slack.WithUserID("user_exemplo_456"),
)
if err != nil {
	return err
}
fmt.Println(sc.Version())
```

### NewClientFromEnv

Inicializa a conexão do Composio e o cliente do Slack lendo as variáveis de ambiente configuradas.

**Quando usar:** A forma mais rápida de subir o cliente em servidores, workers ou ferramentas de linha de comando configurados por ambiente, permitindo sobrescrever padrões via opções.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções opcionais passadas no código que têm prioridade sobre os valores lidos das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. O cliente do Slack pronto para uso ou um erro se faltarem credenciais obrigatórias no ambiente ou se alguma opção informada for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: O Slack recusou a operação (como canal não encontrado, escopo ausente ou permissão insuficiente). Inspecione o ProviderError para ver o código devolvido pelo Slack antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Slack não está autorizada. Revise a chave configurada e reconecte a conta do workspace no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Slack ou do Composio atingido. Aguarde o tempo indicado em RetryAfter antes de repetir a chamada.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou o recurso no Slack antes de reenviar para evitar mensagens duplicadas.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo definido no contexto. Aumente o timeout ou verifique a conectividade antes de repetir (em envios, confira primeiro se a mensagem já apareceu no Slack).

**Exemplo:**

```go
sc, err := slack.NewClientFromEnv(
	slack.WithConnectedAccountID("ca_exemplo_123"),
)
if err != nil {
	return err
}
fmt.Println(sc.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultDownloadIdleTimeout` | `-` | Tempo limite padrão de 30 segundos de inatividade aplicado ao conectar, aguardar cabeçalhos e ler bytes durante o download de arquivos. |
| `DefaultVersion` | `"20261211_01"` | Versão fixada do toolkit Slack no Composio usada por padrão ao criar um cliente sem informar outra versão. |
| `SlugAPITest` | `"SLACK_API_TEST"` | Identificador da ferramenta no Composio usada para testar a conectividade com a API do Slack. |
| `SlugAddCallParticipants` | `"SLACK_ADD_CALL_PARTICIPANTS"` | Identificador da ferramenta no Composio usada para adicionar participantes a uma chamada do Slack. |
| `SlugAddChannelBookmark` | `"SLACK_ADD_CHANNEL_BOOKMARK"` | Identificador da ferramenta no Composio usada para criar um marcador na barra superior de um canal. |
| `SlugAddEmoji` | `"SLACK_ADD_EMOJI"` | Identificador da ferramenta no Composio usada para cadastrar um novo emoji personalizado no workspace. |
| `SlugAddEmojiAlias` | `"SLACK_ADD_EMOJI_ALIAS"` | Identificador da ferramenta no Composio usada para criar um apelido alternativo para um emoji existente. |
| `SlugAddEnterpriseUserToWorkspace` | `"SLACK_ADD_ENTERPRISE_USER_TO_WORKSPACE"` | Identificador da ferramenta no Composio usada para incluir um usuário Enterprise em um workspace. |
| `SlugAddReaction` | `"SLACK_ADD_REACTION_TO_AN_ITEM"` | Identificador da ferramenta no Composio usada para adicionar uma reação de emoji a uma mensagem. |
| `SlugAddRemoteFile` | `"SLACK_ADD_REMOTE_FILE"` | Identificador da ferramenta no Composio usada para registrar um arquivo remoto pesquisável no Slack. |
| `SlugAddStar` | `"SLACK_ADD_STAR"` | Identificador da ferramenta no Composio usada para favoritar uma mensagem, arquivo, comentário ou canal. |
| `SlugArchiveConversation` | `"SLACK_ARCHIVE_CONVERSATION"` | Identificador da ferramenta no Composio usada para arquivar uma conversa do Slack. |
| `SlugCloseDM` | `"SLACK_CLOSE_DM"` | Identificador da ferramenta no Composio usada para fechar uma conversa direta ou em grupo direto. |
| `SlugCompleteExternalFileUpload` | `"SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD"` | Identificador da ferramenta no Composio usada para finalizar o envio externo de arquivos e publicá-los. |
| `SlugConvertChannelToPrivate` | `"SLACK_CONVERT_CHANNEL_TO_PRIVATE"` | Identificador da ferramenta no Composio usada para converter um canal público em privado. |
| `SlugCreateCanvas` | `"SLACK_CREATE_CANVAS"` | Identificador da ferramenta no Composio usada para criar um novo canvas no Slack. |
| `SlugCreateChannel` | `"SLACK_CREATE_CHANNEL"` | Identificador da ferramenta no Composio usada para criar um canal público ou privado. |
| `SlugCreateChannelCanvas` | `"SLACK_CREATE_CHANNEL_CANVAS"` | Identificador da ferramenta no Composio usada para criar o canvas dedicado de um canal. |
| `SlugCreateEnterpriseChannel` | `"SLACK_CREATE_CHANNEL_BASED_CONVERSATION"` | Identificador da ferramenta no Composio usada para criar um canal em ambiente Enterprise Grid. |
| `SlugCreateEnterpriseTeam` | `"SLACK_CREATE_ENTERPRISE_TEAM"` | Identificador da ferramenta no Composio usada para criar um novo workspace em uma organização Enterprise. |
| `SlugCreateReminder` | `"SLACK_CREATE_A_REMINDER"` | Identificador da ferramenta no Composio usada para agendar um lembrete no Slack. |
| `SlugCreateSlackList` | `"SLACK_CREATE_SLACK_LIST"` | Identificador da ferramenta no Composio usada para criar uma nova Slack List. |
| `SlugCreateSlackListItem` | `"SLACK_CREATE_SLACK_LIST_ITEM"` | Identificador da ferramenta no Composio usada para inserir uma nova linha em uma Slack List. |
| `SlugCreateUserGroup` | `"SLACK_CREATE_USER_GROUP"` | Identificador da ferramenta no Composio usada para criar um grupo de usuários no workspace. |
| `SlugCustomizeURLUnfurl` | `"SLACK_CUSTOMIZE_URL_UNFURL"` | Identificador da ferramenta no Composio usada para personalizar a pré-visualização de links compartilhados. |
| `SlugDeleteCanvas` | `"SLACK_DELETE_CANVAS"` | Identificador da ferramenta no Composio usada para apagar um canvas do Slack. |
| `SlugDeleteChannel` | `"SLACK_DELETE_CHANNEL"` | Identificador da ferramenta no Composio usada para excluir permanentemente um canal. |
| `SlugDeleteFile` | `"SLACK_DELETE_FILE"` | Identificador da ferramenta no Composio usada para apagar um arquivo armazenado no Slack. |
| `SlugDeleteFileComment` | `"SLACK_DELETE_FILE_COMMENT"` | Identificador da ferramenta no Composio usada para remover um comentário de um arquivo. |
| `SlugDeleteMessage` | `"SLACK_DELETES_A_MESSAGE_FROM_A_CHAT"` | Identificador da ferramenta no Composio usada para apagar uma mensagem publicada em uma conversa. |
| `SlugDeleteMultipleSlackListItems` | `"SLACK_DELETE_MULTIPLE_SLACK_LIST_ITEMS"` | Identificador da ferramenta no Composio usada para excluir várias linhas de uma Slack List de uma vez. |
| `SlugDeleteReminder` | `"SLACK_DELETE_REMINDER"` | Identificador da ferramenta no Composio usada para excluir um lembrete agendado. |
| `SlugDeleteScheduledMessage` | `"SLACK_DELETE_SCHEDULED_MESSAGE"` | Identificador da ferramenta no Composio usada para cancelar uma mensagem agendada. |
| `SlugDeleteSlackListAccess` | `"SLACK_DELETE_SLACK_LIST_ACCESS"` | Identificador da ferramenta no Composio usada para revogar permissões de acesso a uma Slack List. |
| `SlugDeleteSlackListItem` | `"SLACK_DELETE_SLACK_LIST_ITEM"` | Identificador da ferramenta no Composio usada para remover uma linha específica de uma Slack List. |
| `SlugDeleteUserProfilePhoto` | `"SLACK_DELETE_USER_PROFILE_PHOTO"` | Identificador da ferramenta no Composio usada para remover a foto de perfil do usuário. |
| `SlugDisableUserGroup` | `"SLACK_DISABLE_USER_GROUP"` | Identificador da ferramenta no Composio usada para desativar um grupo de usuários. |
| `SlugDownloadFile` | `"SLACK_DOWNLOAD_SLACK_FILE"` | Identificador da ferramenta no Composio usada para baixar um arquivo do Slack. |
| `SlugEditCanvas` | `"SLACK_EDIT_CANVAS"` | Identificador da ferramenta no Composio usada para editar o título ou o conteúdo de um canvas. |
| `SlugEnableFilePublicSharing` | `"SLACK_ENABLE_PUBLIC_SHARING_OF_A_FILE"` | Identificador da ferramenta no Composio usada para habilitar o link público de um arquivo. |
| `SlugEnableUserGroup` | `"SLACK_ENABLE_USER_GROUP"` | Identificador da ferramenta no Composio usada para reativar um grupo de usuários desabilitado. |
| `SlugEndCall` | `"SLACK_END_CALL"` | Identificador da ferramenta no Composio usada para encerrar uma chamada registrada no Slack. |
| `SlugEndDND` | `"SLACK_END_DND"` | Identificador da ferramenta no Composio usada para encerrar o modo Não Perturbe do usuário. |
| `SlugEndSnooze` | `"SLACK_END_SNOOZE"` | Identificador da ferramenta no Composio usada para encerrar a pausa temporária de notificações. |
| `SlugFetchConversationHistory` | `"SLACK_FETCH_CONVERSATION_HISTORY"` | Identificador da ferramenta no Composio usada para buscar o histórico de mensagens de uma conversa. |
| `SlugFetchItemReactions` | `"SLACK_FETCH_ITEM_REACTIONS"` | Slug da ferramenta no Composio (SLACK_FETCH_ITEM_REACTIONS) que lista as reações aplicadas a uma mensagem ou item no Slack. |
| `SlugFetchTeamInfo` | `"SLACK_FETCH_TEAM_INFO"` | Slug da ferramenta no Composio (SLACK_FETCH_TEAM_INFO) que consulta os dados gerais do workspace conectado. |
| `SlugFetchThreadReplies` | `"SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION"` | Slug da ferramenta no Composio (SLACK_FETCH_MESSAGE_THREAD_FROM_A_CONVERSATION) que busca as respostas de uma thread em um canal ou conversa. |
| `SlugFindChannels` | `"SLACK_FIND_CHANNELS"` | Slug da ferramenta no Composio (SLACK_FIND_CHANNELS) que procura canais do workspace por nome e filtros. |
| `SlugFindUserByEmail` | `"SLACK_FIND_USER_BY_EMAIL_ADDRESS"` | Slug da ferramenta no Composio (SLACK_FIND_USER_BY_EMAIL_ADDRESS) que localiza um usuário do Slack pelo endereço de e-mail. |
| `SlugFindUsers` | `"SLACK_FIND_USERS"` | Slug da ferramenta no Composio (SLACK_FIND_USERS) que pesquisa pessoas cadastradas no workspace. |
| `SlugGetAppPermissionScopes` | `"SLACK_GET_APP_PERMISSION_SCOPES"` | Slug da ferramenta no Composio (SLACK_GET_APP_PERMISSION_SCOPES) que verifica os escopos OAuth concedidos ao aplicativo. |
| `SlugGetAuditActionTypes` | `"SLACK_GET_AUDIT_ACTION_TYPES"` | Slug da ferramenta no Composio (SLACK_GET_AUDIT_ACTION_TYPES) que devolve os tipos de ações registrados na auditoria do Slack. |
| `SlugGetAuditSchemas` | `"SLACK_GET_AUDIT_SCHEMAS"` | Slug da ferramenta no Composio (SLACK_GET_AUDIT_SCHEMAS) que retorna os esquemas de dados usados nos logs de auditoria. |
| `SlugGetBotUser` | `"SLACK_GET_BOT_USER"` | Slug da ferramenta no Composio (SLACK_GET_BOT_USER) que obtém informações de uma conta de bot no workspace. |
| `SlugGetCallInfo` | `"SLACK_GET_CALL_INFO"` | Slug da ferramenta no Composio (SLACK_GET_CALL_INFO) que consulta os detalhes de uma chamada registrada no Slack. |
| `SlugGetCanvasContent` | `"SLACK_GET_CANVAS_CONTENT"` | Slug da ferramenta no Composio (SLACK_GET_CANVAS_CONTENT) que lê o conteúdo de um Slack Canvas. |
| `SlugGetCanvasLegacy` | `"SLACK_GET_CANVAS"` | Slug da ferramenta no Composio (SLACK_GET_CANVAS) que consulta um Canvas pela ferramenta legada. |
| `SlugGetChannelPreferences` | `"SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES"` | Slug da ferramenta no Composio (SLACK_GET_CHANNEL_CONVERSATION_PREFERENCES) que obtém as preferências de conversa de um canal. |
| `SlugGetChannelWorkspaceConnections` | `"SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL"` | Slug da ferramenta no Composio (SLACK_GET_WORKSPACE_CONNECTIONS_FOR_CHANNEL) que lista os workspaces conectados a um canal. |
| `SlugGetConversationInfo` | `"SLACK_RETRIEVE_CONVERSATION_INFORMATION"` | Slug da ferramenta no Composio (SLACK_RETRIEVE_CONVERSATION_INFORMATION) que busca os metadados de um canal, DM ou grupo. |
| `SlugGetFileInfo` | `"SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE"` | Slug da ferramenta no Composio (SLACK_RETRIEVE_DETAILED_INFORMATION_ABOUT_A_FILE) que retorna detalhes e comentários de um arquivo do Slack. |
| `SlugGetMessagePermalink` | `"SLACK_RETRIEVE_MESSAGE_PERMALINK_URL"` | Slug da ferramenta no Composio (SLACK_RETRIEVE_MESSAGE_PERMALINK_URL) que gera o link permanente de uma mensagem. |
| `SlugGetReminder` | `"SLACK_GET_REMINDER"` | Slug da ferramenta no Composio (SLACK_GET_REMINDER) que consulta os dados de um lembrete pelo identificador. |
| `SlugGetRemoteFile` | `"SLACK_GET_REMOTE_FILE"` | Slug da ferramenta no Composio (SLACK_GET_REMOTE_FILE) que busca um arquivo remoto registrado no workspace. |
| `SlugGetSCIMConfig` | `"SLACK_SCIM_GET_CONFIG"` | Slug da ferramenta no Composio (SLACK_SCIM_GET_CONFIG) que lê a configuração do provedor SCIM no Slack. |
| `SlugGetSearchCapabilities` | `"SLACK_ASSISTANT_SEARCH_INFO"` | Slug da ferramenta no Composio (SLACK_ASSISTANT_SEARCH_INFO) que informa os recursos de busca disponíveis para o assistente. |
| `SlugGetSlackListItem` | `"SLACK_GET_SLACK_LIST_ITEM"` | Slug da ferramenta no Composio (SLACK_GET_SLACK_LIST_ITEM) que recupera um item específico de uma Slack List. |
| `SlugGetTeamProfile` | `"SLACK_GET_TEAM_PROFILE"` | Slug da ferramenta no Composio (SLACK_GET_TEAM_PROFILE) que retorna os campos de perfil configurados para o workspace. |
| `SlugGetUnreadMessagesFromUser` | `"SLACK_GET_UNREAD_MESSAGES_FROM_USER"` | Slug da ferramenta no Composio (SLACK_GET_UNREAD_MESSAGES_FROM_USER) que lê mensagens diretas ainda não lidas de um usuário. |
| `SlugGetUserDNDStatus` | `"SLACK_RETRIEVE_CURRENT_USER_DND_STATUS"` | Slug da ferramenta no Composio (SLACK_RETRIEVE_CURRENT_USER_DND_STATUS) que consulta o status de Não Perturbe de um usuário. |
| `SlugGetUserIdentity` | `"SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS"` | Slug da ferramenta no Composio (SLACK_RETRIEVE_A_USER_S_IDENTITY_DETAILS) que busca os dados de identidade do usuário autenticado. |
| `SlugGetUserInfo` | `"SLACK_RETRIEVE_DETAILED_USER_INFORMATION"` | Slug da ferramenta no Composio (SLACK_RETRIEVE_DETAILED_USER_INFORMATION) que traz o cadastro completo de um membro do workspace. |
| `SlugGetUserPresence` | `"SLACK_GET_USER_PRESENCE"` | Slug da ferramenta no Composio (SLACK_GET_USER_PRESENCE) que verifica se um usuário está online ou ausente. |
| `SlugGetUserProfile` | `"SLACK_RETRIEVE_USER_PROFILE_INFORMATION"` | Slug da ferramenta no Composio (SLACK_RETRIEVE_USER_PROFILE_INFORMATION) que lê os dados de perfil de um usuário. |
| `SlugGetUsersDNDStatus` | `"SLACK_GET_USER_DND_STATUS"` | Slug da ferramenta no Composio (SLACK_GET_USER_DND_STATUS) que consulta o modo Não Perturbe de vários usuários de uma vez. |
| `SlugGetWorkspaceSettings` | `"SLACK_GET_WORKSPACE_SETTINGS"` | Slug da ferramenta no Composio (SLACK_GET_WORKSPACE_SETTINGS) que retorna as configurações administrativas de um workspace. |
| `SlugInviteUserToWorkspace` | `"SLACK_INVITE_USER_TO_WORKSPACE"` | Slug da ferramenta no Composio (SLACK_INVITE_USER_TO_WORKSPACE) que envia convite para uma pessoa entrar no workspace. |
| `SlugInviteUsersToChannel` | `"SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL"` | Slug da ferramenta no Composio (SLACK_INVITE_USERS_TO_A_SLACK_CHANNEL) que convida um ou mais usuários para um canal. |
| `SlugInviteUsersToEnterpriseChannel` | `"SLACK_INVITE_USER_TO_CHANNEL"` | Slug da ferramenta no Composio (SLACK_INVITE_USER_TO_CHANNEL) que adiciona usuários a um canal em ambiente Enterprise. |
| `SlugJoinConversation` | `"SLACK_JOIN_AN_EXISTING_CONVERSATION"` | Slug da ferramenta no Composio (SLACK_JOIN_AN_EXISTING_CONVERSATION) que faz a conta conectada ingressar em um canal ou conversa. |
| `SlugLeaveConversation` | `"SLACK_LEAVE_CONVERSATION"` | Slug da ferramenta no Composio (SLACK_LEAVE_CONVERSATION) que remove a conta conectada de um canal ou conversa. |
| `SlugLeaveConversationLegacy` | `"SLACK_LEAVE_A_CONVERSATION"` | Slug da ferramenta no Composio (SLACK_LEAVE_A_CONVERSATION) que sai de uma conversa pela ferramenta legada. |
| `SlugListAdminAppRequests` | `"SLACK_LIST_ADMIN_APPS_REQUESTS"` | Slug da ferramenta no Composio (SLACK_LIST_ADMIN_APPS_REQUESTS) que lista solicitações pendentes de aprovação de aplicativos. |
| `SlugListAdminEmojis` | `"SLACK_LIST_ADMIN_EMOJI"` | Slug da ferramenta no Composio (SLACK_LIST_ADMIN_EMOJI) que lista emojis personalizados pela API administrativa. |
| `SlugListAllChannels` | `"SLACK_LIST_ALL_CHANNELS"` | Slug da ferramenta no Composio (SLACK_LIST_ALL_CHANNELS) que lista todos os canais acessíveis no workspace. |
| `SlugListAllUsers` | `"SLACK_LIST_ALL_USERS"` | Slug da ferramenta no Composio (SLACK_LIST_ALL_USERS) que lista todos os usuários do workspace. |
| `SlugListApprovedAdminApps` | `"SLACK_LIST_ADMIN_APPS_APPROVED"` | Slug da ferramenta no Composio (SLACK_LIST_ADMIN_APPS_APPROVED) que lista os aplicativos já aprovados pela administração. |
| `SlugListApprovedInviteRequests` | `"SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS"` | Slug da ferramenta no Composio (SLACK_LIST_APPROVED_WORKSPACE_INVITE_REQUESTS) que lista os pedidos de convite ao workspace já aprovados. |
| `SlugListAuthTeams` | `"SLACK_LIST_AUTH_TEAMS"` | Slug da ferramenta no Composio (SLACK_LIST_AUTH_TEAMS) que lista os workspaces autorizados para o token atual. |
| `SlugListAvailableWorkspaces` | `"SLACK_LIST_AVAILABLE_WORKSPACES"` | Slug SLACK_LIST_AVAILABLE_WORKSPACES no Composio, usado para listar os workspaces acessíveis pela conta conectada. |
| `SlugListCanvasesLegacy` | `"SLACK_LIST_CANVASES"` | Slug legado SLACK_LIST_CANVASES no Composio, usado para listar Slack Canvases (endpoint em desuso). |
| `SlugListChannelBookmarks` | `"SLACK_LIST_CHANNEL_BOOKMARKS"` | Slug SLACK_LIST_CHANNEL_BOOKMARKS no Composio, usado para listar os favoritos fixados na barra de um canal. |
| `SlugListChannelIDPGroups` | `"SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL"` | Slug SLACK_LIST_IDP_GROUPS_LINKED_TO_CHANNEL no Composio, usado para listar grupos de provedor de identidade vinculados a um canal. |
| `SlugListConversationMembers` | `"SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST"` | Slug SLACK_RETRIEVE_CONVERSATION_MEMBERS_LIST no Composio, usado para obter a lista de membros de um canal ou conversa. |
| `SlugListConversations` | `"SLACK_LIST_CONVERSATIONS"` | Slug SLACK_LIST_CONVERSATIONS no Composio, usado para listar canais públicos, privados e mensagens diretas do workspace. |
| `SlugListCustomEmojis` | `"SLACK_LIST_CUSTOM_EMOJIS"` | Slug SLACK_LIST_CUSTOM_EMOJIS no Composio, usado para consultar os emojis personalizados do workspace. |
| `SlugListDeniedInviteRequests` | `"SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS"` | Slug SLACK_LIST_DENIED_WORKSPACE_INVITE_REQUESTS no Composio, usado para listar pedidos de convite recusados no workspace. |
| `SlugListEnterpriseTeams` | `"SLACK_LIST_ENTERPRISE_TEAMS"` | Slug SLACK_LIST_ENTERPRISE_TEAMS no Composio, usado para listar os workspaces de uma organização Enterprise Grid. |
| `SlugListFiles` | `"SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK"` | Slug SLACK_LIST_FILES_WITH_FILTERS_IN_SLACK no Composio, usado para listar arquivos do Slack com filtros de canal, usuário, data e tipo. |
| `SlugListPendingInviteRequests` | `"SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS"` | Slug SLACK_LIST_PENDING_WORKSPACE_INVITE_REQUESTS no Composio, usado para listar solicitações de convite pendentes de aprovação. |
| `SlugListPinnedItems` | `"SLACK_LIST_PINNED_ITEMS"` | Slug SLACK_LIST_PINNED_ITEMS no Composio, usado para recuperar os itens fixados em um canal. |
| `SlugListReminders` | `"SLACK_LIST_REMINDERS"` | Slug SLACK_LIST_REMINDERS no Composio, usado para listar os lembretes do usuário autenticado. |
| `SlugListRemoteFiles` | `"SLACK_LIST_REMOTE_FILES"` | Slug SLACK_LIST_REMOTE_FILES no Composio, usado para listar arquivos remotos vinculados ao Slack. |
| `SlugListRestrictedAdminApps` | `"SLACK_LIST_RESTRICTED_APPS"` | Slug SLACK_LIST_RESTRICTED_APPS no Composio, usado para listar aplicativos restritos em um workspace ou organização. |
| `SlugListScheduledMessages` | `"SLACK_LIST_SCHEDULED_MESSAGES"` | Slug SLACK_LIST_SCHEDULED_MESSAGES no Composio, usado para listar mensagens agendadas ainda não enviadas. |
| `SlugListSlackListItems` | `"SLACK_LIST_SLACK_LIST_ITEMS"` | Slug SLACK_LIST_SLACK_LIST_ITEMS no Composio, usado para listar os itens (linhas) de uma Slack List. |
| `SlugListStarredItems` | `"SLACK_LIST_STARRED_ITEMS"` | Slug SLACK_LIST_STARRED_ITEMS no Composio, usado para listar itens marcados com estrela pelo usuário. |
| `SlugListUnreadChannelMessages` | `"SLACK_LIST_UNREAD_CHANNEL_MESSAGES"` | Slug SLACK_LIST_UNREAD_CHANNEL_MESSAGES no Composio, usado para buscar mensagens não lidas de um canal. |
| `SlugListUserGroupMembers` | `"SLACK_LIST_USER_GROUP_MEMBERS"` | Slug SLACK_LIST_USER_GROUP_MEMBERS no Composio, usado para listar todos os usuários de um grupo de usuários. |
| `SlugListUserGroups` | `"SLACK_LIST_USER_GROUPS"` | Slug SLACK_LIST_USER_GROUPS no Composio, usado para listar os grupos de usuários do workspace. |
| `SlugListUserReactions` | `"SLACK_LIST_USER_REACTIONS"` | Slug SLACK_LIST_USER_REACTIONS no Composio, usado para listar as reações com emoji feitas por um usuário. |
| `SlugListWorkspaceAdmins` | `"SLACK_LIST_WORKSPACE_ADMINS"` | Slug SLACK_LIST_WORKSPACE_ADMINS no Composio, usado para listar os administradores de um workspace. |
| `SlugListWorkspaceOwners` | `"SLACK_LIST_WORKSPACE_OWNERS"` | Slug SLACK_LIST_WORKSPACE_OWNERS no Composio, usado para listar os proprietários de um workspace. |
| `SlugListWorkspaceUsers` | `"SLACK_LIST_WORKSPACE_USERS"` | Slug SLACK_LIST_WORKSPACE_USERS no Composio, usado para listar usuários de um workspace via API administrativa. |
| `SlugLookupCanvasSections` | `"SLACK_LOOKUP_CANVAS_SECTIONS"` | Slug SLACK_LOOKUP_CANVAS_SECTIONS no Composio, usado para localizar seções dentro de um Slack Canvas. |
| `SlugOpenDM` | `"SLACK_OPEN_DM"` | Slug SLACK_OPEN_DM no Composio, usado para abrir ou retomar uma mensagem direta individual ou em grupo. |
| `SlugPinItem` | `"SLACK_PIN_ITEM"` | Slug SLACK_PIN_ITEM no Composio, usado para fixar uma mensagem em um canal. |
| `SlugRTMConnect` | `"SLACK_RTM_CONNECT"` | Slug SLACK_RTM_CONNECT no Composio, usado para iniciar uma sessão leve de tempo real (RTM) no Slack. |
| `SlugRTMStartLegacy` | `"SLACK_RTM_START"` | Slug legado SLACK_RTM_START no Composio, usado para iniciar uma sessão RTM completa com estado inicial. |
| `SlugReadAuditLogs` | `"SLACK_READ_AUDIT_LOGS"` | Slug SLACK_READ_AUDIT_LOGS no Composio, usado para consultar os registros de auditoria do Slack. |
| `SlugRemoveCallParticipants` | `"SLACK_REMOVE_CALL_PARTICIPANTS"` | Slug SLACK_REMOVE_CALL_PARTICIPANTS no Composio, usado para remover participantes de uma chamada no Slack. |
| `SlugRemoveEmoji` | `"SLACK_REMOVE_EMOJI"` | Slug SLACK_REMOVE_EMOJI no Composio, usado para excluir um emoji personalizado do workspace. |
| `SlugRemoveReaction` | `"SLACK_REMOVE_REACTION_FROM_ITEM"` | Slug SLACK_REMOVE_REACTION_FROM_ITEM no Composio, usado para remover uma reação com emoji de uma mensagem, arquivo ou comentário. |
| `SlugRemoveRemoteFile` | `"SLACK_REMOVE_REMOTE_FILE"` | Slug SLACK_REMOVE_REMOTE_FILE no Composio, usado para remover um arquivo remoto cadastrado no Slack. |
| `SlugRemoveStar` | `"SLACK_REMOVE_STAR"` | Slug SLACK_REMOVE_STAR no Composio, usado para retirar a marcação de estrela de um item. |
| `SlugRemoveUserFromConversation` | `"SLACK_REMOVE_USER_FROM_CONVERSATION"` | Slug SLACK_REMOVE_USER_FROM_CONVERSATION no Composio, usado para remover um usuário de um canal ou conversa. |
| `SlugRemoveUserFromWorkspace` | `"SLACK_REMOVE_USER_FROM_WORKSPACE"` | Slug SLACK_REMOVE_USER_FROM_WORKSPACE no Composio, usado para remover uma conta de usuário de um workspace. |
| `SlugRenameConversation` | `"SLACK_RENAME_CONVERSATION"` | Slug SLACK_RENAME_CONVERSATION no Composio, usado para renomear um canal ou conversa. |
| `SlugRenameEmoji` | `"SLACK_RENAME_EMOJI"` | Slug SLACK_RENAME_EMOJI no Composio, usado para renomear um emoji personalizado. |
| `SlugReserveFileUpload` | `"SLACK_RESERVE_FILE_UPLOAD"` | Slug SLACK_RESERVE_FILE_UPLOAD no Composio, usado para reservar uma URL de upload de arquivo no Slack. |
| `SlugResetUserSessions` | `"SLACK_RESET_USER_SESSIONS"` | Slug SLACK_RESET_USER_SESSIONS no Composio, usado para encerrar sessões ativas de um usuário. |
| `SlugRestrictAppInstallation` | `"SLACK_RESTRICT_APP_INSTALLATION"` | Slug SLACK_RESTRICT_APP_INSTALLATION no Composio, usado para restringir a instalação de um aplicativo no workspace ou na organização. |
| `SlugRevokeFilePublicSharing` | `"SLACK_REVOKE_FILE_PUBLIC_SHARING"` | Slug SLACK_REVOKE_FILE_PUBLIC_SHARING no Composio, usado para revogar o link público de compartilhamento de um arquivo. |
| `SlugScheduleMessage` | `"SLACK_SCHEDULE_MESSAGE"` | Slug SLACK_SCHEDULE_MESSAGE no Composio, usado para agendar o envio futuro de uma mensagem no Slack. |
| `SlugSearchAll` | `"SLACK_SEARCH_ALL"` | Identificador da ferramenta SLACK_SEARCH_ALL para pesquisar mensagens e arquivos no workspace. |
| `SlugSearchContext` | `"SLACK_ASSISTANT_SEARCH_CONTEXT"` | Identificador da ferramenta SLACK_ASSISTANT_SEARCH_CONTEXT usada em buscas de contexto em tempo real. |
| `SlugSearchEnterpriseChannels` | `"SLACK_ADMIN_CONVERSATIONS_SEARCH"` | Identificador da ferramenta SLACK_ADMIN_CONVERSATIONS_SEARCH para localizar canais em organizações Enterprise. |
| `SlugSearchFiles` | `"SLACK_SEARCH_FILES"` | Identificador da ferramenta SLACK_SEARCH_FILES para pesquisar arquivos no Slack. |
| `SlugSearchMessages` | `"SLACK_SEARCH_MESSAGES"` | Identificador da ferramenta SLACK_SEARCH_MESSAGES para buscar mensagens no workspace. |
| `SlugSendEphemeralMessage` | `"SLACK_SEND_EPHEMERAL_MESSAGE"` | Identificador da ferramenta SLACK_SEND_EPHEMERAL_MESSAGE para enviar uma mensagem visível apenas a um usuário. |
| `SlugSendMeMessage` | `"SLACK_SEND_ME_MESSAGE"` | Identificador da ferramenta SLACK_SEND_ME_MESSAGE para publicar uma mensagem de ação (/me) em um canal. |
| `SlugSendMessage` | `"SLACK_SEND_MESSAGE"` | Identificador da ferramenta SLACK_SEND_MESSAGE usada no envio padrão de mensagens no Slack. |
| `SlugSendMessageLegacy` | `"SLACK_CHAT_POST_MESSAGE"` | Identificador da ferramenta legada SLACK_CHAT_POST_MESSAGE para publicar mensagens. |
| `SlugSetAdminUser` | `"SLACK_SET_ADMIN_USER"` | Identificador da ferramenta SLACK_SET_ADMIN_USER para promover um usuário a administrador do workspace. |
| `SlugSetCanvasAccess` | `"SLACK_SET_CANVAS_ACCESS"` | Identificador da ferramenta SLACK_SET_CANVAS_ACCESS para configurar permissões de acesso a um Canvas. |
| `SlugSetChannelWorkspaces` | `"SLACK_SET_WORKSPACES_FOR_CHANNEL"` | Identificador da ferramenta SLACK_SET_WORKSPACES_FOR_CHANNEL para definir em quais workspaces um canal aparece. |
| `SlugSetConversationPrefs` | `"SLACK_SET_CONVERSATION_PREFS"` | Identificador da ferramenta SLACK_SET_CONVERSATION_PREFS para gravar preferências administrativas de um canal. |
| `SlugSetConversationPurpose` | `"SLACK_SET_CONVERSATION_PURPOSE"` | Identificador da ferramenta SLACK_SET_CONVERSATION_PURPOSE para definir o propósito de uma conversa. |
| `SlugSetConversationTopic` | `"SLACK_SET_THE_TOPIC_OF_A_CONVERSATION"` | Identificador da ferramenta SLACK_SET_THE_TOPIC_OF_A_CONVERSATION para alterar o tópico de uma conversa. |
| `SlugSetDNDDuration` | `"SLACK_SET_DND_DURATION"` | Identificador da ferramenta SLACK_SET_DND_DURATION para pausar notificações no modo Não Perturbe. |
| `SlugSetDefaultChannels` | `"SLACK_SET_DEFAULT_CHANNELS"` | Identificador da ferramenta SLACK_SET_DEFAULT_CHANNELS para configurar os canais padrão de um workspace. |
| `SlugSetProfilePhoto` | `"SLACK_SET_PROFILE_PHOTO"` | Identificador da ferramenta SLACK_SET_PROFILE_PHOTO para trocar a foto de perfil do usuário. |
| `SlugSetReadCursor` | `"SLACK_SET_READ_CURSOR_IN_A_CONVERSATION"` | Identificador da ferramenta SLACK_SET_READ_CURSOR_IN_A_CONVERSATION para mover o marcador de leitura de um canal. |
| `SlugSetSlackListAccess` | `"SLACK_SET_SLACK_LIST_ACCESS"` | Identificador da ferramenta SLACK_SET_SLACK_LIST_ACCESS para ajustar o compartilhamento de uma Slack List. |
| `SlugSetStatusLegacy` | `"SLACK_SET_STATUS"` | Identificador da ferramenta legada SLACK_SET_STATUS para atualizar status e campos de perfil. |
| `SlugSetUserActiveLegacy` | `"SLACK_SET_USER_ACTIVE"` | Identificador da ferramenta legada SLACK_SET_USER_ACTIVE para marcar o usuário autenticado como ativo. |
| `SlugSetUserPresence` | `"SLACK_SET_USER_PRESENCE"` | Identificador da ferramenta SLACK_SET_USER_PRESENCE para definir a presença do usuário no Slack. |
| `SlugSetUserPresenceLegacy` | `"SLACK_MANUALLY_SET_USER_PRESENCE"` | Identificador da ferramenta legada SLACK_MANUALLY_SET_USER_PRESENCE para ajustar manualmente a presença. |
| `SlugSetUserProfile` | `"SLACK_SET_USER_PROFILE"` | Identificador da ferramenta SLACK_SET_USER_PROFILE para editar informações do perfil de um usuário. |
| `SlugSetWorkspaceDescription` | `"SLACK_SET_WORKSPACE_DESCRIPTION"` | Identificador da ferramenta SLACK_SET_WORKSPACE_DESCRIPTION para alterar a descrição de um workspace. |
| `SlugSetWorkspaceIcon` | `"SLACK_SET_WORKSPACE_ICON"` | Identificador da ferramenta SLACK_SET_WORKSPACE_ICON para trocar o ícone de um workspace. |
| `SlugSetWorkspaceName` | `"SLACK_SET_WORKSPACE_NAME"` | Identificador da ferramenta SLACK_SET_WORKSPACE_NAME para renomear um workspace. |
| `SlugSetWorkspaceOwner` | `"SLACK_SET_WORKSPACE_OWNER"` | Identificador da ferramenta SLACK_SET_WORKSPACE_OWNER para promover um membro a proprietário do workspace. |
| `SlugShareRemoteFile` | `"SLACK_SHARE_REMOTE_FILE"` | Identificador da ferramenta SLACK_SHARE_REMOTE_FILE para compartilhar um arquivo remoto em canais. |
| `SlugStartCall` | `"SLACK_START_CALL"` | Identificador da ferramenta SLACK_START_CALL para iniciar e registrar uma chamada externa no Slack. |
| `SlugTestAuth` | `"SLACK_TEST_AUTH"` | Identificador da ferramenta SLACK_TEST_AUTH para testar a validade da autenticação no Slack. |
| `SlugUnarchiveChannel` | `"SLACK_UNARCHIVE_CHANNEL"` | Identificador da ferramenta SLACK_UNARCHIVE_CHANNEL para desarquivar um canal. |
| `SlugUnpinItem` | `"SLACK_UNPIN_ITEM"` | Identificador da ferramenta SLACK_UNPIN_ITEM para desafixar uma mensagem de um canal. |
| `SlugUpdateCallInfo` | `"SLACK_UPDATE_CALL_INFO"` | Identificador da ferramenta SLACK_UPDATE_CALL_INFO para editar dados de uma chamada registrada. |
| `SlugUpdateMessage` | `"SLACK_UPDATES_A_SLACK_MESSAGE"` | Identificador da ferramenta SLACK_UPDATES_A_SLACK_MESSAGE para atualizar uma mensagem já enviada. |
| `SlugUpdateRemoteFile` | `"SLACK_UPDATE_REMOTE_FILE"` | Identificador da ferramenta SLACK_UPDATE_REMOTE_FILE para editar metadados de um arquivo remoto. |
| `SlugUpdateSlackList` | `"SLACK_UPDATE_SLACK_LIST"` | Identificador da ferramenta SLACK_UPDATE_SLACK_LIST para atualizar propriedades de uma Slack List. |
| `SlugUpdateSlackListItem` | `"SLACK_UPDATE_SLACK_LIST_ITEM"` | Identificador da ferramenta SLACK_UPDATE_SLACK_LIST_ITEM para editar células de itens em uma Slack List. |
| `SlugUpdateUserGroup` | `"SLACK_UPDATE_USER_GROUP"` | Identificador da ferramenta SLACK_UPDATE_USER_GROUP para alterar os dados de um grupo de usuários. |
| `SlugUpdateUserGroupMembers` | `"SLACK_UPDATE_USER_GROUP_MEMBERS"` | Identificador da ferramenta SLACK_UPDATE_USER_GROUP_MEMBERS para substituir os membros de um grupo de usuários. |
| `SlugUploadFile` | `"SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK"` | Identificador da ferramenta SLACK_UPLOAD_OR_CREATE_A_FILE_IN_SLACK para enviar ou criar arquivos no Slack. |
| `SlugWhoAmI` | `"SLACK_WHO_AM_I"` | Identificador da ferramenta SLACK_WHO_AM_I para consultar quem é o usuário autenticado no workspace. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBroadcastMentionNotAllowed` | Devolvido quando o texto contém menção em massa (<!channel>, <!here>, <!everyone> ou <!subteam^ID>) sem AllowBroadcastMentions ligado. Remova a menção ou ligue AllowBroadcastMentions se quiser mesmo notificar todo o grupo. |
| `ErrIncompleteDownload` | Devolvido por DownloadTo quando o arquivo baixado termina com menos bytes do que o informado em Content-Length. Descarte o arquivo parcial e repita o download. |
| `ErrMessageResultUncertain` | Devolvido quando o envio ou agendamento de mensagem terminou sem identificador (ts ou scheduled_message_id). Confira o canal de destino no Slack antes de reenviar para evitar duplicidade. |
| `ErrProviderAPI` | Devolvido quando a própria API do Slack retorna erro na execução da ferramenta pelo Composio. Leia Code e Message no ProviderError para ajustar permissões, canal ou parâmetros. |
| `ErrPublicExposureRequired` | Devolvido por DownloadTo quando AllowPublicURL não está ligado, pois a ferramenta do Composio gera um link público temporário para baixar o arquivo. Só ligue AllowPublicURL se essa exposição for aceitável. |
| `ErrRepeatedCursor` | Devolvido em leituras paginadas quando o Slack repete um cursor já consultado na mesma chamada. Interrompa o laço de paginação e registre o incidente. |
| `ErrUnrecognizedResponse` | Devolvido quando a ferramenta retornou sucesso em um formato que o atalho não reconheceu. Inspecione os campos Raw e LogID do resultado retornado para ler o JSON original. |
| `ErrUploadResultUncertain` | Devolvido por UploadStream quando o envio do arquivo terminou sem identificador de arquivo. Confira o canal no Slack antes de enviar novamente para evitar duplicidade. |

