# Referência de métodos do Composio SDK para Go

SDK da Promovaweb para você integrar o Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.PutPresigned`](methods/client.md#clientputpresigned): Envia o corpo de um arquivo por PUT para uma URL pré-assinada externa sem enviar nenhuma chave da Composio nem cabeçalhos padrão, e sem expor a URL em erros ou logs.
- [Auth](methods/auth.md)
  - [`Auth.KeyringTransferKeys`](methods/auth.md#authkeyringtransferkeys): Obtém as chaves de transferência do keyring da conta autenticada na Composio.
  - [`Auth.RevokeAPIKey`](methods/auth.md#authrevokeapikey): Revoga imediatamente uma ou mais chaves de API da Composio (rota sem cabeçalho de autenticação). Atenção: não pode ser desfeita e interrompe qualquer integração usando as chaves revogadas.
  - [`Auth.SessionInfo`](methods/auth.md#authsessioninfo): Consulta os dados da sessão, organização e projeto associados à chave autenticada.
- [AuthConfigs](methods/authconfigs.md)
  - [`AuthConfigs.All`](methods/authconfigs.md#authconfigsall): Percorre automaticamente todas as páginas de configurações de autenticação do projeto.
  - [`AuthConfigs.Create`](methods/authconfigs.md#authconfigscreate): Cria uma nova configuração de autenticação para um toolkit no projeto. Não repete automaticamente em falha.
  - [`AuthConfigs.Delete`](methods/authconfigs.md#authconfigsdelete): Remove permanentemente uma configuração de autenticação. Atenção: não pode ser desfeita e pode revogar contas ligadas a ela quando RevokeOnDelete for true. Nunca repete automaticamente.
  - [`AuthConfigs.Get`](methods/authconfigs.md#authconfigsget): Consulta os detalhes completos de uma configuração de autenticação pelo nanoID.
  - [`AuthConfigs.List`](methods/authconfigs.md#authconfigslist): Lista uma página de configurações de autenticação (OAuth, API Key etc.) cadastradas no projeto.
  - [`AuthConfigs.Update`](methods/authconfigs.md#authconfigsupdate): Atualiza nome, credenciais, escopos ou ferramentas permitidas de uma configuração de autenticação. Não repete automaticamente.
  - [`AuthConfigs.UpdateStatus`](methods/authconfigs.md#authconfigsupdatestatus): Altera o status de uma configuração de autenticação (por exemplo, habilitada ou desabilitada). Não repete automaticamente.
- [ConnectedAccounts](methods/connectedaccounts.md)
  - [`ConnectedAccounts.All`](methods/connectedaccounts.md#connectedaccountsall): Percorre automaticamente todas as páginas de contas conectadas que atendem aos filtros.
  - [`ConnectedAccounts.CompleteAuth`](methods/connectedaccounts.md#connectedaccountscompleteauth): Conclui o fluxo de autenticação de uma conta conectada a partir da URI de sessão recebida. Não repete automaticamente.
  - [`ConnectedAccounts.Create`](methods/connectedaccounts.md#connectedaccountscreate): Inicia ou registra uma nova conta conectada para um usuário usando uma configuração de autenticação. Não repete automaticamente.
  - [`ConnectedAccounts.Delete`](methods/connectedaccounts.md#connectedaccountsdelete): Remove permanentemente uma conta conectada. Atenção: não pode ser desfeita e o usuário precisará reconectar a conta para voltar a usar o toolkit. Nunca repete automaticamente.
  - [`ConnectedAccounts.Get`](methods/connectedaccounts.md#connectedaccountsget): Consulta os detalhes completos de uma conta conectada pelo nanoID.
  - [`ConnectedAccounts.Link`](methods/connectedaccounts.md#connectedaccountslink): Gera um link hospedado de conexão (Connect Link) para o usuário final autorizar sua conta externa com segurança. Não repete automaticamente.
  - [`ConnectedAccounts.List`](methods/connectedaccounts.md#connectedaccountslist): Lista uma página de contas conectadas pelos usuários finais com filtros por toolkit, status, usuário e auth config.
  - [`ConnectedAccounts.Refresh`](methods/connectedaccounts.md#connectedaccountsrefresh): Solicita a renovação das credenciais OAuth de uma conta conectada expirada ou prestes a expirar. Não repete automaticamente.
  - [`ConnectedAccounts.Revoke`](methods/connectedaccounts.md#connectedaccountsrevoke): Revoga as credenciais ativas de uma conta conectada. Atenção: interrompe imediatamente execuções de ferramentas para esta conta e nunca repete automaticamente.
  - [`ConnectedAccounts.Update`](methods/connectedaccounts.md#connectedaccountsupdate): Atualiza o apelido ou dados de conexão de uma conta conectada existente. Não repete automaticamente.
  - [`ConnectedAccounts.UpdateStatus`](methods/connectedaccounts.md#connectedaccountsupdatestatus): Habilita ou desabilita temporariamente uma conta conectada sem apagá-la. Não repete automaticamente.
- [Files](methods/files.md)
  - [`Files.All`](methods/files.md#filesall): Percorre automaticamente todas as páginas de arquivos cadastrados na Composio.
  - [`Files.List`](methods/files.md#fileslist): Lista uma página de arquivos enviados para uso em ferramentas da Composio.
  - [`Files.PutPresigned`](methods/files.md#filesputpresigned): Atalho de Files que envia os bytes de um arquivo para a URL pré-assinada sem cabeçalhos de autenticação da Composio.
  - [`Files.RequestUpload`](methods/files.md#filesrequestupload): Solicita uma URL pré-assinada para enviar um arquivo à Composio antes de usá-lo em uma ferramenta. Não repete automaticamente.
- [Logs](methods/logs.md)
  - [`Logs.GetExecution`](methods/logs.md#logsgetexecution): Consulta os detalhes completos de um log de execução de ferramenta pelo identificador.
  - [`Logs.QueryExecutions`](methods/logs.md#logsqueryexecutions): Pesquisa registros de execução de ferramentas com filtros de período, status e ordenação.
- [MCP](methods/mcp.md)
  - [`MCP.Create`](methods/mcp.md#mcpcreate): Cria um novo servidor MCP na Composio associando configurações de autenticação e ferramentas permitidas. Não repete automaticamente.
  - [`MCP.CreateCustom`](methods/mcp.md#mcpcreatecustom): Cria um servidor MCP personalizado combinando toolkits e ferramentas customizadas. Não repete automaticamente.
  - [`MCP.CreateInstance`](methods/mcp.md#mcpcreateinstance): Cria uma instância dedicada de um servidor MCP para um usuário específico. Não repete automaticamente.
  - [`MCP.Delete`](methods/mcp.md#mcpdelete): Remove permanentemente um servidor MCP. Atenção: não pode ser desfeita e desconecta agentes que usam este servidor. Nunca repete automaticamente.
  - [`MCP.DeleteInstance`](methods/mcp.md#mcpdeleteinstance): Remove permanentemente uma instância de usuário em um servidor MCP. Atenção: ação irreversível que corta o acesso daquela instância. Nunca repete automaticamente.
  - [`MCP.Generate`](methods/mcp.md#mcpgenerate): Gera URLs de acesso MCP prontas para conectar clientes ou usuários a um servidor MCP existente. Não repete automaticamente.
  - [`MCP.Get`](methods/mcp.md#mcpget): Consulta os detalhes de um servidor MCP específico pelo identificador.
  - [`MCP.List`](methods/mcp.md#mcplist): Lista os servidores MCP configurados na conta Composio com filtros e ordenação.
  - [`MCP.ListByApp`](methods/mcp.md#mcplistbyapp): Lista servidores MCP filtrados por chave de aplicativo ou toolkit.
  - [`MCP.ListInstances`](methods/mcp.md#mcplistinstances): Lista as instâncias de usuários criadas para um servidor MCP.
  - [`MCP.Update`](methods/mcp.md#mcpupdate): Atualiza nome, toolkits ou ferramentas permitidas de um servidor MCP existente. Não repete automaticamente.
- [Org](methods/org.md)
  - [`Org.List`](methods/org.md#orglist): Lista as organizações acessíveis pela chave de usuário configurada em WithUserAPIKey.
  - [`Org.UsageByEntity`](methods/org.md#orgusagebyentity): Detalha o consumo da organização agrupado por entidade (como projeto, toolkit ou usuário). Exige WithOrgAPIKey.
  - [`Org.UsageSummary`](methods/org.md#orgusagesummary): Consulta o resumo consolidado de consumo da organização por tipo de entidade e período (exige WithOrgAPIKey).
- [Projects](methods/projects.md)
  - [`Projects.Create`](methods/projects.md#projectscreate): Cria um novo projeto dentro da organização (exige WithOrgAPIKey), podendo gerar uma chave de API inicial. Não repete automaticamente.
  - [`Projects.Delete`](methods/projects.md#projectsdelete): Remove permanentemente um projeto da organização. Atenção: ação irreversível que apaga o projeto e pode revogar credenciais vinculadas. Nunca repete automaticamente.
  - [`Projects.Get`](methods/projects.md#projectsget): Consulta os detalhes e configurações de um projeto específico pelo nanoID.
  - [`Projects.GetAPIKey`](methods/projects.md#projectsgetapikey): Consulta os detalhes de uma chave de API específica de um projeto.
  - [`Projects.List`](methods/projects.md#projectslist): Lista os projetos acessíveis na organização.
  - [`Projects.ListAPIKeys`](methods/projects.md#projectslistapikeys): Lista as chaves de API cadastradas em um projeto da organização.
  - [`Projects.ListOwned`](methods/projects.md#projectslistowned): Lista os projetos de propriedade da organização autenticada via WithOrgAPIKey.
  - [`Projects.RegenerateAPIKey`](methods/projects.md#projectsregenerateapikey): Regenera a chave de API principal de um projeto. Atenção: invalida a chave anterior e exige atualização imediata nos sistemas que a utilizam. Nunca repete automaticamente.
  - [`Projects.Update`](methods/projects.md#projectsupdate): Atualiza as configurações de um projeto existente na organização. Não repete automaticamente.
  - [`Projects.UpdateAPIKey`](methods/projects.md#projectsupdateapikey): Atualiza nome, lista de IPs permitidos ou política de permissões de uma chave de API de projeto. Não repete automaticamente.
  - [`Projects.UsageByEntity`](methods/projects.md#projectsusagebyentity): Detalha o consumo do projeto agrupado por entidade (como toolkit, ferramenta ou usuário).
  - [`Projects.UsageSummary`](methods/projects.md#projectsusagesummary): Consulta o resumo consolidado de uso do projeto atual por tipo de entidade e período.
- [ToolRouter](methods/toolrouter.md)
  - [`ToolRouter.AttachSession`](methods/toolrouter.md#toolrouterattachsession): Anexa recursos ou opções experimentais a uma sessão existente do Tool Router. Não repete automaticamente.
  - [`ToolRouter.ConfigHistory`](methods/toolrouter.md#toolrouterconfighistory): Lista o histórico de alterações de configuração de uma sessão do Tool Router.
  - [`ToolRouter.CreateSession`](methods/toolrouter.md#toolroutercreatesession): Abre uma nova sessão do Tool Router para orquestrar busca e execução de ferramentas para um usuário ou agente. Não repete automaticamente.
  - [`ToolRouter.CreateSessionConfig`](methods/toolrouter.md#toolroutercreatesessionconfig): Cria uma configuração reutilizável de sessão para o Tool Router da Composio. Não repete automaticamente em falha.
  - [`ToolRouter.DeleteMountItem`](methods/toolrouter.md#toolrouterdeletemountitem): Remove permanentemente um arquivo de um ponto de montagem da sessão do Tool Router. Não pode ser desfeita e não repete automaticamente.
  - [`ToolRouter.DeleteSession`](methods/toolrouter.md#toolrouterdeletesession): Encerra e remove permanentemente uma sessão do Tool Router. Atenção: ação irreversível que descarta o estado da sessão. Nunca repete automaticamente.
  - [`ToolRouter.Execute`](methods/toolrouter.md#toolrouterexecute): Executa uma ferramenta dentro do contexto de uma sessão do Tool Router. Atenção: executa ações reais no aplicativo conectado (como enviar e-mails ou alterar registros) e nunca repete automaticamente.
  - [`ToolRouter.ExecuteMeta`](methods/toolrouter.md#toolrouterexecutemeta): Executa uma meta-ferramenta da própria sessão do Tool Router (como busca, conexão ou utilitários internos). Não repete automaticamente.
  - [`ToolRouter.GetSession`](methods/toolrouter.md#toolroutergetsession): Consulta o estado atual de uma sessão do Tool Router pelo identificador.
  - [`ToolRouter.GetSessionConfig`](methods/toolrouter.md#toolroutergetsessionconfig): Consulta os detalhes de uma configuração de sessão do Tool Router pelo identificador.
  - [`ToolRouter.LinkAccount`](methods/toolrouter.md#toolrouterlinkaccount): Gera um link de autenticação para conectar uma conta de toolkit diretamente dentro de uma sessão do Tool Router. Não repete automaticamente.
  - [`ToolRouter.ListMountItems`](methods/toolrouter.md#toolrouterlistmountitems): Lista os arquivos e pastas presentes em um ponto de montagem (mount) de uma sessão do Tool Router.
  - [`ToolRouter.ListSessionConfigs`](methods/toolrouter.md#toolrouterlistsessionconfigs): Lista as configurações reutilizáveis de sessão do Tool Router cadastradas no projeto.
  - [`ToolRouter.ListToolkits`](methods/toolrouter.md#toolrouterlisttoolkits): Lista os toolkits disponíveis em uma sessão do Tool Router, indicando quais já estão conectados.
  - [`ToolRouter.ListTools`](methods/toolrouter.md#toolrouterlisttools): Lista as ferramentas disponíveis dentro de uma sessão do Tool Router.
  - [`ToolRouter.MountDownloadURL`](methods/toolrouter.md#toolroutermountdownloadurl): Gera uma URL pré-assinada temporária para baixar um arquivo de um ponto de montagem da sessão.
  - [`ToolRouter.MountUploadURL`](methods/toolrouter.md#toolroutermountuploadurl): Gera uma URL pré-assinada para enviar um arquivo para um ponto de montagem da sessão do Tool Router. Não repete automaticamente.
  - [`ToolRouter.ProxyExecute`](methods/toolrouter.md#toolrouterproxyexecute): Envia uma requisição HTTP personalizada através da sessão do Tool Router usando as credenciais da conta conectada. Atenção: pode alterar dados ou executar ações no provedor externo e nunca repete automaticamente.
  - [`ToolRouter.SearchTools`](methods/toolrouter.md#toolroutersearchtools): Pesquisa semanticamente as ferramentas mais adequadas para uma intenção dentro de uma sessão do Tool Router.
  - [`ToolRouter.UpdateSession`](methods/toolrouter.md#toolrouterupdatesession): Atualiza contas conectadas, hooks ou configurações de uma sessão ativa do Tool Router. Não repete automaticamente.
  - [`ToolRouter.UpdateSessionConfig`](methods/toolrouter.md#toolrouterupdatesessionconfig): Atualiza nome, descrição ou especificação de uma configuração de sessão do Tool Router. Não repete automaticamente.
- [Toolkits](methods/toolkits.md)
  - [`Toolkits.All`](methods/toolkits.md#toolkitsall): Percorre automaticamente todas as páginas do catálogo de toolkits da Composio.
  - [`Toolkits.Categories`](methods/toolkits.md#toolkitscategories): Lista as categorias de classificação usadas no catálogo de toolkits da Composio.
  - [`Toolkits.Changelog`](methods/toolkits.md#toolkitschangelog): Consulta o histórico de versões e alterações publicadas nos toolkits da Composio.
  - [`Toolkits.CreateCustom`](methods/toolkits.md#toolkitscreatecustom): Cadastra um toolkit personalizado no projeto apontando para um servidor MCP ou API própria. Não repete automaticamente.
  - [`Toolkits.DeleteCustom`](methods/toolkits.md#toolkitsdeletecustom): Remove permanentemente um toolkit personalizado. Atenção: não pode ser desfeita e pode revogar contas vinculadas. Nunca repete automaticamente.
  - [`Toolkits.Get`](methods/toolkits.md#toolkitsget): Consulta os detalhes completos de um toolkit pelo slug, incluindo esquemas de autenticação e metadados.
  - [`Toolkits.List`](methods/toolkits.md#toolkitslist): Lista uma página de toolkits disponíveis na Composio com filtros por categoria, busca e tipo.
  - [`Toolkits.ListMulti`](methods/toolkits.md#toolkitslistmulti): Busca em uma única chamada um conjunto específico de toolkits informando seus slugs.
  - [`Toolkits.ListScopes`](methods/toolkits.md#toolkitslistscopes): Lista os escopos de permissão suportados por um toolkit para um esquema de autenticação.
  - [`Toolkits.RecommendScopes`](methods/toolkits.md#toolkitsrecommendscopes): Sugere o conjunto mínimo de escopos recomendados para um toolkit conforme o uso pretendido.
  - [`Toolkits.ScopeCoverage`](methods/toolkits.md#toolkitsscopecoverage): Verifica quais ferramentas de um toolkit ficam cobertas por uma lista informada de escopos.
  - [`Toolkits.ScopeGrantContext`](methods/toolkits.md#toolkitsscopegrantcontext): Consulta o contexto de concessão de escopos de um toolkit para orientar o fluxo de autorização.
  - [`Toolkits.SyncCustom`](methods/toolkits.md#toolkitssynccustom): Sincroniza as ferramentas expostas por um toolkit personalizado conectado. Não repete automaticamente.
  - [`Toolkits.UpdateCustom`](methods/toolkits.md#toolkitsupdatecustom): Atualiza nome, logotipo ou configuração de chave de um toolkit personalizado. Não repete automaticamente.
  - [`Toolkits.UpsertCustom`](methods/toolkits.md#toolkitsupsertcustom): Cria ou atualiza de forma declarativa um toolkit personalizado a partir do slug e da configuração. Não repete automaticamente.
- [Tools](methods/tools.md)
  - [`Tools.All`](methods/tools.md#toolsall): Percorre automaticamente todas as páginas de ferramentas que atendem aos filtros.
  - [`Tools.Enum`](methods/tools.md#toolsenum): Retorna a lista completa com os slugs de todas as ferramentas disponíveis.
  - [`Tools.Execute`](methods/tools.md#toolsexecute): Executa uma ferramenta da Composio na conta conectada informada. Atenção: realiza ações reais no aplicativo externo (enviar mensagens, criar ou apagar dados) e nunca repete automaticamente. Se a API responder HTTP 200 com successful false, devolve *ToolExecutionError.
  - [`Tools.GenerateInput`](methods/tools.md#toolsgenerateinput): Usa a Composio para gerar argumentos JSON estruturados para uma ferramenta a partir de texto em linguagem natural.
  - [`Tools.Get`](methods/tools.md#toolsget): Consulta os detalhes e o schema de entrada e saída de uma ferramenta específica pelo slug.
  - [`Tools.List`](methods/tools.md#toolslist): Lista uma página de ferramentas disponíveis na Composio com filtros por toolkit, tags e escopos.
  - [`Tools.ProxyExecute`](methods/tools.md#toolsproxyexecute): Executa uma chamada HTTP direta ao provedor externo usando as credenciais da conta conectada na Composio. Atenção: pode alterar dados no provedor externo e nunca repete automaticamente.
  - [`Tools.RequiredScopes`](methods/tools.md#toolsrequiredscopes): Informa os escopos OAuth necessários para executar uma lista específica de ferramentas.
- [Triggers](methods/triggers.md)
  - [`Triggers.AllActive`](methods/triggers.md#triggersallactive): Percorre automaticamente todas as páginas de instâncias de gatilho ativas no projeto.
  - [`Triggers.AllTypes`](methods/triggers.md#triggersalltypes): Percorre automaticamente todas as páginas de tipos de gatilho disponíveis.
  - [`Triggers.DeleteInstance`](methods/triggers.md#triggersdeleteinstance): Remove permanentemente uma instância de gatilho. Atenção: não pode ser desfeita e interrompe o recebimento desses eventos. Nunca repete automaticamente.
  - [`Triggers.EnumTypes`](methods/triggers.md#triggersenumtypes): Retorna a lista simples com os slugs de todos os tipos de gatilho suportados.
  - [`Triggers.GetType`](methods/triggers.md#triggersgettype): Consulta a definição e o schema de configuração de um tipo de gatilho pelo slug.
  - [`Triggers.ListActive`](methods/triggers.md#triggerslistactive): Lista uma página de instâncias de gatilho ativas no projeto com filtros por usuário, conta ou gatilho.
  - [`Triggers.ListTypes`](methods/triggers.md#triggerslisttypes): Lista uma página de tipos de gatilho (triggers) disponíveis na Composio.
  - [`Triggers.UpdateInstance`](methods/triggers.md#triggersupdateinstance): Habilita, desabilita ou altera a URL de saída de uma instância de gatilho existente. Não repete automaticamente.
  - [`Triggers.UpsertInstance`](methods/triggers.md#triggersupsertinstance): Cria ou atualiza uma instância de gatilho para uma conta conectada. Não repete automaticamente em falha.
- [WebhookEndpoints](methods/webhookendpoints.md)
  - [`WebhookEndpoints.Create`](methods/webhookendpoints.md#webhookendpointscreate): Cria um novo endpoint de webhook vinculado a um toolkit. Não repete automaticamente em falha.
  - [`WebhookEndpoints.Get`](methods/webhookendpoints.md#webhookendpointsget): Consulta os detalhes de um endpoint de webhook específico pelo nanoID.
  - [`WebhookEndpoints.List`](methods/webhookendpoints.md#webhookendpointslist): Lista os endpoints de webhook de entrada configurados por toolkit no projeto.
  - [`WebhookEndpoints.Rotate`](methods/webhookendpoints.md#webhookendpointsrotate): Rotaciona o segredo de um endpoint de webhook. Atenção: altera o segredo de verificação e exige atualização no servidor receptor. Nunca repete automaticamente.
  - [`WebhookEndpoints.Update`](methods/webhookendpoints.md#webhookendpointsupdate): Atualiza os dados de configuração de um endpoint de webhook existente. Não repete automaticamente.
- [WebhookSubscriptions](methods/webhooksubscriptions.md)
  - [`WebhookSubscriptions.All`](methods/webhooksubscriptions.md#webhooksubscriptionsall): Percorre automaticamente todas as páginas de assinaturas de webhook da conta.
  - [`WebhookSubscriptions.Create`](methods/webhooksubscriptions.md#webhooksubscriptionscreate): Cria uma nova assinatura de webhook apontando para a URL HTTPS do seu servidor. Não repete automaticamente.
  - [`WebhookSubscriptions.Delete`](methods/webhooksubscriptions.md#webhooksubscriptionsdelete): Remove permanentemente uma assinatura de webhook. Atenção: ação irreversível que encerra as entregas para o endpoint. Nunca repete automaticamente.
  - [`WebhookSubscriptions.EventTypes`](methods/webhooksubscriptions.md#webhooksubscriptionseventtypes): Lista os tipos de eventos disponíveis para assinar em webhooks da Composio.
  - [`WebhookSubscriptions.Get`](methods/webhooksubscriptions.md#webhooksubscriptionsget): Consulta os detalhes de uma assinatura de webhook específica pelo identificador.
  - [`WebhookSubscriptions.List`](methods/webhooksubscriptions.md#webhooksubscriptionslist): Lista uma página de assinaturas de webhook cadastradas na conta.
  - [`WebhookSubscriptions.RotateSecret`](methods/webhooksubscriptions.md#webhooksubscriptionsrotatesecret): Rotaciona o segredo HMAC de uma assinatura de webhook. Atenção: exige atualizar COMPOSIO_WEBHOOK_SECRET no servidor receptor; o cabeçalho Standard Webhooks envia múltiplas assinaturas durante a transição. Nunca repete automaticamente.
  - [`WebhookSubscriptions.Update`](methods/webhooksubscriptions.md#webhooksubscriptionsupdate): Atualiza a URL ou a lista de eventos de uma assinatura de webhook existente. Não repete automaticamente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAPIKey`](#withapikey): Configura a chave de API de projeto enviada no cabeçalho x-api-key nas rotas compatíveis.
  - [`WithAuth`](#withauth): Configura um autenticador personalizado para requisições do cliente.
  - [`WithBaseURL`](#withbaseurl): Substitui a URL base da API Composio. Aceita apenas HTTPS, exceto em localhost/loopback para testes.
  - [`WithHTTPClient`](#withhttpclient): Fornece um *http.Client base para o SDK clonar, preservando Transport e Jar sem alterar o cliente original.
  - [`WithHeader`](#withheader): Adiciona um cabeçalho HTTP padrão enviado nas chamadas à API da Composio (nunca enviado em PutPresigned).
  - [`WithIdleTimeout`](#withidletimeout): Define o tempo limite de inatividade durante transferências de corpo ou uploads.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para registrar resumos de depuração sem expor credenciais, URLs pré-assinadas ou corpos.
  - [`WithMaxResponseBytes`](#withmaxresponsebytes): Define o limite máximo de bytes lidos de qualquer resposta HTTP da API Composio.
  - [`WithOrgAPIKey`](#withorgapikey): Configura a chave de organização enviada no cabeçalho x-org-api-key exclusivamente nas rotas administrativas de organização e projetos.
  - [`WithRetry`](#withretry): Define a política de novas tentativas automáticas para falhas temporárias em requisições somente leitura.
  - [`WithTimeout`](#withtimeout): Define o tempo limite por tentativa HTTP, cobrindo envio da requisição e leitura da resposta.
  - [`WithUserAPIKey`](#withuserapikey): Configura a chave de usuário enviada no cabeçalho x-user-api-key nas rotas de sessão e listagem de organizações.
  - [`WithUserAgent`](#withuseragent): Substitui o cabeçalho User-Agent padrão enviado pelo SDK.
- [Webhooks](#webhooks)
  - [`ParseWebhook`](#parsewebhook): Valida a assinatura Standard Webhooks (webhook-id, webhook-timestamp e webhook-signature) em tempo constante e decodifica o evento.
  - [`VerifyWebhook`](#verifywebhook): Verifica a assinatura HMAC-SHA256 e a janela de replay de um webhook da Composio sem decodificar o corpo.
  - [`WithWebhookClock`](#withwebhookclock): Substitui o relógio usado na validação da janela de timestamp dos webhooks Standard Webhooks.
  - [`WithWebhookTolerance`](#withwebhooktolerance): Ajusta a tolerância máxima de diferença de relógio na verificação de replay dos webhooks (padrão 5 minutos).
- [Funções auxiliares](#funções-auxiliares)
  - [`APIKeyHeader`](#apikeyheader): Cria um autenticador personalizado que envia uma chave de API em um cabeçalho HTTP nomeado.
  - [`DefaultRetryPolicy`](#defaultretrypolicy): Devolve a política padrão de novas tentativas para requisições somente leitura.
  - [`NewClient`](#newclient): Cria um cliente HTTP seguro para concorrência configurado para a API Composio v3.1.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente da API Composio lendo COMPOSIO_API_KEY, COMPOSIO_ORG_API_KEY, COMPOSIO_USER_API_KEY e opções de ambiente.
  - [`NewSecret`](#newsecret): Protege uma chave ou token dentro do tipo Secret, ocultando seu valor em logs, fmt e JSON.
  - [`NoRetry`](#noretry): Retorna uma política que executa apenas uma tentativa HTTP sem repetir em caso de falha.
  - [`Null`](#null): Cria um valor Nullable[T] marcado explicitamente como null na serialização JSON.
  - [`Some`](#some): Cria um valor Nullable[T] preenchido com um valor concreto para serialização JSON.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithAPIKey

Configura a chave de API de projeto enviada no cabeçalho x-api-key nas rotas compatíveis.

**Quando usar:** Use na maioria das chamadas de projeto (tools, toolkits, connected accounts, triggers e MCP).

```go
func WithAPIKey(key Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave de API protegida em Secret. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithAPIKey(composio.NewSecret("chave-ficticia"))
fmt.Println(opt != nil)
```

### WithAuth

Configura um autenticador personalizado para requisições do cliente.

**Quando usar:** Use apenas quando precisar substituir o esquema padrão de chaves da Composio.

```go
func WithAuth(auth Authenticator) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `auth` | `Authenticator` | Sim | Implementação de Authenticator aplicada às requisições do cliente. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithAuth(composio.APIKeyHeader("X-Key", composio.NewSecret("chave-ficticia")))
fmt.Println(opt != nil)
```

### WithBaseURL

Substitui a URL base da API Composio. Aceita apenas HTTPS, exceto em localhost/loopback para testes.

**Quando usar:** Use em testes locais com servidor falso ou ao passar por um proxy HTTPS próprio.

```go
func WithBaseURL(rawURL string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `rawURL` | `string` | Sim | URL base HTTPS da API (HTTP permitido apenas em loopback para testes). |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithBaseURL("https://backend.composio.dev")
fmt.Println(opt != nil)
```

### WithHTTPClient

Fornece um *http.Client base para o SDK clonar, preservando Transport e Jar sem alterar o cliente original.

**Quando usar:** Use quando precisar configurar proxy, TLS customizado ou pool de conexões.

```go
func WithHTTPClient(hc *http.Client) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hc` | `*http.Client` | Não | Cliente HTTP do Go clonado sem alterar o original. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithHTTPClient(&http.Client{})
fmt.Println(opt != nil)
```

### WithHeader

Adiciona um cabeçalho HTTP padrão enviado nas chamadas à API da Composio (nunca enviado em PutPresigned).

**Quando usar:** Use para enviar cabeçalhos extras de correlação ou observabilidade.

```go
func WithHeader(name, value string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP configurado. |
| `value` | `string` | Sim | Texto do valor do cabeçalho ou segredo. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithHeader("X-Trace-ID", "req-001")
fmt.Println(opt != nil)
```

### WithIdleTimeout

Define o tempo limite de inatividade durante transferências de corpo ou uploads.

**Quando usar:** Use para proteger uploads grandes contra conexões travadas sem encerrar transferências ativas.

```go
func WithIdleTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva do limite de tempo. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithIdleTimeout(30 * time.Second)
fmt.Println(opt != nil)
```

### WithLogger

Configura um *slog.Logger para registrar resumos de depuração sem expor credenciais, URLs pré-assinadas ou corpos.

**Quando usar:** Use para monitorar status HTTP, latência e novas tentativas durante diagnóstico.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Logger estruturado (*slog.Logger) que registra depuração sem expor segredos. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithLogger(slog.Default())
fmt.Println(opt != nil)
```

### WithMaxResponseBytes

Define o limite máximo de bytes lidos de qualquer resposta HTTP da API Composio.

**Quando usar:** Use para ajustar o limite de memória por resposta conforme o volume das consultas.

```go
func WithMaxResponseBytes(n int64) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int64` | Sim | Limite máximo positivo em bytes. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithMaxResponseBytes(10 << 20)
fmt.Println(opt != nil)
```

### WithOrgAPIKey

Configura a chave de organização enviada no cabeçalho x-org-api-key exclusivamente nas rotas administrativas de organização e projetos.

**Quando usar:** Use ao chamar rotas de Projects ou Org que exigem permissão de organização.

```go
func WithOrgAPIKey(key Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave de API protegida em Secret. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithOrgAPIKey(composio.NewSecret("org-chave-ficticia"))
fmt.Println(opt != nil)
```

### WithRetry

Define a política de novas tentativas automáticas para falhas temporárias em requisições somente leitura.

**Quando usar:** Use para ajustar tentativas e backoff. Escritas e execuções de ferramentas nunca repetem sozinhas.

```go
func WithRetry(policy RetryPolicy) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy.MaxAttempts` | `int` | Não | Total máximo de tentativas HTTP, incluindo a primeira. |
| `policy.MinDelay` | `time.Duration` | Não | Intervalo inicial de espera do backoff exponencial. |
| `policy.MaxDelay` | `time.Duration` | Não | Intervalo máximo de espera entre tentativas. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithRetry(composio.DefaultRetryPolicy())
fmt.Println(opt != nil)
```

### WithTimeout

Define o tempo limite por tentativa HTTP, cobrindo envio da requisição e leitura da resposta.

**Quando usar:** Use para ajustar o tempo de espera em execuções de ferramentas mais demoradas.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva do limite de tempo. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithTimeout(45 * time.Second)
fmt.Println(opt != nil)
```

### WithUserAPIKey

Configura a chave de usuário enviada no cabeçalho x-user-api-key nas rotas de sessão e listagem de organizações.

**Quando usar:** Use ao chamar Auth.SessionInfo ou Org.List.

```go
func WithUserAPIKey(key Secret) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `key` | `Secret` | Sim | Chave de API protegida em Secret. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithUserAPIKey(composio.NewSecret("user-chave-ficticia"))
fmt.Println(opt != nil)
```

### WithUserAgent

Substitui o cabeçalho User-Agent padrão enviado pelo SDK.

**Quando usar:** Use para identificar sua aplicação nos logs de acesso.

```go
func WithUserAgent(ua string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ua` | `string` | Sim | Texto válido para o cabeçalho User-Agent. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := composio.WithUserAgent("meu-agente/1.0")
fmt.Println(opt != nil)
```

## Webhooks

### ParseWebhook

Valida a assinatura Standard Webhooks (webhook-id, webhook-timestamp e webhook-signature) em tempo constante e decodifica o evento.

**Quando usar:** Use ao receber entregas de webhook da Composio, passando o corpo bruto, os cabeçalhos HTTP e o segredo (com ou sem prefixo whsec_).

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes da requisição enviada pelo webhook da Composio. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição (webhook-id, webhook-timestamp e webhook-signature). |
| `secret` | `Secret` | Sim | Segredo de assinatura do webhook (aceita prefixo whsec_ ou texto bruto), encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `(WebhookEvent, error)`. Envelope WebhookEvent validado com campos desconhecidos preservados em Extra.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Type` | `string` | Categoria ou classificação do item. |
| `Timestamp` | `time.Time` | Carimbo de data e hora do evento. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |

**Erros para tratar:**

- `ErrInvalidSignature`: Assinatura inválida ou timestamp fora da janela de tolerância. Rejeite com HTTP 401.
- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
ev, err := composio.ParseWebhook([]byte("{}"), r.Header, composio.NewSecret("whsec_ficticio"))
if err != nil {
	return err
}
fmt.Println(ev.Type)
```

### VerifyWebhook

Verifica a assinatura HMAC-SHA256 e a janela de replay de um webhook da Composio sem decodificar o corpo.

**Quando usar:** Use quando quiser apenas validar a autenticidade antes de encaminhar o payload para uma fila.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `payload` | `[]byte` | Sim | Corpo bruto em bytes da requisição enviada pelo webhook da Composio. |
| `header` | `http.Header` | Sim | Cabeçalhos HTTP da requisição (webhook-id, webhook-timestamp e webhook-signature). |
| `secret` | `Secret` | Sim | Segredo de assinatura do webhook (aceita prefixo whsec_ ou texto bruto), encapsulado em Secret. |
| `opts` | `...WebhookOption` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `error`. Nil se a assinatura for válida, ou ErrInvalidSignature em caso de falha.

**Erros para tratar:**

- `ErrInvalidSignature`: A assinatura ou o timestamp não passaram na verificação Standard Webhooks. Rejeite a entrega.
- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
if err := composio.VerifyWebhook([]byte("{}"), r.Header, composio.NewSecret("whsec_ficticio")); err != nil {
	return err
}
```

### WithWebhookClock

Substitui o relógio usado na validação da janela de timestamp dos webhooks Standard Webhooks.

**Quando usar:** Use em testes automatizados para validar assinaturas com timestamps fixos.

```go
func WithWebhookClock(now func() time.Time) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `now` | `func() time.Time` | Sim | Função de relógio usada para validar a janela de timestamp do webhook. |

**Retorno:** `WebhookOption`. WebhookOption para configurar VerifyWebhook ou ParseWebhook.

**Exemplo:**

```go
opt := composio.WithWebhookClock(time.Now)
fmt.Println(opt != nil)
```

### WithWebhookTolerance

Ajusta a tolerância máxima de diferença de relógio na verificação de replay dos webhooks (padrão 5 minutos).

**Quando usar:** Use quando precisar apertar ou ampliar a janela de aceitação de webhooks.

```go
func WithWebhookTolerance(d time.Duration) WebhookOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva do limite de tempo. |

**Retorno:** `WebhookOption`. WebhookOption para configurar VerifyWebhook ou ParseWebhook.

**Exemplo:**

```go
opt := composio.WithWebhookTolerance(2 * time.Minute)
fmt.Println(opt != nil)
```

## Funções auxiliares

### APIKeyHeader

Cria um autenticador personalizado que envia uma chave de API em um cabeçalho HTTP nomeado.

**Quando usar:** Use apenas quando precisar autenticar em um cabeçalho diferente dos três esquemas padrão da Composio.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome do cabeçalho HTTP configurado. |
| `key` | `Secret` | Sim | Chave de API protegida em Secret. |

**Retorno:** `Authenticator`. Autenticador pronto para passar em WithAuth.

**Exemplo:**

```go
auth := composio.APIKeyHeader("X-Custom-Key", composio.NewSecret("chave-ficticia"))
c, err := composio.NewClient(composio.WithAuth(auth))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### DefaultRetryPolicy

Devolve a política padrão de novas tentativas para requisições somente leitura.

**Quando usar:** Use como base ao personalizar ou restaurar o retry do cliente em WithRetry.

```go
func DefaultRetryPolicy() RetryPolicy
```

**Retorno:** `RetryPolicy`. Política RetryPolicy com os valores padrão de tentativas e backoff.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total máximo de tentativas HTTP, incluindo a primeira. |
| `MinDelay` | `time.Duration` | Intervalo inicial de espera do backoff exponencial. |
| `MaxDelay` | `time.Duration` | Intervalo máximo de espera entre tentativas. |

**Exemplo:**

```go
p := composio.DefaultRetryPolicy()
fmt.Println(p.MaxAttempts)
```

### NewClient

Cria um cliente HTTP seguro para concorrência configurado para a API Composio v3.1.

**Quando usar:** Use na inicialização da aplicação quando configurar chaves e opções diretamente em código.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para chamar todos os serviços, ou erro se alguma opção for inválida.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
c, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("chave-ficticia")))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente da API Composio lendo COMPOSIO_API_KEY, COMPOSIO_ORG_API_KEY, COMPOSIO_USER_API_KEY e opções de ambiente.

**Quando usar:** Use em servidores e workers que recebem as chaves da Composio por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais para ajustar o comportamento da operação. |

**Retorno:** `(*Client, error)`. Ponteiro para Client autenticado, ou ErrMissingCredentials se nenhuma chave estiver definida.

**Erros para tratar:**

- `ErrMissingCredentials`: Nenhuma variável COMPOSIO_*_API_KEY nem opção de chave foi informada. Configure ao menos uma chave válida.
- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
c, err := composio.NewClientFromEnv(composio.WithTimeout(20 * time.Second))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewSecret

Protege uma chave ou token dentro do tipo Secret, ocultando seu valor em logs, fmt e JSON.

**Quando usar:** Use sempre que manipular chaves de API, segredos de webhook ou credenciais de conexão.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Texto do valor do cabeçalho ou segredo. |

**Retorno:** `Secret`. Valor Secret mascarado automaticamente em saídas textuais.

**Exemplo:**

```go
sec := composio.NewSecret("chave-ficticia")
fmt.Println(sec)
```

### NoRetry

Retorna uma política que executa apenas uma tentativa HTTP sem repetir em caso de falha.

**Quando usar:** Use em WithRetry quando quiser falhar imediatamente ou controlar retries fora do SDK.

```go
func NoRetry() RetryPolicy
```

**Retorno:** `RetryPolicy`. Política RetryPolicy com MaxAttempts igual a 1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MaxAttempts` | `int` | Total máximo de tentativas HTTP, incluindo a primeira. |
| `MinDelay` | `time.Duration` | Intervalo inicial de espera do backoff exponencial. |
| `MaxDelay` | `time.Duration` | Intervalo máximo de espera entre tentativas. |

**Exemplo:**

```go
p := composio.NoRetry()
fmt.Println(p.MaxAttempts)
```

### Null

Cria um valor Nullable[T] marcado explicitamente como null na serialização JSON.

**Quando usar:** Use em requisições PATCH quando precisar limpar um campo opcional enviando null no JSON.

```go
func Null[T any]() Nullable[T]
```

**Retorno:** `Nullable[T]`. Valor Nullable[T] definido como null explícito.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `T` | Valor concreto armazenado quando o campo Nullable está preenchido e não nulo. |
| `Set` | `bool` | Indica se o campo Nullable foi explicitamente informado. |
| `Null` | `bool` | Indica se o campo Nullable foi definido explicitamente como null. |

**Exemplo:**

```go
v := composio.Null[string]()
fmt.Println(v.Set, v.Null)
```

### Some

Cria um valor Nullable[T] preenchido com um valor concreto para serialização JSON.

**Quando usar:** Use em requisições PATCH quando precisar definir um campo Nullable com um valor específico.

```go
func Some[T any](v T) Nullable[T]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `v` | `T` | Sim | Valor concreto armazenado em Nullable[T]. |

**Retorno:** `Nullable[T]`. Valor Nullable[T] marcado como presente e não nulo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `T` | Valor concreto armazenado quando o campo Nullable está preenchido e não nulo. |
| `Set` | `bool` | Indica se o campo Nullable foi explicitamente informado. |
| `Null` | `bool` | Indica se o campo Nullable foi definido explicitamente como null. |

**Exemplo:**

```go
v := composio.Some("novo-nome")
fmt.Println(v.Set, v.Value)
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultWebhookTolerance` | `-` | Janela máxima padrão de 5 minutos aceita na validação de timestamp contra ataques de replay em webhooks Standard Webhooks. |
| `HeaderAPIKey` | `"x-api-key"` | Cabeçalho HTTP x-api-key usado nas rotas de projeto da API Composio v3.1. |
| `HeaderOrgAPIKey` | `"x-org-api-key"` | Cabeçalho HTTP x-org-api-key usado nas rotas administrativas de organização e projetos. |
| `HeaderUserAPIKey` | `"x-user-api-key"` | Cabeçalho HTTP x-user-api-key usado nas rotas de sessão do usuário e listagem de organizações. |
| `WebhookHeaderID` | `"webhook-id"` | Cabeçalho HTTP webhook-id que identifica de forma única cada entrega de webhook para deduplicação. |
| `WebhookHeaderSignature` | `"webhook-signature"` | Cabeçalho HTTP webhook-signature que carrega as assinaturas HMAC-SHA256 no formato v1,<base64>. |
| `WebhookHeaderTimestamp` | `"webhook-timestamp"` | Cabeçalho HTTP webhook-timestamp com o instante Unix em segundos da assinatura do webhook. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrBadRequest` | A Composio recusou os dados enviados (HTTP 400). Revise campos obrigatórios, slugs e formato JSON antes de tentar de novo. |
| `ErrConflict` | Conflito de estado na Composio (HTTP 409), como recurso duplicado ou versão de configuração desatualizada. Consulte o recurso atual antes de repetir. |
| `ErrForbidden` | A chave usada não tem permissão para esta rota (HTTP 403). Confirme se está usando WithAPIKey, WithOrgAPIKey ou WithUserAPIKey conforme a rota. |
| `ErrInvalidSignature` | A assinatura Standard Webhooks não confere ou o timestamp está fora da janela de tolerância. Rejeite a requisição com HTTP 401. |
| `ErrMissingCredentials` | Nenhuma chave foi configurada nas variáveis COMPOSIO_* nem nas opções do cliente. Informe pelo menos uma chave de API válida. |
| `ErrNotFound` | O recurso solicitado não foi encontrado (HTTP 404). Verifique o slug, nanoID ou identificador da sessão. |
| `ErrProviderError` | A ferramenta falhou por erro retornado pelo provedor externo (Gmail, Slack, GitHub etc.). Inspecione ToolExecutionError.ProviderCode e ProviderStatus. |
| `ErrRateLimited` | Limite de requisições atingido (HTTP 429, incluindo limite de app gerenciado código 7800). Aguarde APIError.RetryAfter antes de chamar de novo. |
| `ErrResponseTooLarge` | A resposta HTTP excedeu o limite configurado em WithMaxResponseBytes. Reduza o tamanho da página ou ajuste o limite. |
| `ErrServer` | Erro interno ou instabilidade temporária na plataforma Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência. |
| `ErrToolExecution` | A execução de ferramenta retornou HTTP 200 com successful igual a false. Inspecione ToolExecutionError.Source, Message e LogID. |
| `ErrUnauthorized` | Chave de API ausente, revogada ou inválida para o esquema da rota (HTTP 401). Verifique a chave configurada. |
| `ErrWriteResponseUnreadable` | A Composio aceitou a operação de escrita ou execução com HTTP 2xx, mas o corpo não pôde ser lido. Confira o estado antes de repetir. |

