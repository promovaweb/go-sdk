# Referência de métodos do Zoom (Composio) SDK para Go

SDK da Promovaweb para você integrar o Zoom pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.AddMeetingRegistrant`](methods/client.md#clientaddmeetingregistrant): Inscreve uma pessoa em uma reunião do Zoom que exige cadastro prévio, podendo aprovar automaticamente e disparar e-mail de confirmação com link individual. A inscrição não é desfeita nem repetida de forma automática.
  - [`Client.AddProjectCollaborators`](methods/client.md#clientaddprojectcollaborators): Concede acesso de colaboração a usuários ou canais em um projeto de quadros brancos, enviando notificação de convite salvo quando o silenciamento está ativado.
  - [`Client.AddWebinarRegistrant`](methods/client.md#clientaddwebinarregistrant): Registra um participante em um webinar do Zoom e aciona o fluxo de confirmação configurado no evento, gerando convite nominal que não pode ser revertido automaticamente.
  - [`Client.AddWhiteboardCollaborator`](methods/client.md#clientaddwhiteboardcollaborator): Inclui colaboradores com papéis definidos em um quadro branco específico, disparando aviso por e-mail ou aplicativo a menos que as notificações sejam suprimidas.
  - [`Client.ApplyWhiteboardClassification`](methods/client.md#clientapplywhiteboardclassification): Associa um rótulo de classificação de segurança ou confidencialidade a um quadro branco existente na conta.
  - [`Client.AttendanceReport`](methods/client.md#clientattendancereport): Coleta todas as páginas de participantes de uma reunião encerrada, agrupa entradas da mesma pessoa e funde intervalos sobrepostos para não somar duas vezes quem conectou em mais de um aparelho.
  - [`Client.CreateIQConversation`](methods/client.md#clientcreateiqconversation): Registra uma conversa na interface legada do Zoom IQ. O catálogo marca esta ação como obsoleta em favor da criação de conversas no Zoom Revenue Accelerator.
  - [`Client.CreateIQConversationComment`](methods/client.md#clientcreateiqconversationcomment): Publica um comentário ancorado em uma conversa da API legada do Zoom IQ, podendo mencionar usuários ou equipes. Prefira o equivalente do Zoom Revenue Accelerator em integrações novas.
  - [`Client.CreateIQUserConversation`](methods/client.md#clientcreateiquserconversation): Cria uma conversa associada a um usuário específico pelo fluxo legado do Zoom IQ, mantido apenas para compatibilidade até a adoção do Zoom Revenue Accelerator.
  - [`Client.CreateMeeting`](methods/client.md#clientcreatemeeting): Cria uma reunião instantânea, agendada ou recorrente diretamente pela ferramenta bruta do Zoom, aceitando todas as regras de sala, recorrência e notificações. Não faz nova tentativa automática em caso de falha.
  - [`Client.CreateProject`](methods/client.md#clientcreateproject): Abre um novo projeto para organizar quadros brancos no Zoom, podendo já incluir quadros existentes e convidar colaboradores com notificação.
  - [`Client.CreateWhiteboard`](methods/client.md#clientcreatewhiteboard): Cria um quadro branco vazio na conta conectada do Zoom com o nome definido na requisição.
  - [`Client.CreateWhiteboardExport`](methods/client.md#clientcreatewhiteboardexport): Inicia em segundo plano uma tarefa de exportação reunindo um ou mais quadros brancos para posterior acompanhamento e download.
  - [`Client.CreateZRACRMAccounts`](methods/client.md#clientcreatezracrmaccounts): Importa ou atualiza em lote contas de CRM no Zoom Revenue Accelerator, alterando diretamente a base comercial vinculada às análises de chamadas.
  - [`Client.CreateZRACRMContacts`](methods/client.md#clientcreatezracrmcontacts): Grava em lote contatos comerciais no Zoom Revenue Accelerator para cruzar participantes de chamadas com a carteira do CRM.
  - [`Client.CreateZRACRMDeals`](methods/client.md#clientcreatezracrmdeals): Importa, atualiza ou remove negócios de CRM em lote no Zoom Revenue Accelerator; alterações enviadas neste lote modificam imediatamente os registros comerciais.
  - [`Client.CreateZRACRMLeads`](methods/client.md#clientcreatezracrmleads): Envia uma carga em lote de leads de CRM para o Zoom Revenue Accelerator, persistindo os novos registros sem desfazer automaticamente em caso de erro posterior.
  - [`Client.CreateZRACRMSettings`](methods/client.md#clientcreatezracrmsettings): Registra as configurações de integração de CRM no Zoom Revenue Accelerator, incluindo moeda, etapas de funil e padrões de link para abrir registros externos.
  - [`Client.CreateZRAConversation`](methods/client.md#clientcreatezraconversation): Adiciona uma conversa gravada ao Zoom Revenue Accelerator associando anfitrião, participantes, negócio de CRM, linha do tempo e origem da mídia.
  - [`Client.CreateZRAConversationComment`](methods/client.md#clientcreatezraconversationcomment): Publica um comentário em uma conversa do Zoom Revenue Accelerator, com suporte a marcação de tempo na gravação, visibilidade privada e menções a pessoas ou equipes.
  - [`Client.CreateZRAUserConversation`](methods/client.md#clientcreatezrauserconversation): Cadastra uma conversa diretamente vinculada a um usuário no Zoom Revenue Accelerator informando assunto e horário de início.
  - [`Client.DeleteIQConversation`](methods/client.md#clientdeleteiqconversation): Remove permanentemente uma conversa armazenada no Zoom IQ, eliminando o registro sem possibilidade de desfazer pela API.
  - [`Client.DeleteIQConversationComment`](methods/client.md#clientdeleteiqconversationcomment): Apaga definitivamente um comentário em uma conversa do fluxo legado do Zoom IQ. Para novas integrações, prefira o método equivalente do Zoom Revenue Accelerator.
  - [`Client.DeleteIQDealActivities`](methods/client.md#clientdeleteiqdealactivities): Exclui de forma irreversível uma ou mais atividades vinculadas a um negócio no Zoom IQ legado. Recomenda-se migrar novos fluxos para o Zoom Revenue Accelerator.
  - [`Client.DeleteMeeting`](methods/client.md#clientdeletemeeting): Cancela ou exclui permanentemente uma reunião agendada ou uma ocorrência específica de série recorrente, podendo notificar anfitriões e inscritos por e-mail sobre o cancelamento.
  - [`Client.DeleteMeetingRecordings`](methods/client.md#clientdeletemeetingrecordings): Move todas as gravações em nuvem de uma reunião para a lixeira ou apaga todo o conjunto permanentemente quando a ação de exclusão definitiva é escolhida.
  - [`Client.DeleteProject`](methods/client.md#clientdeleteproject): Exclui permanentemente um projeto de quadros brancos da conta Zoom sem possibilidade de reversão automática.
  - [`Client.DeleteProjectCollaborator`](methods/client.md#clientdeleteprojectcollaborator): Revoga imediatamente a permissão de um colaborador específico em um projeto de quadros brancos.
  - [`Client.DeleteRecordingFile`](methods/client.md#clientdeleterecordingfile): Envia um único arquivo de gravação para a lixeira ou o elimina permanentemente da nuvem do Zoom sem remover os demais arquivos da mesma reunião.
  - [`Client.DeleteRecordings`](methods/client.md#clientdeleterecordings): Move gravações em nuvem para a lixeira por padrão ou apaga os arquivos de forma definitiva quando a exclusão permanente e a confirmação explícita são ativadas juntas. Se um arquivo específico não for indicado, remove todas as gravações da reunião.
  - [`Client.DeleteWhiteboard`](methods/client.md#clientdeletewhiteboard): Exclui permanentemente um quadro branco do Zoom; após concluída, a remoção não pode ser desfeita pela integração.
  - [`Client.DeleteWhiteboardCollaborator`](methods/client.md#clientdeletewhiteboardcollaborator): Retira o acesso de um colaborador em um quadro branco específico, removendo suas permissões de visualização e edição.
  - [`Client.DeleteZRACRMSettings`](methods/client.md#clientdeletezracrmsettings): Apaga definitivamente a configuração de integração de CRM ativa no Zoom Revenue Accelerator, interrompendo o vínculo configurado na conta.
  - [`Client.DeleteZRAConversation`](methods/client.md#clientdeletezraconversation): Apaga de maneira irreversível uma conversa do Zoom Revenue Accelerator, incluindo sua análise associada na plataforma.
  - [`Client.DeleteZRAConversationComment`](methods/client.md#clientdeletezraconversationcomment): Exclui permanentemente um comentário específico dentro de uma conversa do Zoom Revenue Accelerator.
  - [`Client.DeleteZRADealActivities`](methods/client.md#clientdeletezradealactivities): Remove permanentemente as atividades indicadas de um negócio no Zoom Revenue Accelerator.
  - [`Client.DownloadImportedWhiteboardFile`](methods/client.md#clientdownloadimportedwhiteboardfile): Baixa um arquivo previamente importado dentro de um quadro branco identificado pelo par de IDs do quadro e do arquivo.
  - [`Client.DownloadRecordingFile`](methods/client.md#clientdownloadrecordingfile): Realiza o download de um arquivo de gravação ou transcrição usando a URL HTTPS de download devolvida pela listagem de gravações do Zoom.
  - [`Client.DownloadWhiteboardExport`](methods/client.md#clientdownloadwhiteboardexport): Baixa o pacote finalizado de uma exportação de quadros brancos a partir do identificador da tarefa assíncrona concluída.
  - [`Client.DownloadWhiteboardSessionActivity`](methods/client.md#clientdownloadwhiteboardsessionactivity): Baixa o arquivo compactado com o registro detalhado de atividades ocorridas em uma sessão de quadro branco.
  - [`Client.GetDailyUsageReport`](methods/client.md#clientgetdailyusagereport): Consulta o relatório diário de uso da conta Zoom para um mês e ano determinados, podendo restringir os números a um grupo específico.
  - [`Client.GetIQConversationComments`](methods/client.md#clientgetiqconversationcomments): Busca os comentários registrados em uma conversa pelo endpoint legado do Zoom IQ com paginação por cursor. Em projetos novos, prefira a consulta equivalente do Zoom Revenue Accelerator.
  - [`Client.GetIQConversationContentAnalysis`](methods/client.md#clientgetiqconversationcontentanalysis): Recupera a análise de conteúdo produzida pelo Zoom IQ para uma conversa, trazendo tópicos, palavras-chave e indicadores detectados na gravação.
  - [`Client.GetIQConversationInteractions`](methods/client.md#clientgetiqconversationinteractions): Obtém as métricas de interação de uma conversa no fluxo legado do Zoom IQ, como ritmo de fala e trocas entre participantes. Prefira o método do Zoom Revenue Accelerator em integrações novas.
  - [`Client.GetIQConversationScorecards`](methods/client.md#clientgetiqconversationscorecards): Consulta os cartões de avaliação preenchidos para uma conversa pela interface legada do Zoom IQ. Para novas integrações, utilize a consulta do Zoom Revenue Accelerator.
  - [`Client.GetIQDeal`](methods/client.md#clientgetiqdeal): Busca os detalhes cadastrados para um negócio específico registrado no Zoom IQ.
  - [`Client.GetIQDealActivities`](methods/client.md#clientgetiqdealactivities): Lista de forma paginada as atividades relacionadas a um negócio pelo fluxo legado do Zoom IQ. Prefira a consulta do Zoom Revenue Accelerator para novas integrações.
  - [`Client.GetIQUserConversationPlaylists`](methods/client.md#clientgetiquserconversationplaylists): Recupera as playlists de conversas pertencentes a um usuário pelo fluxo legado do Zoom IQ. Novas integrações devem preferir o método do Zoom Revenue Accelerator.
  - [`Client.GetMarketplaceUserApps`](methods/client.md#clientgetmarketplaceuserapps): Lista os aplicativos do Zoom Marketplace instalados na conta de um usuário específico com suporte a paginação.
  - [`Client.GetMarketplaceUserEntitlements`](methods/client.md#clientgetmarketplaceuserentitlements): Consulta as licenças e direitos de uso de aplicativos do Zoom Marketplace atribuídos a um usuário.
  - [`Client.GetMeeting`](methods/client.md#clientgetmeeting): Retorna a configuração completa de uma reunião do Zoom, incluindo link de entrada, horário, recorrência e ocorrências anteriores quando solicitadas.
  - [`Client.GetMeetingRecordings`](methods/client.md#clientgetmeetingrecordings): Consulta diretamente a ferramenta bruta de gravações em nuvem de uma reunião, permitindo pedir o token temporário de download e definir seu tempo de validade.
  - [`Client.GetMeetingSummary`](methods/client.md#clientgetmeetingsummary): Busca diretamente o resumo bruto produzido pelo Zoom AI Companion para o UUID de uma instância encerrada de reunião.
  - [`Client.GetMeetingTranscript`](methods/client.md#clientgetmeetingtranscript): Recupera o arquivo ou texto bruto da transcrição de uma reunião gravada em nuvem pela chamada direta à ferramenta do Composio.
  - [`Client.GetPastMeetingParticipants`](methods/client.md#clientgetpastmeetingparticipants): Obtém uma página de participantes que compareceram a uma reunião encerrada, com horários de entrada, saída e duração individual.
  - [`Client.GetProject`](methods/client.md#clientgetproject): Retorna os metadados detalhados de um projeto de quadros brancos identificado pelo seu ID.
  - [`Client.GetUser`](methods/client.md#clientgetuser): Lê o perfil completo de um usuário da conta Zoom a partir do identificador ou e-mail, com opções de busca por ID único e e-mail criptografado.
  - [`Client.GetUserSettings`](methods/client.md#clientgetusersettings): Consulta as preferências e políticas aplicadas a um usuário do Zoom, podendo filtrar blocos específicos ou incluir campos personalizados.
  - [`Client.GetWebinar`](methods/client.md#clientgetwebinar): Recupera a ficha completa de um webinar agendado ou recorrente, incluindo detalhes de uma ocorrência específica ou do histórico anterior.
  - [`Client.GetWhiteboard`](methods/client.md#clientgetwhiteboard): Consulta os dados principais de um quadro branco do Zoom, como título, projeto associado, datas e propriedades de compartilhamento.
  - [`Client.GetWhiteboardExportStatus`](methods/client.md#clientgetwhiteboardexportstatus): Verifica em que etapa está uma tarefa de exportação de quadros brancos iniciada anteriormente.
  - [`Client.GetWhiteboardSession`](methods/client.md#clientgetwhiteboardsession): Retorna os dados e eventos de uma sessão específica de colaboração em quadro branco com paginação por cursor.
  - [`Client.GetZRAConversationComments`](methods/client.md#clientgetzraconversationcomments): Lista de forma paginada todos os comentários publicados em uma conversa do Zoom Revenue Accelerator.
  - [`Client.GetZRAConversationInteractions`](methods/client.md#clientgetzraconversationinteractions): Consulta os eventos e indicadores de interação registrados durante uma conversa no Zoom Revenue Accelerator.
  - [`Client.GetZRAConversationScorecards`](methods/client.md#clientgetzraconversationscorecards): Obtém os cartões de avaliação associados a uma conversa analisada no Zoom Revenue Accelerator.
  - [`Client.GetZRADealActivities`](methods/client.md#clientgetzradealactivities): Recupera de forma paginada as atividades comerciais vinculadas a um negócio no Zoom Revenue Accelerator.
  - [`Client.ImportWhiteboard`](methods/client.md#clientimportwhiteboard): Converte um arquivo previamente enviado em um novo quadro branco, definindo proprietário, projeto de destino e colaboradores iniciais.
  - [`Client.ListAllRecordings`](methods/client.md#clientlistallrecordings): Lista todas as gravações em nuvem de um usuário em um intervalo de datas, com opção de consultar itens ativos ou enviados à lixeira.
  - [`Client.ListArchivedFiles`](methods/client.md#clientlistarchivedfiles): Consulta os arquivos arquivados para conformidade na conta Zoom dentro de uma janela de datas e opcionalmente por grupo.
  - [`Client.ListDevices`](methods/client.md#clientlistdevices): Lista os equipamentos cadastrados na conta Zoom com filtros por tipo, fabricante, modelo, sistema operacional, status e gestão ZDM.
  - [`Client.ListIQConversations`](methods/client.md#clientlistiqconversations): Lista de forma paginada as conversas registradas pelo fluxo legado do Zoom IQ. Para novas integrações, prefira a listagem do Zoom Revenue Accelerator.
  - [`Client.ListIQDeals`](methods/client.md#clientlistiqdeals): Retorna uma página de negócios cadastrados no Zoom IQ legado. Recomenda-se adotar a listagem do Zoom Revenue Accelerator em projetos novos.
  - [`Client.ListMarketplaceAppCustomFields`](methods/client.md#clientlistmarketplaceappcustomfields): Consulta a relação de campos personalizados configurados para aplicativos do Zoom Marketplace na conta.
  - [`Client.ListMeetingNotes`](methods/client.md#clientlistmeetingnotes): Lista os documentos de anotações associados a uma reunião específica do Zoom.
  - [`Client.ListMeetingRegistrants`](methods/client.md#clientlistmeetingregistrants): Lista os inscritos de uma reunião com filtro por situação (pendente, aprovado ou recusado) e por ocorrência em séries recorrentes.
  - [`Client.ListMeetingSummaryTemplates`](methods/client.md#clientlistmeetingsummarytemplates): Obtém os modelos de resumo do Zoom AI Companion disponíveis para o usuário informado.
  - [`Client.ListMeetings`](methods/client.md#clientlistmeetings): Consulta diretamente uma página de reuniões de um usuário filtrando por categoria (agendadas, ao vivo, futuras ou anteriores) e por intervalo de datas.
  - [`Client.ListPastMeetingInstances`](methods/client.md#clientlistpastmeetinginstances): Lista todas as instâncias já encerradas de uma reunião numérica, devolvendo o UUID e o horário de início de cada realização.
  - [`Client.ListProjectCollaborators`](methods/client.md#clientlistprojectcollaborators): Retorna de forma paginada as pessoas e canais com permissão de acesso em um projeto de quadros brancos.
  - [`Client.ListProjects`](methods/client.md#clientlistprojects): Lista os projetos de quadros brancos pertencentes a um usuário com suporte a pesquisa por nome e paginação.
  - [`Client.ListRecordingRegistrants`](methods/client.md#clientlistrecordingregistrants): Lista as pessoas cadastradas para assistir a uma gravação em nuvem filtrando pelo status da inscrição.
  - [`Client.ListTasks`](methods/client.md#clientlisttasks): Consulta tarefas na conta Zoom com filtros combinados de responsável, status, prazo, busca textual, origem, favoritos e ordenação.
  - [`Client.ListUserCollaborationDevices`](methods/client.md#clientlistusercollaborationdevices): Lista os dispositivos de colaboração associados a um usuário específico da conta Zoom.
  - [`Client.ListUsers`](methods/client.md#clientlistusers): Lista os usuários cadastrados na conta Zoom permitindo filtrar por status cadastral, papel de permissão e tipo de licença.
  - [`Client.ListWebinarParticipants`](methods/client.md#clientlistwebinarparticipants): Retorna de forma paginada as pessoas que efetivamente assistiram a um webinar encerrado.
  - [`Client.ListWebinarRegistrants`](methods/client.md#clientlistwebinarregistrants): Lista os inscritos de um webinar com filtros por status de aprovação, ocorrência recorrente e origem de rastreamento.
  - [`Client.ListWebinars`](methods/client.md#clientlistwebinars): Lista os webinars vinculados a um usuário do Zoom filtrando por categoria e paginação.
  - [`Client.ListWhiteboards`](methods/client.md#clientlistwhiteboards): Lista os quadros brancos disponíveis na conta com filtros por proprietário, projeto, palavra-chave e intervalo de datas.
  - [`Client.ListZRACRMAccounts`](methods/client.md#clientlistzracrmaccounts): Consulta contas de CRM sincronizadas no Zoom Revenue Accelerator a partir de uma lista de identificadores.
  - [`Client.ListZRACRMContacts`](methods/client.md#clientlistzracrmcontacts): Busca contatos de CRM sincronizados no Zoom Revenue Accelerator usando seus identificadores separados por vírgula.
  - [`Client.ListZRACRMDeals`](methods/client.md#clientlistzracrmdeals): Consulta negócios de CRM armazenados no Zoom Revenue Accelerator a partir dos seus identificadores.
  - [`Client.ListZRACRMLeads`](methods/client.md#clientlistzracrmleads): Recupera leads de CRM sincronizados no Zoom Revenue Accelerator informando os identificadores desejados.
  - [`Client.ListZRACRMSettings`](methods/client.md#clientlistzracrmsettings): Lê a configuração atual de integração de CRM cadastrada no Zoom Revenue Accelerator.
  - [`Client.ListZRAConversations`](methods/client.md#clientlistzraconversations): Lista conversas do Zoom Revenue Accelerator filtrando por período, anfitrião, participante, equipe, negócio ou tipo de chamada.
  - [`Client.ListZRADeals`](methods/client.md#clientlistzradeals): Lista de forma paginada os negócios acompanhados no Zoom Revenue Accelerator.
  - [`Client.ListZRAScheduled`](methods/client.md#clientlistzrascheduled): Lista as reuniões futuras já agendadas para gravação e análise automática pelo Zoom Revenue Accelerator.
  - [`Client.ListZRASettingsIndicators`](methods/client.md#clientlistzrasettingsindicators): Lista os indicadores de acompanhamento configurados no Zoom Revenue Accelerator, podendo filtrar por tipo ou categoria.
  - [`Client.ListZRAUserConversationPlaylists`](methods/client.md#clientlistzrauserconversationplaylists): Lista as playlists de conversas pertencentes a um usuário no Zoom Revenue Accelerator.
  - [`Client.MeetingRecordings`](methods/client.md#clientmeetingrecordings): Busca os metadados e arquivos de gravação em nuvem de uma reunião ou webinar, aplicando codificação dupla automática no UUID e protegendo senha e token temporário de download.
  - [`Client.MeetingSummary`](methods/client.md#clientmeetingsummary): Recupera o resumo gerado pelo Zoom AI Companion usando diretamente o UUID da instância ou localizando primeiro a instância encerrada mais recente a partir do número da reunião.
  - [`Client.MeetingTranscript`](methods/client.md#clientmeetingtranscript): Obtém a transcrição de uma reunião gravada preservando o texto integral e separando automaticamente cada bloco de fala WebVTT com marcação de tempo e interlocutor.
  - [`Client.MoveWhiteboardsToProject`](methods/client.md#clientmovewhiteboardstoproject): Move um ou mais quadros brancos para dentro do projeto de destino especificado.
  - [`Client.RemoveWhiteboardClassification`](methods/client.md#clientremovewhiteboardclassification): Retira o rótulo de classificação atualmente aplicado a um quadro branco do Zoom.
  - [`Client.RemoveWhiteboardsFromProject`](methods/client.md#clientremovewhiteboardsfromproject): Desvincula permanentemente os quadros brancos indicados do projeto especificado, retirando-os daquela organização.
  - [`Client.ScheduleMeeting`](methods/client.md#clientschedulemeeting): Agenda uma reunião no Zoom preservando a hora de relógio no fuso IANA informado, sem deslocar o horário por conta do servidor, e protege senha e link de anfitrião no retorno. Nunca repete a escrita automaticamente.
  - [`Client.SearchCompanyContacts`](methods/client.md#clientsearchcompanycontacts): Pesquisa contatos no diretório interno da empresa no Zoom por nome, sobrenome ou e-mail, podendo incluir o status de presença atual.
  - [`Client.UpcomingMeetings`](methods/client.md#clientupcomingmeetings): Percorre automaticamente as páginas de reuniões de um usuário, preserva os IDs numéricos como texto sem perda de precisão e interrompe o laço caso o servidor repita um token de página.
  - [`Client.UpdateClassificationLabel`](methods/client.md#clientupdateclassificationlabel): Atualiza nome, cor, descrição, link de política, nível de sensibilidade ou comportamento padrão de um rótulo de classificação.
  - [`Client.UpdateIQConversationComment`](methods/client.md#clientupdateiqconversationcomment): Edita o texto, as menções ou a marcação de tempo de um comentário na interface legada do Zoom IQ. Para novas integrações, prefira o método do Zoom Revenue Accelerator.
  - [`Client.UpdateIQConversationHost`](methods/client.md#clientupdateiqconversationhost): Transfere o anfitrião de uma conversa no fluxo legado do Zoom IQ para outro usuário ou e-mail. Novas integrações devem utilizar o Zoom Revenue Accelerator.
  - [`Client.UpdateMeeting`](methods/client.md#clientupdatemeeting): Altera horário, título, pauta, recorrência ou configurações de segurança de uma reunião já agendada, podendo propagar a mudança para o calendário vinculado.
  - [`Client.UpdateProject`](methods/client.md#clientupdateproject): Renomeia um projeto de quadros brancos existente preservando seus quadros e colaboradores atuais.
  - [`Client.UpdateProjectCollaborators`](methods/client.md#clientupdateprojectcollaborators): Atualiza os papéis e níveis de permissão dos colaboradores já associados a um projeto de quadros brancos.
  - [`Client.UpdateTask`](methods/client.md#clientupdatetask): Modifica título, descrição, prazo, prioridade, status, favorito ou visibilidade pública de uma tarefa cadastrada no Zoom.
  - [`Client.UpdateWhiteboardCollaborator`](methods/client.md#clientupdatewhiteboardcollaborator): Altera os papéis de acesso dos colaboradores vinculados a um quadro branco específico.
  - [`Client.UpdateWhiteboardShareSettings`](methods/client.md#clientupdatewhiteboardsharesettings): Modifica as regras de link público e as políticas avançadas de compartilhamento de um quadro branco.
  - [`Client.UpdateZRAConversationComment`](methods/client.md#clientupdatezraconversationcomment): Atualiza o texto, as menções ou a marcação de tempo de um comentário já publicado em uma conversa do Zoom Revenue Accelerator.
  - [`Client.UpdateZRAConversationHost`](methods/client.md#clientupdatezraconversationhost): Altera o anfitrião responsável por uma conversa no Zoom Revenue Accelerator.
  - [`Client.UploadWhiteboardFile`](methods/client.md#clientuploadwhiteboardfile): Envia um arquivo para o serviço de quadros brancos do Zoom, disponibilizando um identificador para uso ou importação posterior.
  - [`Client.ValidateMarketplaceAppManifest`](methods/client.md#clientvalidatemarketplaceappmanifest): Valida a estrutura e os campos de um manifesto de aplicativo do Zoom Marketplace, opcionalmente comparando com um aplicativo já existente.
  - [`Client.Version`](methods/client.md#clientversion): Devolve a versão ativa do catálogo Zoom no Composio que o cliente envia em todas as execuções de ferramentas.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão de conta conectada do Composio enviado em todas as chamadas de ferramentas do Zoom feitas pelo cliente.
  - [`WithUserID`](#withuserid): Configura o identificador padrão de usuário final no Composio repassado em todas as execuções feitas pelo cliente do Zoom.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do catálogo Zoom no Composio por uma versão específica escolhida pela aplicação.
- [Funções auxiliares](#funções-auxiliares)
  - [`EncodeZoomUUID`](#encodezoomuuid): Aplica dupla codificação de URL quando o identificador de reunião do Zoom começa com barra ou contém barra dupla, devolvendo IDs numéricos intactos.
  - [`NewClient`](#newclient): Cria um cliente tipado do Zoom apoiado em uma conexão Composio já existente, aplicando as opções de conta conectada, usuário final e versão do catálogo.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente base do Composio e o cliente do Zoom lendo a chave de API e os padrões opcionais diretamente das variáveis de ambiente.
  - [`NewProtectedValue`](#newprotectedvalue): Envolve uma credencial sensível do Zoom, como senha de reunião, link de anfitrião ou token de download, para impedir vazamento acidental em logs.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão de conta conectada do Composio enviado em todas as chamadas de ferramentas do Zoom feitas pelo cliente.

**Quando usar:** Ao fixar um cliente dedicado para uma única conta Zoom conectada no Composio, evitando informar a conexão em cada chamada.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada no Composio, sem espaços vazios. |

**Retorno:** `Option`. Opção de configuração validada para uso na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := zoom.NewClient(cc, zoom.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão de usuário final no Composio repassado em todas as execuções feitas pelo cliente do Zoom.

**Quando usar:** Em sistemas multiusuário onde cada instância de cliente atua em nome de um usuário específico cadastrado no Composio.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final no Composio. |

**Retorno:** `Option`. Opção funcional pronta para ser passada ao construtor do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := zoom.NewClient(cc, zoom.WithUserID("usr_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada do catálogo Zoom no Composio por uma versão específica escolhida pela aplicação.

**Quando usar:** Para testar uma revisão mais recente do catálogo de ferramentas do Zoom no Composio ou travar o sistema em uma versão homologada.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Identificador da versão do catálogo Zoom no Composio, sem espaços vazios. |

**Retorno:** `Option`. Opção funcional que aplica a versão escolhida na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := zoom.NewClient(cc, zoom.WithVersion(zoom.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### EncodeZoomUUID

Aplica dupla codificação de URL quando o identificador de reunião do Zoom começa com barra ou contém barra dupla, devolvendo IDs numéricos intactos.

**Quando usar:** Antes de montar consultas manuais com UUIDs de instâncias passadas do Zoom que podem conter barras e quebrariam rotas se enviados sem codificação dupla.

```go
func EncodeZoomUUID(id string) string
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador numérico da reunião ou UUID bruto retornado pela API do Zoom. |

**Retorno:** `string`. Identificador aparado e duplamente codificado quando necessário para chamadas ao Zoom.

**Exemplo:**

```go
codificado := zoom.EncodeZoomUUID("/ab//cd==")
fmt.Println(codificado)
```

### NewClient

Cria um cliente tipado do Zoom apoiado em uma conexão Composio já existente, aplicando as opções de conta conectada, usuário final e versão do catálogo.

**Quando usar:** Quando sua aplicação já mantém um cliente base do Composio compartilhado entre várias integrações e precisa reaproveitar o mesmo pool HTTP para o Zoom.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base do Composio já autenticado que executará as chamadas de ferramentas do Zoom. |
| `opts` | `...Option` | Não | Opções funcionais opcionais para fixar conta conectada, usuário padrão ou versão do catálogo Zoom. |

**Retorno:** `(*Client, error)`. Instância pronta do cliente do Zoom ou erro de validação dos argumentos.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := zoom.NewClient(cc,
	zoom.WithConnectedAccountID("ca_exemplo_01"),
	zoom.WithUserID("usr_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa o cliente base do Composio e o cliente do Zoom lendo a chave de API e os padrões opcionais diretamente das variáveis de ambiente.

**Quando usar:** Na inicialização de serviços backend, CLIs ou workers que recebem credenciais por variáveis de ambiente e precisam de configuração enxuta.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções adicionais que sobrescrevem os valores lidos das variáveis de ambiente do Zoom. |

**Retorno:** `(*Client, error)`. Cliente do Zoom configurado a partir do ambiente ou erro caso falte autenticação.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Zoom recusou a operação ou retornou falha ao processar o pedido. Inspecione o código e o status HTTP no erro para ajustar os dados ou permissões da conta conectada antes de tentar de novo.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu executar a ferramenta solicitada, normalmente por conta conectada inválida, parâmetros obrigatórios ausentes ou versão incompatível. Confirme o identificador da conta conectada e revise os campos enviados.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi enviada ao Composio, mas a resposta voltou ilegível ou incompleta. Consulte o recurso no Zoom para verificar se a alteração foi gravada antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou sem permissão para esta conta. Revise a variável de ambiente de autenticação e gere uma chave válida no painel do Composio.
- `composio.ErrRateLimited`: O limite de requisições por minuto do Composio ou do Zoom foi atingido. Aguarde o intervalo indicado nos cabeçalhos da resposta e reduza a cadência das chamadas.
- `context.DeadlineExceeded`: O prazo definido no contexto expirou antes de a resposta chegar do Composio. Aumente o tempo limite do contexto ou verifique a conectividade de rede antes de tentar novamente.

**Exemplo:**

```go
c, err := zoom.NewClientFromEnv(
	zoom.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewProtectedValue

Envolve uma credencial sensível do Zoom, como senha de reunião, link de anfitrião ou token de download, para impedir vazamento acidental em logs.

**Quando usar:** Ao armazenar ou trafegar segredos do Zoom entre camadas da aplicação garantindo que formatações padrão imprimam apenas o marcador mascarado.

```go
func NewProtectedValue(v string) ProtectedValue
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `string` | Sim | Texto sensível original que será protegido contra exibição direta. |

**Retorno:** `ProtectedValue`. Valor protegido cujo segredo só é lido explicitamente pelo método de leitura interna.

**Exemplo:**

```go
segredo := zoom.NewProtectedValue("senha-exemplo-2026")
fmt.Println(segredo.String(), segredo.IsZero())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261210_00"` | Versão padrão do catálogo Zoom no Composio fixada pelo cliente quando nenhuma outra versão é informada. |
| `SlugAddMeetingRegistrant` | `"ZOOM_ADD_A_MEETING_REGISTRANT"` | Identificador da ação do Composio que inscreve um participante em uma reunião do Zoom. |
| `SlugAddProjectCollaborators` | `"ZOOM_ADD_PROJECT_COLLABORATORS"` | Identificador da ação do Composio que adiciona colaboradores a um projeto de quadros brancos. |
| `SlugAddWebinarRegistrant` | `"ZOOM_ADD_A_WEBINAR_REGISTRANT"` | Identificador da ação do Composio que cadastra um inscrito em um webinar do Zoom. |
| `SlugAddWhiteboardCollaborator` | `"ZOOM_ADD_WHITEBOARD_COLLABORATOR"` | Identificador da ação do Composio que concede acesso de colaboração em um quadro branco. |
| `SlugApplyWhiteboardClassification` | `"ZOOM_APPLY_CLASSIFICATION_TO_WHITEBOARD"` | Identificador da ação do Composio que aplica um rótulo de classificação a um quadro branco. |
| `SlugCreateIQConversation` | `"ZOOM_CREATE_IQ_CONVERSATION"` | Identificador da ação legada do Composio que cria uma conversa no Zoom IQ. |
| `SlugCreateIQConversationComment` | `"ZOOM_CREATE_IQ_CONVERSATION_COMMENT"` | Identificador da ação legada do Composio que publica um comentário em conversa do Zoom IQ. |
| `SlugCreateIQUserConversation` | `"ZOOM_CREATE_IQ_USER_CONVERSATION"` | Identificador da ação legada do Composio que registra uma conversa vinculada a um usuário no Zoom IQ. |
| `SlugCreateMeeting` | `"ZOOM_CREATE_A_MEETING"` | Identificador da ação do Composio que agenda ou cria uma nova reunião no Zoom. |
| `SlugCreateProject` | `"ZOOM_CREATE_PROJECT"` | Identificador da ação do Composio que cria um projeto para agrupar quadros brancos. |
| `SlugCreateWhiteboard` | `"ZOOM_CREATE_WHITEBOARD"` | Identificador da ação do Composio que cria um novo quadro branco no Zoom. |
| `SlugCreateWhiteboardExport` | `"ZOOM_CREATE_WHITEBOARD_EXPORT"` | Identificador da ação do Composio que inicia uma tarefa de exportação de quadros brancos. |
| `SlugCreateZRACRMAccounts` | `"ZOOM_CREATE_ZRA_CRM_ACCOUNTS"` | Identificador da ação do Composio que importa contas de CRM em lote no Zoom Revenue Accelerator. |
| `SlugCreateZRACRMContacts` | `"ZOOM_CREATE_ZRA_CRM_CONTACTS"` | Identificador da ação do Composio que importa contatos de CRM em lote no Zoom Revenue Accelerator. |
| `SlugCreateZRACRMDeals` | `"ZOOM_CREATE_ZRA_CRM_DEALS"` | Identificador da ação do Composio que importa ou remove negócios de CRM em lote no Zoom Revenue Accelerator. |
| `SlugCreateZRACRMLeads` | `"ZOOM_CREATE_ZRA_CRM_LEADS"` | Identificador da ação do Composio que importa leads de CRM em lote no Zoom Revenue Accelerator. |
| `SlugCreateZRACRMSettings` | `"ZOOM_CREATE_ZRA_CRM_SETTINGS"` | Identificador da ação do Composio que configura a integração de CRM no Zoom Revenue Accelerator. |
| `SlugCreateZRAConversation` | `"ZOOM_CREATE_ZRA_CONVERSATION"` | Identificador da ação do Composio que cria uma conversa no Zoom Revenue Accelerator. |
| `SlugCreateZRAConversationComment` | `"ZOOM_CREATE_ZRA_CONVERSATION_COMMENT"` | Identificador da ação do Composio que adiciona um comentário em conversa do Zoom Revenue Accelerator. |
| `SlugCreateZRAUserConversation` | `"ZOOM_CREATE_ZRA_USER_CONVERSATION"` | Identificador da ação do Composio que registra uma conversa de usuário no Zoom Revenue Accelerator. |
| `SlugDeleteIQConversation` | `"ZOOM_DELETE_IQ_CONVERSATION"` | Identificador da ação do Composio que exclui uma conversa no Zoom IQ. |
| `SlugDeleteIQConversationComment` | `"ZOOM_DELETE_IQ_CONVERSATION_COMMENT"` | Identificador da ação legada do Composio que remove um comentário de conversa do Zoom IQ. |
| `SlugDeleteIQDealActivities` | `"ZOOM_DELETE_IQ_DEAL_ACTIVITIES"` | Identificador da ação legada do Composio que exclui atividades vinculadas a um negócio no Zoom IQ. |
| `SlugDeleteMeeting` | `"ZOOM_DELETE_A_MEETING"` | Identificador da ação do Composio que cancela ou exclui uma reunião do Zoom. |
| `SlugDeleteMeetingRecordings` | `"ZOOM_DELETE_MEETING_RECORDINGS"` | Identificador da ação do Composio que envia para a lixeira ou apaga todas as gravações de uma reunião. |
| `SlugDeleteProject` | `"ZOOM_DELETE_PROJECT"` | Identificador da ação do Composio que exclui um projeto de quadros brancos. |
| `SlugDeleteProjectCollaborator` | `"ZOOM_DELETE_PROJECT_COLLABORATOR"` | Identificador da ação do Composio que revoga o acesso de um colaborador em um projeto de quadros brancos. |
| `SlugDeleteRecordingFile` | `"ZOOM_DELETE_RECORDING_FILE"` | Identificador da ação do Composio que move para a lixeira ou apaga um arquivo de gravação específico. |
| `SlugDeleteWhiteboard` | `"ZOOM_DELETE_WHITEBOARD"` | Identificador da ação do Composio que exclui um quadro branco do Zoom. |
| `SlugDeleteWhiteboardCollaborator` | `"ZOOM_DELETE_WHITEBOARD_COLLABORATOR"` | Identificador da ação do Composio que remove um colaborador de um quadro branco. |
| `SlugDeleteZRACRMSettings` | `"ZOOM_DELETE_ZRA_CRM_SETTINGS"` | Identificador da ação do Composio que apaga a configuração de CRM do Zoom Revenue Accelerator. |
| `SlugDeleteZRAConversation` | `"ZOOM_DELETE_ZRA_CONVERSATION"` | Identificador da ação do Composio que exclui uma conversa do Zoom Revenue Accelerator. |
| `SlugDeleteZRAConversationComment` | `"ZOOM_DELETE_ZRA_CONVERSATION_COMMENT"` | Identificador da ação do Composio que exclui um comentário de conversa do Zoom Revenue Accelerator. |
| `SlugDeleteZRADealActivities` | `"ZOOM_DELETE_ZRA_DEAL_ACTIVITIES"` | Identificador da ação do Composio que remove atividades de um negócio no Zoom Revenue Accelerator. |
| `SlugDownloadImportedWhiteboardFile` | `"ZOOM_DOWNLOAD_IMPORTED_WHITEBOARD_FILE"` | Identificador da ação do Composio que baixa um arquivo importado dentro de um quadro branco. |
| `SlugDownloadRecordingFile` | `"ZOOM_DOWNLOAD_RECORDING_FILE"` | Identificador da ação do Composio que baixa um arquivo de gravação ou transcrição pela URL de download. |
| `SlugDownloadWhiteboardExport` | `"ZOOM_DOWNLOAD_WHITEBOARD_EXPORT"` | Identificador da ação do Composio que baixa o pacote gerado por uma exportação de quadros brancos. |
| `SlugDownloadWhiteboardSessionActivity` | `"ZOOM_DOWNLOAD_WHITEBOARD_SESSION_ACTIVITY"` | Identificador da ação do Composio que baixa o arquivo de registro de atividades de uma sessão de quadro branco. |
| `SlugGetDailyUsageReport` | `"ZOOM_GET_DAILY_USAGE_REPORT"` | Identificador da ação do Composio que obtém o relatório diário de uso da conta no mês solicitado. |
| `SlugGetIQConversationComments` | `"ZOOM_GET_IQ_CONVERSATION_COMMENTS"` | Identificador da ação legada do Composio que consulta comentários de uma conversa do Zoom IQ. |
| `SlugGetIQConversationContentAnalysis` | `"ZOOM_GET_IQ_CONVERSATION_CONTENT_ANALYSIS"` | Identificador da ação do Composio que obtém a análise de conteúdo de uma conversa no Zoom IQ. |
| `SlugGetIQConversationInteractions` | `"ZOOM_GET_IQ_CONVERSATION_INTERACTIONS"` | Identificador da ação legada do Composio que recupera métricas de interação de uma conversa no Zoom IQ. |
| `SlugGetIQConversationScorecards` | `"ZOOM_GET_IQ_CONVERSATION_SCORECARDS"` | Identificador da ação legada do Composio que consulta os cartões de avaliação de uma conversa no Zoom IQ. |
| `SlugGetIQDeal` | `"ZOOM_GET_IQ_DEAL"` | Identificador da ação do Composio que consulta os detalhes de um negócio no Zoom IQ. |
| `SlugGetIQDealActivities` | `"ZOOM_GET_IQ_DEAL_ACTIVITIES"` | Identificador da ação legada do Composio que lista as atividades de um negócio no Zoom IQ. |
| `SlugGetIQUserConversationPlaylists` | `"ZOOM_GET_IQ_USER_CONVERSATIONS_PLAYLISTS"` | Identificador da ação legada do Composio que busca playlists de conversas de um usuário no Zoom IQ. |
| `SlugGetMarketplaceUserApps` | `"ZOOM_GET_MARKETPLACE_USER_APPS"` | Identificador da ação do Composio que lista os aplicativos do Zoom Marketplace instalados por um usuário. |
| `SlugGetMarketplaceUserEntitlements` | `"ZOOM_GET_MARKETPLACE_USER_ENTITLEMENTS"` | Identificador da ação do Composio que consulta as permissões e licenças de aplicativos de um usuário no Marketplace. |
| `SlugGetMeeting` | `"ZOOM_GET_A_MEETING"` | Identificador da ação do Composio que busca os detalhes completos de uma reunião do Zoom. |
| `SlugGetMeetingRecordings` | `"ZOOM_GET_MEETING_RECORDINGS"` | Identificador da ação do Composio que retorna os metadados e arquivos de gravação em nuvem de uma reunião. |
| `SlugGetMeetingSummary` | `"ZOOM_GET_A_MEETING_SUMMARY"` | Identificador da ação do Composio que recupera o resumo gerado pelo Zoom AI Companion para uma reunião. |
| `SlugGetMeetingTranscript` | `"ZOOM_GET_MEETING_TRANSCRIPT"` | Identificador da ação do Composio que obtém a transcrição de uma reunião gravada em nuvem. |
| `SlugGetPastMeetingParticipants` | `"ZOOM_GET_PAST_MEETING_PARTICIPANTS"` | Identificador da ação do Composio que consulta os participantes que estiveram em uma reunião encerrada. |
| `SlugGetProject` | `"ZOOM_GET_PROJECT"` | Identificador da ação do Composio que retorna os detalhes de um projeto de quadros brancos. |
| `SlugGetUser` | `"ZOOM_GET_USER"` | Identificador da ação do Composio que consulta o perfil de um usuário da conta Zoom. |
| `SlugGetUserSettings` | `"ZOOM_LIST_USERS_SETTINGS"` | Identificador da ação do Composio que lê as configurações aplicadas a um usuário do Zoom. |
| `SlugGetWebinar` | `"ZOOM_GET_A_WEBINAR"` | Identificador da ação do Composio que recupera os detalhes de um webinar agendado ou recorrente. |
| `SlugGetWhiteboard` | `"ZOOM_GET_WHITEBOARD"` | Identificador da ação do Composio que consulta os metadados de um quadro branco específico. |
| `SlugGetWhiteboardExportStatus` | `"ZOOM_GET_WHITEBOARD_EXPORT_STATUS"` | Identificador da ação do Composio que verifica o andamento de uma tarefa de exportação de quadros brancos. |
| `SlugGetWhiteboardSession` | `"ZOOM_GET_WHITEBOARD_SESSION"` | Identificador da ação do Composio que retorna os dados de uma sessão de quadro branco. |
| `SlugGetZRAConversationComments` | `"ZOOM_GET_ZRA_CONVERSATION_COMMENTS"` | Identificador da ação do Composio que lista os comentários registrados em uma conversa do Zoom Revenue Accelerator. |
| `SlugGetZRAConversationInteractions` | `"ZOOM_GET_ZRA_CONVERSATION_INTERACTIONS"` | Identificador da ação do Composio que consulta os eventos de interação de uma conversa do Zoom Revenue Accelerator. |
| `SlugGetZRAConversationScorecards` | `"ZOOM_GET_ZRA_CONVERSATION_SCORECARDS"` | Identificador da ação do Composio que recupera os cartões de avaliação de uma conversa do Zoom Revenue Accelerator. |
| `SlugGetZRADealActivities` | `"ZOOM_GET_ZRA_DEAL_ACTIVITIES"` | Identificador da ação do Composio que lista as atividades associadas a um negócio no Zoom Revenue Accelerator. |
| `SlugImportWhiteboard` | `"ZOOM_IMPORT_WHITEBOARD"` | Identificador da ação do Composio que converte um arquivo enviado em um novo quadro branco. |
| `SlugListAllRecordings` | `"ZOOM_LIST_ALL_RECORDINGS"` | Identificador da ação do Composio que lista todas as gravações em nuvem de um usuário em um período. |
| `SlugListArchivedFiles` | `"ZOOM_LIST_ARCHIVED_FILES"` | Identificador da ação do Composio que lista arquivos arquivados para conformidade em um intervalo de datas. |
| `SlugListDevices` | `"ZOOM_LIST_DEVICES"` | Identificador da ação do Composio que lista os dispositivos gerenciados na conta Zoom. |
| `SlugListIQConversations` | `"ZOOM_LIST_IQ_CONVERSATIONS"` | Identificador da ação legada do Composio que lista conversas registradas no Zoom IQ. |
| `SlugListIQDeals` | `"ZOOM_LIST_IQ_DEALS"` | Identificador da ação legada do Composio que lista negócios cadastrados no Zoom IQ. |
| `SlugListMarketplaceAppCustomFields` | `"ZOOM_LIST_MARKETPLACE_APP_CUSTOM_FIELDS"` | Identificador da ação do Composio que lista os campos personalizados de aplicativos do Marketplace. |
| `SlugListMeetingNotes` | `"ZOOM_LIST_MEETING_NOTES"` | Identificador da ação do Composio que lista documentos de anotações associados a uma reunião. |
| `SlugListMeetingRegistrants` | `"ZOOM_LIST_MEETING_REGISTRANTS"` | Identificador da ação do Composio que lista os inscritos de uma reunião. |
| `SlugListMeetingSummaryTemplates` | `"ZOOM_LIST_MEETING_SUMMARY_TEMPLATES"` | Identificador da ação do Composio que lista os modelos de resumo do AI Companion disponíveis para um usuário. |
| `SlugListMeetings` | `"ZOOM_LIST_MEETINGS"` | Identificador da ação do Composio que lista reuniões agendadas, ao vivo ou anteriores de um usuário. |
| `SlugListPastMeetingInstances` | `"ZOOM_LIST_PAST_MEETING_INSTANCES"` | Identificador da ação do Composio que lista as instâncias encerradas de uma reunião. |
| `SlugListProjectCollaborators` | `"ZOOM_LIST_PROJECT_COLLABORATORS"` | Identificador da ação do Composio que lista os colaboradores de um projeto de quadros brancos. |
| `SlugListProjects` | `"ZOOM_LIST_PROJECTS"` | Identificador da ação do Composio que lista os projetos de quadros brancos de um usuário. |
| `SlugListRecordingRegistrants` | `"ZOOM_LIST_RECORDING_REGISTRANTS"` | Identificador da ação do Composio que lista as pessoas inscritas para assistir a uma gravação em nuvem. |
| `SlugListTasks` | `"ZOOM_LIST_TASKS"` | Identificador da ação do Composio que lista tarefas da conta com filtros de status, prazo e responsável. |
| `SlugListUserCollaborationDevices` | `"ZOOM_LIST_USERS_COLLABORATION_DEVICES"` | Identificador da ação do Composio que lista os dispositivos de colaboração vinculados a um usuário. |
| `SlugListUsers` | `"ZOOM_LIST_USERS"` | Identificador da ação do Composio que lista os usuários da conta Zoom. |
| `SlugListWebinarParticipants` | `"ZOOM_LIST_WEBINAR_PARTICIPANTS"` | Identificador da ação do Composio que lista os participantes de um webinar encerrado. |
| `SlugListWebinarRegistrants` | `"ZOOM_LIST_WEBINAR_REGISTRANTS"` | Identificador da ação do Composio que lista os inscritos de um webinar. |
| `SlugListWebinars` | `"ZOOM_LIST_WEBINARS"` | Identificador da ação do Composio que lista os webinars vinculados a um usuário. |
| `SlugListWhiteboards` | `"ZOOM_LIST_WHITEBOARDS"` | Identificador da ação do Composio que lista os quadros brancos acessíveis na conta. |
| `SlugListZRACRMAccounts` | `"ZOOM_LIST_ZRA_CRM_ACCOUNTS"` | Identificador da ação do Composio que consulta contas de CRM sincronizadas no Zoom Revenue Accelerator. |
| `SlugListZRACRMContacts` | `"ZOOM_LIST_ZRA_CRM_CONTACTS"` | Identificador da ação do Composio que consulta contatos de CRM sincronizados no Zoom Revenue Accelerator. |
| `SlugListZRACRMDeals` | `"ZOOM_LIST_ZRA_CRM_DEALS"` | Identificador da ação do Composio que consulta negócios de CRM sincronizados no Zoom Revenue Accelerator. |
| `SlugListZRACRMLeads` | `"ZOOM_LIST_ZRA_CRM_LEADS"` | Identificador da ação do Composio que consulta leads de CRM sincronizados no Zoom Revenue Accelerator. |
| `SlugListZRACRMSettings` | `"ZOOM_LIST_ZRA_CRM_SETTINGS"` | Identificador da ação do Composio que lê as configurações de CRM ativas no Zoom Revenue Accelerator. |
| `SlugListZRAConversations` | `"ZOOM_LIST_ZRA_CONVERSATIONS"` | Identificador da ação do Composio que lista conversas do Zoom Revenue Accelerator com filtros por período, equipe ou negócio. |
| `SlugListZRADeals` | `"ZOOM_LIST_ZRA_DEALS"` | Identificador da ação do Composio que lista os negócios acompanhados no Zoom Revenue Accelerator. |
| `SlugListZRAScheduled` | `"ZOOM_LIST_ZRA_SCHEDULED"` | Identificador da ação do Composio que lista reuniões agendadas para gravação e análise no Zoom Revenue Accelerator. |
| `SlugListZRASettingsIndicators` | `"ZOOM_LIST_ZRA_SETTINGS_INDICATORS"` | Identificador da ação do Composio que lista os indicadores configurados nas definições do Zoom Revenue Accelerator. |
| `SlugListZRAUserConversationPlaylists` | `"ZOOM_LIST_ZRA_USER_CONVERSATION_PLAYLISTS"` | Identificador da ação do Composio que lista as playlists de conversas de um usuário no Zoom Revenue Accelerator. |
| `SlugMoveWhiteboardsToProject` | `"ZOOM_MOVE_WHITEBOARDS_TO_PROJECT"` | Identificador da ação do Composio que move quadros brancos para dentro de um projeto. |
| `SlugRemoveWhiteboardClassification` | `"ZOOM_REMOVE_WHITEBOARD_CLASSIFICATION"` | Identificador da ação do Composio que remove o rótulo de classificação de um quadro branco. |
| `SlugRemoveWhiteboardsFromProject` | `"ZOOM_REMOVE_WHITEBOARDS_FROM_PROJECT"` | Identificador da ação do Composio que desvincula quadros brancos de um projeto. |
| `SlugSearchCompanyContacts` | `"ZOOM_SEARCH_COMPANY_CONTACTS"` | Identificador da ação do Composio que pesquisa contatos internos no diretório da empresa no Zoom. |
| `SlugUpdateClassificationLabel` | `"ZOOM_UPDATE_CLASSIFICATION_LABEL"` | Identificador da ação do Composio que atualiza nome, cor, descrição ou prioridade de um rótulo de classificação. |
| `SlugUpdateIQConversationComment` | `"ZOOM_UPDATE_IQ_CONVERSATION_COMMENT"` | Identificador da ação legada do Composio que edita um comentário em conversa do Zoom IQ. |
| `SlugUpdateIQConversationHost` | `"ZOOM_UPDATE_IQ_CONVERSATION_HOST"` | Identificador da ação legada do Composio que altera o anfitrião de uma conversa no Zoom IQ. |
| `SlugUpdateMeeting` | `"ZOOM_UPDATE_A_MEETING"` | Identificador da ação do Composio que modifica horário, título, recorrência ou regras de uma reunião existente. |
| `SlugUpdateProject` | `"ZOOM_UPDATE_PROJECT"` | Identificador da ação do Composio que renomeia um projeto de quadros brancos. |
| `SlugUpdateProjectCollaborators` | `"ZOOM_UPDATE_PROJECT_COLLABORATORS"` | Identificador da ação do Composio que altera os papéis dos colaboradores de um projeto de quadros brancos. |
| `SlugUpdateTask` | `"ZOOM_UPDATE_TASK"` | Identificador da ação do Composio que atualiza título, prazo, prioridade, status ou visibilidade de uma tarefa. |
| `SlugUpdateWhiteboardCollaborator` | `"ZOOM_UPDATE_WHITEBOARD_COLLABORATOR"` | Identificador da ação do Composio que atualiza as permissões dos colaboradores de um quadro branco. |
| `SlugUpdateWhiteboardShareSettings` | `"ZOOM_UPDATE_WHITEBOARD_SHARE_SETTINGS"` | Identificador da ação do Composio que modifica as regras de compartilhamento de um quadro branco. |
| `SlugUpdateZRAConversationComment` | `"ZOOM_UPDATE_ZRA_CONVERSATION_COMMENT"` | Identificador da ação do Composio que edita um comentário em conversa do Zoom Revenue Accelerator. |
| `SlugUpdateZRAConversationHost` | `"ZOOM_UPDATE_ZRA_CONVERSATION_HOST"` | Identificador da ação do Composio que transfere a titularidade de anfitrião de uma conversa do Zoom Revenue Accelerator. |
| `SlugUploadWhiteboardFile` | `"ZOOM_UPLOAD_WHITEBOARD_FILE"` | Identificador da ação do Composio que envia um arquivo para ser usado ou importado em quadros brancos. |
| `SlugValidateMarketplaceAppManifest` | `"ZOOM_VALIDATE_MARKETPLACE_APP_MANIFEST"` | Identificador da ação do Composio que valida o manifesto de um aplicativo do Zoom Marketplace. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrConfirmationRequired` | A exclusão permanente foi solicitada sem a confirmação explícita ativada. Defina a confirmação como verdadeira apenas quando tiver certeza de que deseja apagar os arquivos de forma definitiva, ou mantenha o envio para a lixeira. |
| `ErrInstanceNotFound` | Nenhuma instância encerrada foi localizada para o identificador numérico informado ao buscar o resumo da reunião. Confirme se a reunião já aconteceu e foi encerrada ou informe diretamente o identificador único da instância. |
| `ErrMeetingResultUncertain` | O agendamento retornou sucesso sem identificador nem link de entrada da reunião na resposta. Liste as reuniões do anfitrião para conferir se o encontro foi criado antes de enviar o pedido outra vez. |
| `ErrProviderAPI` | A API do Zoom devolveu um erro ao executar a ação solicitada pelo Composio. Verifique o código, o status HTTP e a mensagem sanitizada no erro para corrigir a entrada ou as permissões da conta. |
| `ErrRepeatedPageToken` | O servidor repetiu um token de paginação já visitado durante a coleta automática, interrompendo o laço para evitar repetição infinita. Aproveite os itens parciais já devolvidos e informe o suporte caso o problema persista. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu sem erro de rede, mas em um formato JSON diferente do esperado pelo auxiliar. Inspecione o conteúdo bruto e o identificador de log devolvidos no resultado para diagnosticar a mudança no retorno. |

