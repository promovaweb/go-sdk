# Referência de métodos do Meta Ads (Composio) SDK para Go

SDK da Promovaweb para você integrar o Meta Ads pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.AcceptAdAccountCustomAudienceTerms`](methods/client.md#clientacceptadaccountcustomaudienceterms): Registra o aceite jurídico dos termos de público personalizado da Meta para a conta de anúncios. Essa confirmação libera o envio de listas de clientes e não pode ser desfeita, mas não gasta verba nem ativa anúncios.
  - [`Client.AcceptBusinessPixelTOS`](methods/client.md#clientacceptbusinesspixeltos): Formaliza no Gerenciador de Negócios o aceite definitivo dos termos de uso do código de rastreamento de eventos da Meta. A operação é irreversível e não consome verba publicitária.
  - [`Client.ActivateObject`](methods/client.md#clientactivateobject): Pré-visualiza orçamentos, datas e objetos filhos ou pais antes de ativar uma campanha, conjunto de anúncios ou anúncio. Em modo de simulação não altera status nem gasta verba; fora da simulação exige confirmação explícita porque ativar pode iniciar gasto real.
  - [`Client.AddBusinessPhoneNumbers`](methods/client.md#clientaddbusinessphonenumbers): Cadastra um telefone comercial no Gerenciador de Negócios da loja para uso em verificações e ativos vinculados à conta empresarial. Esse cadastro não gera cobrança de mídia nem inicia anúncios.
  - [`Client.AdjustBudget`](methods/client.md#clientadjustbudget): Atualiza o orçamento diário, o orçamento vitalício ou o limite de gasto de uma campanha, ou agenda um aumento temporário de verba em campanha CBO ou conjunto de anúncios. Reduzir orçamento funciona direto, enquanto qualquer aumento, troca de tipo ou agendamento temporário exige confirmação explícita.
  - [`Client.ApplyAdAccountRecommendations`](methods/client.md#clientapplyadaccountrecommendations): Aplica de forma irreversível uma recomendação automática da Meta diretamente na conta de anúncios. Como a sugestão pode alterar orçamentos ou escalar campanhas ativas, esta chamada pode aumentar ou redirecionar o gasto de verba.
  - [`Client.AssignAdAccountAgencies`](methods/client.md#clientassignadaccountagencies): Libera o acesso da conta de anúncios para uma agência parceira no Gerenciador de Negócios, restringindo a atuação apenas às tarefas selecionadas. Conceder a permissão não gasta verba sozinho, embora uma agência com acesso de gestão passe a poder criar ou ativar campanhas.
  - [`Client.AssignAdAccountAssignedUsers`](methods/client.md#clientassignadaccountassignedusers): Atribui permissões operacionais da conta de anúncios a uma pessoa da equipe ou a um usuário de sistema no Gerenciador de Negócios. O ajuste define quem pode ver relatórios ou mexer em campanhas e não consome verba.
  - [`Client.AssignAdObjectLabels`](methods/client.md#clientassignadobjectlabels): Aplica etiquetas organizacionais a uma campanha, conjunto de anúncios, anúncio ou criativo já cadastrado no painel da Meta. Serve apenas para filtrar e organizar relatórios, sem alterar entrega nem gastar verba.
  - [`Client.AssignAdVideoCollaborators`](methods/client.md#clientassignadvideocollaborators): Convida outra Página do Facebook para figurar como colaboradora de um vídeo publicitário da biblioteca da conta. Esse convite apenas compartilha a autoria do vídeo e não gasta verba.
  - [`Client.AssignPixelAgencies`](methods/client.md#clientassignpixelagencies): Compartilha o acesso ao código de rastreamento de eventos da loja com uma agência parceira, limitando o que ela pode editar, consultar ou enviar. A liberação é apenas administrativa e não gera gasto de mídia.
  - [`Client.AssignPixelAssignedUsers`](methods/client.md#clientassignpixelassignedusers): Concede a um colaborador ou usuário de sistema permissões específicas sobre o código de rastreamento de eventos da loja. Essa atribuição organiza o acesso técnico ao ativo e não consome orçamento.
  - [`Client.AssociateBusinessClientApps`](methods/client.md#clientassociatebusinessclientapps): Associa um aplicativo pertencente a um cliente ao seu Gerenciador de Negócios para permitir gestão de ativos ligados a ele. O vínculo não cria anúncios nem gasta verba.
  - [`Client.BrowseAdAccountTargetingOptions`](methods/client.md#clientbrowseadaccounttargetingoptions): Consulta a lista de interesses, dados demográficos e comportamentos disponíveis para segmentar anúncios na conta. Por ser somente leitura, não altera nada no painel nem gasta verba.
  - [`Client.ClaimBusinessCustomConversions`](methods/client.md#clientclaimbusinesscustomconversions): Reivindica de forma permanente uma conversão personalizada para o patrimônio do Gerenciador de Negócios. A transferência centraliza o controle das metas de venda da loja e não gasta verba.
  - [`Client.ClaimBusinessOwnedAdAccounts`](methods/client.md#clientclaimbusinessownedadaccounts): Assume definitivamente a propriedade de uma conta de anúncios para o Gerenciador de Negócios informado. A transferência de posse não pode ser revertida e não gera gasto adicional de verba.
  - [`Client.ClaimBusinessOwnedApps`](methods/client.md#clientclaimbusinessownedapps): Reivindica de maneira irreversível a propriedade de um aplicativo da Meta para o Gerenciador de Negócios da empresa. Essa mudança organiza quem controla o aplicativo e não consome verba publicitária.
  - [`Client.ClaimBusinessOwnedPages`](methods/client.md#clientclaimbusinessownedpages): Transfere de forma definitiva a titularidade de uma Página do Facebook para o Gerenciador de Negócios da loja. O procedimento apenas consolida a posse da Página e não gasta verba.
  - [`Client.CopyAdObject`](methods/client.md#clientcopyadobject): Duplica uma campanha, um conjunto de anúncios ou um anúncio já existente na conta, com opção de copiar os itens internos e ajustar nomes ou datas. Se a cópia nascer pausada, não gasta verba; se nascer ativa, começa a consumir o orçamento configurado assim que a Meta aprovar.
  - [`Client.CreateAd`](methods/client.md#clientcreatead): Cria um anúncio novo dentro de um conjunto de anúncios ligando o criativo escolhido ao estado inicial informado. Em estado pausado não há gasto de verba; já em estado ativo, ou ao omitir o estado quando a conta ativa por padrão, o anúncio pode começar a gastar o orçamento do conjunto logo após a aprovação.
  - [`Client.CreateAdAccountAdPlacePageSets`](methods/client.md#clientcreateadaccountadplacepagesets): Agrupa as Páginas de lojas físicas ligadas a uma Página matriz em um conjunto de locais para segmentação geográfica. Criar esse agrupamento não gasta verba sozinho até ser usado em um conjunto de anúncios ativo.
  - [`Client.CreateAdAccountAdPlacePageSetsAsync`](methods/client.md#clientcreateadaccountadplacepagesetsasync): Solicita em segundo plano a criação de um conjunto de Páginas de unidades físicas vinculadas à Página matriz da rede. O processamento assíncrono apenas monta o recurso de localização e não consome verba.
  - [`Client.CreateAdAccountAsyncCreatives`](methods/client.md#clientcreateadaccountasynccreatives): Abre um processamento em segundo plano para montar um criativo na biblioteca da conta de anúncios, com aviso opcional por endereço na web ao terminar. Gerar apenas o criativo não cria anúncio nem gasta verba.
  - [`Client.CreateAdAccountBlockListDrafts`](methods/client.md#clientcreateadaccountblocklistdrafts): Salva um rascunho de lista de bloqueio na conta de anúncios contendo sites e aplicativos onde a loja não quer exibir publicidade. Esse rascunho apenas prepara a proteção de marca e não gasta verba.
  - [`Client.CreateAdAccountLabels`](methods/client.md#clientcreateadaccountlabels): Cria uma nova etiqueta dentro da conta de anúncios para categorizar campanhas, conjuntos de anúncios, anúncios e criativos. Como serve apenas para organização interna do painel, não gasta verba.
  - [`Client.CreateAdAccountMessageCampaign`](methods/client.md#clientcreateadaccountmessagecampaign): Cria uma campanha paga de mensagens promocionais vinculada à Página do Facebook da loja, definindo orçamento diário ou total e janela de envio. A criação é irreversível e gasta verba conforme o orçamento configurado assim que os disparos começarem.
  - [`Client.CreateAdAccountMessages`](methods/client.md#clientcreateadaccountmessages): Dispara uma mensagem promocional pelo Messenger dentro de uma campanha de mensagens para um cliente inscrito na Página da loja. O envio não pode ser desfeito e consome verba da campanha, exceto quando enviado em modo de teste gratuito para quem administra a Página.
  - [`Client.CreateAdAccountPixels`](methods/client.md#clientcreateadaccountpixels): Cria um novo pixel da Meta dentro da conta de anúncios para acompanhar visitas, carrinhos e compras no site da loja. Apenas cadastrar o pixel não gasta verba nenhuma.
  - [`Client.CreateAdAccountPlayables`](methods/client.md#clientcreateadaccountplayables): Envia uma peça interativa jogável em HTML ou arquivo compactado para a biblioteca da conta de anúncios, pronta para ser usada depois em criativos de aplicativos. O envio em si não consome saldo da conta.
  - [`Client.CreateAdAccountProductAudiences`](methods/client.md#clientcreateadaccountproductaudiences): Monta um público personalizado baseado nas ações dos clientes em um conjunto de produtos do catálogo, como quem visitou ou abandonou o carrinho. Criar esse público não gasta verba sozinho.
  - [`Client.CreateAdAccountPublisherBlockLists`](methods/client.md#clientcreateadaccountpublisherblocklists): Abre uma nova lista de bloqueio na conta de anúncios para impedir no futuro que seus anúncios apareçam em sites ou aplicativos indesejados. Apenas criar a lista não gera gasto de verba.
  - [`Client.CreateAdAccountReachFrequencyPredictions`](methods/client.md#clientcreateadaccountreachfrequencypredictions): Calcula uma previsão de alcance e frequência na conta de anúncios, ou reserva inventário quando a ação pede reserva. Uma cotação apenas simula resultados sem gastar verba, enquanto reservar trava a entrega planejada para a compra reservada.
  - [`Client.CreateAdAccountRules`](methods/client.md#clientcreateadaccountrules): Cadastra uma regra automatizada na conta de anúncios para vigiar métricas e agir sozinha, como pausar anúncios caros ou avisar a equipe. Salvar a regra não gasta verba na hora, mas uma regra ativa que aumenta orçamento ou liga anúncios altera o consumo quando dispara.
  - [`Client.CreateAdAccountValueRuleSet`](methods/client.md#clientcreateadaccountvalueruleset): Cria um conjunto de regras de valor na conta de anúncios para orientar a Meta a oferecer lances maiores ou menores conforme o perfil do cliente. Cadastrar esse conjunto não gasta verba sozinho.
  - [`Client.CreateAdCreative`](methods/client.md#clientcreateadcreative): Salva um novo criativo na conta de anúncios combinando Página, texto, mídia e link de destino. Criar o criativo não gasta verba sozinho porque ele só entra em exibição quando ligado a um anúncio ativo.
  - [`Client.CreateAdObjectBudgetSchedule`](methods/client.md#clientcreateadobjectbudgetschedule): Agenda um reforço temporário de orçamento para uma campanha com verba centralizada ou para um conjunto de anúncios em períodos de alta procura. Como eleva o teto de gasto na janela escolhida, essa programação aumenta a verba consumida enquanto a campanha estiver rodando.
  - [`Client.CreateAdSet`](methods/client.md#clientcreateadset): Cria um conjunto de anúncios dentro de uma campanha definindo público, orçamento, cobrança e meta de entrega. Ele nasce no estado escolhido: PAUSED não gasta verba, enquanto ACTIVE libera consumo do orçamento assim que aprovado e com anúncios ativos.
  - [`Client.CreateAdStudy`](methods/client.md#clientcreateadstudy): Monta um estudo experimental no Gerenciador de Negócios separando grupos de campanhas, conjuntos ou anúncios para medir qual abordagem entrega melhor resultado. A criação do estudo em si não gasta verba extra além das campanhas que já estiverem ativas.
  - [`Client.CreateAdVideo`](methods/client.md#clientcreateadvideo): Envia um vídeo local ou importa um vídeo a partir de um endereço público para a biblioteca da conta de anúncios. Subir o vídeo não gasta verba nenhuma e apenas o deixa disponível para montar criativos.
  - [`Client.CreateAdVideoComments`](methods/client.md#clientcreateadvideocomments): Publica um comentário novo ou responde a um comentário existente em um vídeo de anúncio da Página. Interagir nos comentários do vídeo não consome verba de anúncios.
  - [`Client.CreateAdVideoPolls`](methods/client.md#clientcreateadvideopolls): Adiciona uma enquete interativa com pergunta e alternativas sobre um vídeo de anúncio para incentivar a participação de quem assiste. Criar a enquete no vídeo não gasta verba sozinha.
  - [`Client.CreateBusinessAdAccount`](methods/client.md#clientcreatebusinessadaccount): Abre uma nova conta de anúncios dentro do Gerenciador de Negócios com moeda, fuso horário e dados de anunciante definidos. Apenas abrir a conta não gera gasto de verba, mas a criação não pode ser desfeita.
  - [`Client.CreateBusinessAdsDataset`](methods/client.md#clientcreatebusinessadsdataset): Cria um conjunto de dados no Gerenciador de Negócios para reunir eventos vindos do site, do aplicativo ou do sistema de atendimento. O cadastro do conjunto de dados não gasta verba nenhuma.
  - [`Client.CreateBusinessAudienceNetworkApplication`](methods/client.md#clientcreatebusinessaudiencenetworkapplication): Registra um novo aplicativo na rede de parceiros de monetização dentro do Gerenciador de Negócios. Esse cadastro serve para configuração administrativa e não consome verba de anúncios.
  - [`Client.CreateBusinessBlockListDrafts`](methods/client.md#clientcreatebusinessblocklistdrafts): Envia um arquivo com endereços de sites para montar um rascunho de lista de bloqueio compartilhável no Gerenciador de Negócios. Subir esse rascunho não gera gasto de verba.
  - [`Client.CreateBusinessCreativeFolders`](methods/client.md#clientcreatebusinesscreativefolders): Cria uma pasta na biblioteca de criativos do Gerenciador de Negócios para separar imagens e vídeos por campanha, coleção ou cliente. Organizar pastas não consome orçamento.
  - [`Client.CreateBusinessEventSourceGroups`](methods/client.md#clientcreatebusinesseventsourcegroups): Reúne pixels da Meta e outras fontes de eventos em um único grupo dentro do Gerenciador de Negócios para facilitar análise conjunta e atribuição. Criar o grupo não gasta verba.
  - [`Client.CreateBusinessManagedBusinesses`](methods/client.md#clientcreatebusinessmanagedbusinesses): Cadastra uma empresa cliente sob gestão de um Gerenciador de Negócios agregador, permitindo organizar ativos de múltiplos clientes. O cadastro administrativo não gasta verba de anúncios.
  - [`Client.CreateBusinessManagedPartnerBusinesses`](methods/client.md#clientcreatebusinessmanagedpartnerbusinesses): Cria um negócio parceiro gerenciado já associado a um catálogo de produtos, site externo do vendedor e países de atuação. Essa configuração estrutural não gera gasto de verba sozinha.
  - [`Client.CreateBusinessOwnedBusinesses`](methods/client.md#clientcreatebusinessownedbusinesses): Cria uma empresa filha pertencente ao Gerenciador de Negócios principal, podendo já compartilhar uma Página com permissões definidas. Abrir essa estrutura organizacional não consome verba.
  - [`Client.CreateBusinessOwnedProductCatalogs`](methods/client.md#clientcreatebusinessownedproductcatalogs): Cria um catálogo de produtos pertencente ao Gerenciador de Negócios para receber o estoque da loja e abastecer anúncios dinâmicos e vitrines. Criar o catálogo não gasta verba sozinho.
  - [`Client.CreateBusinessPixels`](methods/client.md#clientcreatebusinesspixels): Cria um pixel da Meta diretamente no Gerenciador de Negócios para centralizar o rastreamento e depois compartilhá-lo com uma ou mais contas de anúncios. Apenas criar o pixel não gasta verba.
  - [`Client.CreateBusinessSystemUser`](methods/client.md#clientcreatebusinesssystemuser): Cadastra um usuário do sistema dentro do Gerenciador de Negócios para que automações e integrações acessem ativos da loja sem depender da senha pessoal de alguém da equipe. Apenas cria essa conta técnica de acesso e não gasta verba de mídia sozinho.
  - [`Client.CreateBusinessUser`](methods/client.md#clientcreatebusinessuser): Envia um convite por email para incluir um novo colaborador no Gerenciador de Negócios com o papel e as permissões escolhidos. Trata-se apenas de gestão de acesso da equipe e não consome nenhum centavo do orçamento de anúncios.
  - [`Client.CreateCampaign`](methods/client.md#clientcreatecampaign): Cria uma nova campanha na conta de anúncios definindo nome, objetivo, orçamento e situação inicial. Se enviada como ativa ou sem status em conta que ativa por padrão, a campanha nasce pronta para gastar verba assim que receber conjuntos e anúncios; informe status pausado ou prefira o atalho de criação pausada para revisar antes de veicular.
  - [`Client.CreateCatalogProductSet`](methods/client.md#clientcreatecatalogproductset): Agrupa itens específicos do catálogo de produtos da loja em um conjunto filtrado, como uma categoria em promoção ou uma linha de maior margem. Organiza apenas o catálogo e não gasta verba de anúncios por conta própria.
  - [`Client.CreateCustomAudience`](methods/client.md#clientcreatecustomaudience): Monta um público personalizado na conta de anúncios reunindo visitantes do site, lista de clientes ou pessoas que assistiram aos vídeos da marca. Criar esse público apenas prepara a segmentação e não gera gasto de mídia sozinho.
  - [`Client.CreateCustomConversion`](methods/client.md#clientcreatecustomconversion): Registra uma regra de conversão personalizada na conta de anúncios para medir ações valiosas específicas, como a visita à página de obrigado de um produto ou um pedido acima de determinado valor. Funciona somente como medição e não consome verba sozinha.
  - [`Client.CreateCustomerAudience`](methods/client.md#clientcreatecustomeraudience): Cria um público personalizado de lista de clientes na conta de anúncios e, quando há contatos informados, valida, normaliza, aplica hash SHA-256 e envia tudo em lotes de até 10.000 pessoas.
  - [`Client.CreateLeadForm`](methods/client.md#clientcreateleadform): Cria um formulário instantâneo vinculado à Página do Facebook para coletar nome, email, telefone e perguntas extras de interessados diretamente no aplicativo. Salvar o formulário não coloca anúncios no ar nem gasta verba sozinho.
  - [`Client.CreatePausedCampaign`](methods/client.md#clientcreatepausedcampaign): Cria uma campanha e, opcionalmente, um conjunto de anúncios e um anúncio estritamente em status pausado, sem gastar nenhuma verba até você ativar explicitamente. Todos os valores monetários são validados contra a moeda da conta antes de qualquer escrita.
  - [`Client.CreateTestLead`](methods/client.md#clientcreatetestlead): Gera um preenchimento simulado em um formulário instantâneo da Página para validar se os dados chegam corretamente ao CRM ou webhook da loja. É apenas um envio de teste e não gasta verba de anúncios.
  - [`Client.CreateUserBusinesses`](methods/client.md#clientcreateuserbusinesses): Abre um novo portfólio no Gerenciador de Negócios sob a conta do usuário conectado, reunindo o nome da empresa e o ramo de atuação. A criação do portfólio não pode ser desfeita por este método e não gasta verba de mídia sozinha.
  - [`Client.CreateUserPage`](methods/client.md#clientcreateuserpage): Cria uma nova Página comercial do Facebook vinculada ao usuário, com nome público, categoria, endereço e site da empresa. Publica apenas a presença da marca na rede social e não gasta orçamento publicitário sozinha.
  - [`Client.DeleteAdAccountCampaigns`](methods/client.md#clientdeleteadaccountcampaigns): Exclui em lote campanhas de uma conta de anúncios seguindo a regra escolhida, como remover as mais antigas ou arquivadas antes de uma data. As campanhas apagadas somem permanentemente do Gerenciador de Anúncios e a exclusão é definitiva.
  - [`Client.DeleteAdAccountVideos`](methods/client.md#clientdeleteadaccountvideos): Remove definitivamente um vídeo guardado na biblioteca de mídia da conta de anúncios. O arquivo desaparece da biblioteca da conta e a remoção não pode ser desfeita.
  - [`Client.DeleteAdImage`](methods/client.md#clientdeleteadimage): Apaga permanentemente uma imagem da biblioteca de mídia da conta de anúncios a partir do seu código de verificação. A foto deixa de ficar disponível para novos anúncios e a exclusão é irreversível.
  - [`Client.DeleteAdObject`](methods/client.md#clientdeleteadobject): Exclui definitivamente um conjunto de anúncios, um anúncio ou um criativo específico da conta. O item escolhido some da estrutura da campanha e não pode ser recuperado depois.
  - [`Client.DeleteAdVideo`](methods/client.md#clientdeleteadvideo): Remove permanentemente um vídeo publicitário usando diretamente o identificador do vídeo. O conteúdo é apagado de forma definitiva e não há como restaurá-lo após a confirmação.
  - [`Client.DeleteBusinessUser`](methods/client.md#clientdeletebusinessuser): Revoga o acesso e exclui definitivamente uma pessoa do Gerenciador de Negócios da empresa. O ex-colaborador ou prestador perde o acesso aos ativos vinculados e só volta se receber um novo convite.
  - [`Client.DeleteCampaign`](methods/client.md#clientdeletecampaign): Apaga permanentemente uma campanha específica da conta de anúncios. A campanha e sua veiculação são encerradas de vez, sumindo da lista ativa sem possibilidade de desfazer.
  - [`Client.DeleteChildBusiness`](methods/client.md#clientdeletechildbusiness): Exclui em definitivo um negócio filho vinculado ao Gerenciador de Negócios principal, exigindo confirmação explícita do proprietário. Todo o cadastro desse negócio filho é removido permanentemente sem chance de reversão.
  - [`Client.DeleteCustomAudience`](methods/client.md#clientdeletecustomaudience): Apaga definitivamente um público personalizado da conta de anúncios. A lista de segmentação some permanentemente da biblioteca e não pode ser recuperada depois da exclusão.
  - [`Client.DeleteCustomConversion`](methods/client.md#clientdeletecustomconversion): Exclui permanentemente uma conversão personalizada cadastrada na conta de anúncios. A regra deixa de existir para relatórios e otimização futura e a exclusão não pode ser desfeita.
  - [`Client.DeleteLead`](methods/client.md#clientdeletelead): Remove definitivamente um contato de teste enviado a um formulário instantâneo da Página. O registro fictício some da lista de cadastros e a remoção é irreversível.
  - [`Client.DeleteManagedPartnerBusiness`](methods/client.md#clientdeletemanagedpartnerbusiness): Encerra e apaga definitivamente um negócio parceiro gerenciado pelo negócio principal, mediante confirmação explícita do responsável. O cadastro do parceiro desaparece de forma permanente e não pode ser revertido.
  - [`Client.DeleteObject`](methods/client.md#clientdeleteobject): Exclui permanentemente uma campanha, conjunto de anúncios, anúncio, criativo ou público personalizado em uma única tentativa, somente quando a trava de confirmação está ativada. A exclusão encerra qualquer veiculação do objeto e não gera gasto novo.
  - [`Client.EstimateAdAccountMessageDelivery`](methods/client.md#clientestimateadaccountmessagedelivery): Simula quantas pessoas podem receber uma campanha de mensagens de marketing na conta de anúncios para o público, orçamento e destino informados. É somente uma projeção de planejamento que não envia mensagens nem gasta verba de mídia.
  - [`Client.EstimateAdDelivery`](methods/client.md#clientestimateaddelivery): Calcula a projeção de alcance e entrega na conta de anúncios para uma combinação de público e objetivo de otimização. Funciona apenas como consulta prévia e não cria campanha nem gasta orçamento.
  - [`Client.EstimateAdSetDelivery`](methods/client.md#clientestimateadsetdelivery): Consulta a estimativa de entrega de um conjunto de anúncios já existente, permitindo testar outro público ou objetivo apenas para simulação. A chamada não altera o conjunto salvo nem consome verba de mídia.
  - [`Client.EstimateAdSetMessageDelivery`](methods/client.md#clientestimateadsetmessagedelivery): Simula quantas conversas um conjunto de anúncios pode gerar com um orçamento e público hipotéticos, sem alterar a campanha ativa nem gastar verba.
  - [`Client.EstimateTargetingReach`](methods/client.md#clientestimatetargetingreach): Calcula o tamanho estimado do público que uma combinação de filtros consegue alcançar na conta de anúncios, sem criar anúncio nem gastar verba.
  - [`Client.FetchLeads`](methods/client.md#clientfetchleads): Baixa leads de um anúncio ou formulário de cadastro percorrendo a paginação automaticamente, sem alterar campanhas nem gastar verba. Dados pessoais ficam mascarados na impressão padrão dos resultados.
  - [`Client.FindAdAccountDeprecatedTargetingAdSets`](methods/client.md#clientfindadaccountdeprecatedtargetingadsets): Consulta descontinuada que aponta conjuntos de anúncios apoiados em interesses ou opções de público que a Meta está retirando do ar, sem alterar campanhas nem gastar verba.
  - [`Client.FindAdAccountMatchedSearchApplications`](methods/client.md#clientfindadaccountmatchedsearchapplications): Procura aplicativos nas lojas oficiais a partir da conta de anúncios para identificar o cadastro correto antes de divulgar instalações, sem gastar verba.
  - [`Client.FindAdObjectsByLabels`](methods/client.md#clientfindadobjectsbylabels): Encontra campanhas, conjuntos, anúncios ou criativos da conta marcados com determinadas etiquetas organizacionais, em leitura pura e sem gasto de verba.
  - [`Client.GenerateAdPreviews`](methods/client.md#clientgenerateadpreviews): Monta a visualização de como um anúncio vai aparecer no feed, nos stories ou em outros espaços da Meta, sem publicar a peça nem consumir verba.
  - [`Client.GetAdAccountAdSavedKeywords`](methods/client.md#clientgetadaccountadsavedkeywords): Lê a lista de palavras-chave guardadas na conta de anúncios para consulta e reaproveitamento, sem modificar campanhas nem gastar verba.
  - [`Client.GetAdAccountAdsVolume`](methods/client.md#clientgetadaccountadsvolume): Mostra quantos anúncios ativos ou em análise a conta possui em relação ao teto permitido pela Meta, em uma checagem gratuita que não consome verba.
  - [`Client.GetAdAccountAffectedAdSets`](methods/client.md#clientgetadaccountaffectedadsets): Lista os conjuntos de anúncios da conta que foram impactados por avisos, mudanças de política ou ajustes da plataforma, sem alterar nada nem gastar verba.
  - [`Client.GetAdAccountAsyncRequests`](methods/client.md#clientgetadaccountasyncrequests): Acompanha o estado de envios em lote e operações assíncronas pendentes ou concluídas na conta de anúncios, sem custo de mídia.
  - [`Client.GetAdAccountAudienceFunnel`](methods/client.md#clientgetadaccountaudiencefunnel): Consulta a distribuição dos públicos da conta ao longo das etapas do funil de vendas, apenas em leitura e sem gastar verba.
  - [`Client.GetAdAccountControls`](methods/client.md#clientgetadaccountcontrols): Exibe as travas de proteção de marca, listas de bloqueio e controles de veiculação ativos na conta de anúncios, sem mexer nas campanhas nem gastar verba.
  - [`Client.GetAdAccountCustomAudienceTerms`](methods/client.md#clientgetadaccountcustomaudienceterms): Verifica os termos de uso exigidos pela Meta para trabalhar com listas de clientes e públicos personalizados na conta, sem consumir verba.
  - [`Client.GetAdAccountDSARecommendations`](methods/client.md#clientgetadaccountdsarecommendations): Consulta recomendações de transparência para anúncios ligadas à legislação europeia de serviços digitais na conta, sem aplicar mudanças nem gastar verba.
  - [`Client.GetAdAccountIOSFourteenCampaignLimits`](methods/client.md#clientgetadaccountiosfourteencampaignlimits): Consulta quantas campanhas voltadas a aparelhos da Apple ainda podem ser criadas para um aplicativo específico na conta, sem gastar verba.
  - [`Client.GetAdAccountInstagramAccountsWithIABP`](methods/client.md#clientgetadaccountinstagramaccountswithiabp): Lista os perfis do Instagram conectados à conta de anúncios que podem assinar e exibir campanhas da loja, apenas em leitura e sem gasto de verba.
  - [`Client.GetAdAccountMCMEConversions`](methods/client.md#clientgetadaccountmcmeconversions): Recupera os registros de conversão voltados à mensuração integrada entre canais da conta de anúncios, sem alterar campanhas nem gastar verba.
  - [`Client.GetAdAccountMaxBid`](methods/client.md#clientgetadaccountmaxbid): Informa o maior valor de lance aceito pela Meta para a conta de anúncios, permitindo validar configurações antes de publicar e sem gastar verba.
  - [`Client.GetAdAccountMinimumBudgets`](methods/client.md#clientgetadaccountminimumbudgets): Traz os pisos mínimos de orçamento diário e total exigidos pela Meta para a moeda da conta de anúncios, sem cobrar nada nem alterar campanhas.
  - [`Client.GetAdAccountReachFrequencyPredictions`](methods/client.md#clientgetadaccountreachfrequencypredictions): Consulta as previsões de alcance e frequência já salvas na conta de anúncios, apenas para leitura e sem reservar nem gastar verba.
  - [`Client.GetAdAccountRuleHistory`](methods/client.md#clientgetadaccountrulehistory): Mostra o histórico de execuções das regras automatizadas da conta, revelando quando uma campanha foi pausada ou teve o orçamento ajustado, sem gastar verba.
  - [`Client.GetAdAccountTargetingSentences`](methods/client.md#clientgetadaccounttargetingsentences): Traduz uma configuração técnica de segmentação em frases fáceis de ler que explicam exatamente quem vai ver o anúncio, sem alterar campanhas nem gastar verba.
  - [`Client.GetAdAccountTracking`](methods/client.md#clientgetadaccounttracking): Lê as configurações de rastreamento de conversões e medição de resultados vinculadas à conta de anúncios, sem alterar nada nem gastar verba.
  - [`Client.GetAdAccountValueRuleSet`](methods/client.md#clientgetadaccountvalueruleset): Consulta os conjuntos de regras de valor da conta usados para priorizar lances em públicos mais rentáveis, em leitura pura e sem gasto de verba.
  - [`Client.GetAdAccounts`](methods/client.md#clientgetadaccounts): Lista todas as contas de anúncios acessíveis pelo perfil conectado no Composio, sem fazer alterações nem gastar verba.
  - [`Client.GetAdCreative`](methods/client.md#clientgetadcreative): Busca o texto, a imagem, o link de destino e os demais detalhes de um criativo já salvo na conta, em consulta somente leitura que não gasta verba.
  - [`Client.GetAdObjectTargetingSentences`](methods/client.md#clientgetadobjecttargetingsentences): Traduz a segmentação de um anúncio ou conjunto em frases fáceis de ler sobre quem está vendo a propaganda, sem alterar a campanha nem consumir orçamento.
  - [`Client.GetAdPreview`](methods/client.md#clientgetadpreview): Monta a prévia visual de um anúncio ou criativo já cadastrado no formato escolhido, como feed ou stories, em leitura pura que não publica nada nem gasta verba.
  - [`Client.GetAdSetAsyncAdRequests`](methods/client.md#clientgetadsetasyncadrequests): Consulta a fila de pedidos em segundo plano ligados a um conjunto de anúncios para acompanhar o processamento em lote, sem disparar cobrança nem alterar a entrega.
  - [`Client.GetAdStudy`](methods/client.md#clientgetadstudy): Lê a configuração, as datas e o estado atual de um estudo comparativo de anúncios cadastrado na Meta, sem mexer nas campanhas nem gastar verba.
  - [`Client.GetAdVideoBoostAdsList`](methods/client.md#clientgetadvideoboostadslist): Lista todos os anúncios de impulsionamento ligados a um vídeo específico da conta, em operação apenas de leitura sem nenhum custo de mídia.
  - [`Client.GetAdVideoCaptions`](methods/client.md#clientgetadvideocaptions): Verifica quais arquivos de legenda estão anexados a um vídeo de anúncio, sem editar o arquivo original nem consumir verba.
  - [`Client.GetAdVideoCrosspostSharedPages`](methods/client.md#clientgetadvideocrosspostsharedpages): Mostra quais páginas do Facebook têm autorização para publicar de forma cruzada um vídeo de anúncio, em consulta somente leitura que não gera despesa.
  - [`Client.GetAdVideoInsights`](methods/client.md#clientgetadvideoinsights): Recupera indicadores de visualização e retenção de um vídeo usado em anúncios, permitindo avaliar se o público assiste até o fim sem gastar orçamento extra.
  - [`Client.GetAdVideoLikes`](methods/client.md#clientgetadvideolikes): Consulta as curtidas recebidas por um vídeo de anúncio para medir a reação do público, sem modificar a publicação nem gerar cobrança.
  - [`Client.GetAdVideoPollSettings`](methods/client.md#clientgetadvideopollsettings): Lê como as enquetes anexadas a um vídeo de anúncio estão configuradas para aparecer na tela, em consulta apenas informativa que não gasta verba.
  - [`Client.GetAdVideoPolls`](methods/client.md#clientgetadvideopolls): Lista as perguntas e alternativas das enquetes criadas dentro de um vídeo de anúncio, sem alterar respostas nem consumir verba.
  - [`Client.GetAdVideoSponsorTags`](methods/client.md#clientgetadvideosponsortags): Consulta as marcas patrocinadoras marcadas em um vídeo de anúncio feito em parceria paga, sem mudar nenhuma marcação nem gerar custo.
  - [`Client.GetBusinessAdAccountInfos`](methods/client.md#clientgetbusinessadaccountinfos): Reúne dados cadastrais das contas de anúncios ligadas ao Gerenciador de Negócios, com filtros por usuário ou conta, em consulta de leitura que não gasta verba.
  - [`Client.GetBusinessAdCustomDerivedMetrics`](methods/client.md#clientgetbusinessadcustomderivedmetrics): Lista as métricas personalizadas com fórmulas próprias salvas no Gerenciador de Negócios, sem tocar nas campanhas nem gastar verba.
  - [`Client.GetBusinessAdsDataset`](methods/client.md#clientgetbusinessadsdataset): Consulta os conjuntos de dados de eventos do negócio, onde ficam registros de visitas e compras vindos do site ou loja, sem alterar rastreamento nem gastar verba.
  - [`Client.GetBusinessAdsReportingMMMReports`](methods/client.md#clientgetbusinessadsreportingmmmreports): Busca os relatórios de modelagem de retorno de mídia gerados no Gerenciador de Negócios, em leitura pura que não dispara cobranças.
  - [`Client.GetBusinessAdsReportingMMMSchedulers`](methods/client.md#clientgetbusinessadsreportingmmmschedulers): Consulta os agendamentos automáticos que geram relatórios periódicos de retorno de mídia no negócio, sem criar novas rotinas nem gastar verba.
  - [`Client.GetBusinessAudienceNetworkPlacements`](methods/client.md#clientgetbusinessaudiencenetworkplacements): Exibe os espaços de veiculação na rede de parceiros da Meta associados ao negócio, em operação somente leitura que não consome orçamento.
  - [`Client.GetBusinessCPASBusinessSetupConfig`](methods/client.md#clientgetbusinesscpasbusinesssetupconfig): Recupera a configuração geral de anúncios colaborativos entre marcas e varejistas no Gerenciador de Negócios, sem modificar parcerias nem gastar verba.
  - [`Client.GetBusinessCPASMerchantConfig`](methods/client.md#clientgetbusinesscpasmerchantconfig): Lê os ajustes de comerciante usados nas campanhas colaborativas de catálogo no negócio, mantendo tudo intacto e sem custo de mídia.
  - [`Client.GetBusinessCommerceMerchantSettings`](methods/client.md#clientgetbusinesscommercemerchantsettings): Consulta as configurações de comércio eletrônico e vitrine associadas ao Gerenciador de Negócios, sem alterar a loja nem gastar verba.
  - [`Client.GetBusinessCreditCards`](methods/client.md#clientgetbusinesscreditcards): Lista os cartões de crédito cadastrados no Gerenciador de Negócios para pagar anúncios, em consulta somente leitura que não faz nenhuma cobrança.
  - [`Client.GetBusinessExtendedCredit`](methods/client.md#clientgetbusinessextendedcredit): Consulta as linhas de crédito mensal aprovadas pela Meta para faturamento das campanhas do negócio, sem solicitar alteração nem gerar despesa.
  - [`Client.GetBusinessExtendedCreditApplications`](methods/client.md#clientgetbusinessextendedcreditapplications): Acompanha o status das solicitações de linha de crédito mensal enviadas pelo negócio à Meta, sem abrir novos pedidos nem consumir verba.
  - [`Client.GetBusinessMeasurementReportDataset`](methods/client.md#clientgetbusinessmeasurementreportdataset): Consulta os conjuntos de dados usados em relatórios de medição feitos por auditorias externas no Gerenciador de Negócios, sem tocar em campanhas ativas nem mexer no orçamento.
  - [`Client.GetBusinessOpenbridgeConfigurations`](methods/client.md#clientgetbusinessopenbridgeconfigurations): Lista as integrações de envio de eventos via servidor cadastradas no Gerenciador de Negócios, em consulta gratuita que não movimenta o saldo de anúncios.
  - [`Client.GetBusinessPartnerAccountLinking`](methods/client.md#clientgetbusinesspartneraccountlinking): Exibe os vínculos entre o Gerenciador de Negócios e contas de parceiros externos, funcionando apenas como leitura e sem nenhum gasto de mídia.
  - [`Client.GetBusinessPicture`](methods/client.md#clientgetbusinesspicture): Recupera o endereço e as dimensões da imagem de perfil do Gerenciador de Negócios, sem modificar a conta nem consumir orçamento.
  - [`Client.GetBusinessPreverifiedNumbers`](methods/client.md#clientgetbusinesspreverifiednumbers): Mostra os telefones comerciais já pré-validados no Gerenciador de Negócios e o estado da confirmação de cada linha, sem gerar cobrança de anúncios.
  - [`Client.GetBusinessResellerGuidances`](methods/client.md#clientgetbusinessresellerguidances): Lê as recomendações e orientações comerciais publicadas pela Meta para negócios que operam como revendedores, em operação de consulta livre de custos de mídia.
  - [`Client.GetCatalogEventStats`](methods/client.md#clientgetcatalogeventstats): Reúne as estatísticas de visualizações, carrinhos e compras associadas aos produtos de um catálogo da loja, em checagem somente leitura que não gasta verba.
  - [`Client.GetCurrentApp`](methods/client.md#clientgetcurrentapp): Identifica qual aplicativo da Meta está autenticado na conexão atual e devolve seus dados cadastrais, sem mexer em campanhas nem consumir verba.
  - [`Client.GetCustomAudienceHealth`](methods/client.md#clientgetcustomaudiencehealth): Avalia a saúde e a qualidade de correspondência de um público personalizado de clientes, sem editar a lista nem gastar saldo de mídia.
  - [`Client.GetCustomAudienceSessions`](methods/client.md#clientgetcustomaudiencesessions): Acompanha o andamento das sessões de envio de contatos para um público personalizado, sem modificar anúncios nem consumir verba.
  - [`Client.GetCustomAudienceSharedAccountInfo`](methods/client.md#clientgetcustomaudiencesharedaccountinfo): Informa quais outras contas de anúncios receberam permissão para usar um público personalizado, em consulta segura que não gera custo.
  - [`Client.GetInsights`](methods/client.md#clientgetinsights): Extrai relatórios completos de desempenho com gasto, alcance, cliques e conversões de uma conta, campanha, conjunto ou anúncio, sem acionar veiculação nem gerar despesas adicionais.
  - [`Client.GetLeadFormTestLeads`](methods/client.md#clientgetleadformtestleads): Busca os cadastros de teste enviados para um formulário de captação de contatos, permitindo validar o recebimento sem gastar verba de campanha.
  - [`Client.GetMultipleObjects`](methods/client.md#clientgetmultipleobjects): Lê até cinquenta campanhas, conjuntos, anúncios ou criativos de uma só vez pelo código identificador, economizando chamadas e mantendo o orçamento intocado.
  - [`Client.GetObject`](methods/client.md#clientgetobject): Consulta os detalhes cadastrais e propriedades de qualquer item da Meta pelo seu código numérico, em leitura direta e sem custo de veiculação.
  - [`Client.GetPageAccounts`](methods/client.md#clientgetpageaccounts): Lista as Páginas do Facebook administradas pelo perfil conectado, trazendo identificadores e atributos básicos sem criar cobranças ou editar a conta.
  - [`Client.GetPixelDaChecks`](methods/client.md#clientgetpixeldachecks): Executa checagens automáticas no pixel de rastreamento para detectar parâmetros faltando ou quedas bruscas em eventos de anúncios dinâmicos, sem impacto no saldo de anúncios.
  - [`Client.GetPixelEventStats`](methods/client.md#clientgetpixeleventstats): Mostra a contagem e a distribuição dos eventos recentes captados pelo pixel no site ou no servidor, apenas em leitura e sem consumir orçamento.
  - [`Client.GetPixelOfflineEventUploads`](methods/client.md#clientgetpixelofflineeventuploads): Consulta o histórico de lotes de vendas presenciais ou pedidos fechados fora do site enviados para um pixel, preservando as campanhas e o saldo da conta intactos.
  - [`Client.GetPixelOpenbridgeConfigurations`](methods/client.md#clientgetpixelopenbridgeconfigurations): Verifica as configurações de ponte de eventos em nuvem ligadas a um pixel específico, em leitura gratuita que não afeta o orçamento de mídia.
  - [`Client.GetUser`](methods/client.md#clientgetuser): Consulta o nome, o identificador e os dados básicos da pessoa autenticada na integração, sem alterar nada na conta nem gastar verba.
  - [`Client.GetVideoLegacy`](methods/client.md#clientgetvideolegacy): Consulta legada e descontinuada que lê os dados de um vídeo de anúncio pelo identificador, sem modificar peças nem gastar verba; prefira a leitura genérica de objetos.
  - [`Client.InsightsReport`](methods/client.md#clientinsightsreport): Coleta relatórios paginados de desempenho de uma conta de anúncios, campanha, conjunto de anúncios ou anúncio preservando valores decimais exatos como texto. Usa por padrão a configuração de atribuição da conta, igual ao Gerenciador de Anúncios, e não altera verba.
  - [`Client.ListActivities`](methods/client.md#clientlistactivities): Recupera a linha do tempo de edições, pausas e alterações feitas em uma conta, campanha ou anúncio, funcionando só como auditoria e sem gastar verba.
  - [`Client.ListAdAccountAdPlacePageSets`](methods/client.md#clientlistadaccountadplacepagesets): Lista os agrupamentos de páginas de lojas físicas cadastrados na conta de anúncios para campanhas locais, em leitura pura e sem gasto de mídia.
  - [`Client.ListAdAccountAdsReportingMMMReports`](methods/client.md#clientlistadaccountadsreportingmmmreports): Lista os relatórios de modelagem de mistura de mídia gerados para a conta de anúncios, permitindo acompanhar análises estatísticas sem gerar cobrança de veiculação.
  - [`Client.ListAdAccountAdsReportingMMMSchedulers`](methods/client.md#clientlistadaccountadsreportingmmmschedulers): Mostra os agendamentos automáticos de relatórios de atribuição de mídia cadastrados na conta de anúncios. A consulta apenas lê a programação existente e não gasta nenhuma verba.
  - [`Client.ListAdAccountAdvertisableApplications`](methods/client.md#clientlistadaccountadvertisableapplications): Lista os aplicativos que a conta de anúncios tem permissão para divulgar em campanhas de instalação ou engajamento. Como é uma leitura de cadastro, essa operação nunca consome orçamento.
  - [`Client.ListAdAccountApplications`](methods/client.md#clientlistadaccountapplications): Recupera os aplicativos vinculados à conta de anúncios no painel da Meta, exibindo quais apps estão conectados para rastreamento ou campanhas. Trata-se de uma consulta segura sem gasto de verba.
  - [`Client.ListAdAccountAsyncAdRequestSets`](methods/client.md#clientlistadaccountasyncadrequestsets): Exibe os lotes de criação em massa de anúncios enviados de forma assíncrona para a conta, informando o andamento de cada pacote. Apenas consulta o histórico de filas e não gera cobrança de mídia.
  - [`Client.ListAdAccountAsyncCreatives`](methods/client.md#clientlistadaccountasynccreatives): Consulta as solicitações assíncronas de montagem de peças criativas na conta de anúncios, permitindo conferir quais já ficaram prontas. A leitura não publica anúncios nem movimenta verba.
  - [`Client.ListAdAccountBroadTargetingCategories`](methods/client.md#clientlistadaccountbroadtargetingcategories): Apresenta as categorias amplas de segmentação liberadas para a conta de anúncios, ajudando a encontrar grupos prontos de interesse e perfil de compra. É uma consulta informativa que não gasta verba.
  - [`Client.ListAdAccountCloudPlayables`](methods/client.md#clientlistadaccountcloudplayables): Enumera as experiências interativas jogáveis hospedadas em nuvem associadas à conta de anúncios. Essa consulta serve apenas para conferência da biblioteca e não consome nenhum centavo do orçamento.
  - [`Client.ListAdAccountConnectedInstagramAccounts`](methods/client.md#clientlistadaccountconnectedinstagramaccounts): Informa quais perfis do Instagram estão conectados à conta de anúncios para exibir anúncios no feed, nos stories e nos reels. Por ser somente leitura, não altera vínculos nem gera cobrança.
  - [`Client.ListAdAccountConversionGoals`](methods/client.md#clientlistadaccountconversiongoals): Obtém as metas de conversão definidas na conta de anúncios, mostrando quais resultados de venda ou cadastro orientam a entrega das campanhas. Não modifica configurações e não gera custo de veiculação.
  - [`Client.ListAdAccountImpactingAdStudies`](methods/client.md#clientlistadaccountimpactingadstudies): Relaciona os experimentos e testes de impacto que estão influenciando a entrega da conta de anúncios. A consulta ajuda a explicar variações de desempenho sem mexer nas campanhas nem gastar verba.
  - [`Client.ListAdAccountInstagramAccounts`](methods/client.md#clientlistadaccountinstagramaccounts): Lista todas as contas do Instagram acessíveis pela conta de anúncios para selecionar a identidade de exibição dos anúncios. Apenas consulta os perfis disponíveis e não consome verba publicitária.
  - [`Client.ListAdAccountLabels`](methods/client.md#clientlistadaccountlabels): Busca os rótulos organizacionais criados na conta de anúncios para classificar campanhas, conjuntos, anúncios e criativos. A chamada somente lê as etiquetas existentes e não gera nenhum gasto.
  - [`Client.ListAdAccountOnBehalfRequests`](methods/client.md#clientlistadaccountonbehalfrequests): Consulta os pedidos de autorização para anunciar em nome de terceiros vinculados à conta de anúncios, com filtro por situação do pedido. Por ser leitura de governança, não gasta verba.
  - [`Client.ListAdAccountPixels`](methods/client.md#clientlistadaccountpixels): Lista os códigos de rastreamento de eventos associados à conta de anúncios, usados para medir visitas, carrinhos e compras no site da loja. A consulta apenas lê os rastreadores e não consome verba.
  - [`Client.ListAdAccountPlayables`](methods/client.md#clientlistadaccountplayables): Recupera a biblioteca de arquivos de anúncios interativos jogáveis cadastrados na conta de anúncios. Trata-se de uma conferência de acervo criativo sem qualquer impacto na verba.
  - [`Client.ListAdAccountProjects`](methods/client.md#clientlistadaccountprojects): Mostra os projetos organizacionais vinculados à conta de anúncios para agrupar iniciativas e relatórios internos. Como apenas consulta os cadastros, não ativa veiculação nem gasta orçamento.
  - [`Client.ListAdAccountPublisherBlockLists`](methods/client.md#clientlistadaccountpublisherblocklists): Exibe as listas de bloqueio de sites, páginas e aplicativos onde a loja não quer exibir seus anúncios. A leitura serve para revisar a proteção de marca e não consome verba.
  - [`Client.ListAdAccountRecommendations`](methods/client.md#clientlistadaccountrecommendations): Consulta as recomendações automáticas da Meta para a conta de anúncios, como alertas de fadiga criativa, erros de configuração ou ajustes de posicionamento. Ler as sugestões não aplica nenhuma mudança nem gasta verba.
  - [`Client.ListAdAccountRules`](methods/client.md#clientlistadaccountrules): Lista as regras automatizadas configuradas na conta de anúncios, como pausas por custo alto ou alertas de orçamento. A consulta apenas exibe as regras vigentes, sem disparar ações e sem custo financeiro.
  - [`Client.ListAdAccountSavedAudiences`](methods/client.md#clientlistadaccountsavedaudiences): Recupera os públicos salvos na conta de anúncios, reunindo combinações prontas de localização, idade, interesses e exclusões. Apenas lê a biblioteca de segmentação sem gastar verba.
  - [`Client.ListAdAccountUsers`](methods/client.md#clientlistadaccountusers): Informa quais pessoas têm acesso à conta de anúncios e qual papel cada uma desempenha na operação. Trata-se de uma verificação de segurança e governança que não movimenta orçamento.
  - [`Client.ListAdAccountVideoUploads`](methods/client.md#clientlistadaccountvideouploads): Apresenta o histórico de envios de vídeos publicitários realizados na conta de anúncios, auxiliando no acompanhamento de arquivos já subidos. A chamada somente lê registros e não gera gasto de mídia.
  - [`Client.ListAdCreatives`](methods/client.md#clientlistadcreatives): Percorre a biblioteca de peças criativas cadastradas na conta de anúncios, trazendo títulos, textos, imagens e links configurados em cada anúncio. Como faz somente leitura, não consome verba.
  - [`Client.ListAdImages`](methods/client.md#clientlistadimages): Lista as imagens enviadas para a biblioteca da conta de anúncios, permitindo localizar fotos de produtos por código identificador ou navegar pelo acervo visual. A consulta não publica anúncios nem gasta verba.
  - [`Client.ListAdNetworkAnalytics`](methods/client.md#clientlistadnetworkanalytics): Consulta relatórios de desempenho e receita da rede de anúncios para aplicativos ou sites monetizados no Gerenciador de Negócios. É uma leitura puramente analítica que não gera cobrança de mídia.
  - [`Client.ListAdNetworkAnalyticsResults`](methods/client.md#clientlistadnetworkanalyticsresults): Busca os dados prontos de um relatório analítico da rede de parceiros de anúncios da Meta, usando o código da consulta disparada antes. Por ser uma consulta somente leitura, não consome saldo nem altera configurações.
  - [`Client.ListAdObjectBudgetSchedules`](methods/client.md#clientlistadobjectbudgetschedules): Mostra os aumentos programados de orçamento cadastrados em uma campanha ou conjunto de anúncios para datas especiais de venda. A operação apenas lê a agenda configurada e não gasta verba.
  - [`Client.ListAdObjectCopies`](methods/client.md#clientlistadobjectcopies): Lista todas as cópias criadas a partir de uma campanha, conjunto de anúncios ou anúncio original, ajudando a rastrear versões duplicadas na conta. Essa leitura não ativa anúncios nem consome dinheiro.
  - [`Client.ListAdObjectStudies`](methods/client.md#clientlistadobjectstudies): Consulta os estudos de experimento e medição de impacto ligados a uma conta de anúncios, campanha ou conjunto de anúncios. Trata-se de leitura pura, sem qualquer cobrança de mídia.
  - [`Client.ListAdRuleHistory`](methods/client.md#clientlistadrulehistory): Recupera o registro de execuções de uma regra automatizada, mostrando quando ela pausou, ajustou ou apenas avaliou anúncios da conta. Como apenas consulta o histórico, não gera gasto de verba.
  - [`Client.ListAdSets`](methods/client.md#clientlistadsets): Carrega os conjuntos de anúncios da conta, permitindo filtrar por status, data de atualização e janela de desempenho. É uma leitura segura que não veicula anúncios nem desconta verba.
  - [`Client.ListAdStudies`](methods/client.md#clientlistadstudies): Relaciona os estudos de mensuração e testes de impacto criados dentro do Gerenciador de Negócios da empresa. A chamada executa somente leitura e não movimenta verba publicitária.
  - [`Client.ListAdVideoCollaborators`](methods/client.md#clientlistadvideocollaborators): Verifica quais Páginas do Facebook estão autorizadas como colaboradoras em um vídeo publicitário da conta. Por se limitar a consultar permissões do vídeo, não consome orçamento.
  - [`Client.ListAdVideos`](methods/client.md#clientlistadvideos): Percorre a biblioteca de vídeos da conta de anúncios com filtros por nome, dimensões, duração e formato de tela. Essa consulta apenas lê o acervo de mídia e não gasta verba.
  - [`Client.ListAds`](methods/client.md#clientlistads): Traz os anúncios individuais cadastrados na conta de anúncios com os campos solicitados para conferência de status e estrutura. Consulta somente leitura, sem qualquer impacto na verba.
  - [`Client.ListAgencies`](methods/client.md#clientlistagencies): Mostra todas as agências parceiras com permissão de acesso a um Gerenciador de Negócios ou a uma conta de anúncios específica. Apenas consulta vínculos existentes e não gasta verba.
  - [`Client.ListAssignedPages`](methods/client.md#clientlistassignedpages): Exibe as Páginas do Facebook atribuídas a um usuário específico dentro do Gerenciador de Negócios. Trata-se de conferência de acesso somente leitura, sem custo de anúncios.
  - [`Client.ListAssignedUsers`](methods/client.md#clientlistassignedusers): Identifica quem são as pessoas e usuários de sistema com acesso concedido a uma Página do Facebook ou conta de anúncios no contexto do negócio. A consulta não modifica permissões nem gasta verba.
  - [`Client.ListBusinessAdAccounts`](methods/client.md#clientlistbusinessadaccounts): Lista as contas de anúncios próprias pertencentes ao Gerenciador de Negócios da empresa, com identificador, nome e moeda conforme os campos pedidos. Operação de leitura que não consome saldo.
  - [`Client.ListBusinessAssetGroups`](methods/client.md#clientlistbusinessassetgroups): Consulta os grupos de ativos usados no Gerenciador de Negócios para organizar contas, Páginas e catálogos por filial ou linha de produto. Por ser somente leitura, não gera cobrança.
  - [`Client.ListBusinessClientPixels`](methods/client.md#clientlistbusinessclientpixels): Reúne os códigos de rastreamento de clientes compartilhados com o Gerenciador de Negócios para acompanhamento de visitas e vendas. A listagem é apenas informativa e não gasta verba.
  - [`Client.ListBusinessClientProductCatalogs`](methods/client.md#clientlistbusinessclientproductcatalogs): Lista os catálogos de produtos de clientes compartilhados com o Gerenciador de Negócios para uso em anúncios de vitrine e estoque. Essa consulta lê somente os vínculos e não desconta verba.
  - [`Client.ListBusinessClientWhatsAppBusinessAccounts`](methods/client.md#clientlistbusinessclientwhatsappbusinessaccounts): Consulta as contas do WhatsApp Business de clientes que foram compartilhadas com o Gerenciador de Negócios. Como apenas lista os vínculos ativos, não envia mensagens nem gasta verba.
  - [`Client.ListBusinessEventSourceGroups`](methods/client.md#clientlistbusinesseventsourcegroups): Recupera os grupos de fontes de eventos configurados no Gerenciador de Negócios para reunir dados de site, aplicativo e loja física. Leitura pura, sem alterar regras nem gastar dinheiro.
  - [`Client.ListBusinessInstagramAccounts`](methods/client.md#clientlistbusinessinstagramaccounts): Exibe as contas do Instagram associadas ao Gerenciador de Negócios da marca, facilitando a conferência de perfis conectados para anúncios. Consulta somente leitura, sem gasto de verba.
  - [`Client.ListBusinessInstagramBusinessAccounts`](methods/client.md#clientlistbusinessinstagrambusinessaccounts): Lista as contas comerciais do Instagram vinculadas ao portfólio empresarial, com foco nos perfis configurados para operação profissional. Não altera nada na conta nem consome verba.
  - [`Client.ListBusinessInvoices`](methods/client.md#clientlistbusinessinvoices): Busca as faturas de cobrança de anúncios emitidas para o Gerenciador de Negócios, com filtro por data de cobrança, data de emissão ou número específico. Leitura financeira segura que não gera novo débito.
  - [`Client.ListBusinessOwnedInstagramAccounts`](methods/client.md#clientlistbusinessownedinstagramaccounts): Mostra apenas as contas do Instagram cuja titularidade pertence diretamente ao Gerenciador de Negócios da empresa, separando ativos próprios de perfis de terceiros. A leitura não gasta verba.
  - [`Client.ListBusinessOwnedPixels`](methods/client.md#clientlistbusinessownedpixels): Lista os códigos de rastreamento de propriedade do próprio Gerenciador de Negócios usados para medir acessos e compras na loja virtual. Como faz apenas consulta, não consome saldo de anúncios.
  - [`Client.ListBusinessOwnedWhatsAppBusinessAccounts`](methods/client.md#clientlistbusinessownedwhatsappbusinessaccounts): Consulta as contas do WhatsApp Business de propriedade direta do Gerenciador de Negócios da loja, prontas para atendimento e campanhas de mensagem. Operação somente leitura que não gasta verba.
  - [`Client.ListBusinessPixels`](methods/client.md#clientlistbusinesspixels): Consulta os códigos de rastreamento disponíveis no Gerenciador de Negócios, com opção de filtrar por nome ou identificador e ordenar pelo último disparo de eventos. Essa operação faz somente leitura e não consome verba de anúncios.
  - [`Client.ListBusinessUsers`](methods/client.md#clientlistbusinessusers): Mostra todas as pessoas ativas cadastradas dentro do Gerenciador de Negócios, ajudando a conferir quem tem acesso administrativo ou operacional à estrutura da empresa. Como apenas lê a lista de acessos, não gasta dinheiro.
  - [`Client.ListBusinessWhatsAppCertifications`](methods/client.md#clientlistbusinesswhatsappcertifications): Recupera os registros de certificação do WhatsApp ligados ao Gerenciador de Negócios, podendo restringir a busca a uma empresa cliente específica. Trata-se de verificação somente leitura que não gera cobrança.
  - [`Client.ListBusinesses`](methods/client.md#clientlistbusinesses): Relaciona todos os Gerenciadores de Negócios aos quais o perfil conectado tem acesso, servindo de ponto de partida para descobrir o identificador da empresa. Por ser leitura pura, não movimenta saldo nem ativa mídia.
  - [`Client.ListCampaigns`](methods/client.md#clientlistcampaigns): Traz as campanhas publicitárias cadastradas em uma conta de anúncios, permitindo filtrar pela situação atual para separar o que está rodando do que está pausado. Leitura segura que não altera entrega nem consome orçamento.
  - [`Client.ListCatalogProductFeeds`](methods/client.md#clientlistcatalogproductfeeds): Lista os arquivos de atualização automática de estoque conectados a um catálogo de produtos da loja na Meta. A consulta verifica apenas a configuração de importação e não gasta verba publicitária.
  - [`Client.ListCatalogProductSets`](methods/client.md#clientlistcatalogproductsets): Exibe os conjuntos de produtos criados dentro de um catálogo para agrupar coleções como promoções, lançamentos ou categorias específicas. Como executa somente leitura, não desconta nada da conta.
  - [`Client.ListCatalogProducts`](methods/client.md#clientlistcatalogproducts): Percorre os produtos cadastrados em um catálogo da loja, aceitando filtros para ver apenas itens aprovados ou produtos com erros de validação. Consulta de conferência que não veicula anúncios nem gasta saldo.
  - [`Client.ListClientAdAccounts`](methods/client.md#clientlistclientadaccounts): Lista as contas de anúncios pertencentes a clientes que foram compartilhadas com o Gerenciador de Negócios da empresa. Essa busca lê somente os vínculos autorizados e não gera qualquer gasto.
  - [`Client.ListClientApps`](methods/client.md#clientlistclientapps): Mostra os aplicativos de clientes compartilhados com o Gerenciador de Negócios para acompanhamento de instalações ou campanhas móveis. A chamada realiza apenas leitura e não consome verba.
  - [`Client.ListClientInstagramAssets`](methods/client.md#clientlistclientinstagramassets): Reúne os perfis e ativos do Instagram de clientes que deram acesso ao Gerenciador de Negócios para gestão e anúncios. Operação exclusivamente de consulta, sem impacto no orçamento.
  - [`Client.ListClientOffsiteSignalContainers`](methods/client.md#clientlistclientoffsitesignalcontainers): Consulta os conjuntos de sinais externos de clientes, como fontes de eventos de site ou servidor, compartilhados com o Gerenciador de Negócios. Por se limitar à leitura, não desconta verba.
  - [`Client.ListClientPages`](methods/client.md#clientlistclientpages): Carrega as Páginas do Facebook de clientes compartilhadas com o Gerenciador de Negócios para publicação e patrocínio de anúncios. Como não altera permissões nem cria peças, não consome saldo.
  - [`Client.ListClients`](methods/client.md#clientlistclients): Identifica todas as empresas clientes conectadas ao Gerenciador de Negócios em regime de parceria ou atendimento. Essa listagem é somente leitura e não movimenta orçamento publicitário.
  - [`Client.ListCollaborativeAdsCollaborationRequests`](methods/client.md#clientlistcollaborativeadscollaborationrequests): Busca os pedidos de colaboração enviados ou recebidos para campanhas conjuntas entre marcas e varejistas dentro do Gerenciador de Negócios. Apenas lê o andamento das solicitações e não gasta verba.
  - [`Client.ListCollaborativeAdsSuggestedPartners`](methods/client.md#clientlistcollaborativeadssuggestedpartners): Apresenta sugestões de empresas parceiras elegíveis para campanhas colaborativas de catálogo junto ao Gerenciador de Negócios. Trata-se de consulta exploratória que não gera cobrança.
  - [`Client.ListComments`](methods/client.md#clientlistcomments): Lê os comentários publicados em um post, foto, vídeo ou resposta pertencente a uma Página, com opção de escolher ordenação e nível de agrupamento. Consulta somente leitura que não altera a publicação nem gasta verba.
  - [`Client.ListCustomAudienceAdAccounts`](methods/client.md#clientlistcustomaudienceadaccounts): Verifica quais contas de anúncios receberam compartilhamento de um público personalizado específico, permitindo filtrar pelo nível de permissão concedido. Operação informativa que não consome orçamento.
  - [`Client.ListCustomAudiences`](methods/client.md#clientlistcustomaudiences): Lista os públicos personalizados disponíveis na conta de anúncios, como listas de compradores ou visitantes do site, com filtro opcional por rastreador ou negócio. Como apenas consulta os públicos, não gasta dinheiro.
  - [`Client.ListCustomConversions`](methods/client.md#clientlistcustomconversions): Consulta as conversões personalizadas configuradas na conta de anúncios para medir ações específicas da loja, como visitas à página de obrigado ou pedidos fechados. Leitura pura, sem cobrança de mídia.
  - [`Client.ListGoverningAdRules`](methods/client.md#clientlistgoverningadrules): Mostra quais regras automatizadas estão vinculadas a uma campanha, conjunto de anúncios ou anúncio individual, podendo filtrar pelas regras cuja condição seria satisfeita agora. Não dispara ações nem consome saldo.
  - [`Client.ListInitiatedAudienceSharingRequests`](methods/client.md#clientlistinitiatedaudiencesharingrequests): Relaciona os pedidos de compartilhamento de públicos iniciados pelo Gerenciador de Negócios para liberar audiências a outras empresas. A chamada faz somente leitura e não gera gasto.
  - [`Client.ListLeads`](methods/client.md#clientlistleads): Recupera os cadastros de pessoas interessadas enviados por um anúncio de geração de contatos ou por um formulário da Meta. Por ser uma consulta de leitura dos dados coletados, não consome verba.
  - [`Client.ListManagedPartnerAdsFundingSourceDetails`](methods/client.md#clientlistmanagedpartneradsfundingsourcedetails): Consulta os detalhes das fontes de pagamento usadas em anúncios de parceiros gerenciados ligados ao Gerenciador de Negócios. Trata-se de leitura financeira que não realiza cobranças nem altera faturas.
  - [`Client.ListOwnedApps`](methods/client.md#clientlistownedapps): Lista os aplicativos cuja titularidade pertence diretamente ao Gerenciador de Negócios da empresa, separando o que é próprio daquilo que pertence a terceiros. Operação somente leitura, sem custo de anúncios.
  - [`Client.ListOwnedBusinesses`](methods/client.md#clientlistownedbusinesses): Lista os negócios subordinados pertencentes ao Gerenciador de Negócios principal, ideal para quem administra mais de uma loja ou filial sob a mesma estrutura. A chamada faz apenas leitura e não consome verba de anúncios.
  - [`Client.ListOwnedInstagramAssets`](methods/client.md#clientlistownedinstagramassets): Traz os perfis e ativos do Instagram que pertencem diretamente à empresa no Gerenciador de Negócios, facilitando conferir qual vitrine está ligada à marca. Como se trata de consulta somente leitura, nenhum valor é gasto.
  - [`Client.ListOwnedOffsiteSignalObjects`](methods/client.md#clientlistownedoffsitesignalobjects): Consulta os recipientes próprios de sinais externos cadastrados no negócio, onde ficam reunidos eventos vindos do site ou do aplicativo da loja para medição de vendas. Essa leitura não dispara campanhas nem gera cobrança.
  - [`Client.ListOwnedPages`](methods/client.md#clientlistownedpages): Mostra todas as Páginas do Facebook de propriedade direta do Gerenciador de Negócios da empresa, ajudando a conferir quais vitrines oficiais já estão sob controle total. Por ser leitura pura, não há consumo de orçamento.
  - [`Client.ListOwnedProductCatalogs`](methods/client.md#clientlistownedproductcatalogs): Recupera os catálogos de produtos que pertencem à empresa na Meta, permitindo conferir onde está o estoque usado em anúncios de vitrine e carrossel dinâmico. É uma consulta somente leitura que não desconta saldo.
  - [`Client.ListPendingClientAdAccounts`](methods/client.md#clientlistpendingclientadaccounts): Verifica quais pedidos de acesso a contas de anúncios de clientes ainda aguardam aprovação dentro do Gerenciador de Negócios. Apenas consulta a fila de pendências, sem ativar veiculação nem cobrar verba.
  - [`Client.ListPendingClientApps`](methods/client.md#clientlistpendingclientapps): Exibe os aplicativos de clientes cujo pedido de vínculo ao Gerenciador de Negócios ainda está pendente de aceite. A operação é estritamente de leitura e não movimenta dinheiro.
  - [`Client.ListPendingClientPages`](methods/client.md#clientlistpendingclientpages): Aponta as Páginas do Facebook de clientes que receberam convite de acesso e ainda não responderam à solicitação. Como só lê o estado dos pedidos, não gera custo algum.
  - [`Client.ListPendingOffsiteSignalContainers`](methods/client.md#clientlistpendingoffsitesignalcontainers): Busca os pedidos pendentes de compartilhamento de recipientes de sinais externos que o negócio enviou ou aguarda confirmar. Trata-se de leitura segura que não altera eventos nem consome saldo.
  - [`Client.ListPendingOwnedAdAccounts`](methods/client.md#clientlistpendingownedadaccounts): Relaciona as contas de anúncios que o negócio solicitou reivindicar como próprias e que ainda aguardam confirmação do responsável atual. Essa consulta apenas lê o andamento e não gasta verba.
  - [`Client.ListPendingOwnedPages`](methods/client.md#clientlistpendingownedpages): Apresenta as Páginas do Facebook cuja transferência de propriedade para o Gerenciador de Negócios ainda não foi finalizada. Por fazer somente leitura, não publica nada nem consome orçamento.
  - [`Client.ListPendingUsers`](methods/client.md#clientlistpendingusers): Lista os convites enviados a colaboradores ou gestores de tráfego que ainda não aceitaram entrar no Gerenciador de Negócios. É uma leitura simples que não mexe em campanhas nem gera cobrança.
  - [`Client.ListPixelAdAccounts`](methods/client.md#clientlistpixeladaccounts): Confere quais contas de anúncios da empresa estão ligadas a um código de rastreamento específico, garantindo que as vendas do site cheguem às campanhas certas. A consulta é somente leitura e não consome verba.
  - [`Client.ListPixelSharedAccounts`](methods/client.md#clientlistpixelsharedaccounts): Mostra todas as contas de anúncios de um negócio que receberam compartilhamento de um código de rastreamento de eventos do site. Como realiza apenas consulta, não altera permissões nem gasta saldo.
  - [`Client.ListPixelSharedAgencies`](methods/client.md#clientlistpixelsharedagencies): Identifica quais agências parceiras possuem acesso compartilhado ao código de rastreamento do site da empresa, ajudando a manter controle sobre quem vê os dados de vendas. Não altera nada nem consome orçamento.
  - [`Client.ListPromotablePages`](methods/client.md#clientlistpromotablepages): Retorna as Páginas do Facebook liberadas para veicular anúncios a partir de uma conta de anúncios específica, evitando erros na hora de montar criativos. Por ser somente leitura, não desconta nenhum centavo.
  - [`Client.ListReceivedAudienceSharingRequests`](methods/client.md#clientlistreceivedaudiencesharingrequests): Consulta os pedidos de compartilhamento de públicos recebidos pelo negócio, permitindo saber quais listas de clientes ou visitantes outras empresas ofereceram. Trata-se de leitura pura, sem gasto de verba.
  - [`Client.ListSubscribedApps`](methods/client.md#clientlistsubscribedapps): Lista os aplicativos integrados que estão inscritos para receber notificações e eventos de uma conta de anúncios. Essa consulta apenas lê as integrações ativas e não consome verba publicitária.
  - [`Client.ListSystemUsers`](methods/client.md#clientlistsystemusers): Exibe os usuários de sistema criados no Gerenciador de Negócios, usados por robôs e integrações para operar a conta sem depender do login pessoal de ninguém. A operação só consulta os cadastros e não gera custos.
  - [`Client.ListTargetingSearch`](methods/client.md#clientlisttargetingsearch): Pesquisa opções oficiais de segmentação na Meta por palavra-chave e categoria, como interesses de compra, cidades ou dados demográficos para montar públicos. Como apenas pesquisa opções, não gasta orçamento.
  - [`Client.ListTargetingSuggestions`](methods/client.md#clientlisttargetingsuggestions): Sugere novos interesses, comportamentos e opções de público relacionados a uma lista inicial que já funciona bem para a loja. A chamada serve apenas para explorar ideias e não consome verba.
  - [`Client.ListUserAssignedAssets`](methods/client.md#clientlistuserassignedassets): Mostra quais contas de anúncios, Páginas, catálogos ou outros ativos estão atribuídos a um usuário empresarial ou de sistema específico. Por ser uma consulta somente leitura, não altera acessos nem gera cobrança.
  - [`Client.ListUserPermissions`](methods/client.md#clientlistuserpermissions): Confere quais permissões da Meta estão liberadas ou negadas para o token conectado, ajudando a diagnosticar por que alguma leitura ou ação foi barrada. Não altera configurações e não consome verba.
  - [`Client.ListVideoTags`](methods/client.md#clientlistvideotags): Recupera as etiquetas cadastradas em um vídeo da biblioteca da loja, permitindo saber como o material foi classificado ou quem aparece marcado nele. Trata-se de leitura pura e não gera qualquer gasto.
  - [`Client.ListVideoThumbnails`](methods/client.md#clientlistvideothumbnails): Lista todas as opções de capa em miniatura geradas para um vídeo da loja na Meta, indicando qual imagem está ativa na prévia dos anúncios. Como apenas lê as imagens disponíveis, não consome orçamento.
  - [`Client.PauseObject`](methods/client.md#clientpauseobject): Coloca imediatamente uma campanha, conjunto de anúncios ou anúncio em pausa em uma única tentativa para interromper a veiculação e estancar o gasto de verba.
  - [`Client.PreviewAdCreative`](methods/client.md#clientpreviewadcreative): Gera uma prévia visual de um criativo já cadastrado para conferir imagem, texto e enquadramento antes da veiculação. A consulta apenas monta a visualização e não gasta verba de mídia nem publica o anúncio.
  - [`Client.RemoveAdAccountAgencies`](methods/client.md#clientremoveadaccountagencies): Revoga imediatamente o acesso de uma agência parceira à conta de anúncios da loja. Depois dessa remoção, a agência deixa de visualizar resultados ou alterar campanhas na conta, sem pausar anúncios ativos e sem gerar cobrança.
  - [`Client.RemoveAdAccountAssignedUsers`](methods/client.md#clientremoveadaccountassignedusers): Retira uma pessoa da equipe ou um usuário de sistema da lista de acessos da conta de anúncios. O usuário perde imediatamente a permissão de consultar relatórios ou editar campanhas, mas os anúncios em andamento continuam rodando normalmente.
  - [`Client.RemoveAdAccountAudienceUsers`](methods/client.md#clientremoveadaccountaudienceusers): Remove um lote de contatos de todos os públicos personalizados ligados à conta de anúncios de uma só vez. As pessoas excluídas deixam de ser alcançadas por listas de clientes dessa conta, atendendo pedidos de exclusão sem consumir orçamento.
  - [`Client.RemoveAdAccountSubscribedApps`](methods/client.md#clientremoveadaccountsubscribedapps): Cancela a assinatura de um aplicativo externo que recebia avisos automáticos da conta de anúncios. A desconexão interrompe o envio desses eventos ao sistema integrado, sem mexer em campanhas nem gastar verba.
  - [`Client.RemoveAdSetLabels`](methods/client.md#clientremoveadsetlabels): Retira etiquetas organizacionais de um conjunto de anúncios sem interferir na entrega nem no gasto de mídia. A remoção afeta somente filtros internos e agrupamentos de relatórios no painel.
  - [`Client.RemoveBusinessAdAccounts`](methods/client.md#clientremovebusinessadaccounts): Desvincula uma conta de anúncios do Gerenciador de Negócios da empresa. Essa ação encerra a gestão da conta dentro do portfólio empresarial e não pode ser desfeita automaticamente, embora não faça gastos novos de mídia.
  - [`Client.RemoveBusinessAgencies`](methods/client.md#clientremovebusinessagencies): Encerra o vínculo de parceria entre o Gerenciador de Negócios da loja e uma agência externa. A agência perde o acesso concedido por meio dessa parceria a todos os ativos compartilhados sob esse vínculo, sem consumir verba.
  - [`Client.RemoveBusinessClients`](methods/client.md#clientremovebusinessclients): Desfaz a relação comercial com um negócio cliente dentro do Gerenciador de Negócios. Ao concluir a remoção, o negócio deixa de enxergar e operar os ativos daquele cliente, sem cobrar mídia.
  - [`Client.RemoveBusinessInstagramAccounts`](methods/client.md#clientremovebusinessinstagramaccounts): Desconecta uma conta do Instagram do Gerenciador de Negócios da loja. Depois disso, o perfil deixa de ficar disponível para seleção centralizada em novos anúncios do portfólio, sem apagar publicações orgânicas nem gerar cobrança.
  - [`Client.RemoveBusinessPages`](methods/client.md#clientremovebusinesspages): Retira uma Página do Facebook do Gerenciador de Negócios sem apagar a Página na rede social. O ativo apenas sai do controle do portfólio empresarial, podendo interromper o uso dela em novos anúncios gerenciados por ali, sem gastar verba.
  - [`Client.RemoveCustomAudienceUsers`](methods/client.md#clientremovecustomaudienceusers): Exclui contatos específicos de um único público personalizado da conta de anúncios. As pessoas retiradas param de receber anúncios direcionados a essa lista, mantendo o restante do público intacto e sem gasto de mídia.
  - [`Client.RemovePixelAgencies`](methods/client.md#clientremovepixelagencies): Revoga o acesso de uma agência parceira ao código de rastreamento de eventos da loja. A agência deixa de consultar compras ou editar configurações desse rastreador, enquanto a coleta de eventos no site segue ativa e sem custos extras.
  - [`Client.RemoveUserBusinesses`](methods/client.md#clientremoveuserbusinesses): Desvincula um usuário do Gerenciador de Negócios, encerrando o acesso dele ao portfólio empresarial da loja. A ação é permanente até um novo convite e não altera campanhas ativas nem consome orçamento.
  - [`Client.RenameAdObject`](methods/client.md#clientrenameadobject): Troca apenas o nome de exibição de uma campanha, conjunto de anúncios, anúncio ou criativo no painel da Meta. O ajuste ajuda a padronizar relatórios e não reinicia o aprendizado nem gera gasto adicional de verba.
  - [`Client.ReplaceCustomAudienceUsers`](methods/client.md#clientreplacecustomaudienceusers): Substitui toda a lista de pessoas de um público personalizado pelo novo lote enviado nesta sessão. Quem estava antes e não aparece na nova relação é removido do público, atualizando a segmentação das campanhas sem gasto direto de mídia.
  - [`Client.RevokePixelSharedAccounts`](methods/client.md#clientrevokepixelsharedaccounts): Encerra o compartilhamento do código de rastreamento de eventos com outra conta de anúncios. A conta removida perde a capacidade de usar esses eventos para otimizar campanhas ou criar públicos a partir deles, sem apagar o histórico já coletado e sem gastar verba.
  - [`Client.SearchAdAccountTargeting`](methods/client.md#clientsearchadaccounttargeting): Pesquisa interesses, comportamentos, dados demográficos e categorias aceitos pela Meta para segmentar anúncios na conta. Por ser uma consulta de pesquisa, não altera nenhuma campanha e não gasta verba de mídia.
  - [`Client.SelfCertifyWhatsAppBusiness`](methods/client.md#clientselfcertifywhatsappbusiness): Envia à Meta a autocertificação formal de um negócio cliente para uso comercial do WhatsApp, anexando os documentos comprobatórios exigidos. Trata-se de uma declaração jurídica que exige aprovação expressa do titular e não envolve cobrança de anúncios.
  - [`Client.SendConversionEvents`](methods/client.md#clientsendconversionevents): Envia um lote de eventos de conversão diretamente do servidor da loja para o rastreador ou conjunto de dados da Meta, como compras confirmadas ou cadastros. Os sinais passam a alimentar relatórios de atribuição e a otimização das campanhas, sem cobrar mídia diretamente; com código de teste, ficam restritos à aba de depuração.
  - [`Client.SetAdObjectStatus`](methods/client.md#clientsetadobjectstatus): Altera imediatamente o estado operacional de uma campanha, conjunto de anúncios ou anúncio para ativo, pausado ou arquivado. Ativar um item com orçamento válido inicia a veiculação e pode consumir verba de mídia, enquanto pausar ou arquivar interrompe a entrega.
  - [`Client.ShareBusinessPreverifiedNumbers`](methods/client.md#clientsharebusinesspreverifiednumbers): Compartilha um número de telefone já pré-verificado no Gerenciador de Negócios da loja com um parceiro autorizado. O parceiro passa a poder utilizar esse número validado nos fluxos comerciais permitidos, sem gerar gasto publicitário.
  - [`Client.ShareCustomAudienceAdAccounts`](methods/client.md#clientsharecustomaudienceadaccounts): Compartilha um público personalizado com outras contas de anúncios para que elas também possam anunciar para essa base de clientes. Se a opção de substituição for ligada, todas as contas que antes tinham acesso e não estiverem na nova lista perdem a permissão; a operação não gasta verba.
  - [`Client.SharePixelSharedAccounts`](methods/client.md#clientsharepixelsharedaccounts): Libera o código de rastreamento de eventos da loja para ser usado por outra conta de anúncios dentro do negócio. A conta destinatária passa a acompanhar conversões do site e otimizar anúncios com esses dados, sem gerar cobrança de mídia.
  - [`Client.StartAsyncInsightsReport`](methods/client.md#clientstartasyncinsightsreport): Inicia em segundo plano o processamento de um relatório completo de desempenho da conta, campanha, conjunto ou anúncio, útil quando há muitas métricas ou períodos longos. A geração apenas consolida números para consulta posterior e não gasta verba de mídia nem altera anúncios.
  - [`Client.SubmitAdAccountAsyncAdRequestSets`](methods/client.md#clientsubmitadaccountasyncadrequestsets): Envia de uma só vez um conjunto de especificações de anúncios para a Meta montar em segundo plano na conta da loja. O envio não pode ser desfeito e, se os anúncios definidos nas especificações nascerem em estado ativo, passam a consumir o orçamento dos conjuntos assim que aprovados; já se forem enviados em modo pausado, ficam parados sem gastar verba.
  - [`Client.SubmitAdAccountAsyncBatchRequests`](methods/client.md#clientsubmitadaccountasyncbatchrequests): Despacha em segundo plano uma fila de operações agrupadas na conta de anúncios da loja. Essa ação não tem reversão automática e o efeito sobre o dinheiro depende das chamadas dentro da fila: ativar campanhas ou subir orçamentos afeta o gasto de verba, enquanto consultas, pausas ou ajustes de cadastro não geram cobrança.
  - [`Client.SubmitBusinessAdReviewRequests`](methods/client.md#clientsubmitbusinessadreviewrequests): Protocola um pedido formal de reavaliação para contas de anúncios vinculadas ao negócio que foram bloqueadas ou suspensas pela Meta. O envio do recurso apenas solicita a análise da equipe de revisão e não gasta verba nem reativa anúncios por conta própria.
  - [`Client.SubmitBusinessAudienceNetworkReport`](methods/client.md#clientsubmitbusinessaudiencenetworkreport): Solicita a montagem de um relatório de desempenho e receita da rede de parceiros ligada ao Gerenciador de Negócios da empresa. A chamada apenas gera dados analíticos para consulta posterior e não consome verba publicitária.
  - [`Client.SubmitBusinessBMReviewRequests`](methods/client.md#clientsubmitbusinessbmreviewrequests): Abre um pedido de revisão junto à Meta para reavaliar restrições aplicadas a um ou mais Gerenciadores de Negócios. Trata-se de uma solicitação administrativa que não altera campanhas nem gasta verba.
  - [`Client.SubmitCatalogItemBatch`](methods/client.md#clientsubmitcatalogitembatch): Envia em lote alterações de preço, estoque, cadastro ou exclusão de produtos diretamente para o catálogo usado nos anúncios da loja. Atualizar o catálogo mantém as vitrines certas e não gera gasto de verba por si só, embora os itens novos passem a aparecer nos anúncios dinâmicos já ativos.
  - [`Client.SubscribeAdAccountSubscribedApps`](methods/client.md#clientsubscribeadaccountsubscribedapps): Inscreve um aplicativo na conta de anúncios para que ele receba avisos automáticos da Meta sobre eventos ligados à conta. Essa inscrição serve apenas para integração técnica e não consome verba nem mexe nas campanhas.
  - [`Client.TranslateAdAccountValueRules`](methods/client.md#clienttranslateadaccountvaluerules): Converte uma regra de valor informada pela loja para o formato estruturado que a Meta aceita na conta de anúncios. A operação apenas traduz a regra sem ativar campanhas e sem gastar verba.
  - [`Client.UnshareCustomAudienceAdAccounts`](methods/client.md#clientunsharecustomaudienceadaccounts): Encerra definitivamente o compartilhamento de um público personalizado com as contas de anúncios indicadas, impedindo que elas continuem usando aquela lista. Essa remoção não pode ser desfeita automaticamente e não gera gasto de verba.
  - [`Client.UpdateAdAccount`](methods/client.md#clientupdateadaccount): Altera configurações da conta de anúncios da loja, como nome, notificações, fuso horário, atribuição e limite máximo de gasto. Mudar o nome ou desligar avisos não gasta verba; porém, aumentar o limite de gasto, zerar o total já gasto para liberar nova verba ou remover o teto da conta afeta diretamente o gasto porque permite que as campanhas continuem consumindo orçamento.
  - [`Client.UpdateAdAccountBrandSafetyFilters`](methods/client.md#clientupdateadaccountbrandsafetyfilters): Define os níveis de filtro de segurança de marca aplicados aos anúncios da conta para evitar que a loja apareça ao lado de conteúdos inadequados. O ajuste altera apenas onde os anúncios podem ser exibidos e não gasta verba adicional.
  - [`Client.UpdateAdAccountControls`](methods/client.md#clientupdateadaccountcontrols): Atualiza as regras gerais de público e as exclusões de posicionamento válidas para toda a conta de anúncios, como idade mínima e regiões bloqueadas. Trata-se de um ajuste de restrição global que não gasta verba extra, embora possa limitar o alcance das campanhas ativas.
  - [`Client.UpdateAdAccountTracking`](methods/client.md#clientupdateadaccounttracking): Acrescenta especificações de rastreamento de eventos no nível da conta de anúncios para melhorar a leitura de conversões. Essa configuração apenas registra o acompanhamento das ações dos clientes e não consome verba.
  - [`Client.UpdateAdCreative`](methods/client.md#clientupdateadcreative): Renomeia ou altera o estado de um criativo guardado na biblioteca da conta de anúncios. Editar o nome ou o estado do criativo na biblioteca não gasta verba nem ativa campanhas.
  - [`Client.UpdateAdSetTargeting`](methods/client.md#clientupdateadsettargeting): Substitui integralmente a segmentação de público de um conjunto de anúncios já criado, redefinindo idade, cidades, interesses ou públicos personalizados. Se o conjunto estiver em modo pausado, a troca não gasta verba; já se estiver em estado ativo, o orçamento passa a ser gasto exibindo os anúncios para o novo público imediatamente após a aprovação.
  - [`Client.UpdateAdStudy`](methods/client.md#clientupdateadstudy): Atualiza nome, datas, células de teste, objetivos ou lista de pessoas autorizadas a acompanhar um estudo comparativo de anúncios. O ajuste organiza a medição do experimento e não gera cobrança extra além do orçamento já definido nas campanhas participantes.
  - [`Client.UpdateAdVideo`](methods/client.md#clientupdateadvideo): Edita título, descrição, miniatura preferida, privacidade, publicação ou agendamento de um vídeo guardado na biblioteca de anúncios da loja. Essas mudanças ajustam a apresentação do vídeo e não consomem verba publicitária.
  - [`Client.UpdateBusiness`](methods/client.md#clientupdatebusiness): Modifica dados cadastrais do Gerenciador de Negócios da empresa, como nome de exibição, ramo de atividade, fuso horário, Página principal e regra de verificação em duas etapas. É uma manutenção administrativa que não gasta verba nem interfere na veiculação dos anúncios.
  - [`Client.UpdateBusinessCPASBusinessSetupConfig`](methods/client.md#clientupdatebusinesscpasbusinesssetupconfig): Atualiza a configuração de anúncios colaborativos no Gerenciador de Negócios, vinculando contas participantes e registrando o aceite definitivo dos termos da parceria. O aceite dos termos não pode ser desfeito e o ajuste cadastral não gasta verba por si só.
  - [`Client.UpdateBusinessManagedPartnerBusinessSetup`](methods/client.md#clientupdatebusinessmanagedpartnerbusinesssetup): Atualiza a Página ativa, a conta de anúncios selecionada e os contatos comerciais usados em uma configuração de parceiro gerenciado no Gerenciador de Negócios. A operação organiza os ativos da parceria e não consome verba publicitária.
  - [`Client.UpdateBusinessPartnerPremiumOptions`](methods/client.md#clientupdatebusinesspartnerpremiumoptions): Configura opções avançadas de compartilhamento de dados entre o negócio varejista e um parceiro, controlando análises de cesta de compras, remarketing estendido e regras de público. O ajuste define o compartilhamento de dados entre as empresas e não gasta verba diretamente.
  - [`Client.UpdateBusinessUser`](methods/client.md#clientupdatebusinessuser): Atualiza o cargo, o nome, o e-mail, o papel ou as permissões de uma pessoa cadastrada no Gerenciador de Negócios da loja. A mudança controla apenas o acesso interno da equipe e não consome verba.
  - [`Client.UpdateCampaign`](methods/client.md#clientupdatecampaign): Edita nome, estado, orçamento diário, orçamento total, estratégia de lance, categorias especiais ou limite de gasto de uma campanha da loja. Colocar a campanha em estado ativo, aumentar o orçamento ou elevar o limite de gasto afeta diretamente o gasto de verba; já pausar a campanha, renomear ou ajustar categorias sem ativá-la não gasta verba.
  - [`Client.UpdateCustomAudience`](methods/client.md#clientupdatecustomaudience): Altera nome, descrição, período de retenção, domínios permitidos ou regras de inclusão e exclusão de um público personalizado da loja. Editar a definição do público não gasta verba por conta própria, embora conjuntos de anúncios já ativos que usam esse público passem a entregar para a lista atualizada.
  - [`Client.UpdateCustomConversion`](methods/client.md#clientupdatecustomconversion): Atualiza o nome, a descrição ou o valor monetário padrão de uma conversão personalizada cadastrada para medir resultados da loja. Esse ajuste afeta somente a forma como as conversões são rotuladas e contabilizadas nos relatórios, sem gastar verba.
  - [`Client.UpdateLeadForm`](methods/client.md#clientupdateleadform): Altera a situação de um formulário de cadastro de clientes na Meta, permitindo ativar, arquivar, manter em rascunho ou excluir o formulário. Como a exclusão não pode ser desfeita, vale revisar antes de confirmar; a mudança ajusta apenas o formulário e não gasta verba sozinha.
  - [`Client.UpdatePixel`](methods/client.md#clientupdatepixel): Atualiza as configurações do código de rastreamento de eventos da loja, incluindo nome, uso de cookies primários, correspondência automática de dados e empresas ligadas a eventos de servidor. Esse ajuste refina a medição de visitas e compras no site sem consumir verba publicitária.
  - [`Client.UpdatePixelAHPConfigs`](methods/client.md#clientupdatepixelahpconfigs): Liga ou desliga a configuração automática de links diretos para aplicativo associada ao código de rastreamento da loja. Trata-se de um ajuste técnico de redirecionamento e medição que não gera gasto de mídia.
  - [`Client.UploadAdImage`](methods/client.md#clientuploadadimage): Envia uma foto ou arte nova para a biblioteca de imagens da conta de anúncios, deixando o arquivo pronto para ser escolhido na montagem de criativos. Subir a imagem apenas guarda a peça na biblioteca e não gasta verba sozinho.
  - [`Client.UploadAdVideoCaptions`](methods/client.md#clientuploadadvideocaptions): Envia um arquivo de legendas para um vídeo publicitário da conta, define o idioma padrão ou apaga legendas antigas que não serão mais usadas. A exclusão de legendas não pode ser desfeita, mas esta ação altera somente o vídeo na biblioteca e não gasta verba.
  - [`Client.UploadAdVideoThumbnails`](methods/client.md#clientuploadadvideothumbnails): Envia uma imagem de capa personalizada para um vídeo da Página e permite escolhê-la como miniatura principal exibida antes do aperto no botão de reproduzir. Trocar ou subir a capa melhora a apresentação do vídeo na biblioteca e não consome verba.
  - [`Client.UploadBusinessImages`](methods/client.md#clientuploadbusinessimages): Armazena uma imagem dentro de uma pasta criativa do Gerenciador de Negócios, aceitando arquivo ou conteúdo codificado e validação opcional de posicionamentos. O envio serve para organizar o acervo visual da empresa e não gasta verba sozinho.
  - [`Client.UploadBusinessVideos`](methods/client.md#clientuploadbusinessvideos): Envia um vídeo novo para uma pasta criativa do Gerenciador de Negócios, seja por arquivo, endereço público ou transferência em partes, podendo também substituir um vídeo existente. Guardar o vídeo no acervo empresarial não cria campanha nem gasta verba.
  - [`Client.UploadCustomAudienceUsers`](methods/client.md#clientuploadcustomaudienceusers): Adiciona lotes de contatos a um público personalizado já criado na conta de anúncios, respeitando a exigência de autorização explícita e base legal válida pela lei de proteção de dados. Atualizar a lista apenas alimenta o público na Meta e não gasta verba sozinho.
  - [`Client.UpsertCatalogProduct`](methods/client.md#clientupsertcatalogproduct): Cadastra um produto novo no catálogo comercial da loja na Meta ou atualiza preço, foto, estoque e descrição quando o código do item já existe. Manter o catálogo atualizado prepara as vitrines e anúncios dinâmicos sem gastar verba sozinho.
  - [`Client.ValidateAdAccountTargeting`](methods/client.md#clientvalidateadaccounttargeting): Confere junto à Meta se os interesses, comportamentos ou identificadores de segmentação escolhidos continuam válidos para a conta de anúncios antes de salvar um conjunto. Por ser uma consulta de verificação, não altera campanhas nem gasta verba.
  - [`Client.Version`](methods/client.md#clientversion): Devolve a versão do toolkit do Meta Ads atualmente fixada nesta instância do cliente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do Meta Ads no Composio enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do Meta Ads.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada (DefaultVersion) do toolkit do Meta Ads usada nas execuções do Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`CurrencyOffset`](#currencyoffset): Retorna o fator decimal da moeda na Marketing API da Meta: 1 para moedas sem casas decimais (como JPY e CLP) e 100 para moedas com centavos (como BRL e USD).
  - [`HashSHA256`](#hashsha256): Calcula o hash SHA-256 em 64 caracteres hexadecimais minúsculos de um texto UTF-8 já normalizado para públicos personalizados da Meta.
  - [`NewClient`](#newclient): Constrói um cliente tipado do Meta Ads reutilizando um cliente base *composio.Client já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente base do Composio e o cliente do Meta Ads lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_METAADS_* do ambiente.
  - [`NewMoney`](#newmoney): Valida a moeda e o valor inteiro positivo em unidades menores para construir um Money seguro contra erros de arredondamento.
  - [`NormalizeEmail`](#normalizeemail): Normaliza um endereço de e-mail segundo as regras de público personalizado da Meta, removendo espaços nas pontas e convertendo para minúsculas UTF-8.
  - [`NormalizeName`](#normalizename): Normaliza primeiro nome ou sobrenome conforme as regras UTF-8 de público personalizado da Meta, mantendo letras acentuadas em minúsculas e removendo espaços, pontuação e dígitos.
  - [`NormalizePhone`](#normalizephone): Normaliza um telefone internacional segundo as regras de público personalizado da Meta, exigindo código do país iniciado com '+' e devolvendo apenas os dígitos E.164.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do Meta Ads no Composio enviado em todas as chamadas do cliente.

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
c, err := metaads.NewClientFromEnv(metaads.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do Meta Ads.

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
c, err := metaads.NewClientFromEnv(metaads.WithUserID("anunciante_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada (DefaultVersion) do toolkit do Meta Ads usada nas execuções do Composio.

**Quando usar:** Para fixar ou validar uma revisão diferente do toolkit do Meta Ads sem alterar o padrão do pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Texto não vazio com a versão do toolkit do Meta Ads. |

**Retorno:** `Option`. Option que substitui a versão do toolkit no cliente.

**Exemplo:**

```go
c, err := metaads.NewClientFromEnv(metaads.WithVersion("20261230_00"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### CurrencyOffset

Retorna o fator decimal da moeda na Marketing API da Meta: 1 para moedas sem casas decimais (como JPY e CLP) e 100 para moedas com centavos (como BRL e USD).

**Quando usar:** Para validar se uma moeda é aceita pela Meta ou converter valores inteiros exibidos ao usuário sem assumir 100 por padrão.

```go
func CurrencyOffset(code string) (int64, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `code` | `string` | Sim | Código ISO-4217 de 3 letras da moeda, aceitando maiúsculas, minúsculas ou espaços nas pontas. |

**Retorno:** `(int64, error)`. Fator inteiro (1 ou 100) ou ErrUnknownCurrency para códigos fora da tabela da Meta.

**Erros para tratar:**

- `ErrUnknownCurrency`: O código de moeda não está na tabela oficial de moedas suportadas pela Meta.
- `ErrProviderAPI`: A Marketing API da Meta recusou a chamada (por exemplo, token vencido, falta de permissão na conta de anúncios ou violação de política). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes de chamar a Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, ativações, ajustes de orçamento ou exclusões, confira o Gerenciador de Anúncios antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique no Gerenciador de Anúncios se a alteração já foi gravada antes de tentar novamente.

**Exemplo:**

```go
offset, err := metaads.CurrencyOffset("BRL")
if err != nil {
	return err
}
fmt.Println(offset)
```

### HashSHA256

Calcula o hash SHA-256 em 64 caracteres hexadecimais minúsculos de um texto UTF-8 já normalizado para públicos personalizados da Meta.

**Quando usar:** Quando você precisa gerar hashes de e-mail, telefone ou nome manualmente seguindo o mesmo formato usado por CreateCustomerAudience.

```go
func HashSHA256(normalized string) string
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `normalized` | `string` | Sim | Texto UTF-8 previamente normalizado; texto vazio devolve string vazia. |

**Retorno:** `string`. Digest hexadecimal minúsculo de 64 caracteres, ou string vazia se a entrada for vazia.

**Exemplo:**

```go
email := metaads.NormalizeEmail("Maria@example.com")
hash := metaads.HashSHA256(email)
fmt.Println(hash)
```

### NewClient

Constrói um cliente tipado do Meta Ads reutilizando um cliente base *composio.Client já inicializado.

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

- `ErrProviderAPI`: A Marketing API da Meta recusou a chamada (por exemplo, token vencido, falta de permissão na conta de anúncios ou violação de política). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes de chamar a Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, ativações, ajustes de orçamento ou exclusões, confira o Gerenciador de Anúncios antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique no Gerenciador de Anúncios se a alteração já foi gravada antes de tentar novamente.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := metaads.NewClient(
	base,
	metaads.WithConnectedAccountID("ca_exemplo_01"),
	metaads.WithUserID("anunciante_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa o cliente base do Composio e o cliente do Meta Ads lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_METAADS_* do ambiente.

**Quando usar:** Na inicialização rápida de servidores, workers e CLIs que recebem credenciais e conta conectada por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais que sobrescrevem os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para Client configurado, ou erro caso faltem credenciais obrigatórias ou alguma opção falhe.

**Erros para tratar:**

- `ErrProviderAPI`: A Marketing API da Meta recusou a chamada (por exemplo, token vencido, falta de permissão na conta de anúncios ou violação de política). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes de chamar a Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, ativações, ajustes de orçamento ou exclusões, confira o Gerenciador de Anúncios antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique no Gerenciador de Anúncios se a alteração já foi gravada antes de tentar novamente.

**Exemplo:**

```go
c, err := metaads.NewClientFromEnv(metaads.WithVersion(metaads.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewMoney

Valida a moeda e o valor inteiro positivo em unidades menores para construir um Money seguro contra erros de arredondamento.

**Quando usar:** Sempre que você montar orçamentos diários, orçamentos vitalícios, lances ou limites de gasto antes de chamar CreatePausedCampaign ou AdjustBudget.

```go
func NewMoney(minorUnits int64, currency string) (Money, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `minorUnits` | `int64` | Sim | Valor inteiro positivo na menor unidade da moeda, entre 1 e MaxSafeMoneyUnits. |
| `currency` | `string` | Sim | Código ISO-4217 da moeda suportada pela Meta (como "BRL", "USD" ou "JPY"). |

**Retorno:** `(Money, error)`. Valor Money normalizado com moeda em maiúsculas, ou erro de moeda desconhecida ou valor inválido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MinorUnits` | `int64` | Valor inteiro positivo na menor unidade da moeda (por exemplo, 5000 para BRL 50.00 ou 2000 para JPY 2000). |
| `Currency` | `string` | Código ISO-4217 de 3 letras da moeda aceita pela Meta (como "BRL", "USD" ou "JPY"). |

**Erros para tratar:**

- `ErrUnknownCurrency`: O código de moeda não existe na tabela da Marketing API da Meta.
- `ErrInvalidMoney`: minorUnits é menor ou igual a zero ou ultrapassa MaxSafeMoneyUnits.
- `ErrProviderAPI`: A Marketing API da Meta recusou a chamada (por exemplo, token vencido, falta de permissão na conta de anúncios ou violação de política). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes de chamar a Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, ativações, ajustes de orçamento ou exclusões, confira o Gerenciador de Anúncios antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique no Gerenciador de Anúncios se a alteração já foi gravada antes de tentar novamente.

**Exemplo:**

```go
verba, err := metaads.NewMoney(5000, "BRL")
if err != nil {
	return err
}
fmt.Println(verba.String())
```

### NormalizeEmail

Normaliza um endereço de e-mail segundo as regras de público personalizado da Meta, removendo espaços nas pontas e convertendo para minúsculas UTF-8.

**Quando usar:** Antes de aplicar HashSHA256 em e-mails de clientes enviados fora de CreateCustomerAudience.

```go
func NormalizeEmail(email string) string
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `email` | `string` | Sim | Endereço de e-mail original, preservando pontos e subendereçamento com '+'. |

**Retorno:** `string`. E-mail aparado em letras minúsculas UTF-8.

**Exemplo:**

```go
norm := metaads.NormalizeEmail("  Contato+VIP@example.com ")
fmt.Println(norm)
```

### NormalizeName

Normaliza primeiro nome ou sobrenome conforme as regras UTF-8 de público personalizado da Meta, mantendo letras acentuadas em minúsculas e removendo espaços, pontuação e dígitos.

**Quando usar:** Antes de aplicar HashSHA256 em nomes de clientes enviados para públicos personalizados.

```go
func NormalizeName(name string) string
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome ou sobrenome original do contato. |

**Retorno:** `string`. Texto em minúsculas contendo apenas letras Unicode.

**Exemplo:**

```go
norm := metaads.NormalizeName("  João-Pedro 2 ")
fmt.Println(norm)
```

### NormalizePhone

Normaliza um telefone internacional segundo as regras de público personalizado da Meta, exigindo código do país iniciado com '+' e devolvendo apenas os dígitos E.164.

**Quando usar:** Para validar e limpar telefones antes de aplicar HashSHA256, sem adivinhar DDI quando o contato não inclui '+'.

```go
func NormalizePhone(phone string) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `phone` | `string` | Sim | Telefone com '+' obrigatório no início e entre 8 e 15 dígitos (como "+1 202-555-0142"). |

**Retorno:** `(string, error)`. Sequência somente de dígitos E.164 (sem o '+'), ou ErrInvalidPhone.

**Erros para tratar:**

- `ErrInvalidPhone`: O número não começa com '+', contém caractere inválido ou não tem entre 8 e 15 dígitos.
- `ErrProviderAPI`: A Marketing API da Meta recusou a chamada (por exemplo, token vencido, falta de permissão na conta de anúncios ou violação de política). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes de chamar a Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, ativações, ajustes de orçamento ou exclusões, confira o Gerenciador de Anúncios antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique no Gerenciador de Anúncios se a alteração já foi gravada antes de tentar novamente.

**Exemplo:**

```go
digitos, err := metaads.NormalizePhone("+1 (202) 555-0142")
if err != nil {
	return err
}
fmt.Println(digitos)
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261230_00"` | Versão fixada do toolkit do Meta Ads no Composio ("20261230_00") usada por NewClient quando WithVersion não é informada. |
| `MaxSafeMoneyUnits` | `-` | Maior inteiro (2^53 = 9007199254740992) conversível para número JSON sem perda de precisão. Valores acima desse teto são recusados com ErrInvalidMoney. |
| `MetaCurrenciesDocURL` | `"https://developers.facebook.com/docs/marketing-api/currencies"` | Endereço da documentação oficial da Marketing API da Meta sobre moedas suportadas e seus deslocamentos decimais (1 ou 100). |
| `SlugAcceptAdAccountCustomAudienceTerms` | `"METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS"` | Identificador da ferramenta METAADS_ACCEPT_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS no Composio para registrar o aceite legal dos termos de público personalizado na conta de anúncios. |
| `SlugAcceptBusinessPixelTOS` | `"METAADS_ACCEPT_BUSINESS_PIXEL_TOS"` | Slug da ferramenta METAADS_ACCEPT_BUSINESS_PIXEL_TOS usado para formalizar o aceite dos termos do código de rastreamento no Gerenciador de Negócios. |
| `SlugAddBusinessPhoneNumbers` | `"METAADS_ADD_BUSINESS_PHONE_NUMBERS"` | Constante da ferramenta METAADS_ADD_BUSINESS_PHONE_NUMBERS que cadastra um número de telefone comercial no portfólio empresarial da Meta. |
| `SlugApplyAdAccountRecommendations` | `"METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS"` | Identificador da ferramenta METAADS_APPLY_AD_ACCOUNT_RECOMMENDATIONS voltado a aplicar uma recomendação automática da Meta na conta de anúncios. |
| `SlugAssignAdAccountAgencies` | `"METAADS_ASSIGN_AD_ACCOUNT_AGENCIES"` | Slug da ferramenta METAADS_ASSIGN_AD_ACCOUNT_AGENCIES que libera permissões da conta de anúncios para uma agência parceira. |
| `SlugAssignAdAccountAssignedUsers` | `"METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS"` | Constante da ferramenta METAADS_ASSIGN_AD_ACCOUNT_ASSIGNED_USERS utilizada para atribuir tarefas da conta de anúncios a uma pessoa da equipe ou usuário de sistema. |
| `SlugAssignAdObjectLabels` | `"METAADS_ASSIGN_AD_OBJECT_LABELS"` | Identificador da ferramenta METAADS_ASSIGN_AD_OBJECT_LABELS responsável por vincular etiquetas organizacionais a campanhas, conjuntos de anúncios, anúncios ou criativos. |
| `SlugAssignAdVideoCollaborators` | `"METAADS_ASSIGN_AD_VIDEO_COLLABORATORS"` | Slug da ferramenta METAADS_ASSIGN_AD_VIDEO_COLLABORATORS para convidar outra Página do Facebook como colaboradora de um vídeo publicitário. |
| `SlugAssignPixelAgencies` | `"METAADS_ASSIGN_PIXEL_AGENCIES"` | Constante da ferramenta METAADS_ASSIGN_PIXEL_AGENCIES usada para compartilhar o código de rastreamento da conta com uma agência no Gerenciador de Negócios. |
| `SlugAssignPixelAssignedUsers` | `"METAADS_ASSIGN_PIXEL_ASSIGNED_USERS"` | Identificador da ferramenta METAADS_ASSIGN_PIXEL_ASSIGNED_USERS que concede permissões de análise, edição ou envio de eventos do rastreador a um usuário. |
| `SlugAssociateBusinessClientApps` | `"METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS"` | Slug da ferramenta METAADS_ASSOCIATE_BUSINESS_CLIENT_APPS voltado a associar um aplicativo de cliente ao Gerenciador de Negócios. |
| `SlugBrowseAdAccountTargetingOptions` | `"METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS"` | Constante da ferramenta METAADS_BROWSE_AD_ACCOUNT_TARGETING_OPTIONS para navegar pelas categorias de segmentação disponíveis na conta de anúncios. |
| `SlugClaimBusinessCustomConversions` | `"METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS"` | Identificador da ferramenta METAADS_CLAIM_BUSINESS_CUSTOM_CONVERSIONS que transfere a titularidade de uma conversão personalizada para o Gerenciador de Negócios. |
| `SlugClaimBusinessOwnedAdAccounts` | `"METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS"` | Slug da ferramenta METAADS_CLAIM_BUSINESS_OWNED_AD_ACCOUNTS usado para reivindicar a posse de uma conta de anúncios para o negócio. |
| `SlugClaimBusinessOwnedApps` | `"METAADS_CLAIM_BUSINESS_OWNED_APPS"` | Constante da ferramenta METAADS_CLAIM_BUSINESS_OWNED_APPS responsável por reivindicar a titularidade de um aplicativo da Meta para o portfólio empresarial. |
| `SlugClaimBusinessOwnedPages` | `"METAADS_CLAIM_BUSINESS_OWNED_PAGES"` | Identificador da ferramenta METAADS_CLAIM_BUSINESS_OWNED_PAGES para assumir a propriedade oficial de uma Página do Facebook no Gerenciador de Negócios. |
| `SlugCopyAdObject` | `"METAADS_COPY_AD_OBJECT"` | Slug da ferramenta METAADS_COPY_AD_OBJECT utilizado para duplicar uma campanha, um conjunto de anúncios ou um anúncio já existente. |
| `SlugCreateAd` | `"METAADS_CREATE_AD"` | Constante da ferramenta METAADS_CREATE_AD para cadastrar um novo anúncio ligando um criativo a um conjunto de anúncios. |
| `SlugCreateAdAccountAdPlacePageSets` | `"METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS"` | Identificador da ferramenta METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS que agrupa Páginas de lojas físicas em um conjunto de locais para anúncios regionais. |
| `SlugCreateAdAccountAdPlacePageSetsAsync` | `"METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC"` | Slug da ferramenta METAADS_CREATE_AD_ACCOUNT_AD_PLACE_PAGE_SETS_ASYNC voltado à criação assíncrona de conjuntos de Páginas de unidades físicas. |
| `SlugCreateAdAccountAsyncCreatives` | `"METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES"` | Constante da ferramenta METAADS_CREATE_AD_ACCOUNT_ASYNC_CREATIVES usada para disparar a montagem assíncrona de um criativo na biblioteca da conta. |
| `SlugCreateAdAccountBlockListDrafts` | `"METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS"` | Identificador da ferramenta METAADS_CREATE_AD_ACCOUNT_BLOCK_LIST_DRAFTS que salva um rascunho de lista de bloqueio com endereços de veículos indesejados. |
| `SlugCreateAdAccountLabels` | `"METAADS_CREATE_AD_ACCOUNT_LABELS"` | Slug da ferramenta METAADS_CREATE_AD_ACCOUNT_LABELS para criar novas etiquetas de organização dentro da conta de anúncios. |
| `SlugCreateAdAccountMessageCampaign` | `"METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN"` | Constante da ferramenta METAADS_CREATE_AD_ACCOUNT_MESSAGE_CAMPAIGN que configura uma campanha de mensagens de marketing vinculada a uma Página. |
| `SlugCreateAdAccountMessages` | `"METAADS_CREATE_AD_ACCOUNT_MESSAGES"` | Identificador da ferramenta METAADS_CREATE_AD_ACCOUNT_MESSAGES responsável por enviar mensagens promocionais pelo Messenger dentro de uma campanha de mensagens. |
| `SlugCreateAdAccountPixels` | `"METAADS_CREATE_AD_ACCOUNT_PIXELS"` | Identificador no Composio ("METAADS_CREATE_AD_ACCOUNT_PIXELS") que cria um novo pixel da Meta dentro da conta de anúncios. |
| `SlugCreateAdAccountPlayables` | `"METAADS_CREATE_AD_ACCOUNT_PLAYABLES"` | Slug da ferramenta no Composio ("METAADS_CREATE_AD_ACCOUNT_PLAYABLES") voltado ao envio de anúncios jogáveis em HTML ou pacote ZIP para a conta de anúncios. |
| `SlugCreateAdAccountProductAudiences` | `"METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES"` | Código no Composio ("METAADS_CREATE_AD_ACCOUNT_PRODUCT_AUDIENCES") usado para montar um público de produtos a partir de um conjunto de itens do catálogo. |
| `SlugCreateAdAccountPublisherBlockLists` | `"METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS"` | Constante do toolkit no Composio ("METAADS_CREATE_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS") para criar uma lista de bloqueio de sites e aplicativos na conta de anúncios. |
| `SlugCreateAdAccountReachFrequencyPredictions` | `"METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS"` | Identificador de ferramenta no Composio ("METAADS_CREATE_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS") responsável por simular ou reservar entregas de alcance e frequência. |
| `SlugCreateAdAccountRules` | `"METAADS_CREATE_AD_ACCOUNT_RULES"` | Slug no Composio ("METAADS_CREATE_AD_ACCOUNT_RULES") destinado a cadastrar uma regra automatizada de acompanhamento e ação na conta de anúncios. |
| `SlugCreateAdAccountValueRuleSet` | `"METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET"` | Constante no Composio ("METAADS_CREATE_AD_ACCOUNT_VALUE_RULE_SET") que cria um conjunto de regras de valor para ajustar lances conforme o perfil do público. |
| `SlugCreateAdCreative` | `"METAADS_CREATE_AD_CREATIVE"` | Código da ferramenta no Composio ("METAADS_CREATE_AD_CREATIVE") empregado na criação de um criativo com arte, texto e destino para uso em anúncios. |
| `SlugCreateAdObjectBudgetSchedule` | `"METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE"` | Identificador no Composio ("METAADS_CREATE_AD_OBJECT_BUDGET_SCHEDULE") para agendar aumentos temporários de verba em campanha ou conjunto de anúncios. |
| `SlugCreateAdSet` | `"METAADS_CREATE_AD_SET"` | Slug do Composio ("METAADS_CREATE_AD_SET") que cria um conjunto de anúncios com público, orçamento, programação e objetivo de otimização. |
| `SlugCreateAdStudy` | `"METAADS_CREATE_AD_STUDY"` | Constante da ferramenta no Composio ("METAADS_CREATE_AD_STUDY") usada para configurar um estudo experimental comparando grupos de campanhas ou anúncios. |
| `SlugCreateAdVideo` | `"METAADS_CREATE_AD_VIDEO"` | Código no Composio ("METAADS_CREATE_AD_VIDEO") para enviar um arquivo de vídeo ou importar um vídeo por endereço público para a biblioteca da conta de anúncios. |
| `SlugCreateAdVideoComments` | `"METAADS_CREATE_AD_VIDEO_COMMENTS"` | Identificador no Composio ("METAADS_CREATE_AD_VIDEO_COMMENTS") que publica um comentário ou resposta em um vídeo de anúncio da Página. |
| `SlugCreateAdVideoPolls` | `"METAADS_CREATE_AD_VIDEO_POLLS"` | Slug da ferramenta no Composio ("METAADS_CREATE_AD_VIDEO_POLLS") voltado à criação de enquetes interativas exibidas sobre um vídeo de anúncio. |
| `SlugCreateBusinessAdAccount` | `"METAADS_CREATE_BUSINESS_AD_ACCOUNT"` | Constante no Composio ("METAADS_CREATE_BUSINESS_AD_ACCOUNT") para abrir uma nova conta de anúncios vinculada ao Gerenciador de Negócios. |
| `SlugCreateBusinessAdsDataset` | `"METAADS_CREATE_BUSINESS_ADS_DATASET"` | Código do toolkit no Composio ("METAADS_CREATE_BUSINESS_ADS_DATASET") que cria um conjunto de dados para centralizar eventos do site, do aplicativo ou do CRM no Gerenciador de Negócios. |
| `SlugCreateBusinessAudienceNetworkApplication` | `"METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION"` | Identificador no Composio ("METAADS_CREATE_BUSINESS_AUDIENCE_NETWORK_APPLICATION") usado para registrar um aplicativo na rede de parceiros de monetização do negócio. |
| `SlugCreateBusinessBlockListDrafts` | `"METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS"` | Slug no Composio ("METAADS_CREATE_BUSINESS_BLOCK_LIST_DRAFTS") que envia um arquivo de endereços para montar um rascunho de lista de bloqueio no Gerenciador de Negócios. |
| `SlugCreateBusinessCreativeFolders` | `"METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS"` | Constante da ferramenta no Composio ("METAADS_CREATE_BUSINESS_CREATIVE_FOLDERS") para criar pastas de organização na biblioteca de criativos do negócio. |
| `SlugCreateBusinessEventSourceGroups` | `"METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS"` | Código no Composio ("METAADS_CREATE_BUSINESS_EVENT_SOURCE_GROUPS") voltado a agrupar pixels da Meta e outras fontes de eventos no Gerenciador de Negócios. |
| `SlugCreateBusinessManagedBusinesses` | `"METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES"` | Identificador no Composio ("METAADS_CREATE_BUSINESS_MANAGED_BUSINESSES") usado por negócios agregadores para cadastrar uma empresa cliente gerenciada. |
| `SlugCreateBusinessManagedPartnerBusinesses` | `"METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES"` | Slug do Composio ("METAADS_CREATE_BUSINESS_MANAGED_PARTNER_BUSINESSES") para criar um negócio parceiro gerenciado com catálogo, país de atuação e site externo. |
| `SlugCreateBusinessOwnedBusinesses` | `"METAADS_CREATE_BUSINESS_OWNED_BUSINESSES"` | Constante no Composio ("METAADS_CREATE_BUSINESS_OWNED_BUSINESSES") que cria uma empresa filha pertencente ao Gerenciador de Negócios principal. |
| `SlugCreateBusinessOwnedProductCatalogs` | `"METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS"` | Código da ferramenta no Composio ("METAADS_CREATE_BUSINESS_OWNED_PRODUCT_CATALOGS") para criar um catálogo de produtos próprio do negócio. |
| `SlugCreateBusinessPixels` | `"METAADS_CREATE_BUSINESS_PIXELS"` | Identificador no Composio ("METAADS_CREATE_BUSINESS_PIXELS") que cria um novo pixel da Meta diretamente no Gerenciador de Negócios. |
| `SlugCreateBusinessSystemUser` | `"METAADS_CREATE_BUSINESS_SYSTEM_USER"` | Constante de slug no Composio ("METAADS_CREATE_BUSINESS_SYSTEM_USER") para registrar um usuário do sistema dentro do Gerenciador de Negócios. |
| `SlugCreateBusinessUser` | `"METAADS_CREATE_BUSINESS_USER"` | Identificador da ferramenta no Composio ("METAADS_CREATE_BUSINESS_USER") usado para convidar uma pessoa por email para atuar no Gerenciador de Negócios. |
| `SlugCreateCampaign` | `"METAADS_CREATE_CAMPAIGN"` | Slug do toolkit no Composio ("METAADS_CREATE_CAMPAIGN") responsável por criar uma nova campanha dentro de uma conta de anúncios. |
| `SlugCreateCatalogProductSet` | `"METAADS_CREATE_CATALOG_PRODUCT_SET"` | Código no Composio ("METAADS_CREATE_CATALOG_PRODUCT_SET") que cria um grupo filtrado de produtos dentro de um catálogo da Meta. |
| `SlugCreateCustomAudience` | `"METAADS_CREATE_CUSTOM_AUDIENCE"` | Nome da ferramenta no Composio ("METAADS_CREATE_CUSTOM_AUDIENCE") voltado à criação de um público personalizado na conta de anúncios. |
| `SlugCreateCustomConversion` | `"METAADS_CREATE_CUSTOM_CONVERSION"` | Constante do Composio ("METAADS_CREATE_CUSTOM_CONVERSION") empregada para cadastrar uma conversão personalizada vinculada a eventos do site ou loja. |
| `SlugCreateLeadForm` | `"METAADS_CREATE_LEAD_FORM"` | Identificador no Composio ("METAADS_CREATE_LEAD_FORM") que cria um formulário instantâneo de captação de contatos na Página do Facebook. |
| `SlugCreateTestLead` | `"METAADS_CREATE_TEST_LEAD"` | Slug da ferramenta no Composio ("METAADS_CREATE_TEST_LEAD") destinado a gerar um preenchimento fictício de teste em um formulário de cadastros. |
| `SlugCreateUserBusinesses` | `"METAADS_CREATE_USER_BUSINESSES"` | Código da ação no Composio ("METAADS_CREATE_USER_BUSINESSES") para abrir um novo portfólio empresarial vinculado ao usuário conectado. |
| `SlugCreateUserPage` | `"METAADS_CREATE_USER_PAGE"` | Constante no Composio ("METAADS_CREATE_USER_PAGE") usada para criar uma nova Página comercial do Facebook associada ao usuário. |
| `SlugDeleteAdAccountCampaigns` | `"METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS"` | Identificador da ferramenta no Composio ("METAADS_DELETE_AD_ACCOUNT_CAMPAIGNS") para excluir campanhas em lote de uma conta de anúncios. |
| `SlugDeleteAdAccountVideos` | `"METAADS_DELETE_AD_ACCOUNT_VIDEOS"` | Slug no Composio ("METAADS_DELETE_AD_ACCOUNT_VIDEOS") que remove definitivamente um vídeo armazenado na biblioteca da conta de anúncios. |
| `SlugDeleteAdImage` | `"METAADS_DELETE_AD_IMAGE"` | Código do toolkit no Composio ("METAADS_DELETE_AD_IMAGE") responsável por apagar uma imagem da biblioteca de mídia da conta de anúncios. |
| `SlugDeleteAdObject` | `"METAADS_DELETE_AD_OBJECT"` | Constante da ferramenta no Composio ("METAADS_DELETE_AD_OBJECT") usada para excluir um conjunto de anúncios, um anúncio ou um criativo pelo identificador. |
| `SlugDeleteAdVideo` | `"METAADS_DELETE_AD_VIDEO"` | Identificador no Composio ("METAADS_DELETE_AD_VIDEO") que apaga permanentemente um vídeo de anúncio pelo seu código numérico. |
| `SlugDeleteBusinessUser` | `"METAADS_DELETE_BUSINESS_USER"` | Slug do Composio ("METAADS_DELETE_BUSINESS_USER") utilizado para revogar e remover uma pessoa cadastrada no Gerenciador de Negócios. |
| `SlugDeleteCampaign` | `"METAADS_DELETE_CAMPAIGN"` | Código da ferramenta no Composio ("METAADS_DELETE_CAMPAIGN") destinado à exclusão definitiva de uma campanha específica. |
| `SlugDeleteChildBusiness` | `"METAADS_DELETE_CHILD_BUSINESS"` | Constante no Composio ("METAADS_DELETE_CHILD_BUSINESS") para encerrar e apagar um negócio filho controlado pelo negócio principal. |
| `SlugDeleteCustomAudience` | `"METAADS_DELETE_CUSTOM_AUDIENCE"` | Identificador do toolkit no Composio ("METAADS_DELETE_CUSTOM_AUDIENCE") usado para remover permanentemente um público personalizado. |
| `SlugDeleteCustomConversion` | `"METAADS_DELETE_CUSTOM_CONVERSION"` | Slug no Composio ("METAADS_DELETE_CUSTOM_CONVERSION") que apaga definitivamente uma conversão personalizada da conta. |
| `SlugDeleteLead` | `"METAADS_DELETE_LEAD"` | Código no Composio ("METAADS_DELETE_LEAD") responsável por remover um contato de teste enviado a um formulário da Página. |
| `SlugDeleteManagedPartnerBusiness` | `"METAADS_DELETE_MANAGED_PARTNER_BUSINESS"` | Constante da ação no Composio ("METAADS_DELETE_MANAGED_PARTNER_BUSINESS") para excluir um negócio parceiro gerenciado pelo negócio principal. |
| `SlugEstimateAdAccountMessageDelivery` | `"METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY"` | Identificador no Composio ("METAADS_ESTIMATE_AD_ACCOUNT_MESSAGE_DELIVERY") que calcula a projeção de alcance de uma campanha de mensagens na conta de anúncios. |
| `SlugEstimateAdDelivery` | `"METAADS_ESTIMATE_AD_DELIVERY"` | Slug da ferramenta no Composio ("METAADS_ESTIMATE_AD_DELIVERY") usado para simular a entrega estimada de anúncios conforme público e objetivo. |
| `SlugEstimateAdSetDelivery` | `"METAADS_ESTIMATE_AD_SET_DELIVERY"` | Código do Composio ("METAADS_ESTIMATE_AD_SET_DELIVERY") voltado a consultar a previsão de alcance de um conjunto de anúncios já cadastrado. |
| `SlugEstimateAdSetMessageDelivery` | `"METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY"` | Identificador "METAADS_ESTIMATE_AD_SET_MESSAGE_DELIVERY" no Composio para simular a entrega de mensagens de um conjunto de anúncios sem mexer na campanha ativa. |
| `SlugEstimateTargetingReach` | `"METAADS_ESTIMATE_TARGETING_REACH"` | Identificador "METAADS_ESTIMATE_TARGETING_REACH" usado pelo Composio para calcular quantas pessoas uma segmentação de público pode alcançar. |
| `SlugFindAdAccountDeprecatedTargetingAdSets` | `"METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS"` | Identificador "METAADS_FIND_AD_ACCOUNT_DEPRECATED_TARGETING_AD_SETS" (descontinuado pela Meta) que localiza conjuntos de anúncios com segmentações em desuso. |
| `SlugFindAdAccountMatchedSearchApplications` | `"METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS"` | Identificador "METAADS_FIND_AD_ACCOUNT_MATCHED_SEARCH_APPLICATIONS" no Composio para pesquisar aplicativos nas lojas oficiais vinculados à conta de anúncios. |
| `SlugFindAdObjectsByLabels` | `"METAADS_FIND_AD_OBJECTS_BY_LABELS"` | Identificador "METAADS_FIND_AD_OBJECTS_BY_LABELS" que localiza campanhas, conjuntos, anúncios ou criativos marcados com etiquetas específicas na conta. |
| `SlugGenerateAdPreviews` | `"METAADS_GENERATE_AD_PREVIEWS"` | Identificador "METAADS_GENERATE_AD_PREVIEWS" acionado no Composio para renderizar uma prévia visual de um criativo no posicionamento escolhido. |
| `SlugGetAdAccountAdSavedKeywords` | `"METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS"` | Identificador "METAADS_GET_AD_ACCOUNT_AD_SAVED_KEYWORDS" que recupera as palavras-chave salvas na conta de anúncios. |
| `SlugGetAdAccountAdsVolume` | `"METAADS_GET_AD_ACCOUNT_ADS_VOLUME"` | Identificador "METAADS_GET_AD_ACCOUNT_ADS_VOLUME" que informa o limite e a quantidade atual de anúncios em veiculação ou análise na conta. |
| `SlugGetAdAccountAffectedAdSets` | `"METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS"` | Identificador "METAADS_GET_AD_ACCOUNT_AFFECTEDADSETS" usado para descobrir quais conjuntos de anúncios da conta sofrem impacto de alterações recentes. |
| `SlugGetAdAccountAsyncRequests` | `"METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS"` | Identificador "METAADS_GET_AD_ACCOUNT_ASYNC_REQUESTS" que acompanha o andamento de tarefas em lote e requisições assíncronas enviadas à conta. |
| `SlugGetAdAccountAudienceFunnel` | `"METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL"` | Identificador "METAADS_GET_AD_ACCOUNT_AUDIENCE_FUNNEL" no Composio para consultar a distribuição de públicos ao longo das etapas do funil da conta. |
| `SlugGetAdAccountControls` | `"METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS"` | Identificador "METAADS_GET_AD_ACCOUNT_ACCOUNT_CONTROLS" que traz as regras de controle e restrições de veiculação aplicadas à conta de anúncios. |
| `SlugGetAdAccountCustomAudienceTerms` | `"METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS"` | Identificador "METAADS_GET_AD_ACCOUNT_CUSTOM_AUDIENCE_TERMS" que consulta o texto e o aceite dos termos de uso para públicos personalizados da conta. |
| `SlugGetAdAccountDSARecommendations` | `"METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS"` | Identificador "METAADS_GET_AD_ACCOUNT_DSA_RECOMMENDATIONS" que lista orientações de transparência exigidas pela regulamentação europeia para anúncios na conta. |
| `SlugGetAdAccountIOSFourteenCampaignLimits` | `"METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS"` | Identificador "METAADS_GET_AD_ACCOUNT_IOS_FOURTEEN_CAMPAIGN_LIMITS" usado para verificar quantas campanhas voltadas a aparelhos da Apple ainda cabem no limite do aplicativo. |
| `SlugGetAdAccountInstagramAccountsWithIABP` | `"METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP"` | Identificador "METAADS_GET_AD_ACCOUNT_INSTAGRAM_ACCOUNTS_WITH_IABP" que retorna perfis do Instagram conectados à conta de anúncios. |
| `SlugGetAdAccountMCMEConversions` | `"METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS"` | Identificador "METAADS_GET_AD_ACCOUNT_MCME_CONVERSIONS" que consulta os eventos de conversão configurados para mensuração entre múltiplos canais na conta. |
| `SlugGetAdAccountMaxBid` | `"METAADS_GET_AD_ACCOUNT_MAX_BID"` | Identificador "METAADS_GET_AD_ACCOUNT_MAX_BID" que mostra o teto de lance aceito pela Meta para a conta de anúncios. |
| `SlugGetAdAccountMinimumBudgets` | `"METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS"` | Identificador "METAADS_GET_AD_ACCOUNT_MINIMUM_BUDGETS" que informa os valores mínimos de orçamento exigidos por moeda e tipo de cobrança na conta. |
| `SlugGetAdAccountReachFrequencyPredictions` | `"METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS"` | Identificador "METAADS_GET_AD_ACCOUNT_REACH_FREQUENCY_PREDICTIONS" no Composio para consultar previsões salvas de alcance e frequência da conta. |
| `SlugGetAdAccountRuleHistory` | `"METAADS_GET_AD_ACCOUNT_RULE_HISTORY"` | Identificador "METAADS_GET_AD_ACCOUNT_RULE_HISTORY" que recupera o histórico de execuções e ações tomadas pelas regras automatizadas da conta. |
| `SlugGetAdAccountTargetingSentences` | `"METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES"` | Identificador "METAADS_GET_AD_ACCOUNT_TARGETING_SENTENCES" que traduz uma configuração técnica de público em frases legíveis sobre quem verá o anúncio. |
| `SlugGetAdAccountTracking` | `"METAADS_GET_AD_ACCOUNT_TRACKING"` | Identificador "METAADS_GET_AD_ACCOUNT_TRACKING" que consulta as definições de rastreamento e acompanhamento de eventos associadas à conta de anúncios. |
| `SlugGetAdAccountValueRuleSet` | `"METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET"` | Identificador "METAADS_GET_AD_ACCOUNT_VALUE_RULE_SET" no Composio para ler os conjuntos de regras de valor usados para ajustar lances por perfil de cliente. |
| `SlugGetAdAccounts` | `"METAADS_GET_AD_ACCOUNTS"` | Identificador "METAADS_GET_AD_ACCOUNTS" que lista as contas de anúncios acessíveis pelo perfil conectado no Composio. |
| `SlugGetAdCreative` | `"METAADS_GET_AD_CREATIVE"` | Identificador "METAADS_GET_AD_CREATIVE" usado pelo Composio para buscar os detalhes de um criativo de anúncio já salvo na conta. |
| `SlugGetAdObjectTargetingSentences` | `"METAADS_GET_AD_OBJECT_TARGETING_SENTENCES"` | Identificador "METAADS_GET_AD_OBJECT_TARGETING_SENTENCES" que traduz em frases simples a segmentação de público aplicada em um anúncio ou conjunto. |
| `SlugGetAdPreview` | `"METAADS_GET_AD_PREVIEW"` | Identificador "METAADS_GET_AD_PREVIEW" acionado no Composio para montar a prévia visual de um anúncio ou criativo já cadastrado no posicionamento escolhido. |
| `SlugGetAdSetAsyncAdRequests` | `"METAADS_GET_AD_SET_ASYNC_AD_REQUESTS"` | Identificador "METAADS_GET_AD_SET_ASYNC_AD_REQUESTS" que acompanha os pedidos assíncronos de criação ou edição de anúncios dentro de um conjunto. |
| `SlugGetAdStudy` | `"METAADS_GET_AD_STUDY"` | Identificador "METAADS_GET_AD_STUDY" no Composio para ler os dados de um estudo comparativo de anúncios, como testes de conversão ou reconhecimento. |
| `SlugGetAdVideoBoostAdsList` | `"METAADS_GET_AD_VIDEO_BOOST_ADS_LIST"` | Identificador "METAADS_GET_AD_VIDEO_BOOST_ADS_LIST" que reúne os anúncios de impulsionamento ligados a um vídeo específico da conta. |
| `SlugGetAdVideoCaptions` | `"METAADS_GET_AD_VIDEO_CAPTIONS"` | Identificador "METAADS_GET_AD_VIDEO_CAPTIONS" utilizado para consultar os arquivos de legenda cadastrados em um vídeo de anúncio. |
| `SlugGetAdVideoCrosspostSharedPages` | `"METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES"` | Identificador "METAADS_GET_AD_VIDEO_CROSSPOST_SHARED_PAGES" que lista as páginas autorizadas a publicar o mesmo vídeo de anúncio de forma cruzada. |
| `SlugGetAdVideoInsights` | `"METAADS_GET_AD_VIDEO_INSIGHTS"` | Identificador "METAADS_GET_AD_VIDEO_INSIGHTS" que busca indicadores de visualização e retenção de um vídeo usado nas campanhas. |
| `SlugGetAdVideoLikes` | `"METAADS_GET_AD_VIDEO_LIKES"` | Identificador "METAADS_GET_AD_VIDEO_LIKES" no Composio para listar as curtidas registradas em um vídeo de anúncio. |
| `SlugGetAdVideoPollSettings` | `"METAADS_GET_AD_VIDEO_POLL_SETTINGS"` | Identificador "METAADS_GET_AD_VIDEO_POLL_SETTINGS" que recupera as configurações de exibição das enquetes anexadas a um vídeo de anúncio. |
| `SlugGetAdVideoPolls` | `"METAADS_GET_AD_VIDEO_POLLS"` | Identificador "METAADS_GET_AD_VIDEO_POLLS" que lista as perguntas e opções das enquetes criadas dentro de um vídeo de anúncio. |
| `SlugGetAdVideoSponsorTags` | `"METAADS_GET_AD_VIDEO_SPONSOR_TAGS"` | Identificador "METAADS_GET_AD_VIDEO_SPONSOR_TAGS" que mostra as marcas patrocinadoras marcadas em um vídeo de anúncio em parceria paga. |
| `SlugGetBusinessAdAccountInfos` | `"METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS"` | Identificador "METAADS_GET_BUSINESS_AD_ACCOUNT_INFOS" no Composio para consultar informações consolidadas das contas de anúncios vinculadas ao negócio. |
| `SlugGetBusinessAdCustomDerivedMetrics` | `"METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS"` | Identificador "METAADS_GET_BUSINESS_AD_CUSTOM_DERIVED_METRICS" que traz as fórmulas de métricas personalizadas criadas no Gerenciador de Negócios. |
| `SlugGetBusinessAdsDataset` | `"METAADS_GET_BUSINESS_ADS_DATASET"` | Identificador "METAADS_GET_BUSINESS_ADS_DATASET" usado para localizar conjuntos de dados de eventos (como pixel e conversões) pertencentes ao negócio. |
| `SlugGetBusinessAdsReportingMMMReports` | `"METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS"` | Identificador "METAADS_GET_BUSINESS_ADS_REPORTING_MMM_REPORTS" que lista relatórios prontos de modelagem de retorno de mídia no Gerenciador de Negócios. |
| `SlugGetBusinessAdsReportingMMMSchedulers` | `"METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS"` | Identificador "METAADS_GET_BUSINESS_ADS_REPORTING_MMM_SCHEDULERS" que consulta os agendamentos recorrentes de relatórios de retorno de mídia do negócio. |
| `SlugGetBusinessAudienceNetworkPlacements` | `"METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS"` | Identificador "METAADS_GET_BUSINESS_AUDIENCE_NETWORK_PLACEMENTS" que exibe os espaços configurados na rede de parceiros de anúncios vinculados ao negócio. |
| `SlugGetBusinessCPASBusinessSetupConfig` | `"METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG"` | Identificador "METAADS_GET_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG" que recupera a configuração geral de anúncios colaborativos entre marca e varejista no negócio. |
| `SlugGetBusinessCPASMerchantConfig` | `"METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG"` | Identificador "METAADS_GET_BUSINESS_CPAS_MERCHANT_CONFIG" no Composio para ler os ajustes de comerciante usados em campanhas colaborativas de catálogo. |
| `SlugGetBusinessCommerceMerchantSettings` | `"METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS"` | Identificador "METAADS_GET_BUSINESS_COMMERCE_MERCHANT_SETTINGS" que consulta as configurações da loja e do gerenciador de comércio ligadas ao negócio. |
| `SlugGetBusinessCreditCards` | `"METAADS_GET_BUSINESS_CREDIT_CARDS"` | Identificador "METAADS_GET_BUSINESS_CREDIT_CARDS" usado para listar os cartões de crédito cadastrados como forma de pagamento no Gerenciador de Negócios. |
| `SlugGetBusinessExtendedCredit` | `"METAADS_GET_BUSINESS_EXTENDED_CREDIT"` | Identificador "METAADS_GET_BUSINESS_EXTENDED_CREDIT" que consulta as linhas de crédito mensal aprovadas pela Meta para faturamento do negócio. |
| `SlugGetBusinessExtendedCreditApplications` | `"METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS"` | Identificador "METAADS_GET_BUSINESS_EXTENDED_CREDIT_APPLICATIONS" que acompanha o andamento das solicitações de linha de crédito enviadas pelo negócio. |
| `SlugGetBusinessMeasurementReportDataset` | `"METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET"` | Identificador "METAADS_GET_BUSINESS_THIRD_PARTY_MEASUREMENT_REPORT_DATASET" no Composio para consultar os conjuntos de dados de medição de terceiros ligados ao Gerenciador de Negócios. |
| `SlugGetBusinessOpenbridgeConfigurations` | `"METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS"` | Identificador "METAADS_GET_BUSINESS_OPENBRIDGE_CONFIGURATIONS" usado pelo Composio para listar as configurações de envio de eventos via servidor associadas ao negócio. |
| `SlugGetBusinessPartnerAccountLinking` | `"METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING"` | Identificador "METAADS_GET_BUSINESS_PARTNER_ACCOUNT_LINKING" que busca os vínculos ativos entre contas parceiras e o Gerenciador de Negócios. |
| `SlugGetBusinessPicture` | `"METAADS_GET_BUSINESS_PICTURE"` | Identificador "METAADS_GET_BUSINESS_PICTURE" acionado no Composio para obter os dados da imagem de perfil do Gerenciador de Negócios. |
| `SlugGetBusinessPreverifiedNumbers` | `"METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS"` | Identificador "METAADS_GET_BUSINESS_PREVERIFIED_NUMBERS" que consulta os telefones previamente validados cadastrados no negócio. |
| `SlugGetBusinessResellerGuidances` | `"METAADS_GET_BUSINESS_RESELLER_GUIDANCES"` | Identificador "METAADS_GET_BUSINESS_RESELLER_GUIDANCES" usado para ler as orientações e recomendações destinadas a parceiros revendedores no negócio. |
| `SlugGetCatalogEventStats` | `"METAADS_GET_CATALOG_EVENT_STATS"` | Identificador "METAADS_GET_CATALOG_EVENT_STATS" no Composio para coletar estatísticas dos eventos recebidos por um catálogo de produtos. |
| `SlugGetCurrentApp` | `"METAADS_GET_CURRENT_APP"` | Identificador "METAADS_GET_CURRENT_APP" que identifica os dados do aplicativo da Meta autenticado na conexão atual. |
| `SlugGetCustomAudienceHealth` | `"METAADS_GET_CUSTOM_AUDIENCE_HEALTH"` | Identificador "METAADS_GET_CUSTOM_AUDIENCE_HEALTH" que verifica a integridade, a correspondência e o estado de saúde de um público personalizado. |
| `SlugGetCustomAudienceSessions` | `"METAADS_GET_CUSTOM_AUDIENCE_SESSIONS"` | Identificador "METAADS_GET_CUSTOM_AUDIENCE_SESSIONS" usado para acompanhar as sessões de envio de listas de clientes em um público personalizado. |
| `SlugGetCustomAudienceSharedAccountInfo` | `"METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO"` | Identificador "METAADS_GET_CUSTOM_AUDIENCE_SHARED_ACCOUNT_INFO" que informa com quais contas de anúncios um público personalizado está compartilhado. |
| `SlugGetInsights` | `"METAADS_GET_INSIGHTS"` | Identificador "METAADS_GET_INSIGHTS" no Composio para extrair métricas de desempenho de contas, campanhas, conjuntos ou anúncios. |
| `SlugGetLeadFormTestLeads` | `"METAADS_GET_LEAD_FORM_TEST_LEADS"` | Identificador "METAADS_GET_LEAD_FORM_TEST_LEADS" que recupera os cadastros simulados enviados em um formulário de geração de contatos. |
| `SlugGetMultipleObjects` | `"METAADS_GET_MULTIPLE_OBJECTS"` | Identificador "METAADS_GET_MULTIPLE_OBJECTS" acionado para ler vários objetos da Meta em uma única chamada combinada. |
| `SlugGetObject` | `"METAADS_GET_OBJECT"` | Identificador "METAADS_GET_OBJECT" que consulta os detalhes de um objeto específico da Meta pelo seu código identificador. |
| `SlugGetPageAccounts` | `"METAADS_GET_PAGE_ACCOUNTS"` | Identificador "METAADS_GET_PAGE_ACCOUNTS" no Composio para listar as Páginas do Facebook administradas pelo perfil conectado. |
| `SlugGetPixelDaChecks` | `"METAADS_GET_PIXEL_DA_CHECKS"` | Identificador "METAADS_GET_PIXEL_DA_CHECKS" que executa diagnósticos de anúncios dinâmicos sobre os eventos de um pixel. |
| `SlugGetPixelEventStats` | `"METAADS_GET_PIXEL_EVENT_STATS"` | Identificador "METAADS_GET_PIXEL_EVENT_STATS" usado para consultar a contagem e a distribuição dos eventos registrados em um pixel. |
| `SlugGetPixelOfflineEventUploads` | `"METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS"` | Identificador "METAADS_GET_PIXEL_OFFLINE_EVENT_UPLOADS" que lista o histórico de envios de vendas e eventos presenciais vinculados a um pixel. |
| `SlugGetPixelOpenbridgeConfigurations` | `"METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS"` | Identificador "METAADS_GET_PIXEL_OPENBRIDGE_CONFIGURATIONS" no Composio para ler as configurações de ponte de eventos em nuvem ligadas a um pixel. |
| `SlugGetUser` | `"METAADS_GET_USER"` | Identificador "METAADS_GET_USER" que devolve os dados básicos do usuário autenticado na conexão do Composio. |
| `SlugGetVideoLegacy` | `"METAADS_GET_VIDEO"` | Identificador "METAADS_GET_VIDEO" (legado e descontinuado no kit do Composio) usado para ler detalhes de um vídeo específico; prefira SlugGetObject. |
| `SlugListActivities` | `"METAADS_LIST_ACTIVITIES"` | Identificador "METAADS_LIST_ACTIVITIES" que consulta a linha do tempo de alterações e eventos registrados em um objeto da conta. |
| `SlugListAdAccountAdPlacePageSets` | `"METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS"` | Identificador "METAADS_LIST_AD_ACCOUNT_AD_PLACE_PAGE_SETS" no Composio para listar os agrupamentos de páginas de lojas físicas cadastrados na conta de anúncios. |
| `SlugListAdAccountAdsReportingMMMReports` | `"METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS"` | Identificador "METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_REPORTS" que consulta os relatórios de modelagem de mistura de mídia gerados para a conta de anúncios. |
| `SlugListAdAccountAdsReportingMMMSchedulers` | `"METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_ADS_REPORTING_MMM_SCHEDULERS no Composio para consultar os agendamentos automáticos de relatórios de modelagem de mix de mídia da conta de anúncios. |
| `SlugListAdAccountAdvertisableApplications` | `"METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS"` | Slug da ferramenta METAADS_LIST_AD_ACCOUNT_ADVERTISABLE_APPLICATIONS usado para listar aplicativos móveis e web aptos a receber divulgação pela conta de anúncios. |
| `SlugListAdAccountApplications` | `"METAADS_LIST_AD_ACCOUNT_APPLICATIONS"` | Constante da ferramenta METAADS_LIST_AD_ACCOUNT_APPLICATIONS que recupera os aplicativos associados diretamente à conta de anúncios. |
| `SlugListAdAccountAsyncAdRequestSets` | `"METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS voltado a consultar lotes assíncronos de criação de anúncios enviados para a conta. |
| `SlugListAdAccountAsyncCreatives` | `"METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES"` | Slug da ferramenta METAADS_LIST_AD_ACCOUNT_ASYNC_CREATIVES que lista solicitações assíncronas de montagem de peças publicitárias na conta de anúncios. |
| `SlugListAdAccountBroadTargetingCategories` | `"METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES"` | Constante da ferramenta METAADS_LIST_AD_ACCOUNT_BROAD_TARGETING_CATEGORIES utilizada para consultar categorias amplas de segmentação liberadas para a conta. |
| `SlugListAdAccountCloudPlayables` | `"METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_CLOUD_PLAYABLES responsável por listar anúncios interativos hospedados em nuvem vinculados à conta de anúncios. |
| `SlugListAdAccountConnectedInstagramAccounts` | `"METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS"` | Slug da ferramenta METAADS_LIST_AD_ACCOUNT_CONNECTED_INSTAGRAM_ACCOUNTS para conferir os perfis do Instagram conectados à conta de anúncios. |
| `SlugListAdAccountConversionGoals` | `"METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS"` | Constante da ferramenta METAADS_LIST_AD_ACCOUNT_CONVERSION_GOALS que obtém as metas de conversão configuradas na conta de anúncios. |
| `SlugListAdAccountImpactingAdStudies` | `"METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_IMPACTING_AD_STUDIES usado para verificar experimentos e testes de impacto que afetam a conta de anúncios. |
| `SlugListAdAccountInstagramAccounts` | `"METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS"` | Slug da ferramenta METAADS_LIST_AD_ACCOUNT_INSTAGRAM_ACCOUNTS que retorna as contas do Instagram disponíveis para veiculação na conta de anúncios. |
| `SlugListAdAccountLabels` | `"METAADS_LIST_AD_ACCOUNT_LABELS"` | Constante da ferramenta METAADS_LIST_AD_ACCOUNT_LABELS destinada a listar etiquetas organizacionais criadas na conta de anúncios. |
| `SlugListAdAccountOnBehalfRequests` | `"METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_ON_BEHALF_REQUESTS que consulta solicitações de autorização para anunciar em nome de terceiros na conta. |
| `SlugListAdAccountPixels` | `"METAADS_LIST_AD_ACCOUNT_PIXELS"` | Slug da ferramenta METAADS_LIST_AD_ACCOUNT_PIXELS voltado a recuperar os códigos de rastreamento de eventos vinculados à conta de anúncios. |
| `SlugListAdAccountPlayables` | `"METAADS_LIST_AD_ACCOUNT_PLAYABLES"` | Constante da ferramenta METAADS_LIST_AD_ACCOUNT_PLAYABLES para consultar arquivos de anúncios jogáveis cadastrados na biblioteca da conta. |
| `SlugListAdAccountProjects` | `"METAADS_LIST_AD_ACCOUNT_PROJECTS"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_PROJECTS usado para listar projetos organizacionais ligados à conta de anúncios. |
| `SlugListAdAccountPublisherBlockLists` | `"METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS"` | Slug da ferramenta METAADS_LIST_AD_ACCOUNT_PUBLISHER_BLOCK_LISTS que busca listas de bloqueio de sites e aplicativos onde os anúncios não devem aparecer. |
| `SlugListAdAccountRecommendations` | `"METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS"` | Constante da ferramenta METAADS_LIST_AD_ACCOUNT_RECOMMENDATIONS responsável por ler sugestões automáticas de melhoria geradas pela Meta para a conta. |
| `SlugListAdAccountRules` | `"METAADS_LIST_AD_ACCOUNT_RULES"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_RULES voltado a listar regras automatizadas configuradas na conta de anúncios. |
| `SlugListAdAccountSavedAudiences` | `"METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES"` | Slug da ferramenta METAADS_LIST_AD_ACCOUNT_SAVED_AUDIENCES para consultar combinações salvas de segmentação de público na conta de anúncios. |
| `SlugListAdAccountUsers` | `"METAADS_LIST_AD_ACCOUNT_USERS"` | Constante da ferramenta METAADS_LIST_AD_ACCOUNT_USERS que lista as pessoas com acesso e permissões atribuídas na conta de anúncios. |
| `SlugListAdAccountVideoUploads` | `"METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS"` | Identificador da ferramenta METAADS_LIST_AD_ACCOUNT_VIDEO_UPLOADS usado para acompanhar registros de envio de vídeos publicitários na conta. |
| `SlugListAdCreatives` | `"METAADS_LIST_AD_CREATIVES"` | Slug da ferramenta METAADS_LIST_AD_CREATIVES que percorre a biblioteca de peças criativas cadastradas na conta de anúncios. |
| `SlugListAdImages` | `"METAADS_LIST_AD_IMAGES"` | Constante da ferramenta METAADS_LIST_AD_IMAGES voltada a consultar as imagens enviadas e armazenadas na conta de anúncios. |
| `SlugListAdNetworkAnalytics` | `"METAADS_LIST_AD_NETWORK_ANALYTICS"` | Identificador da ferramenta METAADS_LIST_AD_NETWORK_ANALYTICS responsável por consultar métricas de monetização da rede de anúncios no Gerenciador de Negócios. |
| `SlugListAdNetworkAnalyticsResults` | `"METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS"` | Identificador da ferramenta METAADS_LIST_AD_NETWORK_ANALYTICS_RESULTS no Composio para consultar os resultados de uma análise assíncrona da rede de parceiros de anúncios. |
| `SlugListAdObjectBudgetSchedules` | `"METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES"` | Slug da ferramenta METAADS_LIST_AD_OBJECT_BUDGET_SCHEDULES que lista os agendamentos de aumento de orçamento configurados em uma campanha ou conjunto de anúncios. |
| `SlugListAdObjectCopies` | `"METAADS_LIST_AD_OBJECT_COPIES"` | Constante da ferramenta METAADS_LIST_AD_OBJECT_COPIES usada para buscar as cópias derivadas de uma campanha, conjunto de anúncios ou anúncio original. |
| `SlugListAdObjectStudies` | `"METAADS_LIST_AD_OBJECT_STUDIES"` | Identificador da ferramenta METAADS_LIST_AD_OBJECT_STUDIES voltado a listar os estudos de experimento vinculados a uma conta, campanha ou conjunto de anúncios. |
| `SlugListAdRuleHistory` | `"METAADS_LIST_AD_RULE_HISTORY"` | Slug da ferramenta METAADS_LIST_AD_RULE_HISTORY que recupera o histórico de execuções de uma regra automatizada da Meta. |
| `SlugListAdSets` | `"METAADS_READ_ADSETS"` | Constante da ferramenta METAADS_READ_ADSETS utilizada para consultar os conjuntos de anúncios pertencentes a uma conta de anúncios. |
| `SlugListAdStudies` | `"METAADS_LIST_AD_STUDIES"` | Identificador da ferramenta METAADS_LIST_AD_STUDIES responsável por listar os estudos de mensuração e testes criados dentro do Gerenciador de Negócios. |
| `SlugListAdVideoCollaborators` | `"METAADS_LIST_AD_VIDEO_COLLABORATORS"` | Slug da ferramenta METAADS_LIST_AD_VIDEO_COLLABORATORS para verificar quais Páginas atuam como colaboradoras de um vídeo publicitário. |
| `SlugListAdVideos` | `"METAADS_LIST_AD_VIDEOS"` | Constante da ferramenta METAADS_LIST_AD_VIDEOS usada para percorrer a biblioteca de vídeos disponíveis em uma conta de anúncios. |
| `SlugListAds` | `"METAADS_LIST_ADS"` | Identificador da ferramenta METAADS_LIST_ADS voltado à listagem dos anúncios individuais cadastrados em uma conta de anúncios. |
| `SlugListAgencies` | `"METAADS_LIST_AGENCIES"` | Slug da ferramenta METAADS_LIST_AGENCIES que mostra as agências parceiras com acesso a um Gerenciador de Negócios ou a uma conta de anúncios. |
| `SlugListAssignedPages` | `"METAADS_LIST_ASSIGNED_PAGES"` | Constante da ferramenta METAADS_LIST_ASSIGNED_PAGES utilizada para listar as Páginas do Facebook atribuídas a um usuário empresarial. |
| `SlugListAssignedUsers` | `"METAADS_LIST_ASSIGNED_USERS"` | Identificador da ferramenta METAADS_LIST_ASSIGNED_USERS que consulta as pessoas e usuários de sistema com acesso a uma Página ou conta de anúncios. |
| `SlugListBusinessAdAccounts` | `"METAADS_LIST_BUSINESS_AD_ACCOUNTS"` | Slug da ferramenta METAADS_LIST_BUSINESS_AD_ACCOUNTS responsável por listar as contas de anúncios próprias de um Gerenciador de Negócios. |
| `SlugListBusinessAssetGroups` | `"METAADS_LIST_BUSINESS_ASSET_GROUPS"` | Constante da ferramenta METAADS_LIST_BUSINESS_ASSET_GROUPS usada para consultar os grupos de ativos criados dentro do portfólio empresarial. |
| `SlugListBusinessClientPixels` | `"METAADS_LIST_BUSINESS_CLIENT_PIXELS"` | Identificador da ferramenta METAADS_LIST_BUSINESS_CLIENT_PIXELS para listar os códigos de rastreamento de clientes compartilhados com o negócio. |
| `SlugListBusinessClientProductCatalogs` | `"METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS"` | Slug da ferramenta METAADS_LIST_BUSINESS_CLIENT_PRODUCT_CATALOGS que traz os catálogos de produtos de clientes liberados para o Gerenciador de Negócios. |
| `SlugListBusinessClientWhatsAppBusinessAccounts` | `"METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS"` | Constante da ferramenta METAADS_LIST_BUSINESS_CLIENT_WHATSAPP_BUSINESS_ACCOUNTS voltada a consultar contas do WhatsApp Business de clientes vinculadas ao negócio. |
| `SlugListBusinessEventSourceGroups` | `"METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS"` | Identificador da ferramenta METAADS_LIST_BUSINESS_EVENT_SOURCE_GROUPS que lista os grupos de fontes de eventos configurados no Gerenciador de Negócios. |
| `SlugListBusinessInstagramAccounts` | `"METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS"` | Slug da ferramenta METAADS_LIST_BUSINESS_INSTAGRAM_ACCOUNTS usado para listar as contas do Instagram associadas ao Gerenciador de Negócios. |
| `SlugListBusinessInstagramBusinessAccounts` | `"METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS"` | Constante da ferramenta METAADS_LIST_BUSINESS_INSTAGRAM_BUSINESS_ACCOUNTS que consulta as contas comerciais do Instagram ligadas ao portfólio empresarial. |
| `SlugListBusinessInvoices` | `"METAADS_LIST_BUSINESS_INVOICES"` | Identificador da ferramenta METAADS_LIST_BUSINESS_INVOICES responsável por buscar as faturas de anúncios emitidas para um Gerenciador de Negócios. |
| `SlugListBusinessOwnedInstagramAccounts` | `"METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS"` | Slug da ferramenta METAADS_LIST_BUSINESS_OWNED_INSTAGRAM_ACCOUNTS que lista as contas do Instagram de propriedade direta do negócio. |
| `SlugListBusinessOwnedPixels` | `"METAADS_LIST_BUSINESS_OWNED_PIXELS"` | Constante da ferramenta METAADS_LIST_BUSINESS_OWNED_PIXELS utilizada para consultar os códigos de rastreamento próprios do Gerenciador de Negócios. |
| `SlugListBusinessOwnedWhatsAppBusinessAccounts` | `"METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS"` | Identificador da ferramenta METAADS_LIST_BUSINESS_OWNED_WHATSAPP_BUSINESS_ACCOUNTS voltado a listar as contas próprias do WhatsApp Business pertencentes ao negócio. |
| `SlugListBusinessPixels` | `"METAADS_LIST_BUSINESS_PIXELS"` | Identificador da ferramenta METAADS_LIST_BUSINESS_PIXELS no Composio para consultar os códigos de rastreamento ligados a um Gerenciador de Negócios. |
| `SlugListBusinessUsers` | `"METAADS_LIST_BUSINESS_USERS"` | Slug da ferramenta METAADS_LIST_BUSINESS_USERS usado para listar as pessoas ativas cadastradas em um Gerenciador de Negócios. |
| `SlugListBusinessWhatsAppCertifications` | `"METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS"` | Constante da ferramenta METAADS_LIST_BUSINESS_WHATSAPP_CERTIFICATIONS voltada à consulta de certificações do WhatsApp Business enviadas pelo negócio. |
| `SlugListBusinesses` | `"METAADS_LIST_BUSINESSES"` | Identificador da ferramenta METAADS_LIST_BUSINESSES que recupera os Gerenciadores de Negócios acessíveis pela conta conectada. |
| `SlugListCampaigns` | `"METAADS_LIST_CAMPAIGNS"` | Slug da ferramenta METAADS_LIST_CAMPAIGNS responsável por listar as campanhas publicitárias existentes em uma conta de anúncios. |
| `SlugListCatalogProductFeeds` | `"METAADS_LIST_CATALOG_PRODUCT_FEEDS"` | Constante da ferramenta METAADS_LIST_CATALOG_PRODUCT_FEEDS empregada para consultar os arquivos de atualização de produtos de um catálogo. |
| `SlugListCatalogProductSets` | `"METAADS_LIST_CATALOG_PRODUCT_SETS"` | Identificador da ferramenta METAADS_LIST_CATALOG_PRODUCT_SETS usado para listar os conjuntos de produtos organizados dentro de um catálogo da Meta. |
| `SlugListCatalogProducts` | `"METAADS_LIST_CATALOG_PRODUCTS"` | Slug da ferramenta METAADS_LIST_CATALOG_PRODUCTS voltado a percorrer os itens individuais cadastrados em um catálogo de produtos. |
| `SlugListClientAdAccounts` | `"METAADS_LIST_CLIENT_AD_ACCOUNTS"` | Constante da ferramenta METAADS_LIST_CLIENT_AD_ACCOUNTS que consulta as contas de anúncios de clientes compartilhadas com o negócio. |
| `SlugListClientApps` | `"METAADS_LIST_CLIENT_APPS"` | Identificador da ferramenta METAADS_LIST_CLIENT_APPS destinado a listar os aplicativos de clientes liberados para um Gerenciador de Negócios. |
| `SlugListClientInstagramAssets` | `"METAADS_LIST_CLIENT_INSTAGRAM_ASSETS"` | Slug da ferramenta METAADS_LIST_CLIENT_INSTAGRAM_ASSETS usado para consultar os ativos do Instagram de clientes acessíveis ao negócio. |
| `SlugListClientOffsiteSignalContainers` | `"METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS"` | Constante da ferramenta METAADS_LIST_CLIENT_OFFSITE_SIGNAL_CONTAINERS responsável por listar os contêineres de sinais externos de clientes compartilhados com a empresa. |
| `SlugListClientPages` | `"METAADS_LIST_CLIENT_PAGES"` | Identificador da ferramenta METAADS_LIST_CLIENT_PAGES voltado à listagem das Páginas do Facebook de clientes liberadas para o Gerenciador de Negócios. |
| `SlugListClients` | `"METAADS_LIST_CLIENTS"` | Slug da ferramenta METAADS_LIST_CLIENTS usado para consultar as empresas clientes vinculadas a um Gerenciador de Negócios. |
| `SlugListCollaborativeAdsCollaborationRequests` | `"METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS"` | Constante da ferramenta METAADS_LIST_COLLABORATIVE_ADS_COLLABORATION_REQUESTS que recupera pedidos de parceria em anúncios colaborativos do negócio. |
| `SlugListCollaborativeAdsSuggestedPartners` | `"METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS"` | Identificador da ferramenta METAADS_LIST_COLLABORATIVE_ADS_SUGGESTED_PARTNERS voltado a listar parceiros sugeridos para campanhas colaborativas. |
| `SlugListComments` | `"METAADS_LIST_COMMENTS"` | Slug da ferramenta METAADS_LIST_COMMENTS empregado para ler os comentários de uma publicação, foto, vídeo ou resposta pertencente a uma Página. |
| `SlugListCustomAudienceAdAccounts` | `"METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS"` | Constante da ferramenta METAADS_LIST_CUSTOM_AUDIENCE_AD_ACCOUNTS que mostra as contas de anúncios com acesso a um público personalizado. |
| `SlugListCustomAudiences` | `"METAADS_LIST_CUSTOM_AUDIENCES"` | Identificador da ferramenta METAADS_LIST_CUSTOM_AUDIENCES usado para listar os públicos personalizados criados ou disponíveis em uma conta de anúncios. |
| `SlugListCustomConversions` | `"METAADS_LIST_CUSTOM_CONVERSIONS"` | Slug da ferramenta METAADS_LIST_CUSTOM_CONVERSIONS responsável por consultar as conversões personalizadas configuradas em uma conta de anúncios. |
| `SlugListGoverningAdRules` | `"METAADS_LIST_GOVERNING_AD_RULES"` | Constante da ferramenta METAADS_LIST_GOVERNING_AD_RULES voltada a identificar quais regras automatizadas governam uma campanha, conjunto ou anúncio. |
| `SlugListInitiatedAudienceSharingRequests` | `"METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS"` | Identificador da ferramenta METAADS_LIST_INITIATED_AUDIENCE_SHARING_REQUESTS que lista solicitações de compartilhamento de públicos iniciadas pelo negócio. |
| `SlugListLeads` | `"METAADS_LIST_LEADS"` | Slug da ferramenta METAADS_LIST_LEADS usado para consultar os cadastros de potenciais clientes coletados por um anúncio ou formulário da Meta. |
| `SlugListManagedPartnerAdsFundingSourceDetails` | `"METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS"` | Constante da ferramenta METAADS_LIST_MANAGED_PARTNER_ADS_FUNDING_SOURCE_DETAILS que busca detalhes das fontes de pagamento de anúncios de parceiros gerenciados. |
| `SlugListOwnedApps` | `"METAADS_LIST_OWNED_APPS"` | Identificador da ferramenta METAADS_LIST_OWNED_APPS voltado a listar os aplicativos de propriedade direta de um Gerenciador de Negócios. |
| `SlugListOwnedBusinesses` | `"METAADS_LIST_OWNED_BUSINESSES"` | Identificador da ferramenta METAADS_LIST_OWNED_BUSINESSES no Composio para consultar os negócios subordinados pertencentes a um Gerenciador de Negócios principal. |
| `SlugListOwnedInstagramAssets` | `"METAADS_LIST_OWNED_INSTAGRAM_ASSETS"` | Slug da ferramenta METAADS_LIST_OWNED_INSTAGRAM_ASSETS usado para listar os ativos do Instagram de propriedade direta de uma empresa. |
| `SlugListOwnedOffsiteSignalObjects` | `"METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS"` | Constante da ferramenta METAADS_LIST_OWNED_OFFSITE_SIGNAL_CONTAINER_BUSINESS_OBJECTS voltada a listar os recipientes próprios de sinais externos vinculados ao negócio. |
| `SlugListOwnedPages` | `"METAADS_LIST_OWNED_PAGES"` | Identificador da ferramenta METAADS_LIST_OWNED_PAGES que retorna as Páginas do Facebook pertencentes a um Gerenciador de Negócios. |
| `SlugListOwnedProductCatalogs` | `"METAADS_LIST_OWNED_PRODUCT_CATALOGS"` | Slug da ferramenta METAADS_LIST_OWNED_PRODUCT_CATALOGS responsável por listar os catálogos de produtos de titularidade da empresa. |
| `SlugListPendingClientAdAccounts` | `"METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS"` | Constante da ferramenta METAADS_LIST_PENDING_CLIENT_AD_ACCOUNTS usada para consultar pedidos pendentes de acesso a contas de anúncios de clientes. |
| `SlugListPendingClientApps` | `"METAADS_LIST_PENDING_CLIENT_APPS"` | Identificador da ferramenta METAADS_LIST_PENDING_CLIENT_APPS para verificar aplicativos de clientes aguardando aprovação de vínculo com o negócio. |
| `SlugListPendingClientPages` | `"METAADS_LIST_PENDING_CLIENT_PAGES"` | Slug da ferramenta METAADS_LIST_PENDING_CLIENT_PAGES que lista Páginas de clientes com solicitação de acesso ainda pendente. |
| `SlugListPendingOffsiteSignalContainers` | `"METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS"` | Constante da ferramenta METAADS_LIST_PENDING_OFFSITE_SIGNAL_CONTAINERS voltada a consultar compartilhamentos pendentes de recipientes de sinais externos. |
| `SlugListPendingOwnedAdAccounts` | `"METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS"` | Identificador da ferramenta METAADS_LIST_PENDING_OWNED_AD_ACCOUNTS que mostra contas de anúncios reivindicadas como próprias e ainda pendentes. |
| `SlugListPendingOwnedPages` | `"METAADS_LIST_PENDING_OWNED_PAGES"` | Slug da ferramenta METAADS_LIST_PENDING_OWNED_PAGES usado para listar Páginas cuja reivindicação de propriedade pelo negócio ainda não foi concluída. |
| `SlugListPendingUsers` | `"METAADS_LIST_PENDING_USERS"` | Constante da ferramenta METAADS_LIST_PENDING_USERS utilizada para consultar pessoas convidadas que ainda não aceitaram entrar no Gerenciador de Negócios. |
| `SlugListPixelAdAccounts` | `"METAADS_LIST_PIXEL_AD_ACCOUNTS"` | Identificador da ferramenta METAADS_LIST_PIXEL_AD_ACCOUNTS que traz as contas de anúncios de um negócio conectadas a um código de rastreamento. |
| `SlugListPixelSharedAccounts` | `"METAADS_LIST_PIXEL_SHARED_ACCOUNTS"` | Slug da ferramenta METAADS_LIST_PIXEL_SHARED_ACCOUNTS responsável por listar as contas de anúncios com as quais um código de rastreamento foi compartilhado. |
| `SlugListPixelSharedAgencies` | `"METAADS_LIST_PIXEL_SHARED_AGENCIES"` | Constante da ferramenta METAADS_LIST_PIXEL_SHARED_AGENCIES usada para consultar as agências parceiras que receberam acesso a um código de rastreamento. |
| `SlugListPromotablePages` | `"METAADS_LIST_PROMOTABLE_PAGES"` | Identificador da ferramenta METAADS_LIST_PROMOTABLE_PAGES que lista as Páginas liberadas para veicular anúncios em uma conta de anúncios. |
| `SlugListReceivedAudienceSharingRequests` | `"METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS"` | Slug da ferramenta METAADS_LIST_RECEIVED_AUDIENCE_SHARING_REQUESTS voltado a consultar solicitações recebidas para compartilhamento de públicos. |
| `SlugListSubscribedApps` | `"METAADS_LIST_SUBSCRIBED_APPS"` | Constante da ferramenta METAADS_LIST_SUBSCRIBED_APPS utilizada para listar os aplicativos inscritos nos eventos de uma conta de anúncios. |
| `SlugListSystemUsers` | `"METAADS_LIST_SYSTEM_USERS"` | Identificador da ferramenta METAADS_LIST_SYSTEM_USERS para consultar os usuários de sistema cadastrados no Gerenciador de Negócios. |
| `SlugListTargetingSearch` | `"METAADS_LIST_TARGETING_SEARCH"` | Slug da ferramenta METAADS_LIST_TARGETING_SEARCH usado para pesquisar interesses, comportamentos e locais disponíveis para segmentação de anúncios. |
| `SlugListTargetingSuggestions` | `"METAADS_LIST_TARGETING_SUGGESTIONS"` | Constante da ferramenta METAADS_LIST_TARGETING_SUGGESTIONS responsável por buscar sugestões de segmentação relacionadas a uma lista inicial de interesses. |
| `SlugListUserAssignedAssets` | `"METAADS_LIST_USER_ASSIGNED_ASSETS"` | Identificador da ferramenta METAADS_LIST_USER_ASSIGNED_ASSETS que lista os ativos atribuídos a um usuário empresarial ou de sistema. |
| `SlugListUserPermissions` | `"METAADS_LIST_USER_PERMISSIONS"` | Slug da ferramenta METAADS_LIST_USER_PERMISSIONS usada para conferir as permissões concedidas ou recusadas ao usuário autenticado na Meta. |
| `SlugListVideoTags` | `"METAADS_LIST_VIDEO_TAGS"` | Constante da ferramenta METAADS_LIST_VIDEO_TAGS voltada a listar as etiquetas associadas a um vídeo hospedado na Meta. |
| `SlugListVideoThumbnails` | `"METAADS_LIST_VIDEO_THUMBNAILS"` | Identificador da ferramenta METAADS_LIST_VIDEO_THUMBNAILS para consultar as imagens de miniatura disponíveis para um vídeo na Meta. |
| `SlugPreviewAdCreative` | `"METAADS_PREVIEW_AD_CREATIVE"` | Identificador da ferramenta METAADS_PREVIEW_AD_CREATIVE no Composio para gerar uma prévia visual de um criativo já salvo na conta de anúncios. |
| `SlugRemoveAdAccountAgencies` | `"METAADS_REMOVE_AD_ACCOUNT_AGENCIES"` | Slug da ferramenta METAADS_REMOVE_AD_ACCOUNT_AGENCIES utilizado para encerrar o acesso de uma agência parceira a uma conta de anúncios. |
| `SlugRemoveAdAccountAssignedUsers` | `"METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS"` | Constante da ferramenta METAADS_REMOVE_AD_ACCOUNT_ASSIGNED_USERS voltada a retirar as permissões de uma pessoa ou usuário de sistema em uma conta de anúncios. |
| `SlugRemoveAdAccountAudienceUsers` | `"METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS"` | Identificador da ferramenta METAADS_REMOVE_AD_ACCOUNT_AUDIENCE_USERS responsável por excluir contatos de todos os públicos personalizados da conta de anúncios de uma só vez. |
| `SlugRemoveAdAccountSubscribedApps` | `"METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS"` | Slug da ferramenta METAADS_REMOVE_AD_ACCOUNT_SUBSCRIBED_APPS que cancela a assinatura de um aplicativo externo para eventos de uma conta de anúncios. |
| `SlugRemoveAdSetLabels` | `"METAADS_REMOVE_AD_SET_LABELS"` | Constante da ferramenta METAADS_REMOVE_AD_SET_LABELS usada para desassociar etiquetas organizacionais de um conjunto de anúncios. |
| `SlugRemoveBusinessAdAccounts` | `"METAADS_REMOVE_BUSINESS_AD_ACCOUNTS"` | Identificador da ferramenta METAADS_REMOVE_BUSINESS_AD_ACCOUNTS que desvincula uma conta de anúncios do Gerenciador de Negócios. |
| `SlugRemoveBusinessAgencies` | `"METAADS_REMOVE_BUSINESS_AGENCIES"` | Slug da ferramenta METAADS_REMOVE_BUSINESS_AGENCIES para desfazer a relação de parceria com uma agência no Gerenciador de Negócios. |
| `SlugRemoveBusinessClients` | `"METAADS_REMOVE_BUSINESS_CLIENTS"` | Constante da ferramenta METAADS_REMOVE_BUSINESS_CLIENTS voltada a remover um negócio cliente vinculado ao Gerenciador de Negócios. |
| `SlugRemoveBusinessInstagramAccounts` | `"METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS"` | Identificador da ferramenta METAADS_REMOVE_BUSINESS_INSTAGRAM_ACCOUNTS usado para desconectar uma conta do Instagram do Gerenciador de Negócios. |
| `SlugRemoveBusinessPages` | `"METAADS_REMOVE_BUSINESS_PAGES"` | Slug da ferramenta METAADS_REMOVE_BUSINESS_PAGES que retira uma Página do Facebook do portfólio do Gerenciador de Negócios. |
| `SlugRemoveCustomAudienceUsers` | `"METAADS_REMOVE_CUSTOM_AUDIENCE_USERS"` | Constante da ferramenta METAADS_REMOVE_CUSTOM_AUDIENCE_USERS para retirar pessoas específicas de um único público personalizado. |
| `SlugRemovePixelAgencies` | `"METAADS_REMOVE_PIXEL_AGENCIES"` | Identificador da ferramenta METAADS_REMOVE_PIXEL_AGENCIES responsável por revogar o acesso de uma agência a um código de rastreamento de eventos. |
| `SlugRemoveUserBusinesses` | `"METAADS_REMOVE_USER_BUSINESSES"` | Slug da ferramenta METAADS_REMOVE_USER_BUSINESSES que desvincula um usuário de um Gerenciador de Negócios. |
| `SlugRenameAdObject` | `"METAADS_RENAME_AD_OBJECT"` | Constante da ferramenta METAADS_RENAME_AD_OBJECT utilizada para alterar o nome exibido de uma campanha, conjunto de anúncios, anúncio ou criativo. |
| `SlugReplaceCustomAudienceUsers` | `"METAADS_REPLACE_CUSTOM_AUDIENCE_USERS"` | Identificador da ferramenta METAADS_REPLACE_CUSTOM_AUDIENCE_USERS que substitui por completo a lista de pessoas de um público personalizado. |
| `SlugRevokePixelSharedAccounts` | `"METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS"` | Slug da ferramenta METAADS_REVOKE_PIXEL_SHARED_ACCOUNTS usado para encerrar o compartilhamento de um código de rastreamento com outra conta de anúncios. |
| `SlugSearchAdAccountTargeting` | `"METAADS_SEARCH_AD_ACCOUNT_TARGETING"` | Constante da ferramenta METAADS_SEARCH_AD_ACCOUNT_TARGETING para pesquisar interesses, cargos, locais e critérios de segmentação disponíveis na conta. |
| `SlugSelfCertifyWhatsAppBusiness` | `"METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS"` | Identificador da ferramenta METAADS_SELF_CERTIFY_WHATSAPP_BUSINESS voltado à autocertificação documental de um negócio cliente para uso comercial do WhatsApp. |
| `SlugSendConversionEvents` | `"METAADS_SEND_CONVERSION_EVENTS"` | Slug da ferramenta METAADS_SEND_CONVERSION_EVENTS responsável por enviar lotes de eventos de conversão do servidor para o rastreador ou conjunto de dados da Meta. |
| `SlugSetAdObjectStatus` | `"METAADS_SET_AD_OBJECT_STATUS"` | Constante da ferramenta METAADS_SET_AD_OBJECT_STATUS que ativa, pausa ou arquiva uma campanha, um conjunto de anúncios ou um anúncio. |
| `SlugShareBusinessPreverifiedNumbers` | `"METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS"` | Identificador da ferramenta METAADS_SHARE_BUSINESS_PREVERIFIED_NUMBERS usado para compartilhar um telefone pré-verificado do negócio com um parceiro. |
| `SlugShareCustomAudienceAdAccounts` | `"METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS"` | Slug da ferramenta METAADS_SHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS que libera ou substitui as contas de anúncios autorizadas a usar um público personalizado. |
| `SlugSharePixelSharedAccounts` | `"METAADS_SHARE_PIXEL_SHARED_ACCOUNTS"` | Constante da ferramenta METAADS_SHARE_PIXEL_SHARED_ACCOUNTS voltada a compartilhar um código de rastreamento com outra conta de anúncios no negócio. |
| `SlugStartAsyncInsightsReport` | `"METAADS_START_ASYNC_INSIGHTS_REPORT"` | Identificador da ferramenta METAADS_START_ASYNC_INSIGHTS_REPORT que dispara a geração assíncrona de um relatório de desempenho na Meta. |
| `SlugSubmitAdAccountAsyncAdRequestSets` | `"METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS"` | Identificador da ferramenta METAADS_SUBMIT_AD_ACCOUNT_ASYNC_AD_REQUEST_SETS no Composio para enviar um lote assíncrono de especificações de anúncios na conta. |
| `SlugSubmitAdAccountAsyncBatchRequests` | `"METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS"` | Slug da ferramenta METAADS_SUBMIT_AD_ACCOUNT_ASYNC_BATCH_REQUESTS que dispara uma fila assíncrona de chamadas em lote para a conta de anúncios. |
| `SlugSubmitBusinessAdReviewRequests` | `"METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS"` | Constante da ferramenta METAADS_SUBMIT_BUSINESS_AD_REVIEW_REQUESTS voltada ao pedido de revisão de contas de anúncios bloqueadas no Gerenciador de Negócios. |
| `SlugSubmitBusinessAudienceNetworkReport` | `"METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT"` | Identificador da ferramenta METAADS_SUBMIT_BUSINESS_AUDIENCE_NETWORK_REPORT para solicitar a geração de relatórios da rede de parceiros do negócio. |
| `SlugSubmitBusinessBMReviewRequests` | `"METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS"` | Slug da ferramenta METAADS_SUBMIT_BUSINESS_BM_REVIEW_REQUESTS utilizado para encaminhar recursos de análise para Gerenciadores de Negócios restritos. |
| `SlugSubmitCatalogItemBatch` | `"METAADS_SUBMIT_CATALOG_ITEM_BATCH"` | Constante da ferramenta METAADS_SUBMIT_CATALOG_ITEM_BATCH que envia criações, atualizações ou exclusões de itens de produto em lote para o catálogo. |
| `SlugSubscribeAdAccountSubscribedApps` | `"METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS"` | Identificador da ferramenta METAADS_SUBSCRIBE_AD_ACCOUNT_SUBSCRIBED_APPS responsável por inscrever um aplicativo para receber notificações da conta de anúncios. |
| `SlugTranslateAdAccountValueRules` | `"METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES"` | Slug da ferramenta METAADS_TRANSLATE_AD_ACCOUNT_VALUE_RULES usado para converter regras de valor da conta de anúncios para o formato esperado pela Meta. |
| `SlugUnshareCustomAudienceAdAccounts` | `"METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS"` | Constante da ferramenta METAADS_UNSHARE_CUSTOM_AUDIENCE_AD_ACCOUNTS para encerrar o compartilhamento de um público personalizado com outras contas de anúncios. |
| `SlugUpdateAdAccount` | `"METAADS_UPDATE_AD_ACCOUNT"` | Identificador da ferramenta METAADS_UPDATE_AD_ACCOUNT voltado à alteração de dados, fuso, atribuição ou teto de gastos de uma conta de anúncios. |
| `SlugUpdateAdAccountBrandSafetyFilters` | `"METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS"` | Slug da ferramenta METAADS_UPDATE_AD_ACCOUNT_BRAND_SAFETY_CONTENT_FILTER_LEVELS que ajusta os níveis de filtro de segurança de marca na conta de anúncios. |
| `SlugUpdateAdAccountControls` | `"METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS"` | Constante da ferramenta METAADS_UPDATE_AD_ACCOUNT_ACCOUNT_CONTROLS empregada para atualizar restrições de público e exclusões de posicionamentos da conta. |
| `SlugUpdateAdAccountTracking` | `"METAADS_UPDATE_AD_ACCOUNT_TRACKING"` | Identificador da ferramenta METAADS_UPDATE_AD_ACCOUNT_TRACKING que acrescenta regras de acompanhamento de eventos no nível da conta de anúncios. |
| `SlugUpdateAdCreative` | `"METAADS_UPDATE_AD_CREATIVE"` | Slug da ferramenta METAADS_UPDATE_AD_CREATIVE para renomear ou trocar o estado de um criativo já salvo na biblioteca da conta. |
| `SlugUpdateAdSetTargeting` | `"METAADS_UPDATE_AD_SET_TARGETING"` | Constante da ferramenta METAADS_UPDATE_AD_SET_TARGETING que substitui por completo a segmentação de público de um conjunto de anúncios existente. |
| `SlugUpdateAdStudy` | `"METAADS_UPDATE_AD_STUDY"` | Identificador da ferramenta METAADS_UPDATE_AD_STUDY utilizado para editar datas, células, objetivos ou participantes de um estudo de anúncios. |
| `SlugUpdateAdVideo` | `"METAADS_UPDATE_AD_VIDEO"` | Slug da ferramenta METAADS_UPDATE_AD_VIDEO que modifica título, descrição, capa, publicação ou regras de exibição de um vídeo publicitário. |
| `SlugUpdateBusiness` | `"METAADS_UPDATE_BUSINESS"` | Constante da ferramenta METAADS_UPDATE_BUSINESS voltada à atualização de nome, segmento, fuso horário, página principal ou autenticação do negócio. |
| `SlugUpdateBusinessCPASBusinessSetupConfig` | `"METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG"` | Identificador da ferramenta METAADS_UPDATE_BUSINESS_CPAS_BUSINESS_SETUP_CONFIG para configurar contas e aceite de termos em anúncios colaborativos. |
| `SlugUpdateBusinessManagedPartnerBusinessSetup` | `"METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP"` | Slug da ferramenta METAADS_UPDATE_BUSINESS_MANAGED_PARTNER_BUSINESS_SETUP que atualiza página, conta e dados de contato de um parceiro gerenciado. |
| `SlugUpdateBusinessPartnerPremiumOptions` | `"METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS"` | Constante da ferramenta METAADS_UPDATE_BUSINESS_PARTNER_PREMIUM_OPTIONS responsável por ajustar opções avançadas de compartilhamento de dados com um varejista parceiro. |
| `SlugUpdateBusinessUser` | `"METAADS_UPDATE_BUSINESS_USER"` | Identificador da ferramenta METAADS_UPDATE_BUSINESS_USER para alterar função, nome, cargo, e-mail ou permissões de uma pessoa no Gerenciador de Negócios. |
| `SlugUpdateCampaign` | `"METAADS_UPDATE_CAMPAIGN"` | Slug da ferramenta METAADS_UPDATE_CAMPAIGN usado para editar nome, estado, orçamento, estratégia de lance ou limite de gastos de uma campanha. |
| `SlugUpdateCustomAudience` | `"METAADS_UPDATE_CUSTOM_AUDIENCE"` | Constante da ferramenta METAADS_UPDATE_CUSTOM_AUDIENCE que modifica regras, retenção, nome ou origens de um público personalizado. |
| `SlugUpdateCustomConversion` | `"METAADS_UPDATE_CUSTOM_CONVERSION"` | Identificador da ferramenta METAADS_UPDATE_CUSTOM_CONVERSION para editar nome, descrição ou valor padrão de uma conversão personalizada. |
| `SlugUpdateLeadForm` | `"METAADS_UPDATE_LEAD_FORM"` | Identificador da ferramenta METAADS_UPDATE_LEAD_FORM no Composio para trocar a situação de um formulário de cadastro de clientes na Meta. |
| `SlugUpdatePixel` | `"METAADS_UPDATE_PIXEL"` | Slug da ferramenta METAADS_UPDATE_PIXEL voltado a atualizar nome, cookies primários, correspondência avançada e servidores ligados ao código de rastreamento. |
| `SlugUpdatePixelAHPConfigs` | `"METAADS_UPDATE_PIXEL_AHP_CONFIGS"` | Constante da ferramenta METAADS_UPDATE_PIXEL_AHP_CONFIGS utilizada para ligar ou desligar a configuração automática de links de aplicativo no rastreador. |
| `SlugUploadAdImage` | `"METAADS_UPLOAD_AD_IMAGE"` | Identificador da ferramenta METAADS_UPLOAD_AD_IMAGE responsável por enviar uma imagem nova para a biblioteca de mídia da conta de anúncios. |
| `SlugUploadAdVideoCaptions` | `"METAADS_UPLOAD_AD_VIDEO_CAPTIONS"` | Slug da ferramenta METAADS_UPLOAD_AD_VIDEO_CAPTIONS que envia arquivos de legenda ou remove idiomas de legenda em um vídeo publicitário. |
| `SlugUploadAdVideoThumbnails` | `"METAADS_UPLOAD_AD_VIDEO_THUMBNAILS"` | Constante da ferramenta METAADS_UPLOAD_AD_VIDEO_THUMBNAILS usada para subir uma imagem de capa para um vídeo da Página e marcá-la como principal. |
| `SlugUploadBusinessImages` | `"METAADS_UPLOAD_BUSINESS_IMAGES"` | Identificador da ferramenta METAADS_UPLOAD_BUSINESS_IMAGES voltado ao envio de imagens para uma pasta criativa do Gerenciador de Negócios. |
| `SlugUploadBusinessVideos` | `"METAADS_UPLOAD_BUSINESS_VIDEOS"` | Slug da ferramenta METAADS_UPLOAD_BUSINESS_VIDEOS que sobe vídeos completos ou em partes para uma pasta criativa do portfólio empresarial. |
| `SlugUploadCustomAudienceUsers` | `"METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS"` | Constante da ferramenta METAADS_UPLOAD_CUSTOM_AUDIENCE_USERS para incluir contatos em lotes dentro de um público personalizado já existente. |
| `SlugUpsertCatalogProduct` | `"METAADS_UPSERT_CATALOG_PRODUCT"` | Identificador da ferramenta METAADS_UPSERT_CATALOG_PRODUCT que cadastra um item novo ou atualiza um produto já listado no catálogo comercial da Meta. |
| `SlugValidateAdAccountTargeting` | `"METAADS_VALIDATE_AD_ACCOUNT_TARGETING"` | Slug da ferramenta METAADS_VALIDATE_AD_ACCOUNT_TARGETING responsável por conferir se identificadores ou nomes de segmentação continuam válidos na conta. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAccountMismatch` | O identificador de conta de anúncios informado na chamada não coincide com a conta dona do objeto retornado pela Meta. |
| `ErrActivationConfirmationRequired` | ActivateObject foi chamado com DryRun falso sem ConfirmActivation verdadeiro. Ativar campanha, conjunto de anúncios ou anúncio pode iniciar gasto real de verba e exige confirmação explícita. |
| `ErrBudgetChangeConfirmationRequired` | AdjustBudget detectou aumento de orçamento, aumento de limite de gasto, troca entre orçamento diário e vitalício ou agendamento temporário de verba sem ConfirmBudgetChange verdadeiro. |
| `ErrCurrencyMismatch` | A moeda informada em Money difere da moeda configurada na conta de anúncios consultada na Meta. |
| `ErrDeleteConfirmationRequired` | DeleteObject foi chamado sem ConfirmDelete verdadeiro. A exclusão exige confirmação explícita para evitar remoção acidental. |
| `ErrIncompleteActivationPreview` | ActivateObject não conseguiu ler todos os conjuntos de anúncios, anúncios filhos ou objetos pais (por exemplo, paginação truncada) e recusou ativar para não gastar verba sem visibilidade completa. |
| `ErrInvalidMoney` | O valor em Money é menor ou igual a zero ou ultrapassa MaxSafeMoneyUnits (2^53). |
| `ErrInvalidPhone` | O telefone informado para público personalizado não começa com '+' seguido do código do país ou está fora do intervalo de 8 a 15 dígitos do padrão E.164. |
| `ErrProviderAPI` | A Marketing API da Meta recusou a operação por permissão insuficiente, token vencido, conta restrita ou regra de anúncio. Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID. |
| `ErrRepeatedCursor` | A paginação devolveu um cursor já consultado anteriormente. O atalho interrompeu a leitura para evitar laço infinito e preservou os itens já coletados. |
| `ErrUnknownCurrency` | O código de moeda ISO-4217 não consta na tabela de deslocamentos monetários suportados pela Marketing API da Meta. |
| `ErrUnrecognizedResponse` | A ferramenta concluiu sem erro, mas devolveu um JSON em formato inesperado para o atalho. Inspecione Raw e LogID no resultado retornado. |
| `ErrUnsupportedAdSetBudgetUpdate` | AdjustBudget recebeu orçamento permanente para um conjunto de anúncios, mas o toolkit do Meta Ads no Composio aceita apenas agendamento temporário (TemporarySchedule) nesse nível. |
| `ErrWriteRejected` | A operação de escrita retornou HTTP 200, porém a Meta respondeu explicitamente com success igual a false no corpo da resposta. |
| `ErrWriteResultUncertain` | A escrita concluiu sem devolver confirmação nem o identificador esperado do objeto criado. Confira o Gerenciador de Anúncios antes de tentar de novo para evitar duplicidades. |

