# Referência de métodos do Supabase SDK para Go

SDK da Promovaweb para você integrar o Supabase no seu sistema desenvolvido em Go.

## Sumário

- [Advisors](methods/advisors.md)
  - [`Advisors.GetPerformanceAdvisors`](methods/advisors.md#advisorsgetperformanceadvisors): Obtém alertas e sugestões de desempenho (índices ausentes, consultas lentas) do projeto.
  - [`Advisors.GetSecurityAdvisors`](methods/advisors.md#advisorsgetsecurityadvisors): Obtém alertas de segurança (como tabelas sem RLS ou permissões amplas) do projeto.
- [Analytics](methods/analytics.md)
  - [`Analytics.GetProjectFunctionCombinedStats`](methods/analytics.md#analyticsgetprojectfunctioncombinedstats): Consulta estatísticas combinadas de execução e latência das Edge Functions do projeto.
  - [`Analytics.GetProjectLogs`](methods/analytics.md#analyticsgetprojectlogs): Executa uma consulta SQL ou LQL sobre os logs unificados do projeto via GET.
  - [`Analytics.GetProjectLogsAll`](methods/analytics.md#analyticsgetprojectlogsall): Consulta o endpoint /analytics/endpoints/logs.all do projeto.
  - [`Analytics.GetProjectUsageAPICount`](methods/analytics.md#analyticsgetprojectusageapicount): Obtém a contagem de requisições por serviço (REST, Auth, Storage e Realtime) no intervalo escolhido.
  - [`Analytics.GetProjectUsageRequestCount`](methods/analytics.md#analyticsgetprojectusagerequestcount): Retorna a contagem agregada de requisições de API do projeto.
  - [`Analytics.PostProjectLogs`](methods/analytics.md#analyticspostprojectlogs): Executa consultas SQL ou LQL longas sobre os logs do projeto enviando o filtro no corpo POST.
  - [`Analytics.ScrapeProjectMetrics`](methods/analytics.md#analyticsscrapeprojectmetrics): Coleta métricas no formato Prometheus do banco primário ou de uma réplica de leitura.
  - [`Analytics.ScrapeProjectMetricsLegacy`](methods/analytics.md#analyticsscrapeprojectmetricslegacy): Coleta métricas Prometheus pela rota legada /analytics/endpoints/metrics.
- [AuthConfig](methods/authconfig.md)
  - [`AuthConfig.CreateLegacySigningKey`](methods/authconfig.md#authconfigcreatelegacysigningkey): Importa o segredo JWT legado do projeto como uma chave de assinatura ativa (rota sujeita a remoção futura; trate HTTP 404).
  - [`AuthConfig.CreateProjectSigningKey`](methods/authconfig.md#authconfigcreateprojectsigningkey): Cria uma nova chave de assinatura JWT em estado standby para rotação sem indisponibilidade.
  - [`AuthConfig.CreateProjectTPAIntegration`](methods/authconfig.md#authconfigcreateprojecttpaintegration): Cadastra uma integração de autenticação de terceiros (Third-Party Auth via OIDC ou JWKS).
  - [`AuthConfig.CreateSSOProvider`](methods/authconfig.md#authconfigcreatessoprovider): Cria um novo provedor de Single Sign-On (SAML 2.0) no Auth do projeto.
  - [`AuthConfig.DeleteProjectTPAIntegration`](methods/authconfig.md#authconfigdeleteprojecttpaintegration): Remove permanentemente uma integração Third-Party Auth do projeto.
  - [`AuthConfig.DeleteSSOProvider`](methods/authconfig.md#authconfigdeletessoprovider): Remove permanentemente um provedor SSO SAML pelo seu UUID.
  - [`AuthConfig.GetAuthServiceConfig`](methods/authconfig.md#authconfiggetauthserviceconfig): Lê todas as configurações do Supabase Auth (provedores OAuth, SMTP, MFA, hooks, senhas e limites).
  - [`AuthConfig.GetLegacySigningKey`](methods/authconfig.md#authconfiggetlegacysigningkey): Consulta o estado da chave de assinatura criada a partir do segredo JWT legado (trate HTTP 404).
  - [`AuthConfig.GetProjectSigningKey`](methods/authconfig.md#authconfiggetprojectsigningkey): Consulta algoritmo, situação e chave pública JWK de uma chave de assinatura JWT específica.
  - [`AuthConfig.GetProjectSigningKeys`](methods/authconfig.md#authconfiggetprojectsigningkeys): Lista todas as chaves de assinatura JWT do projeto (ativas, standby e revogadas).
  - [`AuthConfig.GetProjectTPAIntegration`](methods/authconfig.md#authconfiggetprojecttpaintegration): Consulta detalhes e JWKS resolvido de uma integração Third-Party Auth.
  - [`AuthConfig.GetSSOProvider`](methods/authconfig.md#authconfiggetssoprovider): Busca domínios e metadados SAML de um provedor SSO específico.
  - [`AuthConfig.ListProjectTPAIntegrations`](methods/authconfig.md#authconfiglistprojecttpaintegrations): Lista todas as integrações Third-Party Auth configuradas no projeto.
  - [`AuthConfig.ListSSOProvider`](methods/authconfig.md#authconfiglistssoprovider): Lista todos os provedores SSO SAML configurados no projeto.
  - [`AuthConfig.RemoveProjectSigningKey`](methods/authconfig.md#authconfigremoveprojectsigningkey): Apaga definitivamente uma chave de assinatura JWT que já esteja revogada há tempo suficiente.
  - [`AuthConfig.UpdateAuthServiceConfig`](methods/authconfig.md#authconfigupdateauthserviceconfig): Atualiza parcialmente configurações do Supabase Auth (URL do site, provedores OAuth, SMTP, MFA, hooks ou políticas de senha).
  - [`AuthConfig.UpdateProjectSigningKey`](methods/authconfig.md#authconfigupdateprojectsigningkey): Altera o status de uma chave de assinatura JWT (por exemplo, promovendo standby para in_use ou revogando).
  - [`AuthConfig.UpdateSSOProvider`](methods/authconfig.md#authconfigupdatessoprovider): Atualiza domínios, metadados XML/URL ou mapeamento de atributos de um provedor SSO SAML.
- [Billing](methods/billing.md)
  - [`Billing.ApplyProjectAddon`](methods/billing.md#billingapplyprojectaddon): Contrata ou altera um add-on faturável do projeto (como porte de compute, PITR ou IPv4). Atenção: gera cobrança na fatura da organização.
  - [`Billing.ListProjectAddons`](methods/billing.md#billinglistprojectaddons): Lista os add-ons já contratados e as opções disponíveis com preço para o projeto.
  - [`Billing.RemoveProjectAddon`](methods/billing.md#billingremoveprojectaddon): Cancela um adicional faturável ou reduz o porte da instância de computação do projeto.
- [Branches](methods/branches.md)
  - [`Branches.CountActionRuns`](methods/branches.md#branchescountactionruns): Executa HEAD /v1/projects/{ref}/actions para obter a contagem de execuções de ações de branch nos cabeçalhos.
  - [`Branches.CreateBranch`](methods/branches.md#branchescreatebranch): Cria uma nova ramificação de banco de dados vinculada ou não a uma branch Git.
  - [`Branches.DeleteBranch`](methods/branches.md#branchesdeletebranch): Exclui uma ramificação de banco de dados (ou agenda exclusão se force=false), sem repetição automática.
  - [`Branches.DiffBranch`](methods/branches.md#branchesdiffbranch): Gera as diferenças SQL entre o esquema da ramificação e o banco principal.
  - [`Branches.DisablePreviewBranching`](methods/branches.md#branchesdisablepreviewbranching): Desativa o recurso de ramificações de pré-visualização no projeto em chamada única irreversível.
  - [`Branches.GetActionRun`](methods/branches.md#branchesgetactionrun): Consulta o estado e as etapas de uma execução automatizada de ramificação.
  - [`Branches.GetActionRunLogs`](methods/branches.md#branchesgetactionrunlogs): Baixa o log textual de uma execução de ação de branch.
  - [`Branches.GetBranch`](methods/branches.md#branchesgetbranch): Busca os metadados de uma ramificação pelo nome dentro do projeto.
  - [`Branches.GetBranchConfig`](methods/branches.md#branchesgetbranchconfig): Obtém dados de conexão (host, porta, credenciais protegidas em Secret) e detalhes de uma ramificação.
  - [`Branches.ListActionRuns`](methods/branches.md#brancheslistactionruns): Lista o histórico de execuções de ações das branches de um projeto.
  - [`Branches.ListBranches`](methods/branches.md#brancheslistbranches): Lista todas as ramificações de banco de dados existentes no projeto.
  - [`Branches.MergeBranch`](methods/branches.md#branchesmergebranch): Aplica as migrações de uma ramificação de banco de dados no banco principal.
  - [`Branches.PushBranch`](methods/branches.md#branchespushbranch): Envia e reaplica migrações pendentes na ramificação de banco de dados.
  - [`Branches.ResetBranch`](methods/branches.md#branchesresetbranch): Reinicia o banco de dados de uma ramificação recriando-o do zero a partir das migrações, sem retry.
  - [`Branches.RestoreBranch`](methods/branches.md#branchesrestorebranch): Cancela a exclusão agendada e recupera uma ramificação ainda dentro da janela de carência.
  - [`Branches.UpdateActionRunStatus`](methods/branches.md#branchesupdateactionrunstatus): Atualiza o estado das etapas (clone, migrate, seed, deploy, health) de uma execução de ação.
  - [`Branches.UpdateBranchConfig`](methods/branches.md#branchesupdatebranchconfig): Altera nome, referência Git associada, URL de notificação ou persistência de uma ramificação.
- [Database](methods/database.md)
  - [`Database.AcceptInviteExternalJITAccess`](methods/database.md#databaseacceptinviteexternaljitaccess): Aceita um convite de acesso temporário JIT (Just-In-Time) ao banco de dados para um usuário externo.
  - [`Database.ApplyMigration`](methods/database.md#databaseapplymigration): Executa e registra uma nova migração SQL no histórico do banco de dados do projeto.
  - [`Database.AuthorizeJITAccess`](methods/database.md#databaseauthorizejitaccess): Autoriza uma sessão temporária JIT vinculando o usuário autenticado a um papel do Postgres.
  - [`Database.CreateLoginRole`](methods/database.md#databasecreateloginrole): Cria um papel temporário de acesso ao Postgres com senha efêmera para uso da CLI.
  - [`Database.CreateRestorePoint`](methods/database.md#databasecreaterestorepoint): Cria um ponto nomeado de restauração no banco Postgres do projeto.
  - [`Database.DeleteInviteExternalJITAccess`](methods/database.md#databasedeleteinviteexternaljitaccess): Cancela um convite pendente de acesso JIT para usuário externo.
  - [`Database.DeleteJITAccess`](methods/database.md#databasedeletejitaccess): Remove o mapeamento de acesso JIT de um usuário específico no projeto.
  - [`Database.DeleteLoginRoles`](methods/database.md#databasedeleteloginroles): Exclui todos os papéis temporários de acesso CLI existentes no banco do projeto.
  - [`Database.DisableReadonlyModeTemporarily`](methods/database.md#databasedisablereadonlymodetemporarily): Desativa temporariamente por 15 minutos o modo somente leitura ativado por limite de disco.
  - [`Database.EnableDatabaseWebhook`](methods/database.md#databaseenabledatabasewebhook): Habilita a extensão e infraestrutura de Database Webhooks (pg_net) no projeto.
  - [`Database.GenerateTypescriptTypes`](methods/database.md#databasegeneratetypescripttypes): Gera definições TypeScript a partir do esquema atual do banco Postgres.
  - [`Database.GetBackupSchedule`](methods/database.md#databasegetbackupschedule): Consulta o horário diário UTC configurado para backups automáticos do projeto.
  - [`Database.GetDatabaseMetadata`](methods/database.md#databasegetdatabasemetadata): Lista os bancos e schemas existentes na instância Postgres do projeto.
  - [`Database.GetDatabaseOpenapi`](methods/database.md#databasegetdatabaseopenapi): Obtém a especificação OpenAPI gerada pelo PostgREST para o schema informado.
  - [`Database.GetJITAccess`](methods/database.md#databasegetjitaccess): Consulta os mapeamentos de papéis JIT atribuídos ao usuário autenticado.
  - [`Database.GetJITAccessConfig`](methods/database.md#databasegetjitaccessconfig): Verifica se o recurso de acesso temporário JIT está habilitado no projeto.
  - [`Database.GetMigration`](methods/database.md#databasegetmigration): Consulta os comandos SQL, rollback e autor de uma migração específica no histórico.
  - [`Database.GetPoolerConfig`](methods/database.md#databasegetpoolerconfig): Consulta a configuração do gerenciador de conexões Supavisor (host, porta, modo e connection string em Secret).
  - [`Database.GetPostgresConfig`](methods/database.md#databasegetpostgresconfig): Lê os parâmetros ajustáveis do servidor Postgres (memória, conexões, autovacuum e timeouts).
  - [`Database.GetProjectPgbouncerConfig`](methods/database.md#databasegetprojectpgbouncerconfig): Consulta a configuração legada de PgBouncer do projeto.
  - [`Database.GetReadonlyModeStatus`](methods/database.md#databasegetreadonlymodestatus): Verifica se o banco está em modo somente leitura e se há override temporário ativo.
  - [`Database.GetRestorePoint`](methods/database.md#databasegetrestorepoint): Consulta o estado de um ponto de restauração nomeado do banco.
  - [`Database.GetSSLEnforcementConfig`](methods/database.md#databasegetsslenforcementconfig): Consulta se o banco exige conexões criptografadas via SSL.
  - [`Database.GetSnippet`](methods/database.md#databasegetsnippet): Busca o conteúdo SQL e metadados de um trecho salvo pelo usuário autenticado.
  - [`Database.InviteExternalJITAccess`](methods/database.md#databaseinviteexternaljitaccess): Convida um usuário externo (por e-mail) para receber acesso temporário JIT ao banco com papéis e CIDRs definidos.
  - [`Database.ListBackups`](methods/database.md#databaselistbackups): Lista as cópias de segurança físicas disponíveis e informa se PITR está habilitado e qual a janela de recuperação.
  - [`Database.ListJITAccess`](methods/database.md#databaselistjitaccess): Lista todos os usuários e convites com mapeamento de acesso JIT no projeto.
  - [`Database.ListMigrationHistory`](methods/database.md#databaselistmigrationhistory): Lista todas as versões de migração já registradas na tabela de histórico do banco.
  - [`Database.ListSnippets`](methods/database.md#databaselistsnippets): Lista os trechos SQL salvos pelo usuário autenticado com paginação por cursor.
  - [`Database.PatchMigration`](methods/database.md#databasepatchmigration): Atualiza nome ou script de rollback de uma entrada já existente no histórico de migrações.
  - [`Database.PatchPostgresConfig`](methods/database.md#databasepatchpostgresconfig): Atualiza parcialmente parâmetros do servidor Postgres (como work_mem, statement_timeout ou max_connections).
  - [`Database.Query`](methods/database.md#databasequery): Executa SQL arbitrário no banco do projeto (com redação automática do comando e parâmetros em logs e erros), sem repetição automática.
  - [`Database.QueryReadOnly`](methods/database.md#databasequeryreadonly): Executa uma consulta SQL como usuário de leitura restrita, protegendo o comando e parâmetros contra vazamento em logs e erros.
  - [`Database.RemoveReadReplica`](methods/database.md#databaseremovereadreplica): Desativa e exclui uma réplica de leitura existente do projeto.
  - [`Database.RestoreBackup`](methods/database.md#databaserestorebackup): Restaura uma cópia de segurança física sobrescrevendo o estado atual do banco de dados, sem repetição automática.
  - [`Database.RestorePITR`](methods/database.md#databaserestorepitr): Inicia recuperação pontual no tempo para um timestamp Unix exato, substituindo o estado atual do banco em chamada única.
  - [`Database.RollbackMigrations`](methods/database.md#databaserollbackmigrations): Reverte migrações a partir da versão informada em gte e remove suas entradas da tabela de histórico.
  - [`Database.SetupReadReplica`](methods/database.md#databasesetupreadreplica): Provisiona uma nova réplica de leitura na região escolhida.
  - [`Database.Undo`](methods/database.md#databaseundo): Inicia a reversão do banco de dados para um restore point nomeado anteriormente.
  - [`Database.UpdateBackupSchedule`](methods/database.md#databaseupdatebackupschedule): Altera o horário diário UTC em que os backups automáticos são executados.
  - [`Database.UpdateDatabasePassword`](methods/database.md#databaseupdatedatabasepassword): Altera a senha principal do banco Postgres do projeto (recebida em Secret).
  - [`Database.UpdateJITAccess`](methods/database.md#databaseupdatejitaccess): Atualiza os papéis e restrições de rede de um mapeamento JIT de usuário.
  - [`Database.UpdateJITAccessConfig`](methods/database.md#databaseupdatejitaccessconfig): Ativa ou desativa o recurso de acesso temporário JIT no projeto.
  - [`Database.UpdatePoolerConfig`](methods/database.md#databaseupdatepoolerconfig): Altera o tamanho de pool ou modo (transaction/session) do gerenciador de conexões Supavisor.
  - [`Database.UpdatePostgresConfig`](methods/database.md#databaseupdatepostgresconfig): Substitui via PUT parâmetros de configuração do servidor Postgres.
  - [`Database.UpdateSSLEnforcementConfig`](methods/database.md#databaseupdatesslenforcementconfig): Ativa ou desativa a obrigatoriedade de SSL nas conexões ao banco de dados.
  - [`Database.UpsertMigration`](methods/database.md#databaseupsertmigration): Registra ou atualiza uma entrada na tabela de histórico de migrações sem executar o SQL.
- [Domains](methods/domains.md)
  - [`Domains.ActivateCustomHostname`](methods/domains.md#domainsactivatecustomhostname): Ativa o domínio personalizado configurado depois que a verificação DNS é concluída.
  - [`Domains.ActivateVanitySubdomainConfig`](methods/domains.md#domainsactivatevanitysubdomainconfig): Ativa um subdomínio personalizado (<nome>.supabase.co) previamente verificado para o projeto.
  - [`Domains.CheckVanitySubdomainAvailability`](methods/domains.md#domainscheckvanitysubdomainavailability): Verifica se um subdomínio personalizado desejado está livre para uso.
  - [`Domains.DeactivateVanitySubdomainConfig`](methods/domains.md#domainsdeactivatevanitysubdomainconfig): Exclui a configuração de subdomínio personalizado do projeto, voltando ao endereço padrão.
  - [`Domains.DeleteHostnameConfig`](methods/domains.md#domainsdeletehostnameconfig): Remove a configuração de domínio personalizado do projeto (e opcionalmente cancela o add-on).
  - [`Domains.GetHostnameConfig`](methods/domains.md#domainsgethostnameconfig): Consulta o estado atual, status SSL e registros DNS exigidos do domínio personalizado.
  - [`Domains.GetVanitySubdomainConfig`](methods/domains.md#domainsgetvanitysubdomainconfig): Consulta o subdomínio personalizado configurado atualmente no projeto.
  - [`Domains.UpdateHostnameConfig`](methods/domains.md#domainsupdatehostnameconfig): Inicializa ou altera o domínio personalizado desejado para o projeto.
  - [`Domains.VerifyDNSConfig`](methods/domains.md#domainsverifydnsconfig): Solicita nova verificação dos registros DNS configurados para o domínio personalizado.
- [EdgeFunctions](methods/edgefunctions.md)
  - [`EdgeFunctions.BulkUpdateFunctions`](methods/edgefunctions.md#edgefunctionsbulkupdatefunctions): Atualiza em lote metadados de várias Edge Functions do projeto via PUT.
  - [`EdgeFunctions.CreateFunction`](methods/edgefunctions.md#edgefunctionscreatefunction): Cria uma nova Edge Function enviando o código-fonte em JSON.
  - [`EdgeFunctions.CreateFunctionESZIP`](methods/edgefunctions.md#edgefunctionscreatefunctioneszip): Cria uma nova Edge Function enviando um pacote binário ESZIP comprimido com Brotli.
  - [`EdgeFunctions.DeleteAll`](methods/edgefunctions.md#edgefunctionsdeleteall): Exclui todas as Edge Functions do projeto de uma só vez em chamada irreversível.
  - [`EdgeFunctions.DeleteFunction`](methods/edgefunctions.md#edgefunctionsdeletefunction): Apaga permanentemente uma Edge Function pelo seu slug sem repetição automática.
  - [`EdgeFunctions.Deploy`](methods/edgefunctions.md#edgefunctionsdeploy): Implanta uma Edge Function enviando metadados e múltiplos arquivos de código em streaming multipart/form-data.
  - [`EdgeFunctions.DownloadBody`](methods/edgefunctions.md#edgefunctionsdownloadbody): Baixa o código empacotado implantado de uma Edge Function.
  - [`EdgeFunctions.GetFunction`](methods/edgefunctions.md#edgefunctionsgetfunction): Consulta metadados, versão, verify_jwt e status de uma Edge Function pelo slug.
  - [`EdgeFunctions.ListFunctions`](methods/edgefunctions.md#edgefunctionslistfunctions): Lista todas as Edge Functions implantadas no projeto.
  - [`EdgeFunctions.UpdateFunction`](methods/edgefunctions.md#edgefunctionsupdatefunction): Atualiza código-fonte ou configurações de uma Edge Function existente via JSON.
  - [`EdgeFunctions.UpdateFunctionESZIP`](methods/edgefunctions.md#edgefunctionsupdatefunctioneszip): Atualiza uma Edge Function existente enviando um novo bundle binário ESZIP comprimido com Brotli.
- [FunctionsClient](methods/functionsclient.md)
  - [`FunctionsClient.InvokeBytes`](methods/functionsclient.md#functionsclientinvokebytes): Invoca uma Edge Function em /functions/v1/{slug} e devolve o corpo bruto da resposta em bytes sem retry automático.
  - [`FunctionsClient.InvokeJSON`](methods/functionsclient.md#functionsclientinvokejson): Invoca uma Edge Function em /functions/v1/{slug} e decodifica a resposta JSON diretamente em out sem retry automático.
  - [`FunctionsClient.InvokeStream`](methods/functionsclient.md#functionsclientinvokestream): Invoca uma Edge Function e devolve a resposta como io.ReadCloser protegido por timeout de inatividade e limite de bytes.
  - [`FunctionsClient.InvokeText`](methods/functionsclient.md#functionsclientinvoketext): Invoca uma Edge Function em /functions/v1/{slug} e retorna o corpo da resposta como string sem retry automático.
- [OAuth](methods/oauth.md)
  - [`OAuth.Authorize`](methods/oauth.md#oauthauthorize): Inicia o fluxo de autorização OAuth 2.0 da Management API para conceder acesso à conta do usuário.
  - [`OAuth.AuthorizeProjectClaim`](methods/oauth.md#oauthauthorizeprojectclaim): Inicia autorização OAuth 2.0 combinada com a transferência de um projeto para uma organização.
  - [`OAuth.ExchangeProjectToken`](methods/oauth.md#oauthexchangeprojecttoken): Troca um token de workload (OIDC/federado) por um JWT de curta duração com escopo do projeto.
  - [`OAuth.ExchangeToken`](methods/oauth.md#oauthexchangetoken): Troca um código de autorização OAuth 2.0 ou refresh token por novos tokens da Management API.
  - [`OAuth.RevokeToken`](methods/oauth.md#oauthrevoketoken): Revoga a autorização do aplicativo OAuth e invalida seus tokens associados.
- [Organizations](methods/organizations.md)
  - [`Organizations.ClaimProjectByOrganization`](methods/organizations.md#organizationsclaimprojectbyorganization): Conclui a transferência de um projeto para a organização informada usando o código de reivindicação.
  - [`Organizations.CreateOrganization`](methods/organizations.md#organizationscreateorganization): Cria uma nova organização na conta Supabase.
  - [`Organizations.GetOrganization`](methods/organizations.md#organizationsgetorganization): Consulta nome, plano de assinatura e dados principais de uma organização pelo slug.
  - [`Organizations.GetOrganizationEntitlements`](methods/organizations.md#organizationsgetorganizationentitlements): Lista os direitos e limites liberados pelo plano da organização.
  - [`Organizations.GetOrganizationProjectClaim`](methods/organizations.md#organizationsgetorganizationprojectclaim): Inspeciona a prévia (avisos, erros e impacto de plano) antes de reivindicar um projeto para a organização.
  - [`Organizations.ListOrganizationMembers`](methods/organizations.md#organizationslistorganizationmembers): Lista os membros da organização, seus papéis e se possuem MFA ativado.
  - [`Organizations.ListOrganizations`](methods/organizations.md#organizationslistorganizations): Lista todas as organizações acessíveis pela conta autenticada.
- [PostgREST](methods/postgrest.md)
  - [`PostgREST.GetPostgrestServiceConfig`](methods/postgrest.md#postgrestgetpostgrestserviceconfig): Consulta a configuração do PostgREST do projeto (schemas expostos, max_rows, pool e segredo JWT em Secret).
  - [`PostgREST.UpdatePostgrestServiceConfig`](methods/postgrest.md#postgrestupdatepostgrestserviceconfig): Atualiza schemas expostos, search_path, pool ou limite máximo de linhas do PostgREST.
- [Profile](methods/profile.md)
  - [`Profile.GetProfile`](methods/profile.md#profilegetprofile): Retorna o perfil (ID, nome e e-mail) do usuário autenticado na Management API.
- [Projects](methods/projects.md)
  - [`Projects.CancelProjectRestoration`](methods/projects.md#projectscancelprojectrestoration): Cancela uma restauração de projeto que ainda está em andamento.
  - [`Projects.CreateProject`](methods/projects.md#projectscreateproject): Provisiona um novo projeto Supabase (banco Postgres, região, organização e senha em Secret).
  - [`Projects.CreateProjectClaimToken`](methods/projects.md#projectscreateprojectclaimtoken): Gera um código de transferência para mover o projeto para outra organização.
  - [`Projects.DeleteNetworkBans`](methods/projects.md#projectsdeletenetworkbans): Remove endereços IPv4 da lista de banimentos automáticos de rede do projeto.
  - [`Projects.DeleteProject`](methods/projects.md#projectsdeleteproject): Exclui permanentemente um projeto Supabase e todos os seus dados em ação irreversível.
  - [`Projects.DeleteProjectClaimToken`](methods/projects.md#projectsdeleteprojectclaimtoken): Revoga o token de reivindicação ativo do projeto.
  - [`Projects.GetAvailableRegions`](methods/projects.md#projectsgetavailableregions): Lista as regiões disponíveis e recomendações para criar um novo projeto na organização.
  - [`Projects.GetDatabaseDisk`](methods/projects.md#projectsgetdatabasedisk): Consulta tipo, tamanho em GB, IOPS e throughput do disco do banco de dados.
  - [`Projects.GetDiskUtilization`](methods/projects.md#projectsgetdiskutilization): Obtém métricas em bytes de espaço total, usado e livre no disco do banco.
  - [`Projects.GetNetworkRestrictions`](methods/projects.md#projectsgetnetworkrestrictions): Consulta a lista de CIDRs IPv4/IPv6 autorizados e eventuais mudanças pendentes de revisão.
  - [`Projects.GetPostgresUpgradeEligibility`](methods/projects.md#projectsgetpostgresupgradeeligibility): Verifica se o projeto está elegível para atualização de versão major do Postgres e quais versões estão disponíveis.
  - [`Projects.GetPostgresUpgradeStatus`](methods/projects.md#projectsgetpostgresupgradestatus): Consulta o progresso e a situação mais recente de uma atualização de versão do Postgres.
  - [`Projects.GetProject`](methods/projects.md#projectsgetproject): Busca os metadados completos, status, região e informações de banco de um projeto específico.
  - [`Projects.GetProjectClaimToken`](methods/projects.md#projectsgetprojectclaimtoken): Consulta detalhes do token de reivindicação atualmente ativo no projeto.
  - [`Projects.GetProjectDiskAutoscaleConfig`](methods/projects.md#projectsgetprojectdiskautoscaleconfig): Consulta as regras de crescimento automático de disco (percentual, incremento mínimo e limite máximo em GB).
  - [`Projects.GetProjectsByOrganization`](methods/projects.md#projectsgetprojectsbyorganization): Lista os projetos pertencentes a uma organização com busca, ordenação, status e paginação.
  - [`Projects.GetServicesHealth`](methods/projects.md#projectsgetserviceshealth): Verifica a saúde dos serviços do projeto (db, auth, rest, realtime, storage, pooler).
  - [`Projects.ListAvailableRestoreVersions`](methods/projects.md#projectslistavailablerestoreversions): Lista as versões de Postgres disponíveis ao restaurar um projeto pausado.
  - [`Projects.ListNetworkBans`](methods/projects.md#projectslistnetworkbans): Lista os endereços IPv4 atualmente banidos pelo fail2ban do projeto.
  - [`Projects.ListNetworkBansEnriched`](methods/projects.md#projectslistnetworkbansenriched): Lista endereços IPv4 banidos junto com a identificação de qual banco ou réplica foi afetado.
  - [`Projects.ListProjects`](methods/projects.md#projectslistprojects): Lista todos os projetos Supabase acessíveis pela conta autenticada.
  - [`Projects.ModifyDatabaseDisk`](methods/projects.md#projectsmodifydatabasedisk): Altera tipo, tamanho em GB, IOPS ou throughput do disco do banco (pode impactar cobrança).
  - [`Projects.PatchNetworkRestrictions`](methods/projects.md#projectspatchnetworkrestrictions): Adiciona ou remove CIDRs específicos das restrições de rede sem substituir a lista inteira.
  - [`Projects.PauseProject`](methods/projects.md#projectspauseproject): Pausa o projeto desligando banco e APIs até nova restauração. Operação disruptiva sem retry automático.
  - [`Projects.RestartProject`](methods/projects.md#projectsrestartproject): Reinicia os serviços do projeto (causa breve indisponibilidade nas conexões ativas).
  - [`Projects.RestoreProject`](methods/projects.md#projectsrestoreproject): Reativa um projeto previamente pausado trazendo banco e serviços de volta ao ar.
  - [`Projects.ReviewNetworkRestrictions`](methods/projects.md#projectsreviewnetworkrestrictions): Aprova ("apply") ou rejeita ("reject") uma alteração pendente de restrições de rede.
  - [`Projects.UpdateNetworkRestrictions`](methods/projects.md#projectsupdatenetworkrestrictions): Substitui a lista completa de CIDRs permitidos para acesso ao banco do projeto.
  - [`Projects.UpdateProject`](methods/projects.md#projectsupdateproject): Renomeia um projeto existente na conta Supabase.
  - [`Projects.UpgradePostgresVersion`](methods/projects.md#projectsupgradepostgresversion): Inicia a atualização da versão do Postgres do projeto (causa indisponibilidade durante a migração).
- [QueuesClient](methods/queuesclient.md)
  - [`QueuesClient.Archive`](methods/queuesclient.md#queuesclientarchive): Move uma mensagem processada da fila ativa para a tabela de arquivo permanente via POST /rest/v1/rpc/archive.
  - [`QueuesClient.Delete`](methods/queuesclient.md#queuesclientdelete): Exclui definitivamente uma mensagem da fila via POST /rest/v1/rpc/delete sem guardá-la em arquivo.
  - [`QueuesClient.Pop`](methods/queuesclient.md#queuesclientpop): Lê e remove imediatamente a próxima mensagem em JSON bruto da fila via POST /rest/v1/rpc/pop (semântica at-most-once).
  - [`QueuesClient.Read`](methods/queuesclient.md#queuesclientread): Lê até qty mensagens em JSON bruto via POST /rest/v1/rpc/read ocultando-as por vtSeconds segundos.
  - [`QueuesClient.Send`](methods/queuesclient.md#queuesclientsend): Enfileira uma única mensagem JSON na fila via POST /rest/v1/rpc/send sem repetição automática.
  - [`QueuesClient.SendBatch`](methods/queuesclient.md#queuesclientsendbatch): Enfileira várias mensagens JSON em uma única chamada via POST /rest/v1/rpc/send_batch sem retry automático.
- [RealtimeConfig](methods/realtimeconfig.md)
  - [`RealtimeConfig.GetRealtimeConfig`](methods/realtimeconfig.md#realtimeconfiggetrealtimeconfig): Consulta limites de conexões simultâneas, eventos por segundo, tamanho de payload e canais privados do serviço de tempo real.
  - [`RealtimeConfig.ShutdownRealtime`](methods/realtimeconfig.md#realtimeconfigshutdownrealtime): Encerra imediatamente todas as conexões WebSocket ativas do serviço de tempo real no projeto.
  - [`RealtimeConfig.UpdateRealtimeConfig`](methods/realtimeconfig.md#realtimeconfigupdaterealtimeconfig): Atualiza limites de concorrência, taxa de eventos, payload e política de canais privados do serviço de tempo real.
- [Secrets](methods/secrets.md)
  - [`Secrets.BulkCreateSecrets`](methods/secrets.md#secretsbulkcreatesecrets): Cria ou sobrescreve em lote variáveis secretas usadas pelas Edge Functions do projeto (valores protegidos em Secret).
  - [`Secrets.BulkDeleteSecrets`](methods/secrets.md#secretsbulkdeletesecrets): Apaga permanentemente os segredos de Edge Functions cujos nomes são informados, sem retry.
  - [`Secrets.CreateProjectAPIKey`](methods/secrets.md#secretscreateprojectapikey): Cria uma nova chave de API do projeto (publishable ou secret) com valor retornado protegido em Secret.
  - [`Secrets.DeleteProjectAPIKey`](methods/secrets.md#secretsdeleteprojectapikey): Exclui permanentemente uma chave de API do projeto (com opção de registrar comprometimento), sem retry.
  - [`Secrets.GetPgsodiumConfig`](methods/secrets.md#secretsgetpgsodiumconfig): Consulta o estado da chave raiz do pgsodium configurada no projeto (protegida em Secret).
  - [`Secrets.GetProjectAPIKey`](methods/secrets.md#secretsgetprojectapikey): Consulta metadados (e opcionalmente o valor em Secret se reveal=true) de uma chave de API do projeto.
  - [`Secrets.GetProjectAPIKeys`](methods/secrets.md#secretsgetprojectapikeys): Lista todas as chaves de API do projeto (publishable, secret e legadas).
  - [`Secrets.GetProjectLegacyAPIKeys`](methods/secrets.md#secretsgetprojectlegacyapikeys): Verifica se as chaves legadas baseadas em JWT (anon e service_role) ainda estão habilitadas (trate HTTP 404).
  - [`Secrets.ListSecrets`](methods/secrets.md#secretslistsecrets): Lista os nomes e hashes dos segredos cadastrados para as Edge Functions do projeto.
  - [`Secrets.UpdatePgsodiumRootKey`](methods/secrets.md#secretsupdatepgsodiumrootkey): Substitui a chave raiz do pgsodium. Atenção: trocar a chave pode tornar inacessíveis todos os dados já cifrados anteriormente; nunca repete sozinha.
  - [`Secrets.UpdateProjectAPIKey`](methods/secrets.md#secretsupdateprojectapikey): Atualiza nome, descrição ou template JWT de uma chave de API do projeto.
  - [`Secrets.UpdateProjectLegacyAPIKeys`](methods/secrets.md#secretsupdateprojectlegacyapikeys): Desativa ou reativa as chaves legadas anon e service_role baseadas em JWT (trate HTTP 404).
- [StorageConfig](methods/storageconfig.md)
  - [`StorageConfig.GetStorageConfig`](methods/storageconfig.md#storageconfiggetstorageconfig): Consulta o limite de tamanho de arquivo, recursos (S3, transformação de imagem, Iceberg, Vector Buckets) e capacidades do Storage.
  - [`StorageConfig.ListBuckets`](methods/storageconfig.md#storageconfiglistbuckets): Lista todos os repositórios de arquivos do Supabase Storage configurados no projeto.
  - [`StorageConfig.UpdateStorageConfig`](methods/storageconfig.md#storageconfigupdatestorageconfig): Atualiza o limite de tamanho de upload (FileSizeLimit) e flags de recursos do Supabase Storage.
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyHeader`](#apikeyheader): Cria um autenticador que envia uma chave em um cabeçalho HTTP específico.
  - [`APIKeyQuery`](#apikeyquery): Cria um autenticador que anexa uma chave na query string da URL.
  - [`BasicAuth`](#basicauth): Cria um autenticador HTTP Basic usando usuário e senha protegida em Secret.
  - [`BearerAuth`](#bearerauth): Cria um autenticador Bearer com token encapsulado em Secret.
  - [`ClientCredentials`](#clientcredentials): Cria um TokenSource OAuth 2.0 (client_credentials) com cache e renovação concorrente single-flight.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Retorna a política padrão de novas tentativas do SDK (até 3 tentativas com backoff de 200ms a 5s).
  - [`NewFunctionsClient`](#newfunctionsclient): Constrói um *FunctionsClient para invocar Edge Functions do projeto (exige WithProjectURL/WithBaseURL e WithAPIKey).
  - [`NewFunctionsClientFromEnv`](#newfunctionsclientfromenv): Constrói *FunctionsClient a partir de SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN e SUPABASE_TIMEOUT.
  - [`NewManagementClient`](#newmanagementclient): Constrói um *ManagementClient para https://api.supabase.com/v1 autenticado por PAT ou OAuth 2.0.
  - [`NewManagementClientFromEnv`](#newmanagementclientfromenv): Constrói *ManagementClient usando SUPABASE_ACCESS_TOKEN, SUPABASE_MANAGEMENT_BASE_URL e SUPABASE_TIMEOUT.
  - [`NewQueuesClient`](#newqueuesclient): Constrói um *QueuesClient para operar filas pgmq_public via PostgREST (exige URL do projeto e WithAPIKey).
  - [`NewQueuesClientFromEnv`](#newqueuesclientfromenv): Constrói *QueuesClient a partir de SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN e SUPABASE_TIMEOUT.
  - [`NewSecret`](#newsecret): Encapsula tokens, senhas de banco e chaves API em Secret para impedir vazamento em logs e erros.
  - [`NoRetry`](#noretry): Retorna uma política que executa apenas 1 tentativa por chamada, desativando repetições.
  - [`Null`](#null): Cria um Nullable[T] explicitamente definido como JSON null.
  - [`PopQueueMessage`](#popqueuemessage): Lê e apaga imediatamente a próxima mensagem tipada da fila via POST /rest/v1/rpc/pop (entrega no máximo uma vez).
  - [`ReadQueueMessages`](#readqueuemessages): Lê até qty mensagens tipadas de uma fila ocultando-as de outros consumidores por vtSeconds segundos (entrega ao menos uma vez).
  - [`SendQueueBatch`](#sendqueuebatch): Enfileira em lote um slice de mensagens tipadas via POST /rest/v1/rpc/send_batch sem repetição automática.
  - [`SendQueueMessage`](#sendqueuemessage): Enfileira uma mensagem tipada em uma fila via POST /rest/v1/rpc/send sem repetição automática.
  - [`Some`](#some): Cria um Nullable[T] contendo um valor concreto v.
  - [`TokenAuth`](#tokenauth): Cria um autenticador Bearer apoiado em um TokenSource com renovação automática e invalidação em HTTP 401.
  - [`WithAPIKey`](#withapikey): Configura a chave API do projeto (sb_secret_, sb_publishable_ ou legada) enviada exclusivamente no cabeçalho apikey.
  - [`WithAccessToken`](#withaccesstoken): Autentica o ManagementClient com Personal Access Token (sbp_...) ou access token OAuth 2.0.
  - [`WithAuth`](#withauth): Define um Authenticator customizado para o ManagementClient.
  - [`WithBaseURL`](#withbaseurl): Substitui a URL base da API (aceita HTTPS ou HTTP apenas em loopback para testes).
  - [`WithHTTPClient`](#withhttpclient): Fornece um *http.Client base (copiado sem mutação) para customizar Transport, TLS ou proxy.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão em todas as requisições do cliente.
  - [`WithLogger`](#withlogger): Registra um *slog.Logger para logs Debug sem expor cabeçalhos, corpos, SQL ou query strings.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo em bytes lido de cada resposta HTTP antes de retornar ErrResponseTooLarge.
  - [`WithProjectURL`](#withprojecturl): Configura a URL base do projeto Supabase (Cloud, self-hosted HTTPS ou http://127.0.0.1:54321 local).
  - [`WithRetry`](#withretry): Configura a política de novas tentativas para falhas temporárias em operações de leitura.
  - [`WithTimeout`](#withtimeout): Define o tempo limite por tentativa HTTP (ou inatividade em streaming).
  - [`WithUserAgent`](#withuseragent): Sobrescreve o cabeçalho User-Agent padrão ("supabase-sdk-go/<Version>").
  - [`WithUserToken`](#withusertoken): Define o JWT do usuário Supabase Auth enviado em Authorization: Bearer para avaliação de Row Level Security (RLS).
- [Erros exportados](#erros-exportados)

## Funções auxiliares

### APIKeyHeader

Cria um autenticador que envia uma chave em um cabeçalho HTTP específico.

**Quando usar:** Use com WithAuth quando um gateway intermediário exigir chave em cabeçalho customizado.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP. |
| `key` | `Secret` | Sim | Valor da chave encapsulado em Secret. |

**Retorno:** `Authenticator`. Retorna o Authenticator configurado para cabeçalho.

**Exemplo:**

```go
auth := supabase.APIKeyHeader("X-Proxy-Key", supabase.NewSecret("chave-exemplo"))
_ = auth
```

### APIKeyQuery

Cria um autenticador que anexa uma chave na query string da URL.

**Quando usar:** Use apenas quando um proxy exigir autenticação por parâmetro de URL.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do parâmetro de query. |
| `key` | `Secret` | Sim | Valor da chave encapsulado em Secret. |

**Retorno:** `Authenticator`. Entrega o Authenticator configurado para query string.

**Exemplo:**

```go
auth := supabase.APIKeyQuery("api_key", supabase.NewSecret("chave-exemplo"))
_ = auth
```

### BasicAuth

Cria um autenticador HTTP Basic usando usuário e senha protegida em Secret.

**Quando usar:** Use ao atravessar proxies ou endpoints internos que exijam HTTP Basic.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `user` | `string` | Sim | Nome de usuário HTTP Basic. |
| `pass` | `Secret` | Sim | Senha encapsulada em Secret. |

**Retorno:** `Authenticator`. Fornece o Authenticator HTTP Basic.

**Exemplo:**

```go
auth := supabase.BasicAuth("usuario", supabase.NewSecret("senha-exemplo"))
_ = auth
```

### BearerAuth

Cria um autenticador Bearer com token encapsulado em Secret.

**Quando usar:** Use com WithAuth para autenticar ManagementClient com um token Bearer já obtido.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token Bearer protegido em Secret. |

**Retorno:** `Authenticator`. Produz o Authenticator Bearer.

**Exemplo:**

```go
auth := supabase.BearerAuth(supabase.NewSecret("sbp_exemplo_001"))
_ = auth
```

### ClientCredentials

Cria um TokenSource OAuth 2.0 (client_credentials) com cache e renovação concorrente single-flight.

**Quando usar:** Use com TokenAuth em fluxos OAuth automatizados sem interação humana.

```go
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `cfg.TokenURL` | `string` | Não | URL do endpoint de emissão de tokens OAuth 2.0. |
| `cfg.ClientID` | `string` | Não | Identificador público do aplicativo OAuth. |
| `cfg.ClientSecret` | `Secret` | Não | Segredo do aplicativo OAuth encapsulado em Secret. |
| `cfg.Scopes` | `[]string` | Não | Escopos OAuth opcionais solicitados na emissão do token. |
| `cfg.AuthInBody` | `bool` | Não | Quando true, envia client_id e client_secret no corpo do formulário em vez de Basic Auth. |
| `cfg.HTTPClient` | `*http.Client` | Não | Cliente HTTP opcional copiado sem mutação para emitir tokens. |
| `cfg.Timeout` | `time.Duration` | Não | Prazo máximo por chamada ao endpoint de token (padrão 30 segundos). |
| `cfg.ExpirySkew` | `time.Duration` | Não | Antecedência de renovação antes do vencimento do token (padrão 30 segundos). |
| `cfg.MaxResponseBytes` | `int64` | Não | Tamanho máximo aceito da resposta de token (padrão 1 MiB). |
| `cfg.Now` | `func() time.Time` | Não | Função de relógio opcional para testes (padrão time.Now). |

**Retorno:** `(TokenSource, error)`. Retorna TokenSource pronto para TokenAuth ou erro de configuração.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
src, err := supabase.ClientCredentials(supabase.ClientCredentialsConfig{
	TokenURL:     "https://api.supabase.com/v1/oauth/token",
	ClientID:     "client_exemplo",
	ClientSecret: supabase.NewSecret("segredo_exemplo"),
})
if err != nil {
	return err
}
_ = supabase.TokenAuth(src)
```

### DefaultRetryPolicy

Retorna a política padrão de novas tentativas do SDK (até 3 tentativas com backoff de 200ms a 5s).

**Quando usar:** Use como base para ajustar um campo específico antes de passar em WithRetry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. RetryPolicy padrão do SDK.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total de tentativas incluindo a inicial (1 desativa repetições). |
| `MinDelay` | `time.Duration` | Espera inicial do backoff exponencial. |
| `MaxDelay` | `time.Duration` | Limite máximo de espera entre tentativas ou Retry-After. |

**Exemplo:**

```go
p := supabase.DefaultRetryPolicy()
p.MaxAttempts = 4
fmt.Println(p.MaxAttempts)
```

### NewFunctionsClient

Constrói um *FunctionsClient para invocar Edge Functions do projeto (exige WithProjectURL/WithBaseURL e WithAPIKey).

**Quando usar:** Use para chamar Edge Functions em produção (Cloud ou self-hosted) sem usar tokens da Management API.

```go
func NewFunctionsClient(opts ...ProjectOption) (*FunctionsClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...ProjectOption` | Não | Opções de projeto (WithProjectURL, WithAPIKey, WithUserToken e opções comuns). |

**Retorno:** `(*FunctionsClient, error)`. Retorna *FunctionsClient pronto para uso concorrente ou erro de validação.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
fn, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_publishable_exemplo")),
)
if err != nil {
	return err
}
_ = fn
```

### NewFunctionsClientFromEnv

Constrói *FunctionsClient a partir de SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN e SUPABASE_TIMEOUT.

**Quando usar:** Use em serviços configurados via variáveis de ambiente para invocar Edge Functions.

```go
func NewFunctionsClientFromEnv(opts ...ProjectOption) (*FunctionsClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...ProjectOption` | Não | Opções explícitas que sobrescrevem as variáveis de ambiente. |

**Retorno:** `(*FunctionsClient, error)`. Retorna *FunctionsClient ou ErrMissingCredentials.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
fn, err := supabase.NewFunctionsClientFromEnv(supabase.WithTimeout(15 * time.Second))
if err != nil {
	return err
}
_ = fn
```

### NewManagementClient

Constrói um *ManagementClient para https://api.supabase.com/v1 autenticado por PAT ou OAuth 2.0.

**Quando usar:** Use para automatizar projetos, banco de dados, branches, segredos e deploys no Supabase Cloud.

```go
func NewManagementClient(opts ...ManagementOption) (*ManagementClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...ManagementOption` | Não | Opções da Management API (WithAccessToken, WithAuth e opções comuns). |

**Retorno:** `(*ManagementClient, error)`. Retorna *ManagementClient pronto para uso concorrente ou erro de configuração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Profile` | `*ProfileService` | Consulta ao perfil do usuário autenticado. |
| `Organizations` | `*OrganizationsService` | Gestão de organizações, membros, entitlements e reivindicação de projetos. |
| `Projects` | `*ProjectsService` | Ciclo de vida de projetos, disco, upgrades de Postgres, rede e saúde. |
| `Database` | `*DatabaseService` | SQL, migrações, backups, Postgres/Supavisor, acesso JIT, réplicas, SSL e snippets. |
| `Secrets` | `*SecretsService` | Segredos de Edge Functions, chaves de API do projeto e chave raiz pgsodium. |
| `Functions` | `*EdgeFunctionsService` | Gestão, criação e deploy de Edge Functions na Management API. |
| `Branches` | `*BranchesService` | Preview Branches de banco de dados e acompanhamento de action runs. |
| `Auth` | `*AuthConfigService` | Configuração do Supabase Auth, signing keys JWT, SSO SAML e Third-Party Auth. |
| `Analytics` | `*AnalyticsService` | Logs unificados, estatísticas de funções, uso da API e métricas Prometheus. |
| `Domains` | `*DomainsService` | Domínios personalizados e subdomínios vanity. |
| `OAuth` | `*OAuthService` | Autorização OAuth 2.0, troca e revogação de tokens. |
| `PostgREST` | `*PostgRESTService` | Configuração de schemas expostos e limites do PostgREST. |
| `Storage` | `*StorageConfigService` | Listagem de buckets e parâmetros do Supabase Storage. |
| `Realtime` | `*RealtimeConfigService` | Limites de concorrência e shutdown do Supabase Realtime. |
| `Billing` | `*BillingService` | Add-ons faturáveis e porte de instância de computação. |
| `Advisors` | `*AdvisorsService` | Recomendações de desempenho e segurança do projeto. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
)
if err != nil {
	return err
}
_ = mgmt
```

### NewManagementClientFromEnv

Constrói *ManagementClient usando SUPABASE_ACCESS_TOKEN, SUPABASE_MANAGEMENT_BASE_URL e SUPABASE_TIMEOUT.

**Quando usar:** Use em pipelines CI/CD e ferramentas internas configuradas por variáveis de ambiente.

```go
func NewManagementClientFromEnv(opts ...ManagementOption) (*ManagementClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...ManagementOption` | Não | Opções explícitas que prevalecem sobre o ambiente. |

**Retorno:** `(*ManagementClient, error)`. Retorna *ManagementClient ou ErrMissingCredentials.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Profile` | `*ProfileService` | Consulta ao perfil do usuário autenticado. |
| `Organizations` | `*OrganizationsService` | Gestão de organizações, membros, entitlements e reivindicação de projetos. |
| `Projects` | `*ProjectsService` | Ciclo de vida de projetos, disco, upgrades de Postgres, rede e saúde. |
| `Database` | `*DatabaseService` | SQL, migrações, backups, Postgres/Supavisor, acesso JIT, réplicas, SSL e snippets. |
| `Secrets` | `*SecretsService` | Segredos de Edge Functions, chaves de API do projeto e chave raiz pgsodium. |
| `Functions` | `*EdgeFunctionsService` | Gestão, criação e deploy de Edge Functions na Management API. |
| `Branches` | `*BranchesService` | Preview Branches de banco de dados e acompanhamento de action runs. |
| `Auth` | `*AuthConfigService` | Configuração do Supabase Auth, signing keys JWT, SSO SAML e Third-Party Auth. |
| `Analytics` | `*AnalyticsService` | Logs unificados, estatísticas de funções, uso da API e métricas Prometheus. |
| `Domains` | `*DomainsService` | Domínios personalizados e subdomínios vanity. |
| `OAuth` | `*OAuthService` | Autorização OAuth 2.0, troca e revogação de tokens. |
| `PostgREST` | `*PostgRESTService` | Configuração de schemas expostos e limites do PostgREST. |
| `Storage` | `*StorageConfigService` | Listagem de buckets e parâmetros do Supabase Storage. |
| `Realtime` | `*RealtimeConfigService` | Limites de concorrência e shutdown do Supabase Realtime. |
| `Billing` | `*BillingService` | Add-ons faturáveis e porte de instância de computação. |
| `Advisors` | `*AdvisorsService` | Recomendações de desempenho e segurança do projeto. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClientFromEnv(supabase.WithTimeout(30 * time.Second))
if err != nil {
	return err
}
_ = mgmt
```

### NewQueuesClient

Constrói um *QueuesClient para operar filas pgmq_public via PostgREST (exige URL do projeto e WithAPIKey).

**Quando usar:** Use para publicar e consumir mensagens de filas Supabase Queues no Cloud ou self-hosted.

```go
func NewQueuesClient(opts ...ProjectOption) (*QueuesClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...ProjectOption` | Não | Opções de projeto (WithProjectURL, WithAPIKey, WithUserToken e opções comuns). |

**Retorno:** `(*QueuesClient, error)`. Retorna *QueuesClient pronto para uso concorrente ou erro de validação.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
_ = q
```

### NewQueuesClientFromEnv

Constrói *QueuesClient a partir de SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN e SUPABASE_TIMEOUT.

**Quando usar:** Use em workers de fila configurados por variáveis de ambiente.

```go
func NewQueuesClientFromEnv(opts ...ProjectOption) (*QueuesClient, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...ProjectOption` | Não | Opções explícitas que sobrescrevem o ambiente. |

**Retorno:** `(*QueuesClient, error)`. Retorna *QueuesClient ou ErrMissingCredentials.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClientFromEnv(supabase.WithTimeout(10 * time.Second))
if err != nil {
	return err
}
_ = q
```

### NewSecret

Encapsula tokens, senhas de banco e chaves API em Secret para impedir vazamento em logs e erros.

**Quando usar:** Use sempre que passar credenciais sensíveis para o SDK.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto sensível a proteger. |

**Retorno:** `Secret`. Secret que mascara o conteúdo como "[REDACTED]" ao formatar.

**Exemplo:**

```go
sec := supabase.NewSecret("sbp_exemplo_001")
fmt.Println(sec.String())
```

### NoRetry

Retorna uma política que executa apenas 1 tentativa por chamada, desativando repetições.

**Quando usar:** Use em WithRetry quando quiser falhar imediatamente sem aguardar backoff.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total de tentativas incluindo a inicial (1 desativa repetições). |
| `MinDelay` | `time.Duration` | Espera inicial do backoff exponencial. |
| `MaxDelay` | `time.Duration` | Limite máximo de espera entre tentativas ou Retry-After. |

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithRetry(supabase.NoRetry()),
)
if err != nil {
	return err
}
_ = mgmt
```

### Null

Cria um Nullable[T] explicitamente definido como JSON null.

**Quando usar:** Use em atualizações parciais quando precisar limpar um campo enviando null explicitamente no JSON.

```go
func Null[T any]() Nullable[T]
```

**Retorno:** `Nullable[T]`. Nullable[T] marcado como presente e nulo.

**Exemplo:**

```go
n := supabase.Null[string]()
fmt.Println(n.IsNull())
```

### PopQueueMessage

Lê e apaga imediatamente a próxima mensagem tipada da fila via POST /rest/v1/rpc/pop (entrega no máximo uma vez).

**Quando usar:** Use somente quando a perda de uma mensagem em caso de crash do worker for aceitável; para processamento garantido prefira ReadQueueMessages.

**Rota da API:** `POST /rest/v1/rpc/pop`

```go
func PopQueueMessage[T any](ctx context.Context, q *QueuesClient, queueName string) (*QueueMessage[T], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `q` | `*QueuesClient` | Não | Instância *QueuesClient configurada para o projeto. |
| `queueName` | `string` | Sim | Nome da fila pgmq no Supabase. |

**Retorno:** `(*QueueMessage[T], *Response, error)`. Retorna *QueueMessage[T] decodificada (ou nil se a fila estiver vazia), *Response e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MsgID` | `int64` | Identificador numérico único e crescente da mensagem na fila. |
| `ReadCt` | `int64` | Quantidade de vezes que esta mensagem já foi lida por consumidores. |
| `EnqueuedAt` | `time.Time` | Data e hora em que a mensagem entrou na fila. |
| `VT` | `time.Time` | Instante até o qual a mensagem permanece oculta de outros consumidores (visibility timeout). |
| `Message` | `T` | Payload JSON tipado armazenado na fila. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
type Job struct{ ID string }
msg, _, err := supabase.PopQueueMessage[Job](ctx, q, "emails")
if err != nil {
	return err
}
fmt.Println(msg != nil)
```

### ReadQueueMessages

Lê até qty mensagens tipadas de uma fila ocultando-as de outros consumidores por vtSeconds segundos (entrega ao menos uma vez).

**Quando usar:** Use em workers confiáveis e depois chame QueuesClient.Archive ou QueuesClient.Delete ao concluir cada mensagem.

**Rota da API:** `POST /rest/v1/rpc/read`

```go
func ReadQueueMessages[T any](ctx context.Context, q *QueuesClient, queueName string, vtSeconds int, qty int) ([]QueueMessage[T], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `q` | `*QueuesClient` | Não | Instância *QueuesClient do projeto. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `vtSeconds` | `int` | Sim | Tempo de invisibilidade (visibility timeout) em segundos. |
| `qty` | `int` | Sim | Número máximo de mensagens a ler nesta chamada. |

**Retorno:** `([]QueueMessage[T], *Response, error)`. Slice de QueueMessage[T] decodificadas no tipo Go escolhido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MsgID` | `int64` | Identificador numérico único e crescente da mensagem na fila. |
| `ReadCt` | `int64` | Quantidade de vezes que esta mensagem já foi lida por consumidores. |
| `EnqueuedAt` | `time.Time` | Data e hora em que a mensagem entrou na fila. |
| `VT` | `time.Time` | Instante até o qual a mensagem permanece oculta de outros consumidores (visibility timeout). |
| `Message` | `T` | Payload JSON tipado armazenado na fila. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
type Job struct{ ID string }
msgs, _, err := supabase.ReadQueueMessages[Job](ctx, q, "emails", 30, 5)
if err != nil {
	return err
}
fmt.Println(len(msgs))
```

### SendQueueBatch

Enfileira em lote um slice de mensagens tipadas via POST /rest/v1/rpc/send_batch sem repetição automática.

**Quando usar:** Publique dezenas de tarefas em uma fila em uma única requisição HTTP.

**Rota da API:** `POST /rest/v1/rpc/send_batch`

```go
func SendQueueBatch[T any](ctx context.Context, q *QueuesClient, queueName string, messages []T, sleepSeconds int) ([]int64, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `q` | `*QueuesClient` | Não | Instância *QueuesClient do projeto. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `messages` | `[]T` | Sim | Slice de payloads tipados serializados como JSON. |
| `sleepSeconds` | `int` | Sim | Atraso opcional em segundos antes que as mensagens fiquem visíveis (0 torna imediato). |

**Retorno:** `([]int64, *Response, error)`. Slice de IDs numéricos atribuídos às mensagens enfileiradas.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
type Job struct{ ID string }
ids, _, err := supabase.SendQueueBatch(ctx, q, "emails", []Job{{ID: "1"}, {ID: "2"}}, 0)
if err != nil {
	return err
}
fmt.Println(len(ids))
```

### SendQueueMessage

Enfileira uma mensagem tipada em uma fila via POST /rest/v1/rpc/send sem repetição automática.

**Quando usar:** Publique uma tarefa assíncrona com payload Go fortemente tipado.

**Rota da API:** `POST /rest/v1/rpc/send`

```go
func SendQueueMessage[T any](ctx context.Context, q *QueuesClient, queueName string, message T, sleepSeconds int) (int64, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `q` | `*QueuesClient` | Não | Instância *QueuesClient do projeto. |
| `queueName` | `string` | Sim | Nome da fila pgmq. |
| `message` | `T` | Sim | Payload Go serializado como JSON na fila. |
| `sleepSeconds` | `int` | Sim | Atraso inicial em segundos antes da primeira leitura (0 = imediato). |

**Retorno:** `(int64, *Response, error)`. ID numérico (int64) atribuído à mensagem na fila.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
type Job struct{ ID string }
id, _, err := supabase.SendQueueMessage(ctx, q, "emails", Job{ID: "job_001"}, 0)
if err != nil {
	return err
}
fmt.Println(id)
```

### Some

Cria um Nullable[T] contendo um valor concreto v.

**Quando usar:** Use ao preencher campos Nullable[T] que devem ser enviados no JSON com valor definido.

```go
func Some[T any](v T) Nullable[T]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `T` | Sim | Valor concreto a encapsular. |

**Retorno:** `Nullable[T]`. Nullable[T] presente e não nulo.

**Exemplo:**

```go
v := supabase.Some("ativo")
fmt.Println(v.IsSet())
```

### TokenAuth

Cria um autenticador Bearer apoiado em um TokenSource com renovação automática e invalidação em HTTP 401.

**Quando usar:** Use com WithAuth e ClientCredentials no ManagementClient.

```go
func TokenAuth(source TokenSource) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `source` | `TokenSource` | Sim | Fonte de tokens OAuth 2.0. |

**Retorno:** `Authenticator`. Authenticator ligado ao TokenSource.

**Exemplo:**

```go
src, err := supabase.ClientCredentials(supabase.ClientCredentialsConfig{
	TokenURL:     "https://api.supabase.com/v1/oauth/token",
	ClientID:     "client_exemplo",
	ClientSecret: supabase.NewSecret("segredo_exemplo"),
})
if err != nil {
	return err
}
auth := supabase.TokenAuth(src)
_ = auth
```

### WithAPIKey

Configura a chave API do projeto (sb_secret_, sb_publishable_ ou legada) enviada exclusivamente no cabeçalho apikey.

**Quando usar:** Obrigatória em NewQueuesClient e NewFunctionsClient.

```go
func WithAPIKey(key Secret) ProjectOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave API do projeto encapsulada em Secret. |

**Retorno:** `ProjectOption`. ProjectOption que registra a chave apikey.

**Exemplo:**

```go
q, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_secret_exemplo")),
)
if err != nil {
	return err
}
_ = q
```

### WithAccessToken

Autentica o ManagementClient com Personal Access Token (sbp_...) ou access token OAuth 2.0.

**Quando usar:** Use em NewManagementClient; nunca passe chaves de projeto (anon/service_role) aqui.

```go
func WithAccessToken(token Secret) ManagementOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | PAT ou access token OAuth encapsulado em Secret. |

**Retorno:** `ManagementOption`. ManagementOption de autenticação Bearer.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
_ = mgmt
```

### WithAuth

Define um Authenticator customizado para o ManagementClient.

**Quando usar:** Use para integrar TokenAuth (OAuth 2.0) ou outro autenticador próprio.

```go
func WithAuth(auth Authenticator) ManagementOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação de Authenticator. |

**Retorno:** `ManagementOption`. ManagementOption de autenticador customizado.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAuth(supabase.BearerAuth(supabase.NewSecret("sbp_exemplo_001"))))
if err != nil {
	return err
}
_ = mgmt
```

### WithBaseURL

Substitui a URL base da API (aceita HTTPS ou HTTP apenas em loopback para testes).

**Quando usar:** Use para apontar para servidores locais, proxies ou instâncias self-hosted.

```go
func WithBaseURL(rawURL string) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base sem query string ou fragmento. |

**Retorno:** `CommonOption`. CommonOption aplicável a qualquer cliente do SDK.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithBaseURL("https://api.supabase.com"),
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithHTTPClient

Fornece um *http.Client base (copiado sem mutação) para customizar Transport, TLS ou proxy.

**Quando usar:** Use quando precisar de transporte HTTP próprio ou certificados corporativos.

```go
func WithHTTPClient(hc *http.Client) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP cujos Transport e Jar são preservados na cópia. |

**Retorno:** `CommonOption`. CommonOption que substitui o transporte HTTP.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithHTTPClient(&http.Client{Transport: http.DefaultTransport}),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithHeader

Adiciona um cabeçalho HTTP padrão em todas as requisições do cliente.

**Quando usar:** Use para repassar identificadores de rastreamento exigidos pela sua infraestrutura.

```go
func WithHeader(name, value string) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho (proíbe Authorization, apikey, Host e Content-Length). |
| `value` | `string` | Sim | Valor fixo enviado no cabeçalho. |

**Retorno:** `CommonOption`. CommonOption que adiciona o cabeçalho fixo.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithHeader("X-Trace-Source", "infra-cli"),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithLogger

Registra um *slog.Logger para logs Debug sem expor cabeçalhos, corpos, SQL ou query strings.

**Quando usar:** Use para observar latência e status HTTP mantendo consultas SQL e segredos protegidos.

```go
func WithLogger(logger *slog.Logger) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância *slog.Logger. |

**Retorno:** `CommonOption`. CommonOption que habilita logs seguros.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithLogger(slog.Default()),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithMaxResponseBytes

Define o limite máximo em bytes lido de cada resposta HTTP antes de retornar ErrResponseTooLarge.

**Quando usar:** Use para proteger memória ou ampliar o limite ao baixar tipos TypeScript ou logs extensos.

```go
func WithMaxResponseBytes(n int64) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Teto máximo em bytes por resposta. |

**Retorno:** `CommonOption`. CommonOption que ajusta o limite de leitura.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithMaxResponseBytes(8 << 20),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithProjectURL

Configura a URL base do projeto Supabase (Cloud, self-hosted HTTPS ou http://127.0.0.1:54321 local).

**Quando usar:** Obrigatória em NewQueuesClient e NewFunctionsClient quando WithBaseURL não for usado.

```go
func WithProjectURL(rawURL string) ProjectOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base do projeto Supabase. |

**Retorno:** `ProjectOption`. ProjectOption que define o endereço do projeto.

**Exemplo:**

```go
fn, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_publishable_exemplo")),
)
if err != nil {
	return err
}
_ = fn
```

### WithRetry

Configura a política de novas tentativas para falhas temporárias em operações de leitura.

**Quando usar:** Use para ajustar atrasos de backoff ou desligar repetições com NoRetry.

```go
func WithRetry(policy RetryPolicy) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Total de tentativas incluindo a inicial (1 desativa repetições). |
| `policy.MinDelay` | `time.Duration` | Não | Espera inicial do backoff exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Limite máximo de espera entre tentativas ou Retry-After. |

**Retorno:** `CommonOption`. CommonOption que aplica a política de repetição.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithRetry(supabase.DefaultRetryPolicy()),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithTimeout

Define o tempo limite por tentativa HTTP (ou inatividade em streaming).

**Quando usar:** Use para controlar quanto tempo cada chamada pode aguardar o Supabase.

```go
func WithTimeout(d time.Duration) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima permitida por tentativa. |

**Retorno:** `CommonOption`. CommonOption que configura o timeout.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithTimeout(20 * time.Second),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithUserAgent

Sobrescreve o cabeçalho User-Agent padrão ("supabase-sdk-go/<Version>").

**Quando usar:** Use para identificar sua aplicação nos logs de tráfego.

```go
func WithUserAgent(ua string) CommonOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Valor do cabeçalho User-Agent. |

**Retorno:** `CommonOption`. CommonOption que define o User-Agent.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(
	supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")),
	supabase.WithUserAgent("meu-worker/1.0"),
)
if err != nil {
	return err
}
_ = mgmt
```

### WithUserToken

Define o JWT do usuário Supabase Auth enviado em Authorization: Bearer para avaliação de Row Level Security (RLS).

**Quando usar:** Use em NewQueuesClient ou NewFunctionsClient quando a operação precisar rodar no contexto de um usuário autenticado.

```go
func WithUserToken(jwt Secret) ProjectOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `jwt` | `Secret` | Sim | JWT do usuário encapsulado em Secret. |

**Retorno:** `ProjectOption`. ProjectOption que envia o JWT do usuário.

**Exemplo:**

```go
fn, err := supabase.NewFunctionsClient(
	supabase.WithProjectURL("https://proj.example.com"),
	supabase.WithAPIKey(supabase.NewSecret("sb_publishable_exemplo")),
	supabase.WithUserToken(supabase.NewSecret("jwt-usuario-exemplo")),
)
if err != nil {
	return err
}
_ = fn
```

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON. |
| `ErrConflict` | A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo. |
| `ErrForbidden` | A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS. |
| `ErrMissingCredentials` | Nenhuma credencial obrigatória foi encontrada no construtor por ambiente. Defina SUPABASE_ACCESS_TOKEN (ManagementClient) ou SUPABASE_PROJECT_URL + SUPABASE_API_KEY (QueuesClient/FunctionsClient), ou passe as opções correspondentes. |
| `ErrNotFound` | O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador. |
| `ErrRateLimited` | A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir. |
| `ErrResponseTooLarge` | O corpo da resposta HTTP ultrapassou o limite configurado em WithMaxResponseBytes ou DownloadOptions.MaxBytes. Aumente o limite apenas quando esperar respostas maiores. |
| `ErrServer` | O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar. |
| `ErrUnauthorized` | O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado. |
| `ErrWriteResponseUnreadable` | O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade. |

