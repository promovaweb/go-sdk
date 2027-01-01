# Referência de métodos do Discord (Composio) SDK para Go

SDK da Promovaweb para você integrar o Discord pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [BotClient](methods/botclient.md)
  - [`BotClient.AddGroupDMUser`](methods/botclient.md#botclientaddgroupdmuser): Adiciona uma pessoa a um grupo privado de mensagens diretas usando a autorização dela. Recurso marcado como descontinuado na integração do Discord pelo Composio.
  - [`BotClient.AddGuildMember`](methods/botclient.md#botclientaddguildmember): Insere um usuário diretamente no servidor do Discord usando o token de autorização dele, já podendo definir apelido, cargos iniciais e estado de voz.
  - [`BotClient.AddGuildMemberRole`](methods/botclient.md#botclientaddguildmemberrole): Atribui um cargo existente a um membro do servidor, liberando os canais e permissões ligados a esse cargo.
  - [`BotClient.AddMyMessageReaction`](methods/botclient.md#botclientaddmymessagereaction): Adiciona uma reação com emoji do próprio bot em uma mensagem específica; qualquer pessoa com acesso ao canal vê a reação abaixo da mensagem.
  - [`BotClient.AddThreadMember`](methods/botclient.md#botclientaddthreadmember): Inclui um usuário em uma thread específica do servidor para que ele passe a acompanhar e participar daquela conversa.
  - [`BotClient.BanMember`](methods/botclient.md#botclientbanmember): Bane permanentemente um usuário do servidor, impedindo que ele volte a entrar e removendo opcionalmente suas mensagens dos últimos dias. Exige confirmação explícita antes de executar.
  - [`BotClient.BanUserFromGuild`](methods/botclient.md#botclientbanuserfromguild): Bane permanentemente um usuário do servidor sem trava adicional de confirmação, bloqueando seu retorno e podendo apagar mensagens recentes enviadas por ele em até sete dias.
  - [`BotClient.BulkBanMembers`](methods/botclient.md#botclientbulkbanmembers): Bane permanentemente até 200 usuários únicos de uma só vez no servidor, impedindo o retorno dessas contas e apagando opcionalmente suas mensagens recentes. Exige confirmação explícita e separa quem foi banido de quem falhou.
  - [`BotClient.BulkBanUsersFromGuild`](methods/botclient.md#botclientbulkbanusersfromguild): Envia um banimento permanente em lote para até 200 usuários no servidor, removendo o acesso de todos eles e podendo apagar mensagens recentes em até sete dias.
  - [`BotClient.BulkDeleteMessages`](methods/botclient.md#botclientbulkdeletemessages): Apaga permanentemente de 2 a 100 mensagens de um canal de uma só vez, removendo-as do histórico visível para todos os membros.
  - [`BotClient.ConnectedGuild`](methods/botclient.md#botclientconnectedguild): Descobre qual servidor está vinculado à conexão atual do bot e pode completar o retorno com o total aproximado de membros e pessoas online.
  - [`BotClient.CreateApplicationCommand`](methods/botclient.md#botclientcreateapplicationcommand): Registra um comando global da aplicação (como comando de barra ou menu de contexto) disponível em todos os servidores onde o bot estiver. Marcado como descontinuado na integração do Composio.
  - [`BotClient.CreateAutoModerationRule`](methods/botclient.md#botclientcreateautomoderationrule): Cria uma regra de moderação automática no servidor para bloquear mensagens, enviar alertas ou silenciar membros quando palavras proibidas, spam ou excesso de menções forem detectados.
  - [`BotClient.CreateChannelInvite`](methods/botclient.md#botclientcreatechannelinvite): Gera um link de convite para um canal do servidor, com controle de validade, limite de usos e acesso temporário.
  - [`BotClient.CreateDM`](methods/botclient.md#botclientcreatedm): Abre ou recupera o canal de mensagem direta entre o bot e um usuário específico, onde apenas o bot e essa pessoa veem a conversa.
  - [`BotClient.CreateGuild`](methods/botclient.md#botclientcreateguild): Cria um novo servidor do Discord pertencente ao bot, podendo já definir nome, descrição, canais e cargos iniciais. Marcado como descontinuado na integração do Composio.
  - [`BotClient.CreateGuildApplicationCommand`](methods/botclient.md#botclientcreateguildapplicationcommand): Cria ou atualiza um comando da aplicação (como comando de barra) restrito a um único servidor, ficando disponível imediatamente para os membros dele.
  - [`BotClient.CreateGuildChannel`](methods/botclient.md#botclientcreateguildchannel): Cria um novo canal no servidor (como texto, voz, categoria, anúncios, palco ou fórum), com opção de definir categoria pai, descrição, modo lento e permissões.
  - [`BotClient.CreateGuildEmoji`](methods/botclient.md#botclientcreateguildemoji): Adiciona um emoji personalizado ao servidor a partir de uma imagem codificada, podendo limitar o uso a cargos específicos.
  - [`BotClient.CreateGuildFromTemplate`](methods/botclient.md#botclientcreateguildfromtemplate): Cria um novo servidor copiando canais, cargos e configurações de um modelo existente pelo código dele. Marcado como descontinuado na integração do Composio.
  - [`BotClient.CreateGuildRole`](methods/botclient.md#botclientcreateguildrole): Cria um novo cargo no servidor, definindo nome, cor, destaque na lista de membros, permissão de menção e conjunto de permissões.
  - [`BotClient.CreateGuildScheduledEvent`](methods/botclient.md#botclientcreateguildscheduledevent): Agenda um evento no servidor (em canal de voz, palco ou local externo) com horário, descrição e capa, ficando visível na agenda do servidor para os membros confirmarem presença.
  - [`BotClient.CreateGuildSticker`](methods/botclient.md#botclientcreateguildsticker): Publica uma figurinha personalizada no servidor com nome, tags de busca e descrição, liberando seu uso nas conversas pelos membros.
  - [`BotClient.CreateGuildTemplate`](methods/botclient.md#botclientcreateguildtemplate): Salva a estrutura atual de canais, categorias e cargos do servidor como um modelo reutilizável com código próprio.
  - [`BotClient.CreateInteractionResponse`](methods/botclient.md#botclientcreateinteractionresponse): Envia a resposta imediata do bot para uma interação de usuário (como comando de barra ou clique em botão); a resposta aparece no canal para todos ou somente para quem acionou o comando, conforme as opções enviadas.
  - [`BotClient.CreateMessage`](methods/botclient.md#botclientcreatemessage): Publica uma mensagem em um canal do Discord usando a conta do bot, com texto, cartões incorporados, botões, figurinhas ou resposta a outra mensagem. Todo membro com acesso de leitura ao canal vê o conteúdo assim que ele é enviado.
  - [`BotClient.CreateStageInstance`](methods/botclient.md#botclientcreatestageinstance): Abre uma sessão ao vivo em um canal de palco do servidor com um tema definido. Os membros do servidor com acesso ao canal veem o palco ativo na lista lateral e, se a notificação de início for marcada, todos recebem o aviso.
  - [`BotClient.CreateThread`](methods/botclient.md#botclientcreatethread): Cria um tópico novo dentro de um canal do servidor, sem depender de uma mensagem anterior, com nome, tempo de arquivamento automático e opções de convite ou etiquetas. Quem tem acesso ao canal enxerga tópicos públicos imediatamente, enquanto tópicos privados ficam visíveis apenas para moderadores e participantes adicionados.
  - [`BotClient.CreateThreadFromMessage`](methods/botclient.md#botclientcreatethreadfrommessage): Abre um tópico público vinculado a uma mensagem específica de um canal de texto ou de anúncios. Todos os membros que conseguem ler o canal passam a ver o tópico acoplado à mensagem original.
  - [`BotClient.CreateWebhook`](methods/botclient.md#botclientcreatewebhook): Cria um webhook vinculado a um canal do servidor, com nome próprio e avatar opcional em imagem codificada, permitindo que sistemas externos enviem mensagens para esse canal. Os dados retornados incluem credenciais sensíveis do webhook, portanto trate a saída com cuidado.
  - [`BotClient.CrosspostMessage`](methods/botclient.md#botclientcrosspostmessage): Republica uma mensagem de um canal de anúncios para todos os canais de outros servidores que seguem esse canal. A ação não pode ser desfeita e todos os membros dos servidores seguidores passam a visualizar o comunicado.
  - [`BotClient.DeleteAllMessageReactions`](methods/botclient.md#botclientdeleteallmessagereactions): Apaga de uma só vez todas as reações de todos os usuários em uma mensagem. A limpeza é definitiva e zera todos os contadores de emoji naquela postagem.
  - [`BotClient.DeleteAllMessageReactionsByEmoji`](methods/botclient.md#botclientdeleteallmessagereactionsbyemoji): Remove permanentemente todas as reações de um emoji específico em uma mensagem, mantendo intactas as reações com outros emojis. Nenhum usuário recupera a marcação removida.
  - [`BotClient.DeleteApplicationCommand`](methods/botclient.md#botclientdeleteapplicationcommand): Remove de forma definitiva um comando global da aplicação no Discord, tirando-o de todos os servidores onde o bot está instalado. Esta ação está marcada como obsoleta na documentação do pacote do Composio; prefira a exclusão de comandos por servidor quando possível.
  - [`BotClient.DeleteAutoModerationRule`](methods/botclient.md#botclientdeleteautomoderationrule): Exclui permanentemente uma regra de moderação automática de um servidor. A partir desse momento, o Discord deixa de filtrar ou bloquear mensagens com base nessa regra.
  - [`BotClient.DeleteChannel`](methods/botclient.md#botclientdeletechannel): Apaga um canal ou tópico do servidor de maneira irreversível, removendo junto todo o histórico de mensagens, permissões próprias e webhooks ligados a ele.
  - [`BotClient.DeleteChannelPermissionOverwrite`](methods/botclient.md#botclientdeletechannelpermissionoverwrite): Remove a regra específica de permissão aplicada a um cargo ou usuário em um canal. O alvo deixa de seguir essa exceção e volta a herdar as permissões padrão do servidor e da categoria.
  - [`BotClient.DeleteGroupDMUser`](methods/botclient.md#botclientdeletegroupdmuser): Retira um usuário de uma conversa privada em grupo no Discord, impedindo que ele continue lendo ou enviando novas mensagens ali. Esta operação consta como obsoleta na documentação do pacote do Composio e deve ser evitada em integrações novas.
  - [`BotClient.DeleteGuild`](methods/botclient.md#botclientdeleteguild): Exclui permanentemente um servidor inteiro do Discord, apagando todos os canais, mensagens, cargos, emojis e membros vinculados sem possibilidade de recuperação. Só funciona quando o próprio bot é o dono do servidor.
  - [`BotClient.DeleteGuildApplicationCommand`](methods/botclient.md#botclientdeleteguildapplicationcommand): Remove permanentemente um comando de aplicação restrito a um único servidor. O comando desaparece imediatamente da lista de comandos daquele servidor, sem afetar outros servidores.
  - [`BotClient.DeleteGuildEmoji`](methods/botclient.md#botclientdeleteguildemoji): Apaga definitivamente um emoji personalizado do servidor. O espaço ocupado por ele volta a ficar livre e o emoji deixa de aparecer no seletor para todos os membros.
  - [`BotClient.DeleteGuildIntegration`](methods/botclient.md#botclientdeleteguildintegration): Desvincula e exclui uma integração conectada ao servidor, removendo também o bot ou os cargos gerenciados que dependiam dela. A remoção não pode ser revertida automaticamente.
  - [`BotClient.DeleteGuildMember`](methods/botclient.md#botclientdeleteguildmember): Expulsa um membro do servidor imediatamente, encerrando o acesso dele aos canais e removendo seus cargos. Diferente do banimento, a pessoa ainda pode retornar se receber um novo convite válido.
  - [`BotClient.DeleteGuildMemberRole`](methods/botclient.md#botclientdeleteguildmemberrole): Retira um cargo específico de um membro do servidor, sem expulsar a pessoa nem alterar os outros cargos que ela possui. As permissões ligadas exclusivamente àquele cargo deixam de valer na hora.
  - [`BotClient.DeleteGuildRole`](methods/botclient.md#botclientdeleteguildrole): Exclui permanentemente um cargo do servidor, retirando-o automaticamente de todos os membros que o possuíam e apagando suas permissões associadas nos canais.
  - [`BotClient.DeleteGuildScheduledEvent`](methods/botclient.md#botclientdeleteguildscheduledevent): Cancela e remove definitivamente um evento agendado do servidor. O evento some da agenda pública da comunidade e deixa de notificar os membros interessados.
  - [`BotClient.DeleteGuildSticker`](methods/botclient.md#botclientdeleteguildsticker): Apaga de vez uma figurinha personalizada do servidor, liberando o espaço ocupado e impedindo que os membros continuem enviando essa figurinha.
  - [`BotClient.DeleteGuildTemplate`](methods/botclient.md#botclientdeleteguildtemplate): Exclui permanentemente um modelo de servidor identificado pelo código, invalidando o link de clonagem. Servidores já criados anteriormente a partir desse modelo continuam funcionando normalmente.
  - [`BotClient.DeleteMessage`](methods/botclient.md#botclientdeletemessage): Apaga definitivamente uma mensagem específica de um canal, removendo texto, anexos e cartões da visualização de todos os membros. Não é possível desfazer a exclusão.
  - [`BotClient.DeleteMyMessageReaction`](methods/botclient.md#botclientdeletemymessagereaction): Retira apenas a reação adicionada pelo próprio bot com um emoji específico em uma mensagem, preservando intactas as reações dos demais participantes.
  - [`BotClient.DeleteOriginalWebhookMessage`](methods/botclient.md#botclientdeleteoriginalwebhookmessage): Apaga permanentemente a mensagem inicial enviada por um webhook ou por uma interação de aplicativo, removendo o conteúdo da visualização de todos os membros do canal ou do tópico.
  - [`BotClient.DeleteStageInstance`](methods/botclient.md#botclientdeletestageinstance): Encerra imediatamente uma transmissão ao vivo em um canal de palco, removendo o assunto ativo e fechando a sessão para todos os ouvintes e palestrantes conectados.
  - [`BotClient.DeleteThreadMember`](methods/botclient.md#botclientdeletethreadmember): Retira um participante específico de um tópico, cortando o acompanhamento daquela conversa e, em tópicos privados, removendo o acesso de leitura da pessoa.
  - [`BotClient.DeleteUserMessageReaction`](methods/botclient.md#botclientdeleteusermessagereaction): Remove definitivamente a reação de um emoji específico deixada por um usuário em uma mensagem, atualizando a contagem visível para todos que leem o canal.
  - [`BotClient.DeleteWebhook`](methods/botclient.md#botclientdeletewebhook): Exclui permanentemente um webhook usando a autenticação do bot, invalidando na hora o endereço de envio e interrompendo integrações que publicavam no canal por meio dele.
  - [`BotClient.DeleteWebhookByToken`](methods/botclient.md#botclientdeletewebhookbytoken): Apaga permanentemente um webhook apresentando o próprio token secreto dele, desativando de vez o ponto de publicação sem depender de permissão administrativa extra do bot no canal.
  - [`BotClient.DeleteWebhookMessage`](methods/botclient.md#botclientdeletewebhookmessage): Apaga permanentemente uma mensagem específica publicada antes por um webhook, removendo-a do histórico visível para todos os leitores do canal ou do tópico.
  - [`BotClient.ExecuteGitHubCompatibleWebhook`](methods/botclient.md#botclientexecutegithubcompatiblewebhook): Publica um evento no formato do GitHub por meio de um webhook do Discord, exibindo o cartão formatado para todos os membros com acesso de leitura ao canal ou tópico de destino.
  - [`BotClient.ExecuteSlackCompatibleWebhook`](methods/botclient.md#botclientexecuteslackcompatiblewebhook): Publica uma mensagem no formato do Slack através de um webhook do Discord, tornando o texto e os anexos visíveis para todos que acompanham o canal ou o tópico escolhido.
  - [`BotClient.ExecuteWebhook`](methods/botclient.md#botclientexecutewebhook): Publica uma mensagem completa via webhook do Discord com texto, cartões, enquete ou componentes interativos, visível imediatamente para todos os membros com leitura no canal ou tópico.
  - [`BotClient.FollowChannel`](methods/botclient.md#botclientfollowchannel): Inscreve um canal de destino para receber automaticamente as publicações de um canal de anúncios, replicando os avisos futuros para todos os membros que leem o canal receptor.
  - [`BotClient.GetActiveGuildThreads`](methods/botclient.md#botclientgetactiveguildthreads): Lista todos os tópicos ativos de um servidor, incluindo tópicos públicos e privados acessíveis ao bot, sem modificar nada no servidor.
  - [`BotClient.GetApplication`](methods/botclient.md#botclientgetapplication): Consulta os dados cadastrais de um aplicativo do Discord, como nome, descrição, configurações públicas e bandeiras associadas.
  - [`BotClient.GetApplicationCommand`](methods/botclient.md#botclientgetapplicationcommand): Busca a definição completa de um comando global de aplicativo, incluindo nome, descrição, opções e permissões padrão.
  - [`BotClient.GetApplicationRoleConnectionsMetadata`](methods/botclient.md#botclientgetapplicationroleconnectionsmetadata): Recupera os registros de metadados usados pelo aplicativo para conceder cargos vinculados a contas externas no Discord.
  - [`BotClient.GetApplicationUserRoleConnection`](methods/botclient.md#botclientgetapplicationuserroleconnection): Consulta o vínculo de cargo do aplicativo associado ao usuário autenticado, trazendo o nome da plataforma e os metadados já gravados.
  - [`BotClient.GetAutoModerationRule`](methods/botclient.md#botclientgetautomoderationrule): Lê a configuração completa de uma regra de moderação automática de um servidor, incluindo gatilhos, ações configuradas, canais e cargos isentos.
  - [`BotClient.GetBotGateway`](methods/botclient.md#botclientgetbotgateway): Obtém o endereço de conexão em tempo real do Discord específico para o bot, junto com a contagem recomendada de fragmentos e o limite diário de sessões.
  - [`BotClient.GetChannel`](methods/botclient.md#botclientgetchannel): Consulta os detalhes de um canal ou tópico do Discord, como nome, tipo, categoria pai, permissões sobrescritas e último identificador de mensagem.
  - [`BotClient.GetConnectedGuild`](methods/botclient.md#botclientgetconnectedguild): Retorna os dados do servidor vinculado diretamente à conta do bot conectada no Composio.
  - [`BotClient.GetGateway`](methods/botclient.md#botclientgetgateway): Consulta o endereço público do gateway WebSocket do Discord sem trazer dados de fragmentação específicos de uma conta de bot.
  - [`BotClient.GetGuild`](methods/botclient.md#botclientgetguild): Recupera as informações gerais de um servidor do Discord, incluindo nome, cargos, recursos habilitados e, opcionalmente, a contagem aproximada de membros e presenças.
  - [`BotClient.GetGuildApplicationCommand`](methods/botclient.md#botclientgetguildapplicationcommand): Busca a definição de um comando de aplicativo registrado exclusivamente em um servidor específico.
  - [`BotClient.GetGuildApplicationCommandPermissions`](methods/botclient.md#botclientgetguildapplicationcommandpermissions): Consulta as regras de permissão aplicadas a um comando específico dentro de um servidor, mostrando quais cargos, canais ou usuários podem executá-lo.
  - [`BotClient.GetGuildBan`](methods/botclient.md#botclientgetguildban): Consulta o registro de banimento de um usuário específico em um servidor, retornando os dados do usuário e o motivo registrado pela moderação.
  - [`BotClient.GetGuildEmoji`](methods/botclient.md#botclientgetguildemoji): Busca os detalhes de um emoji personalizado específico de um servidor do Discord, incluindo nome, criador, animação e cargos autorizados a usá-lo.
  - [`BotClient.GetGuildMember`](methods/botclient.md#botclientgetguildmember): Consulta a ficha de um participante específico em um servidor do Discord, trazendo apelido local, lista de cargos, data de entrada e estado de moderação.
  - [`BotClient.GetGuildPreview`](methods/botclient.md#botclientgetguildpreview): Obtém a prévia pública de um servidor pesquisável no Discord, com nome, ícone, descrição, emojis personalizados e contagem aproximada de membros.
  - [`BotClient.GetGuildScheduledEvent`](methods/botclient.md#botclientgetguildscheduledevent): Recupera os dados de um evento agendado em um servidor do Discord, incluindo título, descrição, horário, canal ou local externo e, opcionalmente, o total de interessados.
  - [`BotClient.GetGuildSticker`](methods/botclient.md#botclientgetguildsticker): Busca uma figurinha personalizada cadastrada em um servidor do Discord, retornando nome, descrição, formato do arquivo e etiquetas de sugestão.
  - [`BotClient.GetGuildTemplate`](methods/botclient.md#botclientgetguildtemplate): Consulta um modelo de servidor do Discord a partir do código público, devolvendo a estrutura serializada de canais, cargos e configurações básicas.
  - [`BotClient.GetGuildVanityURL`](methods/botclient.md#botclientgetguildvanityurl): Busca o código de convite personalizado do servidor e o contador de usos acumulados.
  - [`BotClient.GetGuildWebhooks`](methods/botclient.md#botclientgetguildwebhooks): Lista todos os webhooks configurados em um servidor do Discord, preservando os dados de canal e os tokens retornados para administração.
  - [`BotClient.GetGuildWelcomeScreen`](methods/botclient.md#botclientgetguildwelcomescreen): Recupera a tela de boas-vindas de um servidor do Discord, com a mensagem de apresentação e os canais destacados para recém-chegados.
  - [`BotClient.GetGuildWidget`](methods/botclient.md#botclientgetguildwidget): Obtém os dados JSON públicos do widget do servidor, contendo convite instantâneo, canais visíveis e lista de membros online exibidos no painel incorporável.
  - [`BotClient.GetGuildWidgetPNG`](methods/botclient.md#botclientgetguildwidgetpng): Busca a imagem PNG do selo ou banner do widget do servidor no estilo visual escolhido.
  - [`BotClient.GetGuildWidgetSettings`](methods/botclient.md#botclientgetguildwidgetsettings): Consulta as configurações administrativas do widget do servidor, indicando se ele está habilitado e qual canal serve de destino para o convite.
  - [`BotClient.GetGuildsOnboarding`](methods/botclient.md#botclientgetguildsonboarding): Obtém a configuração de integração inicial do servidor, incluindo perguntas de entrada, opções que atribuem cargos e canais padrão para novos membros.
  - [`BotClient.GetMessage`](methods/botclient.md#botclientgetmessage): Busca uma mensagem específica publicada em um canal do servidor, com texto, autor, anexos, componentes e reações, sem alterar o canal nem notificar participantes.
  - [`BotClient.GetMyApplication`](methods/botclient.md#botclientgetmyapplication): Consulta os dados cadastrais da aplicação vinculada ao bot autenticado no Discord, como identificador, nome, descrição e opções de instalação.
  - [`BotClient.GetMyOAuth2Application`](methods/botclient.md#botclientgetmyoauth2application): Obtém os metadados OAuth2 da aplicação associada ao bot, incluindo proprietário ou equipe responsável, políticas e parâmetros de autorização.
  - [`BotClient.GetOriginalWebhookMessage`](methods/botclient.md#botclientgetoriginalwebhookmessage): Recupera a mensagem inicial publicada por um webhook ou resposta de interação usando o identificador e o token do webhook, com suporte opcional a mensagens dentro de um tópico.
  - [`BotClient.GetPublicKeys`](methods/botclient.md#botclientgetpublickeys): Busca o conjunto de chaves públicas OAuth2 disponibilizadas pelo Discord para verificação criptográfica de tokens emitidos pela plataforma.
  - [`BotClient.GetStageInstance`](methods/botclient.md#botclientgetstageinstance): Consulta a sessão ativa de um canal de palco do servidor, trazendo o tema exibido ao público, o nível de privacidade e eventual evento agendado vinculado.
  - [`BotClient.GetSticker`](methods/botclient.md#botclientgetsticker): Busca os detalhes de uma figurinha do Discord pelo identificador global, seja de pacotes oficiais ou de servidores acessíveis ao bot.
  - [`BotClient.GetThreadMember`](methods/botclient.md#botclientgetthreadmember): Verifica a participação de um usuário em um tópico específico de canal, informando a data de entrada e, opcionalmente, os dados completos de membro no servidor.
  - [`BotClient.GetUser`](methods/botclient.md#botclientgetuser): Consulta o perfil público de uma conta do Discord pelo identificador de usuário, retornando nome de usuário, nome global, avatar e distintivos públicos.
  - [`BotClient.GetWebhook`](methods/botclient.md#botclientgetwebhook): Busca os dados de configuração de um webhook pelo identificador usando a autenticação do bot, preservando o token no retorno para gestão do canal.
  - [`BotClient.GetWebhookByToken`](methods/botclient.md#botclientgetwebhookbytoken): Consulta os dados de um webhook diretamente pelo identificador e pelo token secreto, sem exigir permissão administrativa do bot no servidor.
  - [`BotClient.GetWebhookMessage`](methods/botclient.md#botclientgetwebhookmessage): Busca uma mensagem específica publicada por um webhook usando o identificador da mensagem, o identificador do webhook e o token secreto, aceitando também o identificador do tópico quando aplicável.
  - [`BotClient.InviteResolve`](methods/botclient.md#botclientinviteresolve): Consulta os dados de um convite do Discord a partir do código, incluindo informações do servidor e do canal de destino, além de contagens aproximadas e data de expiração quando solicitadas.
  - [`BotClient.InviteRevoke`](methods/botclient.md#botclientinviterevoke): Revoga imediatamente um convite do Discord pelo código, inutilizando o link de forma definitiva para que ninguém mais entre no servidor por ele.
  - [`BotClient.JoinThread`](methods/botclient.md#botclientjointhread): Faz o bot entrar em um tópico já existente de um canal do Discord para acompanhar e responder às mensagens daquela conversa.
  - [`BotClient.KickMember`](methods/botclient.md#botclientkickmember): Expulsa um membro de um servidor do Discord, retirando o acesso imediatamente sem aplicar banimento permanente; a pessoa ainda pode voltar caso receba um novo convite.
  - [`BotClient.LeaveGuild`](methods/botclient.md#botclientleaveguild): Retira o bot de forma definitiva de um servidor do Discord, encerrando imediatamente seu acesso aos canais e mensagens até que um administrador o convide outra vez.
  - [`BotClient.LeaveThread`](methods/botclient.md#botclientleavethread): Remove o bot de um tópico de canal no Discord, interrompendo sua participação naquela conversa até que ele volte a entrar ou seja mencionado.
  - [`BotClient.ListApplicationCommands`](methods/botclient.md#botclientlistapplicationcommands): Lista os comandos globais cadastrados para uma aplicação do Discord, com opção de incluir os dicionários completos de tradução de cada comando.
  - [`BotClient.ListAutoModerationRules`](methods/botclient.md#botclientlistautomoderationrules): Lista todas as regras de moderação automática configuradas em um servidor do Discord.
  - [`BotClient.ListChannelInvites`](methods/botclient.md#botclientlistchannelinvites): Lista todos os convites ativos criados especificamente para um canal do Discord.
  - [`BotClient.ListChannelWebhooks`](methods/botclient.md#botclientlistchannelwebhooks): Lista os webhooks existentes em um canal do Discord.
  - [`BotClient.ListChannels`](methods/botclient.md#botclientlistchannels): Retorna todos os canais de um servidor do Discord em lista estruturada com identificador, nome, tipo, categoria e posição; se nenhum servidor for informado, descobre antes o servidor conectado ao bot.
  - [`BotClient.ListGuildApplicationCommandPermissions`](methods/botclient.md#botclientlistguildapplicationcommandpermissions): Lista as regras de permissão aplicadas aos comandos de uma aplicação dentro de um servidor específico do Discord.
  - [`BotClient.ListGuildApplicationCommands`](methods/botclient.md#botclientlistguildapplicationcommands): Lista os comandos de uma aplicação registrados exclusivamente em um servidor do Discord, com opção de incluir todas as traduções.
  - [`BotClient.ListGuildAuditLogEntries`](methods/botclient.md#botclientlistguildauditlogentries): Consulta os registros de auditoria de um servidor do Discord, permitindo filtrar por autor, tipo de ação e paginar resultados.
  - [`BotClient.ListGuildBans`](methods/botclient.md#botclientlistguildbans): Lista as contas banidas de um servidor do Discord, com suporte a paginação por identificador de usuário e limite por página.
  - [`BotClient.ListGuildChannels`](methods/botclient.md#botclientlistguildchannels): Obtém diretamente do Discord a lista bruta de todos os canais de um servidor.
  - [`BotClient.ListGuildEmojis`](methods/botclient.md#botclientlistguildemojis): Lista os emojis personalizados cadastrados em um servidor do Discord.
  - [`BotClient.ListGuildIntegrations`](methods/botclient.md#botclientlistguildintegrations): Lista as integrações externas vinculadas a um servidor do Discord.
  - [`BotClient.ListGuildInvites`](methods/botclient.md#botclientlistguildinvites): Lista todos os convites ativos disponíveis em um servidor do Discord, incluindo contagem de usos e canal de destino.
  - [`BotClient.ListGuildMembers`](methods/botclient.md#botclientlistguildmembers): Lista os membros de um servidor do Discord com paginação por identificador de usuário e controle da quantidade por página.
  - [`BotClient.ListGuildRoles`](methods/botclient.md#botclientlistguildroles): Lista todos os cargos cadastrados em um servidor do Discord, com nome, cor, posição na hierarquia e permissões.
  - [`BotClient.ListGuildScheduledEventUsers`](methods/botclient.md#botclientlistguildscheduledeventusers): Lista os usuários interessados ou inscritos em um evento agendado de um servidor do Discord, com paginação e opção de trazer os dados de membro.
  - [`BotClient.ListGuildScheduledEvents`](methods/botclient.md#botclientlistguildscheduledevents): Lista os eventos agendados de um servidor do Discord, podendo incluir a contagem de pessoas interessadas em cada programação.
  - [`BotClient.ListGuildStickers`](methods/botclient.md#botclientlistguildstickers): Lista as figurinhas personalizadas cadastradas em um servidor do Discord.
  - [`BotClient.ListGuildTemplates`](methods/botclient.md#botclientlistguildtemplates): Lista os modelos de servidor salvos em um servidor do Discord, usados para replicar a estrutura de canais e cargos.
  - [`BotClient.ListGuildVoiceRegions`](methods/botclient.md#botclientlistguildvoiceregions): Consulta as regiões de voz liberadas para um servidor específico do Discord, incluindo opções exclusivas habilitadas para aquele servidor.
  - [`BotClient.ListMessageReactionsByEmoji`](methods/botclient.md#botclientlistmessagereactionsbyemoji): Lista os usuários que reagiram com um determinado emoji em uma mensagem de um canal do Discord, com suporte a paginação.
  - [`BotClient.ListMessages`](methods/botclient.md#botclientlistmessages): Busca uma única página de mensagens de um canal do Discord, permitindo navegar antes, depois ou em torno de uma mensagem de referência.
  - [`BotClient.ListMyGuilds`](methods/botclient.md#botclientlistmyguilds): Lista os servidores em que o bot está conectado, com opção de paginação e contagem aproximada de membros. Operação marcada como obsoleta na integração, que recomenda consultar diretamente o servidor conectado.
  - [`BotClient.ListMyPrivateArchivedThreads`](methods/botclient.md#botclientlistmyprivatearchivedthreads): Recupera as threads privadas arquivadas de um canal nas quais o próprio bot participou, com filtro opcional de limite e ponto de corte.
  - [`BotClient.ListPinnedMessages`](methods/botclient.md#botclientlistpinnedmessages): Lista todas as mensagens atualmente fixadas em um canal do Discord.
  - [`BotClient.ListPrivateArchivedThreads`](methods/botclient.md#botclientlistprivatearchivedthreads): Lista todas as threads privadas arquivadas de um canal do Discord, mesmo aquelas em que o bot não entrou, exigindo permissão de gerenciamento de threads.
  - [`BotClient.ListPublicArchivedThreads`](methods/botclient.md#botclientlistpublicarchivedthreads): Lista as threads públicas arquivadas de um canal do Discord, com suporte a paginação por data ou identificador.
  - [`BotClient.ListStickerPacks`](methods/botclient.md#botclientliststickerpacks): Consulta o catálogo global de pacotes de figurinhas padrão disponibilizados pelo Discord.
  - [`BotClient.ListThreadMembers`](methods/botclient.md#botclientlistthreadmembers): Lista os participantes vinculados a uma thread do Discord, podendo trazer os dados completos de cada membro no servidor.
  - [`BotClient.ListVoiceRegions`](methods/botclient.md#botclientlistvoiceregions): Retorna a lista geral de regiões de voz suportadas pelo Discord para configuração de canais.
  - [`BotClient.OpenThread`](methods/botclient.md#botclientopenthread): Abre uma nova thread em um canal do Discord ou acoplada a uma mensagem existente, validando regras de tipo e limites antes do envio. Threads públicas e de fórum ficam visíveis a todos com acesso ao canal, enquanto threads privadas ficam restritas a convidados e moderadores.
  - [`BotClient.PinMessage`](methods/botclient.md#botclientpinmessage): Fixa uma mensagem existente na área de avisos fixados de um canal do Discord, deixando o conteúdo em destaque para quem lê o canal. A escrita não é repetida automaticamente.
  - [`BotClient.PreviewPruneGuild`](methods/botclient.md#botclientpreviewpruneguild): Simula uma limpeza de membros inativos em um servidor e informa quantas contas seriam removidas conforme o número de dias e os cargos selecionados, sem expulsar ninguém.
  - [`BotClient.PruneGuild`](methods/botclient.md#botclientpruneguild): Remove definitivamente do servidor os membros inativos pelo intervalo de dias configurado, podendo incluir cargos específicos. A expulsão é irreversível, retira o acesso dessas pessoas ao servidor e não tem retentativa automática.
  - [`BotClient.PurgeMessages`](methods/botclient.md#botclientpurgemessages): Apaga permanentemente entre 2 e 100 mensagens únicas com menos de 14 dias de um canal do Discord. Elimina identificadores repetidos antes de checar o mínimo, exige confirmação explícita e nunca repete a exclusão automaticamente.
  - [`BotClient.PutGuildsOnboarding`](methods/botclient.md#botclientputguildsonboarding): Substitui a configuração do fluxo de boas-vindas de um servidor do Discord, definindo se fica ativo, o modo de operação, as perguntas exibidas e os canais iniciais para novos membros. A alteração vale imediatamente e não tem repetição automática.
  - [`BotClient.ReadChannelHistory`](methods/botclient.md#botclientreadchannelhistory): Percorre automaticamente várias páginas de mensagens de um canal ou thread e devolve o histórico ordenado da mensagem mais antiga para a mais recente. Sem a permissão de histórico ou acesso ao conteúdo de mensagens, o texto pode vir vazio.
  - [`BotClient.RemoveChannel`](methods/botclient.md#botclientremovechannel): Apaga permanentemente um canal do Discord junto com todo o seu histórico de mensagens e permissões, sem chance de restauração. Exige confirmação explícita e nunca repete a chamada automaticamente.
  - [`BotClient.RemoveGuild`](methods/botclient.md#botclientremoveguild): Exclui permanentemente um servidor inteiro do Discord, destruindo canais, cargos, mensagens e vínculos de membros sem possibilidade de recuperação. Exige confirmação explícita, repetição exata do identificador do servidor e nunca faz retentativa automática.
  - [`BotClient.ReorderGuildRoles`](methods/botclient.md#botclientreorderguildroles): Altera a posição hierárquica dos cargos dentro de um servidor do Discord, com opção de gravar o motivo no log de auditoria. A nova hierarquia entra em vigor imediatamente e a escrita não sofre repetição automática.
  - [`BotClient.ReplyMessage`](methods/botclient.md#botclientreplymessage): Publica uma resposta vinculada a uma mensagem específica em um canal do Discord como o bot, ficando visível a todos que podem ler o canal. Por padrão não notifica o autor da mensagem original nem dispara menções gerais ou de cargo, e nunca repete o envio automaticamente.
  - [`BotClient.SearchGuildMembers`](methods/botclient.md#botclientsearchguildmembers): Procura membros de um servidor cujo nome de usuário ou apelido comece com o texto informado, respeitando o limite de resultados escolhido.
  - [`BotClient.SearchGuildMessages`](methods/botclient.md#botclientsearchguildmessages): Pesquisa mensagens em um servidor do Discord filtrando por texto, autores, canais, faixa de identificadores e ordem de classificação.
  - [`BotClient.SendDirectMessage`](methods/botclient.md#botclientsenddirectmessage): Abre ou recupera o canal privado individual com um usuário e envia uma mensagem direta visível apenas para o bot e o destinatário. Exige uma aplicação própria do Discord conectada, pois mensagens diretas não funcionam no bot gerenciado pelo Composio.
  - [`BotClient.SendMessage`](methods/botclient.md#botclientsendmessage): Publica uma mensagem de texto e cartões ricos como bot em um canal ou tópico do Discord. O conteúdo fica visível imediatamente para todos os membros com permissão de leitura naquele canal, com menções silenciadas por padrão para evitar notificações acidentais.
  - [`BotClient.SendWebhook`](methods/botclient.md#botclientsendwebhook): Envia uma mensagem, cartões ricos ou enquete por meio de um webhook oficial do Discord. A publicação aparece no canal vinculado ao webhook (ou no tópico informado) para todos os membros com acesso de leitura, podendo usar nome e avatar personalizados e protegendo o segredo do webhook contra vazamento em registros.
  - [`BotClient.SetChannelPermissionOverwrite`](methods/botclient.md#botclientsetchannelpermissionoverwrite): Define ou substitui as regras específicas de permissão de um cargo ou de um membro em um canal do servidor. A alteração entra em vigor imediatamente e pode liberar ou bloquear leitura, envio de mensagens e outras ações apenas naquele canal.
  - [`BotClient.SyncGuildTemplate`](methods/botclient.md#botclientsyncguildtemplate): Atualiza um modelo salvo do servidor para refletir a estrutura atual de canais, categorias e cargos. Quem criar novos servidores a partir desse modelo passará a receber a versão sincronizada.
  - [`BotClient.TestAuth`](methods/botclient.md#botclienttestauth): Verifica se as credenciais do bot configuradas no Composio estão válidas e ativas junto ao Discord, sem alterar nenhum recurso do servidor.
  - [`BotClient.TriggerTypingIndicator`](methods/botclient.md#botclienttriggertypingindicator): Exibe temporariamente o aviso de que o bot está digitando em um canal do Discord. O indicador fica visível por alguns segundos para quem acompanha o canal e desaparece assim que o bot publica uma mensagem.
  - [`BotClient.UnbanUserFromGuild`](methods/botclient.md#botclientunbanuserfromguild): Retira o banimento de um usuário em um servidor do Discord. O efeito é imediato na lista de banidos: a pessoa volta a poder ingressar no servidor caso receba ou utilize um convite válido, mas não é readicionada automaticamente.
  - [`BotClient.UnpinMessage`](methods/botclient.md#botclientunpinmessage): Remove uma mensagem da lista de mensagens fixadas de um canal do Discord. A mensagem continua intacta no histórico do canal e visível para os participantes, deixando apenas de aparecer nos destaques fixados.
  - [`BotClient.UpdateApplication`](methods/botclient.md#botclientupdateapplication): Atualiza os dados cadastrais de uma aplicação do Discord pelo identificador dela, como descrição, ícone, capa, etiquetas e endereços de interação. Ação marcada como obsoleta na documentação do conjunto de ferramentas do bot no Composio; dê preferência à ação substituta atual.
  - [`BotClient.UpdateApplicationCommand`](methods/botclient.md#botclientupdateapplicationcommand): Edita nome, descrição, opções, traduções ou permissões de um comando global da aplicação no Discord. Ação marcada como obsoleta no conjunto de ferramentas do bot; prefira atualizar comandos por servidor quando possível.
  - [`BotClient.UpdateApplicationUserRoleConnection`](methods/botclient.md#botclientupdateapplicationuserroleconnection): Atualiza o vínculo de conexão de cargo de uma aplicação para o perfil de usuário, ajustando o nome da plataforma externa, o nome de usuário exibido e metadados associados. Ação marcada como obsoleta no conjunto de ferramentas do bot no Composio.
  - [`BotClient.UpdateAutoModerationRule`](methods/botclient.md#botclientupdateautomoderationrule): Modifica uma regra de automoderação de um servidor do Discord, permitindo ativar ou pausar a regra, alterar filtros, ações automáticas e a lista de cargos ou canais isentos. A nova configuração passa a valer imediatamente sobre as mensagens e alterações de perfil avaliadas pelo servidor.
  - [`BotClient.UpdateChannel`](methods/botclient.md#botclientupdatechannel): Altera as configurações de um canal do Discord, como nome, descrição do assunto, modo lento, categoria pai, restrição de idade, limite de participantes em voz ou opções padrão de fórum e tópicos. As mudanças ficam visíveis imediatamente para todos os membros com acesso ao canal.
  - [`BotClient.UpdateGuild`](methods/botclient.md#botclientupdateguild): Modifica configurações gerais de um servidor do Discord, incluindo nome, descrição, idioma preferencial, nível de verificação, filtro de conteúdo, canais de sistema e regras ou imagens de identidade. As alterações afetam o servidor inteiro para todos os membros.
  - [`BotClient.UpdateGuildApplicationCommand`](methods/botclient.md#botclientupdateguildapplicationcommand): Atualiza nome, descrição, opções, traduções ou permissões de um comando de barra específico de um servidor no Discord. A mudança passa a aparecer no menu de comandos daquele servidor para quem tem permissão de uso.
  - [`BotClient.UpdateGuildEmoji`](methods/botclient.md#botclientupdateguildemoji): Renomeia um emoji personalizado do servidor ou altera a lista de cargos autorizados a utilizá-lo. A atualização muda imediatamente como o emoji aparece no seletor e quem pode enviá-lo nas conversas.
  - [`BotClient.UpdateGuildMember`](methods/botclient.md#botclientupdateguildmember): Modifica atributos de um membro dentro de um servidor do Discord, como apelido, conjunto completo de cargos, silenciamento ou ensurdecimento em canais de voz, transferência para outro canal de voz ou castigo temporário. As alterações aplicam efeito imediato de acesso e moderação sobre o membro.
  - [`BotClient.UpdateGuildRole`](methods/botclient.md#botclientupdateguildrole): Altera nome, cor, destaque na lista de membros, permissão de menção, ícone ou permissões de um cargo existente no servidor. As novas permissões e a aparência atualizada passam a valer de imediato para todos os membros que possuem esse cargo.
  - [`BotClient.UpdateGuildScheduledEvent`](methods/botclient.md#botclientupdateguildscheduledevent): Edita um evento agendado do servidor no Discord, permitindo mudar título, descrição, horários de início e fim, canal, local externo, capa ou estado do evento (como iniciar, concluir ou cancelar). As alterações ficam visíveis no calendário de eventos do servidor para os membros.
  - [`BotClient.UpdateGuildSticker`](methods/botclient.md#botclientupdateguildsticker): Atualiza o nome, a descrição ou o emoji de referência de uma figurinha personalizada do servidor. Os novos dados aparecem imediatamente no seletor e na busca de figurinhas para os membros do servidor.
  - [`BotClient.UpdateGuildTemplate`](methods/botclient.md#botclientupdateguildtemplate): Altera o nome ou a descrição de um modelo de servidor já existente no Discord sem sincronizar novamente a estrutura de canais e cargos. Os novos textos aparecem para quem abrir o link do modelo.
  - [`BotClient.UpdateGuildWelcomeScreen`](methods/botclient.md#botclientupdateguildwelcomescreen): Ativa, desativa ou edita a tela de boas-vindas de um servidor comunitário, definindo o texto de apresentação e os canais destacados para recém-chegados. A nova tela passa a ser exibida imediatamente a quem entra no servidor.
  - [`BotClient.UpdateGuildWidgetSettings`](methods/botclient.md#botclientupdateguildwidgetsettings): Habilita ou desabilita o widget público do servidor no Discord e define qual canal será usado para gerar o convite exibido no widget. Quando ativo, o resumo do servidor fica acessível publicamente para incorporação externa.
  - [`BotClient.UpdateMessage`](methods/botclient.md#botclientupdatemessage): Edita o texto, cartões ricos, componentes interativos, anexos mantidos ou opções de exibição de uma mensagem já publicada pelo bot em um canal. A versão editada substitui o conteúdo anterior na hora para todos os membros que visualizam o canal, exibindo o selo de editada.
  - [`BotClient.UpdateMyApplication`](methods/botclient.md#botclientupdatemyapplication): Atualiza os metadados da própria aplicação autenticada do bot no Discord, como descrição, ícone, capa, etiquetas e endereços de interação. O Composio sinaliza esta ação como descontinuada e recomenda migrar para a alternativa vigente.
  - [`BotClient.UpdateMyGuildMember`](methods/botclient.md#botclientupdatemyguildmember): Altera o apelido do próprio bot dentro de um servidor específico do Discord, sem modificar o nome global da conta em outros servidores. Todos os membros daquele servidor passam a ver o novo apelido na lista lateral e nas mensagens publicadas pelo bot.
  - [`BotClient.UpdateMyUser`](methods/botclient.md#botclientupdatemyuser): Atualiza o nome de usuário ou a foto de perfil global da conta do bot no Discord, refletindo a alteração para todos os servidores onde ele está instalado. Ação marcada como obsoleta na documentação do Composio; prefira a alternativa atual recomendada quando disponível.
  - [`BotClient.UpdateOriginalWebhookMessage`](methods/botclient.md#botclientupdateoriginalwebhookmessage): Edita a mensagem inicial publicada por um webhook ou resposta de interação, permitindo trocar texto, cartões incorporados, botões, anexos e regras de menção. Quem acompanha o canal ou tópico onde a publicação original aparece passa a ver o conteúdo revisado imediatamente.
  - [`BotClient.UpdateSelfVoiceState`](methods/botclient.md#botclientupdateselfvoicestate): Altera o estado de voz do próprio bot em um canal de palco de um servidor, podendo silenciá-lo, liberar a fala ou registrar um pedido para subir ao palco. Todos os participantes conectados naquele canal de palco percebem a mudança na hora.
  - [`BotClient.UpdateVoiceState`](methods/botclient.md#botclientupdatevoicestate): Modifica o estado de voz de outro membro em um canal de palco de um servidor, movendo a pessoa para a plateia silenciada ou convidando-a para falar no palco. A mudança altera imediatamente o estado do microfone daquele participante para todos que ouvem o canal.
  - [`BotClient.UpdateWebhook`](methods/botclient.md#botclientupdatewebhook): Altera o nome padrão, a imagem de avatar ou o canal de destino de um webhook usando as permissões do bot no servidor. Quando o canal muda, todas as mensagens futuras disparadas por aquele webhook passam a aparecer para quem tem acesso ao novo canal.
  - [`BotClient.UpdateWebhookByToken`](methods/botclient.md#botclientupdatewebhookbytoken): Atualiza o nome padrão ou o avatar de um webhook autenticando com o identificador e o token do próprio webhook, sem depender de permissões do bot no servidor e sem trocar o canal vinculado.
  - [`BotClient.UpdateWebhookMessage`](methods/botclient.md#botclientupdatewebhookmessage): Edita uma mensagem específica já publicada por um webhook, substituindo texto, cartões incorporados, componentes interativos, anexos ou regras de menção. Todos os membros com acesso ao canal ou tópico passam a ver a mensagem corrigida no lugar da anterior.
  - [`BotClient.Version`](methods/botclient.md#botclientversion): Informa a versão do conjunto de ferramentas de bot do Discord no Composio que está fixada na instância atual do cliente.
- [UserClient](methods/userclient.md)
  - [`UserClient.ConsumeEntitlement`](methods/userclient.md#userclientconsumeentitlement): Marca um benefício ou item consumível de uma aplicação do Discord como utilizado, encerrando o saldo daquele direito de forma permanente e irreversível. Ação marcada como obsoleta na documentação do Composio; prefira a ação substituta quando disponível.
  - [`UserClient.DeleteTestEntitlement`](methods/userclient.md#userclientdeletetestentitlement): Exclui permanentemente um direito de teste vinculado a uma aplicação no Discord, revogando de imediato o acesso simulado sem possibilidade de recuperação. Ação marcada como obsoleta na documentação do Composio; use a alternativa atual quando disponível.
  - [`UserClient.DeleteUserApplicationRoleConnection`](methods/userclient.md#userclientdeleteuserapplicationroleconnection): Apaga permanentemente o vínculo de cargo conectado de uma aplicação para o usuário autenticado, limpando os metadados exibidos no perfil e removendo a elegibilidade para cargos vinculados nos servidores que dependem dessa integração.
  - [`UserClient.EditApplicationCommandPermissions`](methods/userclient.md#userclienteditapplicationcommandpermissions): Substitui a lista de permissões de um comando de aplicação em um servidor específico, definindo quais cargos, canais ou membros podem acioná-lo. As novas regras entram em vigor imediatamente para quem tenta usar o comando no servidor.
  - [`UserClient.GetApplicationCommandPermissions`](methods/userclient.md#userclientgetapplicationcommandpermissions): Consulta as regras de permissão configuradas para um comando específico de uma aplicação dentro de um servidor, exibindo quais cargos, canais ou membros estão autorizados ou bloqueados.
  - [`UserClient.GetBatchApplicationCommandPermissions`](methods/userclient.md#userclientgetbatchapplicationcommandpermissions): Busca de uma só vez as regras de permissão de todos os comandos de uma aplicação dentro de um servidor, sem alterar nenhuma configuração existente.
  - [`UserClient.GetCurrentUserApplicationEntitlements`](methods/userclient.md#userclientgetcurrentuserapplicationentitlements): Lista os direitos de compra e assinaturas do usuário autenticado em uma aplicação do Discord, aceitando filtros por servidor, itens específicos, paginação e omissão de registros encerrados ou excluídos.
  - [`UserClient.GetGateway`](methods/userclient.md#userclientgetgateway): Consulta o endereço WebSocket oficial do gateway do Discord informado pela API, sem abrir conexão em tempo real nem alterar recursos da conta.
  - [`UserClient.GetGuildTemplate`](methods/userclient.md#userclientgetguildtemplate): Recupera os detalhes de um modelo de servidor do Discord a partir do código informado, incluindo a estrutura de canais, cargos e ajustes salvos no modelo.
  - [`UserClient.GetGuildWidget`](methods/userclient.md#userclientgetguildwidget): Consulta os dados públicos do widget de um servidor do Discord, trazendo o nome do servidor, o link de convite instantâneo quando habilitado, os canais de voz expostos e os membros online visíveis.
  - [`UserClient.GetGuildWidgetPNG`](methods/userclient.md#userclientgetguildwidgetpng): Obtém a imagem PNG do selo de widget de um servidor do Discord no estilo visual escolhido, pronta para exibição em páginas públicas ou documentação.
  - [`UserClient.GetInvite`](methods/userclient.md#userclientgetinvite): Consulta os detalhes de um convite do Discord pelo código informado usando a ação antiga, marcada como descontinuada.
  - [`UserClient.GetMyGuildMember`](methods/userclient.md#userclientgetmyguildmember): Busca os dados de associação da conta autenticada em um servidor específico do Discord.
  - [`UserClient.GetMyOAuth2Authorization`](methods/userclient.md#userclientgetmyoauth2authorization): Obtém os detalhes da autorização OAuth2 ativa para o usuário conectado no Discord.
  - [`UserClient.GetMyUser`](methods/userclient.md#userclientgetmyuser): Recupera o perfil da conta de usuário autenticada via OAuth2 no Discord.
  - [`UserClient.GetOpenIDConnectUserInfo`](methods/userclient.md#userclientgetopenidconnectuserinfo): Consulta as declarações de identidade do usuário autenticado no formato OpenID Connect.
  - [`UserClient.GetPublicKeys`](methods/userclient.md#userclientgetpublickeys): Obtém o conjunto de chaves públicas publicado pelo Discord para verificação criptográfica.
  - [`UserClient.GetSKUSubscription`](methods/userclient.md#userclientgetskusubscription): Busca uma assinatura específica vinculada a um item de venda de aplicação no Discord.
  - [`UserClient.GetUser`](methods/userclient.md#userclientgetuser): Consulta os dados públicos de um usuário do Discord a partir do identificador numérico.
  - [`UserClient.GetUserApplicationRoleConnection`](methods/userclient.md#userclientgetuserapplicationroleconnection): Lê a conexão de cargo vinculado do usuário autenticado para uma aplicação do Discord.
  - [`UserClient.InviteResolve`](methods/userclient.md#userclientinviteresolve): Resolve um código ou link de convite do Discord para obter os dados do servidor e do canal de destino.
  - [`UserClient.LeaveGuild`](methods/userclient.md#userclientleaveguild): Remove a conta de usuário autenticada de um servidor do Discord usando a ação antiga, marcada como descontinuada.
  - [`UserClient.ListGuilds`](methods/userclient.md#userclientlistguilds): Percorre automaticamente as páginas de servidores dos quais o usuário autenticado participa.
  - [`UserClient.ListMyConnections`](methods/userclient.md#userclientlistmyconnections): Lista as contas de terceiros vinculadas ao perfil do usuário autenticado no Discord.
  - [`UserClient.ListMyGuilds`](methods/userclient.md#userclientlistmyguilds): Busca uma única página de servidores nos quais o usuário autenticado está presente.
  - [`UserClient.ListSKUSubscriptions`](methods/userclient.md#userclientlistskusubscriptions): Lista as assinaturas vinculadas a um item de venda específico no Discord.
  - [`UserClient.ListStickerPacks`](methods/userclient.md#userclientliststickerpacks): Consulta o catálogo de pacotes de figurinhas padrão disponíveis no Discord.
  - [`UserClient.ModifyCurrentUser`](methods/userclient.md#userclientmodifycurrentuser): Altera nome de usuário ou avatar da conta autenticada usando a ação antiga, marcada como descontinuada.
  - [`UserClient.UpdateUserApplicationRoleConnection`](methods/userclient.md#userclientupdateuserapplicationroleconnection): Atualiza o nome de plataforma, o identificador externo e os metadados da conexão de cargo vinculado do usuário.
  - [`UserClient.Version`](methods/userclient.md#userclientversion): Informa a versão do conjunto de ferramentas de usuário do Discord configurada neste cliente.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewBotClient`](#newbotclient): Cria um cliente tipado para executar ações de bot no Discord sobre uma conexão Composio já existente, aplicando a versão padrão e as opções informadas.
  - [`NewBotClientFromEnv`](#newbotclientfromenv): Inicializa a conexão com o Composio a partir das variáveis de ambiente e devolve um cliente de bot do Discord configurado, permitindo sobrescrever conta conectada, usuário e versão por opções explícitas.
  - [`NewSecret`](#newsecret): Protege uma credencial sensível, como um token ou endereço de webhook do Discord, removendo espaços nas extremidades e impedindo que o conteúdo real apareça em logs, formatação de texto ou serialização JSON.
  - [`NewUserClient`](#newuserclient): Cria um cliente tipado para executar ações no Discord em nome de um usuário autenticado via OAuth2, reaproveitando uma conexão Composio já configurada.
  - [`NewUserClientFromEnv`](#newuserclientfromenv): Cria a conexão com o Composio usando as variáveis de ambiente e devolve um cliente de usuário OAuth2 do Discord configurado, respeitando opções explícitas passadas na chamada acima das variáveis de ambiente.
  - [`WithBotConnectedAccountID`](#withbotconnectedaccountid): Define o identificador padrão da conta conectada no Composio para todas as ações executadas pelo cliente de bot.
  - [`WithBotUserID`](#withbotuserid): Define o identificador padrão do usuário final no Composio enviado nas chamadas do cliente de bot.
  - [`WithBotVersion`](#withbotversion): Sobrescreve a versão padrão fixada do conjunto de ferramentas de bot do Discord no Composio.
  - [`WithUserConnectedAccountID`](#withuserconnectedaccountid): Define o identificador padrão da conta conectada no Composio para as chamadas OAuth2 do cliente de usuário.
  - [`WithUserUserID`](#withuseruserid): Define o identificador padrão do usuário final no Composio para as chamadas OAuth2 do cliente de usuário.
  - [`WithUserVersion`](#withuserversion): Sobrescreve a versão padrão fixada do conjunto de ferramentas de usuário do Discord no Composio.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Funções auxiliares

### NewBotClient

Cria um cliente tipado para executar ações de bot no Discord sobre uma conexão Composio já existente, aplicando a versão padrão e as opções informadas.

**Quando usar:** Ao reaproveitar uma única conexão Composio configurada manualmente entre múltiplos serviços ou quando as credenciais não vêm de variáveis de ambiente.

```go
func NewBotClient(base *composio.Client, opts ...BotOption) (*BotClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Conexão base já inicializada do Composio que executará as chamadas das ações de bot. |
| `opts` | `...BotOption` | Não | Opções adicionais para definir conta conectada, identificador de usuário ou versão específica da integração de bot. |

**Retorno:** `(*BotClient, error)`. Devolve o cliente de bot pronto para uso e um eventual erro caso a conexão base ou alguma opção seja inválida.

**Erros para tratar:**

- `error`: Retornado quando a conexão base é nula, alguma opção passada é nula ou uma opção recebe valor em branco.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
botClient, err := discord.NewBotClient(cc, discord.WithBotConnectedAccountID("ca_exemplo_bot"))
if err != nil {
	return err
}
fmt.Println(botClient.Version())
```

### NewBotClientFromEnv

Inicializa a conexão com o Composio a partir das variáveis de ambiente e devolve um cliente de bot do Discord configurado, permitindo sobrescrever conta conectada, usuário e versão por opções explícitas.

**Quando usar:** Na inicialização padrão de servidores, workers ou rotinas automatizadas que carregam as credenciais do Composio diretamente do ambiente.

```go
func NewBotClientFromEnv(opts ...BotOption) (*BotClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...BotOption` | Não | Opções opcionais que complementam ou têm prioridade sobre as variáveis de ambiente do bot. |

**Retorno:** `(*BotClient, error)`. Devolve o cliente de bot pronto para uso e um eventual erro se faltarem variáveis obrigatórias ou se alguma opção falhar na validação.

**Erros para tratar:**

- `error`: Retornado se a inicialização do Composio pelo ambiente falhar ou se alguma opção explícita for inválida.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv(discord.WithBotConnectedAccountID("ca_exemplo_bot"))
if err != nil {
	return err
}
fmt.Println(botClient.Version())
```

### NewSecret

Protege uma credencial sensível, como um token ou endereço de webhook do Discord, removendo espaços nas extremidades e impedindo que o conteúdo real apareça em logs, formatação de texto ou serialização JSON.

**Quando usar:** Ao carregar um segredo de configuração ou cofre e precisar trafegá-lo entre funções sem correr o risco de imprimi-lo acidentalmente.

```go
func NewSecret(v string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `string` | Sim | Valor sensível em texto puro a ser protegido; espaços no início e no fim são removidos automaticamente. |

**Retorno:** `Secret`. Devolve o valor encapsulado, que sempre exibe um marcador oculto ao ser formatado e só revela o conteúdo original sob exposição explícita.

**Exemplo:**

```go
token := discord.NewSecret("whsec_exemplo_ficticio_123")
fmt.Println(token.String(), token.IsEmpty())
```

### NewUserClient

Cria um cliente tipado para executar ações no Discord em nome de um usuário autenticado via OAuth2, reaproveitando uma conexão Composio já configurada.

**Quando usar:** Quando a aplicação mantém uma instância compartilhada do cliente Composio e precisa acionar recursos vinculados à conta pessoal de um usuário.

```go
func NewUserClient(base *composio.Client, opts ...UserOption) (*UserClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Conexão base do Composio usada para enviar as requisições autenticadas do usuário. |
| `opts` | `...UserOption` | Não | Opções adicionais para informar conta conectada, identificador de usuário ou versão específica da integração. |

**Retorno:** `(*UserClient, error)`. Devolve o cliente de usuário configurado e um eventual erro caso a conexão base ou alguma opção seja inválida.

**Erros para tratar:**

- `error`: Retornado quando a conexão base é nula, alguma opção é nula ou algum valor configurado está vazio.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
userClient, err := discord.NewUserClient(cc, discord.WithUserConnectedAccountID("ca_exemplo_usuario"))
if err != nil {
	return err
}
fmt.Println(userClient.Version())
```

### NewUserClientFromEnv

Cria a conexão com o Composio usando as variáveis de ambiente e devolve um cliente de usuário OAuth2 do Discord configurado, respeitando opções explícitas passadas na chamada acima das variáveis de ambiente.

**Quando usar:** Em scripts, integrações internas ou painéis que atuam como usuário autenticado e recebem as configurações do Composio pelo ambiente.

```go
func NewUserClientFromEnv(opts ...UserOption) (*UserClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...UserOption` | Não | Opções opcionais que complementam ou substituem os valores carregados das variáveis de ambiente. |

**Retorno:** `(*UserClient, error)`. Devolve o cliente de usuário pronto para uso e um eventual erro se a configuração do ambiente ou das opções falhar.

**Erros para tratar:**

- `error`: Retornado quando as variáveis obrigatórias do Composio não estão definidas ou quando uma opção informada é inválida.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv(discord.WithUserConnectedAccountID("ca_exemplo_usuario"))
if err != nil {
	return err
}
fmt.Println(userClient.Version())
```

### WithBotConnectedAccountID

Define o identificador padrão da conta conectada no Composio para todas as ações executadas pelo cliente de bot.

**Quando usar:** Passe esta opção ao criar o cliente de bot quando você gerencia mais de uma conexão de bot no Composio e quer fixar qual conta será usada em cada chamada.

```go
func WithBotConnectedAccountID(id string) BotOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada de bot no Composio, sem espaços vazios. |

**Retorno:** `BotOption`. Uma opção de configuração para o construtor do cliente de bot; ela retorna erro durante a criação do cliente se o texto informado estiver vazio.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
botClient, err := discord.NewBotClient(cc, discord.WithBotConnectedAccountID("ca_bot_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(botClient.Version())
```

### WithBotUserID

Define o identificador padrão do usuário final no Composio enviado nas chamadas do cliente de bot.

**Quando usar:** Útil em aplicações multiusuário ou ambientes separados nos quais o Composio resolve a conexão do bot pelo identificador do usuário final.

```go
func WithBotUserID(id string) BotOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do usuário final registrado no Composio para a conexão do bot. |

**Retorno:** `BotOption`. Uma opção de configuração para o construtor do cliente de bot; ela falha na inicialização se o identificador vier em branco.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
botClient, err := discord.NewBotClient(cc, discord.WithBotUserID("org_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(botClient.Version())
```

### WithBotVersion

Sobrescreve a versão padrão fixada do conjunto de ferramentas de bot do Discord no Composio.

**Quando usar:** Aplique esta opção ao testar uma revisão mais recente ou fixar uma versão específica do catálogo de ações de bot sem alterar o padrão do pacote.

```go
func WithBotVersion(version string) BotOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Identificador da versão do conjunto de ferramentas de bot a fixar nas execuções. |

**Retorno:** `BotOption`. Uma opção de configuração para o construtor do cliente de bot; ela retorna erro na criação se a versão informada estiver vazia.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
botClient, err := discord.NewBotClient(cc, discord.WithBotVersion("20261116_00"))
if err != nil {
	return err
}
fmt.Println(botClient.Version())
```

### WithUserConnectedAccountID

Define o identificador padrão da conta conectada no Composio para as chamadas OAuth2 do cliente de usuário.

**Quando usar:** Use ao instanciar o cliente de usuário quando precisar apontar explicitamente para uma conexão OAuth2 específica entre várias contas cadastradas.

```go
func WithUserConnectedAccountID(id string) UserOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada OAuth2 do usuário no Composio. |

**Retorno:** `UserOption`. Uma opção de configuração para o construtor do cliente de usuário; ela rejeita valores vazios durante a criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
userClient, err := discord.NewUserClient(cc, discord.WithUserConnectedAccountID("ca_user_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(userClient.Version())
```

### WithUserUserID

Define o identificador padrão do usuário final no Composio para as chamadas OAuth2 do cliente de usuário.

**Quando usar:** Indicado quando cada pessoa da sua aplicação possui a própria conexão Discord no Composio e o cliente precisa enviar esse identificador em todas as execuções.

```go
func WithUserUserID(id string) UserOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do usuário final no Composio associado à conexão OAuth2. |

**Retorno:** `UserOption`. Uma opção de configuração para o construtor do cliente de usuário; ela retorna erro ao montar o cliente se o identificador estiver vazio.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
userClient, err := discord.NewUserClient(cc, discord.WithUserUserID("usr_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(userClient.Version())
```

### WithUserVersion

Sobrescreve a versão padrão fixada do conjunto de ferramentas de usuário do Discord no Composio.

**Quando usar:** Necessário quando você precisa validar ou travar uma revisão específica das ações OAuth2 de usuário diferente da versão padrão do SDK.

```go
func WithUserVersion(version string) UserOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Identificador da versão do conjunto de ferramentas de usuário a utilizar nas chamadas. |

**Retorno:** `UserOption`. Uma opção de configuração para o construtor do cliente de usuário; ela gera erro na inicialização se a versão estiver em branco.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
userClient, err := discord.NewUserClient(cc, discord.WithUserVersion("20261116_00"))
if err != nil {
	return err
}
fmt.Println(userClient.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultBotVersion` | `"20261116_00"` | Versão padrão fixada do toolkit discordbot no Composio usada pelo BotClient. |
| `DefaultUserVersion` | `"20261116_00"` | Versão padrão fixada do toolkit discord (OAuth2 de usuário) no Composio usada pelo UserClient. |
| `MaxAllowedMentionIDs` | `100` | Limite máximo de 100 identificadores em listas de usuários ou cargos permitidos em menções. |
| `MaxBulkBanUsers` | `200` | Limite máximo de 200 usuários em uma única operação de banimento em lote. |
| `MaxBulkDeleteMessages` | `100` | Limite máximo de 100 mensagens em uma exclusão em lote. |
| `MaxContentLength` | `2000` | Limite máximo de 2000 caracteres Unicode no texto de uma mensagem. |
| `MaxDeleteMessageSeconds` | `604800` | Janela máxima de 604800 segundos (7 dias) para apagar mensagens antigas ao banir um membro. |
| `MaxEmbedAuthorNameLength` | `256` | Limite máximo de 256 caracteres Unicode no nome do autor de um embed. |
| `MaxEmbedDescriptionLength` | `4096` | Limite máximo de 4096 caracteres Unicode na descrição de um embed. |
| `MaxEmbedFieldNameLength` | `256` | Limite máximo de 256 caracteres Unicode no título de um campo de embed. |
| `MaxEmbedFieldValueLength` | `1024` | Limite máximo de 1024 caracteres Unicode no valor de um campo de embed. |
| `MaxEmbedFields` | `25` | Quantidade máxima de 25 campos dentro de um mesmo embed. |
| `MaxEmbedFooterTextLength` | `2048` | Limite máximo de 2048 caracteres Unicode no texto de rodapé de um embed. |
| `MaxEmbedTitleLength` | `256` | Limite máximo de 256 caracteres Unicode no título de um embed. |
| `MaxEmbedTotalLength` | `6000` | Soma máxima de 6000 caracteres Unicode considerando todos os embeds de uma mesma mensagem. |
| `MaxEmbeds` | `10` | Limite máximo de 10 embeds enviados em uma única mensagem. |
| `MaxSlowmodeSeconds` | `21600` | Intervalo máximo de 21600 segundos (6 horas) para o modo lento de canais e threads. |
| `MaxThreadNameLength` | `100` | Limite máximo de 100 caracteres Unicode no nome de uma thread. |
| `MaxWebhookUsernameLength` | `80` | Limite máximo de 80 caracteres Unicode no nome personalizado de um webhook. |
| `MinBulkDeleteMessages` | `2` | Quantidade mínima de 2 mensagens exigida para exclusão em lote. |
| `SlugAddGroupDMUser` | `"DISCORDBOT_ADD_GROUP_DM_USER"` | Slug da ferramenta Composio para incluir um usuário em um grupo de mensagens diretas. |
| `SlugAddGuildMember` | `"DISCORDBOT_ADD_GUILD_MEMBER"` | Slug da ferramenta Composio para adicionar um membro a um servidor. |
| `SlugAddGuildMemberRole` | `"DISCORDBOT_ADD_GUILD_MEMBER_ROLE"` | Slug da ferramenta Composio para atribuir um cargo a um membro do servidor. |
| `SlugAddMyMessageReaction` | `"DISCORDBOT_ADD_MY_MESSAGE_REACTION"` | Slug da ferramenta Composio para reagir a uma mensagem com um emoji. |
| `SlugAddThreadMember` | `"DISCORDBOT_ADD_THREAD_MEMBER"` | Slug da ferramenta Composio para adicionar um usuário a uma thread. |
| `SlugBanUserFromGuild` | `"DISCORDBOT_BAN_USER_FROM_GUILD"` | Slug da ferramenta Composio para banir um usuário de um servidor. |
| `SlugBulkBanUsersFromGuild` | `"DISCORDBOT_BULK_BAN_USERS_FROM_GUILD"` | Slug da ferramenta Composio para banir vários usuários de um servidor em lote. |
| `SlugBulkDeleteMessages` | `"DISCORDBOT_BULK_DELETE_MESSAGES"` | Slug da ferramenta Composio para excluir várias mensagens de um canal em lote. |
| `SlugCreateApplicationCommand` | `"DISCORDBOT_CREATE_APPLICATION_COMMAND"` | Slug da ferramenta Composio para registrar um comando global da aplicação. |
| `SlugCreateAutoModerationRule` | `"DISCORDBOT_CREATE_AUTO_MODERATION_RULE"` | Slug da ferramenta Composio para criar uma regra de moderação automática. |
| `SlugCreateChannelInvite` | `"DISCORDBOT_CREATE_CHANNEL_INVITE"` | Slug da ferramenta Composio para gerar um convite de canal. |
| `SlugCreateDM` | `"DISCORDBOT_CREATE_DM"` | Slug da ferramenta Composio para abrir uma mensagem direta individual ou em grupo. |
| `SlugCreateGuild` | `"DISCORDBOT_CREATE_GUILD"` | Slug da ferramenta Composio para criar um novo servidor. |
| `SlugCreateGuildApplicationCommand` | `"DISCORDBOT_CREATE_GUILD_APPLICATION_COMMAND"` | Slug da ferramenta Composio para registrar um comando de aplicação em um servidor. |
| `SlugCreateGuildChannel` | `"DISCORDBOT_CREATE_GUILD_CHANNEL"` | Slug da ferramenta Composio para criar um canal em um servidor. |
| `SlugCreateGuildEmoji` | `"DISCORDBOT_CREATE_GUILD_EMOJI"` | Slug da ferramenta Composio para criar um emoji personalizado em um servidor. |
| `SlugCreateGuildFromTemplate` | `"DISCORDBOT_CREATE_GUILD_FROM_TEMPLATE"` | Slug da ferramenta Composio para criar um servidor a partir de um modelo. |
| `SlugCreateGuildRole` | `"DISCORDBOT_CREATE_GUILD_ROLE"` | Slug da ferramenta Composio para criar um cargo em um servidor. |
| `SlugCreateGuildScheduledEvent` | `"DISCORDBOT_CREATE_GUILD_SCHEDULED_EVENT"` | Slug da ferramenta Composio para agendar um evento em um servidor. |
| `SlugCreateGuildSticker` | `"DISCORDBOT_CREATE_GUILD_STICKER"` | Slug da ferramenta Composio para enviar uma figurinha personalizada para um servidor. |
| `SlugCreateGuildTemplate` | `"DISCORDBOT_CREATE_GUILD_TEMPLATE"` | Slug da ferramenta Composio para criar um modelo a partir de um servidor. |
| `SlugCreateInteractionResponse` | `"DISCORDBOT_CREATE_INTERACTION_RESPONSE"` | Slug da ferramenta Composio para responder a uma interação de usuário. |
| `SlugCreateMessage` | `"DISCORDBOT_CREATE_MESSAGE"` | Slug da ferramenta Composio para enviar uma mensagem em um canal. |
| `SlugCreateStageInstance` | `"DISCORDBOT_CREATE_STAGE_INSTANCE"` | Slug da ferramenta Composio para iniciar uma sessão em canal de palco. |
| `SlugCreateThread` | `"DISCORDBOT_CREATE_THREAD"` | Slug da ferramenta Composio para abrir uma thread em um canal. |
| `SlugCreateThreadFromMessage` | `"DISCORDBOT_CREATE_THREAD_FROM_MESSAGE"` | Slug da ferramenta Composio para criar uma thread a partir de uma mensagem. |
| `SlugCreateWebhook` | `"DISCORDBOT_CREATE_WEBHOOK"` | Slug da ferramenta Composio para criar um webhook em um canal. |
| `SlugCrosspostMessage` | `"DISCORDBOT_CROSSPOST_MESSAGE"` | Slug da ferramenta Composio para republicar uma mensagem de anúncios para seguidores. |
| `SlugDeleteAllMessageReactions` | `"DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS"` | Slug da ferramenta Composio para remover todas as reações de uma mensagem. |
| `SlugDeleteAllMessageReactionsByEmoji` | `"DISCORDBOT_DELETE_ALL_MESSAGE_REACTIONS_BY_EMOJI"` | Slug da ferramenta Composio para remover todas as reações de um emoji em uma mensagem. |
| `SlugDeleteApplicationCommand` | `"DISCORDBOT_DELETE_APPLICATION_COMMAND"` | Slug da ferramenta Composio para excluir um comando global da aplicação. |
| `SlugDeleteAutoModerationRule` | `"DISCORDBOT_DELETE_AUTO_MODERATION_RULE"` | Slug da ferramenta Composio para excluir uma regra de moderação automática. |
| `SlugDeleteChannel` | `"DISCORDBOT_DELETE_CHANNEL"` | Slug da ferramenta Composio para excluir um canal. |
| `SlugDeleteChannelPermissionOverwrite` | `"DISCORDBOT_DELETE_CHANNEL_PERMISSION_OVERWRITE"` | Slug da ferramenta Composio para remover uma sobrescrita de permissão de canal. |
| `SlugDeleteGroupDMUser` | `"DISCORDBOT_DELETE_GROUP_DM_USER"` | Slug da ferramenta Composio para remover um usuário de um grupo de mensagens diretas. |
| `SlugDeleteGuild` | `"DISCORDBOT_DELETE_GUILD"` | Slug da ferramenta do Composio para excluir um servidor do Discord. |
| `SlugDeleteGuildApplicationCommand` | `"DISCORDBOT_DELETE_GUILD_APPLICATION_COMMAND"` | Slug da ferramenta do Composio para remover um comando de aplicação de um servidor. |
| `SlugDeleteGuildEmoji` | `"DISCORDBOT_DELETE_GUILD_EMOJI"` | Slug da ferramenta do Composio para excluir um emoji personalizado de um servidor. |
| `SlugDeleteGuildIntegration` | `"DISCORDBOT_DELETE_GUILD_INTEGRATION"` | Slug da ferramenta do Composio para remover uma integração vinculada a um servidor. |
| `SlugDeleteGuildMember` | `"DISCORDBOT_DELETE_GUILD_MEMBER"` | Slug da ferramenta do Composio para expulsar um membro de um servidor. |
| `SlugDeleteGuildMemberRole` | `"DISCORDBOT_DELETE_GUILD_MEMBER_ROLE"` | Slug da ferramenta do Composio para retirar um cargo de um membro do servidor. |
| `SlugDeleteGuildRole` | `"DISCORDBOT_DELETE_GUILD_ROLE"` | Slug da ferramenta do Composio para excluir um cargo de um servidor. |
| `SlugDeleteGuildScheduledEvent` | `"DISCORDBOT_DELETE_GUILD_SCHEDULED_EVENT"` | Slug da ferramenta do Composio para cancelar e remover um evento agendado de um servidor. |
| `SlugDeleteGuildSticker` | `"DISCORDBOT_DELETE_GUILD_STICKER"` | Slug da ferramenta do Composio para apagar uma figurinha personalizada de um servidor. |
| `SlugDeleteGuildTemplate` | `"DISCORDBOT_DELETE_GUILD_TEMPLATE"` | Slug da ferramenta do Composio para excluir um modelo de servidor. |
| `SlugDeleteMessage` | `"DISCORDBOT_DELETE_MESSAGE"` | Slug da ferramenta do Composio para apagar uma mensagem em um canal. |
| `SlugDeleteMyMessageReaction` | `"DISCORDBOT_DELETE_MY_MESSAGE_REACTION"` | Slug da ferramenta do Composio para remover a reação do próprio bot em uma mensagem. |
| `SlugDeleteOriginalWebhookMessage` | `"DISCORDBOT_DELETE_ORIGINAL_WEBHOOK_MESSAGE"` | Slug da ferramenta do Composio para excluir a mensagem original de um webhook ou interação. |
| `SlugDeleteStageInstance` | `"DISCORDBOT_DELETE_STAGE_INSTANCE"` | Slug da ferramenta do Composio para encerrar uma instância de palco. |
| `SlugDeleteThreadMember` | `"DISCORDBOT_DELETE_THREAD_MEMBER"` | Slug da ferramenta do Composio para remover um participante de uma thread. |
| `SlugDeleteUserMessageReaction` | `"DISCORDBOT_DELETE_USER_MESSAGE_REACTION"` | Slug da ferramenta do Composio para retirar a reação de um usuário específico em uma mensagem. |
| `SlugDeleteWebhook` | `"DISCORDBOT_DELETE_WEBHOOK"` | Slug da ferramenta do Composio para excluir um webhook pelo identificador. |
| `SlugDeleteWebhookByToken` | `"DISCORDBOT_DELETE_WEBHOOK_BY_TOKEN"` | Slug da ferramenta do Composio para excluir um webhook usando o token secreto. |
| `SlugDeleteWebhookMessage` | `"DISCORDBOT_DELETE_WEBHOOK_MESSAGE"` | Slug da ferramenta do Composio para apagar uma mensagem enviada por webhook. |
| `SlugExecuteGitHubCompatibleWebhook` | `"DISCORDBOT_EXECUTE_GITHUB_COMPATIBLE_WEBHOOK"` | Slug da ferramenta do Composio para disparar um webhook do Discord com payload no formato do GitHub. |
| `SlugExecuteSlackCompatibleWebhook` | `"DISCORDBOT_EXECUTE_SLACK_COMPATIBLE_WEBHOOK"` | Slug da ferramenta do Composio para disparar um webhook do Discord com payload no formato do Slack. |
| `SlugExecuteWebhook` | `"DISCORDBOT_EXECUTE_WEBHOOK"` | Slug da ferramenta do Composio para publicar uma mensagem por meio de um webhook. |
| `SlugFollowChannel` | `"DISCORDBOT_FOLLOW_CHANNEL"` | Slug da ferramenta do Composio para seguir um canal de anúncios em outro canal. |
| `SlugGetActiveGuildThreads` | `"DISCORDBOT_GET_ACTIVE_GUILD_THREADS"` | Slug da ferramenta do Composio para listar as threads ativas de um servidor. |
| `SlugGetApplication` | `"DISCORDBOT_GET_APPLICATION"` | Slug da ferramenta do Composio para consultar os dados de uma aplicação. |
| `SlugGetApplicationCommand` | `"DISCORDBOT_GET_APPLICATION_COMMAND"` | Slug da ferramenta do Composio para buscar um comando global de uma aplicação. |
| `SlugGetApplicationRoleConnectionsMetadata` | `"DISCORDBOT_GET_APPLICATION_ROLE_CONNECTIONS_METADATA"` | Slug da ferramenta do Composio para ler os metadados de conexões de cargo de uma aplicação. |
| `SlugGetApplicationUserRoleConnection` | `"DISCORDBOT_GET_APPLICATION_USER_ROLE_CONNECTION"` | Slug da ferramenta do Composio para consultar a conexão de cargo de um usuário em uma aplicação. |
| `SlugGetAutoModerationRule` | `"DISCORDBOT_GET_AUTO_MODERATION_RULE"` | Slug da ferramenta do Composio para consultar uma regra de moderação automática de um servidor. |
| `SlugGetBotGateway` | `"DISCORDBOT_GET_BOT_GATEWAY"` | Slug da ferramenta do Composio para obter a URL autenticada de gateway do bot. |
| `SlugGetChannel` | `"DISCORDBOT_GET_CHANNEL"` | Slug da ferramenta do Composio para buscar os dados de um canal. |
| `SlugGetConnectedGuild` | `"DISCORDBOT_GET_CONNECTED_GUILD"` | Slug da ferramenta do Composio para consultar o servidor ligado à conexão ativa do bot. |
| `SlugGetGateway` | `"DISCORDBOT_GET_GATEWAY"` | Slug da ferramenta do Composio para consultar a URL pública de gateway do Discord. |
| `SlugGetGuild` | `"DISCORDBOT_GET_GUILD"` | Slug da ferramenta do Composio para buscar os detalhes de um servidor. |
| `SlugGetGuildApplicationCommand` | `"DISCORDBOT_GET_GUILD_APPLICATION_COMMAND"` | Slug da ferramenta do Composio para consultar um comando de aplicação de um servidor. |
| `SlugGetGuildApplicationCommandPermissions` | `"DISCORDBOT_GET_GUILD_APPLICATION_COMMAND_PERMISSIONS"` | Slug da ferramenta do Composio para buscar as permissões de um comando de aplicação em um servidor. |
| `SlugGetGuildBan` | `"DISCORDBOT_GET_GUILD_BAN"` | Slug da ferramenta do Composio para consultar o banimento de um usuário em um servidor. |
| `SlugGetGuildEmoji` | `"DISCORDBOT_GET_GUILD_EMOJI"` | Slug da ferramenta do Composio para buscar um emoji personalizado de um servidor. |
| `SlugGetGuildMember` | `"DISCORDBOT_GET_GUILD_MEMBER"` | Slug da ferramenta do Composio para consultar os dados de um membro de servidor. |
| `SlugGetGuildPreview` | `"DISCORDBOT_GET_GUILD_PREVIEW"` | Slug da ferramenta do Composio para obter a prévia pública de um servidor. |
| `SlugGetGuildScheduledEvent` | `"DISCORDBOT_GET_GUILD_SCHEDULED_EVENT"` | Slug da ferramenta do Composio para buscar detalhes de um evento agendado de um servidor. |
| `SlugGetGuildSticker` | `"DISCORDBOT_GET_GUILD_STICKER"` | Slug da ferramenta do Composio para consultar uma figurinha personalizada de um servidor. |
| `SlugGetGuildTemplate` | `"DISCORDBOT_GET_GUILD_TEMPLATE"` | Slug da ferramenta do Composio para consultar um modelo de servidor pelo código. |
| `SlugGetGuildVanityURL` | `"DISCORDBOT_GET_GUILD_VANITY_URL"` | Slug da ferramenta do Composio para buscar a URL personalizada de convite de um servidor. |
| `SlugGetGuildWebhooks` | `"DISCORDBOT_GET_GUILD_WEBHOOKS"` | Slug da ferramenta do Composio para listar os webhooks de um servidor. |
| `SlugGetGuildWelcomeScreen` | `"DISCORDBOT_GET_GUILD_WELCOME_SCREEN"` | Slug da ferramenta do Composio para consultar a tela de boas-vindas de um servidor. |
| `SlugGetGuildWidget` | `"DISCORDBOT_GET_GUILD_WIDGET"` | Slug da ferramenta do Composio para obter os dados JSON do widget de um servidor. |
| `SlugGetGuildWidgetPNG` | `"DISCORDBOT_GET_GUILD_WIDGET_PNG"` | Slug da ferramenta do Composio para baixar a imagem PNG do widget de um servidor. |
| `SlugGetGuildWidgetSettings` | `"DISCORDBOT_GET_GUILD_WIDGET_SETTINGS"` | Slug da ferramenta do Composio para consultar as configurações do widget de um servidor. |
| `SlugGetGuildsOnboarding` | `"DISCORDBOT_GET_GUILDS_ONBOARDING"` | Slug da ferramenta do Composio para buscar a configuração de onboarding de um servidor. |
| `SlugGetMessage` | `"DISCORDBOT_GET_MESSAGE"` | Slug da ferramenta do Composio para consultar uma mensagem específica em um canal. |
| `SlugGetMyApplication` | `"DISCORDBOT_GET_MY_APPLICATION"` | Slug da ferramenta do Composio para obter os dados da aplicação do bot autenticado. |
| `SlugGetMyOAuth2Application` | `"DISCORDBOT_GET_MY_OAUTH2_APPLICATION"` | Slug da ferramenta do Composio para consultar as informações OAuth2 da aplicação atual. |
| `SlugGetOriginalWebhookMessage` | `"DISCORDBOT_GET_ORIGINAL_WEBHOOK_MESSAGE"` | Slug da ferramenta do Composio para buscar a mensagem original de um webhook ou interação. |
| `SlugGetPublicKeys` | `"DISCORDBOT_GET_PUBLIC_KEYS"` | Slug da ferramenta do Composio para consultar as chaves públicas da plataforma. |
| `SlugGetStageInstance` | `"DISCORDBOT_GET_STAGE_INSTANCE"` | Slug da ferramenta do Composio para consultar a instância de palco ativa de um canal. |
| `SlugGetSticker` | `"DISCORDBOT_GET_STICKER"` | Slug da ferramenta do Composio para buscar uma figurinha específica pelo identificador. |
| `SlugGetThreadMember` | `"DISCORDBOT_GET_THREAD_MEMBER"` | Slug da ferramenta do Composio para consultar um participante específico de uma thread. |
| `SlugGetUser` | `"DISCORDBOT_GET_USER"` | Slug da ferramenta do Composio para obter os dados públicos de um usuário do Discord. |
| `SlugGetWebhook` | `"DISCORDBOT_GET_WEBHOOK"` | Slug da ferramenta do Composio para consultar um webhook pelo seu identificador. |
| `SlugGetWebhookByToken` | `"DISCORDBOT_GET_WEBHOOK_BY_TOKEN"` | Slug da ferramenta do Composio para consultar um webhook usando identificador e token. |
| `SlugGetWebhookMessage` | `"DISCORDBOT_GET_WEBHOOK_MESSAGE"` | Slug da ferramenta do Composio para ler uma mensagem enviada anteriormente por um webhook. |
| `SlugInviteResolve` | `"DISCORDBOT_INVITE_RESOLVE"` | Slug da ferramenta do Composio para resolver e consultar informações de um convite. |
| `SlugInviteRevoke` | `"DISCORDBOT_INVITE_REVOKE"` | Slug da ferramenta do Composio para revogar um convite existente. |
| `SlugJoinThread` | `"DISCORDBOT_JOIN_THREAD"` | Slug da ferramenta do Composio para fazer o bot entrar em uma thread. |
| `SlugLeaveGuild` | `"DISCORDBOT_LEAVE_GUILD"` | Slug da ferramenta do Composio para retirar o bot de um servidor. |
| `SlugLeaveThread` | `"DISCORDBOT_LEAVE_THREAD"` | Slug da ferramenta do Composio para remover o bot de uma thread. |
| `SlugListApplicationCommands` | `"DISCORDBOT_LIST_APPLICATION_COMMANDS"` | Slug da ferramenta do Composio para listar os comandos globais de uma aplicação. |
| `SlugListAutoModerationRules` | `"DISCORDBOT_LIST_AUTO_MODERATION_RULES"` | Slug da ferramenta do Composio para listar as regras de moderação automática de um servidor. |
| `SlugListChannelInvites` | `"DISCORDBOT_LIST_CHANNEL_INVITES"` | Slug da ferramenta do Composio para listar os convites de um canal. |
| `SlugListChannelWebhooks` | `"DISCORDBOT_LIST_CHANNEL_WEBHOOKS"` | Slug da ferramenta do Composio para listar os webhooks de um canal. |
| `SlugListGuildApplicationCommandPermissions` | `"DISCORDBOT_LIST_GUILD_APPLICATION_COMMAND_PERMISSIONS"` | Slug da ferramenta do Composio para listar as permissões dos comandos da aplicação em um servidor. |
| `SlugListGuildApplicationCommands` | `"DISCORDBOT_LIST_GUILD_APPLICATION_COMMANDS"` | Slug da ferramenta do Composio para listar os comandos da aplicação em um servidor específico. |
| `SlugListGuildAuditLogEntries` | `"DISCORDBOT_LIST_GUILD_AUDIT_LOG_ENTRIES"` | Slug da ferramenta do Composio para consultar entradas do log de auditoria de um servidor. |
| `SlugListGuildBans` | `"DISCORDBOT_LIST_GUILD_BANS"` | Slug da ferramenta do Composio para listar os usuários banidos de um servidor. |
| `SlugListGuildChannels` | `"DISCORDBOT_LIST_GUILD_CHANNELS"` | Slug da ferramenta do Composio para listar os canais de um servidor. |
| `SlugListGuildEmojis` | `"DISCORDBOT_LIST_GUILD_EMOJIS"` | Slug da ferramenta do Composio para listar os emojis personalizados de um servidor. |
| `SlugListGuildIntegrations` | `"DISCORDBOT_LIST_GUILD_INTEGRATIONS"` | Slug da ferramenta do Composio para listar as integrações de um servidor. |
| `SlugListGuildInvites` | `"DISCORDBOT_LIST_GUILD_INVITES"` | Slug da ferramenta do Composio para listar os convites ativos de um servidor. |
| `SlugListGuildMembers` | `"DISCORDBOT_LIST_GUILD_MEMBERS"` | Slug da ferramenta do Composio para listar os membros de um servidor. |
| `SlugListGuildRoles` | `"DISCORDBOT_LIST_GUILD_ROLES"` | Slug da ferramenta do Composio para listar os cargos de um servidor. |
| `SlugListGuildScheduledEventUsers` | `"DISCORDBOT_LIST_GUILD_SCHEDULED_EVENT_USERS"` | Slug da ferramenta do Composio para listar os usuários inscritos em um evento agendado. |
| `SlugListGuildScheduledEvents` | `"DISCORDBOT_LIST_GUILD_SCHEDULED_EVENTS"` | Slug da ferramenta do Composio para listar os eventos agendados de um servidor. |
| `SlugListGuildStickers` | `"DISCORDBOT_LIST_GUILD_STICKERS"` | Slug da ferramenta do Composio para listar as figurinhas de um servidor. |
| `SlugListGuildTemplates` | `"DISCORDBOT_LIST_GUILD_TEMPLATES"` | Slug da ferramenta do Composio para listar os modelos de um servidor. |
| `SlugListGuildVoiceRegions` | `"DISCORDBOT_LIST_GUILD_VOICE_REGIONS"` | Slug da ferramenta do Composio para listar as regiões de voz disponíveis para um servidor. |
| `SlugListMessageReactionsByEmoji` | `"DISCORDBOT_LIST_MESSAGE_REACTIONS_BY_EMOJI"` | Slug da ferramenta do Composio para listar os usuários que reagiram com um emoji a uma mensagem. |
| `SlugListMessages` | `"DISCORDBOT_LIST_MESSAGES"` | Slug da ferramenta do Composio para listar as mensagens de um canal. |
| `SlugListMyGuilds` | `"DISCORDBOT_LIST_MY_GUILDS"` | Slug da ferramenta do Composio para listar os servidores em que o bot está conectado. |
| `SlugListMyPrivateArchivedThreads` | `"DISCORDBOT_LIST_MY_PRIVATE_ARCHIVED_THREADS"` | Slug da ferramenta do Composio para listar as threads privadas arquivadas de que o bot participa. |
| `SlugListPinnedMessages` | `"DISCORDBOT_LIST_PINNED_MESSAGES"` | Slug da ferramenta do Composio para listar as mensagens fixadas em um canal. |
| `SlugListPrivateArchivedThreads` | `"DISCORDBOT_LIST_PRIVATE_ARCHIVED_THREADS"` | Slug da ferramenta do Composio para listar as threads privadas arquivadas de um canal. |
| `SlugListPublicArchivedThreads` | `"DISCORDBOT_LIST_PUBLIC_ARCHIVED_THREADS"` | Slug da ferramenta do Composio para listar as threads públicas arquivadas de um canal. |
| `SlugListStickerPacks` | `"DISCORDBOT_LIST_STICKER_PACKS"` | Slug da ferramenta do Composio para listar os pacotes de figurinhas padrão do Discord. |
| `SlugListThreadMembers` | `"DISCORDBOT_LIST_THREAD_MEMBERS"` | Slug da ferramenta do Composio para listar os membros de uma thread. |
| `SlugListVoiceRegions` | `"DISCORDBOT_LIST_VOICE_REGIONS"` | Slug da ferramenta do Composio para listar as regiões globais de voz do Discord. |
| `SlugPinMessage` | `"DISCORDBOT_PIN_MESSAGE"` | Slug da ferramenta do Composio para fixar uma mensagem em um canal. |
| `SlugPreviewPruneGuild` | `"DISCORDBOT_PREVIEW_PRUNE_GUILD"` | Slug da ferramenta do Composio para simular a remoção de membros inativos de um servidor. |
| `SlugPruneGuild` | `"DISCORDBOT_PRUNE_GUILD"` | Slug da ferramenta do Composio para remover membros inativos de um servidor. |
| `SlugPutGuildsOnboarding` | `"DISCORDBOT_PUT_GUILDS_ONBOARDING"` | Slug da ferramenta do Composio para atualizar a configuração de integração de novos membros de um servidor. |
| `SlugReorderGuildRoles` | `"DISCORDBOT_REORDER_GUILD_ROLES"` | Slug da ferramenta do Composio para reordenar os cargos de um servidor. |
| `SlugSearchGuildMembers` | `"DISCORDBOT_SEARCH_GUILD_MEMBERS"` | Slug da ferramenta do Composio para pesquisar membros em um servidor. |
| `SlugSearchGuildMessages` | `"DISCORDBOT_SEARCH_GUILD_MESSAGES"` | Slug da ferramenta do Composio para pesquisar mensagens em um servidor. |
| `SlugSetChannelPermissionOverwrite` | `"DISCORDBOT_SET_CHANNEL_PERMISSION_OVERWRITE"` | Slug da ferramenta do Composio para definir permissões específicas em um canal. |
| `SlugSyncGuildTemplate` | `"DISCORDBOT_SYNC_GUILD_TEMPLATE"` | Slug da ferramenta do Composio para sincronizar um modelo com o estado atual do servidor. |
| `SlugTestAuth` | `"DISCORDBOT_TEST_AUTH"` | Slug da ferramenta do Composio para verificar se a autenticação do bot está válida. |
| `SlugTriggerTypingIndicator` | `"DISCORDBOT_TRIGGER_TYPING_INDICATOR"` | Slug da ferramenta do Composio para exibir o indicador de digitação em um canal. |
| `SlugUnbanUserFromGuild` | `"DISCORDBOT_UNBAN_USER_FROM_GUILD"` | Slug da ferramenta do Composio para remover o banimento de um usuário em um servidor. |
| `SlugUnpinMessage` | `"DISCORDBOT_UNPIN_MESSAGE"` | Slug da ferramenta do Composio para desfixar uma mensagem de um canal. |
| `SlugUpdateApplication` | `"DISCORDBOT_UPDATE_APPLICATION"` | Slug da ferramenta do Composio para atualizar as propriedades da aplicação do bot. |
| `SlugUpdateApplicationCommand` | `"DISCORDBOT_UPDATE_APPLICATION_COMMAND"` | Slug da ferramenta do bot no Composio para atualizar um comando global de aplicação. |
| `SlugUpdateApplicationUserRoleConnection` | `"DISCORDBOT_UPDATE_APPLICATION_USER_ROLE_CONNECTION"` | Slug da ferramenta do bot no Composio para atualizar a conexão de cargo de um usuário em uma aplicação. |
| `SlugUpdateAutoModerationRule` | `"DISCORDBOT_UPDATE_AUTO_MODERATION_RULE"` | Slug da ferramenta do bot no Composio para editar uma regra de moderação automática do servidor. |
| `SlugUpdateChannel` | `"DISCORDBOT_UPDATE_CHANNEL"` | Slug da ferramenta do bot no Composio para alterar configurações de um canal. |
| `SlugUpdateGuild` | `"DISCORDBOT_UPDATE_GUILD"` | Slug da ferramenta do bot no Composio para atualizar dados e preferências de um servidor. |
| `SlugUpdateGuildApplicationCommand` | `"DISCORDBOT_UPDATE_GUILD_APPLICATION_COMMAND"` | Slug da ferramenta do bot no Composio para atualizar um comando de aplicação de servidor. |
| `SlugUpdateGuildEmoji` | `"DISCORDBOT_UPDATE_GUILD_EMOJI"` | Slug da ferramenta do bot no Composio para editar um emoji personalizado do servidor. |
| `SlugUpdateGuildMember` | `"DISCORDBOT_UPDATE_GUILD_MEMBER"` | Slug da ferramenta do bot no Composio para modificar atributos de um membro no servidor. |
| `SlugUpdateGuildRole` | `"DISCORDBOT_UPDATE_GUILD_ROLE"` | Slug da ferramenta do bot no Composio para editar propriedades e permissões de um cargo. |
| `SlugUpdateGuildScheduledEvent` | `"DISCORDBOT_UPDATE_GUILD_SCHEDULED_EVENT"` | Slug da ferramenta do bot no Composio para atualizar um evento agendado do servidor. |
| `SlugUpdateGuildSticker` | `"DISCORDBOT_UPDATE_GUILD_STICKER"` | Slug da ferramenta do bot no Composio para alterar uma figurinha do servidor. |
| `SlugUpdateGuildTemplate` | `"DISCORDBOT_UPDATE_GUILD_TEMPLATE"` | Slug da ferramenta do bot no Composio para editar nome ou descrição de um modelo de servidor. |
| `SlugUpdateGuildWelcomeScreen` | `"DISCORDBOT_UPDATE_GUILD_WELCOME_SCREEN"` | Slug da ferramenta do bot no Composio para configurar a tela de boas-vindas do servidor. |
| `SlugUpdateGuildWidgetSettings` | `"DISCORDBOT_UPDATE_GUILD_WIDGET_SETTINGS"` | Slug da ferramenta do bot no Composio para ajustar o widget público do servidor. |
| `SlugUpdateMessage` | `"DISCORDBOT_UPDATE_MESSAGE"` | Slug da ferramenta do bot no Composio para editar uma mensagem já publicada. |
| `SlugUpdateMyApplication` | `"DISCORDBOT_UPDATE_MY_APPLICATION"` | Slug da ferramenta do bot no Composio para atualizar os dados da própria aplicação. |
| `SlugUpdateMyGuildMember` | `"DISCORDBOT_UPDATE_MY_GUILD_MEMBER"` | Slug da ferramenta do bot no Composio para mudar o apelido do bot em um servidor. |
| `SlugUpdateMyUser` | `"DISCORDBOT_UPDATE_MY_USER"` | Slug da ferramenta do bot no Composio para editar o nome de usuário ou avatar do bot. |
| `SlugUpdateOriginalWebhookMessage` | `"DISCORDBOT_UPDATE_ORIGINAL_WEBHOOK_MESSAGE"` | Slug da ferramenta do bot no Composio para atualizar a mensagem original de um webhook. |
| `SlugUpdateSelfVoiceState` | `"DISCORDBOT_UPDATE_SELF_VOICE_STATE"` | Slug da ferramenta do bot no Composio para alterar o estado de voz do próprio bot em palco. |
| `SlugUpdateVoiceState` | `"DISCORDBOT_UPDATE_VOICE_STATE"` | Slug da ferramenta do bot no Composio para modificar o estado de voz de um usuário em palco. |
| `SlugUpdateWebhook` | `"DISCORDBOT_UPDATE_WEBHOOK"` | Slug da ferramenta do bot no Composio para editar um webhook pelo identificador. |
| `SlugUpdateWebhookByToken` | `"DISCORDBOT_UPDATE_WEBHOOK_BY_TOKEN"` | Slug da ferramenta do bot no Composio para editar um webhook autenticado por token. |
| `SlugUpdateWebhookMessage` | `"DISCORDBOT_UPDATE_WEBHOOK_MESSAGE"` | Slug da ferramenta do bot no Composio para atualizar uma mensagem enviada por webhook. |
| `SlugUserConsumeEntitlement` | `"DISCORD_CONSUME_ENTITLEMENT"` | Slug da ferramenta OAuth2 de usuário no Composio para marcar um direito de uso como consumido. |
| `SlugUserDeleteTestEntitlement` | `"DISCORD_DELETE_TEST_ENTITLEMENT"` | Slug da ferramenta OAuth2 de usuário no Composio para remover um direito de uso de teste. |
| `SlugUserDeleteUserApplicationRoleConnection` | `"DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION"` | Slug da ferramenta OAuth2 de usuário no Composio para excluir a conexão de cargo em uma aplicação. |
| `SlugUserEditApplicationCommandPermissions` | `"DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS"` | Slug da ferramenta OAuth2 de usuário no Composio para definir permissões de comando de aplicação no servidor. |
| `SlugUserGetApplicationCommandPermissions` | `"DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS"` | Slug da ferramenta OAuth2 de usuário no Composio para consultar permissões de um comando de aplicação. |
| `SlugUserGetBatchApplicationCommandPermissions` | `"DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS"` | Slug da ferramenta OAuth2 de usuário no Composio para consultar permissões de comandos em lote. |
| `SlugUserGetCurrentUserApplicationEntitlements` | `"DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS"` | Slug da ferramenta OAuth2 de usuário no Composio para listar os direitos de uso da conta autenticada. |
| `SlugUserGetGateway` | `"DISCORD_GET_GATEWAY"` | Slug da ferramenta OAuth2 de usuário no Composio para obter a URL do gateway do Discord. |
| `SlugUserGetGuildTemplate` | `"DISCORD_GET_GUILD_TEMPLATE"` | Slug da ferramenta OAuth2 de usuário no Composio para consultar um modelo de servidor. |
| `SlugUserGetGuildWidget` | `"DISCORD_GET_GUILD_WIDGET"` | Slug da ferramenta OAuth2 de usuário no Composio para ler os dados do widget de um servidor. |
| `SlugUserGetGuildWidgetPNG` | `"DISCORD_GET_GUILD_WIDGET_PNG"` | Slug da ferramenta OAuth2 de usuário no Composio para baixar o widget do servidor em PNG. |
| `SlugUserGetInvite` | `"DISCORD_GET_INVITE"` | Slug da ferramenta OAuth2 de usuário no Composio para consultar detalhes de um convite. |
| `SlugUserGetMyGuildMember` | `"DISCORD_GET_MY_GUILD_MEMBER"` | Slug da ferramenta OAuth2 de usuário no Composio para ler os dados do usuário como membro de um servidor. |
| `SlugUserGetMyOAuth2Authorization` | `"DISCORD_GET_MY_OAUTH2_AUTHORIZATION"` | Slug da ferramenta OAuth2 de usuário no Composio para inspecionar a autorização OAuth2 atual. |
| `SlugUserGetMyUser` | `"DISCORD_GET_MY_USER"` | Slug da ferramenta OAuth2 de usuário no Composio para consultar o perfil do usuário autenticado. |
| `SlugUserGetOpenIDConnectUserInfo` | `"DISCORD_GET_OPENID_CONNECT_USERINFO"` | Slug da ferramenta OAuth2 de usuário no Composio para obter dados OpenID Connect do usuário. |
| `SlugUserGetPublicKeys` | `"DISCORD_GET_PUBLIC_KEYS"` | Slug da ferramenta OAuth2 de usuário no Composio para buscar as chaves públicas do Discord. |
| `SlugUserGetSKUSubscription` | `"DISCORD_GET_SKU_SUBSCRIPTION"` | Slug da ferramenta OAuth2 de usuário no Composio para consultar uma assinatura de SKU. |
| `SlugUserGetUser` | `"DISCORD_GET_USER"` | Slug da ferramenta OAuth2 de usuário no Composio para consultar o perfil de um usuário pelo identificador. |
| `SlugUserGetUserApplicationRoleConnection` | `"DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION"` | Slug da ferramenta OAuth2 de usuário no Composio para ler a conexão de cargo do usuário em uma aplicação. |
| `SlugUserInviteResolve` | `"DISCORD_INVITE_RESOLVE"` | Slug da ferramenta OAuth2 de usuário no Composio para resolver um código ou link de convite. |
| `SlugUserLeaveGuild` | `"DISCORD_LEAVE_GUILD"` | Slug da ferramenta OAuth2 de usuário no Composio para sair de um servidor. |
| `SlugUserListMyConnections` | `"DISCORD_LIST_MY_CONNECTIONS"` | Slug da ferramenta OAuth2 de usuário no Composio para listar contas externas conectadas ao perfil. |
| `SlugUserListMyGuilds` | `"DISCORD_LIST_MY_GUILDS"` | Slug da ferramenta OAuth2 de usuário no Composio para listar os servidores da conta autenticada. |
| `SlugUserListSKUSubscriptions` | `"DISCORD_LIST_SKU_SUBSCRIPTIONS"` | Slug da ferramenta OAuth2 de usuário no Composio para listar assinaturas de um SKU. |
| `SlugUserListStickerPacks` | `"DISCORD_LIST_STICKER_PACKS"` | Slug da ferramenta OAuth2 de usuário no Composio para listar os pacotes oficiais de figurinhas. |
| `SlugUserModifyCurrentUser` | `"DISCORD_MODIFY_CURRENT_USER"` | Slug da ferramenta OAuth2 de usuário no Composio para editar nome de usuário ou avatar da conta autenticada. |
| `SlugUserUpdateUserApplicationRoleConnection` | `"DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION"` | Slug da ferramenta OAuth2 de usuário no Composio para atualizar a conexão de cargo em uma aplicação. |
| `TriggerNewMessage` | `"DISCORD_NEW_MESSAGE_TRIGGER"` | Slug do gatilho de sondagem do Composio disparado quando novas mensagens chegam ao Discord. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrActionResultUncertain` | Devolvido quando uma ação de escrita (como abrir thread ou criar DM) terminou sem devolver o identificador esperado. Confira o servidor ou canal no Discord antes de tentar novamente. |
| `ErrBulkBanPartial` | Devolvido por BulkBanMembers quando o Discord informa um ou mais usuários que falharam no banimento em lote. Leia BannedUsers e FailedUsers no BulkBanResult para tratar apenas quem falhou. |
| `ErrConfirmationRequired` | Devolvido por atalhos destrutivos de moderação ou exclusão (como banir, expulsar ou apagar canal/servidor) quando Confirm não está ligado. Marque Confirm como verdadeiro apenas após confirmar a ação. |
| `ErrMentionNotAllowed` | Devolvido quando o texto inclui @everyone, @here ou menção a cargo sem autorização explícita em AllowEveryone ou AllowRoles. Remova a menção ou habilite a permissão correspondente. |
| `ErrMessageResultUncertain` | Devolvido quando o envio de mensagem ou webhook terminou sem devolver o identificador da mensagem. Verifique o canal de destino no Discord antes de reenviar para evitar duplicidade. |
| `ErrProviderAPI` | Devolvido quando a própria API do Discord retorna erro durante a execução pelo Composio. Leia Code e Message no ProviderError para ajustar permissões ou identificadores. |
| `ErrRepeatedCursor` | Devolvido em leituras paginadas quando o Discord repete um cursor ou snowflake já solicitado na mesma chamada. Encerre a paginação e registre o erro. |
| `ErrUnrecognizedResponse` | Devolvido quando a ferramenta respondeu sucesso em um formato inesperado para o atalho. Inspecione Raw e LogID no resultado para ler a resposta original. |

