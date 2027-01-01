# Referência de métodos do Mautic SDK para Go

SDK da Promovaweb para você integrar o Mautic no seu sistema desenvolvido em Go.

## Sumário

- [Assets](methods/assets.md)
  - [`Assets.All`](methods/assets.md#assetsall): Percorre todos os materiais rastreáveis para download disponíveis na biblioteca do Mautic.
  - [`Assets.BatchCreate`](methods/assets.md#assetsbatchcreate): Cadastra vários materiais para download em uma única chamada ao Mautic.
  - [`Assets.BatchDelete`](methods/assets.md#assetsbatchdelete): Exclui definitivamente os materiais para download indicados em ids.
  - [`Assets.BatchReplace`](methods/assets.md#assetsbatchreplace): Substitui integralmente via PUT os campos de vários materiais para download.
  - [`Assets.BatchUpdate`](methods/assets.md#assetsbatchupdate): Aplica ajustes parciais via PATCH em múltiplos materiais para download preservando os demais campos.
  - [`Assets.Create`](methods/assets.md#assetscreate): Registra um novo material rastreável (arquivo local já enviado em Files ou URL remota).
  - [`Assets.Delete`](methods/assets.md#assetsdelete): Apaga permanentemente um material para download pelo seu ID.
  - [`Assets.Get`](methods/assets.md#assetsget): Busca os metadados e contadores de download de um material específico.
  - [`Assets.List`](methods/assets.md#assetslist): Recupera uma página de materiais para download com filtro de busca e ordenação.
  - [`Assets.Replace`](methods/assets.md#assetsreplace): Sobrescreve totalmente um material para download via PUT (campos omitidos são apagados).
  - [`Assets.Update`](methods/assets.md#assetsupdate): Edita apenas os campos informados de um material para download via PATCH.
- [CampaignEvents](methods/campaignevents.md)
  - [`CampaignEvents.All`](methods/campaignevents.md#campaigneventsall): Itera sobre todos os nós de ação, decisão e condição cadastrados em campanhas.
  - [`CampaignEvents.BatchCreate`](methods/campaignevents.md#campaigneventsbatchcreate): Insere vários passos de campanha em uma única chamada.
  - [`CampaignEvents.BatchDelete`](methods/campaignevents.md#campaigneventsbatchdelete): Remove permanentemente os passos de campanha listados em ids.
  - [`CampaignEvents.BatchReplace`](methods/campaignevents.md#campaigneventsbatchreplace): Substitui completamente via PUT vários passos de campanha.
  - [`CampaignEvents.BatchUpdate`](methods/campaignevents.md#campaigneventsbatchupdate): Altera parcialmente múltiplos passos de campanha via PATCH.
  - [`CampaignEvents.Create`](methods/campaignevents.md#campaigneventscreate): Adiciona um novo evento (ação, decisão ou condição) de campanha.
  - [`CampaignEvents.Delete`](methods/campaignevents.md#campaigneventsdelete): Apaga de forma definitiva um evento de campanha pelo ID.
  - [`CampaignEvents.EditContactLog`](methods/campaignevents.md#campaigneventseditcontactlog): Reagenda ou altera via PUT o log de execução de um evento de campanha para um contato específico (PUT sobrescreve campos omitidos).
  - [`CampaignEvents.Get`](methods/campaignevents.md#campaigneventsget): Consulta a configuração de um passo de campanha pelo ID.
  - [`CampaignEvents.List`](methods/campaignevents.md#campaigneventslist): Lista uma página de eventos de campanha configurados na instância.
  - [`CampaignEvents.ListByCampaignAndContact`](methods/campaignevents.md#campaigneventslistbycampaignandcontact): Lista os logs de execução de eventos de um contato dentro de uma campanha específica.
  - [`CampaignEvents.ListByContact`](methods/campaignevents.md#campaigneventslistbycontact): Lista todos os logs de eventos de campanha registrados para um contato em toda a instância.
  - [`CampaignEvents.Replace`](methods/campaignevents.md#campaigneventsreplace): Substitui inteiramente um passo de campanha via PUT (campos omitidos são apagados e IDs inexistentes criam registro novo).
  - [`CampaignEvents.Update`](methods/campaignevents.md#campaigneventsupdate): Atualiza parcialmente um evento de campanha via PATCH sem limpar campos não enviados.
- [Campaigns](methods/campaigns.md)
  - [`Campaigns.AddContact`](methods/campaigns.md#campaignsaddcontact): Inscreve manualmente um contato em uma campanha. Atenção: em campanhas publicadas, pode disparar e-mails, SMS ou webhooks reais imediatamente.
  - [`Campaigns.All`](methods/campaigns.md#campaignsall): Itera por todas as campanhas de automação cadastradas na instância.
  - [`Campaigns.BatchCreate`](methods/campaigns.md#campaignsbatchcreate): Cria múltiplas campanhas de automação em uma única chamada.
  - [`Campaigns.BatchDelete`](methods/campaigns.md#campaignsbatchdelete): Apaga definitivamente todas as campanhas informadas em ids.
  - [`Campaigns.BatchReplace`](methods/campaigns.md#campaignsbatchreplace): Substitui integralmente várias campanhas via PUT (campos ausentes são zerados e IDs inexistentes criam registros).
  - [`Campaigns.BatchUpdate`](methods/campaigns.md#campaignsbatchupdate): Edita parcialmente várias campanhas via PATCH sem apagar campos omitidos.
  - [`Campaigns.Clone`](methods/campaigns.md#campaignsclone): Duplica uma campanha existente criando uma cópia independente.
  - [`Campaigns.Contacts`](methods/campaigns.md#campaignscontacts): Lista os contatos que participam atualmente de uma campanha.
  - [`Campaigns.Create`](methods/campaigns.md#campaignscreate): Cria uma nova campanha de automação com suas fontes (segmentos/formulários) e eventos.
  - [`Campaigns.Delete`](methods/campaigns.md#campaignsdelete): Remove permanentemente uma campanha pelo ID.
  - [`Campaigns.Export`](methods/campaigns.md#campaignsexport): Baixa em streaming o arquivo de exportação de uma campanha gravando direto em dst com limite de tamanho e idle timeout.
  - [`Campaigns.Get`](methods/campaigns.md#campaignsget): Busca os detalhes, eventos, formulários e segmentos ligados a uma campanha.
  - [`Campaigns.Import`](methods/campaigns.md#campaignsimport): Envia um pacote exportado de campanha via multipart/form-data para importação na instância.
  - [`Campaigns.List`](methods/campaigns.md#campaignslist): Retorna uma página de campanhas com suporte a busca, ordenação e filtro de publicadas.
  - [`Campaigns.RemoveContact`](methods/campaigns.md#campaignsremovecontact): Retira manualmente um contato de uma campanha para interromper as próximas ações agendadas.
  - [`Campaigns.Replace`](methods/campaigns.md#campaignsreplace): Substitui completamente uma campanha via PUT (zera campos não enviados e cria registro novo se o ID não existir).
  - [`Campaigns.Update`](methods/campaigns.md#campaignsupdate): Atualiza parcialmente nome, datas de publicação ou status de uma campanha via PATCH.
- [Categories](methods/categories.md)
  - [`Categories.All`](methods/categories.md#categoriesall): Percorre todas as categorias organizacionais cadastradas nos diversos módulos do Mautic.
  - [`Categories.BatchCreate`](methods/categories.md#categoriesbatchcreate): Cria várias categorias organizacionais em uma única chamada.
  - [`Categories.BatchDelete`](methods/categories.md#categoriesbatchdelete): Apaga definitivamente as categorias indicadas em ids.
  - [`Categories.BatchReplace`](methods/categories.md#categoriesbatchreplace): Substitui integralmente várias categorias via PUT.
  - [`Categories.BatchUpdate`](methods/categories.md#categoriesbatchupdate): Aplica alterações parciais via PATCH em múltiplas categorias.
  - [`Categories.Create`](methods/categories.md#categoriescreate): Cadastra uma nova categoria para agrupar e-mails, campanhas, formulários ou segmentos.
  - [`Categories.Delete`](methods/categories.md#categoriesdelete): Exclui permanentemente uma categoria pelo ID.
  - [`Categories.Get`](methods/categories.md#categoriesget): Busca título, bundle, cor e estado de publicação de uma categoria.
  - [`Categories.List`](methods/categories.md#categorieslist): Lista uma página de categorias com suporte a filtro textual.
  - [`Categories.Replace`](methods/categories.md#categoriesreplace): Substitui totalmente uma categoria via PUT (campos omitidos são limpos).
  - [`Categories.Update`](methods/categories.md#categoriesupdate): Altera parcialmente campos de uma categoria via PATCH.
- [Companies](methods/companies.md)
  - [`Companies.AddContact`](methods/companies.md#companiesaddcontact): Vincula um contato existente a uma empresa no Mautic.
  - [`Companies.All`](methods/companies.md#companiesall): Itera por todas as empresas cadastradas na base B2B do Mautic.
  - [`Companies.BatchAddContacts`](methods/companies.md#companiesbatchaddcontacts): Associa listas de contatos a várias empresas em uma única chamada em lote.
  - [`Companies.BatchCreate`](methods/companies.md#companiesbatchcreate): Cadastra várias empresas em lote em uma só requisição.
  - [`Companies.BatchDelete`](methods/companies.md#companiesbatchdelete): Exclui permanentemente as empresas indicadas em ids.
  - [`Companies.BatchReplace`](methods/companies.md#companiesbatchreplace): Substitui completamente várias empresas via PUT (campos omitidos são apagados).
  - [`Companies.BatchUpdate`](methods/companies.md#companiesbatchupdate): Atualiza parcialmente múltiplas empresas via PATCH mantendo intactos os campos não informados.
  - [`Companies.Create`](methods/companies.md#companiescreate): Cria uma nova empresa com campos padrão e campos personalizados opcionais.
  - [`Companies.Delete`](methods/companies.md#companiesdelete): Remove definitivamente uma empresa pelo ID.
  - [`Companies.Get`](methods/companies.md#companiesget): Busca todos os campos padrão e personalizados de uma empresa pelo ID.
  - [`Companies.List`](methods/companies.md#companieslist): Lista uma página de empresas com suporte a pesquisa do Mautic e ordenação.
  - [`Companies.RemoveContact`](methods/companies.md#companiesremovecontact): Desvincula um contato de uma empresa no Mautic.
  - [`Companies.Replace`](methods/companies.md#companiesreplace): Sobrescreve integralmente uma empresa via PUT (limpa campos omitidos e cria novo registro se o ID não existir).
  - [`Companies.Update`](methods/companies.md#companiesupdate): Edita parcialmente campos de uma empresa via PATCH.
- [Contacts](methods/contacts.md)
  - [`Contacts.Activity`](methods/contacts.md#contactsactivity): Consulta o histórico de eventos e interações (e-mails, páginas, formulários) de um contato.
  - [`Contacts.AddDNC`](methods/contacts.md#contactsadddnc): Inclui um contato na lista Do Not Contact (DNC) para um canal como "email" ou "sms", bloqueando novos envios.
  - [`Contacts.AddUTM`](methods/contacts.md#contactsaddutm): Anexa um registro de parâmetros UTM (origem, mídia, campanha) ao histórico do contato.
  - [`Contacts.AdjustPointGroup`](methods/contacts.md#contactsadjustpointgroup): Ajusta a pontuação de um contato em um grupo de pontos usando operador plus, minus, set, divide ou times.
  - [`Contacts.AdjustPoints`](methods/contacts.md#contactsadjustpoints): Soma ou subtrai pontos globais de um contato sem repetição automática em falha.
  - [`Contacts.All`](methods/contacts.md#contactsall): Itera sobre todos os contatos que atendem aos critérios de busca informados.
  - [`Contacts.AllActivity`](methods/contacts.md#contactsallactivity): Consulta o histórico global de atividades de todos os contatos da instância.
  - [`Contacts.BatchCreate`](methods/contacts.md#contactsbatchcreate): Cria até api_batch_max_limit (padrão 200) contatos em uma única chamada.
  - [`Contacts.BatchDelete`](methods/contacts.md#contactsbatchdelete): Exclui definitivamente todos os contatos listados em ids. Ação irreversível sem retry automático.
  - [`Contacts.BatchReplace`](methods/contacts.md#contactsbatchreplace): Substitui integralmente múltiplos contatos via PUT (apaga campos omitidos e cria novos registros se o ID não existir).
  - [`Contacts.BatchUpdate`](methods/contacts.md#contactsbatchupdate): Atualiza parcialmente vários contatos via PATCH sem apagar campos omitidos.
  - [`Contacts.Campaigns`](methods/contacts.md#contactscampaigns): Lista as campanhas de automação às quais um contato pertence.
  - [`Contacts.Companies`](methods/contacts.md#contactscompanies): Lista as empresas vinculadas a um contato.
  - [`Contacts.Create`](methods/contacts.md#contactscreate): Cria um novo contato (ou mescla automaticamente em contato existente pelo campo único configurado no Mautic, como email).
  - [`Contacts.Delete`](methods/contacts.md#contactsdelete): Exclui permanentemente um contato da base do Mautic sem repetição automática.
  - [`Contacts.Devices`](methods/contacts.md#contactsdevices): Lista os dispositivos rastreados associados a um contato.
  - [`Contacts.Get`](methods/contacts.md#contactsget): Busca todos os campos, tags, UTMs, DNC, estágio e pontos de um contato pelo ID.
  - [`Contacts.GetPointGroup`](methods/contacts.md#contactsgetpointgroup): Consulta a pontuação de um contato em um grupo de pontos específico.
  - [`Contacts.List`](methods/contacts.md#contactslist): Lista uma página de contatos aplicando expressão de busca, ordenação e paginação por offset.
  - [`Contacts.ListFields`](methods/contacts.md#contactslistfields): Lista os campos disponíveis para contatos pela rota de atalho /api/contacts/list/fields.
  - [`Contacts.ListOwners`](methods/contacts.md#contactslistowners): Lista os usuários do Mautic elegíveis para serem proprietários de contatos.
  - [`Contacts.ListPointGroups`](methods/contacts.md#contactslistpointgroups): Lista todas as pontuações por grupo registradas para um contato.
  - [`Contacts.ListSegments`](methods/contacts.md#contactslistsegments): Lista os segmentos da instância pela rota legada /api/contacts/list/segments.
  - [`Contacts.Notes`](methods/contacts.md#contactsnotes): Lista as notas internas anexadas a um contato.
  - [`Contacts.RemoveDNC`](methods/contacts.md#contactsremovednc): Retira um contato da lista Do Not Contact de um canal específico, liberando novos disparos.
  - [`Contacts.RemoveUTM`](methods/contacts.md#contactsremoveutm): Apaga permanentemente uma tag UTM específica do histórico do contato.
  - [`Contacts.Replace`](methods/contacts.md#contactsreplace): Substitui integralmente um contato via PUT (zera campos omitidos e cria novo lead se o ID não existir).
  - [`Contacts.Segments`](methods/contacts.md#contactssegments): Lista os segmentos (listas) aos quais um contato pertence.
  - [`Contacts.Update`](methods/contacts.md#contactsupdate): Atualiza parcialmente campos e tags de um contato via PATCH sem limpar campos omitidos.
- [Dashboard](methods/dashboard.md)
  - [`Dashboard.GetWidgetData`](methods/dashboard.md#dashboardgetwidgetdata): Consulta os dados numéricos ou tabulares de um widget do painel inicial do Mautic.
  - [`Dashboard.ListWidgets`](methods/dashboard.md#dashboardlistwidgets): Lista todos os tipos de widgets estatísticos disponíveis no painel da instância.
- [Devices](methods/devices.md)
  - [`Devices.All`](methods/devices.md#devicesall): Percorre todos os dispositivos rastreados registrados na instância Mautic.
  - [`Devices.BatchCreate`](methods/devices.md#devicesbatchcreate): Registra vários dispositivos de contatos em uma única requisição.
  - [`Devices.BatchDelete`](methods/devices.md#devicesbatchdelete): Apaga definitivamente os dispositivos listados em ids.
  - [`Devices.BatchReplace`](methods/devices.md#devicesbatchreplace): Substitui integralmente múltiplos registros de dispositivos via PUT.
  - [`Devices.BatchUpdate`](methods/devices.md#devicesbatchupdate): Edita parcialmente atributos de vários dispositivos via PATCH.
  - [`Devices.Create`](methods/devices.md#devicescreate): Cadastra um novo dispositivo rastreado associado a um contato.
  - [`Devices.Delete`](methods/devices.md#devicesdelete): Remove permanentemente um dispositivo rastreado pelo ID.
  - [`Devices.Get`](methods/devices.md#devicesget): Consulta categoria, sistema operacional, marca e modelo de um dispositivo.
  - [`Devices.List`](methods/devices.md#deviceslist): Lista uma página de dispositivos rastreados na instância.
  - [`Devices.Replace`](methods/devices.md#devicesreplace): Sobrescreve totalmente um dispositivo via PUT.
  - [`Devices.Update`](methods/devices.md#devicesupdate): Altera parcialmente campos de um dispositivo via PATCH.
- [DynamicContents](methods/dynamiccontents.md)
  - [`DynamicContents.All`](methods/dynamiccontents.md#dynamiccontentsall): Itera por todos os blocos de conteúdo dinâmico (DWC) configurados no Mautic.
  - [`DynamicContents.BatchCreate`](methods/dynamiccontents.md#dynamiccontentsbatchcreate): Cria vários blocos de conteúdo dinâmico (DWC) em uma chamada.
  - [`DynamicContents.BatchDelete`](methods/dynamiccontents.md#dynamiccontentsbatchdelete): Exclui definitivamente os blocos de conteúdo dinâmico listados em ids.
  - [`DynamicContents.BatchReplace`](methods/dynamiccontents.md#dynamiccontentsbatchreplace): Substitui completamente vários blocos DWC via PUT.
  - [`DynamicContents.BatchUpdate`](methods/dynamiccontents.md#dynamiccontentsbatchupdate): Altera parcialmente múltiplos blocos DWC via PATCH.
  - [`DynamicContents.Create`](methods/dynamiccontents.md#dynamiccontentscreate): Cria um novo bloco de Dynamic Web Content vinculado a um slot HTML.
  - [`DynamicContents.Delete`](methods/dynamiccontents.md#dynamiccontentsdelete): Apaga permanentemente um bloco DWC pelo ID.
  - [`DynamicContents.Get`](methods/dynamiccontents.md#dynamiccontentsget): Consulta o HTML, o nome do slot e os filtros de um bloco de conteúdo dinâmico.
  - [`DynamicContents.List`](methods/dynamiccontents.md#dynamiccontentslist): Lista uma página de blocos de conteúdo dinâmico configurados no Mautic.
  - [`DynamicContents.Replace`](methods/dynamiccontents.md#dynamiccontentsreplace): Sobrescreve totalmente um bloco DWC via PUT (campos ausentes são limpos).
  - [`DynamicContents.Update`](methods/dynamiccontents.md#dynamiccontentsupdate): Edita parcialmente um bloco de conteúdo dinâmico via PATCH.
- [Emails](methods/emails.md)
  - [`Emails.All`](methods/emails.md#emailsall): Percorre todos os templates e e-mails de segmento existentes no Mautic.
  - [`Emails.BatchCreate`](methods/emails.md#emailsbatchcreate): Cadastra vários modelos de e-mail em uma única chamada ao servidor.
  - [`Emails.BatchDelete`](methods/emails.md#emailsbatchdelete): Exclui definitivamente os e-mails listados em ids.
  - [`Emails.BatchReplace`](methods/emails.md#emailsbatchreplace): Substitui inteiramente vários e-mails via PUT (campos omitidos são apagados).
  - [`Emails.BatchUpdate`](methods/emails.md#emailsbatchupdate): Atualiza parcialmente múltiplos e-mails via PATCH mantendo HTML e segmentos não enviados.
  - [`Emails.Create`](methods/emails.md#emailscreate): Cria um novo template de e-mail ("template") ou e-mail de segmento ("list").
  - [`Emails.Delete`](methods/emails.md#emailsdelete): Remove permanentemente um e-mail pelo ID.
  - [`Emails.Get`](methods/emails.md#emailsget): Consulta assunto, HTML, texto puro, remetente e métricas de envio e leitura de um e-mail.
  - [`Emails.List`](methods/emails.md#emailslist): Lista uma página de e-mails com busca por nome ou assunto.
  - [`Emails.RecordReply`](methods/emails.md#emailsrecordreply): Registra no Mautic que o destinatário respondeu a um e-mail identificado pelo trackingHash.
  - [`Emails.Replace`](methods/emails.md#emailsreplace): Sobrescreve integralmente um e-mail via PUT (limpa campos omitidos e cria novo registro se o ID não existir).
  - [`Emails.SendBroadcast`](methods/emails.md#emailssendbroadcast): Dispara um envio em massa do e-mail de segmento para todos os contatos das listas vinculadas. Atenção: envia e-mails reais em escala, nunca repete sozinha e devolve ErrAcceptedWriteResponse se a resposta 2xx falhar na leitura.
  - [`Emails.SendToContact`](methods/emails.md#emailssendtocontact): Envia um e-mail transacional real para um contato específico, aceitando tokens personalizados e anexos. Nunca repete sozinha.
  - [`Emails.Update`](methods/emails.md#emailsupdate): Edita parcialmente assunto, HTML, remetente ou status de um e-mail via PATCH.
- [Fields](methods/fields.md)
  - [`Fields.All`](methods/fields.md#fieldsall): Itera sobre todos os campos personalizados definidos para contatos ou empresas.
  - [`Fields.BatchCreate`](methods/fields.md#fieldsbatchcreate): Cria vários campos personalizados em contatos ou empresas de uma vez.
  - [`Fields.BatchDelete`](methods/fields.md#fieldsbatchdelete): Remove permanentemente os campos personalizados listados em ids e apaga os valores salvos desses campos em todos os contatos ou empresas.
  - [`Fields.BatchReplace`](methods/fields.md#fieldsbatchreplace): Substitui inteiramente vários campos personalizados via PUT.
  - [`Fields.BatchUpdate`](methods/fields.md#fieldsbatchupdate): Aplica edições parciais via PATCH em múltiplos campos personalizados.
  - [`Fields.Create`](methods/fields.md#fieldscreate): Cria um novo campo personalizado em contatos ou empresas.
  - [`Fields.Delete`](methods/fields.md#fieldsdelete): Exclui definitivamente um campo personalizado e apaga os valores desse campo em todos os contatos ou empresas da instância.
  - [`Fields.Get`](methods/fields.md#fieldsget): Consulta tipo, grupo, alias, obrigatoriedade e opções de um campo personalizado.
  - [`Fields.List`](methods/fields.md#fieldslist): Lista uma página de definições de campos para "contact" ou "company".
  - [`Fields.Replace`](methods/fields.md#fieldsreplace): Substitui completamente um campo personalizado via PUT (campos omitidos são limpos).
  - [`Fields.Update`](methods/fields.md#fieldsupdate): Altera parcialmente rótulo, grupo, ordem ou flags de um campo personalizado via PATCH.
- [Files](methods/files.md)
  - [`Files.Delete`](methods/files.md#filesdelete): Remove permanentemente um arquivo armazenado no diretório images ou assets do Mautic.
  - [`Files.List`](methods/files.md#fileslist): Lista os nomes de arquivos existentes em "images" ou "assets", com filtro opcional por subpasta.
  - [`Files.Upload`](methods/files.md#filesupload): Envia um arquivo em streaming via multipart/form-data para "images" ou "assets".
- [Focus](methods/focus.md)
  - [`Focus.All`](methods/focus.md#focusall): Itera sobre todos os itens Focus (barras, modais e notificações) da instância.
  - [`Focus.BatchCreate`](methods/focus.md#focusbatchcreate): Cria vários widgets Focus em uma única chamada.
  - [`Focus.BatchDelete`](methods/focus.md#focusbatchdelete): Exclui definitivamente os widgets Focus listados em ids.
  - [`Focus.BatchReplace`](methods/focus.md#focusbatchreplace): Substitui integralmente múltiplos widgets Focus via PUT.
  - [`Focus.BatchUpdate`](methods/focus.md#focusbatchupdate): Atualiza parcialmente vários widgets Focus via PATCH.
  - [`Focus.Create`](methods/focus.md#focuscreate): Cria um novo widget Focus (tipo form, notice ou link; estilo bar, modal, notification ou page).
  - [`Focus.Delete`](methods/focus.md#focusdelete): Apaga permanentemente um widget Focus pelo ID.
  - [`Focus.GenerateJS`](methods/focus.md#focusgeneratejs): Gera o trecho JavaScript incorporável para exibir um widget Focus em páginas externas.
  - [`Focus.Get`](methods/focus.md#focusget): Consulta estilo, tipo, URL alvo e propriedades de um widget Focus.
  - [`Focus.List`](methods/focus.md#focuslist): Lista uma página de widgets Focus com filtros de busca.
  - [`Focus.Replace`](methods/focus.md#focusreplace): Sobrescreve integralmente um widget Focus via PUT.
  - [`Focus.Update`](methods/focus.md#focusupdate): Edita parcialmente campos de um widget Focus via PATCH.
- [Forms](methods/forms.md)
  - [`Forms.All`](methods/forms.md#formsall): Itera por todos os formulários de captura (standalone ou de campanha) do Mautic.
  - [`Forms.BatchCreate`](methods/forms.md#formsbatchcreate): Cria vários formulários de captura em uma só chamada.
  - [`Forms.BatchDelete`](methods/forms.md#formsbatchdelete): Apaga definitivamente os formulários listados em ids.
  - [`Forms.BatchReplace`](methods/forms.md#formsbatchreplace): Substitui integralmente vários formulários via PUT.
  - [`Forms.BatchUpdate`](methods/forms.md#formsbatchupdate): Altera parcialmente múltiplos formulários via PATCH preservando campos e ações não enviados.
  - [`Forms.Create`](methods/forms.md#formscreate): Cria um novo formulário com seus campos, mapeamentos e ações pós-envio.
  - [`Forms.Delete`](methods/forms.md#formsdelete): Exclui permanentemente um formulário pelo ID.
  - [`Forms.DeleteActions`](methods/forms.md#formsdeleteactions): Remove permanentemente as ações pós-envio indicadas de um formulário.
  - [`Forms.DeleteFields`](methods/forms.md#formsdeletefields): Remove permanentemente os campos indicados de um formulário.
  - [`Forms.Get`](methods/forms.md#formsget): Consulta estrutura, campos, ações e modo quiosque de um formulário pelo ID.
  - [`Forms.GetSubmission`](methods/forms.md#formsgetsubmission): Busca uma submissão específica de formulário com IP, data, contato e respostas preenchidas.
  - [`Forms.List`](methods/forms.md#formslist): Lista uma página de formulários configurados no Mautic.
  - [`Forms.ListSubmissions`](methods/forms.md#formslistsubmissions): Lista as submissões registradas para um formulário com paginação e filtro.
  - [`Forms.ListSubmissionsByContact`](methods/forms.md#formslistsubmissionsbycontact): Lista todas as submissões feitas por um contato específico em um formulário.
  - [`Forms.Replace`](methods/forms.md#formsreplace): Sobrescreve totalmente um formulário via PUT (zera campos omitidos e cria novo registro se o ID não existir).
  - [`Forms.Update`](methods/forms.md#formsupdate): Atualiza parcialmente nome, comportamento pós-envio ou publicação de um formulário via PATCH.
- [Messages](methods/messages.md)
  - [`Messages.All`](methods/messages.md#messagesall): Percorre todas as mensagens de marketing multicanal cadastradas no Mautic.
  - [`Messages.BatchCreate`](methods/messages.md#messagesbatchcreate): Cadastra várias mensagens de marketing multicanal em uma única requisição.
  - [`Messages.BatchDelete`](methods/messages.md#messagesbatchdelete): Exclui definitivamente as mensagens multicanal listadas em ids.
  - [`Messages.BatchReplace`](methods/messages.md#messagesbatchreplace): Substitui integralmente várias mensagens multicanal via PUT.
  - [`Messages.BatchUpdate`](methods/messages.md#messagesbatchupdate): Edita parcialmente múltiplas mensagens multicanal via PATCH.
  - [`Messages.Create`](methods/messages.md#messagescreate): Cria uma nova mensagem de marketing multicanal vinculando canais como e-mail e SMS.
  - [`Messages.Delete`](methods/messages.md#messagesdelete): Remove permanentemente uma mensagem multicanal pelo ID.
  - [`Messages.Get`](methods/messages.md#messagesget): Consulta nome, descrição e canais habilitados de uma mensagem de marketing.
  - [`Messages.List`](methods/messages.md#messageslist): Lista uma página de mensagens de marketing multicanal.
  - [`Messages.Replace`](methods/messages.md#messagesreplace): Sobrescreve integralmente uma mensagem multicanal via PUT.
  - [`Messages.Update`](methods/messages.md#messagesupdate): Atualiza parcialmente uma mensagem multicanal via PATCH.
- [Notes](methods/notes.md)
  - [`Notes.All`](methods/notes.md#notesall): Percorre todas as anotações internas registradas em contatos da instância.
  - [`Notes.BatchCreate`](methods/notes.md#notesbatchcreate): Registra várias anotações vinculadas a contatos em uma única chamada.
  - [`Notes.BatchDelete`](methods/notes.md#notesbatchdelete): Apaga definitivamente as anotações indicadas em ids.
  - [`Notes.BatchReplace`](methods/notes.md#notesbatchreplace): Substitui integralmente várias anotações via PUT.
  - [`Notes.BatchUpdate`](methods/notes.md#notesbatchupdate): Edita parcialmente múltiplas anotações via PATCH.
  - [`Notes.Create`](methods/notes.md#notescreate): Adiciona uma anotação (general, email, call ou meeting) ao histórico de um contato.
  - [`Notes.Delete`](methods/notes.md#notesdelete): Exclui permanentemente uma anotação pelo ID.
  - [`Notes.Get`](methods/notes.md#notesget): Busca conteúdo, tipo, data e contato associado de uma anotação.
  - [`Notes.List`](methods/notes.md#noteslist): Lista uma página de anotações registradas na instância.
  - [`Notes.Replace`](methods/notes.md#notesreplace): Sobrescreve integralmente uma anotação via PUT.
  - [`Notes.Update`](methods/notes.md#notesupdate): Altera parcialmente o texto ou tipo de uma anotação via PATCH.
- [Notifications](methods/notifications.md)
  - [`Notifications.All`](methods/notifications.md#notificationsall): Itera por todas as notificações push web e mobile cadastradas na instância.
  - [`Notifications.BatchCreate`](methods/notifications.md#notificationsbatchcreate): Cadastra várias notificações push em uma única chamada.
  - [`Notifications.BatchDelete`](methods/notifications.md#notificationsbatchdelete): Remove permanentemente as notificações push listadas em ids.
  - [`Notifications.BatchReplace`](methods/notifications.md#notificationsbatchreplace): Substitui integralmente várias notificações push via PUT.
  - [`Notifications.BatchUpdate`](methods/notifications.md#notificationsbatchupdate): Atualiza parcialmente múltiplas notificações push via PATCH.
  - [`Notifications.Create`](methods/notifications.md#notificationscreate): Cria uma nova notificação push web ou mobile com título, mensagem e URL de destino.
  - [`Notifications.Delete`](methods/notifications.md#notificationsdelete): Exclui definitivamente uma notificação push pelo ID.
  - [`Notifications.Get`](methods/notifications.md#notificationsget): Consulta título, mensagem, URL e contadores de envio e leitura de uma notificação push.
  - [`Notifications.List`](methods/notifications.md#notificationslist): Lista uma página de notificações push cadastradas na instância.
  - [`Notifications.Replace`](methods/notifications.md#notificationsreplace): Sobrescreve totalmente uma notificação push via PUT.
  - [`Notifications.Update`](methods/notifications.md#notificationsupdate): Edita parcialmente uma notificação push via PATCH.
- [Pages](methods/pages.md)
  - [`Pages.All`](methods/pages.md#pagesall): Percorre todas as landing pages criadas no Mautic.
  - [`Pages.BatchCreate`](methods/pages.md#pagesbatchcreate): Cria várias landing pages em uma única chamada.
  - [`Pages.BatchDelete`](methods/pages.md#pagesbatchdelete): Apaga definitivamente as landing pages listadas em ids.
  - [`Pages.BatchReplace`](methods/pages.md#pagesbatchreplace): Substitui integralmente várias landing pages via PUT.
  - [`Pages.BatchUpdate`](methods/pages.md#pagesbatchupdate): Atualiza parcialmente múltiplas landing pages via PATCH.
  - [`Pages.Create`](methods/pages.md#pagescreate): Cria uma nova landing page hospedada no Mautic com HTML, slug e tema.
  - [`Pages.Delete`](methods/pages.md#pagesdelete): Remove permanentemente uma landing page pelo ID.
  - [`Pages.Get`](methods/pages.md#pagesget): Consulta HTML, slug, idioma e contadores Hits e UniqueHits de uma landing page.
  - [`Pages.List`](methods/pages.md#pageslist): Lista uma página de landing pages com suporte a busca e ordenação.
  - [`Pages.Replace`](methods/pages.md#pagesreplace): Sobrescreve integralmente uma landing page via PUT.
  - [`Pages.Update`](methods/pages.md#pagesupdate): Altera parcialmente título, HTML ou publicação de uma landing page via PATCH.
- [PointGroups](methods/pointgroups.md)
  - [`PointGroups.All`](methods/pointgroups.md#pointgroupsall): Percorre todos os grupos independentes de pontuação (multi-score) configurados na instância.
  - [`PointGroups.BatchCreate`](methods/pointgroups.md#pointgroupsbatchcreate): Cadastra vários grupos de pontuação em uma única requisição.
  - [`PointGroups.BatchDelete`](methods/pointgroups.md#pointgroupsbatchdelete): Remove permanentemente os grupos de pontuação indicados em ids.
  - [`PointGroups.BatchReplace`](methods/pointgroups.md#pointgroupsbatchreplace): Substitui inteiramente vários grupos de pontuação via PUT.
  - [`PointGroups.BatchUpdate`](methods/pointgroups.md#pointgroupsbatchupdate): Edita parcialmente múltiplos grupos de pontuação via PATCH.
  - [`PointGroups.Create`](methods/pointgroups.md#pointgroupscreate): Cria um novo grupo de pontuação independente para qualificação de leads.
  - [`PointGroups.Delete`](methods/pointgroups.md#pointgroupsdelete): Exclui definitivamente um grupo de pontuação pelo ID.
  - [`PointGroups.Get`](methods/pointgroups.md#pointgroupsget): Consulta nome, descrição e estado de publicação de um grupo de pontos.
  - [`PointGroups.List`](methods/pointgroups.md#pointgroupslist): Lista uma página de grupos de pontuação configurados.
  - [`PointGroups.Replace`](methods/pointgroups.md#pointgroupsreplace): Sobrescreve integralmente um grupo de pontos via PUT (campos omitidos são limpos e IDs inexistentes criam registro novo).
  - [`PointGroups.Update`](methods/pointgroups.md#pointgroupsupdate): Atualiza parcialmente um grupo de pontuação via PATCH.
- [PointInsights](methods/pointinsights.md)
  - [`PointInsights.All`](methods/pointinsights.md#pointinsightsall): Itera sobre todos os registros de insights de pontuação da instância.
  - [`PointInsights.BatchCreate`](methods/pointinsights.md#pointinsightsbatchcreate): Cria vários recursos de insights de pontuação em uma só requisição.
  - [`PointInsights.BatchDelete`](methods/pointinsights.md#pointinsightsbatchdelete): Apaga definitivamente os insights de pontuação listados em ids.
  - [`PointInsights.BatchReplace`](methods/pointinsights.md#pointinsightsbatchreplace): Substitui completamente vários insights de pontuação via PUT.
  - [`PointInsights.BatchUpdate`](methods/pointinsights.md#pointinsightsbatchupdate): Atualiza parcialmente múltiplos insights de pontuação via PATCH.
  - [`PointInsights.Create`](methods/pointinsights.md#pointinsightscreate): Cria um novo recurso de insight de pontuação.
  - [`PointInsights.Delete`](methods/pointinsights.md#pointinsightsdelete): Exclui permanentemente um insight de pontuação pelo ID.
  - [`PointInsights.Get`](methods/pointinsights.md#pointinsightsget): Consulta nome, descrição e status de um insight de pontuação.
  - [`PointInsights.List`](methods/pointinsights.md#pointinsightslist): Lista uma página de insights de pontuação configurados.
  - [`PointInsights.Replace`](methods/pointinsights.md#pointinsightsreplace): Sobrescreve integralmente um insight de pontuação via PUT.
  - [`PointInsights.Update`](methods/pointinsights.md#pointinsightsupdate): Altera parcialmente um insight de pontuação via PATCH.
- [PointTriggers](methods/pointtriggers.md)
  - [`PointTriggers.All`](methods/pointtriggers.md#pointtriggersall): Percorre todos os gatilhos de limiar de pontos configurados no Mautic.
  - [`PointTriggers.BatchCreate`](methods/pointtriggers.md#pointtriggersbatchcreate): Cadastra vários gatilhos de pontos em uma única requisição.
  - [`PointTriggers.BatchDelete`](methods/pointtriggers.md#pointtriggersbatchdelete): Apaga definitivamente os gatilhos de pontos indicados em ids.
  - [`PointTriggers.BatchReplace`](methods/pointtriggers.md#pointtriggersbatchreplace): Substitui inteiramente vários gatilhos de pontos via PUT.
  - [`PointTriggers.BatchUpdate`](methods/pointtriggers.md#pointtriggersbatchupdate): Altera parcialmente múltiplos gatilhos de pontos via PATCH.
  - [`PointTriggers.Create`](methods/pointtriggers.md#pointtriggerscreate): Cria um novo gatilho disparado quando o contato alcança a pontuação mínima definida.
  - [`PointTriggers.Delete`](methods/pointtriggers.md#pointtriggersdelete): Remove permanentemente um gatilho de pontos pelo ID.
  - [`PointTriggers.DeleteEvents`](methods/pointtriggers.md#pointtriggersdeleteevents): Exclui definitivamente eventos específicos anexados a um gatilho de pontos.
  - [`PointTriggers.EventTypes`](methods/pointtriggers.md#pointtriggerseventtypes): Lista os tipos de eventos aceitos dentro de gatilhos de pontos na instância.
  - [`PointTriggers.Get`](methods/pointtriggers.md#pointtriggersget): Consulta limiar de pontos, cor do selo e eventos de um gatilho.
  - [`PointTriggers.List`](methods/pointtriggers.md#pointtriggerslist): Lista uma página de gatilhos de pontos configurados.
  - [`PointTriggers.Replace`](methods/pointtriggers.md#pointtriggersreplace): Sobrescreve integralmente um gatilho de pontos via PUT (campos omitidos são limpos).
  - [`PointTriggers.Update`](methods/pointtriggers.md#pointtriggersupdate): Edita parcialmente o limiar, cor ou status de um gatilho de pontos via PATCH.
- [Points](methods/points.md)
  - [`Points.ActionTypes`](methods/points.md#pointsactiontypes): Lista todos os tipos de ações de pontuação disponíveis na instância (como "email.open" ou "page.hit").
  - [`Points.All`](methods/points.md#pointsall): Percorre todas as regras de pontuação configuradas na instância.
  - [`Points.BatchCreate`](methods/points.md#pointsbatchcreate): Cadastra várias regras de pontuação em uma única chamada.
  - [`Points.BatchDelete`](methods/points.md#pointsbatchdelete): Apaga definitivamente as ações de pontuação indicadas em ids.
  - [`Points.BatchReplace`](methods/points.md#pointsbatchreplace): Substitui integralmente várias regras de pontuação via PUT.
  - [`Points.BatchUpdate`](methods/points.md#pointsbatchupdate): Edita parcialmente múltiplas ações de pontuação via PATCH.
  - [`Points.Create`](methods/points.md#pointscreate): Cria uma nova ação de pontuação que soma ou subtrai pontos quando um evento ocorre.
  - [`Points.Delete`](methods/points.md#pointsdelete): Exclui permanentemente uma ação de pontuação pelo ID.
  - [`Points.Get`](methods/points.md#pointsget): Consulta tipo, delta, repetibilidade e grupo de uma ação de pontuação.
  - [`Points.List`](methods/points.md#pointslist): Lista uma página de regras de pontuação cadastradas.
  - [`Points.Replace`](methods/points.md#pointsreplace): Sobrescreve totalmente uma ação de pontuação via PUT (limpa campos omitidos e cria novo registro se o ID não existir).
  - [`Points.Update`](methods/points.md#pointsupdate): Altera parcialmente o peso, nome ou publicação de uma ação de pontuação via PATCH.
- [Projects](methods/projects.md)
  - [`Projects.All`](methods/projects.md#projectsall): Itera sobre todos os projetos organizacionais do Mautic 7+.
  - [`Projects.BatchCreate`](methods/projects.md#projectsbatchcreate): Cria vários projetos do Mautic 7+ em uma única chamada.
  - [`Projects.BatchDelete`](methods/projects.md#projectsbatchdelete): Apaga definitivamente os projetos listados em ids.
  - [`Projects.BatchReplace`](methods/projects.md#projectsbatchreplace): Substitui integralmente múltiplos projetos via PUT.
  - [`Projects.BatchUpdate`](methods/projects.md#projectsbatchupdate): Edita parcialmente vários projetos via PATCH.
  - [`Projects.Create`](methods/projects.md#projectscreate): Cria um novo projeto no Mautic 7+ para agrupar entidades relacionadas.
  - [`Projects.Delete`](methods/projects.md#projectsdelete): Remove permanentemente um projeto pelo ID.
  - [`Projects.Get`](methods/projects.md#projectsget): Consulta nome, descrição e propriedades de um projeto.
  - [`Projects.List`](methods/projects.md#projectslist): Lista uma página de projetos cadastrados no Mautic 7+.
  - [`Projects.Replace`](methods/projects.md#projectsreplace): Sobrescreve integralmente um projeto via PUT.
  - [`Projects.Update`](methods/projects.md#projectsupdate): Altera parcialmente nome ou descrição de um projeto via PATCH.
- [Reports](methods/reports.md)
  - [`Reports.All`](methods/reports.md#reportsall): Percorre todas as definições de relatórios personalizados cadastrados na instância.
  - [`Reports.BatchCreate`](methods/reports.md#reportsbatchcreate): Cadastra vários relatórios personalizados em uma chamada.
  - [`Reports.BatchDelete`](methods/reports.md#reportsbatchdelete): Apaga definitivamente os relatórios listados em ids.
  - [`Reports.BatchReplace`](methods/reports.md#reportsbatchreplace): Substitui inteiramente vários relatórios via PUT.
  - [`Reports.BatchUpdate`](methods/reports.md#reportsbatchupdate): Atualiza parcialmente múltiplos relatórios via PATCH.
  - [`Reports.Create`](methods/reports.md#reportscreate): Cria um novo relatório personalizado escolhendo fonte de dados, colunas e filtros.
  - [`Reports.Delete`](methods/reports.md#reportsdelete): Exclui permanentemente um relatório pelo ID.
  - [`Reports.Get`](methods/reports.md#reportsget): Busca a definição e os dados de um relatório com intervalo opcional de datas e paginação.
  - [`Reports.List`](methods/reports.md#reportslist): Lista uma página de relatórios configurados na instância.
  - [`Reports.Replace`](methods/reports.md#reportsreplace): Sobrescreve integralmente um relatório via PUT.
  - [`Reports.Update`](methods/reports.md#reportsupdate): Edita parcialmente nome, colunas ou publicação de um relatório via PATCH.
- [Roles](methods/roles.md)
  - [`Roles.All`](methods/roles.md#rolesall): Percorre todos os papéis de controle de acesso configurados no Mautic.
  - [`Roles.BatchCreate`](methods/roles.md#rolesbatchcreate): Cadastra vários papéis de acesso em uma só requisição.
  - [`Roles.BatchDelete`](methods/roles.md#rolesbatchdelete): Exclui definitivamente os papéis de acesso listados em ids.
  - [`Roles.BatchReplace`](methods/roles.md#rolesbatchreplace): Substitui inteiramente vários papéis de acesso via PUT.
  - [`Roles.BatchUpdate`](methods/roles.md#rolesbatchupdate): Atualiza parcialmente múltiplos papéis de acesso via PATCH.
  - [`Roles.Create`](methods/roles.md#rolescreate): Cria um novo papel de acesso administrativo com mapa de permissões.
  - [`Roles.Delete`](methods/roles.md#rolesdelete): Remove permanentemente um papel de acesso pelo ID.
  - [`Roles.Get`](methods/roles.md#rolesget): Consulta flag IsAdmin e o mapa bruto de permissões de um papel.
  - [`Roles.List`](methods/roles.md#roleslist): Lista uma página de papéis de controle de acesso.
  - [`Roles.Replace`](methods/roles.md#rolesreplace): Sobrescreve integralmente um papel de acesso via PUT.
  - [`Roles.Update`](methods/roles.md#rolesupdate): Altera parcialmente nome, descrição ou permissões de um papel via PATCH.
- [SMSes](methods/smses.md)
  - [`SMSes.All`](methods/smses.md#smsesall): Percorre todos os templates de SMS cadastrados na instância Mautic.
  - [`SMSes.BatchCreate`](methods/smses.md#smsesbatchcreate): Cadastra vários modelos de SMS em uma única chamada.
  - [`SMSes.BatchDelete`](methods/smses.md#smsesbatchdelete): Apaga definitivamente os modelos de SMS listados em ids.
  - [`SMSes.BatchReplace`](methods/smses.md#smsesbatchreplace): Substitui integralmente vários modelos de SMS via PUT.
  - [`SMSes.BatchUpdate`](methods/smses.md#smsesbatchupdate): Atualiza parcialmente múltiplos modelos de SMS via PATCH.
  - [`SMSes.Create`](methods/smses.md#smsescreate): Cria um novo template de mensagem SMS no Mautic.
  - [`SMSes.Delete`](methods/smses.md#smsesdelete): Exclui permanentemente um template de SMS pelo ID.
  - [`SMSes.Get`](methods/smses.md#smsesget): Consulta texto, tipo, idioma e contador SentCount de um modelo de SMS.
  - [`SMSes.List`](methods/smses.md#smseslist): Lista uma página de templates de SMS cadastrados.
  - [`SMSes.Replace`](methods/smses.md#smsesreplace): Sobrescreve integralmente um modelo de SMS via PUT.
  - [`SMSes.SendToContact`](methods/smses.md#smsessendtocontact): Envia um SMS real ao telefone de um contato (apesar de usar HTTP GET no Mautic, causa envio real e nunca repete nem segue redirecionamentos).
  - [`SMSes.Update`](methods/smses.md#smsesupdate): Edita parcialmente texto, idioma ou publicação de um modelo de SMS via PATCH.
- [Segments](methods/segments.md)
  - [`Segments.AddContact`](methods/segments.md#segmentsaddcontact): Adiciona manualmente um contato a um segmento (lista) do Mautic.
  - [`Segments.AddContacts`](methods/segments.md#segmentsaddcontacts): Inclui múltiplos contatos em um segmento de uma só vez.
  - [`Segments.All`](methods/segments.md#segmentsall): Percorre todos os segmentos (listas) dinâmicos e manuais cadastrados na instância.
  - [`Segments.BatchCreate`](methods/segments.md#segmentsbatchcreate): Cria vários segmentos de contatos em uma chamada.
  - [`Segments.BatchDelete`](methods/segments.md#segmentsbatchdelete): Apaga definitivamente os segmentos listados em ids.
  - [`Segments.BatchReplace`](methods/segments.md#segmentsbatchreplace): Substitui inteiramente vários segmentos via PUT (limpa campos omitidos e cria registros se IDs não existirem).
  - [`Segments.BatchUpdate`](methods/segments.md#segmentsbatchupdate): Edita parcialmente múltiplos segmentos via PATCH sem perder filtros existentes.
  - [`Segments.Create`](methods/segments.md#segmentscreate): Cria um novo segmento manual ou dinâmico com regras de filtro.
  - [`Segments.Delete`](methods/segments.md#segmentsdelete): Remove permanentemente um segmento pelo ID.
  - [`Segments.Get`](methods/segments.md#segmentsget): Consulta alias, nome público, visibilidade na central de preferências e filtros de um segmento.
  - [`Segments.List`](methods/segments.md#segmentslist): Lista uma página de segmentos com suporte a pesquisa e ordenação.
  - [`Segments.RemoveContact`](methods/segments.md#segmentsremovecontact): Retira manualmente um contato de um segmento.
  - [`Segments.Replace`](methods/segments.md#segmentsreplace): Sobrescreve totalmente um segmento via PUT (campos omitidos são limpos e IDs inexistentes criam novo registro).
  - [`Segments.Update`](methods/segments.md#segmentsupdate): Edita parcialmente nome, visibilidade ou filtros de um segmento via PATCH.
- [Stages](methods/stages.md)
  - [`Stages.AddContact`](methods/stages.md#stagesaddcontact): Move um contato para um estágio do ciclo de vida do funil.
  - [`Stages.All`](methods/stages.md#stagesall): Percorre todos os estágios do ciclo de vida cadastrados na instância.
  - [`Stages.BatchCreate`](methods/stages.md#stagesbatchcreate): Cadastra vários estágios do funil de vida em uma única chamada.
  - [`Stages.BatchDelete`](methods/stages.md#stagesbatchdelete): Apaga definitivamente os estágios listados em ids.
  - [`Stages.BatchReplace`](methods/stages.md#stagesbatchreplace): Substitui inteiramente vários estágios do funil via PUT.
  - [`Stages.BatchUpdate`](methods/stages.md#stagesbatchupdate): Altera parcialmente múltiplos estágios via PATCH.
  - [`Stages.Create`](methods/stages.md#stagescreate): Cria um novo estágio de ciclo de vida com nome e peso numérico.
  - [`Stages.Delete`](methods/stages.md#stagesdelete): Remove permanentemente um estágio pelo ID.
  - [`Stages.Get`](methods/stages.md#stagesget): Consulta nome, peso e status de publicação de um estágio.
  - [`Stages.List`](methods/stages.md#stageslist): Lista uma página de estágios configurados no Mautic.
  - [`Stages.RemoveContact`](methods/stages.md#stagesremovecontact): Retira um contato de um estágio específico.
  - [`Stages.Replace`](methods/stages.md#stagesreplace): Sobrescreve integralmente um estágio via PUT.
  - [`Stages.Update`](methods/stages.md#stagesupdate): Edita parcialmente nome ou peso de um estágio via PATCH.
- [Stats](methods/stats.md)
  - [`Stats.GetTable`](methods/stats.md#statsgettable): Consulta linhas diretamente de uma tabela interna de estatísticas do Mautic (como email_stats ou page_hits).
  - [`Stats.ListTables`](methods/stats.md#statslisttables): Lista todas as tabelas de estatísticas consultáveis via API e suas colunas disponíveis.
- [Tags](methods/tags.md)
  - [`Tags.All`](methods/tags.md#tagsall): Percorre todas as etiquetas (tags) cadastradas na instância.
  - [`Tags.BatchCreate`](methods/tags.md#tagsbatchcreate): Cadastra várias tags de contato em uma única requisição.
  - [`Tags.BatchDelete`](methods/tags.md#tagsbatchdelete): Apaga definitivamente as tags listadas em ids.
  - [`Tags.BatchReplace`](methods/tags.md#tagsbatchreplace): Substitui inteiramente várias tags via PUT (campos omitidos são limpos e IDs inexistentes criam registros).
  - [`Tags.BatchUpdate`](methods/tags.md#tagsbatchupdate): Edita parcialmente múltiplas tags via PATCH.
  - [`Tags.Create`](methods/tags.md#tagscreate): Cria uma nova tag de contato com nome e descrição opcional.
  - [`Tags.Delete`](methods/tags.md#tagsdelete): Remove permanentemente uma tag pelo ID.
  - [`Tags.Get`](methods/tags.md#tagsget): Consulta rótulo e descrição de uma tag pelo ID.
  - [`Tags.List`](methods/tags.md#tagslist): Lista uma página de tags cadastradas na instância.
  - [`Tags.Replace`](methods/tags.md#tagsreplace): Sobrescreve integralmente uma tag via PUT (limpa descrição omitida e cria nova tag se o ID não existir).
  - [`Tags.Update`](methods/tags.md#tagsupdate): Altera parcialmente nome ou descrição de uma tag via PATCH.
- [Themes](methods/themes.md)
  - [`Themes.Delete`](methods/themes.md#themesdelete): Exclui definitivamente um tema visual instalado na instância Mautic.
  - [`Themes.Download`](methods/themes.md#themesdownload): Baixa em streaming o pacote ZIP de um tema instalado gravando diretamente em dst.
  - [`Themes.List`](methods/themes.md#themeslist): Lista todos os temas visuais instalados e seus metadados na instância.
  - [`Themes.Upload`](methods/themes.md#themesupload): Instala um tema visual enviando o arquivo ZIP via multipart/form-data.
- [Tracker](methods/tracker.md)
  - [`Tracker.DynamicContent`](methods/tracker.md#trackerdynamiccontent): Solicita o HTML personalizado de um slot de Dynamic Web Content (GET /dwc/{slotAlias}) para a sessão do visitante.
  - [`Tracker.GetContact`](methods/tracker.md#trackergetcontact): Consulta em GET /mtc qual contato e dispositivo o Mautic reconhece para a sessão atual.
  - [`Tracker.Identify`](methods/tracker.md#trackeridentify): Identifica ou atualiza um visitante em POST /mtc/event usando campos marcados como publicamente atualizáveis no Mautic.
  - [`Tracker.ResolveRedirect`](methods/tracker.md#trackerresolveredirect): Consulta um link rastreado GET /r/{redirectID} e devolve o destino do redirecionamento 3xx sem segui-lo automaticamente.
  - [`Tracker.SubmitForm`](methods/tracker.md#trackersubmitform): Envia uma submissão pública de formulário para POST /form/submit?ajax=1 sem precisar de credenciais REST.
  - [`Tracker.TrackEmailOpen`](methods/tracker.md#trackertrackemailopen): Aciona o pixel de abertura de e-mail GET /email/{idHash}.gif para registrar leitura de mensagem.
  - [`Tracker.TrackPageView`](methods/tracker.md#trackertrackpageview): Registra uma visualização de página ou evento do visitante via POST /mtc/event atualizando os cookies da sessão.
  - [`Tracker.TrackPixel`](methods/tracker.md#trackertrackpixel): Registra uma visualização de página pelo pixel legado GET /mtracking.gif (com suporte opcional ao parâmetro codificado "d").
- [Tweets](methods/tweets.md)
  - [`Tweets.All`](methods/tweets.md#tweetsall): Percorre todos os tweets cadastrados no módulo social do Mautic.
  - [`Tweets.BatchCreate`](methods/tweets.md#tweetsbatchcreate): Cadastra vários tweets na biblioteca social em uma só chamada.
  - [`Tweets.BatchDelete`](methods/tweets.md#tweetsbatchdelete): Apaga definitivamente os tweets listados em ids.
  - [`Tweets.BatchReplace`](methods/tweets.md#tweetsbatchreplace): Substitui inteiramente vários tweets via PUT.
  - [`Tweets.BatchUpdate`](methods/tweets.md#tweetsbatchupdate): Edita parcialmente múltiplos tweets via PATCH.
  - [`Tweets.Create`](methods/tweets.md#tweetscreate): Cria um novo recurso de tweet na biblioteca social do Mautic.
  - [`Tweets.Delete`](methods/tweets.md#tweetsdelete): Remove permanentemente um tweet pelo ID.
  - [`Tweets.Get`](methods/tweets.md#tweetsget): Consulta texto, status de publicação e contagem SentCount de um tweet.
  - [`Tweets.List`](methods/tweets.md#tweetslist): Lista uma página de tweets cadastrados na instância.
  - [`Tweets.Replace`](methods/tweets.md#tweetsreplace): Sobrescreve integralmente um tweet via PUT.
  - [`Tweets.Update`](methods/tweets.md#tweetsupdate): Edita parcialmente texto ou publicação de um tweet via PATCH.
- [Users](methods/users.md)
  - [`Users.All`](methods/users.md#usersall): Percorre todos os usuários administrativos cadastrados na instância Mautic.
  - [`Users.BatchCreate`](methods/users.md#usersbatchcreate): Cria vários usuários administrativos em uma só chamada.
  - [`Users.BatchDelete`](methods/users.md#usersbatchdelete): Apaga definitivamente os usuários listados em ids.
  - [`Users.BatchReplace`](methods/users.md#usersbatchreplace): Substitui inteiramente vários usuários administrativos via PUT.
  - [`Users.BatchUpdate`](methods/users.md#usersbatchupdate): Atualiza parcialmente múltiplos usuários administrativos via PATCH.
  - [`Users.Create`](methods/users.md#userscreate): Cria um novo usuário administrativo no Mautic com senha protegida em Secret.
  - [`Users.Delete`](methods/users.md#usersdelete): Remove permanentemente um usuário administrativo pelo ID.
  - [`Users.Get`](methods/users.md#usersget): Consulta dados cadastrais, fuso horário, idioma e papel de um usuário administrativo.
  - [`Users.List`](methods/users.md#userslist): Lista uma página de usuários administrativos do Mautic.
  - [`Users.ListRoles`](methods/users.md#userslistroles): Lista os papéis de acesso disponíveis para atribuição a usuários pela rota /api/users/list/roles.
  - [`Users.PermissionCheck`](methods/users.md#userspermissioncheck): Avalia se um usuário específico possui cada uma das permissões do Mautic solicitadas.
  - [`Users.Replace`](methods/users.md#usersreplace): Sobrescreve integralmente um usuário administrativo via PUT.
  - [`Users.Self`](methods/users.md#usersself): Retorna o usuário atualmente autenticado na API (/api/users/self).
  - [`Users.Update`](methods/users.md#usersupdate): Altera parcialmente cargo, fuso horário, papel ou senha de um usuário via PATCH.
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.All`](methods/webhooks.md#webhooksall): Percorre todas as assinaturas de webhooks de saída cadastradas na instância.
  - [`Webhooks.BatchCreate`](methods/webhooks.md#webhooksbatchcreate): Cadastra várias assinaturas de webhooks de saída em uma chamada.
  - [`Webhooks.BatchDelete`](methods/webhooks.md#webhooksbatchdelete): Apaga definitivamente as assinaturas de webhook listadas em ids.
  - [`Webhooks.BatchReplace`](methods/webhooks.md#webhooksbatchreplace): Substitui inteiramente várias assinaturas de webhook via PUT.
  - [`Webhooks.BatchUpdate`](methods/webhooks.md#webhooksbatchupdate): Altera parcialmente múltiplas assinaturas de webhook via PATCH.
  - [`Webhooks.Create`](methods/webhooks.md#webhookscreate): Cria uma nova assinatura de webhook de saída com URL destino, gatilhos e segredo HMAC em Secret.
  - [`Webhooks.Delete`](methods/webhooks.md#webhooksdelete): Remove permanentemente uma assinatura de webhook pelo ID.
  - [`Webhooks.Get`](methods/webhooks.md#webhooksget): Consulta URL destino, gatilhos assinados, ordenação e status de um webhook (o segredo fica protegido em Secret).
  - [`Webhooks.List`](methods/webhooks.md#webhookslist): Lista uma página de assinaturas de webhook configuradas na instância.
  - [`Webhooks.Replace`](methods/webhooks.md#webhooksreplace): Sobrescreve totalmente uma assinatura de webhook via PUT (campos omitidos são limpos e IDs inexistentes criam novo registro).
  - [`Webhooks.Triggers`](methods/webhooks.md#webhookstriggers): Lista todos os gatilhos de eventos de webhook disponíveis na instância Mautic.
  - [`Webhooks.Update`](methods/webhooks.md#webhooksupdate): Edita parcialmente URL destino, gatilhos, segredo ou status de um webhook via PATCH.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAllowInsecureHTTP`](#withallowinsecurehttp): Libera URLs HTTP sem TLS em hosts fora de loopback (por exemplo, redes internas isoladas).
  - [`WithAuth`](#withauth): Registra o autenticador (Basic, Bearer ou OAuth 2.0 via TokenAuth) aplicado a cada requisição.
  - [`WithBaseURL`](#withbaseurl): Define o endereço raiz da instância Mautic self-hosted (normaliza barras finais e sufixo /api).
  - [`WithHTTPClient`](#withhttpclient): Fornece um *http.Client base (clonado sem mutação) para personalizar Transport, proxy ou certificados TLS.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado em todas as chamadas à API do Mautic.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para emitir logs Debug de método, rota, status e latência sem expor segredos ou payloads.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Estabelece o limite máximo em bytes lido de cada resposta HTTP antes de abortar com ErrResponseTooLarge.
  - [`WithRetry`](#withretry): Define a política de novas tentativas para erros temporários em operações de leitura seguras.
  - [`WithTimeout`](#withtimeout): Ajusta o prazo máximo por tentativa HTTP e o tempo limite padrão de inatividade em uploads e downloads.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão ("mautic-sdk-go/<Version>") enviado nas requisições.
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Confere a assinatura HMAC-SHA256 de um corpo já lido e decodifica o pacote multievento do Mautic.
  - [`ReadWebhook`](#readwebhook): Lê o corpo HTTP diretamente de r.Body respeitando o teto de bytes, valida a assinatura e decodifica WebhookPayload.
  - [`VerifyWebhook`](#verifywebhook): Valida em tempo constante a assinatura Base64 HMAC-SHA256 do cabeçalho Webhook-Signature e o limite de tamanho.
  - [`WithWebhookHeader`](#withwebhookheader): Sobrescreve o nome do cabeçalho HTTP inspecionado na verificação de webhooks (padrão Webhook-Signature).
  - [`WithWebhookMaxBytes`](#withwebhookmaxbytes): Sobrescreve o limite máximo de bytes aceito em entregas de webhook (padrão 1 MiB).
- [Funções auxiliares](#funções-auxiliares)
  - [`AuthorizationCodeURL`](#authorizationcodeurl): Monta a URL de autorização OAuth 2.0 do Mautic exigindo parâmetro state anti-CSRF não vazio.
  - [`BasicAuth`](#basicauth): Cria um autenticador HTTP Basic usando usuário e senha de API do Mautic.
  - [`BearerAuth`](#bearerauth): Cria um autenticador que envia um token Bearer fixo no cabeçalho Authorization.
  - [`ClientCredentials`](#clientcredentials): Cria uma fonte de tokens OAuth 2.0 (client_credentials) com cache e renovação concorrente single-flight.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Retorna a política padrão de novas tentativas do SDK (até 3 tentativas com backoff de 200ms a 5s).
  - [`EncodeTrackingData`](#encodetrackingdata): Codifica um mapa de campos no formato legado "d" do Mautic (PHP serialize + Base64) com chaves ordenadas.
  - [`ExchangeAuthorizationCode`](#exchangeauthorizationcode): Troca o código de autorização recebido no callback OAuth 2.0 por access token e refresh token.
  - [`FlexBool`](#flexbool): Cria um *FlexValue codificado como booleano JSON.
  - [`FlexNumber`](#flexnumber): Cria um *FlexValue codificado como inteiro JSON.
  - [`FlexString`](#flexstring): Cria um *FlexValue codificado como string JSON.
  - [`FlexStrings`](#flexstrings): Cria um *FlexValue codificado como array JSON de strings.
  - [`ImportTrackingSession`](#importtrackingsession): Restaura uma *TrackingSession a partir de cookies exportados previamente pelo seu aplicativo.
  - [`ImportTrackingSessionFromHTTP`](#importtrackingsessionfromhttp): Constrói uma *TrackingSession lendo apenas os cookies reconhecidos do Mautic vindos de r.Cookies().
  - [`NewClient`](#newclient): Cria um cliente autenticado da API REST v1 do Mautic (exige WithBaseURL porque o Mautic é self-hosted).
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente Mautic a partir das variáveis MAUTIC_BASE_URL, MAUTIC_TIMEOUT e credenciais configuradas no ambiente.
  - [`NewSecret`](#newsecret): Protege senhas, tokens e segredos de webhook em Secret para impedir vazamentos em logs e erros.
  - [`NewTracker`](#newtracker): Constrói um *Tracker público (sem credenciais REST) para registrar page hits e eventos server-side no Mautic.
  - [`NewTrackingSession`](#newtrackingsession): Cria uma *TrackingSession vazia para iniciar o rastreamento de um novo visitante.
  - [`NoRetry`](#noretry): Retorna uma política que executa somente uma tentativa por requisição, desativando repetições.
  - [`RefreshTokenSource`](#refreshtokensource): Cria um TokenSource OAuth 2.0 que renova tokens expirados via refresh_token com rotação automática e callback OnToken.
  - [`TokenAuth`](#tokenauth): Autenticador que obtém um Bearer token de um TokenSource a cada chamada e descarta o cache em HTTP 401.
  - [`WithTrackerAllowInsecureHTTP`](#withtrackerallowinsecurehttp): Permite URL HTTP sem TLS no Tracker para instâncias em redes internas privadas.
  - [`WithTrackerBaseURL`](#withtrackerbaseurl): Define a URL base da instância Mautic usada pelo Tracker público.
  - [`WithTrackerHTTPClient`](#withtrackerhttpclient): Fornece um *http.Client base (clonado sem Jar e sem redirecionamentos) para o Tracker.
  - [`WithTrackerHeader`](#withtrackerheader): Adiciona um cabeçalho HTTP fixo em todas as chamadas enviadas pelo Tracker.
  - [`WithTrackerLogger`](#withtrackerlogger): Configura um *slog.Logger para registrar resumos de rastreamento sem expor IP, email, cookies ou campos.
  - [`WithTrackerMaxResponseBytes`](#withtrackermaxresponsebytes): Limita o tamanho máximo de resposta HTTP lida pelo Tracker antes de retornar ErrResponseTooLarge.
  - [`WithTrackerOrigin`](#withtrackerorigin): Define o cabeçalho Origin padrão enviado pelo Tracker quando o visitante não informar um.
  - [`WithTrackerTimeout`](#withtrackertimeout): Ajusta o prazo máximo por requisição enviada pelo Tracker.
  - [`WithTrackerUserAgent`](#withtrackeruseragent): Define o User-Agent padrão usado pelo Tracker quando o visitante não fornece um.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAllowInsecureHTTP

Libera URLs HTTP sem TLS em hosts fora de loopback (por exemplo, redes internas isoladas).

**Quando usar:** Use somente quando a instância Mautic roda em rede privada sem HTTPS; por padrão apenas HTTPS e localhost são aceitos.

```go
func WithAllowInsecureHTTP() Option
```

**Retorno:** `Option`. Retorna a Option que desbloqueia conexões HTTP fora de loopback.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("http://mautic.internal.example"),
	mautic.WithAllowInsecureHTTP(),
	mautic.WithAuth(mautic.BasicAuth("admin", mautic.NewSecret("senha-exemplo"))),
)
if err != nil {
	return err
}
_ = c
```

### WithAuth

Registra o autenticador (Basic, Bearer ou OAuth 2.0 via TokenAuth) aplicado a cada requisição.

**Quando usar:** Use em NewClient para definir como o SDK se autentica na API REST v1 do Mautic.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Instância de Authenticator criada por BasicAuth, BearerAuth ou TokenAuth. |

**Retorno:** `Option`. Entrega a Option que vincula o autenticador ao cliente.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithAuth(mautic.BearerAuth(mautic.NewSecret("token-exemplo"))),
)
if err != nil {
	return err
}
_ = c
```

### WithBaseURL

Define o endereço raiz da instância Mautic self-hosted (normaliza barras finais e sufixo /api).

**Quando usar:** Obrigatória em NewClient para apontar o SDK para o domínio ou subpasta da sua instalação.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL da instância Mautic (ex.: "https://mautic.example.com" ou "https://example.com/mautic"). |

**Retorno:** `Option`. Produz a Option que fixa o endereço da instância.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithAuth(mautic.BearerAuth(mautic.NewSecret("token-exemplo"))),
)
if err != nil {
	return err
}
_ = c
```

### WithHTTPClient

Fornece um *http.Client base (clonado sem mutação) para personalizar Transport, proxy ou certificados TLS.

**Quando usar:** Use quando precisar de certificados corporativos, pool de conexões customizado ou proxy HTTP.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP base cujos campos Transport e Jar são copiados. |

**Retorno:** `Option`. Fornece a Option que substitui o transporte HTTP do cliente.

**Exemplo:**

```go
hc := &http.Client{Transport: http.DefaultTransport}
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithHTTPClient(hc),
)
if err != nil {
	return err
}
_ = c
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado em todas as chamadas à API do Mautic.

**Quando usar:** Use para repassar cabeçalhos exigidos por proxies reversos, WAFs ou rastreamento interno.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP (rejeita Authorization, Host e Content-Length). |
| `value` | `string` | Sim | Valor fixo enviado no cabeçalho. |

**Retorno:** `Option`. Cria a Option que acrescenta o cabeçalho padrão.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithHeader("X-Origin-Service", "erp-sync"),
)
if err != nil {
	return err
}
_ = c
```

### WithLogger

Configura um *slog.Logger para emitir logs Debug de método, rota, status e latência sem expor segredos ou payloads.

**Quando usar:** Use para acompanhar chamadas e diagnosticar gargalos mantendo credenciais e dados pessoais ocultos.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger usada para diagnóstico. |

**Retorno:** `Option`. Option que habilita logs estruturados de requisições.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithLogger(slog.Default()),
)
if err != nil {
	return err
}
_ = c
```

### WithMaxResponseBytes

Estabelece o limite máximo em bytes lido de cada resposta HTTP antes de abortar com ErrResponseTooLarge.

**Quando usar:** Use para conter uso de memória ou ampliar o limite ao consultar relatórios e lotes grandes.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Tamanho máximo permitido em bytes por resposta. |

**Retorno:** `Option`. Option que configura o teto de leitura do corpo HTTP.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithMaxResponseBytes(8 << 20),
)
if err != nil {
	return err
}
_ = c
```

### WithRetry

Define a política de novas tentativas para erros temporários em operações de leitura seguras.

**Quando usar:** Use para ajustar backoff em instâncias lentas ou desativar repetições com NoRetry.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Número total de tentativas incluindo a inicial (1 desativa repetições). |
| `policy.MinDelay` | `time.Duration` | Não | Intervalo base do backoff exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Tempo máximo de espera entre tentativas ou Retry-After. |

**Retorno:** `Option`. Option que aplica a política de repetição configurada.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithRetry(mautic.RetryPolicy{MaxAttempts: 2, MinDelay: 250 * time.Millisecond, MaxDelay: 2 * time.Second}),
)
if err != nil {
	return err
}
_ = c
```

### WithTimeout

Ajusta o prazo máximo por tentativa HTTP e o tempo limite padrão de inatividade em uploads e downloads.

**Quando usar:** Use para adaptar o tempo de espera à latência da sua instância Mautic.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima por tentativa HTTP. |

**Retorno:** `Option`. Option que define o timeout de rede das chamadas.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithTimeout(20 * time.Second),
)
if err != nil {
	return err
}
_ = c
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão ("mautic-sdk-go/<Version>") enviado nas requisições.

**Quando usar:** Use para identificar seu sistema nos logs de acesso do servidor web do Mautic.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Valor completo do cabeçalho User-Agent. |

**Retorno:** `Option`. Option que altera o User-Agent das chamadas.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithUserAgent("integrador-mautic/1.0"),
)
if err != nil {
	return err
}
_ = c
```

## Webhooks

### ParseWebhook

Confere a assinatura HMAC-SHA256 de um corpo já lido e decodifica o pacote multievento do Mautic.

**Quando usar:** Use quando seu handler HTTP já carregou os bytes brutos do webhook em memória.

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookPayload, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes recebido no POST do Mautic. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida (r.Header). |
| `secret` | `Secret` | Sim | Segredo HMAC configurado no webhook do Mautic, encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções de paginação, busca, ordenação ou configuração da chamada. |

**Retorno:** `(WebhookPayload, error)`. Retorna WebhookPayload com Timestamp e o mapa de eventos por tipo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Timestamp` | `Timestamp` | Data e hora ISO 8601 no topo do JSON, quando presente. |
| `Events` | `map[WebhookEventType][]json.RawMessage` | Mapa de cada WebhookEventType para a lista de payloads brutos entregues. |

**Erros para tratar:**

- `ErrInvalidSignature`: Assinatura ausente ou divergente. Rejeite a requisição sem processar os eventos.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
payload, err := mautic.ParseWebhook([]byte(`{"timestamp":"2026-01-01T00:00:00Z"}`), r.Header, mautic.NewSecret("segredo-webhook"))
if err != nil {
	return err
}
fmt.Println(len(payload.Events))
```

### ReadWebhook

Lê o corpo HTTP diretamente de r.Body respeitando o teto de bytes, valida a assinatura e decodifica WebhookPayload.

**Quando usar:** Use no handler HTTP para evitar leituras ilimitadas de memória e validar o webhook em uma chamada.

```go
func ReadWebhook(r io.Reader, header http.Header, secret Secret, opts ...WebhookOption) (WebhookPayload, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `r` | `io.Reader` | Sim | Leitor do corpo HTTP (normalmente r.Body). |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida (r.Header). |
| `secret` | `Secret` | Sim | Segredo HMAC configurado no webhook do Mautic. |
| `opts` | `...WebhookOption` | Não | Opções de paginação, busca, ordenação ou configuração da chamada. |

**Retorno:** `(WebhookPayload, error)`. Entrega WebhookPayload validado ou erro de tamanho/assinatura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Timestamp` | `Timestamp` | Data e hora ISO 8601 no topo do JSON, quando presente. |
| `Events` | `map[WebhookEventType][]json.RawMessage` | Mapa de cada WebhookEventType para a lista de payloads brutos entregues. |

**Erros para tratar:**

- `ErrInvalidSignature`: Assinatura Webhook-Signature inválida. Responda HTTP 401/403.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
payload, err := mautic.ReadWebhook(r.Body, r.Header, mautic.NewSecret("segredo-webhook"))
if err != nil {
	return err
}
fmt.Println(len(payload.Events))
```

### VerifyWebhook

Valida em tempo constante a assinatura Base64 HMAC-SHA256 do cabeçalho Webhook-Signature e o limite de tamanho.

**Quando usar:** Use quando quiser apenas autenticar o payload bruto antes de encaminhá-lo para uma fila.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes da entrega do webhook. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição (r.Header). |
| `secret` | `Secret` | Sim | Segredo compartilhado configurado no webhook do Mautic. |
| `opts` | `...WebhookOption` | Não | Opções de paginação, busca, ordenação ou configuração da chamada. |

**Retorno:** `error`. Devolve nil quando a assinatura confere ou ErrInvalidSignature em falha.

**Erros para tratar:**

- `ErrInvalidSignature`: Cabeçalho Webhook-Signature ausente ou incompatível com o segredo. Descarte o evento.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
if err := mautic.VerifyWebhook([]byte(`{}`), r.Header, mautic.NewSecret("segredo-webhook")); err != nil {
	return err
}
```

### WithWebhookHeader

Sobrescreve o nome do cabeçalho HTTP inspecionado na verificação de webhooks (padrão Webhook-Signature).

**Quando usar:** Use apenas se um proxy renomear o cabeçalho de assinatura antes de entregar ao seu backend.

```go
func WithWebhookHeader(name string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP que contém a assinatura HMAC. |

**Retorno:** `WebhookOption`. Retorna a WebhookOption de nome de cabeçalho.

**Exemplo:**

```go
opt := mautic.WithWebhookHeader("X-Mautic-Signature")
_ = opt
```

### WithWebhookMaxBytes

Sobrescreve o limite máximo de bytes aceito em entregas de webhook (padrão 1 MiB).

**Quando usar:** Use quando entregas em fila do Mautic agruparem muitos eventos em um único POST.

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Tamanho máximo permitido em bytes para o corpo do webhook. |

**Retorno:** `WebhookOption`. Retorna a WebhookOption de limite de payload.

**Exemplo:**

```go
opt := mautic.WithWebhookMaxBytes(2 << 20)
_ = opt
```

## Funções auxiliares

### AuthorizationCodeURL

Monta a URL de autorização OAuth 2.0 do Mautic exigindo parâmetro state anti-CSRF não vazio.

**Quando usar:** Use para redirecionar o usuário administrador para autorizar seu aplicativo na tela do Mautic.

```go
func AuthorizationCodeURL(cfg AuthorizationCodeConfig, state string) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.AuthorizeURL` | `string` | Não | Endpoint de autorização do Mautic (ex.: "https://mautic.example.com/oauth/v2/authorize"). |
| `cfg.TokenURL` | `string` | Não | Endpoint de emissão de tokens (ex.: "https://mautic.example.com/oauth/v2/token"). |
| `cfg.ClientID` | `string` | Não | Client ID cadastrado nas credenciais OAuth 2.0 da instância. |
| `cfg.ClientSecret` | `Secret` | Não | Client Secret protegido em Secret. |
| `cfg.RedirectURI` | `string` | Não | URL de callback cadastrada no aplicativo OAuth. |
| `cfg.Scopes` | `[]string` | Não | Lista opcional de escopos OAuth solicitados. |
| `cfg.AuthInHeader` | `bool` | Não | Quando true, envia ClientID/ClientSecret via HTTP Basic Auth na troca do código. |
| `cfg.AllowInsecureHTTP` | `bool` | Não | Libera URLs HTTP fora de loopback em ambientes privados. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional usado na chamada de troca de código. |
| `cfg.Timeout` | `time.Duration` | Não | Prazo máximo da chamada de troca de código (padrão 30 segundos). |
| `cfg.MaxResponseBytes` | `int64` | Não | Limite de tamanho da resposta de token (padrão 1 MiB). |
| `cfg.Now` | `func() time.Time` | Não | Função de relógio opcional para testes (padrão time.Now). |
| `state` | `string` | Sim | Token aleatório anti-CSRF validado no retorno do callback. |

**Retorno:** `(string, error)`. Devolve a URL completa de autorização OAuth 2.0 ou erro de configuração.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
u, err := mautic.AuthorizationCodeURL(mautic.AuthorizationCodeConfig{
	AuthorizeURL: "https://mautic.example.com/oauth/v2/authorize",
	ClientID:     "client_exemplo",
	RedirectURI:  "https://app.example.com/oauth/callback",
}, "estado-csrf-aleatorio")
if err != nil {
	return err
}
fmt.Println(u)
```

### BasicAuth

Cria um autenticador HTTP Basic usando usuário e senha de API do Mautic.

**Quando usar:** Use quando sua instância Mautic tiver HTTP Basic habilitado nas configurações de API.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `user` | `string` | Sim | Nome de usuário do Mautic. |
| `pass` | `Secret` | Sim | Senha do usuário encapsulada em Secret. |

**Retorno:** `Authenticator`. Retorna o Authenticator configurado para HTTP Basic.

**Exemplo:**

```go
auth := mautic.BasicAuth("api_user", mautic.NewSecret("senha-exemplo"))
_ = auth
```

### BearerAuth

Cria um autenticador que envia um token Bearer fixo no cabeçalho Authorization.

**Quando usar:** Use quando já possui um access token OAuth 2.0 gerenciado externamente.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Access token Bearer encapsulado em Secret. |

**Retorno:** `Authenticator`. Entrega o Authenticator configurado para token Bearer.

**Exemplo:**

```go
auth := mautic.BearerAuth(mautic.NewSecret("access-token-exemplo"))
_ = auth
```

### ClientCredentials

Cria uma fonte de tokens OAuth 2.0 (client_credentials) com cache e renovação concorrente single-flight.

**Quando usar:** Use em integrações servidor-a-servidor com o Mautic sem interação de usuário.

```go
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | URL do endpoint de token OAuth 2.0 do Mautic. |
| `cfg.ClientID` | `string` | Não | Identificador público do cliente OAuth. |
| `cfg.ClientSecret` | `Secret` | Não | Segredo do cliente OAuth encapsulado em Secret. |
| `cfg.Scopes` | `[]string` | Não | Escopos opcionais solicitados no grant client_credentials. |
| `cfg.AuthInHeader` | `bool` | Não | Quando true, envia credenciais no cabeçalho Basic Auth em vez do corpo. |
| `cfg.AllowInsecureHTTP` | `bool` | Não | Libera HTTP sem TLS em redes privadas. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP base copiado sem mutação para emitir tokens. |
| `cfg.Timeout` | `time.Duration` | Não | Tempo limite por requisição ao endpoint de token (padrão 30 segundos). |
| `cfg.ExpirySkew` | `time.Duration` | Não | Antecedência de renovação antes do vencimento do token (padrão 30 segundos). |
| `cfg.MaxResponseBytes` | `int64` | Não | Teto em bytes da resposta do endpoint de token (padrão 1 MiB). |
| `cfg.OnToken` | `TokenCallback` | Não | Callback invocado de forma síncrona sempre que um token novo é obtido. |
| `cfg.Now` | `func() time.Time` | Não | Função de relógio opcional (padrão time.Now). |

**Retorno:** `(TokenSource, error)`. Devolve TokenSource pronto para TokenAuth ou erro de configuração.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
src, err := mautic.ClientCredentials(mautic.ClientCredentialsConfig{
	TokenURL:     "https://mautic.example.com/oauth/v2/token",
	ClientID:     "client_exemplo",
	ClientSecret: mautic.NewSecret("segredo_exemplo"),
})
if err != nil {
	return err
}
_ = mautic.TokenAuth(src)
```

### DefaultRetryPolicy

Retorna a política padrão de novas tentativas do SDK (até 3 tentativas com backoff de 200ms a 5s).

**Quando usar:** Use como ponto de partida ao customizar apenas parte da política de retry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve RetryPolicy com os parâmetros padrão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas incluindo a inicial (1 desativa repetições). |
| `MinDelay` | `time.Duration` | Intervalo base do backoff exponencial. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera entre tentativas ou Retry-After. |

**Exemplo:**

```go
p := mautic.DefaultRetryPolicy()
p.MaxAttempts = 4
fmt.Println(p.MaxAttempts)
```

### EncodeTrackingData

Codifica um mapa de campos no formato legado "d" do Mautic (PHP serialize + Base64) com chaves ordenadas.

**Quando usar:** Use ao montar links de rastreamento ou pixels compatíveis com o parâmetro d do Mautic.

```go
func EncodeTrackingData(fields map[string]string) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `fields` | `map[string]string` | Sim | Pares chave-valor em texto a serializar no formato d. |

**Retorno:** `(string, error)`. Retorna a string Base64 determinística ou erro de validação.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
encoded, err := mautic.EncodeTrackingData(map[string]string{"page_url": "https://app.example.com/planos"})
if err != nil {
	return err
}
fmt.Println(encoded)
```

### ExchangeAuthorizationCode

Troca o código de autorização recebido no callback OAuth 2.0 por access token e refresh token.

**Quando usar:** Use no endpoint de callback após o usuário aprovar o acesso no Mautic.

```go
func ExchangeAuthorizationCode(ctx context.Context, cfg AuthorizationCodeConfig, code string) (Token, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `cfg.AuthorizeURL` | `string` | Não | Endpoint de autorização do Mautic (ex.: "https://mautic.example.com/oauth/v2/authorize"). |
| `cfg.TokenURL` | `string` | Não | Endpoint de emissão de tokens (ex.: "https://mautic.example.com/oauth/v2/token"). |
| `cfg.ClientID` | `string` | Não | Client ID cadastrado nas credenciais OAuth 2.0 da instância. |
| `cfg.ClientSecret` | `Secret` | Não | Client Secret protegido em Secret. |
| `cfg.RedirectURI` | `string` | Não | URL de callback cadastrada no aplicativo OAuth. |
| `cfg.Scopes` | `[]string` | Não | Lista opcional de escopos OAuth solicitados. |
| `cfg.AuthInHeader` | `bool` | Não | Quando true, envia ClientID/ClientSecret via HTTP Basic Auth na troca do código. |
| `cfg.AllowInsecureHTTP` | `bool` | Não | Libera URLs HTTP fora de loopback em ambientes privados. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional usado na chamada de troca de código. |
| `cfg.Timeout` | `time.Duration` | Não | Prazo máximo da chamada de troca de código (padrão 30 segundos). |
| `cfg.MaxResponseBytes` | `int64` | Não | Limite de tamanho da resposta de token (padrão 1 MiB). |
| `cfg.Now` | `func() time.Time` | Não | Função de relógio opcional para testes (padrão time.Now). |
| `code` | `string` | Sim | Código de autorização temporário devolvido na query string do callback. |

**Retorno:** `(Token, error)`. Devolve Token com AccessToken e RefreshToken protegidos em Secret.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Token Bearer protegido em Secret. |
| `RefreshToken` | `Secret` | Refresh token rotativo protegido em Secret. |
| `TokenType` | `string` | Tipo informado pelo servidor (geralmente "bearer"). |
| `Scope` | `string` | Escopo OAuth devolvido pelo servidor, se houver. |
| `Expiry` | `time.Time` | Instante a partir do qual o AccessToken expira. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tok, err := mautic.ExchangeAuthorizationCode(ctx, mautic.AuthorizationCodeConfig{
	TokenURL:     "https://mautic.example.com/oauth/v2/token",
	ClientID:     "client_exemplo",
	ClientSecret: mautic.NewSecret("segredo_exemplo"),
	RedirectURI:  "https://app.example.com/oauth/callback",
}, "codigo-autorizacao-exemplo")
if err != nil {
	return err
}
fmt.Println(tok.TokenType)
```

### FlexBool

Cria um *FlexValue codificado como booleano JSON.

**Quando usar:** Use ao preencher FilterRule.Filter ou ReportFilter.Value com valor verdadeiro ou falso.

```go
func FlexBool(b bool) *FlexValue
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `b` | `bool` | Sim | Valor booleano a encapsular. |

**Retorno:** `*FlexValue`. Retorna *FlexValue contendo o booleano JSON.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Raw` | `json.RawMessage` | Bytes JSON brutos preservados (nil quando nulo ou vazio). |

**Exemplo:**

```go
v := mautic.FlexBool(true)
fmt.Println(string(v.Raw))
```

### FlexNumber

Cria um *FlexValue codificado como inteiro JSON.

**Quando usar:** Use ao preencher filtros de segmento ou relatório que comparam números inteiros.

```go
func FlexNumber(n int64) *FlexValue
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Valor inteiro a encapsular. |

**Retorno:** `*FlexValue`. Retorna *FlexValue contendo o inteiro JSON.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Raw` | `json.RawMessage` | Bytes JSON brutos preservados (nil quando nulo ou vazio). |

**Exemplo:**

```go
v := mautic.FlexNumber(50)
fmt.Println(string(v.Raw))
```

### FlexString

Cria um *FlexValue codificado como string JSON.

**Quando usar:** Use ao preencher filtros de segmento ou relatório que comparam texto.

```go
func FlexString(s string) *FlexValue
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `s` | `string` | Sim | Valor textual a encapsular. |

**Retorno:** `*FlexValue`. Retorna *FlexValue contendo a string JSON.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Raw` | `json.RawMessage` | Bytes JSON brutos preservados (nil quando nulo ou vazio). |

**Exemplo:**

```go
v := mautic.FlexString("BR")
fmt.Println(string(v.Raw))
```

### FlexStrings

Cria um *FlexValue codificado como array JSON de strings.

**Quando usar:** Use em filtros com operador "in" ou "not_in" que aceitam lista de valores.

```go
func FlexStrings(values []string) *FlexValue
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `values` | `[]string` | Sim | Lista de strings a serializar como array JSON. |

**Retorno:** `*FlexValue`. Retorna *FlexValue contendo o array JSON.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Raw` | `json.RawMessage` | Bytes JSON brutos preservados (nil quando nulo ou vazio). |

**Exemplo:**

```go
v := mautic.FlexStrings([]string{"cliente", "trial"})
fmt.Println(string(v.Raw))
```

### ImportTrackingSession

Restaura uma *TrackingSession a partir de cookies exportados previamente pelo seu aplicativo.

**Quando usar:** Use ao retomar o rastreamento server-side de um visitante cujos cookies foram salvos em banco ou cache.

```go
func ImportTrackingSession(cookies []TrackingCookie) *TrackingSession
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cookies.Name` | `string` | Não | Nome do cookie HTTP (ex.: "mautic_device_id"). |
| `cookies.Value` | `Secret` | Não | Valor opaco do cookie encapsulado em Secret. |

**Retorno:** `*TrackingSession`. Devolve *TrackingSession pronta para uso com Tracker.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContactID` | `int` | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `DeviceID` | `Secret` | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `RefererID` | `Secret` | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `Blocked` | `bool` | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `ExtraCookies` | `[]TrackingCookie` | Cookies adicionais do Mautic com valores protegidos em Secret. |

**Exemplo:**

```go
sess := mautic.ImportTrackingSession([]mautic.TrackingCookie{
	{Name: mautic.CookieDeviceID, Value: mautic.NewSecret("dev_exemplo_001")},
})
fmt.Println(sess.Blocked)
```

### ImportTrackingSessionFromHTTP

Constrói uma *TrackingSession lendo apenas os cookies reconhecidos do Mautic vindos de r.Cookies().

**Quando usar:** Use em middlewares ou handlers web para sincronizar a sessão do visitante com o Mautic.

```go
func ImportTrackingSessionFromHTTP(cookies []*http.Cookie) *TrackingSession
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cookies` | `[]*http.Cookie` | Sim | Cookies HTTP recebidos na requisição (r.Cookies()). |

**Retorno:** `*TrackingSession`. Devolve *TrackingSession populada com mtc_id, mautic_device_id e cookies relacionados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContactID` | `int` | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `DeviceID` | `Secret` | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `RefererID` | `Secret` | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `Blocked` | `bool` | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `ExtraCookies` | `[]TrackingCookie` | Cookies adicionais do Mautic com valores protegidos em Secret. |

**Exemplo:**

```go
sess := mautic.ImportTrackingSessionFromHTTP(r.Cookies())
fmt.Println(sess.ContactID)
```

### NewClient

Cria um cliente autenticado da API REST v1 do Mautic (exige WithBaseURL porque o Mautic é self-hosted).

**Quando usar:** Use para configurar explicitamente URL da instância, autenticação e opções no código Go.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções de paginação, busca, ordenação ou configuração da chamada. |

**Retorno:** `(*Client, error)`. Retorna *Client pronto para uso concorrente ou ErrMissingBaseURL.

**Erros para tratar:**

- `ErrMissingBaseURL`: WithBaseURL não foi informado. Passe a URL da instância Mautic.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithAuth(mautic.BearerAuth(mautic.NewSecret("token-exemplo"))),
)
if err != nil {
	return err
}
_ = c
```

### NewClientFromEnv

Cria um cliente Mautic a partir das variáveis MAUTIC_BASE_URL, MAUTIC_TIMEOUT e credenciais configuradas no ambiente.

**Quando usar:** Use em backends e workers configurados por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções de paginação, busca, ordenação ou configuração da chamada. |

**Retorno:** `(*Client, error)`. Retorna *Client configurado ou erro de URL/credencial ausente.

**Erros para tratar:**

- `ErrMissingBaseURL`: MAUTIC_BASE_URL não está definida e WithBaseURL não foi passado.
- `ErrMissingCredentials`: Nenhuma variável de autenticação MAUTIC_* nem WithAuth foi fornecida.
- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
c, err := mautic.NewClientFromEnv(mautic.WithTimeout(15 * time.Second))
if err != nil {
	return err
}
_ = c
```

### NewSecret

Protege senhas, tokens e segredos de webhook em Secret para impedir vazamentos em logs e erros.

**Quando usar:** Use sempre que passar credenciais sensíveis para autenticação, webhooks ou usuários.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto sensível a proteger. |

**Retorno:** `Secret`. Retorna Secret que imprime "[REDACTED]" ao ser formatado.

**Exemplo:**

```go
sec := mautic.NewSecret("segredo-exemplo")
fmt.Println(sec.String())
```

### NewTracker

Constrói um *Tracker público (sem credenciais REST) para registrar page hits e eventos server-side no Mautic.

**Quando usar:** Use quando quiser enviar eventos de rastreamento pelo backend sem expor o script mtc.js.

```go
func NewTracker(opts ...TrackerOption) (*Tracker, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...TrackerOption` | Não | Opções de paginação, busca, ordenação ou configuração da chamada. |

**Retorno:** `(*Tracker, error)`. Retorna *Tracker pronto para uso concorrente ou erro de configuração.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
_ = tr
```

### NewTrackingSession

Cria uma *TrackingSession vazia para iniciar o rastreamento de um novo visitante.

**Quando usar:** Use quando o visitante ainda não possui cookies do Mautic salvos.

```go
func NewTrackingSession() *TrackingSession
```

**Retorno:** `*TrackingSession`. Devolve *TrackingSession inicial vazia.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContactID` | `int` | ID numérico do contato identificado pelo Mautic (mtc_id). |
| `DeviceID` | `Secret` | Identificador do dispositivo (mautic_device_id) protegido em Secret. |
| `RefererID` | `Secret` | ID do último hit de página (mautic_referer_id) protegido em Secret. |
| `Blocked` | `bool` | Indica se o Mautic sinalizou Blocked-Tracking para este visitante. |
| `ExtraCookies` | `[]TrackingCookie` | Cookies adicionais do Mautic com valores protegidos em Secret. |

**Exemplo:**

```go
sess := mautic.NewTrackingSession()
fmt.Println(sess.ContactID)
```

### NoRetry

Retorna uma política que executa somente uma tentativa por requisição, desativando repetições.

**Quando usar:** Use em WithRetry quando sua aplicação já controla retries fora do SDK.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Retorna RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas incluindo a inicial (1 desativa repetições). |
| `MinDelay` | `time.Duration` | Intervalo base do backoff exponencial. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera entre tentativas ou Retry-After. |

**Exemplo:**

```go
c, err := mautic.NewClient(
	mautic.WithBaseURL("https://mautic.example.com"),
	mautic.WithRetry(mautic.NoRetry()),
)
if err != nil {
	return err
}
_ = c
```

### RefreshTokenSource

Cria um TokenSource OAuth 2.0 que renova tokens expirados via refresh_token com rotação automática e callback OnToken.

**Quando usar:** Use após ExchangeAuthorizationCode para manter a integração OAuth 2.0 conectada sem intervenção manual.

```go
func RefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | URL do endpoint de renovação OAuth 2.0 do Mautic. |
| `cfg.ClientID` | `string` | Não | Client ID do aplicativo OAuth. |
| `cfg.ClientSecret` | `Secret` | Não | Client Secret protegido em Secret. |
| `cfg.InitialToken.AccessToken` | `Secret` | Não | Token Bearer protegido em Secret. |
| `cfg.InitialToken.RefreshToken` | `Secret` | Não | Refresh token rotativo protegido em Secret. |
| `cfg.InitialToken.TokenType` | `string` | Não | Tipo informado pelo servidor (geralmente "bearer"). |
| `cfg.InitialToken.Scope` | `string` | Não | Escopo OAuth devolvido pelo servidor, se houver. |
| `cfg.InitialToken.Expiry` | `time.Time` | Não | Instante a partir do qual o AccessToken expira. |
| `cfg.RedirectURI` | `string` | Não | URI de redirecionamento opcional quando exigida pelo cliente OAuth. |
| `cfg.AuthInHeader` | `bool` | Não | Envia credenciais via Basic Auth em vez de formulário quando true. |
| `cfg.AllowInsecureHTTP` | `bool` | Não | Permite URL HTTP sem TLS em hosts privados. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional para as requisições de renovação. |
| `cfg.Timeout` | `time.Duration` | Não | Prazo máximo por renovação (padrão 30 segundos). |
| `cfg.ExpirySkew` | `time.Duration` | Não | Margem antes da expiração para disparar renovação (padrão 30 segundos). |
| `cfg.MaxResponseBytes` | `int64` | Não | Limite de resposta em bytes (padrão 1 MiB). |
| `cfg.OnToken` | `TokenCallback` | Não | Callback chamado após cada renovação com o par de tokens rotacionado para persistência. |
| `cfg.Now` | `func() time.Time` | Não | Função de relógio opcional (padrão time.Now). |

**Retorno:** `(TokenSource, error)`. Devolve TokenSource seguro para concorrência ou erro de configuração.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
src, err := mautic.RefreshTokenSource(mautic.RefreshTokenConfig{
	TokenURL:     "https://mautic.example.com/oauth/v2/token",
	ClientID:     "client_exemplo",
	ClientSecret: mautic.NewSecret("segredo_exemplo"),
	InitialToken: mautic.Token{RefreshToken: mautic.NewSecret("refresh_exemplo")},
})
if err != nil {
	return err
}
_ = mautic.TokenAuth(src)
```

### TokenAuth

Autenticador que obtém um Bearer token de um TokenSource a cada chamada e descarta o cache em HTTP 401.

**Quando usar:** Use com ClientCredentials ou RefreshTokenSource dentro de WithAuth.

```go
func TokenAuth(source TokenSource) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte de tokens OAuth 2.0. |

**Retorno:** `Authenticator`. Fornece o Authenticator ligado ao TokenSource.

**Exemplo:**

```go
src, err := mautic.ClientCredentials(mautic.ClientCredentialsConfig{
	TokenURL:     "https://mautic.example.com/oauth/v2/token",
	ClientID:     "client_exemplo",
	ClientSecret: mautic.NewSecret("segredo_exemplo"),
})
if err != nil {
	return err
}
auth := mautic.TokenAuth(src)
_ = auth
```

### WithTrackerAllowInsecureHTTP

Permite URL HTTP sem TLS no Tracker para instâncias em redes internas privadas.

**Quando usar:** Use somente em ambientes internos sem HTTPS ao criar um Tracker.

```go
func WithTrackerAllowInsecureHTTP() TrackerOption
```

**Retorno:** `TrackerOption`. TrackerOption que libera HTTP sem TLS.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("http://mautic.internal.example"),
	mautic.WithTrackerAllowInsecureHTTP(),
)
if err != nil {
	return err
}
_ = tr
```

### WithTrackerBaseURL

Define a URL base da instância Mautic usada pelo Tracker público.

**Quando usar:** Obrigatória em NewTracker para apontar os disparos de rastreamento para o seu Mautic.

```go
func WithTrackerBaseURL(rawURL string) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base da instância Mautic. |

**Retorno:** `TrackerOption`. TrackerOption que configura a URL do Tracker.

**Exemplo:**

```go
tr, err := mautic.NewTracker(mautic.WithTrackerBaseURL("https://mautic.example.com"))
if err != nil {
	return err
}
_ = tr
```

### WithTrackerHTTPClient

Fornece um *http.Client base (clonado sem Jar e sem redirecionamentos) para o Tracker.

**Quando usar:** Use quando o Tracker precisar de Transport próprio ou proxy HTTP.

```go
func WithTrackerHTTPClient(hc *http.Client) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP cujo Transport é aproveitado sem misturar cookies entre visitantes. |

**Retorno:** `TrackerOption`. TrackerOption que customiza o transporte HTTP do Tracker.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.example.com"),
	mautic.WithTrackerHTTPClient(&http.Client{Transport: http.DefaultTransport}),
)
if err != nil {
	return err
}
_ = tr
```

### WithTrackerHeader

Adiciona um cabeçalho HTTP fixo em todas as chamadas enviadas pelo Tracker.

**Quando usar:** Use para repassar cabeçalhos exigidos por proxies na frente da instância Mautic.

```go
func WithTrackerHeader(name, value string) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho (proíbe Authorization, Proxy-Authorization, Cookie, Host e Content-Length). |
| `value` | `string` | Sim | Valor fixo enviado no cabeçalho. |

**Retorno:** `TrackerOption`. TrackerOption que inclui o cabeçalho nas chamadas de rastreamento.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.example.com"),
	mautic.WithTrackerHeader("X-Site-App", "portal"),
)
if err != nil {
	return err
}
_ = tr
```

### WithTrackerLogger

Configura um *slog.Logger para registrar resumos de rastreamento sem expor IP, email, cookies ou campos.

**Quando usar:** Use para monitorar latência e códigos HTTP do Tracker respeitando privacidade dos visitantes.

```go
func WithTrackerLogger(logger *slog.Logger) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger. |

**Retorno:** `TrackerOption`. TrackerOption que ativa logs seguros de depuração.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.example.com"),
	mautic.WithTrackerLogger(slog.Default()),
)
if err != nil {
	return err
}
_ = tr
```

### WithTrackerMaxResponseBytes

Limita o tamanho máximo de resposta HTTP lida pelo Tracker antes de retornar ErrResponseTooLarge.

**Quando usar:** Use para proteger a memória ao chamar endpoints públicos de rastreamento.

```go
func WithTrackerMaxResponseBytes(n int64) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo em bytes por resposta. |

**Retorno:** `TrackerOption`. TrackerOption que ajusta o teto de leitura do Tracker.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.example.com"),
	mautic.WithTrackerMaxResponseBytes(1 << 20),
)
if err != nil {
	return err
}
_ = tr
```

### WithTrackerOrigin

Define o cabeçalho Origin padrão enviado pelo Tracker quando o visitante não informar um.

**Quando usar:** Use para alinhar as chamadas server-side com as origens CORS liberadas no Mautic.

```go
func WithTrackerOrigin(origin string) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `origin` | `string` | Sim | Origem padrão (por exemplo, "https://app.example.com"). |

**Retorno:** `TrackerOption`. TrackerOption que fixa o cabeçalho Origin padrão.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.example.com"),
	mautic.WithTrackerOrigin("https://app.example.com"),
)
if err != nil {
	return err
}
_ = tr
```

### WithTrackerTimeout

Ajusta o prazo máximo por requisição enviada pelo Tracker.

**Quando usar:** Use para evitar que falhas de rastreamento atrasem a resposta da sua aplicação web.

```go
func WithTrackerTimeout(d time.Duration) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Tempo limite por chamada de rastreamento. |

**Retorno:** `TrackerOption`. TrackerOption que limita a duração das chamadas do Tracker.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.example.com"),
	mautic.WithTrackerTimeout(3 * time.Second),
)
if err != nil {
	return err
}
_ = tr
```

### WithTrackerUserAgent

Define o User-Agent padrão usado pelo Tracker quando o visitante não fornece um.

**Quando usar:** Use para identificar chamadas server-side de rastreamento no Mautic.

```go
func WithTrackerUserAgent(ua string) TrackerOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto do cabeçalho User-Agent padrão. |

**Retorno:** `TrackerOption`. TrackerOption que personaliza o User-Agent do Tracker.

**Exemplo:**

```go
tr, err := mautic.NewTracker(
	mautic.WithTrackerBaseURL("https://mautic.example.com"),
	mautic.WithTrackerUserAgent("portal-tracker/1.0"),
)
if err != nil {
	return err
}
_ = tr
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `CookieBlockedTracking` | `"Blocked-Tracking"` | Nome do cookie ("Blocked-Tracking") usado pelo Mautic quando o rastreamento do visitante está bloqueado. |
| `CookieContactID` | `"mtc_id"` | Nome do cookie ("mtc_id") que guarda o identificador numérico do contato rastreado. |
| `CookieDeviceID` | `"mautic_device_id"` | Nome do cookie ("mautic_device_id") que identifica o dispositivo do visitante. |
| `CookieLegacySessionID` | `"mautic_session_id"` | Nome do cookie legado ("mautic_session_id") mantido para compatibilidade com instalações antigas. |
| `CookieRefererID` | `"mautic_referer_id"` | Nome do cookie ("mautic_referer_id") com o identificador do último hit de página registrado. |
| `DefaultMaxWebhookBytes` | `-` | Limite padrão de 1 MiB aceito para o corpo de entregas de webhook. |
| `DefaultWebhookHeader` | `"Webhook-Signature"` | Nome padrão do cabeçalho HTTP ("Webhook-Signature") que carrega a assinatura HMAC-SHA256 do Mautic. |
| `FieldObjectCompany` | `"company"` | Valor "company" usado nos métodos de Fields para gerenciar campos personalizados de empresas. |
| `FieldObjectContact` | `"contact"` | Valor "contact" usado nos métodos de Fields para gerenciar campos personalizados de contatos. |
| `FileDirAssets` | `"assets"` | Diretório "assets" usado em Files para armazenar arquivos ligados a downloads rastreáveis. |
| `FileDirImages` | `"images"` | Diretório "images" usado em Files para armazenar imagens usadas em e-mails e páginas. |
| `OrderAsc` | `"asc"` | Ordenação crescente ("asc") para ListOptions.OrderByDir. |
| `OrderDesc` | `"desc"` | Ordenação decrescente ("desc") para ListOptions.OrderByDir. |
| `PointOperatorDivide` | `"divide"` | Operador "divide" para dividir a pontuação do contato em um grupo de pontos. |
| `PointOperatorMinus` | `"minus"` | Operador "minus" para subtrair pontos de um contato. |
| `PointOperatorPlus` | `"plus"` | Operador "plus" para somar pontos a um contato. |
| `PointOperatorSet` | `"set"` | Operador "set" para fixar exatamente a pontuação do contato em um grupo de pontos. |
| `PointOperatorTimes` | `"times"` | Operador "times" para multiplicar a pontuação do contato em um grupo de pontos. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAcceptedWriteResponse` | O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros. |
| `ErrBadRequest` | A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar. |
| `ErrConflict` | Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração. |
| `ErrForbidden` | O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles. |
| `ErrInvalidSignature` | O cabeçalho Webhook-Signature está ausente, malformado ou não bate com o HMAC-SHA256 do corpo. Descarte a requisição sem processar os eventos. |
| `ErrMissingBaseURL` | Nenhum endereço da instância Mautic foi informado. Passe WithBaseURL ou configure MAUTIC_BASE_URL. |
| `ErrMissingCredentials` | Nenhuma credencial foi localizada por NewClientFromEnv. Defina MAUTIC_ACCESS_TOKEN, OAuth 2.0 ou MAUTIC_USERNAME/MAUTIC_PASSWORD, ou passe WithAuth. |
| `ErrNotFound` | O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso. |
| `ErrRateLimited` | O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar. |
| `ErrResponseTooLarge` | A resposta HTTP ultrapassou o limite definido em WithMaxResponseBytes ou MaxBytes. Aumente o limite apenas quando o volume for esperado. |
| `ErrServer` | A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente. |
| `ErrTrackingRedirectBlocked` | O Tracker recebeu um redirecionamento HTTP 3xx inesperado. Use Tracker.ResolveRedirect apenas para links /r/{redirectId} onde o 302 faz parte do fluxo. |
| `ErrUnauthorized` | As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas. |

