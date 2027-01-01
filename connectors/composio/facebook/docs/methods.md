# Referência de métodos do Facebook (Composio) SDK para Go

SDK da Promovaweb para você integrar o Facebook pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.AddPageLocation`](methods/client.md#clientaddpagelocation): Cadastra uma loja física nova ou vincula uma Página de filial já existente à Página matriz no Facebook, definindo endereço, telefone, horários e opções de retirada visíveis para quem busca unidades próximas.
  - [`Client.AssignPageAgency`](methods/client.md#clientassignpageagency): Libera o acesso de uma Página do Facebook para uma agência parceira no Gerenciador de Negócios, limitando o trabalho apenas às tarefas autorizadas. A mudança entra em vigor assim que a Meta confirma a solicitação.
  - [`Client.AssignPageTask`](methods/client.md#clientassignpagetask): Atribui tarefas específicas de operação na Página, como publicar posts, responder comentários ou ver métricas, a um integrante da equipe ou usuário de sistema dentro do Gerenciador de Negócios.
  - [`Client.BlockPageUsers`](methods/client.md#clientblockpageusers): Bloqueia perfis ou outras Páginas na sua Página do Facebook, impedindo imediatamente que essas contas publiquem comentários, reajam às postagens ou enviem mensagens no Messenger.
  - [`Client.ConfigureMessengerNLP`](methods/client.md#clientconfiguremessengernlp): Ativa, desativa ou ajusta o reconhecimento automático de idioma e intenções nas mensagens recebidas no bate-papo da Página, mudando como o atendimento interpreta frases de clientes.
  - [`Client.CreateAd`](methods/client.md#clientcreatead): Registra um anúncio novo na conta de anúncios conectando um criativo a um conjunto de anúncios. O anúncio nasce no estado informado: em pausado (PAUSED) não consome verba, enquanto em ativo (ACTIVE) começa a gastar o orçamento do conjunto assim que a Meta aprova a peça.
  - [`Client.CreateAdCreative`](methods/client.md#clientcreateadcreative): Salva na biblioteca da conta de anúncios apenas o criativo, reunindo arte, texto, link e botão de ação. Esta chamada não cria anúncio nem gasta verba sozinha até ser associada a um anúncio ativo.
  - [`Client.CreateAdSet`](methods/client.md#clientcreateadset): Monta um conjunto de anúncios dentro da conta definindo público, orçamento, lance e período de entrega. O gasto depende do estado escolhido: em pausado (PAUSED) nada é cobrado, já em ativo (ACTIVE) o orçamento fica liberado assim que houver anúncios ativos e aprovados nesse conjunto.
  - [`Client.CreateBusiness`](methods/client.md#clientcreatebusiness): Abre uma conta nova no Gerenciador de Negócios da Meta em nome da empresa informada, definindo setor de atuação, fuso horário e Página principal para agrupar ativos comerciais.
  - [`Client.CreateComment`](methods/client.md#clientcreatecomment): Publica um comentário imediatamente em uma postagem da Página ou responde direto a um comentário de cliente, ficando visível para qualquer visitante que abrir aquela publicação. Não há modo de rascunho nem agendamento.
  - [`Client.CreateMessengerPersona`](methods/client.md#clientcreatemessengerpersona): Cria um perfil de atendente com nome e foto próprios no Messenger da Página para que o cliente veja quem está respondendo dentro da conversa, em vez de aparecer apenas o nome genérico da loja.
  - [`Client.CreateMultiPhotoPost`](methods/client.md#clientcreatemultiphotopost): Publica na hora uma única postagem contendo várias fotos juntas no feed da Página, ficando visível imediatamente para seguidores e visitantes. Esta operação não oferece rascunho nem agendamento.
  - [`Client.CreatePageCanvas`](methods/client.md#clientcreatepagecanvas): Monta uma Experiência Instantânea em tela cheia na Página combinando blocos visuais já criados. Por padrão ela nasce salva como rascunho, sem aparecer para clientes até você publicar ou usar em um anúncio.
  - [`Client.CreatePageCanvasElement`](methods/client.md#clientcreatepagecanvaselement): Cria um bloco individual, como texto, foto, vídeo, botão, carrossel, vitrine de catálogo ou formulário de cadastro, guardado na Página para ser encaixado dentro de uma Experiência Instantânea. Não aparece no feed sozinho.
  - [`Client.CreatePageImageCopyright`](methods/client.md#clientcreatepageimagecopyright): Registra os direitos autorais de uma fotografia da Página no Rights Manager da Meta, definindo os países protegidos e o link de licenciamento sem publicar a imagem de referência no feed.
  - [`Client.CreatePageLeadForm`](methods/client.md#clientcreatepageleadform): Cria um formulário de cadastro (lead) vinculado à Página com perguntas personalizadas, política de privacidade e tela de agradecimento, pronto para captar contatos interessados em anúncios de geração de cadastros.
  - [`Client.CreatePageLiveVideo`](methods/client.md#clientcreatepagelivevideo): Prepara ou inicia uma transmissão ao vivo na Página e devolve os dados de envio do vídeo. Dependendo do estado escolhido, a live entra no ar para o público na hora ou fica agendada e oculta até começar.
  - [`Client.CreatePageMessageTemplate`](methods/client.md#clientcreatepagemessagetemplate): Cadastra um modelo de mensagem utilitária no Messenger da Página com cabeçalho, corpo e botões para análise da Meta. Só pode ser disparado aos clientes depois que a Meta aprova o modelo.
  - [`Client.CreatePhotoPost`](methods/client.md#clientcreatephotopost): Envia uma imagem com legenda para a Página do Facebook. Se publicada na hora, fica visível imediatamente no feed para os seguidores; desmarcando a publicação imediata, ela fica guardada como rascunho ou agendada para o horário futuro informado.
  - [`Client.CreatePost`](methods/client.md#clientcreatepost): Cria uma publicação de texto ou link na linha do tempo da Página. Com publicação imediata ativa, seguidores e visitantes veem o post no mesmo instante; caso contrário, ele permanece como rascunho ou agendado para a data programada.
  - [`Client.CreateVideoPost`](methods/client.md#clientcreatevideopost): Envia um vídeo com título e descrição para a Página do Facebook. Quando publicado de imediato, aparece no feed e na aba de vídeos para todo o público assim que a Meta conclui o processamento; também pode ficar oculto ou agendado para uma data futura.
  - [`Client.DeleteComment`](methods/client.md#clientdeletecomment): Apaga definitivamente um comentário de uma publicação da Página, retirando o texto da vista de todos os visitantes no mesmo instante. A exclusão não pode ser desfeita depois de confirmada.
  - [`Client.DeleteMessengerPersona`](methods/client.md#clientdeletemessengerpersona): Remove da Página um perfil de atendente criado anteriormente no Messenger. Ele deixa imediatamente de poder ser usado em novas mensagens enviadas aos clientes.
  - [`Client.DeleteMessengerProfileProperties`](methods/client.md#clientdeletemessengerprofileproperties): Exclui configurações salvas no perfil de atendimento da Página, como saudação inicial, botão Começar ou menu fixo. Quem abrir uma conversa nova com a loja deixa de ver esses elementos na hora.
  - [`Client.DeletePageMessageTemplate`](methods/client.md#clientdeletepagemessagetemplate): Exclui permanentemente um modelo de mensagem utilitária cadastrado na Página, impedindo imediatamente novos envios baseados naquele modelo no Messenger.
  - [`Client.DeletePost`](methods/client.md#clientdeletepost): Apaga definitivamente uma publicação da Página do Facebook. O post some do feed para todos os seguidores e a remoção não pode ser desfeita.
  - [`Client.ExtendMessengerThreadControl`](methods/client.md#clientextendmessengerthreadcontrol): Prolonga por até sete dias o prazo em que o aplicativo atual mantém o comando de uma conversa com cliente na caixa de mensagens da Página.
  - [`Client.GenerateAdPreview`](methods/client.md#clientgenerateadpreview): Monta uma prévia visual em HTML de como um anúncio vai aparecer no feed ou nos stories antes de ir ao ar. Trata-se apenas de uma simulação de planejamento que não publica campanha nem gasta verba de mídia.
  - [`Client.GetAdAccountDeliveryEstimate`](methods/client.md#clientgetadaccountdeliveryestimate): Estima quantas pessoas podem ser alcançadas na conta de anúncios para uma combinação de público e objetivo de campanha. É somente uma consulta de planejamento e não gasta verba de mídia.
  - [`Client.GetAdInsights`](methods/client.md#clientgetadinsights): Consulta o relatório de desempenho de uma conta de anúncios, campanha, conjunto ou anúncio específico, trazendo métricas como alcance, cliques e valor investido. Apenas lê resultados já registrados e não gasta verba de mídia.
  - [`Client.GetAdSetDeliveryEstimate`](methods/client.md#clientgetadsetdeliveryestimate): Busca a previsão de entrega de um conjunto de anúncios já cadastrado, permitindo inclusive testar mudanças hipotéticas de público ou objetivo sem alterar nada na campanha nem gastar verba de mídia.
  - [`Client.GetComment`](methods/client.md#clientgetcomment): Recupera o texto, o autor, a data e os metadados de um comentário específico feito em uma publicação da Página.
  - [`Client.GetComments`](methods/client.md#clientgetcomments): Lista os comentários recebidos em um post da Página ou as respostas vinculadas a um comentário, com suporte a ordenação e paginação.
  - [`Client.GetConversationMessages`](methods/client.md#clientgetconversationmessages): Carrega o histórico de mensagens trocadas entre a Página e um cliente dentro de uma conversa do Messenger.
  - [`Client.GetCurrentUser`](methods/client.md#clientgetcurrentuser): Lê os dados básicos do perfil pessoal do Facebook conectado na integração, como nome e identificador.
  - [`Client.GetGraphObject`](methods/client.md#clientgetgraphobject): Consulta diretamente um único objeto no Facebook usando o identificador dele e os campos desejados.
  - [`Client.GetGraphObjects`](methods/client.md#clientgetgraphobjects): Busca vários objetos do Facebook de uma só vez a partir de uma lista de identificadores, reduzindo a quantidade de chamadas separadas.
  - [`Client.GetMessageDetails`](methods/client.md#clientgetmessagedetails): Obtém o conteúdo completo de uma mensagem isolada do Messenger, incluindo texto, remetente, horário e anexos enviados pelo cliente.
  - [`Client.GetMessengerCallPermissions`](methods/client.md#clientgetmessengercallpermissions): Verifica se a Página está liberada para iniciar ligações de voz ou vídeo no bate-papo com um cliente específico.
  - [`Client.GetMessengerCallSettings`](methods/client.md#clientgetmessengercallsettings): Lê as configurações de ligações de voz e vídeo ativadas na caixa de mensagens da Página, incluindo horários de atendimento e roteamento.
  - [`Client.GetMessengerPersona`](methods/client.md#clientgetmessengerpersona): Consulta o nome e a foto de perfil de um atendente cadastrado para assinar respostas na caixa de mensagens da Página.
  - [`Client.GetMessengerProfile`](methods/client.md#clientgetmessengerprofile): Recupera as configurações visíveis de boas-vindas do Messenger da Página, como texto de saudação, botão inicial, menu fixo e perguntas frequentes.
  - [`Client.GetMessengerThreadOwner`](methods/client.md#clientgetmessengerthreadowner): Mostra qual aplicativo integrado à Página está no comando da conversa de um cliente específico na caixa de mensagens neste momento.
  - [`Client.GetPageChatPlugin`](methods/client.md#clientgetpagechatplugin): Lê as configurações do widget de chat do Messenger vinculado à Página para uso no site da loja.
  - [`Client.GetPageConfiguration`](methods/client.md#clientgetpageconfiguration): Consulta a lista de configurações gerais aplicadas à Página do Facebook, mostrando o estado atual de cada opção.
  - [`Client.GetPageConversations`](methods/client.md#clientgetpageconversations): Lista as conversas abertas na caixa de entrada da Página no Messenger, permitindo navegar por páginas de resultados.
  - [`Client.GetPageCustomUserSettings`](methods/client.md#clientgetpagecustomusersettings): Consulta configurações personalizadas do Messenger definidas especificamente para um cliente da Página, como um menu adaptado ao perfil dele.
  - [`Client.GetPageDetails`](methods/client.md#clientgetpagedetails): Lê os dados cadastrais da Página do Facebook, como nome, categoria, contagem de seguidores e descrição. A resposta pode conter um token de acesso da Página, portanto trate o retorno como dado sensível e nunca grave o conteúdo bruto em log.
  - [`Client.GetPageInsights`](methods/client.md#clientgetpageinsights): Extrai séries históricas de métricas de desempenho da Página do Facebook, como novos seguidores, visualizações e engajamento no período escolhido.
  - [`Client.GetPageMessagingFeatureReview`](methods/client.md#clientgetpagemessagingfeaturereview): Consulta quais recursos especiais de mensagens da Página já foram aprovados, rejeitados ou ainda aguardam análise pela Meta.
  - [`Client.GetPageMessagingOptimizationEligibility`](methods/client.md#clientgetpagemessagingoptimizationeligibility): Verifica se a Página está apta a rodar otimizações de anúncios focados em iniciar conversas por mensagem, sem alterar nenhuma configuração ativa.
  - [`Client.GetPagePhotos`](methods/client.md#clientgetpagephotos): Busca as fotos já enviadas pela Página ou as imagens em que ela foi marcada, devolvendo metadados e cursores de paginação.
  - [`Client.GetPagePosts`](methods/client.md#clientgetpageposts): Recupera a linha do tempo de publicações da Página dentro do intervalo de datas escolhido, permitindo acompanhar o que já está no ar.
  - [`Client.GetPageProfilePicture`](methods/client.md#clientgetpageprofilepicture): Consulta o endereço e as dimensões da foto de perfil atual da Página em JSON, sem modificar a imagem exibida aos visitantes.
  - [`Client.GetPageRoles`](methods/client.md#clientgetpageroles): Lista as pessoas e contas que possuem funções de administração, edição ou moderação na Página, apenas para conferência.
  - [`Client.GetPageShopSetupStatus`](methods/client.md#clientgetpageshopsetupstatus): Mostra o andamento da configuração comercial da Loja vinculada à Página, indicando etapas concluídas ou pendentes na Meta.
  - [`Client.GetPageTaggedPosts`](methods/client.md#clientgetpagetaggedposts): Encontra publicações feitas por clientes ou parceiros em que a Página foi marcada, dentro do recorte temporal solicitado.
  - [`Client.GetPageVideos`](methods/client.md#clientgetpagevideos): Lista os vídeos enviados pela Página ou em que ela foi marcada, trazendo metadados e links temporários de mídia quando solicitados.
  - [`Client.GetPost`](methods/client.md#clientgetpost): Lê os dados atuais de uma única publicação do Facebook, incluindo texto, data e campos extras pedidos na consulta.
  - [`Client.GetPostInsights`](methods/client.md#clientgetpostinsights): Coleta os números de desempenho de uma publicação específica, como alcance e interações registradas pela Meta.
  - [`Client.GetPostReactions`](methods/client.md#clientgetpostreactions): Retorna as reações deixadas pelo público em uma publicação, podendo filtrar por tipo e somar o total no resumo.
  - [`Client.GetResumableUploadOffset`](methods/client.md#clientgetresumableuploadoffset): Consulta em qual posição em bytes a Meta parou de receber um arquivo grande em envio retomável, sem reiniciar a transferência.
  - [`Client.GetScheduledPosts`](methods/client.md#clientgetscheduledposts): Lista as publicações já programadas na Página que ainda aguardam o horário definido para entrar no feed público.
  - [`Client.GetUserPages`](methods/client.md#clientgetuserpages): Consulta legada que lista as Páginas ligadas ao usuário conectado; foi marcada como obsoleta e pode trazer tokens sensíveis na resposta bruta.
  - [`Client.LikePostOrComment`](methods/client.md#clientlikepostorcomment): Registra uma curtida pública em nome da Página sobre uma publicação ou sobre o comentário de um cliente no Facebook.
  - [`Client.ListAdAccountCampaigns`](methods/client.md#clientlistadaccountcampaigns): Exibe as campanhas cadastradas em uma conta de anúncios, com filtro por status e período; é uma leitura pura que não altera lances nem consome orçamento.
  - [`Client.ListAdAccounts`](methods/client.md#clientlistadaccounts): Traz todas as contas de anúncios acessíveis pela conta conectada no Facebook; trata-se apenas de consulta e não gera cobrança nem veicula anúncios.
  - [`Client.ListAds`](methods/client.md#clientlistads): Lista os anúncios vinculados a uma conta de anúncios, campanha ou conjunto de anúncios; realiza somente leitura e não movimenta verba de mídia.
  - [`Client.ListAlbumPhotos`](methods/client.md#clientlistalbumphotos): Percorre as fotos organizadas dentro de um álbum específico da Página, respeitando a paginação definida nos parâmetros.
  - [`Client.ListAssignedAdAccounts`](methods/client.md#clientlistassignedadaccounts): Mostra quais contas de anúncios estão atribuídas a um colaborador específico no Gerenciador de Negócios; a chamada é somente leitura e não gasta verba.
  - [`Client.ListBusinessAdAccounts`](methods/client.md#clientlistbusinessadaccounts): Recupera as contas de anúncios de clientes conectadas a um Gerenciador de Negócios, com busca por texto; é apenas leitura e não gera despesas em anúncios.
  - [`Client.ListBusinesses`](methods/client.md#clientlistbusinesses): Lista os Gerenciadores de Negócios aos quais a conta conectada tem acesso no Facebook, sem fazer alterações nos ativos cadastrados.
  - [`Client.ListClientPages`](methods/client.md#clientlistclientpages): Consulta as Páginas de clientes compartilhadas com o Gerenciador de Negócios informado, podendo incluir o total no resumo.
  - [`Client.ListGlobalBrandChildPages`](methods/client.md#clientlistglobalbrandchildpages): Recupera as Páginas regionais associadas a uma Página principal de marca global, permitindo ver a estrutura de filiais no Facebook.
  - [`Client.ListManagedPages`](methods/client.md#clientlistmanagedpages): Lista as Páginas do Facebook administradas pela conta conectada; a resposta bruta da Meta pode incluir tokens sensíveis que nunca devem ir para logs.
  - [`Client.ListMessengerLeadForms`](methods/client.md#clientlistmessengerleadforms): Consulta os formulários de perguntas que captam contatos diretamente dentro das conversas do Messenger da Página.
  - [`Client.ListMessengerPersonas`](methods/client.md#clientlistmessengerpersonas): Mostra os perfis de atendentes cadastrados no Messenger da Página, com o nome e a foto que aparecem para quem manda mensagem.
  - [`Client.ListObjectAttachments`](methods/client.md#clientlistobjectattachments): Recupera fotos, vídeos, cartões e links anexados a uma publicação específica da Página ou a outro item do Facebook.
  - [`Client.ListObjectLikes`](methods/client.md#clientlistobjectlikes): Traz as curtidas registradas em uma publicação ou comentário da Página, com opção de pedir a contagem total aproximada.
  - [`Client.ListOwnedAdAccounts`](methods/client.md#clientlistownedadaccounts): Lista todas as contas de anúncios que pertencem ao Gerenciador de Negócios da empresa, podendo buscar por nome ou incluir contas compartilhadas.
  - [`Client.ListOwnedPages`](methods/client.md#clientlistownedpages): Retorna as Páginas do Facebook cuja propriedade está registrada diretamente no Gerenciador de Negócios informado.
  - [`Client.ListPageAdsPosts`](methods/client.md#clientlistpageadsposts): Busca as publicações criadas para rodar como anúncios na Página, inclusive peças que não aparecem no feed orgânico.
  - [`Client.ListPageAgencies`](methods/client.md#clientlistpageagencies): Lista as agências parceiras que hoje têm acesso concedido para operar a Página em nome da loja.
  - [`Client.ListPageAlbums`](methods/client.md#clientlistpagealbums): Obtém os álbuns de fotos organizados na Página do Facebook, como coleções sazonais, fotos de capa ou vitrines de produtos.
  - [`Client.ListPageAssignedUsers`](methods/client.md#clientlistpageassignedusers): Exibe as pessoas vinculadas à Página dentro do Gerenciador de Negócios junto com as tarefas que cada uma pode executar.
  - [`Client.ListPageAuthoredPosts`](methods/client.md#clientlistpageauthoredposts): Consulta somente as publicações criadas pela própria Página, aceitando busca por palavra, filtro de data e exibição de itens ocultos ou expirados.
  - [`Client.ListPageBlockedUsers`](methods/client.md#clientlistpageblockedusers): Traz a lista de pessoas bloqueadas pela Página que estão impedidas de comentar ou interagir nas publicações.
  - [`Client.ListPageCallToActions`](methods/client.md#clientlistpagecalltoactions): Consulta os botões de ação configurados no topo da Página, como Fale conosco, Comprar agora ou Agendar horário.
  - [`Client.ListPageCanvasElements`](methods/client.md#clientlistpagecanvaselements): Recupera os blocos internos de texto, foto, botão ou carrossel que compõem as Experiências Instantâneas da Página.
  - [`Client.ListPageCanvases`](methods/client.md#clientlistpagecanvases): Lista as Experiências Instantâneas (páginas em tela cheia para celular) criadas na Página, podendo separar publicadas, rascunhos e ocultas.
  - [`Client.ListPageCrosspostPages`](methods/client.md#clientlistpagecrosspostpages): Mostra quais outras Páginas do Facebook têm autorização para publicar vídeos em parceria com a sua Página.
  - [`Client.ListPageCustomLabels`](methods/client.md#clientlistpagecustomlabels): Lista as etiquetas personalizadas criadas na Página para classificar clientes e conversas no Messenger.
  - [`Client.ListPageEvents`](methods/client.md#clientlistpageevents): Consulta os eventos divulgados pela Página, permitindo filtrar apenas datas futuras ou eventos já encerrados.
  - [`Client.ListPageImageCopyrights`](methods/client.md#clientlistpageimagecopyrights): Lista os registros de proteção autoral de fotos e artes cadastrados pela Página para impedir uso sem permissão.
  - [`Client.ListPageLeadgenForms`](methods/client.md#clientlistpageleadgenforms): Recupera os formulários instantâneos de captação de cadastros criados na Página para campanhas de anúncios de geração de leads.
  - [`Client.ListPageLikedPages`](methods/client.md#clientlistpagelikedpages): Informa quais outras Páginas do Facebook foram curtidas pela sua Página, com opção de checar uma Página específica.
  - [`Client.ListPageLocations`](methods/client.md#clientlistpagelocations): Busca todas as Páginas de filiais e endereços físicos vinculados a uma Página matriz da rede.
  - [`Client.ListPageMediaFingerprints`](methods/client.md#clientlistpagemediafingerprints): Retorna as assinaturas digitais de vídeos ou áudios cadastradas pela Página para identificar republicações não autorizadas.
  - [`Client.ListPageMessageTemplates`](methods/client.md#clientlistpagemessagetemplates): Consulta os modelos de mensagem utilitária cadastrados no Messenger da Página, com filtros por nome, texto, idioma e status de aprovação.
  - [`Client.ListPageProductCatalogs`](methods/client.md#clientlistpageproductcatalogs): Exibe os catálogos de produtos conectados à Página do Facebook para uso na loja e em anúncios de catálogo.
  - [`Client.ListPageRecommendations`](methods/client.md#clientlistpagerecommendations): Lê as recomendações e avaliações que clientes deixaram na Página da sua loja, permitindo acompanhar elogios e reclamações sem alterar nada no perfil.
  - [`Client.ListPageReels`](methods/client.md#clientlistpagereels): Consulta os Reels já publicados ou salvos na Página para conferir histórico de vídeos curtos, datas de postagem e identificadores.
  - [`Client.ListPageStories`](methods/client.md#clientlistpagestories): Recupera os stories criados pela Página dentro de um período ou status, mostrando o que esteve ou está no ar nas últimas horas.
  - [`Client.ListPageSubscribedApps`](methods/client.md#clientlistpagesubscribedapps): Mostra quais aplicativos externos estão conectados aos eventos da Página, como ferramentas de atendimento, robôs de Messenger ou CRMs.
  - [`Client.ListPageTabs`](methods/client.md#clientlistpagetabs): Lista as abas configuradas no menu da Página da loja, ajudando a conferir quais seções aparecem para quem visita o perfil.
  - [`Client.ListPageVideoPlaylists`](methods/client.md#clientlistpagevideoplaylists): Busca as playlists de vídeo organizadas na Página, com título, descrição e datas de atualização de cada coleção.
  - [`Client.ListPageVisitorPosts`](methods/client.md#clientlistpagevisitorposts): Traz publicações que visitantes escreveram diretamente na Página da loja, incluindo opção de consultar posts ocultos ou expirados.
  - [`Client.ListPages`](methods/client.md#clientlistpages): Lista todas as Páginas do Facebook administradas pela conta conectada percorrendo páginas de cursor automaticamente, sem expor tokens de acesso nos campos estruturados.
  - [`Client.ListPermissions`](methods/client.md#clientlistpermissions): Verifica a lista de permissões concedidas ou recusadas pela conta conectada no Facebook, mostrando o que a integração tem autorização para fazer.
  - [`Client.ListPublishedPagePosts`](methods/client.md#clientlistpublishedpageposts): Lista apenas as publicações oficiais da própria Página que já foram ao ar, separando o conteúdo publicado de rascunhos e posts de visitantes.
  - [`Client.ListVideoCaptions`](methods/client.md#clientlistvideocaptions): Consulta as faixas de legenda cadastradas em um vídeo da Página, permitindo conferir idiomas disponíveis e se a legenda padrão já está ativa.
  - [`Client.ListVideoTags`](methods/client.md#clientlistvideotags): Lê as marcações de pessoas ou contas presentes em um vídeo da Página para conferir quem aparece vinculado àquele conteúdo.
  - [`Client.ListVideoThumbnails`](methods/client.md#clientlistvideothumbnails): Lista as opções de capa disponíveis para um vídeo da Página, mostrando qual miniatura está escolhida como imagem principal.
  - [`Client.MarkMessageSeen`](methods/client.md#clientmarkmessageseen): Sinaliza ao cliente no Messenger que a Página abriu e leu a última mensagem enviada na conversa.
  - [`Client.PageMetricsSummary`](methods/client.md#clientpagemetricssummary): Coleta as métricas de desempenho da Página e, quando PostIDs é informado, busca também as métricas de cada post em sequência preservando dados parciais se algum falhar.
  - [`Client.PassMessengerThreadControl`](methods/client.md#clientpassmessengerthreadcontrol): Entrega o comando de uma conversa no bate-papo da Página para outro aplicativo ou diretamente para a caixa de entrada humana, encerrando a vez do robô atual.
  - [`Client.PublishPagePhotoStory`](methods/client.md#clientpublishpagephotostory): Coloca no ar imediatamente, como story público da Página por 24 horas, uma foto já enviada como rascunho. Todos os seguidores e visitantes da Página passam a ver esse story assim que a chamada conclui.
  - [`Client.PublishPageReel`](methods/client.md#clientpublishpagereel): Envia um vídeo curto para a Página e define se ele vai ao ar imediatamente para o público, fica agendado para uma data futura ou permanece salvo em rascunho. Quando publicado, o Reel aparece na aba de Reels e no Feed dos seguidores, respeitando restrições de audiência se informadas.
  - [`Client.PublishPost`](methods/client.md#clientpublishpost): Publica, salva como rascunho ou agenda um post de texto, link, foto única ou várias fotos na Página do Facebook. Quando publicado, aparece imediatamente no feed da Página para os seguidores.
  - [`Client.PublishScheduledPost`](methods/client.md#clientpublishscheduledpost): Antecipa um post que estava agendado ou guardado em rascunho e o coloca no ar na mesma hora na Página. Assim que a chamada conclui, o conteúdo fica visível no feed para seguidores e visitantes.
  - [`Client.RefreshURLScrape`](methods/client.md#clientrefreshurlscrape): Pede ao Facebook para visitar de novo um endereço do seu site e atualizar o título, a descrição e a imagem exibidos na prévia de links compartilhados.
  - [`Client.ReleaseMessengerThreadControl`](methods/client.md#clientreleasemessengerthreadcontrol): Devolve o comando de uma conversa no bate-papo para o aplicativo principal configurado na Página, encerrando a atuação temporária do aplicativo secundário.
  - [`Client.RemovePageLocation`](methods/client.md#clientremovepagelocation): Desvincula uma ou mais páginas de unidades físicas da Página matriz da rede, removendo a associação entre a loja principal e aquelas filiais.
  - [`Client.RemovePageTask`](methods/client.md#clientremovepagetask): Retira de um colaborador as tarefas e permissões que ele tinha para gerenciar a Página, revogando o acesso operacional imediatamente.
  - [`Client.ReplyComment`](methods/client.md#clientreplycomment): Publica um comentário público em uma postagem da Página ou responde diretamente a um comentário existente com texto e anexo opcional.
  - [`Client.RequestMessengerThreadControl`](methods/client.md#clientrequestmessengerthreadcontrol): Envia um pedido formal ao aplicativo ou caixa de entrada que hoje comanda a conversa no bate-papo para que ele transfira o atendimento de volta.
  - [`Client.ReschedulePost`](methods/client.md#clientreschedulepost): Altera a data e a hora em que um post já agendado será publicado na Página. O conteúdo continua oculto para o público até o novo horário escolhido e só aparece no feed quando esse momento chegar.
  - [`Client.RescheduleScheduledPost`](methods/client.md#clientreschedulescheduledpost): Altera a data e a hora de um post já agendado na Página depois de confirmar que o novo horário está entre 10 minutos e 6 meses no futuro.
  - [`Client.SearchAdTargetingOptions`](methods/client.md#clientsearchadtargetingoptions): Pesquisa interesses, comportamentos, cargos e categorias de audiência disponíveis na Meta para planejar a segmentação de campanhas. É apenas uma consulta de planejamento e não cria anúncios nem gasta verba.
  - [`Client.SearchGeographicTargetingLocations`](methods/client.md#clientsearchgeographictargetinglocations): Busca países, estados, cidades e regiões aceitos pela Meta para definir onde um anúncio será exibido. Serve somente para pesquisar locais no planejamento de público e não gasta verba.
  - [`Client.SearchPages`](methods/client.md#clientsearchpages): Pesquisa Páginas públicas no Facebook a partir de um nome comercial, marca ou tema para localizar seus identificadores e dados básicos.
  - [`Client.SendMediaMessage`](methods/client.md#clientsendmediamessage): Entrega uma imagem, vídeo, áudio ou arquivo diretamente ao cliente na conversa do Messenger da Página.
  - [`Client.SendMessage`](methods/client.md#clientsendmessage): Entrega uma mensagem de texto diretamente ao cliente no Messenger em nome da Página do Facebook.
  - [`Client.SendMessenger`](methods/client.md#clientsendmessenger): Envia uma mensagem de texto ou um anexo de mídia (imagem, vídeo, áudio ou arquivo) pela Página do Facebook diretamente para o Messenger de um cliente.
  - [`Client.SetPageProfilePicture`](methods/client.md#clientsetpageprofilepicture): Troca a foto de perfil exibida no topo da Página do Facebook usando uma imagem hospedada em endereço público.
  - [`Client.SetVideoThumbnail`](methods/client.md#clientsetvideothumbnail): Envia uma imagem personalizada e a define como capa de um vídeo já publicado na Página do Facebook.
  - [`Client.StartResumableUpload`](methods/client.md#clientstartresumableupload): Abre uma sessão de envio retomável nos servidores da Meta e devolve o identificador da sessão para a próxima etapa. Primeiro você chama este método declarando nome, tipo e tamanho do arquivo; depois transmite os bytes com UploadResumableFile; só no final usa o identificador resultante em outra ação da Página.
  - [`Client.SubscribePageApp`](methods/client.md#clientsubscribepageapp): Inscreve o aplicativo conectado para receber notificações automáticas da Página quando chegarem novas mensagens, comentários ou leads.
  - [`Client.TakeMessengerThreadControl`](methods/client.md#clienttakemessengerthreadcontrol): Puxa imediatamente o controle da conversa de um cliente no Messenger para o aplicativo principal da Página, tirando o atendimento de outro bot ou caixa de entrada secundária.
  - [`Client.ToggleTypingIndicator`](methods/client.md#clienttoggletypingindicator): Mostra ou esconde o indicador de digitando na janela do Messenger do cliente enquanto a Página prepara a resposta.
  - [`Client.UnblockPageUser`](methods/client.md#clientunblockpageuser): Remove o bloqueio de uma pessoa na Página do Facebook, permitindo que ela volte a comentar, reagir e interagir normalmente.
  - [`Client.UnlikePostOrComment`](methods/client.md#clientunlikepostorcomment): Retira a curtida que a Página havia dado anteriormente em uma publicação ou em um comentário.
  - [`Client.UpdateComment`](methods/client.md#clientupdatecomment): Altera o texto de um comentário já publicado na Página e também permite ocultá-lo ou voltar a exibi-lo para os demais visitantes.
  - [`Client.UpdateMessengerProfile`](methods/client.md#clientupdatemessengerprofile): Atualiza a tela de entrada e os atalhos fixos do Messenger da Página, mudando mensagem de boas-vindas, botão Começar, perguntas prontas, menu persistente e domínios liberados.
  - [`Client.UpdatePageConfiguration`](methods/client.md#clientupdatepageconfiguration): Grava uma única opção técnica de configuração diretamente na Página do Facebook; este método está marcado como obsoleto no toolkit, então prefira UpdatePageSettings para dados da Página.
  - [`Client.UpdatePageSettings`](methods/client.md#clientupdatepagesettings): Atualiza as informações públicas da aba Sobre da Página do Facebook, alterando telefone, site, e-mails, resumo e descrição visíveis aos clientes.
  - [`Client.UpdatePost`](methods/client.md#clientupdatepost): Edita o texto e os metadados de uma publicação que já está no ar na Página do Facebook, atualizando imediatamente o conteúdo visto pelos seguidores.
  - [`Client.UploadAlbumPhoto`](methods/client.md#clientuploadalbumphoto): Envia uma foto para um álbum específico da Página do Facebook; por padrão ela vai ao ar imediatamente no álbum, mas você pode mantê-la não publicada para usar depois ou ocultar a história automática no Feed.
  - [`Client.UploadPhoto`](methods/client.md#clientuploadphoto): Sobe uma foto para a Página do Facebook podendo publicá-la imediatamente, deixá-la não publicada para anexar em um post futuro ou programá-la para um horário adiante; está marcado como obsoleto no toolkit, então prefira CreatePhotoPost.
  - [`Client.UploadPhotosBatch`](methods/client.md#clientuploadphotosbatch): Envia várias fotos de uma só vez para a Página ou para um álbum, permitindo publicar tudo imediatamente ou guardar as imagens como não publicadas para montar um post futuro com múltiplas fotos.
  - [`Client.UploadResumableFile`](methods/client.md#clientuploadresumablefile): Transmite os bytes do arquivo para uma sessão aberta antes por StartResumableUpload e devolve o identificador final do arquivo enviado. Siga sempre a ordem: inicie a sessão primeiro, envie o conteúdo com este método e só então informe o identificador obtido na ação que vai usar o arquivo.
  - [`Client.UploadVideo`](methods/client.md#clientuploadvideo): Sobe um vídeo para a Página do Facebook com opção de ir ao ar imediatamente após o processamento, ficar não publicado para uso posterior ou estrear em data agendada; está marcado como obsoleto no toolkit, então prefira CreateVideoPost.
  - [`Client.Version`](methods/client.md#clientversion): Devolve a versão do toolkit do Facebook atualmente fixada nesta instância do cliente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do Facebook no Composio enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do Facebook.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada (DefaultVersion) do toolkit do Facebook usada nas execuções do Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Constrói um cliente tipado do Facebook reutilizando um cliente base *composio.Client já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente base do Composio e o cliente do Facebook lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_FACEBOOK_* do ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do Facebook no Composio enviado em todas as chamadas do cliente.

**Quando usar:** Passe em NewClient ou NewClientFromEnv quando o cliente atuar sempre sobre uma conta conectada fixa.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio da conta conectada no Composio (como "ca_exemplo_01"). |

**Retorno:** `Option`. Option que grava a conta conectada padrão no cliente.

**Exemplo:**

```go
c, err := facebook.NewClientFromEnv(facebook.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do Facebook.

**Quando usar:** Em aplicações multiusuário onde o Composio seleciona a conta conectada a partir do identificador do usuário.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final registrado no Composio. |

**Retorno:** `Option`. Option que grava o usuário final padrão no cliente.

**Exemplo:**

```go
c, err := facebook.NewClientFromEnv(facebook.WithUserID("loja_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada (DefaultVersion) do toolkit do Facebook usada nas execuções do Composio.

**Quando usar:** Para fixar ou validar uma revisão diferente do toolkit do Facebook sem alterar o padrão do pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Texto não vazio com a versão do toolkit do Facebook. |

**Retorno:** `Option`. Option que substitui a versão do toolkit no cliente.

**Exemplo:**

```go
c, err := facebook.NewClientFromEnv(facebook.WithVersion("20261228_00"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Constrói um cliente tipado do Facebook reutilizando um cliente base *composio.Client já inicializado.

**Quando usar:** Quando sua aplicação compartilha o mesmo *composio.Client entre vários SDKs ou configura transporte HTTP próprio.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base *composio.Client já autenticado; não pode ser nulo. |
| `opts` | `...Option` | Não | Opções opcionais como WithConnectedAccountID, WithUserID e WithVersion. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para uso concorrente, ou erro se base ou alguma opção for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := facebook.NewClient(
	base,
	facebook.WithConnectedAccountID("ca_exemplo_01"),
	facebook.WithUserID("loja_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa o cliente base do Composio e o cliente do Facebook lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_FACEBOOK_* do ambiente.

**Quando usar:** Na inicialização rápida de servidores, workers e CLIs que recebem credenciais e conta conectada pelo ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais que sobrescrevem os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para Client configurado, ou erro caso faltem credenciais obrigatórias ou alguma opção falhe.

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
c, err := facebook.NewClientFromEnv(facebook.WithVersion(facebook.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261228_00"` | Versão fixada do toolkit do Facebook no Composio ("20261228_00") usada por NewClient quando WithVersion não é informada. |
| `SlugAddPageLocation` | `"FACEBOOK_ADD_PAGE_LOCATION"` | Identificador da ferramenta FACEBOOK_ADD_PAGE_LOCATION no Composio para cadastrar ou vincular uma unidade física a uma Página principal. |
| `SlugAssignPageAgency` | `"FACEBOOK_ASSIGN_PAGE_AGENCY"` | Slug da ferramenta FACEBOOK_ASSIGN_PAGE_AGENCY usado para dar acesso de uma Página a uma agência no Gerenciador de Negócios. |
| `SlugAssignPageTask` | `"FACEBOOK_ASSIGN_PAGE_TASK"` | Constante da ferramenta FACEBOOK_ASSIGN_PAGE_TASK que concede tarefas específicas de administração a um usuário na Página. |
| `SlugBlockPageUsers` | `"FACEBOOK_BLOCK_PAGE_USERS"` | Slug da ferramenta FACEBOOK_BLOCK_PAGE_USERS para impedir perfis ou outras Páginas de interagir com a Página selecionada. |
| `SlugConfigureMessengerNLP` | `"FACEBOOK_CONFIGURE_MESSENGER_NLP"` | Identificador da ferramenta FACEBOOK_CONFIGURE_MESSENGER_NLP responsável por ativar ou ajustar o reconhecimento de linguagem natural no Messenger. |
| `SlugCreateAd` | `"FACEBOOK_CREATE_AD"` | Slug da ferramenta FACEBOOK_CREATE_AD no Composio para registrar um novo anúncio dentro da conta de anúncios. |
| `SlugCreateAdCreative` | `"FACEBOOK_CREATE_AD_CREATIVE"` | Constante da ferramenta FACEBOOK_CREATE_AD_CREATIVE usada para montar a peça criativa de um anúncio sem iniciar veiculação. |
| `SlugCreateAdSet` | `"FACEBOOK_CREATE_AD_SET"` | Identificador da ferramenta FACEBOOK_CREATE_AD_SET para criar um conjunto de anúncios com público, orçamento e programação. |
| `SlugCreateBusiness` | `"FACEBOOK_CREATE_BUSINESS"` | Slug da ferramenta FACEBOOK_CREATE_BUSINESS voltada à criação de uma nova conta empresarial no Gerenciador de Negócios da Meta. |
| `SlugCreateComment` | `"FACEBOOK_CREATE_COMMENT"` | Constante da ferramenta FACEBOOK_CREATE_COMMENT para publicar um comentário novo ou responder a outro em uma Página. |
| `SlugCreateMessengerPersona` | `"FACEBOOK_CREATE_MESSENGER_PERSONA"` | Identificador da ferramenta FACEBOOK_CREATE_MESSENGER_PERSONA que cria um atendente com nome e foto próprios dentro do Messenger. |
| `SlugCreateMultiPhotoPost` | `"FACEBOOK_CREATE_MULTI_PHOTO_POST"` | Slug da ferramenta FACEBOOK_CREATE_MULTI_PHOTO_POST para publicar uma postagem com várias imagens juntas na Página. |
| `SlugCreatePageCanvas` | `"FACEBOOK_CREATE_PAGE_CANVAS"` | Constante da ferramenta FACEBOOK_CREATE_PAGE_CANVAS que monta uma Experiência Instantânea em tela cheia para a Página. |
| `SlugCreatePageCanvasElement` | `"FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT"` | Identificador da ferramenta FACEBOOK_CREATE_PAGE_CANVAS_ELEMENT usada para criar blocos individuais de uma Experiência Instantânea. |
| `SlugCreatePageImageCopyright` | `"FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT"` | Slug da ferramenta FACEBOOK_CREATE_PAGE_IMAGE_COPYRIGHT para registrar direitos autorais de uma foto da Página no Rights Manager. |
| `SlugCreatePageLeadForm` | `"FACEBOOK_CREATE_PAGE_LEAD_FORM"` | Constante da ferramenta FACEBOOK_CREATE_PAGE_LEAD_FORM que cria um formulário de cadastro de interessados ligado à Página. |
| `SlugCreatePageLiveVideo` | `"FACEBOOK_CREATE_PAGE_LIVE_VIDEO"` | Identificador da ferramenta FACEBOOK_CREATE_PAGE_LIVE_VIDEO para abrir ou agendar uma transmissão ao vivo na Página. |
| `SlugCreatePageMessageTemplate` | `"FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE"` | Slug da ferramenta FACEBOOK_CREATE_PAGE_MESSAGE_TEMPLATE usado para cadastrar um modelo de mensagem utilitária no Messenger. |
| `SlugCreatePhotoPost` | `"FACEBOOK_CREATE_PHOTO_POST"` | Constante da ferramenta FACEBOOK_CREATE_PHOTO_POST para publicar, salvar como rascunho ou agendar uma foto na Página. |
| `SlugCreatePost` | `"FACEBOOK_CREATE_POST"` | Identificador da ferramenta FACEBOOK_CREATE_POST que publica, agenda ou guarda em rascunho um post de texto ou link na Página. |
| `SlugCreateVideoPost` | `"FACEBOOK_CREATE_VIDEO_POST"` | Slug da ferramenta FACEBOOK_CREATE_VIDEO_POST voltado a enviar e publicar ou agendar um vídeo na Página. |
| `SlugDeleteComment` | `"FACEBOOK_DELETE_COMMENT"` | Constante da ferramenta FACEBOOK_DELETE_COMMENT usada para apagar definitivamente um comentário de uma publicação. |
| `SlugDeleteMessengerPersona` | `"FACEBOOK_DELETE_MESSENGER_PERSONA"` | Identificador da ferramenta FACEBOOK_DELETE_MESSENGER_PERSONA para remover um perfil de atendente criado no Messenger. |
| `SlugDeleteMessengerProfileProperties` | `"FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES"` | Slug da ferramenta FACEBOOK_DELETE_MESSENGER_PROFILE_PROPERTIES que remove configurações salvas no perfil do Messenger da Página. |
| `SlugDeletePageMessageTemplate` | `"FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE"` | Constante da ferramenta FACEBOOK_DELETE_PAGE_MESSAGE_TEMPLATE para excluir um modelo de mensagem cadastrado na Página. |
| `SlugDeletePost` | `"FACEBOOK_DELETE_POST"` | Identificador da ferramenta no Composio ("FACEBOOK_DELETE_POST") usado para apagar definitivamente uma publicação da Página. |
| `SlugExtendMessengerThreadControl` | `"FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL"` | Slug no Composio ("FACEBOOK_EXTEND_MESSENGER_THREAD_CONTROL") que prolonga o tempo em que um aplicativo mantém o controle de uma conversa no Messenger. |
| `SlugGenerateAdPreview` | `"FACEBOOK_GENERATE_AD_PREVIEW"` | Código da ferramenta no Composio ("FACEBOOK_GENERATE_AD_PREVIEW") responsável por montar uma prévia visual de anúncio sem publicar nem gastar verba. |
| `SlugGetAdAccountDeliveryEstimate` | `"FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE"` | Constante de slug no Composio ("FACEBOOK_GET_AD_ACCOUNT_DELIVERY_ESTIMATE") para consultar a estimativa de alcance de um público na conta de anúncios. |
| `SlugGetAdInsights` | `"FACEBOOK_GET_AD_INSIGHTS"` | Identificador de ferramenta no Composio ("FACEBOOK_GET_AD_INSIGHTS") voltado à leitura de métricas e desempenho de campanhas, conjuntos ou anúncios. |
| `SlugGetAdSetDeliveryEstimate` | `"FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE"` | Slug do toolkit no Composio ("FACEBOOK_GET_AD_SET_DELIVERY_ESTIMATE") que consulta a projeção de entrega de um conjunto de anúncios já criado. |
| `SlugGetComment` | `"FACEBOOK_GET_COMMENT"` | Nome da ferramenta no Composio ("FACEBOOK_GET_COMMENT") para buscar os detalhes de um comentário específico feito em uma publicação. |
| `SlugGetComments` | `"FACEBOOK_GET_COMMENTS"` | Constante do Composio ("FACEBOOK_GET_COMMENTS") usada para listar os comentários de um post ou as respostas de outro comentário. |
| `SlugGetConversationMessages` | `"FACEBOOK_GET_CONVERSATION_MESSAGES"` | Identificador no Composio ("FACEBOOK_GET_CONVERSATION_MESSAGES") que recupera o histórico de mensagens de uma conversa específica no Messenger. |
| `SlugGetCurrentUser` | `"FACEBOOK_GET_CURRENT_USER"` | Slug da ferramenta no Composio ("FACEBOOK_GET_CURRENT_USER") para ler o perfil do usuário conectado na integração. |
| `SlugGetGraphObject` | `"FACEBOOK_GET_GRAPH_OBJECT"` | Código no Composio ("FACEBOOK_GET_GRAPH_OBJECT") destinado a ler um único registro da Graph API pelo identificador. |
| `SlugGetGraphObjects` | `"FACEBOOK_GET_GRAPH_OBJECTS"` | Constante da ferramenta no Composio ("FACEBOOK_GET_GRAPH_OBJECTS") para buscar vários registros da Graph API em uma só consulta. |
| `SlugGetMessageDetails` | `"FACEBOOK_GET_MESSAGE_DETAILS"` | Identificador no Composio ("FACEBOOK_GET_MESSAGE_DETAILS") usado para consultar texto, remetente e anexos de uma mensagem isolada do Messenger. |
| `SlugGetMessengerCallPermissions` | `"FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS"` | Slug no Composio ("FACEBOOK_GET_MESSENGER_CALL_PERMISSIONS") que verifica se a Página tem autorização para ligar para um cliente no Messenger. |
| `SlugGetMessengerCallSettings` | `"FACEBOOK_GET_MESSENGER_CALL_SETTINGS"` | Constante no Composio ("FACEBOOK_GET_MESSENGER_CALL_SETTINGS") para ler as configurações de chamadas de voz e vídeo da Página no Messenger. |
| `SlugGetMessengerPersona` | `"FACEBOOK_GET_MESSENGER_PERSONA"` | Código da ferramenta no Composio ("FACEBOOK_GET_MESSENGER_PERSONA") para consultar nome e foto de uma persona de atendimento cadastrada na Página. |
| `SlugGetMessengerProfile` | `"FACEBOOK_GET_MESSENGER_PROFILE"` | Identificador do Composio ("FACEBOOK_GET_MESSENGER_PROFILE") usado para ler saudação, menu fixo e perguntas frequentes configurados no Messenger. |
| `SlugGetMessengerThreadOwner` | `"FACEBOOK_GET_MESSENGER_THREAD_OWNER"` | Slug no Composio ("FACEBOOK_GET_MESSENGER_THREAD_OWNER") que informa qual aplicativo controla no momento a conversa de um cliente no Messenger. |
| `SlugGetPageChatPlugin` | `"FACEBOOK_GET_PAGE_CHAT_PLUGIN"` | Constante no Composio ("FACEBOOK_GET_PAGE_CHAT_PLUGIN") para consultar os ajustes do plugin de chat da Página instalado em sites externos. |
| `SlugGetPageConfiguration` | `"FACEBOOK_GET_PAGE_CONFIGURATION"` | Identificador da ferramenta no Composio ("FACEBOOK_GET_PAGE_CONFIGURATION") que lê ajustes gerais de configuração da Página do Facebook. |
| `SlugGetPageConversations` | `"FACEBOOK_GET_PAGE_CONVERSATIONS"` | Slug do toolkit no Composio ("FACEBOOK_GET_PAGE_CONVERSATIONS") para listar as conversas da caixa de entrada da Página no Messenger. |
| `SlugGetPageCustomUserSettings` | `"FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS"` | Código no Composio ("FACEBOOK_GET_PAGE_CUSTOM_USER_SETTINGS") que busca configurações personalizadas de menu ou experiência para um cliente específico. |
| `SlugGetPageDetails` | `"FACEBOOK_GET_PAGE_DETAILS"` | Constante da ferramenta no Composio ("FACEBOOK_GET_PAGE_DETAILS") voltada à leitura dos dados cadastrais e metadados de uma Página. |
| `SlugGetPageInsights` | `"FACEBOOK_GET_PAGE_INSIGHTS"` | Identificador no Composio ("FACEBOOK_GET_PAGE_INSIGHTS") que retorna séries históricas de métricas e desempenho da Página. |
| `SlugGetPageMessagingFeatureReview` | `"FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW"` | Slug no Composio ("FACEBOOK_GET_PAGE_MESSAGING_FEATURE_REVIEW") usado para verificar a situação de aprovação de recursos de mensagens da Página. |
| `SlugGetPageMessagingOptimizationEligibility` | `"FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY"` | Identificador da ferramenta FACEBOOK_GET_PAGE_MESSAGING_OPTIMIZATION_ELIGIBILITY no Composio para consultar se a Página está apta a usar otimizações de anúncios voltados para mensagens. |
| `SlugGetPagePhotos` | `"FACEBOOK_GET_PAGE_PHOTOS"` | Identificador da ferramenta FACEBOOK_GET_PAGE_PHOTOS no Composio usada para buscar fotos enviadas pela Página ou em que ela foi marcada. |
| `SlugGetPagePosts` | `"FACEBOOK_GET_PAGE_POSTS"` | Identificador da ferramenta FACEBOOK_GET_PAGE_POSTS no Composio que recupera a linha do tempo de publicações de uma Página. |
| `SlugGetPageProfilePicture` | `"FACEBOOK_GET_PAGE_PROFILE_PICTURE"` | Identificador da ferramenta FACEBOOK_GET_PAGE_PROFILE_PICTURE no Composio para obter a URL e as dimensões da foto de perfil da Página. |
| `SlugGetPageRoles` | `"FACEBOOK_GET_PAGE_ROLES"` | Identificador da ferramenta FACEBOOK_GET_PAGE_ROLES no Composio destinada a listar quem possui funções administrativas ou editoriais na Página. |
| `SlugGetPageShopSetupStatus` | `"FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS"` | Identificador da ferramenta FACEBOOK_GET_PAGE_SHOP_SETUP_STATUS no Composio que verifica o estágio de configuração da Loja da Página. |
| `SlugGetPageTaggedPosts` | `"FACEBOOK_GET_PAGE_TAGGED_POSTS"` | Identificador da ferramenta FACEBOOK_GET_PAGE_TAGGED_POSTS no Composio voltada para encontrar publicações de terceiros que marcaram a Página. |
| `SlugGetPageVideos` | `"FACEBOOK_GET_PAGE_VIDEOS"` | Identificador da ferramenta FACEBOOK_GET_PAGE_VIDEOS no Composio para listar os vídeos hospedados na biblioteca da Página ou com marcação. |
| `SlugGetPost` | `"FACEBOOK_GET_POST"` | Identificador da ferramenta FACEBOOK_GET_POST no Composio usada para ler os detalhes completos de uma publicação específica. |
| `SlugGetPostInsights` | `"FACEBOOK_GET_POST_INSIGHTS"` | Identificador da ferramenta FACEBOOK_GET_POST_INSIGHTS no Composio para consultar indicadores de desempenho de um post individual. |
| `SlugGetPostReactions` | `"FACEBOOK_GET_POST_REACTIONS"` | Identificador da ferramenta FACEBOOK_GET_POST_REACTIONS no Composio que lista as reações recebidas por uma publicação. |
| `SlugGetResumableUploadOffset` | `"FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET"` | Identificador da ferramenta FACEBOOK_GET_RESUMABLE_UPLOAD_OFFSET no Composio para descobrir em qual byte parou um envio retomável de arquivo. |
| `SlugGetScheduledPosts` | `"FACEBOOK_GET_SCHEDULED_POSTS"` | Identificador da ferramenta FACEBOOK_GET_SCHEDULED_POSTS no Composio voltada para listar publicações ainda agendadas na Página. |
| `SlugGetUserPages` | `"FACEBOOK_GET_USER_PAGES"` | Identificador da ferramenta FACEBOOK_GET_USER_PAGES no Composio (obsoleta), substituída por SlugListManagedPages para listar Páginas administradas. |
| `SlugLikePostOrComment` | `"FACEBOOK_LIKE_POST_OR_COMMENT"` | Identificador da ferramenta FACEBOOK_LIKE_POST_OR_COMMENT no Composio para registrar uma curtida pública da Página em um post ou comentário. |
| `SlugListAdAccountCampaigns` | `"FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS"` | Identificador da ferramenta FACEBOOK_LIST_AD_ACCOUNT_CAMPAIGNS no Composio usada para listar as campanhas existentes em uma conta de anúncios. |
| `SlugListAdAccounts` | `"FACEBOOK_LIST_AD_ACCOUNTS"` | Identificador da ferramenta FACEBOOK_LIST_AD_ACCOUNTS no Composio que traz as contas de anúncios acessíveis pela conta conectada. |
| `SlugListAds` | `"FACEBOOK_LIST_ADS"` | Identificador da ferramenta FACEBOOK_LIST_ADS no Composio para listar anúncios pertencentes a uma conta, campanha ou conjunto de anúncios. |
| `SlugListAlbumPhotos` | `"FACEBOOK_LIST_ALBUM_PHOTOS"` | Identificador da ferramenta FACEBOOK_LIST_ALBUM_PHOTOS no Composio usada para percorrer as fotos guardadas em um álbum da Página. |
| `SlugListAssignedAdAccounts` | `"FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS"` | Identificador da ferramenta FACEBOOK_LIST_ASSIGNED_AD_ACCOUNTS no Composio que retorna as contas de anúncios atribuídas a um usuário corporativo. |
| `SlugListBusinessAdAccounts` | `"FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS"` | Identificador da ferramenta FACEBOOK_LIST_BUSINESS_AD_ACCOUNTS no Composio para listar contas de anúncios de clientes ligadas a um Gerenciador de Negócios. |
| `SlugListBusinesses` | `"FACEBOOK_LIST_BUSINESSES"` | Identificador da ferramenta FACEBOOK_LIST_BUSINESSES no Composio usada para listar os Gerenciadores de Negócios vinculados à conta. |
| `SlugListClientPages` | `"FACEBOOK_LIST_CLIENT_PAGES"` | Identificador da ferramenta FACEBOOK_LIST_CLIENT_PAGES no Composio que lista as Páginas de clientes compartilhadas com um Gerenciador de Negócios. |
| `SlugListGlobalBrandChildPages` | `"FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES"` | Identificador da ferramenta FACEBOOK_LIST_GLOBAL_BRAND_CHILD_PAGES no Composio para consultar as Páginas regionais ligadas a uma marca global. |
| `SlugListManagedPages` | `"FACEBOOK_LIST_MANAGED_PAGES"` | Identificador da ferramenta FACEBOOK_LIST_MANAGED_PAGES no Composio usada para listar as Páginas do Facebook administradas pelo usuário conectado. |
| `SlugListMessengerLeadForms` | `"FACEBOOK_LIST_MESSENGER_LEAD_FORMS"` | Slug "FACEBOOK_LIST_MESSENGER_LEAD_FORMS" usado para consultar os formulários de captação de contatos vinculados ao Messenger da Página. |
| `SlugListMessengerPersonas` | `"FACEBOOK_LIST_MESSENGER_PERSONAS"` | Slug "FACEBOOK_LIST_MESSENGER_PERSONAS" da ferramenta que lista os perfis de atendentes configurados no Messenger da Página. |
| `SlugListObjectAttachments` | `"FACEBOOK_LIST_OBJECT_ATTACHMENTS"` | Slug "FACEBOOK_LIST_OBJECT_ATTACHMENTS" da ferramenta que busca fotos, vídeos e links anexados a uma publicação ou objeto do Facebook. |
| `SlugListObjectLikes` | `"FACEBOOK_LIST_OBJECT_LIKES"` | Slug "FACEBOOK_LIST_OBJECT_LIKES" da ferramenta que retorna quem curtiu uma publicação ou comentário da Página. |
| `SlugListOwnedAdAccounts` | `"FACEBOOK_LIST_OWNED_AD_ACCOUNTS"` | Slug "FACEBOOK_LIST_OWNED_AD_ACCOUNTS" da ferramenta que lista as contas de anúncios pertencentes a um Gerenciador de Negócios. |
| `SlugListOwnedPages` | `"FACEBOOK_LIST_OWNED_PAGES"` | Slug "FACEBOOK_LIST_OWNED_PAGES" da ferramenta que traz as Páginas de propriedade direta de um Gerenciador de Negócios. |
| `SlugListPageAdsPosts` | `"FACEBOOK_LIST_PAGE_ADS_POSTS"` | Slug "FACEBOOK_LIST_PAGE_ADS_POSTS" da ferramenta que busca publicações criadas para anúncios (dark posts) associadas à Página. |
| `SlugListPageAgencies` | `"FACEBOOK_LIST_PAGE_AGENCIES"` | Slug "FACEBOOK_LIST_PAGE_AGENCIES" da ferramenta que lista as agências parceiras com permissão para atuar na Página. |
| `SlugListPageAlbums` | `"FACEBOOK_LIST_PAGE_ALBUMS"` | Slug "FACEBOOK_LIST_PAGE_ALBUMS" da ferramenta que traz os álbuns de fotos organizados na Página do Facebook. |
| `SlugListPageAssignedUsers` | `"FACEBOOK_LIST_PAGE_ASSIGNED_USERS"` | Slug "FACEBOOK_LIST_PAGE_ASSIGNED_USERS" da ferramenta que lista as pessoas do Gerenciador de Negócios atribuídas à Página e suas tarefas. |
| `SlugListPageAuthoredPosts` | `"FACEBOOK_LIST_PAGE_AUTHORED_POSTS"` | Slug "FACEBOOK_LIST_PAGE_AUTHORED_POSTS" da ferramenta que consulta as publicações criadas pela própria Página no feed. |
| `SlugListPageBlockedUsers` | `"FACEBOOK_LIST_PAGE_BLOCKED_USERS"` | Slug "FACEBOOK_LIST_PAGE_BLOCKED_USERS" da ferramenta que exibe a lista de perfis bloqueados pela Página. |
| `SlugListPageCallToActions` | `"FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS"` | Slug "FACEBOOK_LIST_PAGE_CALL_TO_ACTIONS" da ferramenta que consulta os botões de ação configurados no topo da Página. |
| `SlugListPageCanvasElements` | `"FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS"` | Slug "FACEBOOK_LIST_PAGE_CANVAS_ELEMENTS" da ferramenta que traz os blocos internos de conteúdo das Experiências Instantâneas da Página. |
| `SlugListPageCanvases` | `"FACEBOOK_LIST_PAGE_CANVASES"` | Slug "FACEBOOK_LIST_PAGE_CANVASES" da ferramenta que lista as Experiências Instantâneas (Canvas) da Página. |
| `SlugListPageCrosspostPages` | `"FACEBOOK_LIST_PAGE_CROSSPOST_PAGES"` | Slug "FACEBOOK_LIST_PAGE_CROSSPOST_PAGES" da ferramenta que lista as Páginas autorizadas a republicar vídeos em parceria com a sua Página. |
| `SlugListPageCustomLabels` | `"FACEBOOK_LIST_PAGE_CUSTOM_LABELS"` | Slug "FACEBOOK_LIST_PAGE_CUSTOM_LABELS" da ferramenta que consulta as etiquetas personalizadas criadas para organizar conversas no Messenger. |
| `SlugListPageEvents` | `"FACEBOOK_LIST_PAGE_EVENTS"` | Slug "FACEBOOK_LIST_PAGE_EVENTS" da ferramenta que retorna os eventos passados ou futuros divulgados pela Página. |
| `SlugListPageImageCopyrights` | `"FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS"` | Slug "FACEBOOK_LIST_PAGE_IMAGE_COPYRIGHTS" da ferramenta que lista os registros de proteção autoral de imagens cadastrados pela Página. |
| `SlugListPageLeadgenForms` | `"FACEBOOK_LIST_PAGE_LEADGEN_FORMS"` | Slug "FACEBOOK_LIST_PAGE_LEADGEN_FORMS" da ferramenta que traz os formulários instantâneos de geração de cadastros (Lead Ads) da Página. |
| `SlugListPageLikedPages` | `"FACEBOOK_LIST_PAGE_LIKED_PAGES"` | Slug "FACEBOOK_LIST_PAGE_LIKED_PAGES" da ferramenta que consulta outras Páginas do Facebook curtidas pela sua Página. |
| `SlugListPageLocations` | `"FACEBOOK_LIST_PAGE_LOCATIONS"` | Slug "FACEBOOK_LIST_PAGE_LOCATIONS" da ferramenta que lista as Páginas de filiais ou endereços físicos vinculados a uma Página matriz. |
| `SlugListPageMediaFingerprints` | `"FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS"` | Slug "FACEBOOK_LIST_PAGE_MEDIA_FINGERPRINTS" da ferramenta que retorna as assinaturas digitais de mídia cadastradas para proteção de conteúdo da Página. |
| `SlugListPageMessageTemplates` | `"FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES"` | Slug "FACEBOOK_LIST_PAGE_MESSAGE_TEMPLATES" da ferramenta que lista os modelos de mensagem utilitária aprovados ou em análise no Messenger da Página. |
| `SlugListPageProductCatalogs` | `"FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS"` | Slug "FACEBOOK_LIST_PAGE_PRODUCT_CATALOGS" da ferramenta que busca os catálogos de produtos conectados à loja da Página. |
| `SlugListPageRecommendations` | `"FACEBOOK_LIST_PAGE_RECOMMENDATIONS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PAGE_RECOMMENDATIONS") que lista avaliações e recomendações deixadas por clientes na Página. |
| `SlugListPageReels` | `"FACEBOOK_LIST_PAGE_REELS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PAGE_REELS") que consulta os Reels publicados ou salvos na Página. |
| `SlugListPageStories` | `"FACEBOOK_LIST_PAGE_STORIES"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PAGE_STORIES") que recupera os stories criados pela Página. |
| `SlugListPageSubscribedApps` | `"FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PAGE_SUBSCRIBED_APPS") que lista os aplicativos conectados aos webhooks da Página. |
| `SlugListPageTabs` | `"FACEBOOK_LIST_PAGE_TABS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PAGE_TABS") que retorna as abas configuradas na navegação da Página. |
| `SlugListPageVideoPlaylists` | `"FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PAGE_VIDEO_PLAYLISTS") que lista as playlists de vídeos organizadas na Página. |
| `SlugListPageVisitorPosts` | `"FACEBOOK_LIST_PAGE_VISITOR_POSTS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PAGE_VISITOR_POSTS") que busca publicações feitas por visitantes na linha do tempo da Página. |
| `SlugListPermissions` | `"FACEBOOK_LIST_PERMISSIONS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PERMISSIONS") que consulta as permissões concedidas ou recusadas pelo usuário conectado. |
| `SlugListPublishedPagePosts` | `"FACEBOOK_LIST_PUBLISHED_PAGE_POSTS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_PUBLISHED_PAGE_POSTS") que lista apenas as publicações já visíveis ao público na Página. |
| `SlugListVideoCaptions` | `"FACEBOOK_LIST_VIDEO_CAPTIONS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_VIDEO_CAPTIONS") que lista as faixas de legenda vinculadas a um vídeo da Página. |
| `SlugListVideoTags` | `"FACEBOOK_LIST_VIDEO_TAGS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_VIDEO_TAGS") que retorna as marcações de pessoas ou perfis feitas em um vídeo. |
| `SlugListVideoThumbnails` | `"FACEBOOK_LIST_VIDEO_THUMBNAILS"` | Identificador da ferramenta no Composio ("FACEBOOK_LIST_VIDEO_THUMBNAILS") que lista as miniaturas de capa disponíveis para um vídeo. |
| `SlugMarkMessageSeen` | `"FACEBOOK_MARK_MESSAGE_SEEN"` | Identificador da ferramenta no Composio ("FACEBOOK_MARK_MESSAGE_SEEN") que envia o sinal de leitura de mensagem em uma conversa do Messenger. |
| `SlugPassMessengerThreadControl` | `"FACEBOOK_PASS_MESSENGER_THREAD_CONTROL"` | Identificador da ferramenta no Composio ("FACEBOOK_PASS_MESSENGER_THREAD_CONTROL") que transfere o atendimento de uma conversa no Messenger para outro aplicativo ou para a caixa de entrada. |
| `SlugPublishPagePhotoStory` | `"FACEBOOK_PUBLISH_PAGE_PHOTO_STORY"` | Identificador da ferramenta no Composio ("FACEBOOK_PUBLISH_PAGE_PHOTO_STORY") que publica uma foto já enviada como story da Página. |
| `SlugPublishPageReel` | `"FACEBOOK_PUBLISH_PAGE_REEL"` | Identificador da ferramenta no Composio ("FACEBOOK_PUBLISH_PAGE_REEL") que envia e publica, agenda ou salva como rascunho um Reel na Página. |
| `SlugPublishScheduledPost` | `"FACEBOOK_PUBLISH_SCHEDULED_POST"` | Identificador da ferramenta no Composio ("FACEBOOK_PUBLISH_SCHEDULED_POST") que libera imediatamente um post agendado ou não publicado na Página. |
| `SlugRefreshURLScrape` | `"FACEBOOK_REFRESH_URL_SCRAPE"` | Identificador da ferramenta no Composio ("FACEBOOK_REFRESH_URL_SCRAPE") que força o Facebook a reler os metadados e a prévia de um endereço web. |
| `SlugReleaseMessengerThreadControl` | `"FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL"` | Identificador da ferramenta no Composio ("FACEBOOK_RELEASE_MESSENGER_THREAD_CONTROL") que libera o controle da conversa no Messenger para devolvê-la ao receptor principal. |
| `SlugRemovePageLocation` | `"FACEBOOK_REMOVE_PAGE_LOCATION"` | Identificador da ferramenta no Composio ("FACEBOOK_REMOVE_PAGE_LOCATION") que desvincula filiais ou lojas físicas da Página matriz. |
| `SlugRemovePageTask` | `"FACEBOOK_REMOVE_PAGE_TASK"` | Identificador da ferramenta no Composio ("FACEBOOK_REMOVE_PAGE_TASK") que revoga as tarefas administrativas de um colaborador na Página. |
| `SlugRequestMessengerThreadControl` | `"FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL"` | Identificador da ferramenta no Composio ("FACEBOOK_REQUEST_MESSENGER_THREAD_CONTROL") que solicita ao aplicativo dono atual o controle de uma conversa no Messenger. |
| `SlugReschedulePost` | `"FACEBOOK_RESCHEDULE_POST"` | Identificador da ferramenta no Composio ("FACEBOOK_RESCHEDULE_POST") que altera a data e a hora de um post agendado na Página. |
| `SlugSearchAdTargetingOptions` | `"FACEBOOK_SEARCH_AD_TARGETING_OPTIONS"` | Identificador da ferramenta no Composio ("FACEBOOK_SEARCH_AD_TARGETING_OPTIONS") que pesquisa interesses, comportamentos, cargos e outros alvos de segmentação de anúncios. |
| `SlugSearchGeographicTargetingLocations` | `"FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS"` | Identificador da ferramenta no Composio ("FACEBOOK_SEARCH_GEOGRAPHIC_TARGETING_LOCATIONS") que pesquisa países, estados, cidades e bairros para segmentação geográfica de anúncios. |
| `SlugSearchPages` | `"FACEBOOK_SEARCH_PAGES"` | Slug da ferramenta no Composio ("FACEBOOK_SEARCH_PAGES") que pesquisa Páginas públicas no Facebook por termo ou nome comercial. |
| `SlugSendMediaMessage` | `"FACEBOOK_SEND_MEDIA_MESSAGE"` | Slug da ferramenta no Composio ("FACEBOOK_SEND_MEDIA_MESSAGE") responsável por enviar imagem, vídeo, áudio ou arquivo a um cliente no Messenger. |
| `SlugSendMessage` | `"FACEBOOK_SEND_MESSAGE"` | Slug da ferramenta no Composio ("FACEBOOK_SEND_MESSAGE") usada para entregar uma mensagem de texto diretamente ao cliente pelo Messenger da Página. |
| `SlugSetPageProfilePicture` | `"FACEBOOK_SET_PAGE_PROFILE_PICTURE"` | Slug da ferramenta no Composio ("FACEBOOK_SET_PAGE_PROFILE_PICTURE") que atualiza a foto de perfil pública de uma Página administrada. |
| `SlugSetVideoThumbnail` | `"FACEBOOK_SET_VIDEO_THUMBNAIL"` | Slug da ferramenta no Composio ("FACEBOOK_SET_VIDEO_THUMBNAIL") que envia uma imagem para servir como capa de um vídeo da Página. |
| `SlugStartResumableUpload` | `"FACEBOOK_START_RESUMABLE_UPLOAD"` | Slug da ferramenta no Composio ("FACEBOOK_START_RESUMABLE_UPLOAD") que abre uma sessão de envio retomável de arquivo nos servidores da Meta. |
| `SlugSubscribePageApp` | `"FACEBOOK_SUBSCRIBE_PAGE_APP"` | Slug da ferramenta no Composio ("FACEBOOK_SUBSCRIBE_PAGE_APP") que inscreve o aplicativo conectado nos eventos de webhook de uma Página. |
| `SlugTakeMessengerThreadControl` | `"FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL"` | Slug da ferramenta no Composio ("FACEBOOK_TAKE_MESSENGER_THREAD_CONTROL") que puxa o controle de uma conversa no Messenger para o aplicativo principal. |
| `SlugToggleTypingIndicator` | `"FACEBOOK_TOGGLE_TYPING_INDICATOR"` | Slug da ferramenta no Composio ("FACEBOOK_TOGGLE_TYPING_INDICATOR") que liga ou desliga o aviso de digitação para o cliente no Messenger. |
| `SlugUnblockPageUser` | `"FACEBOOK_UNBLOCK_PAGE_USER"` | Slug da ferramenta no Composio ("FACEBOOK_UNBLOCK_PAGE_USER") que retira o bloqueio de uma pessoa na Página do Facebook. |
| `SlugUnlikePostOrComment` | `"FACEBOOK_UNLIKE_POST_OR_COMMENT"` | Slug da ferramenta no Composio ("FACEBOOK_UNLIKE_POST_OR_COMMENT") que remove a curtida feita anteriormente em um post ou comentário. |
| `SlugUpdateComment` | `"FACEBOOK_UPDATE_COMMENT"` | Slug da ferramenta no Composio ("FACEBOOK_UPDATE_COMMENT") que altera o texto ou a visibilidade de um comentário existente na Página. |
| `SlugUpdateMessengerProfile` | `"FACEBOOK_UPDATE_MESSENGER_PROFILE"` | Slug da ferramenta no Composio ("FACEBOOK_UPDATE_MESSENGER_PROFILE") que grava saudação, menu fixo, perguntas iniciais e domínios liberados do Messenger. |
| `SlugUpdatePageConfiguration` | `"FACEBOOK_UPDATE_PAGE_CONFIGURATION"` | Slug da ferramenta no Composio ("FACEBOOK_UPDATE_PAGE_CONFIGURATION") para ajustar uma opção isolada da Página (marcada como obsoleta no toolkit; prefira SlugUpdatePageSettings). |
| `SlugUpdatePageSettings` | `"FACEBOOK_UPDATE_PAGE_SETTINGS"` | Slug da ferramenta no Composio ("FACEBOOK_UPDATE_PAGE_SETTINGS") que atualiza informações institucionais da Página, como telefone, site, e-mail e descrição. |
| `SlugUpdatePost` | `"FACEBOOK_UPDATE_POST"` | Slug da ferramenta no Composio ("FACEBOOK_UPDATE_POST") que edita o texto e os metadados de uma publicação já existente na Página. |
| `SlugUploadAlbumPhoto` | `"FACEBOOK_UPLOAD_ALBUM_PHOTO"` | Slug da ferramenta no Composio ("FACEBOOK_UPLOAD_ALBUM_PHOTO") que adiciona uma foto a um álbum específico da Página. |
| `SlugUploadPhoto` | `"FACEBOOK_UPLOAD_PHOTO"` | Slug da ferramenta no Composio ("FACEBOOK_UPLOAD_PHOTO") que sobe uma foto isolada para a Página (marcada como obsoleta no toolkit; prefira SlugCreatePhotoPost). |
| `SlugUploadPhotosBatch` | `"FACEBOOK_UPLOAD_PHOTOS_BATCH"` | Slug da ferramenta no Composio ("FACEBOOK_UPLOAD_PHOTOS_BATCH") que envia várias fotos de uma só vez para a Página ou para um álbum. |
| `SlugUploadResumableFile` | `"FACEBOOK_UPLOAD_RESUMABLE_FILE"` | Slug da ferramenta no Composio ("FACEBOOK_UPLOAD_RESUMABLE_FILE") que transmite os bytes do arquivo para uma sessão de envio retomável já aberta. |
| `SlugUploadVideo` | `"FACEBOOK_UPLOAD_VIDEO"` | Slug da ferramenta no Composio ("FACEBOOK_UPLOAD_VIDEO") que envia um vídeo para a Página (marcada como obsoleta no toolkit; prefira SlugCreateVideoPost). |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrCommentResultUncertain` | A publicação do comentário terminou sem devolver o identificador do comentário. Confira o post no Facebook antes de tentar novamente para evitar resposta duplicada. |
| `ErrCursorLoop` | A paginação devolveu um cursor já consultado anteriormente. ListPages interrompeu a leitura e retornou as Páginas já coletadas até esse ponto. |
| `ErrMessageResultUncertain` | O envio no Messenger concluiu sem devolver o identificador da mensagem. Verifique a conversa antes de reenviar para não mandar duas vezes ao cliente. |
| `ErrProviderAPI` | A Graph API da Meta recusou a operação por permissão insuficiente, token vencido, política da Página ou conta de anúncios. Extraia *ProviderError com errors.As para ler Code, Subcode, Status, Message e FBTraceID. |
| `ErrPublishResultUncertain` | A publicação foi aceita sem retornar o identificador do post ou da foto. Confira a Página do Facebook antes de repetir para evitar post duplicado. |
| `ErrScheduleOutOfRange` | A data de agendamento informada está fora da janela aceita pela Meta (mínimo de 10 minutos no futuro para posts de texto e entre 10 minutos e 6 meses para reagendamentos). |
| `ErrUnrecognizedResponse` | A ferramenta retornou sem erro, mas em um formato JSON inesperado para o atalho. Inspecione Raw e LogID no resultado retornado. |

