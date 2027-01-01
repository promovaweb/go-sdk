# Referência de métodos do Todoist SDK para Go

SDK da Promovaweb para você integrar o Todoist no seu sistema desenvolvido em Go.

## Sumário

- [Activity](methods/activity.md)
  - [`Activity.All`](methods/activity.md#activityall): Percorre todos os eventos do registro de atividades que correspondem aos filtros informados, avançando automaticamente pelas páginas até o fim.
  - [`Activity.List`](methods/activity.md#activitylist): Busca uma única página do registro de atividades da conta, com filtros por tipo de objeto, ação, período, autor e espaço de trabalho.
- [Authorization](methods/authorization.md)
  - [`Authorization.MigratePersonalToken`](methods/authorization.md#authorizationmigratepersonaltoken): Troca o token pessoal de API de um usuário por um token de acesso OAuth 2.0 emitido para a sua aplicação, sem enviar o cabeçalho de autenticação padrão nem repetir em caso de falha.
  - [`Authorization.Revoke`](methods/authorization.md#authorizationrevoke): Invalida imediatamente um token de acesso ou de atualização OAuth 2.0 na conta, encerrando o acesso da integração que o utilizava, sem repetir sozinho em falha de rede.
  - [`Authorization.RevokeAccessToken`](methods/authorization.md#authorizationrevokeaccesstoken): Revoga um token de acesso OAuth 2.0 usando as credenciais da aplicação, cortando o acesso daquele token na conta do usuário sem tentar novamente se ocorrer erro.
- [Backups](methods/backups.md)
  - [`Backups.Download`](methods/backups.md#backupsdownload): Abre um fluxo de leitura para baixar o arquivo compactado de um backup da conta, respeitando o tempo limite de inatividade e um teto opcional de bytes.
  - [`Backups.List`](methods/backups.md#backupslist): Lista os backups automáticos disponíveis para download na conta autenticada, aceitando um código de verificação em duas etapas quando exigido.
- [Billing](methods/billing.md)
  - [`Billing.CancelPlanWithRedirectToStripe`](methods/billing.md#billingcancelplanwithredirecttostripe): Inicia o cancelamento da assinatura paga da conta e gera o endereço do portal do Stripe para concluir o processo, alterando o plano ativo sem repetição automática em caso de falha.
  - [`Billing.GetSubscriptionInfo`](methods/billing.md#billinggetsubscriptioninfo): Consulta os detalhes da assinatura atual do usuário autenticado, incluindo plano, situação, forma de cobrança, expiração e endereços do portal financeiro.
  - [`Billing.ReactivatePlan`](methods/billing.md#billingreactivateplan): Reativa uma assinatura cancelada na conta, retomando as cobranças recorrentes no próximo ciclo sem tentar novamente de forma automática se a chamada falhar.
  - [`Billing.TopUp`](methods/billing.md#billingtopup): Inicia uma sessão de pagamento no Stripe para recarga de créditos de uso medido na conta ou em um espaço de trabalho, gerando uma cobrança financeira sem repetição automática.
  - [`Billing.UsageHistory`](methods/billing.md#billingusagehistory): Retorna uma página do histórico de débitos e créditos da cobrança por uso medido, com filtros por produto, tipo de lançamento e espaço de trabalho.
  - [`Billing.UsageState`](methods/billing.md#billingusagestate): Consulta o saldo atual de créditos de uso medido, alertas de saldo baixo, valores mínimos de recarga e se o consumo está liberado ou bloqueado.
  - [`Billing.UsageSummary`](methods/billing.md#billingusagesummary): Retorna os totais consolidados de consumo e valores cobrados no uso medido, com opção de agrupar o resumo por automação ou por usuário.
- [Comments](methods/comments.md)
  - [`Comments.AddReaction`](methods/comments.md#commentsaddreaction): Adiciona uma reação com emoji a um comentário existente, sem reenvio automático em caso de falha na requisição.
  - [`Comments.All`](methods/comments.md#commentsall): Percorre todos os comentários de uma tarefa ou projeto em sequência, buscando automaticamente todas as páginas disponíveis.
  - [`Comments.Create`](methods/comments.md#commentscreate): Publica um novo comentário em uma tarefa ou projeto, podendo incluir anexo e disparar notificações para colaboradores em projetos compartilhados, sem reenvio automático após erro.
  - [`Comments.Delete`](methods/comments.md#commentsdelete): Remove um comentário de forma definitiva na conta, sem possibilidade de recuperação e sem nova tentativa automática em caso de falha.
  - [`Comments.Get`](methods/comments.md#commentsget): Recupera os dados completos de um comentário específico pelo seu identificador, incluindo texto, autor, anexo e reações.
  - [`Comments.List`](methods/comments.md#commentslist): Lista uma única página de comentários pertencentes a uma tarefa ou a um projeto.
  - [`Comments.RemoveReaction`](methods/comments.md#commentsremovereaction): Retira uma reação com emoji anteriormente adicionada pelo usuário a um comentário, sem tentar novamente de forma automática caso ocorra erro.
  - [`Comments.Update`](methods/comments.md#commentsupdate): Altera o texto de um comentário existente em uma tarefa ou projeto.
- [Emails](methods/emails.md)
  - [`Emails.Disable`](methods/emails.md#emailsdisable): Desativa o endereço de encaminhamento de e-mails de um projeto ou tarefa.
  - [`Emails.GetOrCreate`](methods/emails.md#emailsgetorcreate): Consulta ou cria o endereço de e-mail exclusivo para encaminhar mensagens a um projeto ou tarefa.
- [Filters](methods/filters.md)
  - [`Filters.Delete`](methods/filters.md#filtersdelete): Remove definitivamente um filtro salvo na conta.
- [Folders](methods/folders.md)
  - [`Folders.All`](methods/folders.md#foldersall): Percorre todas as pastas de um espaço de trabalho avançando pelas páginas automaticamente.
  - [`Folders.Create`](methods/folders.md#folderscreate): Cria uma nova pasta dentro de um espaço de trabalho.
  - [`Folders.Delete`](methods/folders.md#foldersdelete): Apaga permanentemente uma pasta de um espaço de trabalho.
  - [`Folders.Get`](methods/folders.md#foldersget): Busca os detalhes de uma pasta específica pelo identificador.
  - [`Folders.List`](methods/folders.md#folderslist): Retorna uma página de pastas pertencentes a um espaço de trabalho.
  - [`Folders.Update`](methods/folders.md#foldersupdate): Atualiza o nome ou a chave de ordenação de uma pasta existente.
- [IDs](methods/ids.md)
  - [`IDs.Mappings`](methods/ids.md#idsmappings): Converte identificadores numéricos antigos para o formato atual da primeira versão da interface de programação.
- [Labels](methods/labels.md)
  - [`Labels.All`](methods/labels.md#labelsall): Percorre todas as etiquetas pessoais da conta avançando automaticamente por todas as páginas.
  - [`Labels.Create`](methods/labels.md#labelscreate): Cria uma nova etiqueta pessoal na conta autenticada.
  - [`Labels.Delete`](methods/labels.md#labelsdelete): Exclui permanentemente uma etiqueta pessoal da conta.
  - [`Labels.Get`](methods/labels.md#labelsget): Recupera os dados de uma etiqueta pessoal pelo seu identificador.
  - [`Labels.List`](methods/labels.md#labelslist): Lista uma única página das etiquetas pessoais da conta.
  - [`Labels.ListShared`](methods/labels.md#labelslistshared): Lista os nomes de etiquetas compartilhadas em uso nas tarefas da conta.
  - [`Labels.RemoveShared`](methods/labels.md#labelsremoveshared): Retira uma etiqueta compartilhada de todas as tarefas ativas.
  - [`Labels.RenameShared`](methods/labels.md#labelsrenameshared): Renomeia todas as ocorrências de uma etiqueta compartilhada nas tarefas.
  - [`Labels.Search`](methods/labels.md#labelssearch): Pesquisa etiquetas pessoais pelo nome usando um termo de busca.
  - [`Labels.Update`](methods/labels.md#labelsupdate): Atualiza os dados de uma etiqueta pessoal existente no Todoist, como nome, cor, ordem ou marcação de favorita.
- [LocationReminders](methods/locationreminders.md)
  - [`LocationReminders.All`](methods/locationreminders.md#locationremindersall): Percorre todos os lembretes de localização da conta, avançando automaticamente pelas páginas até o fim dos resultados.
  - [`LocationReminders.Create`](methods/locationreminders.md#locationreminderscreate): Cria um novo lembrete de localização vinculado a uma tarefa, disparado ao entrar ou sair de um ponto geográfico.
  - [`LocationReminders.Delete`](methods/locationreminders.md#locationremindersdelete): Remove definitivamente um lembrete de localização da conta pelo identificador informado.
  - [`LocationReminders.Get`](methods/locationreminders.md#locationremindersget): Consulta os detalhes de um único lembrete de localização a partir do seu identificador.
  - [`LocationReminders.List`](methods/locationreminders.md#locationreminderslist): Retorna uma única página de lembretes de localização, com suporte a filtro por tarefa e paginação por cursor.
  - [`LocationReminders.Update`](methods/locationreminders.md#locationremindersupdate): Altera os campos informados de um lembrete de localização existente, como nome, coordenadas, gatilho ou raio.
- [Projects](methods/projects.md)
  - [`Projects.All`](methods/projects.md#projectsall): Itera por todos os projetos ativos que atendem aos filtros informados, percorrendo todas as páginas automaticamente.
  - [`Projects.Archive`](methods/projects.md#projectsarchive): Arquiva um projeto existente, retirando-o da lista ativa sem apagar suas tarefas nem o histórico.
  - [`Projects.Create`](methods/projects.md#projectscreate): Cria um novo projeto pessoal ou de espaço de trabalho no Todoist com o nome e as configurações visuais informadas.
  - [`Projects.CreateFromTemplate`](methods/projects.md#projectscreatefromtemplate): Cria um novo projeto a partir de um modelo pronto do Todoist, aproveitando estrutura de seções e tarefas já definidas.
  - [`Projects.Delete`](methods/projects.md#projectsdelete): Exclui permanentemente um projeto inteiro junto com todas as suas seções e tarefas vinculadas.
  - [`Projects.Get`](methods/projects.md#projectsget): Busca os dados completos de um projeto específico pelo seu identificador.
  - [`Projects.ImportCSV`](methods/projects.md#projectsimportcsv): Cria um novo projeto importando tarefas, seções e estrutura diretamente de um arquivo CSV enviado em fluxo.
  - [`Projects.ImportCSVIntoProject`](methods/projects.md#projectsimportcsvintoproject): Importa um arquivo CSV para dentro de um projeto já existente, acrescentando seções, tarefas, comentários e lembretes.
  - [`Projects.ImportTemplate`](methods/projects.md#projectsimporttemplate): Aplica um modelo pronto de projeto a um projeto existente, adicionando a estrutura de seções e tarefas definida no modelo.
  - [`Projects.Join`](methods/projects.md#projectsjoin): Inclui a conta autenticada como participante de um projeto de espaço de trabalho e carrega o estado inicial dele.
  - [`Projects.List`](methods/projects.md#projectslist): Lista uma página de projetos ativos da conta, com filtro opcional por espaço de trabalho ou pasta.
  - [`Projects.ListArchived`](methods/projects.md#projectslistarchived): Retorna uma página de projetos arquivados da conta autenticada.
  - [`Projects.ListCollaborators`](methods/projects.md#projectslistcollaborators): Lista os colaboradores que participam de um projeto compartilhado, em páginas controladas por cursor.
  - [`Projects.Permissions`](methods/projects.md#projectspermissions): Consulta o mapa de permissões que associa cada papel de projeto e de espaço de trabalho às ações permitidas.
  - [`Projects.Search`](methods/projects.md#projectssearch): Busca projetos pelo nome usando um termo obrigatório e paginação por cursor.
  - [`Projects.Unarchive`](methods/projects.md#projectsunarchive): Restaura um projeto arquivado para que ele volte a aparecer entre os projetos ativos.
  - [`Projects.Update`](methods/projects.md#projectsupdate): Atualiza seletivamente propriedades de um projeto, como nome, descrição, cor, ícone, favoritos, pasta e estilo de visualização.
- [Reminders](methods/reminders.md)
  - [`Reminders.All`](methods/reminders.md#remindersall): Percorre todos os lembretes baseados em horário atravessando automaticamente todas as páginas disponíveis.
  - [`Reminders.Create`](methods/reminders.md#reminderscreate): Cria um lembrete baseado em horário para uma tarefa específica, seja em data fixa ou com antecedência relativa em minutos.
  - [`Reminders.Delete`](methods/reminders.md#remindersdelete): Remove definitivamente um lembrete baseado em horário.
  - [`Reminders.Get`](methods/reminders.md#remindersget): Recupera os detalhes de um único lembrete baseado em horário a partir do seu identificador.
  - [`Reminders.List`](methods/reminders.md#reminderslist): Retorna uma única página de lembretes baseados em horário, com filtro opcional por tarefa.
  - [`Reminders.Update`](methods/reminders.md#remindersupdate): Altera configurações de um lembrete baseado em horário, como data, antecedência em minutos, destinatário, canal de entrega ou urgência.
- [Sections](methods/sections.md)
  - [`Sections.All`](methods/sections.md#sectionsall): Itera por todas as seções ativas que atendem aos filtros informados, avançando automaticamente pelas páginas.
  - [`Sections.Archive`](methods/sections.md#sectionsarchive): Arquiva uma seção de projeto, tirando-a da visualização ativa sem excluir seu histórico.
  - [`Sections.Create`](methods/sections.md#sectionscreate): Cria uma nova seção dentro de um projeto, com nome obrigatório e descrição ou ordenação opcionais.
  - [`Sections.Delete`](methods/sections.md#sectionsdelete): Exclui permanentemente uma seção e todas as tarefas contidas nela.
  - [`Sections.Get`](methods/sections.md#sectionsget): Obtém os dados de uma seção específica pelo identificador, aceitando chave pública opcional para projetos abertos.
  - [`Sections.List`](methods/sections.md#sectionslist): Busca uma página de seções ativas, podendo filtrar por projeto ou espaço de trabalho.
  - [`Sections.ListArchived`](methods/sections.md#sectionslistarchived): Lista as seções arquivadas de um projeto junto da contagem de tarefas concluídas em cada uma.
  - [`Sections.Search`](methods/sections.md#sectionssearch): Pesquisa seções pelo nome em toda a conta ou dentro de um projeto ou espaço de trabalho.
  - [`Sections.Unarchive`](methods/sections.md#sectionsunarchive): Restaura uma seção arquivada para o estado ativo no projeto.
  - [`Sections.Update`](methods/sections.md#sectionsupdate): Altera propriedades de uma seção existente, como nome, descrição, ordem ou estado recolhido.
- [Sync](methods/sync.md)
  - [`Sync.Do`](methods/sync.md#syncdo): Executa leituras completas ou incrementais de recursos e envia lotes de até cem comandos na API de sincronização.
- [Tasks](methods/tasks.md)
  - [`Tasks.All`](methods/tasks.md#tasksall): Itera sobre todas as tarefas ativas que atendem aos filtros informados, avançando entre páginas de forma transparente.
  - [`Tasks.Close`](methods/tasks.md#tasksclose): Conclui uma tarefa comum ou avança uma tarefa recorrente para a próxima data programada.
  - [`Tasks.Create`](methods/tasks.md#taskscreate): Cria uma nova tarefa com título obrigatório e opções de projeto, seção, prioridade, etiquetas e prazo.
  - [`Tasks.Delete`](methods/tasks.md#tasksdelete): Exclui permanentemente uma tarefa junto com todas as suas subtarefas.
  - [`Tasks.Filter`](methods/tasks.md#tasksfilter): Busca uma página de tarefas ativas usando a sintaxe de consulta de filtros do Todoist.
  - [`Tasks.FilterAll`](methods/tasks.md#tasksfilterall): Itera sobre todas as tarefas ativas que atendem a uma expressão de filtro, percorrendo todas as páginas automaticamente.
  - [`Tasks.Get`](methods/tasks.md#tasksget): Consulta os dados completos de uma única tarefa pelo identificador.
  - [`Tasks.List`](methods/tasks.md#taskslist): Lista uma página de tarefas ativas conforme os filtros informados.
  - [`Tasks.ListCompletedByCompletionDate`](methods/tasks.md#taskslistcompletedbycompletiondate): Lista tarefas concluídas dentro de um intervalo de datas de conclusão.
  - [`Tasks.ListCompletedByDueDate`](methods/tasks.md#taskslistcompletedbyduedate): Lista tarefas concluídas filtradas pelo intervalo de data de vencimento original.
  - [`Tasks.Move`](methods/tasks.md#tasksmove): Move uma tarefa existente para outro projeto, seção ou tarefa pai.
  - [`Tasks.QuickAdd`](methods/tasks.md#tasksquickadd): Cria uma tarefa a partir de uma frase em linguagem natural interpretada pelo Todoist.
  - [`Tasks.Reopen`](methods/tasks.md#tasksreopen): Reabre uma tarefa que já havia sido marcada como concluída.
  - [`Tasks.Update`](methods/tasks.md#tasksupdate): Atualiza campos específicos de uma tarefa existente sem sobrescrever o restante.
- [Templates](methods/templates.md)
  - [`Templates.Categories`](methods/templates.md#templatescategories): Lista as categorias disponíveis na galeria de modelos do Todoist.
  - [`Templates.CreateProjectFromFile`](methods/templates.md#templatescreateprojectfromfile): Cria um projeto novo importando a estrutura a partir de um arquivo CSV de modelo.
  - [`Templates.CreateUserTemplate`](methods/templates.md#templatescreateusertemplate): Salva um projeto existente como modelo próprio na conta do usuário.
  - [`Templates.DeleteUserTemplate`](methods/templates.md#templatesdeleteusertemplate): Apaga permanentemente um modelo criado pelo usuário.
  - [`Templates.ExportFile`](methods/templates.md#templatesexportfile): Baixa em fluxo contínuo o arquivo CSV de modelo gerado a partir de um projeto.
  - [`Templates.ExportURL`](methods/templates.md#templatesexporturl): Gera um endereço temporário para baixar o modelo exportado de um projeto.
  - [`Templates.GenerateDescription`](methods/templates.md#templatesgeneratedescription): Gera automaticamente uma sugestão de descrição para um projeto ou modelo.
  - [`Templates.Get`](methods/templates.md#templatesget): Busca os detalhes de um modelo público ou pessoal pelo identificador.
  - [`Templates.ImportIntoProjectFromFile`](methods/templates.md#templatesimportintoprojectfromfile): Importa tarefas e seções de um arquivo CSV de modelo para dentro de um projeto já existente.
  - [`Templates.ImportIntoProjectFromTemplateID`](methods/templates.md#templatesimportintoprojectfromtemplateid): Importa o conteúdo de um modelo existente, pelo identificador, para dentro de um projeto.
  - [`Templates.ImportUserTemplate`](methods/templates.md#templatesimportusertemplate): Cria um modelo pessoal enviando a estrutura de seções e tarefas diretamente em JSON.
  - [`Templates.ImportUserTemplateFile`](methods/templates.md#templatesimportusertemplatefile): Importa um arquivo CSV para cadastrar um novo modelo pessoal na conta.
  - [`Templates.List`](methods/templates.md#templateslist): Lista uma página de modelos disponíveis conforme filtros de tipo, origem, categoria ou busca.
  - [`Templates.PreviewByID`](methods/templates.md#templatespreviewbyid): Gera uma prévia da estrutura de um modelo sem criar nada na conta.
  - [`Templates.PreviewProject`](methods/templates.md#templatespreviewproject): Simula como um projeto existente ficaria ao ser exportado como modelo.
  - [`Templates.PreviewUserTemplateFile`](methods/templates.md#templatespreviewusertemplatefile): Envia um arquivo CSV de modelo próprio para gerar a prévia dos projetos, seções, tarefas e demais itens antes de criar qualquer registro na conta.
  - [`Templates.UpdateUserTemplate`](methods/templates.md#templatesupdateusertemplate): Altera os dados de um modelo criado pela própria pessoa usuária, como nome, descrição, cor, compartilhamento no espaço de trabalho ou conteúdo estruturado.
  - [`Templates.Use`](methods/templates.md#templatesuse): Instancia projetos, seções, tarefas, etiquetas e filtros na conta a partir de um modelo já cadastrado.
- [Uploads](methods/uploads.md)
  - [`Uploads.Delete`](methods/uploads.md#uploadsdelete): Apaga de forma permanente um arquivo enviado anteriormente para o Todoist a partir da URL do anexo.
  - [`Uploads.Upload`](methods/uploads.md#uploadsupload): Transmite um arquivo para o Todoist em formulário multiparte, permitindo informar nome personalizado e vincular o anexo a um projeto.
  - [`Uploads.UploadRaw`](methods/uploads.md#uploadsuploadraw): Envia os bytes do arquivo diretamente no corpo da requisição HTTP, levando o nome e o tipo de mídia nos cabeçalhos, sem empacotamento multiparte.
- [User](methods/user.md)
  - [`User.Get`](methods/user.md#userget): Consulta o perfil completo da conta autenticada, trazendo nome, e-mail, fuso horário, metas diárias, idioma e assinatura.
  - [`User.ProductivityStats`](methods/user.md#userproductivitystats): Retorna o histórico de tarefas concluídas por dia e por semana, além das metas, sequências ativas e pontuação de karma da conta.
  - [`User.UpdateNotificationSetting`](methods/user.md#userupdatenotificationsetting): Ativa ou silencia um tipo específico de notificação em um canal da conta, como e-mail ou notificação push.
- [Workspaces](methods/workspaces.md)
  - [`Workspaces.AcceptInvitation`](methods/workspaces.md#workspacesacceptinvitation): Aceita um convite pendente para ingressar em um espaço de trabalho usando o código recebido.
  - [`Workspaces.Create`](methods/workspaces.md#workspacescreate): Cria um novo espaço de trabalho para organizar projetos e membros de uma equipe.
  - [`Workspaces.Delete`](methods/workspaces.md#workspacesdelete): Exclui permanentemente um espaço de trabalho junto com todos os seus projetos e dados.
  - [`Workspaces.DeleteInvitation`](methods/workspaces.md#workspacesdeleteinvitation): Cancela um convite de espaço de trabalho que ainda aguarda resposta do destinatário.
  - [`Workspaces.Get`](methods/workspaces.md#workspacesget): Consulta os detalhes completos de um espaço de trabalho específico pelo identificador.
  - [`Workspaces.InviteUsers`](methods/workspaces.md#workspacesinviteusers): Envia convites por e-mail para novas pessoas ingressarem em um espaço de trabalho.
  - [`Workspaces.Join`](methods/workspaces.md#workspacesjoin): Vincula a conta autenticada a um espaço de trabalho por código de convite ou identificador.
  - [`Workspaces.List`](methods/workspaces.md#workspaceslist): Lista todos os espaços de trabalho dos quais o usuário autenticado participa.
  - [`Workspaces.ListActiveProjects`](methods/workspaces.md#workspaceslistactiveprojects): Recupera uma página de projetos ativos pertencentes a um espaço de trabalho.
  - [`Workspaces.ListAllInvitations`](methods/workspaces.md#workspaceslistallinvitations): Retorna os objetos detalhados de todos os convites de um espaço de trabalho.
  - [`Workspaces.ListArchivedProjects`](methods/workspaces.md#workspaceslistarchivedprojects): Recupera uma página de projetos arquivados de um espaço de trabalho.
  - [`Workspaces.ListInvitations`](methods/workspaces.md#workspaceslistinvitations): Lista apenas os endereços de e-mail com convite pendente em um espaço de trabalho.
  - [`Workspaces.ListUsers`](methods/workspaces.md#workspaceslistusers): Lista uma página de membros de espaços de trabalho, com filtro opcional por espaço e ordenação.
  - [`Workspaces.PlanDetails`](methods/workspaces.md#workspacesplandetails): Obtém detalhes da assinatura, limites de projetos ativos e tabela de preços de um espaço de trabalho.
  - [`Workspaces.RejectInvitation`](methods/workspaces.md#workspacesrejectinvitation): Recusa um convite de espaço de trabalho a partir do código recebido.
  - [`Workspaces.RemoveUser`](methods/workspaces.md#workspacesremoveuser): Remove um membro de um espaço de trabalho, revogando seu acesso aos projetos da equipe.
  - [`Workspaces.Update`](methods/workspaces.md#workspacesupdate): Atualiza nome, descrição, políticas de domínio e outras preferências de um espaço de trabalho.
  - [`Workspaces.UpdateLogo`](methods/workspaces.md#workspacesupdatelogo): Envia uma nova imagem de logotipo para o espaço de trabalho ou remove a imagem atual.
  - [`Workspaces.UpdateUser`](methods/workspaces.md#workspacesupdateuser): Altera o papel de permissão de um membro dentro de um espaço de trabalho.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAuth`](#withauth): Define um autenticador personalizado que será executado antes de cada tentativa de requisição do cliente.
  - [`WithBaseURL`](#withbaseurl): Substitui o endereço base da API do Todoist, exigindo HTTPS para endereços remotos e aceitando HTTP apenas em endereços locais de loopback.
  - [`WithHTTPClient`](#withhttpclient): Fornece um cliente HTTP base cujo transporte e armazenamento de cookies são copiados para o cliente da API sem alterar a instância original.
  - [`WithHeader`](#withheader): Acrescenta um cabeçalho HTTP padrão enviado em todas as requisições do cliente, bloqueando nomes reservados como autorização, host e tamanho do corpo.
  - [`WithIdleTimeout`](#withidletimeout): Ajusta o tempo máximo de inatividade tolerado durante envios e downloads contínuos de arquivos, reiniciando o relógio a cada bloco transferido.
  - [`WithLogger`](#withlogger): Conecta um registrador estruturado para receber resumos em nível de depuração sobre as requisições, omitindo cabeçalhos, corpos e parâmetros sensíveis.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes lidos de qualquer resposta JSON antes de interromper a leitura por excesso de tamanho.
  - [`WithOAuth2`](#withoauth2): Configura a autenticação do cliente com uma fonte de tokens OAuth 2.0, renovando credenciais expiradas de forma transparente.
  - [`WithRetry`](#withretry): Define a política de novas tentativas automáticas para falhas temporárias em leituras seguras e lotes de sincronização com identificador único.
  - [`WithTimeout`](#withtimeout): Estabelece o tempo limite por tentativa para envio da requisição e leitura completa da resposta em chamadas JSON comuns.
  - [`WithToken`](#withtoken): Configura autenticação portadora usando um token pessoal do Todoist ou um token OAuth 2.0 estático protegido como segredo.
  - [`WithUserAgent`](#withuseragent): Troca o cabeçalho padrão de identificação da aplicação enviado em todas as chamadas à API.
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Valida a assinatura criptográfica de um webhook do Todoist, decodifica o evento JSON e extrai o identificador da entrega.
  - [`ReadAndParseWebhook`](#readandparsewebhook): Lê o corpo de uma requisição de webhook até o limite configurado, valida a assinatura HMAC-SHA256 em tempo constante e decodifica o evento recebido.
  - [`VerifyWebhook`](#verifywebhook): Confere se a assinatura HMAC-SHA256 presente nos cabeçalhos HTTP corresponde ao corpo bruto da entrega de webhook usando comparação em tempo constante.
  - [`WithWebhookHeader`](#withwebhookheader): Altera o nome do cabeçalho HTTP consultado para ler a assinatura criptográfica do webhook.
  - [`WithWebhookMaxBytes`](#withwebhookmaxbytes): Define o tamanho máximo aceito, em bytes, ao ler o corpo de uma entrega de webhook.
- [Funções auxiliares](#funções-auxiliares)
  - [`AuthorizeURL`](#authorizeurl): Monta e valida o endereço de autorização OAuth 2.0 do Todoist com proteção contra falsificação de requisição, desafio PKCE opcional e o separador de escopos exigido pelo tipo da aplicação.
  - [`BearerAuth`](#bearerauth): Cria um autenticador que adiciona o cabeçalho de autorização com o token informado em cada requisição enviada pelo cliente.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a configuração padrão de novas tentativas usada na criação do cliente.
  - [`ExchangeCode`](#exchangecode): Troca o código de autorização obtido no navegador por um token de acesso da conta.
  - [`GeneratePKCE`](#generatepkce): Gera um par de verificador e desafio criptográfico para proteger a troca de código no login.
  - [`NewClient`](#newclient): Constrói um novo cliente HTTP pronto para uso concorrente com a API do Todoist, aplicando as opções fornecidas.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente do Todoist lendo o token de API, o endereço base e o tempo limite a partir das variáveis de ambiente.
  - [`NewSecret`](#newsecret): Encapsula uma credencial sensível em um valor protegido que oculta o conteúdo real em logs, formatações e serializações.
  - [`NewSyncCommand`](#newsynccommand): Monta um comando para o lote de sincronização do Todoist já preenchido com um identificador único gerado na hora.
  - [`NewSyncCreateCommand`](#newsynccreatecommand): Cria um comando de inserção para o lote de sincronização já com identificador único e identificador temporário gerados automaticamente.
  - [`NewUUID`](#newuuid): Gera um identificador único aleatório na versão 4 compatível com comandos e referências temporárias da sincronização do Todoist.
  - [`NoRetry`](#noretry): Retorna uma política que executa cada chamada apenas uma vez, desativando novas tentativas automáticas.
  - [`Null`](#null): Cria um campo opcional explicitamente marcado como nulo para limpar um atributo existente em chamadas de atualização.
  - [`RefreshTokenSource`](#refreshtokensource): Cria uma fonte de tokens OAuth 2.0 segura para uso concorrente, com cache em memória e renovação coordenada por token rotativo antes do vencimento ou após erro de autenticação.
  - [`Some`](#some): Cria um valor opcional preenchido, diferenciando um campo informado de um campo omitido ou nulo.
  - [`SyncFilterAdd`](#syncfilteradd): Monta um comando de sincronização para criar um novo filtro com identificadores únicos gerados automaticamente.
  - [`SyncFilterDelete`](#syncfilterdelete): Monta um comando de sincronização para excluir de forma permanente um filtro existente.
  - [`SyncFilterUpdate`](#syncfilterupdate): Monta um comando de sincronização para alterar campos de um filtro já cadastrado.
  - [`SyncItemAdd`](#syncitemadd): Monta um comando de sincronização para criar uma tarefa nova com identificador único e identificador temporário.
  - [`SyncItemComplete`](#syncitemcomplete): Monta um comando de sincronização para concluir uma tarefa específica.
  - [`SyncItemDelete`](#syncitemdelete): Monta um comando de sincronização para apagar permanentemente uma tarefa.
  - [`SyncItemUpdate`](#syncitemupdate): Monta um comando de sincronização para editar atributos de uma tarefa existente.
  - [`SyncProjectAdd`](#syncprojectadd): Monta um comando de sincronização para criar um projeto com identificador único e identificador temporário.
  - [`SyncProjectDelete`](#syncprojectdelete): Monta um comando de sincronização para remover definitivamente um projeto e todas as tarefas dentro dele.
  - [`SyncShareProject`](#syncshareproject): Monta um comando de sincronização para enviar um convite de compartilhamento de projeto por e-mail.
  - [`TokenAuth`](#tokenauth): Monta um autenticador que consulta uma fonte de tokens a cada tentativa de requisição e preenche o cabeçalho de autorização com token portador.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAuth

Define um autenticador personalizado que será executado antes de cada tentativa de requisição do cliente.

**Quando usar:** Útil quando o aplicativo precisa injetar credenciais a partir de um mecanismo próprio, como cofre de segredos ou rotação externa.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação responsável por anexar a autenticação em cada requisição HTTP. |

**Retorno:** `Option`. Devolve uma opção de configuração para ser entregue na criação do cliente.

**Exemplo:**

```go
auth := todoist.BearerAuth(todoist.NewSecret("token-pessoal-exemplo"))
customClient, err := todoist.NewClient(todoist.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithBaseURL

Substitui o endereço base da API do Todoist, exigindo HTTPS para endereços remotos e aceitando HTTP apenas em endereços locais de loopback.

**Quando usar:** Essencial em testes automatizados com servidor falso local ou ao apontar o tráfego para um proxy interno de homologação.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base de destino, sem credenciais embutidas, parâmetros de consulta ou fragmentos. |

**Retorno:** `Option`. Devolve uma opção de configuração validada na inicialização do cliente.

**Exemplo:**

```go
customClient, err := todoist.NewClient(
	todoist.WithBaseURL("http://127.0.0.1:8080"),
	todoist.WithToken(todoist.NewSecret("token-local-teste")),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithHTTPClient

Fornece um cliente HTTP base cujo transporte e armazenamento de cookies são copiados para o cliente da API sem alterar a instância original.

**Quando usar:** Indicada quando o projeto precisa controlar pool de conexões, proxy corporativo, certificados TLS próprios ou instrumentação de transporte.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Instância de cliente HTTP da biblioteca padrão usada como molde de transporte. |

**Retorno:** `Option`. Devolve uma opção de configuração que aplica a cópia do cliente HTTP informado.

**Exemplo:**

```go
httpClient := &http.Client{
	Transport: &http.Transport{
		MaxIdleConns: 20,
	},
}
customClient, err := todoist.NewClient(
	todoist.WithHTTPClient(httpClient),
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithHeader

Acrescenta um cabeçalho HTTP padrão enviado em todas as requisições do cliente, bloqueando nomes reservados como autorização, host e tamanho do corpo.

**Quando usar:** Ajuda a propagar identificadores de rastreamento, idioma preferido ou metadados de origem aceitos por proxies intermediários.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP a incluir nas chamadas. |
| `value` | `string` | Sim | Valor associado ao cabeçalho, sem quebras de linha ou caracteres de controle. |

**Retorno:** `Option`. Devolve uma opção de configuração que registra o cabeçalho após validar nome e valor.

**Exemplo:**

```go
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
	todoist.WithHeader("X-Origem-Integracao", "painel-operacoes"),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithIdleTimeout

Ajusta o tempo máximo de inatividade tolerado durante envios e downloads contínuos de arquivos, reiniciando o relógio a cada bloco transferido.

**Quando usar:** Recomendada quando o sistema envia anexos grandes ou baixa backups em redes lentas e não pode interromper transferências ativas por um limite fixo.

```go
func WithIdleTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva máxima sem leitura ou escrita de bytes antes de cancelar a transferência. |

**Retorno:** `Option`. Devolve uma opção de configuração que define o prazo de ociosidade para fluxos de arquivos.

**Exemplo:**

```go
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
	todoist.WithIdleTimeout(90*time.Second),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithLogger

Conecta um registrador estruturado para receber resumos em nível de depuração sobre as requisições, omitindo cabeçalhos, corpos e parâmetros sensíveis.

**Quando usar:** Ajuda a diagnosticar latência, códigos de status e retentativas em ambientes de desenvolvimento ou produção sem vazar segredos nos logs.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Registrador estruturado não nulo onde os eventos de depuração serão gravados. |

**Retorno:** `Option`. Devolve uma opção de configuração que associa o registrador ao cliente.

**Exemplo:**

```go
logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelDebug,
}))
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
	todoist.WithLogger(logger),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithMaxResponseBytes

Define o limite máximo de bytes lidos de qualquer resposta JSON antes de interromper a leitura por excesso de tamanho.

**Quando usar:** Útil para proteger serviços com pouca memória ou ampliar o teto padrão quando uma sincronização completa devolve muitos registros.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Quantidade máxima positiva de bytes aceita por resposta. |

**Retorno:** `Option`. Devolve uma opção de configuração que ajusta o teto de leitura das respostas.

**Exemplo:**

```go
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
	todoist.WithMaxResponseBytes(4<<20),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithOAuth2

Configura a autenticação do cliente com uma fonte de tokens OAuth 2.0, renovando credenciais expiradas de forma transparente.

**Quando usar:** Caminho padrão para aplicativos multiusuário que obtiveram consentimento via OAuth 2.0 e mantêm tokens rotativos.

```go
func WithOAuth2(source TokenSource) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte de tokens não nula encarregada de entregar e renovar o token de acesso. |

**Retorno:** `Option`. Devolve uma opção de configuração que liga a fonte de tokens ao cliente.

**Exemplo:**

```go
source, err := todoist.RefreshTokenSource(todoist.RefreshTokenConfig{
	ClientID:     "app-agenda-equipe",
	ClientSecret: todoist.NewSecret("segredo-oauth-exemplo"),
	InitialToken: todoist.Token{
		AccessToken:  todoist.NewSecret("token-acesso-inicial"),
		RefreshToken: todoist.NewSecret("token-renovacao-inicial"),
	},
})
if err != nil {
	return err
}
customClient, err := todoist.NewClient(todoist.WithOAuth2(source))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithRetry

Define a política de novas tentativas automáticas para falhas temporárias em leituras seguras e lotes de sincronização com identificador único.

**Quando usar:** Serve para aumentar a tolerância a oscilações de rede ou desativar retentativas quando o chamador já controla filas próprias.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Total de tentativas permitidas, somando a chamada inicial; o valor 1 desativa repetições. |
| `policy.MinDelay` | `time.Duration` | Não | Intervalo base aplicado no cálculo do recuo exponencial antes de repetir a requisição. |
| `policy.MaxDelay` | `time.Duration` | Não | Tempo máximo de espera entre tentativas, inclusive ao respeitar o cabeçalho Retry-After. |

**Retorno:** `Option`. Devolve uma opção de configuração que substitui a política padrão de retentativas.

**Exemplo:**

```go
policy := todoist.RetryPolicy{
	MaxAttempts: 4,
	MinDelay:    300 * time.Millisecond,
	MaxDelay:    6 * time.Second,
}
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
	todoist.WithRetry(policy),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithTimeout

Estabelece o tempo limite por tentativa para envio da requisição e leitura completa da resposta em chamadas JSON comuns.

**Quando usar:** Recomendada para encurtar esperas em rotas interativas ou dar mais folga em consultas pesadas de histórico e sincronização.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva máxima permitida para cada tentativa de requisição. |

**Retorno:** `Option`. Devolve uma opção de configuração que altera o prazo padrão de cada tentativa.

**Exemplo:**

```go
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
	todoist.WithTimeout(15*time.Second),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithToken

Configura autenticação portadora usando um token pessoal do Todoist ou um token OAuth 2.0 estático protegido como segredo.

**Quando usar:** Forma mais direta de inicializar o cliente em scripts internos, integrações de conta única ou tarefas agendadas.

```go
func WithToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token de acesso não vazio encapsulado como segredo. |

**Retorno:** `Option`. Devolve uma opção de configuração que valida e aplica o token nas requisições.

**Exemplo:**

```go
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### WithUserAgent

Troca o cabeçalho padrão de identificação da aplicação enviado em todas as chamadas à API.

**Quando usar:** Boa prática para identificar o nome e a versão do seu serviço nos registros de acesso e facilitar o suporte técnico.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto válido e não vazio para o cabeçalho de identificação do agente. |

**Retorno:** `Option`. Devolve uma opção de configuração que substitui o identificador padrão do cliente.

**Exemplo:**

```go
customClient, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-pessoal-exemplo")),
	todoist.WithUserAgent("gestor-tarefas/2.1"),
)
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

## Webhooks

### ParseWebhook

Valida a assinatura criptográfica de um webhook do Todoist, decodifica o evento JSON e extrai o identificador da entrega.

**Quando usar:** Dentro do manipulador HTTP que já leu o corpo bruto da requisição e precisa autenticar e interpretar eventos recebidos do Todoist.

```go
func ParseWebhook(payload []byte, header http.Header, clientSecret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes brutos do corpo da requisição exatamente como foram recebidos pelo servidor. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida contendo a assinatura e o identificador de entrega. |
| `clientSecret` | `Secret` | Sim | Segredo do aplicativo cadastrado no Todoist, usado para validar a assinatura criptográfica. |
| `opts` | `...WebhookOption` | Não | Opções adicionais para personalizar o nome do cabeçalho de assinatura inspecionado. |

**Retorno:** `(WebhookEvent, error)`. Devolve o evento decodificado com o identificador de entrega preenchido ou um erro se a assinatura for inválida ou o JSON estiver malformado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EventName` | `WebhookEventName` | Nome oficial do evento ocorrido entre os 25 tipos de webhook do Todoist. |
| `UserID` | `string` | Identificador do usuário dono da conta onde o evento foi gerado. |
| `Version` | `string` | Versão do esquema do payload entregue pelo webhook. |
| `TriggeredAt` | `string` | Data e hora de disparo do evento no formato RFC 3339. |
| `Initiator` | `*WebhookInitiator` | Dados do usuário que disparou a ação, quando informados pelo payload. |
| `EventData` | `json.RawMessage` | Objeto JSON bruto do recurso afetado, como tarefa, comentário, projeto, seção, etiqueta, filtro ou lembrete. |
| `EventDataExtra` | `json.RawMessage` | Metadados complementares opcionais do evento, como old_item ou update_intent em atualizações de tarefa. |

**Erros para tratar:**

- `ErrInvalidSignature`: Retornado quando o segredo está vazio, o cabeçalho de assinatura falta ou o cálculo criptográfico não confere com o corpo recebido.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
body := []byte(`{"event_name":"item:added","user_id":"42","event_data":{"id":"8485093748"}}`)
secret := todoist.NewSecret("segredo-do-aplicativo")
event, err := todoist.ParseWebhook(body, r.Header, secret)
if err != nil {
	return err
}
fmt.Println(event.EventName, event.DeliveryID)
```

### ReadAndParseWebhook

Lê o corpo de uma requisição de webhook até o limite configurado, valida a assinatura HMAC-SHA256 em tempo constante e decodifica o evento recebido.

**Quando usar:** Ponto de entrada recomendado em servidores HTTP que recebem notificações do Todoist e precisam proteger a memória contra corpos grandes antes de processar o evento.

```go
func ReadAndParseWebhook(r io.Reader, header http.Header, clientSecret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `r` | `io.Reader` | Sim | Leitor do corpo da requisição HTTP recebida pelo endpoint de webhook. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição recebida, contendo a assinatura e o identificador da entrega. |
| `clientSecret` | `Secret` | Sim | Segredo do aplicativo usado para recalcular e conferir a assinatura HMAC-SHA256. |
| `opts` | `...WebhookOption` | Não | Opções opcionais para ajustar o nome do cabeçalho de assinatura ou o limite máximo de bytes lidos. |

**Retorno:** `(WebhookEvent, error)`. Evento decodificado com o identificador de entrega preenchido para deduplicação e eventual erro de leitura, tamanho ou assinatura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EventName` | `WebhookEventName` | Nome oficial do evento ocorrido entre os 25 tipos de webhook do Todoist. |
| `UserID` | `string` | Identificador do usuário dono da conta onde o evento foi gerado. |
| `Version` | `string` | Versão do esquema do payload entregue pelo webhook. |
| `TriggeredAt` | `string` | Data e hora de disparo do evento no formato RFC 3339. |
| `Initiator` | `*WebhookInitiator` | Dados do usuário que disparou a ação, quando informados pelo payload. |
| `EventData` | `json.RawMessage` | Objeto JSON bruto do recurso afetado, como tarefa, comentário, projeto, seção, etiqueta, filtro ou lembrete. |
| `EventDataExtra` | `json.RawMessage` | Metadados complementares opcionais do evento, como old_item ou update_intent em atualizações de tarefa. |

**Erros para tratar:**

- `ErrInvalidSignature`: O cabeçalho de assinatura está ausente, malformado ou não confere com o segredo do aplicativo.
- `ErrWebhookPayloadTooLarge`: O corpo da requisição ultrapassou o limite de bytes configurado (padrão de 1 MiB).
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
segredo := todoist.NewSecret("segredo_aplicativo_ficticio")
evento, err := todoist.ReadAndParseWebhook(
	r.Body,
	r.Header,
	segredo,
	todoist.WithWebhookMaxBytes(512<<10),
)
if err != nil {
	return err
}
fmt.Printf("Evento %s recebido (entrega %s)\n", evento.EventName, evento.DeliveryID)
```

### VerifyWebhook

Confere se a assinatura HMAC-SHA256 presente nos cabeçalhos HTTP corresponde ao corpo bruto da entrega de webhook usando comparação em tempo constante.

**Quando usar:** Indispensável no manipulador HTTP que recebe webhooks do Todoist quando você já leu os bytes do corpo e quer validar autenticidade antes de processar o JSON.

```go
func VerifyWebhook(payload []byte, header http.Header, clientSecret Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Bytes exatos do corpo da requisição recebida, sem reserialização prévia. |
| `header` | `http.Header` | Sim | Conjunto de cabeçalhos HTTP da requisição recebida. |
| `clientSecret` | `Secret` | Sim | Segredo do aplicativo cadastrado no Todoist, usado para recalcular o resumo criptográfico. |
| `opts` | `...WebhookOption` | Não | Opções opcionais para alterar, por exemplo, o nome do cabeçalho onde a assinatura é procurada. |

**Retorno:** `error`. Devolve nulo quando a assinatura bate com o segredo configurado, ou um erro de assinatura inválida caso contrário.

**Erros para tratar:**

- `ErrInvalidSignature`: Devolvido quando a assinatura HMAC-SHA256 do webhook não confere com o client_secret informado. Rejeite a requisição com HTTP 401 e confira o segredo.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
payload, err := io.ReadAll(r.Body)
if err != nil {
	return err
}
secret := todoist.NewSecret("segredo-webhook-exemplo")
if err := todoist.VerifyWebhook(payload, r.Header, secret); err != nil {
	return err
}
fmt.Println("Assinatura válida", len(payload))
```

### WithWebhookHeader

Altera o nome do cabeçalho HTTP consultado para ler a assinatura criptográfica do webhook.

**Quando usar:** Configure esta opção se um proxy intermediário ou balanceador renomear o cabeçalho padrão de assinatura antes de encaminhar a requisição.

```go
func WithWebhookHeader(name string) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP que contém a assinatura em base64; valores vazios mantêm o padrão. |

**Retorno:** `WebhookOption`. Opção de configuração pronta para repassar às funções de verificação e leitura de webhooks.

**Exemplo:**

```go
secret := todoist.NewSecret("segredo-do-aplicativo")
evento, err := todoist.ReadAndParseWebhook(
	r.Body,
	r.Header,
	secret,
	todoist.WithWebhookHeader("X-Assinatura-Encaminhada"),
)
if err != nil {
	log.Fatal(err)
}
fmt.Println(evento.EventName, evento.DeliveryID)
```

### WithWebhookMaxBytes

Define o tamanho máximo aceito, em bytes, ao ler o corpo de uma entrega de webhook.

**Quando usar:** Reduza ou amplie o teto de leitura padrão de um megabyte para proteger o servidor contra cargas excessivas ou acomodar notificações maiores.

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo em bytes para o corpo da requisição; valores zero ou negativos preservam o padrão. |

**Retorno:** `WebhookOption`. Opção de configuração aplicada durante a leitura do corpo da requisição do webhook.

**Exemplo:**

```go
secret := todoist.NewSecret("segredo-do-aplicativo")
evento, err := todoist.ReadAndParseWebhook(
	r.Body,
	r.Header,
	secret,
	todoist.WithWebhookMaxBytes(256<<10),
)
if err != nil {
	log.Fatal(err)
}
fmt.Println(evento.EventName, evento.UserID)
```

## Funções auxiliares

### AuthorizeURL

Monta e valida o endereço de autorização OAuth 2.0 do Todoist com proteção contra falsificação de requisição, desafio PKCE opcional e o separador de escopos exigido pelo tipo da aplicação.

**Quando usar:** No início do fluxo de login OAuth 2.0, para redirecionar o navegador do usuário à tela de consentimento do Todoist.

```go
func AuthorizeURL(params AuthorizeParams) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `params.AuthorizeURL` | `string` | Não | Sobrescreve o endereço de autorização do Todoist; se vazio, usa https://app.todoist.com/oauth/authorize. |
| `params.ClientID` | `string` | Sim | Identificador público obrigatório da aplicação registrada no Todoist. |
| `params.Scopes` | `[]string` | Sim | Lista obrigatória com ao menos um escopo de permissão solicitado ao usuário. |
| `params.State` | `string` | Sim | Token opaco obrigatório usado para validar a resposta e prevenir ataques CSRF. |
| `params.RedirectURI` | `string` | Não | Endereço opcional de retorno para onde o Todoist redireciona após o usuário autorizar o acesso. |
| `params.AppType` | `OAuthAppType` | Não | Define se os escopos serão separados por vírgula (padrão de console) ou por espaço (aplicação dinâmica). |
| `params.CodeChallenge` | `string` | Não | Desafio PKCE no método S256 enviado para proteger a troca de código contra interceptação. |
| `params.AccessLevel` | `OAuthAccessLevel` | Não | Nível de acesso opcional solicitado no fluxo OAuth, podendo ser full ou read_only. |

**Retorno:** `(string, error)`. Endereço completo pronto para redirecionamento no navegador e eventual erro de validação dos parâmetros.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
authURL, err := todoist.AuthorizeURL(todoist.AuthorizeParams{
	ClientID:    "app_exemplo_123",
	Scopes:      []string{todoist.OAuthScopeDataReadWrite},
	State:       "estado-aleatorio-8472",
	RedirectURI: "https://app.example.com/oauth/retorno",
	AppType:     todoist.OAuthAppConsole,
})
if err != nil {
	return err
}
fmt.Println(authURL)
```

### BearerAuth

Cria um autenticador que adiciona o cabeçalho de autorização com o token informado em cada requisição enviada pelo cliente.

**Quando usar:** Ao configurar um cliente autenticado com token pessoal ou token de acesso OAuth 2.0 estático sem renovação automática.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Credencial secreta usada no cabeçalho de autorização das requisições. |

**Retorno:** `Authenticator`. Autenticador pronto para ser passado na criação do cliente HTTP do SDK.

**Exemplo:**

```go
auth := todoist.BearerAuth(todoist.NewSecret("tok_exemplo_9821a"))
customClient, err := todoist.NewClient(todoist.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

### DefaultRetryPolicy

Devolve a configuração padrão de novas tentativas usada na criação do cliente.

**Quando usar:** Serve de ponto de partida quando você quer inspecionar os tempos padrão ou ajustar apenas um limite antes de personalizar o comportamento de repetição do cliente.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Política configurada para até três tentativas no total, com espera exponencial entre duzentos milissegundos e cinco segundos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total de tentativas permitidas, somando a chamada inicial; o valor 1 desativa repetições. |
| `MinDelay` | `time.Duration` | Intervalo base aplicado no cálculo do recuo exponencial antes de repetir a requisição. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera entre tentativas, inclusive ao respeitar o cabeçalho Retry-After. |

**Exemplo:**

```go
policy := todoist.DefaultRetryPolicy()
policy.MaxAttempts = 4
fmt.Println(policy.MaxAttempts, policy.MinDelay, policy.MaxDelay)
```

### ExchangeCode

Troca o código de autorização obtido no navegador por um token de acesso da conta.

**Quando usar:** Etapa executada no retorno do fluxo de login do usuário, logo depois de validar o estado da sessão e antes de salvar a credencial para chamar os demais recursos da conta.

```go
func ExchangeCode(ctx context.Context, params ExchangeCodeParams) (Token, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.TokenURL` | `string` | Não | Sobrescreve o endpoint de token OAuth; se vazio, utiliza https://api.todoist.com/oauth/access_token. |
| `params.ClientID` | `string` | Sim | Identificador público obrigatório da aplicação OAuth no Todoist. |
| `params.ClientSecret` | `Secret` | Não | Segredo da aplicação protegido em Secret, obrigatório salvo quando o método de autenticação for OAuthClientAuthNone. |
| `params.AuthMethod` | `OAuthClientAuthMethod` | Não | Método usado para enviar as credenciais do cliente na requisição de token, com padrão OAuthClientAuthPost. |
| `params.Code` | `Secret` | Sim | Código temporário de autorização obrigatório devolvido pelo Todoist após o consentimento. |
| `params.RedirectURI` | `string` | Não | Mesmo endereço de redirecionamento enviado na etapa de autorização, quando informado. |
| `params.CodeVerifier` | `Secret` | Não | Verificador PKCE correspondente ao desafio enviado inicialmente, usado quando o fluxo adota PKCE. |
| `params.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional clonado pelo SDK antes de executar a chamada. |
| `params.Timeout` | `time.Duration` | Não | Tempo limite da requisição de troca de código, assumindo 30 segundos se omitido. |
| `params.MaxResponseBytes` | `int64` | Não | Limite máximo de bytes lidos na resposta do endpoint de token, com padrão de 1 MiB. |
| `params.Now` | `func() time.Time` | Não | Função opcional para obter a hora atual no cálculo de expiração do token, usando time.Now por padrão. |

**Retorno:** `(Token, error)`. O token de acesso emitido, junto com o token de renovação e o prazo de validade quando habilitados no aplicativo, além de um erro se a troca for recusada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AccessToken` | `Secret` | Token de acesso Bearer protegido pelo tipo Secret. |
| `RefreshToken` | `Secret` | Token rotativo de renovação protegido em Secret, presente quando emitido pelo Todoist. |
| `TokenType` | `string` | Tipo de autenticação retornado pelo servidor, em geral "Bearer". |
| `Scope` | `string` | Escopo efetivamente concedido pelo usuário, que pode ser mais restrito que o solicitado caso o consentimento seja limitado a leitura. |
| `Expiry` | `time.Time` | Instante após o qual o token de acesso deve ser renovado; valor zero aponta token legado sem expiração conhecida. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
tok, err := todoist.ExchangeCode(ctx, todoist.ExchangeCodeParams{
	ClientID:     "app_integracao_exemplo",
	ClientSecret: todoist.NewSecret("segredo_cliente_exemplo"),
	Code:         todoist.NewSecret("codigo_autorizacao_exemplo"),
	RedirectURI:  "https://app.exemplo.com/oauth/retorno",
})
if err != nil {
	return err
}
fmt.Println(tok.TokenType, tok.Scope)
```

### GeneratePKCE

Gera um par de verificador e desafio criptográfico para proteger a troca de código no login.

**Quando usar:** Chame antes de montar o endereço de autorização de aplicativos públicos ou fluxos que reforçam a segurança do código de retorno contra interceptação.

```go
func GeneratePKCE() (PKCE, error)
```

**Retorno:** `(PKCE, error)`. O par contendo verificador secreto, desafio codificado e método de assinatura, além de um erro caso a geração aleatória falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Verifier` | `Secret` | Segredo de alta entropia usado na troca do código pelo token, protegido em Secret. |
| `Challenge` | `string` | Hash SHA-256 do verificador codificado em base64url, enviado na URL de autorização. |
| `Method` | `string` | Método de geração do desafio, preenchido como "S256". |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pkce, err := todoist.GeneratePKCE()
if err != nil {
	return err
}
fmt.Println(pkce.Method, pkce.Challenge)
```

### NewClient

Constrói um novo cliente HTTP pronto para uso concorrente com a API do Todoist, aplicando as opções fornecidas.

**Quando usar:** Na inicialização da aplicação quando você quer configurar autenticação, tempo limite, novas tentativas ou endereço base diretamente no código.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista opcional de configurações aplicadas ao cliente, como credencial, tempo limite, política de novas tentativas e cabeçalhos extras. |

**Retorno:** `(*Client, error)`. Devolve o cliente configurado com todos os serviços prontos para uso ou um erro se alguma opção for nula ou inválida.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-de-exemplo-123456")),
	todoist.WithTimeout(15*time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente do Todoist lendo o token de API, o endereço base e o tempo limite a partir das variáveis de ambiente.

**Quando usar:** Em serviços de servidor, tarefas agendadas e ferramentas de terminal que recebem credenciais pelo ambiente de execução.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas que sobrescrevem ou complementam os valores carregados das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. Devolve o cliente autenticado ou um erro se nenhuma credencial estiver disponível ou se o tempo limite no ambiente for inválido.

**Erros para tratar:**

- `ErrMissingCredentials`: Retornado quando nenhuma credencial de autenticação foi informada nas variáveis de ambiente nem nas opções explícitas.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := todoist.NewClientFromEnv(
	todoist.WithUserAgent("integracao-interna/1.0"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewSecret

Encapsula uma credencial sensível em um valor protegido que oculta o conteúdo real em logs, formatações e serializações.

**Quando usar:** Sempre que você receber um token de acesso ou segredo de aplicativo e quiser evitar vazamento acidental em registros de depuração.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto da credencial sensível que ficará protegido contra exposição acidental. |

**Retorno:** `Secret`. Devolve o valor protegido contendo o segredo informado, exibido como texto oculto ao ser impresso ou serializado.

**Exemplo:**

```go
secret := todoist.NewSecret("segredo-temporario-987654")
fmt.Println(secret.String(), secret.IsZero())
```

### NewSyncCommand

Monta um comando para o lote de sincronização do Todoist já preenchido com um identificador único gerado na hora.

**Quando usar:** Para preparar alterações em lote, como atualizar ou concluir itens na sincronização, garantindo proteção contra duplicidade em novas tentativas.

```go
func NewSyncCommand(cmdType string, args map[string]any) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cmdType` | `string` | Sim | Nome do comando de sincronização aceito pela API do Todoist, como atualização ou conclusão de item. |
| `args` | `map[string]any` | Sim | Mapa com os parâmetros específicos exigidos pelo comando de sincronização escolhido. |

**Retorno:** `(SyncCommand, error)`. Devolve o comando pronto para envio no lote de sincronização ou um erro se o tipo do comando estiver vazio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.NewSyncCommand("item_update", map[string]any{
	"id":      "8485093748",
	"content": "Revisar proposta comercial",
})
if err != nil {
	return err
}
fmt.Println(cmd.Type, cmd.UUID)
```

### NewSyncCreateCommand

Cria um comando de inserção para o lote de sincronização já com identificador único e identificador temporário gerados automaticamente.

**Quando usar:** Ao cadastrar novos recursos via sincronização em lote e precisar referenciar o item recém-criado em comandos seguintes do mesmo envio.

```go
func NewSyncCreateCommand(cmdType string, args map[string]any) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cmdType` | `string` | Sim | Nome do comando de criação aceito pela sincronização do Todoist, como criação de projeto, tarefa ou filtro. |
| `args` | `map[string]any` | Sim | Mapa com os campos do recurso que será criado durante a execução do lote. |

**Retorno:** `(SyncCommand, error)`. Devolve o comando de criação com ambos os identificadores preenchidos ou um erro se o tipo informado estiver vazio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.NewSyncCreateCommand("item_add", map[string]any{
	"content":    "Enviar relatório mensal",
	"project_id": "2203306141",
})
if err != nil {
	return err
}
fmt.Println(cmd.Type, cmd.UUID, cmd.TempID)
```

### NewUUID

Gera um identificador único aleatório na versão 4 compatível com comandos e referências temporárias da sincronização do Todoist.

**Quando usar:** Se você monta estruturas de sincronização manualmente ou precisa criar identificadores únicos antes de enviar operações idempotentes.

```go
func NewUUID() (string, error)
```

**Retorno:** `(string, error)`. Devolve o texto do identificador único gerado no formato padrão ou um erro caso a fonte de entropia falhe.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
id, err := todoist.NewUUID()
if err != nil {
	return err
}
fmt.Println(id)
```

### NoRetry

Retorna uma política que executa cada chamada apenas uma vez, desativando novas tentativas automáticas.

**Quando usar:** Em testes rápidos, verificações com prazo apertado ou fluxos em que a própria aplicação já controla toda a repetição de falhas.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve uma política de tentativas configurada para exatamente uma execução por requisição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total de tentativas permitidas, somando a chamada inicial; o valor 1 desativa repetições. |
| `MinDelay` | `time.Duration` | Intervalo base aplicado no cálculo do recuo exponencial antes de repetir a requisição. |
| `MaxDelay` | `time.Duration` | Tempo máximo de espera entre tentativas, inclusive ao respeitar o cabeçalho Retry-After. |

**Exemplo:**

```go
policy := todoist.NoRetry()
c, err := todoist.NewClient(
	todoist.WithToken(todoist.NewSecret("token-de-exemplo-123456")),
	todoist.WithRetry(policy),
)
if err != nil {
	return err
}
fmt.Println(c != nil, policy.MaxAttempts)
```

### Null

Cria um campo opcional explicitamente marcado como nulo para limpar um atributo existente em chamadas de atualização.

**Quando usar:** Para diferenciar um campo que não deve ser alterado de um campo que precisa ser apagado explicitamente no Todoist.

```go
func Null[T any]() Optional[T]
```

**Retorno:** `Optional[T]`. Devolve um valor opcional configurado como nulo explícito, serializado como nulo no corpo da requisição.

**Exemplo:**

```go
update := todoist.ProjectUpdate{
	FolderID: todoist.Null[int64](),
}
fmt.Println(update.FolderID.IsNull())
```

### RefreshTokenSource

Cria uma fonte de tokens OAuth 2.0 segura para uso concorrente, com cache em memória e renovação coordenada por token rotativo antes do vencimento ou após erro de autenticação.

**Quando usar:** Necessário em serviços que operam continuamente com OAuth 2.0 e precisam renovar tokens de acesso automaticamente sem disparar trocas simultâneas repetidas nem perder o novo token rotativo.

```go
func RefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | Endereço opcional do endpoint de token; usa o endpoint padrão do Todoist quando vazio. |
| `cfg.ClientID` | `string` | Sim | Identificador obrigatório do aplicativo OAuth 2.0. |
| `cfg.ClientSecret` | `Secret` | Não | Segredo do aplicativo OAuth 2.0 em Secret, obrigatório exceto quando AuthMethod é OAuthClientAuthNone. |
| `cfg.AuthMethod` | `OAuthClientAuthMethod` | Não | Modo de envio das credenciais do cliente na renovação; o padrão é OAuthClientAuthPost. |
| `cfg.InitialToken.AccessToken` | `Secret` | Não | Token de acesso Bearer protegido pelo tipo Secret. |
| `cfg.InitialToken.RefreshToken` | `Secret` | Não | Token rotativo de renovação protegido em Secret, presente quando emitido pelo Todoist. |
| `cfg.InitialToken.TokenType` | `string` | Não | Tipo de autenticação retornado pelo servidor, em geral "Bearer". |
| `cfg.InitialToken.Scope` | `string` | Não | Escopo efetivamente concedido pelo usuário, que pode ser mais restrito que o solicitado caso o consentimento seja limitado a leitura. |
| `cfg.InitialToken.Expiry` | `time.Time` | Não | Instante após o qual o token de acesso deve ser renovado; valor zero aponta token legado sem expiração conhecida. |
| `cfg.OnTokenRefresh` | `func(Token)` | Não | Callback disparado após cada rotação bem-sucedida para persistir o novo token. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional usado como base nas requisições de renovação. |
| `cfg.Timeout` | `time.Duration` | Não | Tempo limite de cada tentativa de renovação; padrão de 30 segundos. |
| `cfg.ExpirySkew` | `time.Duration` | Não | Antecedência com que o token em cache é renovado antes de vencer; padrão de 30 segundos. |
| `cfg.MaxResponseBytes` | `int64` | Não | Limite máximo de tamanho aceito na resposta do servidor de token; padrão de 1 MiB. |
| `cfg.Now` | `func() time.Time` | Não | Função de relógio usada para conferir expiração; usa time.Now por padrão. |

**Retorno:** `(TokenSource, error)`. Fonte de tokens pronta para ser passada ao cliente da API e eventual erro de validação na configuração informada.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
fonte, err := todoist.RefreshTokenSource(todoist.RefreshTokenConfig{
	ClientID:     "app_portal_tarefas",
	ClientSecret: todoist.NewSecret("segredo_oauth_ficticio"),
	InitialToken: todoist.Token{
		AccessToken:  todoist.NewSecret("token_acesso_inicial"),
		RefreshToken: todoist.NewSecret("token_renovacao_inicial"),
	},
	OnTokenRefresh: func(novo todoist.Token) {
		fmt.Println("Token renovado para o escopo:", novo.Scope)
	},
})
if err != nil {
	return err
}
tok, err := fonte.Token(ctx)
if err != nil {
	return err
}
fmt.Println("Tipo do token ativo:", tok.TokenType)
```

### Some

Cria um valor opcional preenchido, diferenciando um campo informado de um campo omitido ou nulo.

**Quando usar:** Necessário ao montar atualizações parciais para indicar explicitamente quais atributos devem ser alterados sem tocar nos demais.

```go
func Some[T any](v T) Optional[T]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `T` | Sim | Valor concreto a ser enviado no campo opcional da requisição. |

**Retorno:** `Optional[T]`. Um valor opcional marcado como preenchido com o dado fornecido.

**Exemplo:**

```go
update := todoist.SectionUpdate{
	Name: todoist.Some("Próxima entrega"),
}
if val, ok := update.Name.Value(); ok {
	fmt.Println("Novo nome configurado:", val)
}
```

### SyncFilterAdd

Monta um comando de sincronização para criar um novo filtro com identificadores únicos gerados automaticamente.

**Quando usar:** Como a API REST não cria filtros diretamente, esta função prepara o comando de inclusão para envio em lote pela sincronização.

```go
func SyncFilterAdd(name, query string, extra map[string]any) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome exibido para o novo filtro. |
| `query` | `string` | Sim | Expressão de consulta no formato de filtros do Todoist. |
| `extra` | `map[string]any` | Sim | Mapa opcional com atributos adicionais do filtro, como cor ou marcação de favorito. |

**Retorno:** `(SyncCommand, error)`. O comando pronto para inclusão em uma requisição de sincronização e um eventual erro na geração dos identificadores.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncFilterAdd("Urgentes da semana", "p1 & 7 days", map[string]any{
	"color":       "berry_red",
	"is_favorite": true,
})
if err != nil {
	return err
}
fmt.Println("Comando criado:", cmd.Type, cmd.TempID)
```

### SyncFilterDelete

Monta um comando de sincronização para excluir de forma permanente um filtro existente.

**Quando usar:** Adequado para rotinas de limpeza em lote que precisam apagar filtros sem uso diretamente pela sincronização.

```go
func SyncFilterDelete(id string) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do filtro que será removido permanentemente. |

**Retorno:** `(SyncCommand, error)`. O comando de exclusão pronto para envio em lote e um eventual erro ao gerar o identificador único.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncFilterDelete("9k2m4n6p8q")
if err != nil {
	return err
}
fmt.Println("Comando de exclusão:", cmd.Type, cmd.UUID)
```

### SyncFilterUpdate

Monta um comando de sincronização para alterar campos de um filtro já cadastrado.

**Quando usar:** Serve para ajustar a expressão de busca, renomear ou trocar a cor de um filtro dentro de um lote de sincronização.

```go
func SyncFilterUpdate(id string, updates map[string]any) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do filtro que terá os dados modificados. |
| `updates` | `map[string]any` | Sim | Mapa com os campos a atualizar, como nome, consulta, cor ou favorito. |

**Retorno:** `(SyncCommand, error)`. O comando de atualização configurado com identificador único e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncFilterUpdate("9k2m4n6p8q", map[string]any{
	"name":  "Prioridades do dia",
	"query": "today & p1",
})
if err != nil {
	return err
}
fmt.Println("Comando de atualização:", cmd.Type, cmd.UUID)
```

### SyncItemAdd

Monta um comando de sincronização para criar uma tarefa nova com identificador único e identificador temporário.

**Quando usar:** Recomendado ao inserir várias tarefas de uma só vez ou quando comandos seguintes no mesmo lote precisam referenciar a tarefa recém-criada.

```go
func SyncItemAdd(args map[string]any) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `args` | `map[string]any` | Sim | Mapa com os atributos da nova tarefa, como conteúdo, projeto e prazo. |

**Retorno:** `(SyncCommand, error)`. O comando de criação pronto para o lote de sincronização e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncItemAdd(map[string]any{
	"content":    "Preparar pauta da reunião semanal",
	"project_id": "6c8g9h2k4m",
	"priority":   4,
})
if err != nil {
	return err
}
fmt.Println("Tarefa preparada:", cmd.Type, cmd.TempID)
```

### SyncItemComplete

Monta um comando de sincronização para concluir uma tarefa específica.

**Quando usar:** Prático para finalizar várias tarefas em lote junto com outras alterações de sincronização em uma só chamada.

```go
func SyncItemComplete(id string) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da tarefa a ser marcada como concluída. |

**Retorno:** `(SyncCommand, error)`. O comando de conclusão com identificador único e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncItemComplete("4x8v2n6m1p")
if err != nil {
	return err
}
fmt.Println("Conclusão agendada:", cmd.Type, cmd.UUID)
```

### SyncItemDelete

Monta um comando de sincronização para apagar permanentemente uma tarefa.

**Quando usar:** Usado quando uma integração precisa descartar tarefas obsoletas em lote sem manter histórico no projeto.

```go
func SyncItemDelete(id string) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da tarefa que será apagada definitivamente. |

**Retorno:** `(SyncCommand, error)`. O comando de remoção configurado para o lote de sincronização e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncItemDelete("4x8v2n6m1p")
if err != nil {
	return err
}
fmt.Println("Remoção preparada:", cmd.Type, cmd.UUID)
```

### SyncItemUpdate

Monta um comando de sincronização para editar atributos de uma tarefa existente.

**Quando usar:** Útil para atualizar títulos, prioridades ou prazos de múltiplas tarefas no mesmo pacote de sincronização.

```go
func SyncItemUpdate(args map[string]any) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `args` | `map[string]any` | Sim | Mapa contendo o identificador da tarefa e os campos que serão modificados. |

**Retorno:** `(SyncCommand, error)`. O comando de edição com identificador único e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncItemUpdate(map[string]any{
	"id":       "4x8v2n6m1p",
	"content":  "Revisar contrato com o jurídico",
	"priority": 3,
})
if err != nil {
	return err
}
fmt.Println("Edição preparada:", cmd.Type, cmd.UUID)
```

### SyncProjectAdd

Monta um comando de sincronização para criar um projeto com identificador único e identificador temporário.

**Quando usar:** Excelente para criar um projeto e, no mesmo lote, já adicionar seções ou tarefas apontando para o identificador temporário dele.

```go
func SyncProjectAdd(args map[string]any) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `args` | `map[string]any` | Sim | Mapa com os dados do novo projeto, como nome, cor e estilo de visualização. |

**Retorno:** `(SyncCommand, error)`. O comando de criação de projeto e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncProjectAdd(map[string]any{
	"name":       "Lançamento Trimestral",
	"color":      "blue",
	"view_style": "board",
})
if err != nil {
	return err
}
fmt.Println("Projeto preparado:", cmd.Type, cmd.TempID)
```

### SyncProjectDelete

Monta um comando de sincronização para remover definitivamente um projeto e todas as tarefas dentro dele.

**Quando usar:** Destinado a rotinas administrativas que desmontam projetos encerrados em lote pela sincronização.

```go
func SyncProjectDelete(id string) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do projeto que será excluído junto com suas tarefas. |

**Retorno:** `(SyncCommand, error)`. O comando de exclusão de projeto com identificador único e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncProjectDelete("6c8g9h2k4m")
if err != nil {
	return err
}
fmt.Println("Exclusão de projeto preparada:", cmd.Type, cmd.UUID)
```

### SyncShareProject

Monta um comando de sincronização para enviar um convite de compartilhamento de projeto por e-mail.

**Quando usar:** Indicado ao integrar novos membros da equipe em projetos compartilhados dentro de um lote de sincronização, ciente de que dispara um e-mail real ao destinatário.

```go
func SyncShareProject(projectID, email string) (SyncCommand, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `projectID` | `string` | Sim | Identificador do projeto que será compartilhado. |
| `email` | `string` | Sim | Endereço de e-mail da pessoa convidada a colaborar no projeto. |

**Retorno:** `(SyncCommand, error)`. O comando de compartilhamento com identificador único e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Type` | `string` | Nome da operação da API Sync, como item_add, project_add, filter_add ou item_delete. |
| `UUID` | `string` | Identificador único de idempotência reutilizado em novas tentativas; gerado pelo SDK se omitido. |
| `TempID` | `string` | Identificador temporário opcional para referenciar recursos recém-criados no mesmo lote. |
| `Args` | `map[string]any` | Objeto com os parâmetros exigidos pelo comando escolhido. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
cmd, err := todoist.SyncShareProject("6c8g9h2k4m", "camila.souza@example.com")
if err != nil {
	return err
}
fmt.Println("Convite preparado:", cmd.Type, cmd.UUID)
```

### TokenAuth

Monta um autenticador que consulta uma fonte de tokens a cada tentativa de requisição e preenche o cabeçalho de autorização com token portador.

**Quando usar:** Necessário ao combinar o cliente com tokens OAuth 2.0 que expiram e precisam ser renovados automaticamente entre chamadas.

```go
func TokenAuth(source TokenSource) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte responsável por fornecer o token de acesso válido em cada chamada. |

**Retorno:** `Authenticator`. Devolve um autenticador pronto para ser conectado ao cliente e capaz de repassar sinais de invalidação quando o servidor responde com falha de autorização.

**Exemplo:**

```go
source, err := todoist.RefreshTokenSource(todoist.RefreshTokenConfig{
	ClientID:     "app-agenda-equipe",
	ClientSecret: todoist.NewSecret("segredo-oauth-exemplo"),
	InitialToken: todoist.Token{
		AccessToken:  todoist.NewSecret("token-acesso-inicial"),
		RefreshToken: todoist.NewSecret("token-renovacao-inicial"),
	},
})
if err != nil {
	return err
}
auth := todoist.TokenAuth(source)
customClient, err := todoist.NewClient(todoist.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(customClient != nil)
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultMaxWebhookBytes` | `-` | Tamanho máximo padrão aceito para leitura do corpo de um webhook em ReadAndParseWebhook (1 MiB). |
| `DefaultWebhookHeader` | `"X-Todoist-Hmac-SHA256"` | Nome do cabeçalho HTTP que traz a assinatura HMAC-SHA256 em Base64 enviada pelo Todoist (X-Todoist-Hmac-SHA256). |
| `MaxSyncCommands` | `100` | Quantidade máxima de comandos permitida pelo Todoist em uma única requisição em lote ao endpoint Sync. |
| `OAuthScopeBackupsRead` | `"backups:read"` | Escopo OAuth que autoriza apenas a leitura e listagem de backups da conta no Todoist. |
| `OAuthScopeDataDelete` | `"data:delete"` | Escopo OAuth que autoriza apagar tarefas, comentários, etiquetas e demais dados do usuário. |
| `OAuthScopeDataRead` | `"data:read"` | Escopo OAuth que concede acesso somente de leitura aos projetos, tarefas e demais dados da conta. |
| `OAuthScopeDataReadWrite` | `"data:read_write"` | Escopo OAuth que autoriza ler, criar e alterar projetos, tarefas, seções, comentários e etiquetas. |
| `OAuthScopeProjectDelete` | `"project:delete"` | Escopo OAuth específico exigido para excluir projetos inteiros da conta no Todoist. |
| `OAuthScopeTaskAdd` | `"task:add"` | Escopo OAuth mínimo que permite apenas adicionar novas tarefas sem ler nem alterar as existentes. |
| `WebhookDeliveryIDHeader` | `"X-Todoist-Delivery-ID"` | Nome do cabeçalho HTTP que identifica de forma estável cada entrega de webhook para deduplicação (X-Todoist-Delivery-ID). |

### DurationUnit

Unidade de tempo aceita na estimativa de duração de uma tarefa.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DurationUnitDay` | `day` | Expressa a duração estimada da tarefa em dias inteiros. |
| `DurationUnitMinute` | `minute` | Expressa a duração estimada da tarefa em minutos. |

### EmailObjectType

Tipo de recurso de destino usado ao gerar um endereço de encaminhamento de e-mail no Todoist.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `EmailObjectTypeProject` | `project` | Encaminha e-mails diretamente como novas tarefas dentro de um projeto. |
| `EmailObjectTypeProjectComments` | `project_comments` | Converte e-mails encaminhados em comentários de nível de projeto. |
| `EmailObjectTypeTask` | `task` | Converte e-mails encaminhados em comentários anexados a uma tarefa específica. |

### IDMappingObject

Define qual tipo de recurso do Todoist será consultado na conversão de IDs legados para a API v1.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `IDMappingObjectComments` | `comments` | Converte identificadores de comentários de tarefas ou projetos. |
| `IDMappingObjectLocationReminders` | `location_reminders` | Converte identificadores de lembretes baseados em localização. |
| `IDMappingObjectProjects` | `projects` | Converte identificadores de projetos pessoais ou de workspace. |
| `IDMappingObjectReminders` | `reminders` | Converte identificadores de lembretes agendados por data ou horário. |
| `IDMappingObjectSections` | `sections` | Converte identificadores de seções dentro de projetos. |
| `IDMappingObjectTasks` | `tasks` | Converte identificadores de tarefas. |

### LocationTrigger

Indica em qual momento o lembrete de localização deve ser acionado em relação à área configurada.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `LocationTriggerOnEnter` | `on_enter` | Dispara o lembrete quando o dispositivo entra no raio do local. |
| `LocationTriggerOnLeave` | `on_leave` | Dispara o lembrete quando o dispositivo sai do raio do local. |

### OAuthAccessLevel

Define o nível de acesso opcional enviado no parâmetro access_level da URL de autorização OAuth.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `OAuthAccessLevelFull` | `full` | Solicita permissão completa conforme os escopos pedidos pelo aplicativo. |
| `OAuthAccessLevelReadOnly` | `read_only` | Restringe a autorização apenas a operações de leitura. |

### OAuthAppType

Diferencia como o aplicativo OAuth 2.0 foi registrado no Todoist, o que altera o separador de escopos na URL de autorização.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `OAuthAppConsole` | `console` | Aplicativo cadastrado manualmente no App Management Console do Todoist. |
| `OAuthAppDynamic` | `dynamic` | Aplicativo registrado dinamicamente via fluxo de registro OAuth. |

### OAuthClientAuthMethod

Determina como as credenciais do cliente OAuth são enviadas na chamada de troca ou renovação de token.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `OAuthClientAuthBasic` | `client_secret_basic` | Envia client_id e client_secret no cabeçalho HTTP Authorization Basic. |
| `OAuthClientAuthNone` | `none` | Não envia segredo de cliente, usado em clientes públicos com PKCE. |
| `OAuthClientAuthPost` | `client_secret_post` | Envia client_id e client_secret no corpo da requisição de formulário. |

### Priority

Nível de prioridade de uma tarefa no Todoist. A API inverte os números em relação ao aplicativo: a prioridade 1 (urgente) vale 4 na API e a prioridade 4 (normal) vale 1.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `Priority1` | `4` | Prioridade urgente (P1 no aplicativo, bandeira vermelha). |
| `Priority2` | `3` | Prioridade alta (P2 no aplicativo, bandeira laranja). |
| `Priority3` | `2` | Prioridade média (P3 no aplicativo, bandeira azul). |
| `Priority4` | `1` | Prioridade normal (P4 no aplicativo), padrão para novas tarefas. |

### ProjectStatus

Estágio do ciclo de vida de um projeto dentro de um workspace do Todoist.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ProjectStatusCanceled` | `CANCELED` | Projeto encerrado sem conclusão. |
| `ProjectStatusCompleted` | `COMPLETED` | Projeto finalizado com todas as entregas concluídas. |
| `ProjectStatusInProgress` | `IN_PROGRESS` | Projeto em execução ativa pela equipe. |
| `ProjectStatusPaused` | `PAUSED` | Projeto temporariamente suspenso. |
| `ProjectStatusPlanned` | `PLANNED` | Projeto planejado que ainda não começou. |

### ProjectViewStyle

Formato visual usado para exibir as tarefas de um projeto no Todoist.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ProjectViewStyleBoard` | `board` | Organiza as seções em colunas no estilo quadro Kanban. |
| `ProjectViewStyleCalendar` | `calendar` | Exibe as tarefas distribuídas em uma grade de calendário. |
| `ProjectViewStyleList` | `list` | Mostra as tarefas em lista vertical tradicional. |
| `ProjectViewStyleTable` | `table` | Apresenta as tarefas em linhas e colunas configuráveis. |

### ProjectVisibility

Define o alcance de quem pode encontrar e abrir um projeto.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ProjectVisibilityPublic` | `public` | Qualquer pessoa com o link público pode visualizar o projeto. |
| `ProjectVisibilityRestricted` | `restricted` | Acesso limitado apenas aos colaboradores convidados diretamente. |
| `ProjectVisibilityTeam` | `team` | Visível para todos os membros do workspace. |

### ReminderServiceChannel

Canal usado pelo Todoist para entregar a notificação de um lembrete.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ReminderServiceEmail` | `email` | Envia o aviso do lembrete para o endereço de e-mail da conta. |
| `ReminderServicePush` | `push` | Dispara uma notificação push nos dispositivos conectados ao Todoist. |

### ReminderType

Modalidade de agendamento de um lembrete baseado em tempo.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ReminderTypeAbsolute` | `absolute` | Dispara em uma data e hora exatas definidas no lembrete. |
| `ReminderTypeRelative` | `relative` | Dispara alguns minutos antes do vencimento da tarefa associada. |

### WebhookEventName

Identificador de um dos 25 eventos oficiais de webhook do Todoist, seguindo a nomenclatura de Sync (item e note).

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WebhookEventFilterAdded` | `filter:added` | Disparado quando um novo filtro é criado na conta. |
| `WebhookEventFilterDeleted` | `filter:deleted` | Disparado quando um filtro existente é excluído. |
| `WebhookEventFilterUpdated` | `filter:updated` | Disparado quando o nome, a consulta ou outra propriedade de um filtro é alterada. |
| `WebhookEventItemAdded` | `item:added` | Disparado quando uma nova tarefa é criada. |
| `WebhookEventItemCompleted` | `item:completed` | Disparado quando uma tarefa é marcada como concluída. |
| `WebhookEventItemDeleted` | `item:deleted` | Disparado quando uma tarefa é excluída. |
| `WebhookEventItemUncompleted` | `item:uncompleted` | Disparado quando uma tarefa concluída é reaberta. |
| `WebhookEventItemUpdated` | `item:updated` | Disparado quando qualquer campo de uma tarefa é modificado. |
| `WebhookEventLabelAdded` | `label:added` | Disparado quando uma nova etiqueta pessoal ou compartilhada é criada. |
| `WebhookEventLabelDeleted` | `label:deleted` | Disparado quando uma etiqueta é removida. |
| `WebhookEventLabelUpdated` | `label:updated` | Disparado quando o nome, a cor ou a ordem de uma etiqueta muda. |
| `WebhookEventNoteAdded` | `note:added` | Disparado quando um novo comentário é adicionado a uma tarefa ou projeto. |
| `WebhookEventNoteDeleted` | `note:deleted` | Disparado quando um comentário é excluído. |
| `WebhookEventNoteUpdated` | `note:updated` | Disparado quando o conteúdo ou o anexo de um comentário é editado. |
| `WebhookEventProjectAdded` | `project:added` | Disparado quando um novo projeto é criado. |
| `WebhookEventProjectArchived` | `project:archived` | Disparado quando um projeto é arquivado. |
| `WebhookEventProjectDeleted` | `project:deleted` | Disparado quando um projeto é excluído. |
| `WebhookEventProjectUnarchived` | `project:unarchived` | Disparado quando um projeto arquivado volta a ficar ativo. |
| `WebhookEventProjectUpdated` | `project:updated` | Disparado quando o nome, a cor, a visualização ou outra configuração de um projeto muda. |
| `WebhookEventReminderFired` | `reminder:fired` | Disparado quando um lembrete agendado toca. |
| `WebhookEventSectionAdded` | `section:added` | Disparado quando uma nova seção é criada em um projeto. |
| `WebhookEventSectionArchived` | `section:archived` | Disparado quando uma seção é arquivada. |
| `WebhookEventSectionDeleted` | `section:deleted` | Disparado quando uma seção é excluída. |
| `WebhookEventSectionUnarchived` | `section:unarchived` | Disparado quando uma seção arquivada é restaurada. |
| `WebhookEventSectionUpdated` | `section:updated` | Disparado quando o nome ou a posição de uma seção é alterado. |

### WorkspaceRole

Papel atribuído a uma pessoa dentro de um workspace do Todoist.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WorkspaceRoleAdmin` | `ADMIN` | Administrador com permissão para gerenciar configurações, membros, projetos e plano do workspace. |
| `WorkspaceRoleGuest` | `GUEST` | Convidado externo com acesso restrito apenas aos projetos compartilhados com ele. |
| `WorkspaceRoleMember` | `MEMBER` | Membro regular da equipe com acesso aos projetos abertos e recursos comuns do workspace. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | Requisição rejeitada pelo Todoist com HTTP 400. Revise parâmetros obrigatórios, sintaxe de filtro e formato dos campos antes de repetir. |
| `ErrConflict` | Conflito com um registro já existente no Todoist (HTTP 409). Consulte o estado remoto antes de decidir se deve atualizar. |
| `ErrForbidden` | Acesso negado pelo Todoist (HTTP 403). Confira os escopos OAuth do token ou as permissões do usuário no projeto ou workspace. |
| `ErrInvalidSignature` | Devolvido quando a assinatura HMAC-SHA256 do webhook não confere com o client_secret informado. Rejeite a requisição com HTTP 401 e confira o segredo. |
| `ErrMissingCredentials` | Devolvido por NewClientFromEnv quando TODOIST_API_TOKEN não está definido no ambiente. Configure o token antes de criar o cliente. |
| `ErrNotFound` | Recurso não encontrado no Todoist (HTTP 404). Verifique se o identificador da tarefa, projeto, seção ou comentário ainda existe. |
| `ErrRateLimited` | Limite de chamadas da API do Todoist excedido (HTTP 429). Respeite o tempo de espera em RetryAfter antes de tentar novamente. |
| `ErrResponseTooLarge` | Resposta acima do limite de bytes configurado em WithMaxResponseBytes. Ajuste o limite ou reduza o tamanho da página consultada. |
| `ErrServer` | Erro interno no servidor do Todoist (HTTP 500 a 599). Repita leituras após breve pausa e confira o estado remoto antes de reenviar escritas. |
| `ErrSyncPartialFailure` | Devolvido por Sync.Do quando a API responde HTTP 200 mas um ou mais comandos do lote falharam em sync_status. Inspecione SyncError.Failed para tratar apenas os comandos recusados. |
| `ErrUnauthorized` | Credencial ausente, inválida ou expirada no Todoist (HTTP 401). Verifique o token pessoal ou renove o acesso OAuth. |
| `ErrUnprocessableEntity` | Dados recusados por validação de negócio do Todoist (HTTP 422). Leia os detalhes do APIError e corrija o campo rejeitado. |
| `ErrWebhookPayloadTooLarge` | Corpo do webhook ultrapassou o limite configurado em WithWebhookMaxBytes. Responda HTTP 413 ou ajuste o teto caso espere cargas maiores. |
| `ErrWriteResponseUnreadable` | O Todoist aceitou a escrita (HTTP 2xx), mas o corpo da resposta falhou ao ler ou decodificar. Consulte o recurso antes de repetir para evitar duplicidade. |

