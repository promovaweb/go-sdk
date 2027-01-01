# Referência de métodos do n8n SDK para Go

SDK da Promovaweb para você integrar o n8n no seu sistema desenvolvido em Go.

## Sumário

- [AIPreferences](methods/aipreferences.md)
  - [`AIPreferences.All`](methods/aipreferences.md#aipreferencesall): Percorre automaticamente todas as páginas de preferências de IA compatíveis com o filtro.
  - [`AIPreferences.Create`](methods/aipreferences.md#aipreferencescreate): Cria uma nova regra de preferência de IA para usuário, projeto ou instância.
  - [`AIPreferences.Delete`](methods/aipreferences.md#aipreferencesdelete): Exclui permanentemente uma preferência de IA pelo UUID. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`AIPreferences.Get`](methods/aipreferences.md#aipreferencesget): Consulta uma preferência de IA específica pelo UUID.
  - [`AIPreferences.List`](methods/aipreferences.md#aipreferenceslist): Lista uma página de preferências de IA filtradas por escopo ou projeto.
  - [`AIPreferences.Update`](methods/aipreferences.md#aipreferencesupdate): Atualiza o conteúdo ou escopo de uma preferência de IA existente pelo UUID.
- [Agents](methods/agents.md)
  - [`Agents.All`](methods/agents.md#agentsall): Percorre automaticamente todas as páginas de agentes de IA do n8n (v3+) compatíveis com o filtro.
  - [`Agents.Archive`](methods/agents.md#agentsarchive): Arquiva um agente de IA (v3+) retirando-o da lista ativa sem excluir seu histórico.
  - [`Agents.Create`](methods/agents.md#agentscreate): Cria um novo agente de IA na instância n8n (v3+).
  - [`Agents.Delete`](methods/agents.md#agentsdelete): Exclui permanentemente um agente de IA (v3+). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Agents.Get`](methods/agents.md#agentsget): Busca a definição completa, hash de configuração e versão ativa de um agente pelo ID (v3+).
  - [`Agents.GetVersion`](methods/agents.md#agentsgetversion): Recupera o snapshot completo (configuração, ferramentas e skills) de uma versão salva do agente (v3+).
  - [`Agents.List`](methods/agents.md#agentslist): Lista uma página de agentes de IA da instância ou de um projeto específico (v3+).
  - [`Agents.ListExecutions`](methods/agents.md#agentslistexecutions): Lista uma página de execuções realizadas por um agente específico, com filtros de sessão e status (v3+).
  - [`Agents.ListVersions`](methods/agents.md#agentslistversions): Lista uma página com o histórico de versões salvas de um agente (v3+).
  - [`Agents.Publish`](methods/agents.md#agentspublish): Publica uma versão do agente tornando-a ativa para execução (v3+). Nunca repete sozinha sem WithIdempotencyKey.
  - [`Agents.Run`](methods/agents.md#agentsrun): Executa um agente de IA enviando uma mensagem de entrada (v3+). Atenção: o agente pode acionar ferramentas com efeitos externos; nunca repete sozinha sem WithIdempotencyKey.
  - [`Agents.StopExecution`](methods/agents.md#agentsstopexecution): Interrompe uma execução de agente em andamento (v3+). Nunca repete sozinha sem WithIdempotencyKey.
  - [`Agents.Unarchive`](methods/agents.md#agentsunarchive): Restaura um agente arquivado de volta para a lista ativa (v3+).
  - [`Agents.Unpublish`](methods/agents.md#agentsunpublish): Despublica um agente retirando-o de execução ativa (v3+).
  - [`Agents.Update`](methods/agents.md#agentsupdate): Substitui a definição de um agente existente (v3+), omitindo automaticamente campos Extra na raiz exigidos pelo schema.
- [Audit](methods/audit.md)
  - [`Audit.Generate`](methods/audit.md#auditgenerate): Executa uma auditoria de segurança na instância n8n e devolve os achados por categoria.
- [CommunityPackages](methods/communitypackages.md)
  - [`CommunityPackages.Install`](methods/communitypackages.md#communitypackagesinstall): Instala um pacote comunitário npm na instância n8n.
  - [`CommunityPackages.List`](methods/communitypackages.md#communitypackageslist): Lista todos os pacotes comunitários npm instalados na instância n8n.
  - [`CommunityPackages.Uninstall`](methods/communitypackages.md#communitypackagesuninstall): Desinstala permanentemente um pacote comunitário npm pelo nome. Ação irreversível que pode quebrar workflows dependentes; nunca repete sozinha sem WithIdempotencyKey.
  - [`CommunityPackages.Update`](methods/communitypackages.md#communitypackagesupdate): Atualiza um pacote comunitário npm já instalado para a versão informada ou a mais recente.
- [Credentials](methods/credentials.md)
  - [`Credentials.All`](methods/credentials.md#credentialsall): Percorre automaticamente todas as páginas de metadados de credenciais da instância (nunca retorna segredos brutos).
  - [`Credentials.Create`](methods/credentials.md#credentialscreate): Cria uma nova credencial na instância n8n enviando os dados sobre HTTPS e redigindo segredos automaticamente em erros.
  - [`Credentials.Delete`](methods/credentials.md#credentialsdelete): Exclui permanentemente uma credencial pelo ID. Ação irreversível que interrompe workflows dependentes; nunca repete sozinha sem WithIdempotencyKey.
  - [`Credentials.Dependencies`](methods/credentials.md#credentialsdependencies): Lista uma página de workflows ou recursos que dependem de uma credencial específica.
  - [`Credentials.Get`](methods/credentials.md#credentialsget): Consulta os metadados de uma credencial pelo ID sem expor seus segredos.
  - [`Credentials.List`](methods/credentials.md#credentialslist): Lista uma página de metadados de credenciais da instância (sem valores secretos).
  - [`Credentials.Schema`](methods/credentials.md#credentialsschema): Retorna o JSON Schema com os campos obrigatórios e opcionais exigidos para um tipo de credencial.
  - [`Credentials.Test`](methods/credentials.md#credentialstest): Executa o teste de conectividade de uma credencial já salva no n8n.
  - [`Credentials.Transfer`](methods/credentials.md#credentialstransfer): Transfere uma credencial para outro projeto (exige licença Enterprise).
  - [`Credentials.Update`](methods/credentials.md#credentialsupdate): Atualiza nome, dados ou escopo de uma credencial existente protegendo valores secretos em erros e logs.
- [DataTables](methods/datatables.md)
  - [`DataTables.All`](methods/datatables.md#datatablesall): Percorre automaticamente todas as páginas de Data Tables compatíveis com o filtro.
  - [`DataTables.ClearRows`](methods/datatables.md#datatablesclearrows): Apaga permanentemente todas as linhas de uma Data Table (trunca a tabela). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`DataTables.Create`](methods/datatables.md#datatablescreate): Cria uma nova Data Table no n8n com suas colunas iniciais ou importada de um CSV.
  - [`DataTables.CreateColumn`](methods/datatables.md#datatablescreatecolumn): Adiciona uma nova coluna com nome e tipo definido a uma Data Table existente.
  - [`DataTables.Delete`](methods/datatables.md#datatablesdelete): Exclui permanentemente uma Data Table e todas as suas linhas. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`DataTables.DeleteColumn`](methods/datatables.md#datatablesdeletecolumn): Remove permanentemente uma coluna e todos os valores gravados nela na Data Table. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`DataTables.DeleteRows`](methods/datatables.md#datatablesdeleterows): Remove permanentemente as linhas da Data Table que atendem ao filtro informado (aceita DryRun para prévia). Nunca repete sozinha sem WithIdempotencyKey.
  - [`DataTables.Dependencies`](methods/datatables.md#datatablesdependencies): Lista uma página de workflows ou recursos que dependem de uma Data Table.
  - [`DataTables.Get`](methods/datatables.md#datatablesget): Busca os metadados e o tamanho de uma Data Table pelo ID.
  - [`DataTables.InsertRows`](methods/datatables.md#datatablesinsertrows): Insere uma ou mais linhas em uma Data Table.
  - [`DataTables.List`](methods/datatables.md#datatableslist): Lista uma página de Data Tables com filtro e ordenação opcionais.
  - [`DataTables.ListColumns`](methods/datatables.md#datatableslistcolumns): Lista todas as colunas definidas em uma Data Table.
  - [`DataTables.ListRows`](methods/datatables.md#datatableslistrows): Consulta uma página de linhas de uma Data Table com filtro, busca e ordenação.
  - [`DataTables.Update`](methods/datatables.md#datatablesupdate): Renomeia uma Data Table existente.
  - [`DataTables.UpdateColumn`](methods/datatables.md#datatablesupdatecolumn): Renomeia ou muda a posição de uma coluna em uma Data Table.
  - [`DataTables.UpdateRows`](methods/datatables.md#datatablesupdaterows): Atualiza os valores de todas as linhas da Data Table que atendem ao filtro informado.
  - [`DataTables.UpsertRow`](methods/datatables.md#datatablesupsertrow): Atualiza as linhas compatíveis com o filtro ou insere uma nova linha quando nenhuma corresponde.
- [ExecutionLimits](methods/executionlimits.md)
  - [`ExecutionLimits.AssignPolicyProjects`](methods/executionlimits.md#executionlimitsassignpolicyprojects): Vincula um ou mais projetos a uma política de limite de execuções (v3+, Enterprise).
  - [`ExecutionLimits.CreatePolicy`](methods/executionlimits.md#executionlimitscreatepolicy): Cria uma política reutilizável de limite de execuções por período (v3+, Enterprise).
  - [`ExecutionLimits.DeletePolicy`](methods/executionlimits.md#executionlimitsdeletepolicy): Exclui permanentemente uma política de limite de execuções (v3+, Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`ExecutionLimits.DeleteProjectLimit`](methods/executionlimits.md#executionlimitsdeleteprojectlimit): Remove a sobrescrita de limite de execuções configurada em um projeto (v3+, Enterprise). Nunca repete sozinha sem WithIdempotencyKey.
  - [`ExecutionLimits.DuplicatePolicy`](methods/executionlimits.md#executionlimitsduplicatepolicy): Cria uma cópia de uma política de limite de execuções existente com novo nome (v3+, Enterprise).
  - [`ExecutionLimits.GetInstanceLimit`](methods/executionlimits.md#executionlimitsgetinstancelimit): Consulta o limite global de execuções configurado na instância n8n (v3+, Enterprise).
  - [`ExecutionLimits.GetInstanceUsage`](methods/executionlimits.md#executionlimitsgetinstanceusage): Consulta o consumo atual da cota global de execuções da instância (v3+, Enterprise).
  - [`ExecutionLimits.GetPolicy`](methods/executionlimits.md#executionlimitsgetpolicy): Busca os detalhes de uma política de limite de execuções pelo UUID (v3+, Enterprise).
  - [`ExecutionLimits.GetProjectLimit`](methods/executionlimits.md#executionlimitsgetprojectlimit): Consulta se um projeto usa limite próprio, política vinculada ou nenhum limite (v3+, Enterprise).
  - [`ExecutionLimits.GetProjectUsage`](methods/executionlimits.md#executionlimitsgetprojectusage): Consulta o consumo atual da cota de execuções de um projeto específico (v3+, Enterprise).
  - [`ExecutionLimits.GetScopePolicy`](methods/executionlimits.md#executionlimitsgetscopepolicy): Consulta a política de limite padrão aplicada automaticamente a um escopo ("newProjects" ou "personalProjects") (v3+, Enterprise).
  - [`ExecutionLimits.ListPolicies`](methods/executionlimits.md#executionlimitslistpolicies): Lista uma página de políticas de limite de execuções cadastradas (v3+, Enterprise).
  - [`ExecutionLimits.ListPolicyProjects`](methods/executionlimits.md#executionlimitslistpolicyprojects): Lista uma página dos projetos atualmente vinculados a uma política de limite (v3+, Enterprise).
  - [`ExecutionLimits.ListProjectUsage`](methods/executionlimits.md#executionlimitslistprojectusage): Lista uma página com o consumo de cota de execuções de todos os projetos (v3+, Enterprise).
  - [`ExecutionLimits.PutInstanceLimit`](methods/executionlimits.md#executionlimitsputinstancelimit): Define ou remove o limite global de execuções da instância (v3+, Enterprise).
  - [`ExecutionLimits.PutProjectLimit`](methods/executionlimits.md#executionlimitsputprojectlimit): Configura um limite próprio para um projeto ou vincula o projeto a uma política existente (v3+, Enterprise).
  - [`ExecutionLimits.PutScopePolicy`](methods/executionlimits.md#executionlimitsputscopepolicy): Define ou limpa a política padrão de limite aplicada ao escopo "newProjects" ou "personalProjects" (v3+, Enterprise).
  - [`ExecutionLimits.UnassignPolicyProjects`](methods/executionlimits.md#executionlimitsunassignpolicyprojects): Desvincula um ou mais projetos de uma política de limite de execuções (v3+, Enterprise). Nunca repete sozinha sem WithIdempotencyKey.
  - [`ExecutionLimits.UpdatePolicy`](methods/executionlimits.md#executionlimitsupdatepolicy): Atualiza nome, limite máximo ou período de uma política de limite de execuções (v3+, Enterprise).
- [Executions](methods/executions.md)
  - [`Executions.All`](methods/executions.md#executionsall): Percorre automaticamente todas as páginas do histórico de execuções compatíveis com os filtros.
  - [`Executions.Delete`](methods/executions.md#executionsdelete): Exclui permanentemente uma execução do histórico. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Executions.Get`](methods/executions.md#executionsget): Consulta os detalhes de uma execução específica, podendo incluir os dados completos dos nós quando IncludeData é true.
  - [`Executions.GetTags`](methods/executions.md#executionsgettags): Retorna todas as tags vinculadas a uma execução específica.
  - [`Executions.List`](methods/executions.md#executionslist): Lista uma página de execuções de workflows filtradas por status, workflow, projeto ou período.
  - [`Executions.Retry`](methods/executions.md#executionsretry): Reexecuta uma execução que falhou. Atenção: dispara novamente o workflow com possíveis efeitos externos; nunca repete sozinha sem WithIdempotencyKey.
  - [`Executions.Stop`](methods/executions.md#executionsstop): Interrompe uma execução que está rodando ou aguardando. Nunca repete sozinha sem WithIdempotencyKey.
  - [`Executions.StopMany`](methods/executions.md#executionsstopmany): Interrompe em lote várias execuções rodando, na fila ou aguardando conforme os filtros. Nunca repete sozinha sem WithIdempotencyKey.
  - [`Executions.UpdateTags`](methods/executions.md#executionsupdatetags): Substitui a lista de tags vinculadas a uma execução.
- [Insights](methods/insights.md)
  - [`Insights.Discover`](methods/insights.md#insightsdiscover): Consulta os recursos, operações e escopos da API Pública liberados para a chave atual.
  - [`Insights.Summary`](methods/insights.md#insightssummary): Retorna métricas agregadas de execuções (total, falhas, taxa de falha, tempo economizado e duração média) no período.
- [Packages](methods/packages.md)
  - [`Packages.Export`](methods/packages.md#packagesexport): Exporta workflows, agentes, pastas, projetos, skills e preferências selecionados em um arquivo gzip.
  - [`Packages.Import`](methods/packages.md#packagesimport): Importa um pacote gzip n8n via upload multipart em streaming. Atenção: pode criar, sobrescrever, publicar ou apagar workflows; nunca repete sozinha.
  - [`Packages.ImportSelection`](methods/packages.md#packagesimportselection): Importa apenas um subconjunto selecionado de recursos de um pacote gzip via multipart em streaming. Atenção: pode alterar ou remover workflows selecionados; nunca repete sozinha.
- [Policies](methods/policies.md)
  - [`Policies.CreateCredentialTypePolicyDocument`](methods/policies.md#policiescreatecredentialtypepolicydocument): Cria um documento reutilizável de política de tipos de credencial (Enterprise).
  - [`Policies.CreateNodeTypePolicyDocument`](methods/policies.md#policiescreatenodetypepolicydocument): Cria um documento reutilizável de política de tipos de nó (Enterprise).
  - [`Policies.DeleteCredentialTypePolicyDocument`](methods/policies.md#policiesdeletecredentialtypepolicydocument): Exclui permanentemente um documento de política de tipos de credencial (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Policies.DeleteNodeTypePolicyDocument`](methods/policies.md#policiesdeletenodetypepolicydocument): Exclui permanentemente um documento de política de tipos de nó (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Policies.GetCredentialTypeInstancePolicy`](methods/policies.md#policiesgetcredentialtypeinstancepolicy): Consulta a política efetiva de tipos de credencial em nível de instância (Enterprise).
  - [`Policies.GetCredentialTypePolicyAttachments`](methods/policies.md#policiesgetcredentialtypepolicyattachments): Consulta os documentos de política de credencial anexados a um escopo específico (Enterprise).
  - [`Policies.GetCredentialTypePolicyDocument`](methods/policies.md#policiesgetcredentialtypepolicydocument): Busca um documento de política de tipos de credencial pelo ID (Enterprise).
  - [`Policies.GetCredentialTypeProjectPolicy`](methods/policies.md#policiesgetcredentialtypeprojectpolicy): Consulta a política efetiva de tipos de credencial aplicada a um projeto (Enterprise).
  - [`Policies.GetNodeTypeInstancePolicy`](methods/policies.md#policiesgetnodetypeinstancepolicy): Consulta a política efetiva de tipos de nó em nível de instância (Enterprise).
  - [`Policies.GetNodeTypePolicyAttachments`](methods/policies.md#policiesgetnodetypepolicyattachments): Consulta os documentos de política de tipos de nó anexados a um escopo (Enterprise).
  - [`Policies.GetNodeTypePolicyDocument`](methods/policies.md#policiesgetnodetypepolicydocument): Busca um documento de política de tipos de nó pelo ID (Enterprise).
  - [`Policies.GetNodeTypeProjectPolicy`](methods/policies.md#policiesgetnodetypeprojectpolicy): Consulta a política efetiva de tipos de nó aplicada a um projeto (Enterprise).
  - [`Policies.ListCredentialTypePolicyDocuments`](methods/policies.md#policieslistcredentialtypepolicydocuments): Lista uma página de documentos de política de tipos de credencial (Enterprise).
  - [`Policies.ListNodeTypePolicyDocuments`](methods/policies.md#policieslistnodetypepolicydocuments): Lista uma página de documentos de política de tipos de nó (Enterprise).
  - [`Policies.PutCredentialTypeInstancePolicy`](methods/policies.md#policiesputcredentialtypeinstancepolicy): Atualiza a política global de tipos de credencial da instância (Enterprise).
  - [`Policies.PutCredentialTypeProjectPolicy`](methods/policies.md#policiesputcredentialtypeprojectpolicy): Atualiza a política de tipos de credencial de um projeto específico (Enterprise).
  - [`Policies.PutNodeTypeInstancePolicy`](methods/policies.md#policiesputnodetypeinstancepolicy): Atualiza a política global de tipos de nó da instância (Enterprise).
  - [`Policies.PutNodeTypeProjectPolicy`](methods/policies.md#policiesputnodetypeprojectpolicy): Atualiza a política de tipos de nó de um projeto específico (Enterprise).
  - [`Policies.ReplaceCredentialTypePolicyAttachments`](methods/policies.md#policiesreplacecredentialtypepolicyattachments): Substitui todos os anexos de documentos de política de credencial em um escopo (Enterprise).
  - [`Policies.ReplaceNodeTypePolicyAttachments`](methods/policies.md#policiesreplacenodetypepolicyattachments): Substitui todos os anexos de documentos de política de tipos de nó em um escopo (Enterprise).
  - [`Policies.UpdateCredentialTypePolicyDocument`](methods/policies.md#policiesupdatecredentialtypepolicydocument): Atualiza as regras de um documento de política de tipos de credencial existente (Enterprise).
  - [`Policies.UpdateNodeTypePolicyDocument`](methods/policies.md#policiesupdatenodetypepolicydocument): Atualiza as regras de um documento de política de tipos de nó existente (Enterprise).
- [Projects](methods/projects.md)
  - [`Projects.AddUsers`](methods/projects.md#projectsaddusers): Adiciona um ou mais usuários a um projeto com seus respectivos papéis.
  - [`Projects.All`](methods/projects.md#projectsall): Percorre automaticamente todas as páginas de projetos da instância.
  - [`Projects.ChangeUserRole`](methods/projects.md#projectschangeuserrole): Altera o papel de um usuário dentro de um projeto específico.
  - [`Projects.Create`](methods/projects.md#projectscreate): Cria um novo projeto na instância n8n (projetos de equipe exigem licença Enterprise).
  - [`Projects.CreateFolder`](methods/projects.md#projectscreatefolder): Cria uma nova pasta dentro de um projeto para organizar workflows.
  - [`Projects.Delete`](methods/projects.md#projectsdelete): Exclui permanentemente um projeto. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Projects.DeleteFolder`](methods/projects.md#projectsdeletefolder): Exclui permanentemente uma pasta de um projeto, podendo mover o conteúdo para outra pasta via transferToFolderID. Nunca repete sozinha sem WithIdempotencyKey.
  - [`Projects.GetFolder`](methods/projects.md#projectsgetfolder): Consulta os metadados e contagens totais de subpastas e workflows de uma pasta.
  - [`Projects.List`](methods/projects.md#projectslist): Lista uma página de projetos da instância.
  - [`Projects.ListFolders`](methods/projects.md#projectslistfolders): Lista pastas de um projeto com filtros, ordenação e paginação por deslocamento (Skip/Take).
  - [`Projects.ListUsers`](methods/projects.md#projectslistusers): Lista uma página dos usuários que pertencem a um projeto.
  - [`Projects.RemoveUser`](methods/projects.md#projectsremoveuser): Remove um usuário de um projeto revogando o acesso dele aos recursos do projeto. Nunca repete sozinha sem WithIdempotencyKey.
  - [`Projects.Update`](methods/projects.md#projectsupdate): Atualiza nome, descrição, ícone ou tags de telemetria de um projeto existente.
  - [`Projects.UpdateFolder`](methods/projects.md#projectsupdatefolder): Renomeia uma pasta ou a move para outra pasta pai dentro do projeto.
- [Promotions](methods/promotions.md)
  - [`Promotions.AddProjectToEnvironment`](methods/promotions.md#promotionsaddprojecttoenvironment): Vincula um projeto a um ambiente de promoção (Enterprise).
  - [`Promotions.ApplyPackage`](methods/promotions.md#promotionsapplypackage): Aplica mudanças promovidas do repositório Git em um ambiente de instância (Enterprise). Atenção: altera workflows, credenciais e tabelas em produção; nunca repete sozinha sem WithIdempotencyKey.
  - [`Promotions.ApplyProjectSelection`](methods/promotions.md#promotionsapplyprojectselection): Aplica recursos promovidos selecionados em um projeto específico (Enterprise). Atenção: modifica workflows e pastas do projeto; nunca repete sozinha sem WithIdempotencyKey.
  - [`Promotions.ConnectCheckout`](methods/promotions.md#promotionsconnectcheckout): Inicializa ou conecta o checkout Git local usado por um ambiente de promoção (Enterprise).
  - [`Promotions.ContinueApplyPackage`](methods/promotions.md#promotionscontinueapplypackage): Continua uma aplicação em ambiente de instância após confirmar avisos ou mudanças destrutivas (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.
  - [`Promotions.ContinueApplyProjectSelection`](methods/promotions.md#promotionscontinueapplyprojectselection): Continua uma aplicação seletiva em projeto após confirmar avisos ou alterações destrutivas (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.
  - [`Promotions.CreateEnvironment`](methods/promotions.md#promotionscreateenvironment): Cria um ambiente de promoção configurado para promover ou aplicar mudanças via Git (Enterprise).
  - [`Promotions.CreateProvider`](methods/promotions.md#promotionscreateprovider): Cria um provedor Git ou GitLab com autenticação por chave SSH ou token para promoções (Enterprise).
  - [`Promotions.DeleteEnvironment`](methods/promotions.md#promotionsdeleteenvironment): Exclui permanentemente um ambiente de promoção (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Promotions.DeleteProvider`](methods/promotions.md#promotionsdeleteprovider): Exclui permanentemente um provedor Git de promoções (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Promotions.DisconnectCheckout`](methods/promotions.md#promotionsdisconnectcheckout): Desconecta o checkout Git local de um ambiente de promoção (Enterprise).
  - [`Promotions.GetEnvironment`](methods/promotions.md#promotionsgetenvironment): Busca os detalhes, remoto Git, projetos vinculados e estado de checkout de um ambiente de promoção (Enterprise).
  - [`Promotions.GetEnvironmentProjects`](methods/promotions.md#promotionsgetenvironmentprojects): Lista os identificadores de projetos vinculados a um ambiente de promoção (Enterprise).
  - [`Promotions.GetInstanceApplyChangeDetails`](methods/promotions.md#promotionsgetinstanceapplychangedetails): Busca o diff detalhado (antes e depois) das chaves de recurso selecionadas no preview de aplicação de instância (Enterprise).
  - [`Promotions.GetInstanceApplyChanges`](methods/promotions.md#promotionsgetinstanceapplychanges): Gera a prévia das mudanças pendentes para aplicar em um ambiente de instância, incluindo conflitos e token Revision (Enterprise).
  - [`Promotions.GetMissingProjects`](methods/promotions.md#promotionsgetmissingprojects): Lista projetos referenciados na branch de promoção que ainda não existem na instância local (Enterprise).
  - [`Promotions.GetProjectChangeDetails`](methods/promotions.md#promotionsgetprojectchangedetails): Busca o diff detalhado (antes e depois) de recursos selecionados em uma prévia de promoção de projeto (Enterprise).
  - [`Promotions.GetProjectChanges`](methods/promotions.md#promotionsgetprojectchanges): Gera a prévia das mudanças pendentes de um projeto para aplicar ou promover (Enterprise).
  - [`Promotions.GetPromoteCheck`](methods/promotions.md#promotionsgetpromotecheck): Verifica dependências ausentes e avisos antes de promover mudanças de um ambiente para o Git (Enterprise).
  - [`Promotions.GetProvider`](methods/promotions.md#promotionsgetprovider): Consulta a configuração de um provedor Git ou GitLab pelo ID (Enterprise).
  - [`Promotions.GetReview`](methods/promotions.md#promotionsgetreview): Consulta os detalhes, estado de aprovação e conflitos de uma revisão (merge request) de promoção (v3+, Enterprise).
  - [`Promotions.GetSettings`](methods/promotions.md#promotionsgetsettings): Consulta as regras globais de permissão e aprovação exigidas para promoções na instância (Enterprise).
  - [`Promotions.ListEnvironments`](methods/promotions.md#promotionslistenvironments): Lista uma página de ambientes de promoção filtrados por escopo, direção ou provedor (Enterprise).
  - [`Promotions.ListProviderRepositories`](methods/promotions.md#promotionslistproviderrepositories): Lista repositórios acessíveis através de um provedor Git/GitLab configurado (Enterprise).
  - [`Promotions.ListProviderRepositoryBranches`](methods/promotions.md#promotionslistproviderrepositorybranches): Lista branches de um repositório acessível pelo provedor Git/GitLab (Enterprise).
  - [`Promotions.ListProviders`](methods/promotions.md#promotionslistproviders): Lista uma página dos provedores Git/GitLab configurados para promoções (Enterprise).
  - [`Promotions.ListReviews`](methods/promotions.md#promotionslistreviews): Lista uma página de revisões de promoção filtradas por estado aberto ou fechado (v3+, Enterprise).
  - [`Promotions.PromotePackage`](methods/promotions.md#promotionspromotepackage): Promove as mudanças da instância para o repositório Git do ambiente (Enterprise).
  - [`Promotions.PromoteProjectSelection`](methods/promotions.md#promotionspromoteprojectselection): Promove um conjunto selecionado de workflows, credenciais e pastas de um projeto (Enterprise).
  - [`Promotions.RemoveProjectFromEnvironment`](methods/promotions.md#promotionsremoveprojectfromenvironment): Desvincula um projeto de um ambiente de promoção (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.
  - [`Promotions.UpdateEnvironment`](methods/promotions.md#promotionsupdateenvironment): Atualiza nome, remoto ou configurações de branch de um ambiente de promoção (Enterprise).
  - [`Promotions.UpdateProvider`](methods/promotions.md#promotionsupdateprovider): Atualiza nome, credenciais ou URL base de um provedor Git/GitLab de promoções (Enterprise).
  - [`Promotions.UpdateSettings`](methods/promotions.md#promotionsupdatesettings): Atualiza as configurações globais de permissões e aprovação de promoções da instância (Enterprise).
- [Roles](methods/roles.md)
  - [`Roles.Create`](methods/roles.md#rolescreate): Cria um novo papel customizado com conjunto específico de escopos de permissão (Enterprise).
  - [`Roles.CreateMappingRule`](methods/roles.md#rolescreatemappingrule): Cria uma regra que atribui automaticamente um papel com base em atributos de SSO ou LDAP (Enterprise).
  - [`Roles.Delete`](methods/roles.md#rolesdelete): Exclui permanentemente um papel customizado pelo slug, podendo reatribuir usuários afetados para reassignRoleSlug (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.
  - [`Roles.DeleteMappingRule`](methods/roles.md#rolesdeletemappingrule): Exclui permanentemente uma regra de mapeamento de papel pelo ID (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.
  - [`Roles.Get`](methods/roles.md#rolesget): Consulta detalhes e escopos de um papel pelo slug, com contagem opcional de uso (Enterprise).
  - [`Roles.List`](methods/roles.md#roleslist): Lista todos os papéis globais e de projeto disponíveis na instância (Enterprise).
  - [`Roles.ListMappingRules`](methods/roles.md#roleslistmappingrules): Lista uma página de regras de mapeamento de papel de SSO/LDAP (Enterprise).
  - [`Roles.MoveMappingRule`](methods/roles.md#rolesmovemappingrule): Reordena uma regra de mapeamento de papel para uma nova posição de prioridade (Enterprise).
  - [`Roles.Update`](methods/roles.md#rolesupdate): Atualiza nome, descrição ou escopos de um papel customizado (Enterprise).
  - [`Roles.UpdateMappingRule`](methods/roles.md#rolesupdatemappingrule): Atualiza o papel atribuído, a expressão ou os projetos alvo de uma regra de mapeamento (Enterprise).
- [Settings](methods/settings.md)
  - [`Settings.CreateLogStreamingDestination`](methods/settings.md#settingscreatelogstreamingdestination): Cria um novo destino de envio de logs de auditoria e eventos (webhook, syslog ou Sentry) (Enterprise).
  - [`Settings.DeleteLogStreamingDestination`](methods/settings.md#settingsdeletelogstreamingdestination): Exclui permanentemente um destino de log streaming (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Settings.GetLDAP`](methods/settings.md#settingsgetldap): Consulta a configuração atual de autenticação e sincronização LDAP da instância (Enterprise).
  - [`Settings.GetLogStreamingDestination`](methods/settings.md#settingsgetlogstreamingdestination): Consulta os detalhes de um destino específico de log streaming pelo ID (Enterprise).
  - [`Settings.GetOIDC`](methods/settings.md#settingsgetoidc): Consulta a configuração de SSO via OpenID Connect da instância (Enterprise).
  - [`Settings.GetOTel`](methods/settings.md#settingsgetotel): Consulta as configurações de exportação de traces OpenTelemetry da instância (Enterprise).
  - [`Settings.GetRateLimits`](methods/settings.md#settingsgetratelimits): Consulta os limites de taxa configurados na API Pública e quais campos vêm de variáveis de ambiente.
  - [`Settings.GetSAML`](methods/settings.md#settingsgetsaml): Consulta a configuração de SSO via SAML 2.0 da instância (Enterprise).
  - [`Settings.GetSecurityPolicy`](methods/settings.md#settingsgetsecuritypolicy): Consulta a política de segurança da instância sobre espaços pessoais e redação de dados de execução (Enterprise).
  - [`Settings.ListLDAPSyncRuns`](methods/settings.md#settingslistldapsyncruns): Lista uma página com o histórico de execuções de sincronização LDAP (Enterprise).
  - [`Settings.ListLogStreamingDestinations`](methods/settings.md#settingslistlogstreamingdestinations): Lista todos os destinos de log streaming configurados na instância (Enterprise).
  - [`Settings.ListLogStreamingEventTypes`](methods/settings.md#settingslistlogstreamingeventtypes): Lista todos os identificadores de tipos de evento disponíveis para assinar em log streaming (Enterprise).
  - [`Settings.RunLDAPSync`](methods/settings.md#settingsrunldapsync): Dispara uma sincronização de usuários LDAP em modo simulação (dry) ou real (live) (Enterprise). Atenção: o modo live cria, atualiza e desativa usuários reais; nunca repete sozinha sem WithIdempotencyKey.
  - [`Settings.TestLogStreamingDestination`](methods/settings.md#settingstestlogstreamingdestination): Envia um evento de teste para validar a conectividade de um destino de log streaming (Enterprise).
  - [`Settings.TestOTelTrace`](methods/settings.md#settingstestoteltrace): Envia um trace de teste para verificar se o coletor OTLP aceita conexões (Enterprise).
  - [`Settings.UpdateLDAP`](methods/settings.md#settingsupdateldap): Atualiza a configuração de autenticação e sincronização LDAP da instância (Enterprise).
  - [`Settings.UpdateLogStreamingDestination`](methods/settings.md#settingsupdatelogstreamingdestination): Atualiza a configuração de um destino de log streaming existente (Enterprise).
  - [`Settings.UpdateOIDC`](methods/settings.md#settingsupdateoidc): Atualiza a configuração de SSO OpenID Connect da instância (Enterprise).
  - [`Settings.UpdateOTel`](methods/settings.md#settingsupdateotel): Atualiza a configuração de exportação de traces OpenTelemetry da instância (Enterprise).
  - [`Settings.UpdateRateLimits`](methods/settings.md#settingsupdateratelimits): Atualiza os limites de taxa globais e por endpoint da API Pública do n8n.
  - [`Settings.UpdateSAML`](methods/settings.md#settingsupdatesaml): Atualiza a configuração de SSO SAML 2.0 da instância (Enterprise).
  - [`Settings.UpdateSecurityPolicy`](methods/settings.md#settingsupdatesecuritypolicy): Atualiza as regras globais de publicação/compartilhamento em espaços pessoais e o piso de redação de execuções (Enterprise).
- [Skills](methods/skills.md)
  - [`Skills.All`](methods/skills.md#skillsall): Percorre automaticamente todas as páginas de Skills cadastradas na instância ou projeto (v3+).
  - [`Skills.Create`](methods/skills.md#skillscreate): Cria uma nova Skill reutilizável por agentes de IA e pelo assistente do n8n (v3+).
  - [`Skills.Delete`](methods/skills.md#skillsdelete): Exclui permanentemente uma Skill pelo ID (v3+). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Skills.Get`](methods/skills.md#skillsget): Consulta instruções, referências e versão mais recente de uma Skill pelo ID (v3+).
  - [`Skills.List`](methods/skills.md#skillslist): Lista uma página de Skills filtradas opcionalmente por projeto (v3+).
  - [`Skills.Update`](methods/skills.md#skillsupdate): Substitui o conteúdo, instruções e referências de uma Skill existente (v3+).
- [SourceControl](methods/sourcecontrol.md)
  - [`SourceControl.Pull`](methods/sourcecontrol.md#sourcecontrolpull): Puxa mudanças do repositório Git configurado para dentro da instância n8n (Enterprise). Atenção: pode sobrescrever workflows locais e publicar gatilhos; nunca repete sozinha sem WithIdempotencyKey.
  - [`SourceControl.Push`](methods/sourcecontrol.md#sourcecontrolpush): Faz commit e envia recursos locais selecionados para o repositório Git configurado (Enterprise).
  - [`SourceControl.Status`](methods/sourcecontrol.md#sourcecontrolstatus): Lista arquivos pendentes de sincronização entre a instância e o Git na direção "push" ou "pull" (Enterprise).
- [Tags](methods/tags.md)
  - [`Tags.All`](methods/tags.md#tagsall): Percorre automaticamente todas as páginas de tags cadastradas na instância.
  - [`Tags.Create`](methods/tags.md#tagscreate): Cria uma nova tag para organizar workflows e execuções no n8n.
  - [`Tags.Delete`](methods/tags.md#tagsdelete): Exclui permanentemente uma tag pelo ID. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Tags.Get`](methods/tags.md#tagsget): Busca uma tag específica pelo ID.
  - [`Tags.List`](methods/tags.md#tagslist): Lista uma página de tags cadastradas na instância.
  - [`Tags.Update`](methods/tags.md#tagsupdate): Renomeia uma tag existente preservando os vínculos com workflows e execuções.
- [Users](methods/users.md)
  - [`Users.All`](methods/users.md#usersall): Percorre automaticamente todas as páginas de usuários cadastrados na instância.
  - [`Users.ChangeRole`](methods/users.md#userschangerole): Altera o papel global de um usuário na instância n8n.
  - [`Users.Create`](methods/users.md#userscreate): Cria e convida um ou mais usuários na instância n8n. Atenção: pode enviar e-mails de convite para pessoas reais; nunca repete sozinha sem WithIdempotencyKey.
  - [`Users.Delete`](methods/users.md#usersdelete): Exclui permanentemente uma conta de usuário, podendo transferir os recursos dela para transferID. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Users.Get`](methods/users.md#usersget): Busca um usuário específico por ID ou endereço de e-mail.
  - [`Users.List`](methods/users.md#userslist): Lista uma página de usuários da instância com filtro opcional por projeto.
- [Variables](methods/variables.md)
  - [`Variables.All`](methods/variables.md#variablesall): Percorre automaticamente todas as páginas de variáveis customizadas da instância (Enterprise).
  - [`Variables.Create`](methods/variables.md#variablescreate): Cria uma nova variável customizada acessível em expressões ($vars.<chave>) (Enterprise).
  - [`Variables.Delete`](methods/variables.md#variablesdelete): Exclui permanentemente uma variável customizada pelo ID (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Variables.List`](methods/variables.md#variableslist): Lista uma página de variáveis customizadas filtradas por projeto ou estado (Enterprise).
  - [`Variables.Update`](methods/variables.md#variablesupdate): Atualiza chave, valor ou projeto de uma variável customizada existente (Enterprise).
- [Webhooks](methods/webhooks.md)
  - [`Webhooks.Call`](methods/webhooks.md#webhookscall): Dispara um webhook de produção em <webhookBaseURL>/<webhookPath>/<path> sem enviar X-N8N-API-KEY. Atenção: executa o workflow em produção e nunca repete sozinha.
  - [`Webhooks.CallProduction`](methods/webhooks.md#webhookscallproduction): Alias explícito de Webhooks.Call para disparar um webhook de produção sem enviar X-N8N-API-KEY e sem retry automático.
  - [`Webhooks.CallRaw`](methods/webhooks.md#webhookscallraw): Dispara um webhook de produção e devolve o WebhookStream aberto para respostas binárias grandes ou streaming SSE/chunked. Quem chama deve fechar Body.
  - [`Webhooks.CallTest`](methods/webhooks.md#webhookscalltest): Dispara um webhook de teste em <webhookBaseURL>/<webhookTestPath>/<path>. Se o editor não estiver escutando (janela de cerca de 120s), retorna ErrWebhookNotRegistered.
  - [`Webhooks.CallTestRaw`](methods/webhooks.md#webhookscalltestraw): Dispara um webhook de teste e devolve o WebhookStream aberto para respostas binárias ou streaming. Quem chama deve fechar Body.
  - [`Webhooks.CallWaiting`](methods/webhooks.md#webhookscallwaiting): Retoma uma execução pausada em um nó Wait chamando <webhookBaseURL>/<webhookWaitingPath>/<executionID>, sem X-N8N-API-KEY e sem retry automático.
  - [`Webhooks.CallWaitingRaw`](methods/webhooks.md#webhookscallwaitingraw): Retoma uma execução pausada em nó Wait devolvendo o WebhookStream aberto para respostas binárias ou streaming. Quem chama deve fechar Body.
- [Workflows](methods/workflows.md)
  - [`Workflows.Activate`](methods/workflows.md#workflowsactivate): Ativa um workflow usando a rota de compatibilidade da v2 (em instâncias modernas prefira Workflows.Publish). Atenção: liga gatilhos em produção; nunca repete sozinha sem WithIdempotencyKey.
  - [`Workflows.All`](methods/workflows.md#workflowsall): Percorre automaticamente todas as páginas de workflows compatíveis com os filtros informados.
  - [`Workflows.Archive`](methods/workflows.md#workflowsarchive): Arquiva um workflow retirando-o da lista ativa sem excluir seu histórico.
  - [`Workflows.CancelTestRun`](methods/workflows.md#workflowscanceltestrun): Cancela uma rodada de avaliação (test run) de workflow em andamento.
  - [`Workflows.Create`](methods/workflows.md#workflowscreate): Cria um novo workflow omitindo campos somente leitura na raiz e preservando extensões em nós e configurações.
  - [`Workflows.CreateTestRun`](methods/workflows.md#workflowscreatetestrun): Inicia uma nova rodada de testes de avaliação (Evaluation) para um workflow. Atenção: executa o workflow; nunca repete sozinha sem WithIdempotencyKey.
  - [`Workflows.Deactivate`](methods/workflows.md#workflowsdeactivate): Desativa um workflow pela rota de compatibilidade v2 (em instâncias modernas prefira Workflows.Unpublish).
  - [`Workflows.Delete`](methods/workflows.md#workflowsdelete): Exclui permanentemente um workflow. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.
  - [`Workflows.Dependencies`](methods/workflows.md#workflowsdependencies): Lista uma página de credenciais, tabelas, agentes ou sub-workflows que se relacionam com o workflow.
  - [`Workflows.Get`](methods/workflows.md#workflowsget): Busca a definição completa (nós, conexões, configurações e tags) de um workflow pelo ID.
  - [`Workflows.GetDeprecatedVersion`](methods/workflows.md#workflowsgetdeprecatedversion): Busca uma versão específica de workflow pela rota legada /workflows/{workflowId}/{workflowVersionId}. Prefira Workflows.GetVersion.
  - [`Workflows.GetTags`](methods/workflows.md#workflowsgettags): Lista todas as tags atualmente vinculadas a um workflow.
  - [`Workflows.GetTestRun`](methods/workflows.md#workflowsgettestrun): Consulta o status, resultado final e métricas agregadas de uma rodada de avaliação do workflow.
  - [`Workflows.GetVersion`](methods/workflows.md#workflowsgetversion): Busca o snapshot completo (nós, conexões e histórico de publicação) de uma versão salva pela rota canônica.
  - [`Workflows.History`](methods/workflows.md#workflowshistory): Lista uma página do histórico de versões salvas de um workflow.
  - [`Workflows.List`](methods/workflows.md#workflowslist): Lista uma página de workflows com filtros por estado ativo, arquivado, tags, nome ou projeto.
  - [`Workflows.ListTestCases`](methods/workflows.md#workflowslisttestcases): Lista uma página dos casos de teste individuais executados em uma rodada de avaliação.
  - [`Workflows.ListTestRuns`](methods/workflows.md#workflowslisttestruns): Lista uma página das rodadas de avaliação já executadas para um workflow.
  - [`Workflows.PublicationStatus`](methods/workflows.md#workflowspublicationstatus): Consulta o estado detalhado de publicação e ativação de cada nó gatilho do workflow (v3+).
  - [`Workflows.Publish`](methods/workflows.md#workflowspublish): Publica um workflow e ativa seus gatilhos (padrão no n8n v2.x e v3.x). Atenção: coloca automações em produção; nunca repete sozinha sem WithIdempotencyKey.
  - [`Workflows.Transfer`](methods/workflows.md#workflowstransfer): Transfere um workflow para outro projeto (exige licença Enterprise).
  - [`Workflows.Unarchive`](methods/workflows.md#workflowsunarchive): Restaura um workflow arquivado de volta para a lista ativa.
  - [`Workflows.Unpublish`](methods/workflows.md#workflowsunpublish): Despublica um workflow e desativa seus gatilhos (padrão no n8n v2.x e v3.x).
  - [`Workflows.Update`](methods/workflows.md#workflowsupdate): Substitui a definição de um workflow existente preservando campos desconhecidos em nós e configurações para fluxo Get-modify-Update seguro.
  - [`Workflows.UpdateTags`](methods/workflows.md#workflowsupdatetags): Substitui todas as tags vinculadas a um workflow pela lista informada.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAPIKey`](#withapikey): Configura a autenticação da API Pública via cabeçalho X-N8N-API-KEY. Nunca é enviada em chamadas de webhooks.
  - [`WithAllowInsecureHTTP`](#withallowinsecurehttp): Libera endereços http:// fora de loopback em WithBaseURL e WithWebhookBaseURL para instâncias self-hosted em rede privada.
  - [`WithAuth`](#withauth): Define um Authenticator customizado aplicado apenas às requisições da API Pública, nunca aos webhooks.
  - [`WithBaseURL`](#withbaseurl): Define a URL base da instância n8n (preservando subcaminho como /n8n e removendo automaticamente sufixo /api/v1 duplicado).
  - [`WithBearerToken`](#withbearertoken): Configura a autenticação da API Pública usando Authorization Bearer JWT. Nunca é enviada em chamadas de webhooks.
  - [`WithHTTPClient`](#withhttpclient): Define o *http.Client base usado pelo SDK, copiando a estrutura para preservar Transport e Jar sem alterar o cliente informado.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP fixo em todas as chamadas à API Pública, bloqueando cabeçalhos reservados de autenticação e transporte.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para receber resumos em nível Debug das chamadas sem gravar cabeçalhos, corpos nem query strings.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o tamanho máximo em bytes aceito ao ler respostas HTTP antes de retornar ErrResponseTooLarge.
  - [`WithRetry`](#withretry): Configura a política de novas tentativas automáticas para falhas transitórias em leituras e escritas com WithIdempotencyKey.
  - [`WithTimeout`](#withtimeout): Define o tempo limite de cada tentativa HTTP, abrangendo o envio da requisição e a leitura do corpo.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão ("n8n-sdk-go/<Versão>") enviado nas chamadas.
  - [`WithWebhookBaseURL`](#withwebhookbaseurl): Define um host separado para chamadas de webhooks (quando WEBHOOK_URL fica em domínio diferente da API).
  - [`WithWebhookPath`](#withwebhookpath): Altera o prefixo de caminho usado em webhooks de produção (corresponde a N8N_ENDPOINT_WEBHOOK, padrão "webhook").
  - [`WithWebhookTestPath`](#withwebhooktestpath): Altera o prefixo de caminho usado em webhooks de teste (corresponde a N8N_ENDPOINT_WEBHOOK_TEST, padrão "webhook-test").
  - [`WithWebhookWaitingPath`](#withwebhookwaitingpath): Altera o prefixo de caminho usado para retomar nós Wait (corresponde a N8N_ENDPOINT_WEBHOOK_WAIT, padrão "webhook-waiting").
- [Webhooks](#webhooks)
  - [`WebhookAuthBasic`](#webhookauthbasic): Cria autenticação HTTP Basic para disparar um nó Webhook configurado com Basic Auth no n8n.
  - [`WebhookAuthBearer`](#webhookauthbearer): Cria autenticação Bearer JWT para disparar um nó Webhook configurado com JWT Auth ou User Auth.
  - [`WebhookAuthHeader`](#webhookauthheader): Cria autenticação por cabeçalho personalizado para disparar um nó Webhook configurado com Header Auth.
  - [`WebhookAuthNone`](#webhookauthnone): Indica explicitamente que a chamada ao nó Webhook será enviada sem cabeçalhos de autenticação.
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyAuth`](#apikeyauth): Cria um Authenticator que envia a chave no cabeçalho X-N8N-API-KEY exigido pela API Pública do n8n.
  - [`APIKeyHeader`](#apikeyheader): Cria um Authenticator que envia um segredo em um cabeçalho HTTP com nome escolhido.
  - [`APIKeyQuery`](#apikeyquery): Cria um Authenticator que anexa um segredo como parâmetro de query na URL.
  - [`BasicAuth`](#basicauth): Cria um Authenticator que configura HTTP Basic Auth nas requisições da API Pública.
  - [`BearerAuth`](#bearerauth): Cria um Authenticator que envia Authorization Bearer nas chamadas da API Pública.
  - [`BoolValue`](#boolvalue): Constrói um BoolOrDefault com valor booleano concreto para configurações de workflow.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas do SDK: até 3 tentativas com recuo exponencial de 200ms a 5s.
  - [`DefaultSettingValue`](#defaultsettingvalue): Constrói um BoolOrDefault com um valor textual como "DEFAULT" para herdar a configuração global da instância.
  - [`NewClient`](#newclient): Cria um novo cliente n8n com as opções fornecidas, exigindo WithBaseURL e sem modificar o *http.Client informado.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente lendo N8N_BASE_URL, N8N_API_KEY, N8N_WEBHOOK_URL e N8N_TIMEOUT do ambiente, com prioridade para opções passadas em opts.
  - [`NewSecret`](#newsecret): Encapsula uma chave de API, senha ou token em Secret para impedir vazamento em logs, fmt e JSON.
  - [`NoRetry`](#noretry): Devolve uma política de retry com apenas 1 tentativa, desligando repetições automáticas.
  - [`Null`](#null): Cria um Nullable explicitamente definido como JSON null para limpar campos opcionais anuláveis.
  - [`Value`](#value): Cria um Nullable preenchido com um valor concreto para campos JSON de três estados.
  - [`WithIdempotencyKey`](#withidempotencykey): Anexa o cabeçalho Idempotency-Key (1 a 128 caracteres ASCII visíveis) a chamadas POST que declaram suporte no contrato OpenAPI do n8n, habilitando retries seguros.
  - [`WithPublishIfActive`](#withpublishifactive): Define o parâmetro publishIfActive em Workflows.Update para controlar se um workflow ativo é republicado ao salvar.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAPIKey

Configura a autenticação da API Pública via cabeçalho X-N8N-API-KEY. Nunca é enviada em chamadas de webhooks.

**Quando usar:** Use na maioria das integrações com a API Pública do n8n.

```go
func WithAPIKey(key Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave de API gerada em Settings no n8n, encapsulada em Secret. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithAPIKey(n8n.NewSecret("n8n_key_exemplo")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithAllowInsecureHTTP

Libera endereços http:// fora de loopback em WithBaseURL e WithWebhookBaseURL para instâncias self-hosted em rede privada.

**Quando usar:** Use apenas quando o n8n roda atrás de rede interna ou VPN sem TLS na ponta.

```go
func WithAllowInsecureHTTP() Option
```

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("http://n8n.interno.example:5678"),
	n8n.WithAllowInsecureHTTP(),
	n8n.WithAPIKey(n8n.NewSecret("n8n_key_exemplo")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithAuth

Define um Authenticator customizado aplicado apenas às requisições da API Pública, nunca aos webhooks.

**Quando usar:** Use quando precisar autenticar com um mecanismo próprio além de WithAPIKey ou WithBearerToken.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação de Authenticator que injeta credenciais na requisição. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithAuth(n8n.APIKeyAuth(n8n.NewSecret("n8n_key_exemplo"))),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithBaseURL

Define a URL base da instância n8n (preservando subcaminho como /n8n e removendo automaticamente sufixo /api/v1 duplicado).

**Quando usar:** Use sempre em NewClient para apontar o SDK para a sua instância self-hosted ou n8n Cloud.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | Endereço base da instância n8n (por exemplo, https://n8n.example.com). |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://ops.example.com/n8n"),
	n8n.WithAPIKey(n8n.NewSecret("n8n_key_exemplo")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithBearerToken

Configura a autenticação da API Pública usando Authorization Bearer JWT. Nunca é enviada em chamadas de webhooks.

**Quando usar:** Use quando sua instância aceita token JWT Bearer na API Pública.

```go
func WithBearerToken(token Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token JWT encapsulado em Secret. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithBearerToken(n8n.NewSecret("jwt_exemplo_001")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHTTPClient

Define o *http.Client base usado pelo SDK, copiando a estrutura para preservar Transport e Jar sem alterar o cliente informado.

**Quando usar:** Use quando já existir um *http.Client configurado com proxy, mTLS ou transporte próprio.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Instância de *http.Client usada como base de transporte. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
hc := &http.Client{Timeout: 25 * time.Second}
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithHTTPClient(hc),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithHeader

Adiciona um cabeçalho HTTP fixo em todas as chamadas à API Pública, bloqueando cabeçalhos reservados de autenticação e transporte.

**Quando usar:** Use para propagar cabeçalhos extras exigidos por proxies corporativos ou rastreamento.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP personalizado. |
| `value` | `string` | Sim | Valor enviado no cabeçalho em cada requisição. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithHeader("X-Origem", "erp-pedidos"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithLogger

Configura um *slog.Logger para receber resumos em nível Debug das chamadas sem gravar cabeçalhos, corpos nem query strings.

**Quando usar:** Use para observar latência e status HTTP em desenvolvimento ou diagnóstico.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger da biblioteca padrão do Go. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithLogger(slog.Default()),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithMaxResponseBytes

Define o tamanho máximo em bytes aceito ao ler respostas HTTP antes de retornar ErrResponseTooLarge.

**Quando usar:** Use ao lidar com workflows ou execuções extensas que precisem de limite diferente do padrão.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo de bytes lidos por resposta. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithMaxResponseBytes(16<<20),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithRetry

Configura a política de novas tentativas automáticas para falhas transitórias em leituras e escritas com WithIdempotencyKey.

**Quando usar:** Use para ajustar o número de tentativas e o tempo de espera ou desligar retries com NoRetry.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Número total de tentativas, incluindo a primeira (1 desativa retries). |
| `policy.MinDelay` | `time.Duration` | Não | Espera base usada no recuo exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Limite máximo de espera entre tentativas e cabeçalhos Retry-After. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithRetry(n8n.RetryPolicy{MaxAttempts: 4, MinDelay: 200 * time.Millisecond, MaxDelay: 4 * time.Second}),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithTimeout

Define o tempo limite de cada tentativa HTTP, abrangendo o envio da requisição e a leitura do corpo.

**Quando usar:** Use para evitar que chamadas lentas bloqueiem goroutines por tempo indefinido.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima permitida por tentativa. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithTimeout(20*time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão ("n8n-sdk-go/<Versão>") enviado nas chamadas.

**Quando usar:** Use para identificar o nome e a versão do seu serviço nos logs do proxy ou do n8n.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto do cabeçalho User-Agent. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithUserAgent("sincronizador-crm/1.2"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithWebhookBaseURL

Define um host separado para chamadas de webhooks (quando WEBHOOK_URL fica em domínio diferente da API).

**Quando usar:** Use em implantações distribuídas onde os workers de webhook respondem em outro subdomínio.

```go
func WithWebhookBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base dedicada para os endpoints de webhook do n8n. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithWebhookBaseURL("https://webhooks.example.com"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithWebhookPath

Altera o prefixo de caminho usado em webhooks de produção (corresponde a N8N_ENDPOINT_WEBHOOK, padrão "webhook").

**Quando usar:** Use quando sua instância customizou a variável N8N_ENDPOINT_WEBHOOK.

```go
func WithWebhookPath(path string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Prefixo sem barras extras para webhooks de produção. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithWebhookPath("hooks"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithWebhookTestPath

Altera o prefixo de caminho usado em webhooks de teste (corresponde a N8N_ENDPOINT_WEBHOOK_TEST, padrão "webhook-test").

**Quando usar:** Use quando sua instância customizou N8N_ENDPOINT_WEBHOOK_TEST.

```go
func WithWebhookTestPath(path string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Prefixo sem barras extras para webhooks de teste. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithWebhookTestPath("hooks-test"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### WithWebhookWaitingPath

Altera o prefixo de caminho usado para retomar nós Wait (corresponde a N8N_ENDPOINT_WEBHOOK_WAIT, padrão "webhook-waiting").

**Quando usar:** Use quando sua instância customizou N8N_ENDPOINT_WEBHOOK_WAIT.

```go
func WithWebhookWaitingPath(path string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Prefixo sem barras extras para webhooks em espera. |

**Retorno:** `Option`. Devolve uma Option aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithWebhookWaitingPath("hooks-wait"),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

## Webhooks

### WebhookAuthBasic

Cria autenticação HTTP Basic para disparar um nó Webhook configurado com Basic Auth no n8n.

**Quando usar:** Use em WebhookRequest.Auth quando o nó Webhook do workflow exigir usuário e senha.

```go
func WebhookAuthBasic(username string, password Secret) WebhookAuth
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `username` | `string` | Sim | Usuário configurado na credencial Basic Auth do nó Webhook. |
| `password` | `Secret` | Sim | Senha encapsulada em Secret. |

**Retorno:** `WebhookAuth`. Devolve um WebhookAuth pronto para WebhookRequest.Auth.

**Exemplo:**

```go
auth := n8n.WebhookAuthBasic("integracao", n8n.NewSecret("senha_exemplo_001"))
fmt.Println(auth)
```

### WebhookAuthBearer

Cria autenticação Bearer JWT para disparar um nó Webhook configurado com JWT Auth ou User Auth.

**Quando usar:** Use em WebhookRequest.Auth quando o nó Webhook validar Authorization Bearer.

```go
func WebhookAuthBearer(token Secret) WebhookAuth
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token Bearer encapsulado em Secret. |

**Retorno:** `WebhookAuth`. Devolve um WebhookAuth pronto para WebhookRequest.Auth.

**Exemplo:**

```go
auth := n8n.WebhookAuthBearer(n8n.NewSecret("jwt_webhook_exemplo"))
fmt.Println(auth)
```

### WebhookAuthHeader

Cria autenticação por cabeçalho personalizado para disparar um nó Webhook configurado com Header Auth.

**Quando usar:** Use em WebhookRequest.Auth quando o nó Webhook exigir um cabeçalho secreto próprio.

```go
func WebhookAuthHeader(name string, value Secret) WebhookAuth
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome exato do cabeçalho esperado pelo nó Webhook. |
| `value` | `Secret` | Sim | Valor secreto enviado no cabeçalho, encapsulado em Secret. |

**Retorno:** `WebhookAuth`. Devolve um WebhookAuth pronto para WebhookRequest.Auth.

**Exemplo:**

```go
auth := n8n.WebhookAuthHeader("X-Webhook-Token", n8n.NewSecret("segredo_exemplo_001"))
fmt.Println(auth)
```

### WebhookAuthNone

Indica explicitamente que a chamada ao nó Webhook será enviada sem cabeçalhos de autenticação.

**Quando usar:** Use em WebhookRequest.Auth quando o nó Webhook estiver configurado com Authentication = None.

```go
func WebhookAuthNone() WebhookAuth
```

**Retorno:** `WebhookAuth`. Devolve um WebhookAuth sem credenciais.

**Exemplo:**

```go
auth := n8n.WebhookAuthNone()
fmt.Println(auth)
```

## Funções auxiliares

### APIKeyAuth

Cria um Authenticator que envia a chave no cabeçalho X-N8N-API-KEY exigido pela API Pública do n8n.

**Quando usar:** Use com WithAuth quando quiser construir o autenticador da API Pública explicitamente.

```go
func APIKeyAuth(key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave de API encapsulada em Secret. |

**Retorno:** `Authenticator`. Devolve um Authenticator configurado para X-N8N-API-KEY.

**Exemplo:**

```go
auth := n8n.APIKeyAuth(n8n.NewSecret("n8n_key_exemplo"))
fmt.Println(auth != nil)
```

### APIKeyHeader

Cria um Authenticator que envia um segredo em um cabeçalho HTTP com nome escolhido.

**Quando usar:** Use com WithAuth quando um gateway na frente do n8n exigir um cabeçalho próprio.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP. |
| `key` | `Secret` | Sim | Segredo enviado no cabeçalho. |

**Retorno:** `Authenticator`. Devolve um Authenticator que injeta o cabeçalho informado.

**Exemplo:**

```go
auth := n8n.APIKeyHeader("X-Gateway-Key", n8n.NewSecret("gw_exemplo_001"))
fmt.Println(auth != nil)
```

### APIKeyQuery

Cria um Authenticator que anexa um segredo como parâmetro de query na URL.

**Quando usar:** Use apenas se um proxy intermediário exigir autenticação por parâmetro de query.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do parâmetro na query string. |
| `key` | `Secret` | Sim | Segredo enviado como valor do parâmetro. |

**Retorno:** `Authenticator`. Devolve um Authenticator que anexa o parâmetro na URL.

**Exemplo:**

```go
auth := n8n.APIKeyQuery("api_key", n8n.NewSecret("key_exemplo_001"))
fmt.Println(auth != nil)
```

### BasicAuth

Cria um Authenticator que configura HTTP Basic Auth nas requisições da API Pública.

**Quando usar:** Use com WithAuth quando a instância estiver protegida por Basic Auth.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `user` | `string` | Sim | Nome de usuário do Basic Auth. |
| `pass` | `Secret` | Sim | Senha encapsulada em Secret. |

**Retorno:** `Authenticator`. Devolve um Authenticator configurado para HTTP Basic Auth.

**Exemplo:**

```go
auth := n8n.BasicAuth("operador", n8n.NewSecret("senha_exemplo_001"))
fmt.Println(auth != nil)
```

### BearerAuth

Cria um Authenticator que envia Authorization Bearer nas chamadas da API Pública.

**Quando usar:** Use com WithAuth ao autenticar com token Bearer.

```go
func BearerAuth(token Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `token` | `Secret` | Sim | Token Bearer encapsulado em Secret. |

**Retorno:** `Authenticator`. Devolve um Authenticator configurado para Bearer Auth.

**Exemplo:**

```go
auth := n8n.BearerAuth(n8n.NewSecret("jwt_exemplo_001"))
fmt.Println(auth != nil)
```

### BoolValue

Constrói um BoolOrDefault com valor booleano concreto para configurações de workflow.

**Quando usar:** Use em campos como WorkflowSettings.SaveManualExecutions quando quiser fixar true ou false.

```go
func BoolValue(v bool) BoolOrDefault
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `bool` | Sim | Valor booleano desejado. |

**Retorno:** `BoolOrDefault`. Devolve um BoolOrDefault configurado com v.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Bool` | `bool` | Valor booleano quando IsDefault é falso e Set é verdadeiro. |
| `Default` | `string` | String literal (como "DEFAULT") quando IsDefault é verdadeiro. |
| `IsDefault` | `bool` | Indica que o valor é uma string em vez de booleano. |
| `Set` | `bool` | Indica que um valor não nulo foi informado. |

**Exemplo:**

```go
val := n8n.BoolValue(true)
fmt.Println(val.Bool, val.Set)
```

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas do SDK: até 3 tentativas com recuo exponencial de 200ms a 5s.

**Quando usar:** Use para inspecionar ou personalizar a política padrão antes de passá-la em WithRetry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve um RetryPolicy com os valores padrão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas, incluindo a primeira (1 desativa retries). |
| `MinDelay` | `time.Duration` | Espera base usada no recuo exponencial. |
| `MaxDelay` | `time.Duration` | Limite máximo de espera entre tentativas e cabeçalhos Retry-After. |

**Exemplo:**

```go
p := n8n.DefaultRetryPolicy()
p.MaxAttempts = 5
fmt.Println(p.MaxAttempts)
```

### DefaultSettingValue

Constrói um BoolOrDefault com um valor textual como "DEFAULT" para herdar a configuração global da instância.

**Quando usar:** Use em campos de WorkflowSettings que aceitam tanto booleano quanto a string "DEFAULT".

```go
func DefaultSettingValue(v string) BoolOrDefault
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `string` | Sim | Texto da configuração (normalmente "DEFAULT"). |

**Retorno:** `BoolOrDefault`. Devolve um BoolOrDefault com IsDefault igual a true.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Bool` | `bool` | Valor booleano quando IsDefault é falso e Set é verdadeiro. |
| `Default` | `string` | String literal (como "DEFAULT") quando IsDefault é verdadeiro. |
| `IsDefault` | `bool` | Indica que o valor é uma string em vez de booleano. |
| `Set` | `bool` | Indica que um valor não nulo foi informado. |

**Exemplo:**

```go
val := n8n.DefaultSettingValue("DEFAULT")
fmt.Println(val.Default, val.IsDefault)
```

### NewClient

Cria um novo cliente n8n com as opções fornecidas, exigindo WithBaseURL e sem modificar o *http.Client informado.

**Quando usar:** Use ao inicializar o SDK passando endereço e credenciais diretamente no código.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Lista de opções de configuração do cliente. |

**Retorno:** `(*Client, error)`. Devolve o *Client configurado ou erro de validação.

**Erros para tratar:**

- `ErrMissingBaseURL`: Informe WithBaseURL com o endereço da instância n8n.
- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithAPIKey(n8n.NewSecret("n8n_key_exemplo")),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente lendo N8N_BASE_URL, N8N_API_KEY, N8N_WEBHOOK_URL e N8N_TIMEOUT do ambiente, com prioridade para opções passadas em opts.

**Quando usar:** Use em serviços e contêineres configurados por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções adicionais que sobrescrevem as variáveis de ambiente. |

**Retorno:** `(*Client, error)`. Devolve o *Client configurado ou erro se faltar URL ou credencial.

**Erros para tratar:**

- `ErrMissingBaseURL`: Defina N8N_BASE_URL ou passe WithBaseURL.
- `ErrMissingCredentials`: Defina N8N_API_KEY ou passe WithAPIKey/WithBearerToken.
- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := n8n.NewClientFromEnv(n8n.WithTimeout(15 * time.Second))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewSecret

Encapsula uma chave de API, senha ou token em Secret para impedir vazamento em logs, fmt e JSON.

**Quando usar:** Use sempre ao criar credenciais passadas ao SDK.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto da credencial sensível. |

**Retorno:** `Secret`. Devolve o valor protegido em Secret.

**Exemplo:**

```go
sec := n8n.NewSecret("n8n_key_exemplo")
fmt.Println(sec.String())
```

### NoRetry

Devolve uma política de retry com apenas 1 tentativa, desligando repetições automáticas.

**Quando usar:** Use em testes ou fluxos que não podem aguardar espera de recuo.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Devolve um RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Número total de tentativas, incluindo a primeira (1 desativa retries). |
| `MinDelay` | `time.Duration` | Espera base usada no recuo exponencial. |
| `MaxDelay` | `time.Duration` | Limite máximo de espera entre tentativas e cabeçalhos Retry-After. |

**Exemplo:**

```go
c, err := n8n.NewClient(
	n8n.WithBaseURL("https://n8n.example.com"),
	n8n.WithRetry(n8n.NoRetry()),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### Null

Cria um Nullable explicitamente definido como JSON null para limpar campos opcionais anuláveis.

**Quando usar:** Use ao enviar null em campos Nullable como MaxExecutions (ilimitado) ou PolicyID (remover padrão).

```go
func Null[T any]() Nullable[T]
```

**Retorno:** `Nullable[T]`. Devolve um Nullable[T] marcado como Set e IsNull.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Val` | `T` | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `Set` | `bool` | Indica se o campo foi definido explicitamente. |
| `IsNull` | `bool` | Indica se o campo foi definido explicitamente como JSON null. |

**Exemplo:**

```go
unlimited := n8n.Null[int]()
fmt.Println(unlimited.Set, unlimited.IsNull)
```

### Value

Cria um Nullable preenchido com um valor concreto para campos JSON de três estados.

**Quando usar:** Use ao atribuir um valor explícito a campos Nullable em structs de escrita.

```go
func Value[T any](v T) Nullable[T]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `T` | Sim | Valor concreto armazenado no Nullable. |

**Retorno:** `Nullable[T]`. Devolve um Nullable[T] preenchido com v.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Val` | `T` | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `Set` | `bool` | Indica se o campo foi definido explicitamente. |
| `IsNull` | `bool` | Indica se o campo foi definido explicitamente como JSON null. |

**Exemplo:**

```go
limit := n8n.Value(1000)
fmt.Println(limit.Val, limit.Set)
```

### WithIdempotencyKey

Anexa o cabeçalho Idempotency-Key (1 a 128 caracteres ASCII visíveis) a chamadas POST que declaram suporte no contrato OpenAPI do n8n, habilitando retries seguros.

**Quando usar:** Use em criações e ações POST compatíveis para evitar duplicidade se houver falha de rede.

```go
func WithIdempotencyKey(key string) CallOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `string` | Sim | Chave única da operação (1 a 128 caracteres ASCII visíveis). |

**Retorno:** `CallOption`. Devolve uma CallOption aplicável nos métodos de escrita.

**Exemplo:**

```go
opt := n8n.WithIdempotencyKey("req-exemplo-2027-01")
fmt.Println(opt != nil)
```

### WithPublishIfActive

Define o parâmetro publishIfActive em Workflows.Update para controlar se um workflow ativo é republicado ao salvar.

**Quando usar:** Passe false em Workflows.Update quando quiser salvar um rascunho sem republicar o workflow ativo.

```go
func WithPublishIfActive(publish bool) CallOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `publish` | `bool` | Sim | Quando false, salva como rascunho sem republicar imediatamente. |

**Retorno:** `CallOption`. Devolve uma CallOption aplicável em Workflows.Update.

**Exemplo:**

```go
opt := n8n.WithPublishIfActive(false)
fmt.Println(opt != nil)
```

## Constantes e enums

### AuditCategory

Categoria avaliada no relatório de auditoria de segurança do n8n.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `AuditCategoryCredentials` | `credentials` | Achados relacionados a credenciais não usadas ou expostas. |
| `AuditCategoryDatabase` | `database` | Achados relacionados à configuração e saúde do banco de dados. |
| `AuditCategoryFilesystem` | `filesystem` | Achados relacionados a permissões e acesso ao sistema de arquivos. |
| `AuditCategoryInstance` | `instance` | Achados gerais de versão e configuração da instância. |
| `AuditCategoryNodes` | `nodes` | Achados relacionados a nós comunitários, customizados ou sensíveis. |

### DataTableColumnType

Tipos de dado suportados por colunas de Data Table no n8n.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DataTableColumnTypeBoolean` | `boolean` | Valor lógico verdadeiro ou falso. |
| `DataTableColumnTypeDate` | `date` | Data e hora. |
| `DataTableColumnTypeNumber` | `number` | Valor numérico. |
| `DataTableColumnTypeString` | `string` | Texto livre. |

### DependencyType

Tipos de relacionamento retornados nos endpoints de dependências.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DependencyTypeAgent` | `agent` | Agente de IA vinculado. |
| `DependencyTypeCredential` | `credential` | Credencial utilizada pelo recurso. |
| `DependencyTypeDataTable` | `dataTable` | Data Table acessada pelo recurso. |
| `DependencyTypeErrorWorkflow` | `errorWorkflow` | Workflow de tratamento de erro configurado. |
| `DependencyTypeErrorWorkflowParent` | `errorWorkflowParent` | Workflow pai que usa este como tratamento de erro. |
| `DependencyTypeParentWorkflow` | `parentWorkflow` | Workflow pai que chama este como sub-workflow. |
| `DependencyTypeSubWorkflow` | `subWorkflow` | Sub-workflow chamado por este workflow. |

### ExecutionMode

Modo pelo qual uma execução de workflow foi disparada.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ExecutionModeAgent` | `agent` | Disparada por um agente de IA. |
| `ExecutionModeCLI` | `cli` | Disparada pela linha de comando do n8n. |
| `ExecutionModeChat` | `chat` | Disparada por um gatilho de chat. |
| `ExecutionModeError` | `error` | Disparada como workflow de tratamento de erro. |
| `ExecutionModeEvaluation` | `evaluation` | Disparada em uma rodada de avaliação (test run). |
| `ExecutionModeIntegrated` | `integrated` | Disparada como sub-workflow por outro workflow. |
| `ExecutionModeInternal` | `internal` | Disparada internamente pelo servidor n8n. |
| `ExecutionModeManual` | `manual` | Disparada manualmente no editor. |
| `ExecutionModeRetry` | `retry` | Disparada como reexecução de uma falha anterior. |
| `ExecutionModeTrigger` | `trigger` | Disparada por um nó gatilho (agendamento, polling ou evento). |
| `ExecutionModeWebhook` | `webhook` | Disparada por chamada HTTP a um nó Webhook. |

### ExecutionStatus

Estados possíveis no ciclo de vida de uma execução no n8n.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ExecutionStatusCanceled` | `canceled` | Interrompida antes de terminar. |
| `ExecutionStatusCrashed` | `crashed` | Encerrada abruptamente por falha no processo. |
| `ExecutionStatusError` | `error` | Finalizada com erro em algum nó. |
| `ExecutionStatusNew` | `new` | Criada e prestes a iniciar. |
| `ExecutionStatusQueued` | `queued` | Aguardando worker disponível na fila. |
| `ExecutionStatusRunning` | `running` | Em execução neste momento. |
| `ExecutionStatusSuccess` | `success` | Concluída sem erros. |
| `ExecutionStatusUnknown` | `unknown` | Estado não determinado pelo servidor. |
| `ExecutionStatusWaiting` | `waiting` | Pausada em nó Wait aguardando tempo ou webhook. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar. |
| `ErrConflict` | A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo. |
| `ErrForbidden` | A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância. |
| `ErrIdempotencyKeyUnsupported` | WithIdempotencyKey foi passado em uma operação que não aceita Idempotency-Key no contrato OpenAPI do n8n. Remova a opção ou verifique a documentação da rota. |
| `ErrMissingBaseURL` | Nenhum endereço base da instância n8n foi informado. Passe WithBaseURL ou defina a variável de ambiente N8N_BASE_URL. |
| `ErrMissingCredentials` | Nenhuma credencial foi encontrada em NewClientFromEnv. Defina N8N_API_KEY ou passe WithAPIKey/WithBearerToken/WithAuth. |
| `ErrNotFound` | O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+. |
| `ErrRateLimited` | A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente. |
| `ErrResponseTooLarge` | O corpo da resposta ultrapassou o teto configurado em WithMaxResponseBytes ou MaxBytes. Aumente o limite se o tamanho for esperado. |
| `ErrServer` | A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir. |
| `ErrStreamIdleTimeout` | O envio ou download em streaming ficou sem tráfego por mais tempo que IdleTimeout. Verifique a conexão com a instância ou aumente IdleTimeout. |
| `ErrUnauthorized` | A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken. |
| `ErrWebhookNotRegistered` | O webhook de teste respondeu HTTP 404 porque o editor do n8n não está escutando eventos de teste (a janela dura cerca de 120 segundos). Clique em Listen for test event no editor. |
| `ErrWriteResponseUnreadable` | O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade. |

