# Referência de métodos do Eduzz SDK para Go

SDK da Promovaweb para você integrar a Eduzz no seu sistema desenvolvido em Go.

## Sumário

- [Accounts](methods/accounts.md)
  - [`Accounts.Me`](methods/accounts.md#accountsme): Consulta o perfil básico do usuário autenticado na conta Eduzz.
- [Alpaclass](methods/alpaclass.md)
  - [`Alpaclass.CreateStudent`](methods/alpaclass.md#alpaclasscreatestudent): Cadastra um novo aluno em uma escola do Alpaclass. Pode disparar e-mail de boas-vindas ao aluno e não repete automaticamente em caso de falha.
  - [`Alpaclass.GetDelivery`](methods/alpaclass.md#alpaclassgetdelivery): Consulta os detalhes de um pacote de entrega específico no Alpaclass.
  - [`Alpaclass.GetStudent`](methods/alpaclass.md#alpaclassgetstudent): Consulta os dados cadastrais completos de um aluno específico no Alpaclass.
  - [`Alpaclass.ListDeliveries`](methods/alpaclass.md#alpaclasslistdeliveries): Lista uma página de pacotes de entrega configurados para uma equipe no Alpaclass.
  - [`Alpaclass.ListDeliveryCourses`](methods/alpaclass.md#alpaclasslistdeliverycourses): Lista uma página de cursos incluídos em um pacote de entrega do Alpaclass.
  - [`Alpaclass.ListStudentEnrollments`](methods/alpaclass.md#alpaclassliststudentenrollments): Lista uma página de matrículas de um aluno em uma escola do Alpaclass.
  - [`Alpaclass.ListStudents`](methods/alpaclass.md#alpaclassliststudents): Lista uma página de alunos cadastrados em uma escola do Alpaclass com filtros por e-mail, documento e período.
  - [`Alpaclass.ListTeams`](methods/alpaclass.md#alpaclasslistteams): Lista as escolas e equipes cadastradas no Alpaclass vinculadas à conta do produtor.
  - [`Alpaclass.ReplaceEnrollmentCertificate`](methods/alpaclass.md#alpaclassreplaceenrollmentcertificate): Substitui o arquivo de certificado vinculado a uma matrícula no Alpaclass. Atenção: sobrescreve o certificado anterior sem desfazer automaticamente e não repete em falha.
  - [`Alpaclass.SetStudentPendingDocuments`](methods/alpaclass.md#alpaclasssetstudentpendingdocuments): Marca ou remove o sinalizador de pendência documental de um aluno no Alpaclass. Não repete automaticamente em falha.
  - [`Alpaclass.StudentsIter`](methods/alpaclass.md#alpaclassstudentsiter): Percorre automaticamente todas as páginas de alunos de uma escola no Alpaclass.
- [Blinket](methods/blinket.md)
  - [`Blinket.AddAttendanceManually`](methods/blinket.md#blinketaddattendancemanually): Inclui manualmente um participante na lista de presença de um evento no Blinket. Não repete automaticamente em falha.
  - [`Blinket.AssignAttendanceTag`](methods/blinket.md#blinketassignattendancetag): Vincula participantes (por ID ou por e-mail) a uma etiqueta no Blinket. Não repete automaticamente.
  - [`Blinket.CheckIn`](methods/blinket.md#blinketcheckin): Registra ou desfaz o check-in de um ou mais participantes em um dia do evento no Blinket. Não repete automaticamente.
  - [`Blinket.CreateAttendanceTag`](methods/blinket.md#blinketcreateattendancetag): Cria uma nova etiqueta colorida para segmentar participantes no Blinket. Não repete automaticamente.
  - [`Blinket.DeleteAttendanceTag`](methods/blinket.md#blinketdeleteattendancetag): Remove permanentemente uma etiqueta de participantes no Blinket. Esta ação não pode ser desfeita e não repete automaticamente.
  - [`Blinket.EventsIter`](methods/blinket.md#blinketeventsiter): Percorre automaticamente todas as páginas de eventos do Blinket.
  - [`Blinket.GetEvent`](methods/blinket.md#blinketgetevent): Consulta os detalhes completos de um evento no Blinket, incluindo endereço, ingressos e lotes.
  - [`Blinket.ListAttendanceTagMembers`](methods/blinket.md#blinketlistattendancetagmembers): Lista os identificadores dos participantes associados a uma etiqueta no Blinket.
  - [`Blinket.ListAttendanceTags`](methods/blinket.md#blinketlistattendancetags): Lista uma página de etiquetas usadas para agrupar participantes nos eventos do Blinket.
  - [`Blinket.ListAttendancesByEvent`](methods/blinket.md#blinketlistattendancesbyevent): Lista uma página de participantes inscritos em um evento do Blinket com filtros por busca, ingresso, tag e status.
  - [`Blinket.ListEvents`](methods/blinket.md#blinketlistevents): Lista uma página de eventos cadastrados no Blinket, com filtros por busca, tipo e período.
  - [`Blinket.RemoveAttendanceTagMembers`](methods/blinket.md#blinketremoveattendancetagmembers): Desvincula todos os participantes associados a uma etiqueta no Blinket. Atenção: altera os vínculos em lote e não repete automaticamente.
  - [`Blinket.ResendTicketEmail`](methods/blinket.md#blinketresendticketemail): Reenvia o e-mail com o ingresso do evento para o participante no Blinket. Atenção: envia e-mail diretamente ao cliente final e não repete automaticamente.
  - [`Blinket.UpdateAttendanceByInviteKey`](methods/blinket.md#blinketupdateattendancebyinvitekey): Atualiza os dados cadastrais de um participante no Blinket usando a chave única do ingresso (inviteKey). Não repete automaticamente.
  - [`Blinket.UpdateAttendanceTag`](methods/blinket.md#blinketupdateattendancetag): Atualiza título ou cor de uma etiqueta de participantes existente no Blinket. Não repete automaticamente.
- [HeyCamp](methods/heycamp.md)
  - [`HeyCamp.BulkDeleteMembers`](methods/heycamp.md#heycampbulkdeletemembers): Remove membros em lote da comunidade HeyCamp. Atenção: exclusão em massa irreversível que nunca repete automaticamente.
  - [`HeyCamp.CreateInvitation`](methods/heycamp.md#heycampcreateinvitation): Cria um convite de acesso para uma comunidade e espaço no HeyCamp. Atenção: pode enviar e-mail de convite ao destinatário final e não repete automaticamente.
  - [`HeyCamp.DeleteMember`](methods/heycamp.md#heycampdeletemember): Remove permanentemente um membro de uma comunidade no HeyCamp. Esta ação não pode ser desfeita e não repete automaticamente.
  - [`HeyCamp.GetMember`](methods/heycamp.md#heycampgetmember): Consulta os dados completos de um membro específico em uma comunidade do HeyCamp.
  - [`HeyCamp.GetPost`](methods/heycamp.md#heycampgetpost): Consulta os detalhes completos de uma publicação específica em uma comunidade do HeyCamp.
  - [`HeyCamp.ListInvitations`](methods/heycamp.md#heycamplistinvitations): Lista uma página de convites emitidos para uma comunidade no HeyCamp, com filtro por status.
  - [`HeyCamp.ListMemberComments`](methods/heycamp.md#heycamplistmembercomments): Lista uma página do ranking de membros por quantidade de comentários na comunidade HeyCamp.
  - [`HeyCamp.ListMemberLikes`](methods/heycamp.md#heycamplistmemberlikes): Lista uma página do ranking de membros por quantidade de curtidas na comunidade HeyCamp.
  - [`HeyCamp.ListMembers`](methods/heycamp.md#heycamplistmembers): Lista uma página de membros de uma comunidade no HeyCamp com filtros por status e período.
  - [`HeyCamp.ListPostComments`](methods/heycamp.md#heycamplistpostcomments): Lista os comentários e respostas publicados em uma postagem da comunidade HeyCamp.
  - [`HeyCamp.ListPosts`](methods/heycamp.md#heycamplistposts): Lista uma página de publicações de uma comunidade no HeyCamp.
  - [`HeyCamp.ListSpaces`](methods/heycamp.md#heycamplistspaces): Lista uma página de espaços dentro de uma comunidade no HeyCamp.
  - [`HeyCamp.TopCommentedPosts`](methods/heycamp.md#heycamptopcommentedposts): Lista as publicações mais comentadas de uma comunidade HeyCamp em um período de dias.
  - [`HeyCamp.TopLikedPosts`](methods/heycamp.md#heycamptoplikedposts): Lista as publicações mais curtidas de uma comunidade HeyCamp em um período de dias.
  - [`HeyCamp.TotalPostComments`](methods/heycamp.md#heycamptotalpostcomments): Retorna a contagem total de comentários feitos nas publicações da comunidade HeyCamp no período escolhido.
  - [`HeyCamp.UpdateMember`](methods/heycamp.md#heycampupdatemember): Atualiza o e-mail ou as redes sociais de um membro no HeyCamp. Não repete automaticamente em falha.
- [MyEduzz](methods/myeduzz.md)
  - [`MyEduzz.AddAdditionalCharge`](methods/myeduzz.md#myeduzzaddadditionalcharge): Lança uma cobrança avulsa extra em uma assinatura existente no MyEduzz. Atenção: movimenta dinheiro, pode avisar o cliente final e não pode ser desfeita automaticamente. Nunca repete em falha.
  - [`MyEduzz.AffiliateFiscalDocumentsIter`](methods/myeduzz.md#myeduzzaffiliatefiscaldocumentsiter): Percorre automaticamente todas as páginas de documentos fiscais de afiliados no MyEduzz.
  - [`MyEduzz.AffiliatesIter`](methods/myeduzz.md#myeduzzaffiliatesiter): Percorre automaticamente todas as páginas de afiliados do MyEduzz.
  - [`MyEduzz.BulkCancelSubscriptions`](methods/myeduzz.md#myeduzzbulkcancelsubscriptions): Cancela várias assinaturas em lote no MyEduzz. Atenção: interrompe cobranças recorrentes, pode avisar os assinantes e nunca repete automaticamente.
  - [`MyEduzz.BuyerFiscalDocumentsIter`](methods/myeduzz.md#myeduzzbuyerfiscaldocumentsiter): Percorre automaticamente todas as páginas de documentos fiscais de compradores no MyEduzz.
  - [`MyEduzz.ChangeAffiliateFiscalDocumentStatus`](methods/myeduzz.md#myeduzzchangeaffiliatefiscaldocumentstatus): Altera o status de um documento fiscal de afiliado no MyEduzz. Não repete automaticamente em falha.
  - [`MyEduzz.ChangeBuyerFiscalDocumentStatus`](methods/myeduzz.md#myeduzzchangebuyerfiscaldocumentstatus): Altera o status de um documento fiscal de comprador no MyEduzz. Não repete automaticamente em falha.
  - [`MyEduzz.ChangeRecurringDate`](methods/myeduzz.md#myeduzzchangerecurringdate): Altera o dia de cobrança recorrente de uma assinatura no MyEduzz. Atenção: modifica o calendário financeiro do cliente e nunca repete automaticamente.
  - [`MyEduzz.ChargebacksIter`](methods/myeduzz.md#myeduzzchargebacksiter): Percorre automaticamente todas as páginas de contestações de pagamento no MyEduzz.
  - [`MyEduzz.CustomersIter`](methods/myeduzz.md#myeduzzcustomersiter): Percorre automaticamente todas as páginas de clientes cadastrados no MyEduzz.
  - [`MyEduzz.FinancialStatementIter`](methods/myeduzz.md#myeduzzfinancialstatementiter): Percorre automaticamente todas as páginas do extrato financeiro do MyEduzz.
  - [`MyEduzz.GetCustomerByEmail`](methods/myeduzz.md#myeduzzgetcustomerbyemail): Busca o cadastro completo de um cliente pelo e-mail no MyEduzz.
  - [`MyEduzz.GetProduct`](methods/myeduzz.md#myeduzzgetproduct): Consulta os detalhes completos de um produto específico no MyEduzz.
  - [`MyEduzz.GetSale`](methods/myeduzz.md#myeduzzgetsale): Consulta os detalhes completos de uma venda específica no MyEduzz.
  - [`MyEduzz.GetSubscription`](methods/myeduzz.md#myeduzzgetsubscription): Consulta os detalhes completos de uma assinatura específica no MyEduzz.
  - [`MyEduzz.GetSubscriptionCustomer`](methods/myeduzz.md#myeduzzgetsubscriptioncustomer): Consulta os dados do assinante e todas as assinaturas ligadas a um e-mail no MyEduzz.
  - [`MyEduzz.ListAffiliateFiscalDocuments`](methods/myeduzz.md#myeduzzlistaffiliatefiscaldocuments): Lista uma página de documentos fiscais de afiliados no MyEduzz.
  - [`MyEduzz.ListAffiliates`](methods/myeduzz.md#myeduzzlistaffiliates): Lista uma página de afiliados da conta MyEduzz, podendo filtrar por produtos específicos.
  - [`MyEduzz.ListBuyerFiscalDocuments`](methods/myeduzz.md#myeduzzlistbuyerfiscaldocuments): Lista uma página de documentos fiscais de compradores (notas fiscais de venda) no MyEduzz.
  - [`MyEduzz.ListChargebacks`](methods/myeduzz.md#myeduzzlistchargebacks): Lista uma página de contestações de pagamento (chargebacks) no MyEduzz.
  - [`MyEduzz.ListCustomers`](methods/myeduzz.md#myeduzzlistcustomers): Lista uma página de clientes cadastrados na conta MyEduzz com filtro por período.
  - [`MyEduzz.ListFinancialStatement`](methods/myeduzz.md#myeduzzlistfinancialstatement): Lista uma página de lançamentos do extrato financeiro na API v2 do MyEduzz.
  - [`MyEduzz.ListProductCampaigns`](methods/myeduzz.md#myeduzzlistproductcampaigns): Lista as campanhas de divulgação configuradas para um produto no MyEduzz.
  - [`MyEduzz.ListProductCoupons`](methods/myeduzz.md#myeduzzlistproductcoupons): Lista uma página de cupons de desconto cadastrados nos produtos do MyEduzz.
  - [`MyEduzz.ListProductOffers`](methods/myeduzz.md#myeduzzlistproductoffers): Lista as ofertas configuradas para um produto no MyEduzz, incluindo links de checkout e preços.
  - [`MyEduzz.ListProductPartners`](methods/myeduzz.md#myeduzzlistproductpartners): Lista os coprodutores e parceiros vinculados a um produto no MyEduzz com comissões e permissões.
  - [`MyEduzz.ListProducts`](methods/myeduzz.md#myeduzzlistproducts): Lista uma página de produtos cadastrados na conta MyEduzz.
  - [`MyEduzz.ListSales`](methods/myeduzz.md#myeduzzlistsales): Lista uma página de vendas no MyEduzz com filtros por período, status, produto, afiliado, contrato e comprador.
  - [`MyEduzz.ListSubscriptionInvoices`](methods/myeduzz.md#myeduzzlistsubscriptioninvoices): Lista as faturas vinculadas a uma assinatura específica no MyEduzz.
  - [`MyEduzz.ListSubscriptions`](methods/myeduzz.md#myeduzzlistsubscriptions): Lista uma página de contratos de assinatura no MyEduzz com filtro por período.
  - [`MyEduzz.ListTransfers`](methods/myeduzz.md#myeduzzlisttransfers): Lista uma página de transferências bancárias (saques) realizadas na conta MyEduzz.
  - [`MyEduzz.ProductCouponsIter`](methods/myeduzz.md#myeduzzproductcouponsiter): Percorre automaticamente todas as páginas de cupons de produtos no MyEduzz.
  - [`MyEduzz.ProductsIter`](methods/myeduzz.md#myeduzzproductsiter): Percorre automaticamente todas as páginas de produtos do MyEduzz.
  - [`MyEduzz.ReactivateSubscription`](methods/myeduzz.md#myeduzzreactivatesubscription): Reativa uma assinatura cancelada ou suspensa no MyEduzz. Atenção: retoma cobranças recorrentes, pode avisar o cliente final e nunca repete automaticamente.
  - [`MyEduzz.SalesIter`](methods/myeduzz.md#myeduzzsalesiter): Percorre automaticamente todas as páginas de vendas do MyEduzz que atendem aos filtros informados.
  - [`MyEduzz.SalesSummary`](methods/myeduzz.md#myeduzzsalessummary): Retorna o resumo financeiro consolidado das vendas no MyEduzz, incluindo ganho bruto, líquido, taxas e comissões.
  - [`MyEduzz.SendCardChangeEmail`](methods/myeduzz.md#myeduzzsendcardchangeemail): Dispara ao assinante um e-mail com link para cadastrar um novo cartão de crédito na assinatura. Atenção: envia mensagem diretamente ao cliente final e nunca repete automaticamente.
  - [`MyEduzz.SubscriptionsIter`](methods/myeduzz.md#myeduzzsubscriptionsiter): Percorre automaticamente todas as páginas de assinaturas do MyEduzz.
  - [`MyEduzz.TransfersIter`](methods/myeduzz.md#myeduzztransfersiter): Percorre automaticamente todas as páginas de transferências bancárias do MyEduzz.
- [Nutror](methods/nutror.md)
  - [`Nutror.BlockEnrollment`](methods/nutror.md#nutrorblockenrollment): Bloqueia o acesso de uma matrícula específica no Nutror. Não repete automaticamente em falha.
  - [`Nutror.CreateCommentAnswer`](methods/nutror.md#nutrorcreatecommentanswer): Publica uma resposta em um comentário de aula no Nutror. Não repete automaticamente em falha.
  - [`Nutror.DeleteAnswer`](methods/nutror.md#nutrordeleteanswer): Remove permanentemente uma resposta de comentário no Nutror. Não pode ser desfeita e não repete automaticamente.
  - [`Nutror.DeleteComment`](methods/nutror.md#nutrordeletecomment): Exclui permanentemente um comentário de aula no Nutror. Não pode ser desfeita e não repete automaticamente.
  - [`Nutror.DeleteCourse`](methods/nutror.md#nutrordeletecourse): Exclui permanentemente um curso no Nutror. Atenção: ação destrutiva que não pode ser desfeita e nunca repete automaticamente.
  - [`Nutror.DeleteCourseModule`](methods/nutror.md#nutrordeletecoursemodule): Exclui permanentemente um módulo de um curso no Nutror. Não pode ser desfeita e não repete automaticamente.
  - [`Nutror.DeleteEnrollment`](methods/nutror.md#nutrordeleteenrollment): Remove permanentemente uma matrícula no Nutror. Não pode ser desfeita e não repete automaticamente.
  - [`Nutror.DeleteStudent`](methods/nutror.md#nutrordeletestudent): Remove permanentemente um aluno no Nutror. Atenção: ação irreversível que apaga o cadastro do aluno e nunca repete automaticamente.
  - [`Nutror.ExtendEnrollmentAccess`](methods/nutror.md#nutrorextendenrollmentaccess): Estende a data de expiração do acesso de uma matrícula no Nutror. Não repete automaticamente.
  - [`Nutror.GetComment`](methods/nutror.md#nutrorgetcomment): Consulta os detalhes de um comentário específico de aula no Nutror.
  - [`Nutror.GetCourse`](methods/nutror.md#nutrorgetcourse): Consulta os detalhes completos de um curso no Nutror, incluindo personalização, certificado e pixels.
  - [`Nutror.GetCourseModule`](methods/nutror.md#nutrorgetcoursemodule): Consulta os detalhes de um módulo específico de um curso no Nutror.
  - [`Nutror.GetLesson`](methods/nutror.md#nutrorgetlesson): Consulta os detalhes de uma aula específica no Nutror.
  - [`Nutror.GetStudent`](methods/nutror.md#nutrorgetstudent): Consulta o perfil de um aluno específico no Nutror pelo identificador.
  - [`Nutror.ListCommentAnswers`](methods/nutror.md#nutrorlistcommentanswers): Lista uma página de respostas publicadas em um comentário de aula no Nutror.
  - [`Nutror.ListComments`](methods/nutror.md#nutrorlistcomments): Lista uma página de comentários feitos nas aulas do Nutror com filtros por curso, aula, status e leitura.
  - [`Nutror.ListCourseModules`](methods/nutror.md#nutrorlistcoursemodules): Lista todos os módulos cadastrados em um curso do Nutror.
  - [`Nutror.ListCourses`](methods/nutror.md#nutrorlistcourses): Lista os cursos cadastrados na área de membros Nutror da conta.
  - [`Nutror.ListStudentEnrollments`](methods/nutror.md#nutrorliststudentenrollments): Lista uma página de matrículas de um aluno no Nutror.
  - [`Nutror.ListStudents`](methods/nutror.md#nutrorliststudents): Lista uma página de alunos cadastrados no Nutror com filtros opcionais por e-mail ou ID.
  - [`Nutror.PatchComment`](methods/nutror.md#nutrorpatchcomment): Altera sinalizadores de moderação de um comentário no Nutror (fixado, aprovado, lido ou favorito). Não repete automaticamente.
  - [`Nutror.ReleaseEnrollmentModules`](methods/nutror.md#nutrorreleaseenrollmentmodules): Libera imediatamente todos os módulos bloqueados por prazo para uma matrícula no Nutror. Não repete automaticamente.
  - [`Nutror.StudentsIter`](methods/nutror.md#nutrorstudentsiter): Percorre automaticamente todas as páginas de alunos cadastrados no Nutror.
  - [`Nutror.UpdateCourse`](methods/nutror.md#nutrorupdatecourse): Atualiza informações básicas (título, descrição, autor e publicação) de um curso no Nutror. Não repete automaticamente.
  - [`Nutror.UpdateCourseAdvanced`](methods/nutror.md#nutrorupdatecourseadvanced): Atualiza configurações avançadas de um curso no Nutror, como prazo de acesso, certificado, pixels e suporte. Não repete automaticamente.
  - [`Nutror.UpdateCourseCustomization`](methods/nutror.md#nutrorupdatecoursecustomization): Atualiza imagens padrão de aulas, módulos e fundo visual de um curso no Nutror. Não repete automaticamente.
  - [`Nutror.UpdateCourseModule`](methods/nutror.md#nutrorupdatecoursemodule): Atualiza título, sequência, liberação e visibilidade de um módulo de curso no Nutror. Não repete automaticamente.
- [SafeVideo](methods/safevideo.md)
  - [`SafeVideo.DeleteMedia`](methods/safevideo.md#safevideodeletemedia): Exclui permanentemente um vídeo hospedado no SafeVideo. Atenção: não pode ser desfeita, remove o arquivo e interrompe players que incorporam o vídeo. Nunca repete automaticamente.
  - [`SafeVideo.DeleteMediaDomains`](methods/safevideo.md#safevideodeletemediadomains): Remove a restrição de domínios autorizados de um vídeo no SafeVideo. Não repete automaticamente.
  - [`SafeVideo.GetMedia`](methods/safevideo.md#safevideogetmedia): Consulta os detalhes completos de um vídeo hospedado no SafeVideo, incluindo arquivo original e resoluções codificadas.
  - [`SafeVideo.GetMediaEmbed`](methods/safevideo.md#safevideogetmediaembed): Obtém o link de incorporação (embed) de um vídeo hospedado no SafeVideo.
  - [`SafeVideo.ListMedias`](methods/safevideo.md#safevideolistmedias): Lista os vídeos e mídias hospedados na conta do SafeVideo com filtros opcionais por ID, título e tipo.
  - [`SafeVideo.SetMediaDomains`](methods/safevideo.md#safevideosetmediadomains): Define a lista de domínios autorizados a incorporar um vídeo do SafeVideo. Não repete automaticamente.
  - [`SafeVideo.UpdateMedia`](methods/safevideo.md#safevideoupdatemedia): Atualiza o título e a descrição de um vídeo hospedado no SafeVideo. Não repete automaticamente.
- [Sun](methods/sun.md)
  - [`Sun.CreateCart`](methods/sun.md#suncreatecart): Cria um carrinho pré-preenchido no checkout Sun e devolve o link de pagamento para redirecionar o comprador. Atenção: cria uma sessão comercial de cobrança e não repete automaticamente.
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.CreateSubscription`](methods/webhooks.md#webhookscreatesubscription): Cadastra uma nova assinatura de webhook apontando para a URL HTTPS do seu servidor. Não repete automaticamente em falha.
  - [`Webhooks.DeleteSubscriptionByID`](methods/webhooks.md#webhooksdeletesubscriptionbyid): Remove permanentemente uma assinatura de webhook pelo identificador. Não pode ser desfeita e interrompe entregas para o endpoint. Nunca repete automaticamente.
  - [`Webhooks.DeleteSubscriptionByURL`](methods/webhooks.md#webhooksdeletesubscriptionbyurl): Remove permanentemente assinaturas de webhook associadas à URL configurada. Não pode ser desfeita e interrompe entregas. Nunca repete automaticamente.
  - [`Webhooks.GetOriginSample`](methods/webhooks.md#webhooksgetoriginsample): Retorna um payload de exemplo oficial para um tipo de evento de webhook da Eduzz.
  - [`Webhooks.GetSecret`](methods/webhooks.md#webhooksgetsecret): Consulta a chave secreta usada pela Eduzz para assinar os webhooks com HMAC-SHA256.
  - [`Webhooks.ListOrigins`](methods/webhooks.md#webhookslistorigins): Lista as origens de eventos de webhook disponíveis na Eduzz (como MyEduzz, Nutror e Alpaclass) e seus respectivos eventos.
  - [`Webhooks.ListSubscriptions`](methods/webhooks.md#webhookslistsubscriptions): Lista as assinaturas de webhook cadastradas na conta, com filtro opcional por ID ou e-mail.
  - [`Webhooks.SendSample`](methods/webhooks.md#webhookssendsample): Dispara uma entrega de exemplo real para testar uma assinatura de webhook cadastrada. Não repete automaticamente.
  - [`Webhooks.UpdateSubscription`](methods/webhooks.md#webhooksupdatesubscription): Atualiza o nome, a URL, os eventos ou os filtros de uma assinatura de webhook existente. Não repete automaticamente.
  - [`Webhooks.UpdateSubscriptionStatus`](methods/webhooks.md#webhooksupdatesubscriptionstatus): Ativa ou desativa uma assinatura de webhook sem apagá-la. Não repete automaticamente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAuth`](#withauth): Define o autenticador aplicado a todas as requisições do cliente.
  - [`WithBaseURL`](#withbaseurl): Substitui a URL base padrão da API Eduzz. Aceita apenas HTTPS, exceto em endereços locais de loopback para testes.
  - [`WithHTTPClient`](#withhttpclient): Fornece um *http.Client base para o SDK clonar, preservando Transport e Jar sem alterar o cliente original.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para registrar resumos de depuração das chamadas sem expor credenciais ou corpos.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes lidos de qualquer resposta HTTP da Eduzz.
  - [`WithRetry`](#withretry): Configura a política de novas tentativas automáticas para falhas temporárias em chamadas somente leitura.
  - [`WithTimeout`](#withtimeout): Define o tempo limite por tentativa HTTP, cobrindo envio da requisição e leitura completa da resposta.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão enviado pelo SDK.
- [Webhooks](#webhooks)
  - [`KnownWebhookEvents`](#knownwebhookevents): Lista os 70 nomes de eventos de webhook oficialmente documentados na Eduzz.
  - [`ParseWebhook`](#parsewebhook): Valida a assinatura HMAC-SHA256 no cabeçalho x-signature, aplica o limite de tamanho e decodifica o evento de webhook da Eduzz.
  - [`ParseWebhookRequest`](#parsewebhookrequest): Lê a requisição HTTP recebida da Eduzz, valida a assinatura HMAC-SHA256 em x-signature com limite de tamanho e decodifica o evento.
  - [`VerifyWebhook`](#verifywebhook): Confere em tempo constante se o cabeçalho x-signature corresponde ao HMAC-SHA256 do corpo bruto do webhook.
  - [`WithWebhookHeader`](#withwebhookheader): Altera o nome do cabeçalho HTTP inspecionado para a assinatura HMAC do webhook (padrão x-signature).
  - [`WithWebhookMaxBytes`](#withwebhookmaxbytes): Altera o tamanho máximo permitido para o corpo do webhook em ParseWebhook e ParseWebhookRequest.
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyHeader`](#apikeyheader): Cria um autenticador que envia uma chave de API em um cabeçalho HTTP específico.
  - [`APIKeyQuery`](#apikeyquery): Cria um autenticador que envia uma chave de API como parâmetro na query string da URL.
  - [`AuthorizeURL`](#authorizeurl): Monta o endereço de autorização OAuth 2.0 da Eduzz para redirecionar o produtor e obter um código temporário.
  - [`BasicAuth`](#basicauth): Cria um autenticador HTTP Basic usando usuário e senha protegida em Secret.
  - [`BearerAuth`](#bearerauth): Cria um autenticador que envia um token Bearer fixo no cabeçalho Authorization.
  - [`ClientCredentials`](#clientcredentials): Cria uma fonte de tokens OAuth 2.0 com renovação single-flight e suporte a TokenStore compartilhado. Atenção: a Eduzz mantém apenas um access_token ativo por aplicativo; emitir outro invalida os anteriores.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas para requisições somente leitura.
  - [`ExchangeCode`](#exchangecode): Troca o código de autorização recebido no callback OAuth da Eduzz por um token de acesso.
  - [`FormatUTC`](#formatutc): Converte um time.Time do Go em texto UTC no formato esperado pelos filtros de data da API Eduzz.
  - [`NewClient`](#newclient): Cria um cliente da API Eduzz pronto para uso concorrente com as opções informadas.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente da API Eduzz lendo credenciais e ajustes das variáveis de ambiente EDUZZ_*.
  - [`NewDecimal`](#newdecimal): Valida um texto numérico e o converte em Decimal exato sem arredondamento de ponto flutuante.
  - [`NewSecret`](#newsecret): Encapsula um texto sensível em Secret para mascará-lo automaticamente em logs, fmt e JSON.
  - [`NoRetry`](#noretry): Devolve uma política que faz apenas uma tentativa HTTP, sem repetir em caso de erro.
  - [`TokenAuth`](#tokenauth): Cria um autenticador que obtém o token Bearer de uma TokenSource e coordena a renovação ao receber HTTP 401.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAuth

Define o autenticador aplicado a todas as requisições do cliente.

**Quando usar:** Use ao criar o cliente com NewClient para informar TokenAuth ou BearerAuth.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação de Authenticator usada em todas as requisições do cliente. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret("token-ficticio")))
fmt.Println(opt != nil)
```

### WithBaseURL

Substitui a URL base padrão da API Eduzz. Aceita apenas HTTPS, exceto em endereços locais de loopback para testes.

**Quando usar:** Use em testes locais com servidor falso ou ao direcionar chamadas para um proxy HTTPS.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | Endereço HTTPS base da API (HTTP permitido apenas em loopback para testes). |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithBaseURL("https://api.eduzz.com")
fmt.Println(opt != nil)
```

### WithHTTPClient

Fornece um *http.Client base para o SDK clonar, preservando Transport e Jar sem alterar o cliente original.

**Quando usar:** Use para configurar transporte TLS customizado, proxy corporativo ou pool de conexões.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP do Go clonado sem modificar o original. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithHTTPClient(&http.Client{})
fmt.Println(opt != nil)
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado em todas as requisições do cliente.

**Quando usar:** Use para enviar cabeçalhos extras de rastreamento ou correlação.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP ou parâmetro configurado. |
| `value` | `string` | Sim | Texto do valor passado para o cabeçalho ou protegido em Secret. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithHeader("X-Request-Source", "integracao-erp")
fmt.Println(opt != nil)
```

### WithLogger

Configura um *slog.Logger para registrar resumos de depuração das chamadas sem expor credenciais ou corpos.

**Quando usar:** Use para diagnosticar latência, códigos HTTP e novas tentativas em produção.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger para logs de depuração sem segredos. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithLogger(slog.Default())
fmt.Println(opt != nil)
```

### WithMaxResponseBytes

Define o limite máximo de bytes lidos de qualquer resposta HTTP da Eduzz.

**Quando usar:** Use para ajustar o limite de memória por resposta conforme o volume esperado.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo positivo em bytes. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithMaxResponseBytes(5 << 20)
fmt.Println(opt != nil)
```

### WithRetry

Configura a política de novas tentativas automáticas para falhas temporárias em chamadas somente leitura.

**Quando usar:** Use para ajustar quantidade de tentativas e esperas. Operações de escrita nunca se repetem automaticamente.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Total máximo de tentativas, incluindo a primeira. Valor 1 desliga retries. |
| `policy.MinDelay` | `time.Duration` | Não | Intervalo base usado para calcular a espera exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Intervalo máximo de espera entre tentativas, inclusive ao respeitar Retry-After. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithRetry(eduzz.DefaultRetryPolicy())
fmt.Println(opt != nil)
```

### WithTimeout

Define o tempo limite por tentativa HTTP, cobrindo envio da requisição e leitura completa da resposta.

**Quando usar:** Use para ajustar o tempo de espera padrão conforme a latência dos endpoints consultados.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva do limite de tempo. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := eduzz.WithTimeout(25 * time.Second)
fmt.Println(opt != nil)
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão enviado pelo SDK.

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
opt := eduzz.WithUserAgent("minha-app/1.0")
fmt.Println(opt != nil)
```

## Webhooks

### KnownWebhookEvents

Lista os 70 nomes de eventos de webhook oficialmente documentados na Eduzz.

**Quando usar:** Use para validar escolhas de eventos ou montar telas de configuração de webhooks.

```go
func KnownWebhookEvents() []WebhookEventType
```

**Retorno:** `[]WebhookEventType`. Slice com todos os tipos WebhookEventType conhecidos pelo SDK.

**Exemplo:**

```go
eventos := eduzz.KnownWebhookEvents()
fmt.Println(len(eventos))
```

### ParseWebhook

Valida a assinatura HMAC-SHA256 no cabeçalho x-signature, aplica o limite de tamanho e decodifica o evento de webhook da Eduzz.

**Quando usar:** Use quando você já leu os bytes brutos do corpo da requisição e precisa autenticar e decodificar o payload.

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes da requisição enviada pelo webhook da Eduzz. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida (precisa conter x-signature). |
| `secret` | `Secret` | Sim | Chave secreta de webhook obtida na Eduzz, encapsulada em Secret. |
| `opts` | `...WebhookOption` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `(WebhookEvent, error)`. Envelope WebhookEvent com identificador para deduplicação, tipo do evento e corpo bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da entrega do webhook, usado para deduplicação. |
| `Event` | `WebhookEventType` | Nome do evento disparado pela Eduzz. |
| `Data` | `json.RawMessage` | Corpo JSON bruto específico do evento recebido. |
| `SentDate` | `string` | Data e hora em que a Eduzz enviou a notificação. |

**Erros para tratar:**

- `ErrInvalidWebhookSignature`: A assinatura HMAC-SHA256 em x-signature não bate com a chave configurada. Rejeite a requisição com HTTP 401.
- `ErrWebhookPayloadTooLarge`: O corpo do webhook ultrapassou o limite configurado. Responda HTTP 413 ou aumente o limite com WithWebhookMaxBytes.
- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
ev, err := eduzz.ParseWebhook([]byte("{}"), r.Header, eduzz.NewSecret("segredo-webhook-ficticio"))
if err != nil {
	return err
}
fmt.Println(ev.ID, ev.Event)
```

### ParseWebhookRequest

Lê a requisição HTTP recebida da Eduzz, valida a assinatura HMAC-SHA256 em x-signature com limite de tamanho e decodifica o evento.

**Quando usar:** Use diretamente no seu handler HTTP de webhooks. Deduplique entregas por ev.ID e nunca use originSecret para autenticar.

```go
func ParseWebhookRequest(r *http.Request, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `r` | `*http.Request` | Não | Requisição HTTP recebida pelo seu servidor de webhooks. |
| `secret` | `Secret` | Sim | Chave secreta de webhook obtida na Eduzz, encapsulada em Secret. |
| `opts` | `...WebhookOption` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `(WebhookEvent, error)`. Envelope WebhookEvent validado e pronto para roteamento por tipo de evento.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da entrega do webhook, usado para deduplicação. |
| `Event` | `WebhookEventType` | Nome do evento disparado pela Eduzz. |
| `Data` | `json.RawMessage` | Corpo JSON bruto específico do evento recebido. |
| `SentDate` | `string` | Data e hora em que a Eduzz enviou a notificação. |

**Erros para tratar:**

- `ErrInvalidWebhookSignature`: A assinatura em x-signature está ausente ou inválida. Responda HTTP 401 e descarte a mensagem.
- `ErrWebhookPayloadTooLarge`: O corpo ultrapassou o limite permitido. Responda HTTP 413.
- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
ev, err := eduzz.ParseWebhookRequest(r, eduzz.NewSecret("segredo-webhook-ficticio"))
if err != nil {
	return err
}
fmt.Println(ev.ID, ev.Event)
```

### VerifyWebhook

Confere em tempo constante se o cabeçalho x-signature corresponde ao HMAC-SHA256 do corpo bruto do webhook.

**Quando usar:** Use quando quiser validar a autenticidade do webhook antes de encaminhar o corpo para uma fila.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes da requisição enviada pelo webhook da Eduzz. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida (precisa conter x-signature). |
| `secret` | `Secret` | Sim | Chave secreta de webhook obtida na Eduzz, encapsulada em Secret. |
| `opts` | `...WebhookOption` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `error`. Nil se a assinatura for válida, ou ErrInvalidWebhookSignature em caso de divergência.

**Erros para tratar:**

- `ErrInvalidWebhookSignature`: O cabeçalho x-signature não corresponde ao corpo assinado com a chave configurada. Rejeite a requisição.
- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
if err := eduzz.VerifyWebhook([]byte("{}"), r.Header, eduzz.NewSecret("segredo-webhook-ficticio")); err != nil {
	return err
}
```

### WithWebhookHeader

Altera o nome do cabeçalho HTTP inspecionado para a assinatura HMAC do webhook (padrão x-signature).

**Quando usar:** Use apenas se um proxy interno reenviar a assinatura em outro cabeçalho.

```go
func WithWebhookHeader(name string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP ou parâmetro configurado. |

**Retorno:** `WebhookOption`. WebhookOption para configurar VerifyWebhook, ParseWebhook ou ParseWebhookRequest.

**Exemplo:**

```go
opt := eduzz.WithWebhookHeader("x-signature")
fmt.Println(opt != nil)
```

### WithWebhookMaxBytes

Altera o tamanho máximo permitido para o corpo do webhook em ParseWebhook e ParseWebhookRequest.

**Quando usar:** Use para ampliar ou restringir o limite padrão de tamanho de payload.

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo positivo em bytes. |

**Retorno:** `WebhookOption`. WebhookOption para configurar ParseWebhook ou ParseWebhookRequest.

**Exemplo:**

```go
opt := eduzz.WithWebhookMaxBytes(2 << 20)
fmt.Println(opt != nil)
```

## Funções auxiliares

### APIKeyHeader

Cria um autenticador que envia uma chave de API em um cabeçalho HTTP específico.

**Quando usar:** Use ao autenticar requisições contra um proxy ou gateway que exige chave por cabeçalho.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP ou parâmetro configurado. |
| `key` | `Secret` | Sim | Chave secreta encapsulada em Secret. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := eduzz.APIKeyHeader("X-API-Key", eduzz.NewSecret("chave-ficticia"))
client, err := eduzz.NewClient(eduzz.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(client != nil)
```

### APIKeyQuery

Cria um autenticador que envia uma chave de API como parâmetro na query string da URL.

**Quando usar:** Use apenas quando um endpoint exigir a chave diretamente na URL.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP ou parâmetro configurado. |
| `key` | `Secret` | Sim | Chave secreta encapsulada em Secret. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := eduzz.APIKeyQuery("api_key", eduzz.NewSecret("chave-ficticia"))
client, err := eduzz.NewClient(eduzz.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(client != nil)
```

### AuthorizeURL

Monta o endereço de autorização OAuth 2.0 da Eduzz para redirecionar o produtor e obter um código temporário.

**Quando usar:** Use na primeira etapa do fluxo OAuth Authorization Code quando seu sistema acessa contas de outros produtores.

```go
func AuthorizeURL(cfg AuthorizeURLConfig) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.AuthorizeURL` | `string` | Não | Endereço base da página de autorização OAuth (usa o padrão da Eduzz se vazio). |
| `cfg.ClientID` | `string` | Não | Identificador do aplicativo OAuth cadastrado no Console da Eduzz. |
| `cfg.RedirectTo` | `string` | Não | Endereço de callback para onde a Eduzz envia o código após o consentimento. |
| `cfg.Scope` | `string` | Não | Escopos de permissão pedidos ao produtor, separados por espaço. |
| `cfg.State` | `string` | Não | Valor aleatório gerado pela aplicação para validar o retorno contra CSRF. |

**Retorno:** `(string, error)`. String com a URL completa de autorização pronta para redirecionamento, ou erro de configuração.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
authURL, err := eduzz.AuthorizeURL(eduzz.AuthorizeURLConfig{
	ClientID:   "client-id-ficticio",
	RedirectTo: "https://example.com/oauth/callback",
	Scope:      "myeduzz_sales_read",
	State:      "estado-csrf-ficticio",
})
if err != nil {
	return err
}
fmt.Println(authURL)
```

### BasicAuth

Cria um autenticador HTTP Basic usando usuário e senha protegida em Secret.

**Quando usar:** Use quando precisar enviar credenciais no cabeçalho Authorization Basic.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `user` | `string` | Sim | Nome de usuário enviado no cabeçalho Basic. |
| `pass` | `Secret` | Sim | Senha encapsulada em Secret enviada no cabeçalho Basic. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := eduzz.BasicAuth("usuario-teste", eduzz.NewSecret("senha-ficticia"))
client, err := eduzz.NewClient(eduzz.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(client != nil)
```

### BearerAuth

Cria um autenticador que envia um token Bearer fixo no cabeçalho Authorization.

**Quando usar:** Use durante desenvolvimento com Token Pessoal da Eduzz ou quando já possui um access_token válido.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token Bearer encapsulado em Secret. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := eduzz.BearerAuth(eduzz.NewSecret("token-ficticio"))
client, err := eduzz.NewClient(eduzz.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(client != nil)
```

### ClientCredentials

Cria uma fonte de tokens OAuth 2.0 com renovação single-flight e suporte a TokenStore compartilhado. Atenção: a Eduzz mantém apenas um access_token ativo por aplicativo; emitir outro invalida os anteriores.

**Quando usar:** Use em servidores e workers, informando um TokenStore compartilhado sempre que rodar mais de uma instância.

```go
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | Endereço do endpoint de emissão de token (usa o padrão oficial se omitido). |
| `cfg.ClientID` | `string` | Não | Identificador do aplicativo OAuth criado no Console da Eduzz. |
| `cfg.ClientSecret` | `Secret` | Não | Segredo do aplicativo OAuth protegido em Secret. |
| `cfg.Scopes` | `[]string` | Não | Escopos de permissão solicitados para o token. |
| `cfg.Store` | `TokenStore` | Não | Armazenamento compartilhado de token (recomendado em múltiplos servidores porque a Eduzz permite apenas um token ativo por app). |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional clonado para as chamadas de token. |
| `cfg.Timeout` | `time.Duration` | Não | Tempo máximo de espera pela resposta do endpoint de token. |
| `cfg.ExpirySkew` | `time.Duration` | Não | Antecedência para renovar o token antes do vencimento. |
| `cfg.MaxResponseBytes` | `int64` | Não | Tamanho máximo aceito na resposta do endpoint de token. |
| `cfg.Now` | `func() time.Time` | Não | Função opcional de relógio para testes automatizados. |

**Retorno:** `(TokenSource, error)`. Fonte de tokens segura para concorrência, pronta para passar em TokenAuth.

**Erros para tratar:**

- `ErrRedactedTokenInStore`: O TokenStore devolveu '[REDACTED]' porque o Token foi salvo com json.Marshal direto. Persista token.AccessToken.Reveal() em armazenamento cifrado e reconstrua com NewSecret.
- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
src, err := eduzz.ClientCredentials(eduzz.ClientCredentialsConfig{
	ClientID:     "client-id-ficticio",
	ClientSecret: eduzz.NewSecret("client-secret-ficticio"),
	Scopes:       []string{"myeduzz_sales_read"},
})
if err != nil {
	return err
}
fmt.Println(src != nil)
```

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas para requisições somente leitura.

**Quando usar:** Use como base ao ajustar ou restaurar o comportamento padrão de retry em WithRetry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Política RetryPolicy com os valores padrão de tentativas e espera exponencial.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total máximo de tentativas, incluindo a primeira. Valor 1 desliga retries. |
| `MinDelay` | `time.Duration` | Intervalo base usado para calcular a espera exponencial. |
| `MaxDelay` | `time.Duration` | Intervalo máximo de espera entre tentativas, inclusive ao respeitar Retry-After. |

**Exemplo:**

```go
policy := eduzz.DefaultRetryPolicy()
fmt.Println(policy.MaxAttempts)
```

### ExchangeCode

Troca o código de autorização recebido no callback OAuth da Eduzz por um token de acesso.

**Quando usar:** Use na rota de callback OAuth logo após o produtor autorizar o aplicativo pela URL de AuthorizeURL.

```go
func ExchangeCode(ctx context.Context, cfg ExchangeCodeConfig) (OAuthTokenResponse, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `cfg.TokenURL` | `string` | Não | Endereço do endpoint de token (usa o padrão oficial se omitido). |
| `cfg.ClientID` | `string` | Não | Identificador do aplicativo OAuth no Console da Eduzz. |
| `cfg.ClientSecret` | `Secret` | Não | Segredo do aplicativo OAuth encapsulado em Secret. |
| `cfg.Code` | `Secret` | Não | Código temporário recebido no callback OAuth, encapsulado em Secret. |
| `cfg.RedirectURI` | `string` | Não | Mesmo endereço de callback usado na geração da URL de autorização. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional clonado para a troca de código. |
| `cfg.Timeout` | `time.Duration` | Não | Tempo máximo de espera pela resposta do endpoint de token. |
| `cfg.MaxResponseBytes` | `int64` | Não | Tamanho máximo aceito na resposta do endpoint de token. |
| `cfg.Now` | `func() time.Time` | Não | Função opcional de relógio para testes. |

**Retorno:** `(OAuthTokenResponse, error)`. Resposta OAuthTokenResponse com o access_token em Secret, validade, escopos e dados do usuário.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Token Bearer de acesso protegido em Secret. |
| `TokenType` | `string` | Tipo do token emitido (normalmente bearer). |
| `ExpiresIn` | `int64` | Tempo de validade do token em segundos. |
| `Scope` | `string` | Escopos concedidos ao token, separados por espaço. |
| `RefreshToken` | `Secret` | Campo devolvido pela Eduzz mas não utilizado, mantido em Secret por segurança. |
| `AuthenticatedUserID` | `string` | Identificador da conta autenticada. |
| `Credential` | `Secret` | Identificador da credencial emitida. |
| `User` | `*OAuthTokenUser` | Dados básicos do usuário que autorizou o acesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
tok, err := eduzz.ExchangeCode(ctx, eduzz.ExchangeCodeConfig{
	ClientID:     "client-id-ficticio",
	ClientSecret: eduzz.NewSecret("client-secret-ficticio"),
	Code:         eduzz.NewSecret("codigo-callback-ficticio"),
	RedirectURI:  "https://example.com/oauth/callback",
})
if err != nil {
	return err
}
fmt.Println(tok.TokenType, tok.ExpiresIn)
```

### FormatUTC

Converte um time.Time do Go em texto UTC no formato esperado pelos filtros de data da API Eduzz.

**Quando usar:** Use ao preencher filtros de data inicial e final em listagens de vendas, assinaturas ou extrato.

```go
func FormatUTC(t time.Time) string
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `t` | `time.Time` | Sim | Instante de data e hora em Go (time.Time). |

**Retorno:** `string`. String de data e hora em UTC pronta para envio em parâmetros de consulta.

**Exemplo:**

```go
texto := eduzz.FormatUTC(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
fmt.Println(texto)
```

### NewClient

Cria um cliente da API Eduzz pronto para uso concorrente com as opções informadas.

**Quando usar:** Use ao inicializar a aplicação configurando autenticação e ajustes diretamente em código.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para chamar todos os serviços, ou erro se alguma opção for inválida.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
c, err := eduzz.NewClient(
	eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret("token-ficticio"))),
	eduzz.WithTimeout(20 * time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente da API Eduzz lendo credenciais e ajustes das variáveis de ambiente EDUZZ_*.

**Quando usar:** Use em serviços e rotinas que recebem EDUZZ_CLIENT_ID e EDUZZ_CLIENT_SECRET (ou EDUZZ_ACCESS_TOKEN) pelo ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `(*Client, error)`. Ponteiro para Client autenticado, ou erro quando faltar credencial ou houver variável inválida.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
c, err := eduzz.NewClientFromEnv(eduzz.WithTimeout(20 * time.Second))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewDecimal

Valida um texto numérico e o converte em Decimal exato sem arredondamento de ponto flutuante.

**Quando usar:** Use ao converter valores monetários recebidos em texto antes de enviá-los à Eduzz.

```go
func NewDecimal(s string) (Decimal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `s` | `string` | Sim | Número em formato texto usando ponto decimal. |

**Retorno:** `(Decimal, error)`. Valor Decimal validado, ou erro se o texto não for numérico válido.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
valor, err := eduzz.NewDecimal("199.90")
if err != nil {
	return err
}
fmt.Println(valor)
```

### NewSecret

Encapsula um texto sensível em Secret para mascará-lo automaticamente em logs, fmt e JSON.

**Quando usar:** Use sempre que manipular ClientSecret, tokens Bearer, códigos OAuth ou a chave secreta de webhooks.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto do valor passado para o cabeçalho ou protegido em Secret. |

**Retorno:** `Secret`. Valor Secret protegido contra vazamento acidental.

**Exemplo:**

```go
sec := eduzz.NewSecret("segredo-ficticio")
fmt.Println(sec)
```

### NoRetry

Devolve uma política que faz apenas uma tentativa HTTP, sem repetir em caso de erro.

**Quando usar:** Use em WithRetry quando quiser controlar tentativas fora do SDK ou falhar imediatamente.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Política RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total máximo de tentativas, incluindo a primeira. Valor 1 desliga retries. |
| `MinDelay` | `time.Duration` | Intervalo base usado para calcular a espera exponencial. |
| `MaxDelay` | `time.Duration` | Intervalo máximo de espera entre tentativas, inclusive ao respeitar Retry-After. |

**Exemplo:**

```go
policy := eduzz.NoRetry()
fmt.Println(policy.MaxAttempts)
```

### TokenAuth

Cria um autenticador que obtém o token Bearer de uma TokenSource e coordena a renovação ao receber HTTP 401.

**Quando usar:** Use junto com ClientCredentials para renovar o token único da Eduzz de forma segura.

```go
func TokenAuth(source TokenSource) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte de tokens OAuth 2.0 (normalmente criada com ClientCredentials). |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
src, err := eduzz.ClientCredentials(eduzz.ClientCredentialsConfig{
	ClientID:     "client-id-ficticio",
	ClientSecret: eduzz.NewSecret("client-secret-ficticio"),
})
if err != nil {
	return err
}
auth := eduzz.TokenAuth(src)
fmt.Println(auth != nil)
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultAuthorizeURL` | `"https://accounts.eduzz.com/oauth/authorize"` | Endereço oficial da página de autorização OAuth 2.0 da Eduzz. |
| `DefaultMaxWebhookBytes` | `-` | Tamanho máximo padrão aceito para o corpo de um webhook da Eduzz (1 MiB). |
| `DefaultTokenURL` | `"https://accounts-api.eduzz.com/oauth/token"` | Endereço oficial do endpoint OAuth 2.0 da Eduzz para emitir e trocar tokens. |
| `DefaultWebhookHeader` | `"x-signature"` | Nome padrão do cabeçalho HTTP que traz a assinatura HMAC-SHA256 da Eduzz (x-signature). |

### ChargebackStatus

Situação de uma contestação de pagamento (chargeback) no MyEduzz.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ChargebackStatusInAnalysis` | `inAnalysis` | Contestação em análise pela operadora ou pela Eduzz. |
| `ChargebackStatusLost` | `lost` | Contestação perdida pelo vendedor. |
| `ChargebackStatusNew` | `new` | Nova contestação aberta. |
| `ChargebackStatusWaitingDocuments` | `waitingDocuments` | Aguardando envio de comprovantes de defesa pelo vendedor. |
| `ChargebackStatusWon` | `won` | Contestação decidida a favor do vendedor. |

### FiscalDocumentStatus

Situação de emissão ou processamento de um documento fiscal no MyEduzz.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `FiscalDocumentStatusApproved` | `approved` | Documento fiscal aprovado. |
| `FiscalDocumentStatusCanceled` | `canceled` | Documento fiscal cancelado. |
| `FiscalDocumentStatusDeleted` | `deleted` | Documento fiscal excluído. |
| `FiscalDocumentStatusFileGenerated` | `fileGenerated` | Arquivo do documento fiscal gerado. |
| `FiscalDocumentStatusNew` | `new` | Documento fiscal recém-criado. |
| `FiscalDocumentStatusPending` | `pending` | Documento fiscal pendente de emissão ou envio. |
| `FiscalDocumentStatusProcessed` | `processed` | Documento fiscal processado com sucesso. |
| `FiscalDocumentStatusProcessing` | `processing` | Documento fiscal em processamento. |
| `FiscalDocumentStatusWaitingDocument` | `waitingDocument` | Aguardando envio ou geração do documento fiscal. |

### SaleStatus

Status financeiro de uma venda ou fatura no MyEduzz.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `SaleStatusCanceled` | `canceled` | Venda cancelada. |
| `SaleStatusDuplicated` | `duplicated` | Venda marcada como duplicada. |
| `SaleStatusExpired` | `expired` | Prazo de pagamento expirado. |
| `SaleStatusNegotiated` | `negotiated` | Venda negociada em acordo. |
| `SaleStatusOpen` | `open` | Fatura aberta aguardando ação. |
| `SaleStatusPaid` | `paid` | Pagamento confirmado. |
| `SaleStatusProcessing` | `processing` | Pagamento em processamento. |
| `SaleStatusRecovering` | `recovering` | Venda em processo de recuperação de cobrança. |
| `SaleStatusRefunded` | `refunded` | Valor devolvido ao comprador. |
| `SaleStatusScheduled` | `scheduled` | Cobrança agendada para data futura. |
| `SaleStatusWaitingPayment` | `waitingPayment` | Aguardando pagamento pelo comprador. |
| `SaleStatusWaitingRefund` | `waitingRefund` | Reembolso solicitado, aguardando efetivação. |

### SubscriptionStatus

Status de um contrato de assinatura no MyEduzz.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `SubscriptionStatusAwaitingPayment` | `awaitingPayment` | Aguardando pagamento inicial para ativar. |
| `SubscriptionStatusCanceled` | `canceled` | Assinatura cancelada. |
| `SubscriptionStatusDefaulter` | `defaulter` | Assinatura inadimplente. |
| `SubscriptionStatusFinished` | `finished` | Assinatura encerrada após cumprir todos os ciclos. |
| `SubscriptionStatusFree` | `free` | Assinatura gratuita. |
| `SubscriptionStatusLate` | `late` | Assinatura com parcela em atraso. |
| `SubscriptionStatusSuspended` | `suspended` | Assinatura suspensa temporariamente. |
| `SubscriptionStatusTrial` | `trial` | Assinatura em período gratuito de teste. |
| `SubscriptionStatusUpToDate` | `upToDate` | Assinatura ativa com pagamentos em dia. |

### WebhookEventType

Tipos de eventos documentados nos webhooks da Eduzz (70 eventos oficiais, preservando também eventos futuros).

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WebhookEventAlpaclassCertificateImportFailed` | `alpaclass.certificate_import_failed` | Falha ao importar ou substituir um certificado de matrícula no Alpaclass. |
| `WebhookEventAlpaclassStudentCertificateAccessed` | `alpaclass.student_certificate_accessed` | Aluno acessou ou baixou o certificado no Alpaclass. |
| `WebhookEventAlpaclassStudentCommentCreated` | `alpaclass.student_comment_created` | Aluno publicou um comentário em uma aula no Alpaclass. |
| `WebhookEventAlpaclassStudentCourseFinished` | `alpaclass.student_course_finished` | Aluno concluiu um curso no Alpaclass. |
| `WebhookEventAlpaclassStudentCourseLastSeen` | `alpaclass.student_course_last_seen` | Atualização do último acesso do aluno a um curso no Alpaclass. |
| `WebhookEventAlpaclassStudentCourseUnfinished` | `alpaclass.student_course_unfinished` | Curso do aluno voltou ao estado não concluído no Alpaclass. |
| `WebhookEventAlpaclassStudentCreated` | `alpaclass.student_created` | Novo aluno cadastrado em uma escola no Alpaclass. |
| `WebhookEventAlpaclassStudentEmailUpdated` | `alpaclass.student_email_updated` | Endereço de e-mail de um aluno foi alterado no Alpaclass. |
| `WebhookEventAlpaclassStudentLessonFinished` | `alpaclass.student_lesson_finished` | Aluno concluiu uma aula no Alpaclass. |
| `WebhookEventAlpaclassStudentLessonLastSeen` | `alpaclass.student_lesson_last_seen` | Atualização do último acesso do aluno a uma aula no Alpaclass. |
| `WebhookEventAlpaclassStudentLessonMarkedAsFavorite` | `alpaclass.student_lesson_marked_as_favorite` | Aluno marcou uma aula como favorita no Alpaclass. |
| `WebhookEventAlpaclassStudentLessonUnfinished` | `alpaclass.student_lesson_unfinished` | Aula do aluno foi desmarcada como concluída no Alpaclass. |
| `WebhookEventAlpaclassStudentLessonUnmarkedAsFavorite` | `alpaclass.student_lesson_unmarked_as_favorite` | Aluno removeu uma aula dos favoritos no Alpaclass. |
| `WebhookEventAlpaclassStudentModuleFinished` | `alpaclass.student_module_finished` | Aluno concluiu um módulo no Alpaclass. |
| `WebhookEventAlpaclassStudentModuleUnfinished` | `alpaclass.student_module_unfinished` | Módulo do aluno voltou ao estado não concluído no Alpaclass. |
| `WebhookEventAlpaclassStudentNPSAnswered` | `alpaclass.student_nps_answered` | Aluno respondeu a uma pesquisa NPS no Alpaclass. |
| `WebhookEventAlpaclassStudentWhatsAppStatusUpdated` | `alpaclass.student_whatsapp_status_updated` | Status do WhatsApp do aluno foi atualizado no Alpaclass. |
| `WebhookEventBlinketAttendanceAdded` | `blinket.attendance_added` | Participante adicionado à lista de presença de um evento no Blinket. |
| `WebhookEventBlinketAttendanceAssigned` | `blinket.attendance_assigned` | Ingresso atribuído a um participante no Blinket. |
| `WebhookEventBlinketAttendanceCanceled` | `blinket.attendance_canceled` | Participação ou ingresso cancelado no Blinket. |
| `WebhookEventBlinketAttendanceCheckin` | `blinket.attendance_checkin` | Check-in de participante registrado no evento Blinket. |
| `WebhookEventBlinketAttendanceEdited` | `blinket.attendance_edited` | Dados de um participante foram editados no Blinket. |
| `WebhookEventBlinketAttendanceTagChanged` | `blinket.attendance_tag_changed` | Etiqueta vinculada a um participante foi alterada no Blinket. |
| `WebhookEventBlinketAttendancesPrinted` | `blinket.attendances_printed` | Ingressos ou credenciais de participantes foram impressos no Blinket. |
| `WebhookEventBlinketTicketEdited` | `blinket.ticket_edited` | Configuração de um ingresso foi editada no Blinket. |
| `WebhookEventMyEduzzCommissionProcessed` | `myeduzz.commission_processed` | Comissão de venda foi processada no MyEduzz. |
| `WebhookEventMyEduzzContractBankslipAttempted` | `myeduzz.contract_bankslip_attempted` | Tentativa de cobrança por boleto gerada para uma assinatura no MyEduzz. |
| `WebhookEventMyEduzzContractCardAttempted` | `myeduzz.contract_card_attempted` | Tentativa de cobrança no cartão realizada para uma assinatura no MyEduzz. |
| `WebhookEventMyEduzzContractCreated` | `myeduzz.contract_created` | Novo contrato de assinatura criado no MyEduzz. |
| `WebhookEventMyEduzzContractEduzzBalanceAttempted` | `myeduzz.contract_eduzz_balance_attempted` | Tentativa de cobrança com saldo Eduzz realizada para uma assinatura. |
| `WebhookEventMyEduzzContractPixAttempted` | `myeduzz.contract_pix_attempted` | Tentativa de cobrança via Pix gerada para uma assinatura no MyEduzz. |
| `WebhookEventMyEduzzContractUpdated` | `myeduzz.contract_updated` | Contrato de assinatura atualizado no MyEduzz. |
| `WebhookEventMyEduzzInvoiceCanceled` | `myeduzz.invoice_canceled` | Fatura cancelada no MyEduzz. |
| `WebhookEventMyEduzzInvoiceChargeback` | `myeduzz.invoice_chargeback` | Contestação (chargeback) registrada em uma fatura no MyEduzz. |
| `WebhookEventMyEduzzInvoiceExpired` | `myeduzz.invoice_expired` | Fatura expirada sem pagamento no MyEduzz. |
| `WebhookEventMyEduzzInvoiceNegotiated` | `myeduzz.invoice_negotiated` | Fatura negociada no MyEduzz. |
| `WebhookEventMyEduzzInvoiceOpened` | `myeduzz.invoice_opened` | Nova fatura aberta e aguardando pagamento no MyEduzz. |
| `WebhookEventMyEduzzInvoicePaid` | `myeduzz.invoice_paid` | Pagamento da fatura confirmado no MyEduzz. |
| `WebhookEventMyEduzzInvoiceRecovering` | `myeduzz.invoice_recovering` | Fatura entrou em fluxo de recuperação de pagamento no MyEduzz. |
| `WebhookEventMyEduzzInvoiceRefunded` | `myeduzz.invoice_refunded` | Fatura reembolsada ao comprador no MyEduzz. |
| `WebhookEventMyEduzzInvoiceScheduled` | `myeduzz.invoice_scheduled` | Fatura agendada para cobrança futura no MyEduzz. |
| `WebhookEventMyEduzzInvoiceWaitingPayment` | `myeduzz.invoice_waiting_payment` | Fatura aguardando confirmação de pagamento no MyEduzz. |
| `WebhookEventMyEduzzInvoiceWaitingRefund` | `myeduzz.invoice_waiting_refund` | Fatura com reembolso solicitado e em processamento no MyEduzz. |
| `WebhookEventNutrorCertificateGenerated` | `nutror.certificate_generated` | Certificado de conclusão gerado para um aluno no Nutror. |
| `WebhookEventNutrorCertificateViewed` | `nutror.certificate_viewed` | Aluno visualizou o certificado no Nutror. |
| `WebhookEventNutrorCommentCreated` | `nutror.comment_created` | Novo comentário publicado em uma aula no Nutror. |
| `WebhookEventNutrorCommentDeleted` | `nutror.comment_deleted` | Comentário removido no Nutror. |
| `WebhookEventNutrorCommentReplied` | `nutror.comment_replied` | Resposta publicada em um comentário de aula no Nutror. |
| `WebhookEventNutrorCommunityViewed` | `nutror.community_viewed` | Aluno acessou a comunidade integrada ao Nutror. |
| `WebhookEventNutrorCourseCompleted` | `nutror.course_completed` | Aluno concluiu todas as aulas de um curso no Nutror. |
| `WebhookEventNutrorEnrollmentCreated` | `nutror.enrollment_created` | Nova matrícula de aluno criada no Nutror. |
| `WebhookEventNutrorFileDownloaded` | `nutror.file_downloaded` | Aluno baixou um material complementar no Nutror. |
| `WebhookEventNutrorInactiveStudent` | `nutror.inactive_student` | Aluno identificado como inativo no Nutror. |
| `WebhookEventNutrorLearnerHelp` | `nutror.learner_help` | Aluno abriu pedido de ajuda no Nutror. |
| `WebhookEventNutrorLessonRated` | `nutror.lesson_rated` | Aluno avaliou uma aula no Nutror. |
| `WebhookEventNutrorLessonSaved` | `nutror.lesson_saved` | Aluno salvou uma aula para assistir depois no Nutror. |
| `WebhookEventNutrorLessonStarted` | `nutror.lesson_started` | Aluno iniciou uma aula no Nutror. |
| `WebhookEventNutrorLessonWatched` | `nutror.lesson_watched` | Aluno assistiu a uma aula no Nutror. |
| `WebhookEventNutrorModuleCompleted` | `nutror.module_completed` | Aluno concluiu um módulo de curso no Nutror. |
| `WebhookEventNutrorNotationCreated` | `nutror.notation_created` | Aluno criou uma anotação em aula no Nutror. |
| `WebhookEventPing` | `ping` | Evento de teste enviado pela Eduzz para verificar se o endpoint do webhook está respondendo. |
| `WebhookEventSafeVideoEncoderError` | `safevideo.encoder_error` | Erro durante o processamento de vídeo no SafeVideo. |
| `WebhookEventSafeVideoEncoderFinished` | `safevideo.encoder_finished` | Processamento e codificação de vídeo concluídos no SafeVideo. |
| `WebhookEventSafeVideoEncoderStarted` | `safevideo.encoder_started` | Codificação de vídeo iniciada no SafeVideo. |
| `WebhookEventSafeVideoEncoderWaiting` | `safevideo.encoder_waiting` | Vídeo na fila aguardando codificação no SafeVideo. |
| `WebhookEventSafeVideoUploadCanceled` | `safevideo.upload_canceled` | Envio de vídeo cancelado no SafeVideo. |
| `WebhookEventSafeVideoUploadError` | `safevideo.upload_error` | Erro durante o envio de vídeo para o SafeVideo. |
| `WebhookEventSafeVideoUploadFinished` | `safevideo.upload_finished` | Envio de vídeo concluído no SafeVideo. |
| `WebhookEventSafeVideoUploadStarted` | `safevideo.upload_started` | Envio de vídeo iniciado no SafeVideo. |
| `WebhookEventSunCartAbandonment` | `sun.cart_abandonment` | Comprador abandonou o carrinho no checkout Sun antes de concluir o pedido. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios e detalhes em APIError.Errors. |
| `ErrConflict` | Conflito de estado na Eduzz (HTTP 409). Verifique o estado atual do recurso antes de tentar novamente. |
| `ErrForbidden` | O token atual não tem o escopo necessário para esta operação (HTTP 403). Revise as permissões no Console da Eduzz. |
| `ErrInvalidSignature` | A assinatura HMAC-SHA256 em x-signature não confere com a chave secreta configurada. Rejeite o webhook com HTTP 401. |
| `ErrMissingCredentials` | Nenhuma credencial foi encontrada nas variáveis de ambiente nem em WithAuth. Defina EDUZZ_CLIENT_ID e EDUZZ_CLIENT_SECRET ou EDUZZ_ACCESS_TOKEN. |
| `ErrNotFound` | O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador consultado. |
| `ErrRateLimited` | Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter. |
| `ErrRedactedTokenInStore` | O TokenStore devolveu '[REDACTED]' porque o Token foi salvo com json.Marshal direto. Persista token.AccessToken.Reveal() cifrado e reconstrua com NewSecret. |
| `ErrResponseTooLarge` | A resposta HTTP excedeu o limite configurado em WithMaxResponseBytes. Reduza a página ou ajuste o limite. |
| `ErrServer` | Erro interno ou indisponibilidade temporária da Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência. |
| `ErrUnauthorized` | Token ausente, expirado ou invalidado por outro servidor que gerou um token novo (HTTP 401). Compartilhe um TokenStore entre instâncias. |
| `ErrUnprocessableEntity` | Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Corrija os campos listados em APIError.Errors. |
| `ErrWebhookPayloadTooLarge` | O corpo do webhook ultrapassou o limite configurado em WithWebhookMaxBytes. Responda HTTP 413. |
| `ErrWriteResponseUnreadable` | A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Consulte o estado atual antes de repetir. |

