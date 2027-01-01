# Inboxes (Chatwoot SDK para Go)

Cria, configura, lista e atualiza caixas de entrada (canais de atendimento) e seus agentes ou bots.

### Inboxes.AddMembers

Adiciona agentes a uma caixa de entrada para que passem a visualizar e atender as conversas dela. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao integrar um novo agente ou montar uma equipe de plantão que precisa ganhar acesso imediato a uma caixa de entrada.

**Rota da API:** `POST /api/v1/accounts/{account_id}/inbox_members`

```go
func (s *InboxesService) AddMembers(ctx context.Context, accountID int64, in InboxMembersRequest) ([]Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.InboxID` | `int64` | Sim | Identificador numérico da caixa de entrada que receberá os novos membros. |
| `in.UserIDs` | `[]int64` | Sim | Lista de identificadores numéricos dos agentes que serão adicionados à caixa de entrada. |

**Retorno:** `([]Agent, *Response, error)`. Devolve a lista atualizada de agentes vinculados à caixa de entrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário ou agente na conta. |
| `AccountID` | `int64` | Número que identifica a conta à qual o agente pertence. |
| `Name` | `string` | Nome completo do agente cadastrado na plataforma. |
| `AvailableName` | `string` | Nome público exibido aos clientes durante as conversas. |
| `Email` | `string` | Endereço de e-mail usado pelo agente para acesso e notificações. |
| `Role` | `AgentRole` | Nível de permissão do agente na conta ("agent" para atendente ou "administrator" para administrador). |
| `AvailabilityStatus` | `AvailabilityStatus` | Situação atual de disponibilidade do agente no atendimento ("online", "busy" ou "offline"). |
| `AutoOffline` | `bool` | Indica se o sistema deve colocar o agente como offline automaticamente quando ele fica ausente. |
| `Confirmed` | `bool` | Indica se o agente já confirmou o próprio endereço de e-mail. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil exibida para o agente. |
| `CustomRoleID` | `*int64` | Identificador da função corporativa personalizada atribuída ao agente, quando existe. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
members, _, err := client.Inboxes.AddMembers(ctx, 1, chatwoot.InboxMembersRequest{
	InboxID: 10,
	UserIDs: []int64{42, 43},
})
if err != nil {
	return err
}
_ = members
```

### Inboxes.Create

Cria uma nova caixa de entrada na conta, podendo configurar canais como chat no site, API, email, WhatsApp, SMS, Telegram ou LINE. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao abrir um novo canal de atendimento na conta, como um widget no site ou uma integração via API própria.

**Rota da API:** `POST /api/v1/accounts/{account_id}/inboxes`

```go
func (s *InboxesService) Create(ctx context.Context, accountID int64, in InboxCreate) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.Name` | `string` | Sim | Nome de exibição da caixa de entrada no painel da conta. |
| `in.Avatar` | `*string` | Não | Endereço da imagem ou conteúdo em base64 usado como foto da caixa de entrada. |
| `in.GreetingEnabled` | `*bool` | Não | Quando verdadeiro, envia a mensagem automática de boas-vindas configurada na caixa de entrada. |
| `in.GreetingMessage` | `*string` | Não | Texto da mensagem automática de boas-vindas exibida ao iniciar uma conversa. |
| `in.WorkingHoursEnabled` | `*bool` | Não | Quando verdadeiro, ativa o controle de horário de atendimento configurado na caixa de entrada. |
| `in.EnableEmailCollect` | `*bool` | Não | Quando verdadeiro, solicita o email do visitante antes ou durante o atendimento no chat. |
| `in.CSATSurveyEnabled` | `*bool` | Não | Quando verdadeiro, envia automaticamente a pesquisa de satisfação ao cliente quando a conversa é resolvida. |
| `in.CSATConfig.DisplayType` | `string` | Não | Formato visual da pesquisa de satisfação, como emoji ou estrelas (star). |
| `in.CSATConfig.Message` | `string` | Não | Texto de convite exibido ao cliente junto com a pesquisa de satisfação. |
| `in.CSATConfig.ButtonText` | `string` | Não | Texto exibido no botão de ação da pesquisa de satisfação enviada ao cliente. |
| `in.CSATConfig.Language` | `string` | Não | Código do idioma usado nos textos da pesquisa de satisfação. |
| `in.CSATConfig.ResponseWindowDays` | `*int` | Não | Quantidade de dias em que o cliente ainda consegue responder à pesquisa de satisfação. |
| `in.CSATConfig.SurveyRules.Operator` | `string` | Não | Operador usado para avaliar a regra que decide quais conversas recebem a pesquisa de satisfação (por exemplo, contains). |
| `in.CSATConfig.SurveyRules.Values` | `[]string` | Não | Lista de etiquetas ou valores comparados pelo operador para decidir se a pesquisa de satisfação será enviada. |
| `in.EnableAutoAssignment` | `*bool` | Não | Quando verdadeiro, distribui automaticamente as conversas recebidas entre os agentes da caixa de entrada. |
| `in.AllowMessagesAfterResolved` | `*bool` | Não | Quando verdadeiro, permite que o cliente volte a responder depois que a conversa foi marcada como resolvida. |
| `in.LockToSingleConversation` | `*bool` | Não | Quando verdadeiro, mantém o cliente restrito a uma única conversa aberta por vez nessa caixa de entrada. |
| `in.OutOfOfficeMessage` | `*string` | Não | Mensagem automática enviada quando o cliente escreve fora do horário de atendimento. |
| `in.BusinessName` | `*string` | Não | Nome comercial da empresa exibido para os clientes nessa caixa de entrada. |
| `in.SenderNameType` | `*string` | Não | Define como o nome do remetente aparece para o cliente, em estilo amigável (friendly) ou profissional (professional). |
| `in.PortalID` | `*int64` | Não | Identificador numérico do portal de Central de Ajuda vinculado à caixa de entrada. |
| `in.Timezone` | `*string` | Não | Fuso horário IANA da caixa de entrada (por exemplo, America/Sao_Paulo), usado no horário de atendimento. |
| `in.Channel.Type` | `string` | Não | Tipo de canal da caixa de entrada (por exemplo, web_widget, api, email, line, telegram, whatsapp ou sms). |
| `in.Channel.WebsiteURL` | `*string` | Não | Endereço do site onde o widget de chat será instalado. |
| `in.Channel.WelcomeTitle` | `*string` | Não | Título principal de boas-vindas exibido no topo do chat do site. |
| `in.Channel.WelcomeTagline` | `*string` | Não | Subtítulo de boas-vindas exibido no topo do chat do site. |
| `in.Channel.WidgetColor` | `*string` | Não | Cor principal do widget de chat do site em código hexadecimal. |
| `in.Channel.AllowedDomains` | `*string` | Não | Lista de domínios de site autorizados a carregar o chat da caixa de entrada de website. |
| `in.Channel.ContinuityViaEmail` | `*bool` | Não | Quando verdadeiro, permite continuar por email conversas iniciadas no chat do site. |
| `in.Channel.PreChatFormEnabled` | `*bool` | Não | Quando verdadeiro, exibe um formulário antes do início do chat no site para coletar dados do visitante. |
| `in.Channel.PreChatFormOptions` | `map[string]any` | Não | Configuração dos campos e textos exibidos no formulário pré-chat do site. |
| `in.Channel.ReplyTime` | `*string` | Não | Rótulo de tempo estimado de resposta exibido no chat do site. |
| `in.Channel.SelectedFeatureFlags` | `[]string` | Não | Lista de recursos opcionais ativados no chat do site. |
| `in.Channel.HMACMandatory` | `*bool` | Não | Quando verdadeiro, exige validação criptográfica HMAC para confirmar a identidade do contato em canais de site ou API. |
| `in.Channel.WebhookURL` | `*string` | Não | Endereço HTTP de retorno chamado pelo Chatwoot em caixas de entrada do tipo API. |
| `in.Channel.AdditionalAttributes` | `map[string]any` | Não | Mapa de atributos extras específicos do canal escolhido. |
| `in.Channel.Email` | `*string` | Não | Endereço de email conectado à caixa de entrada de canal de email. |
| `in.Channel.Provider` | `*string` | Não | Identificador do provedor do canal (por exemplo, whatsapp_cloud ou microsoft). |
| `in.Channel.IMAPEnabled` | `*bool` | Não | Quando verdadeiro, liga a leitura periódica de emails recebidos via IMAP. |
| `in.Channel.IMAPAddress` | `*string` | Não | Endereço do servidor IMAP usado para buscar emails recebidos. |
| `in.Channel.IMAPPort` | `*int` | Não | Número da porta TCP usada para conectar ao servidor IMAP. |
| `in.Channel.IMAPLogin` | `*string` | Não | Nome de usuário usado para autenticar no servidor IMAP. |
| `in.Channel.IMAPPassword` | `Secret` | Não | Senha secreta da conta usada para autenticar no servidor IMAP. |
| `in.Channel.IMAPEnableSSL` | `*bool` | Não | Quando verdadeiro, ativa criptografia SSL/TLS na conexão com o servidor IMAP. |
| `in.Channel.IMAPAuthentication` | `*string` | Não | Método de autenticação usado na conexão com o servidor IMAP. |
| `in.Channel.SMTPEnabled` | `*bool` | Não | Quando verdadeiro, ativa o envio de emails de resposta pelo servidor SMTP configurado. |
| `in.Channel.SMTPAddress` | `*string` | Não | Endereço do servidor SMTP usado para enviar emails de resposta. |
| `in.Channel.SMTPPort` | `*int` | Não | Número da porta TCP usada para conectar ao servidor SMTP. |
| `in.Channel.SMTPLogin` | `*string` | Não | Nome de usuário usado para autenticar no servidor SMTP. |
| `in.Channel.SMTPPassword` | `Secret` | Não | Senha secreta da conta usada para autenticar no servidor SMTP. |
| `in.Channel.SMTPDomain` | `*string` | Não | Domínio informado pelo servidor na negociação HELO/EHLO do protocolo SMTP. |
| `in.Channel.SMTPEnableStartTLSAuto` | `*bool` | Não | Quando verdadeiro, negocia criptografia STARTTLS automaticamente na conexão SMTP quando o servidor oferece suporte. |
| `in.Channel.SMTPEnableSSLTLS` | `*bool` | Não | Quando verdadeiro, usa criptografia SSL/TLS implícita desde o início da conexão SMTP. |
| `in.Channel.SMTPOpenSSLVerifyMode` | `*string` | Não | Modo de verificação de certificado TLS usado pelo OpenSSL na conexão SMTP. |
| `in.Channel.SMTPAuthentication` | `*string` | Não | Método de autenticação usado na conexão com o servidor SMTP. |
| `in.Channel.VerifiedForSending` | `*bool` | Não | Quando verdadeiro, indica que o endereço de email do canal já foi verificado para enviar mensagens. |
| `in.Channel.LineChannelID` | `*string` | Não | Identificador do canal fornecido pelo LINE para conectar a caixa de entrada. |
| `in.Channel.LineChannelSecret` | `Secret` | Não | Chave secreta do canal LINE usada para autenticar a integração. |
| `in.Channel.LineChannelToken` | `Secret` | Não | Token secreto de acesso do canal LINE usado para enviar e receber mensagens. |
| `in.Channel.BotToken` | `Secret` | Não | Token secreto do bot do Telegram usado para receber e enviar mensagens nesse canal. |
| `in.Channel.PhoneNumber` | `*string` | Não | Número de telefone em formato internacional E.164 usado em canais de WhatsApp ou SMS. |
| `in.Channel.ProviderConfig.APIKey` | `Secret` | Não | Chave secreta de API do provedor (como WhatsApp Cloud ou 360dialog) para autenticar envios. |
| `in.Channel.ProviderConfig.AppSecret` | `Secret` | Não | Chave secreta do aplicativo na Meta usada para conferir a assinatura dos webhooks recebidos. |
| `in.Channel.ProviderConfig.BusinessAccountID` | `string` | Não | Identificador da conta comercial do WhatsApp (WABA) na Meta. |
| `in.Channel.ProviderConfig.PhoneNumberID` | `string` | Não | Identificador numérico do telefone configurado na API do WhatsApp Cloud. |
| `in.Channel.ProviderConfig.AccountID` | `string` | Não | Identificador da conta no provedor de SMS Bandwidth. |
| `in.Channel.ProviderConfig.ApplicationID` | `string` | Não | Identificador da aplicação cadastrada no provedor de SMS Bandwidth. |
| `in.Channel.ProviderConfig.ClientID` | `string` | Não | Identificador público do cliente OAuth no provedor de SMS Bandwidth. |
| `in.Channel.ProviderConfig.ClientSecret` | `Secret` | Não | Segredo do cliente OAuth no provedor de SMS Bandwidth. |

**Retorno:** `(Inbox, *Response, error)`. Devolve a caixa de entrada criada com suas configurações e credenciais públicas, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica esta caixa de entrada na conta do Chatwoot. |
| `Name` | `string` | Nome da caixa de entrada exibido para a equipe no painel do Chatwoot. |
| `ChannelID` | `int64` | Número que identifica o registro técnico interno do canal vinculado a esta caixa de entrada. |
| `ChannelType` | `string` | Tipo de canal no formato interno do Chatwoot, como "Channel::Whatsapp" ou "Channel::Api". |
| `AvatarURL` | `string` | Endereço da imagem exibida como foto ou ícone desta caixa de entrada. |
| `GreetingEnabled` | `bool` | Indica se o envio automático da mensagem de boas-vindas está ligado. |
| `GreetingMessage` | `string` | Texto enviado automaticamente ao cliente assim que ele inicia uma nova conversa. |
| `WorkingHoursEnabled` | `bool` | Indica se o controle de horário de funcionamento está ativado nesta caixa de entrada. |
| `WorkingHours` | `[]WorkingHour` | Lista com os dias da semana e os horários de abertura e fechamento configurados para o atendimento. |
| `Timezone` | `string` | Fuso horário usado para calcular o horário de funcionamento desta caixa de entrada, como "America/Sao_Paulo". |
| `EnableEmailCollect` | `bool` | Indica se o chat do site pede o e-mail do visitante antes ou durante o atendimento para continuar a conversa depois. |
| `CSATSurveyEnabled` | `bool` | Indica se a pesquisa de satisfação (CSAT) é enviada automaticamente quando a conversa é resolvida. |
| `Email` | `string` | Endereço de e-mail associado quando a caixa de entrada é do tipo e-mail. |
| `PhoneNumber` | `string` | Número de telefone conectado em canais de WhatsApp, SMS ou Twilio. |
| `Provider` | `string` | Identificador do provedor técnico que opera o canal, como "whatsapp_cloud". |
| `EnableAutoAssignment` | `bool` | Indica se novas conversas são distribuídas automaticamente entre os agentes disponíveis. |
| `AutoAssignmentConfig` | `json.RawMessage` | Configurações brutas em JSON que definem como a distribuição automática escolhe o agente para novas conversas. |
| `AllowMessagesAfterResolved` | `bool` | Indica se o cliente pode continuar enviando mensagens na mesma conversa depois que ela já foi marcada como resolvida. |
| `LockToSingleConversation` | `bool` | Quando verdadeiro, impede o cliente de abrir várias conversas ao mesmo tempo e mantém tudo em uma única conversa aberta. |
| `OutOfOfficeMessage` | `string` | Texto automático enviado ao cliente quando ele manda mensagem fora do horário de funcionamento. |
| `SenderNameType` | `string` | Define se o nome exibido ao cliente nas respostas será o nome amigável do agente ou o nome comercial da empresa. |
| `BusinessName` | `string` | Nome comercial da empresa exibido para os clientes neste canal. |
| `BusinessID` | `string` | Código externo da conta comercial no provedor do canal, como o identificador de empresa da Meta no WhatsApp. |
| `BotName` | `string` | Nome público exibido para o robô de atendimento vinculado à caixa de entrada, quando existe. |
| `BrandedEmailLayout` | `json.RawMessage` | Identificador ou objeto JSON com o modelo visual personalizado usado nos e-mails enviados por este canal. |
| `CallbackWebhookURL` | `string` | Endereço de webhook para onde o Chatwoot envia notificações de retorno deste canal ou integração de API. |
| `WebhookURL` | `string` | Endereço HTTP configurado em caixas de entrada do tipo API para receber eventos de saída. |
| `InboxIdentifier` | `string` | Código público desta caixa de entrada usado nas rotas da Client API (API pública do cliente). |
| `HMACMandatory` | `bool` | Indica se o canal exige verificação criptográfica (HMAC) para confirmar que o cliente é realmente quem diz ser na API pública. |
| `HMACToken` | `Secret` | Chave secreta usada para gerar e validar a assinatura HMAC de identidade do cliente na API pública (protegida como Secret para não vazar em logs). |
| `WebsiteToken` | `string` | Código público embutido no script do widget de site para identificar o canal (é público por natureza, não é senha). |
| `WebsiteURL` | `string` | Endereço do site onde o widget de chat desta caixa de entrada está configurado para rodar. |
| `WebWidgetScript` | `string` | Trecho de código HTML pronto para colar no site e carregar o botão de chat desta caixa de entrada. |
| `WelcomeTitle` | `string` | Título principal exibido na abertura do widget de chat do site. |
| `WelcomeTagline` | `string` | Subtítulo exibido logo abaixo do título de boas-vindas no widget de chat do site. |
| `WidgetColor` | `string` | Cor principal do widget de chat no site, em formato hexadecimal (por exemplo, "#1f93ff"). |
| `ReplyTime` | `string` | Texto exibido no widget do site informando ao visitante o tempo médio esperado de resposta. |
| `SelectedFeatureFlags` | `[]string` | Lista de recursos ativados especificamente no widget de site desta caixa de entrada. |
| `InstagramID` | `string` | Identificador da conta do Instagram conectada a esta caixa de entrada. |
| `LineChannelID` | `string` | Identificador do canal do aplicativo LINE conectado a esta caixa de entrada. |
| `Medium` | `string` | Meio usado na integração com a Twilio, podendo ser "sms" ou "whatsapp". |
| `MessagingServiceSID` | `string` | Código identificador do Messaging Service na conta da Twilio usada por este canal. |
| `PageID` | `string` | Identificador da página do Facebook vinculada a esta caixa de entrada. |
| `ProfileID` | `string` | Identificador do perfil do Twitter/X conectado a esta caixa de entrada. |
| `ProviderName` | `string` | Nome do provedor externo de mensageria usado pelo canal. |
| `PortalID` | `*int64` | Número identificador do portal de Central de Ajuda vinculado a esta caixa de entrada, quando houver. |
| `CSATConfig` | `*CSATConfig` | Configurações detalhadas da pesquisa de satisfação (CSAT) enviada ao fim do atendimento. |
| `AdditionalAttributes` | `map[string]any` | Mapa com configurações extras que variam conforme o tipo de canal conectado. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
webhookURL := "https://app.example.com/chatwoot-inbox"
inbox, _, err := client.Inboxes.Create(ctx, 1, chatwoot.InboxCreate{
	Name: "Atendimento API",
	Channel: &chatwoot.InboxChannelConfig{
		Type:       "api",
		WebhookURL: &webhookURL,
	},
})
if err != nil {
	return err
}
_ = inbox
```

### Inboxes.Get

Consulta as configurações detalhadas de uma caixa de entrada específica da conta.

**Quando usar:** Para inspecionar horário de funcionamento, saudação ou token de um canal já cadastrado antes de exibir ou alterar ajustes.

**Rota da API:** `GET /api/v1/accounts/{account_id}/inboxes/{id}`

```go
func (s *InboxesService) Get(ctx context.Context, accountID, inboxID int64) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `inboxID` | `int64` | Sim | Identificador numérico da caixa de entrada que você quer consultar. |

**Retorno:** `(Inbox, *Response, error)`. Devolve os dados completos da caixa de entrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica esta caixa de entrada na conta do Chatwoot. |
| `Name` | `string` | Nome da caixa de entrada exibido para a equipe no painel do Chatwoot. |
| `ChannelID` | `int64` | Número que identifica o registro técnico interno do canal vinculado a esta caixa de entrada. |
| `ChannelType` | `string` | Tipo de canal no formato interno do Chatwoot, como "Channel::Whatsapp" ou "Channel::Api". |
| `AvatarURL` | `string` | Endereço da imagem exibida como foto ou ícone desta caixa de entrada. |
| `GreetingEnabled` | `bool` | Indica se o envio automático da mensagem de boas-vindas está ligado. |
| `GreetingMessage` | `string` | Texto enviado automaticamente ao cliente assim que ele inicia uma nova conversa. |
| `WorkingHoursEnabled` | `bool` | Indica se o controle de horário de funcionamento está ativado nesta caixa de entrada. |
| `WorkingHours` | `[]WorkingHour` | Lista com os dias da semana e os horários de abertura e fechamento configurados para o atendimento. |
| `Timezone` | `string` | Fuso horário usado para calcular o horário de funcionamento desta caixa de entrada, como "America/Sao_Paulo". |
| `EnableEmailCollect` | `bool` | Indica se o chat do site pede o e-mail do visitante antes ou durante o atendimento para continuar a conversa depois. |
| `CSATSurveyEnabled` | `bool` | Indica se a pesquisa de satisfação (CSAT) é enviada automaticamente quando a conversa é resolvida. |
| `Email` | `string` | Endereço de e-mail associado quando a caixa de entrada é do tipo e-mail. |
| `PhoneNumber` | `string` | Número de telefone conectado em canais de WhatsApp, SMS ou Twilio. |
| `Provider` | `string` | Identificador do provedor técnico que opera o canal, como "whatsapp_cloud". |
| `EnableAutoAssignment` | `bool` | Indica se novas conversas são distribuídas automaticamente entre os agentes disponíveis. |
| `AutoAssignmentConfig` | `json.RawMessage` | Configurações brutas em JSON que definem como a distribuição automática escolhe o agente para novas conversas. |
| `AllowMessagesAfterResolved` | `bool` | Indica se o cliente pode continuar enviando mensagens na mesma conversa depois que ela já foi marcada como resolvida. |
| `LockToSingleConversation` | `bool` | Quando verdadeiro, impede o cliente de abrir várias conversas ao mesmo tempo e mantém tudo em uma única conversa aberta. |
| `OutOfOfficeMessage` | `string` | Texto automático enviado ao cliente quando ele manda mensagem fora do horário de funcionamento. |
| `SenderNameType` | `string` | Define se o nome exibido ao cliente nas respostas será o nome amigável do agente ou o nome comercial da empresa. |
| `BusinessName` | `string` | Nome comercial da empresa exibido para os clientes neste canal. |
| `BusinessID` | `string` | Código externo da conta comercial no provedor do canal, como o identificador de empresa da Meta no WhatsApp. |
| `BotName` | `string` | Nome público exibido para o robô de atendimento vinculado à caixa de entrada, quando existe. |
| `BrandedEmailLayout` | `json.RawMessage` | Identificador ou objeto JSON com o modelo visual personalizado usado nos e-mails enviados por este canal. |
| `CallbackWebhookURL` | `string` | Endereço de webhook para onde o Chatwoot envia notificações de retorno deste canal ou integração de API. |
| `WebhookURL` | `string` | Endereço HTTP configurado em caixas de entrada do tipo API para receber eventos de saída. |
| `InboxIdentifier` | `string` | Código público desta caixa de entrada usado nas rotas da Client API (API pública do cliente). |
| `HMACMandatory` | `bool` | Indica se o canal exige verificação criptográfica (HMAC) para confirmar que o cliente é realmente quem diz ser na API pública. |
| `HMACToken` | `Secret` | Chave secreta usada para gerar e validar a assinatura HMAC de identidade do cliente na API pública (protegida como Secret para não vazar em logs). |
| `WebsiteToken` | `string` | Código público embutido no script do widget de site para identificar o canal (é público por natureza, não é senha). |
| `WebsiteURL` | `string` | Endereço do site onde o widget de chat desta caixa de entrada está configurado para rodar. |
| `WebWidgetScript` | `string` | Trecho de código HTML pronto para colar no site e carregar o botão de chat desta caixa de entrada. |
| `WelcomeTitle` | `string` | Título principal exibido na abertura do widget de chat do site. |
| `WelcomeTagline` | `string` | Subtítulo exibido logo abaixo do título de boas-vindas no widget de chat do site. |
| `WidgetColor` | `string` | Cor principal do widget de chat no site, em formato hexadecimal (por exemplo, "#1f93ff"). |
| `ReplyTime` | `string` | Texto exibido no widget do site informando ao visitante o tempo médio esperado de resposta. |
| `SelectedFeatureFlags` | `[]string` | Lista de recursos ativados especificamente no widget de site desta caixa de entrada. |
| `InstagramID` | `string` | Identificador da conta do Instagram conectada a esta caixa de entrada. |
| `LineChannelID` | `string` | Identificador do canal do aplicativo LINE conectado a esta caixa de entrada. |
| `Medium` | `string` | Meio usado na integração com a Twilio, podendo ser "sms" ou "whatsapp". |
| `MessagingServiceSID` | `string` | Código identificador do Messaging Service na conta da Twilio usada por este canal. |
| `PageID` | `string` | Identificador da página do Facebook vinculada a esta caixa de entrada. |
| `ProfileID` | `string` | Identificador do perfil do Twitter/X conectado a esta caixa de entrada. |
| `ProviderName` | `string` | Nome do provedor externo de mensageria usado pelo canal. |
| `PortalID` | `*int64` | Número identificador do portal de Central de Ajuda vinculado a esta caixa de entrada, quando houver. |
| `CSATConfig` | `*CSATConfig` | Configurações detalhadas da pesquisa de satisfação (CSAT) enviada ao fim do atendimento. |
| `AdditionalAttributes` | `map[string]any` | Mapa com configurações extras que variam conforme o tipo de canal conectado. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
inbox, _, err := client.Inboxes.Get(ctx, 1, 10)
if err != nil {
	return err
}
_ = inbox
```

### Inboxes.GetAgentBot

Consulta qual bot de atendimento está vinculado atualmente a uma caixa de entrada, caso exista algum.

**Quando usar:** Quando você precisa confirmar se já existe um bot respondendo automaticamente em determinado canal.

**Rota da API:** `GET /api/v1/accounts/{account_id}/inboxes/{id}/agent_bot`

```go
func (s *InboxesService) GetAgentBot(ctx context.Context, accountID, inboxID int64) (*AgentBot, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `inboxID` | `int64` | Sim | Identificador numérico da caixa de entrada onde o bot vinculado será consultado. |

**Retorno:** `(*AgentBot, *Response, error)`. Devolve o ponteiro para o bot vinculado (ou nil quando não há bot), a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o robô de atendimento. |
| `Name` | `string` | Nome de exibição do robô no painel e nas conversas. |
| `Description` | `string` | Texto que explica a finalidade e o comportamento do robô. |
| `OutgoingURL` | `string` | Endereço web (webhook) para o qual o Chatwoot envia os eventos do robô. |
| `AccountID` | `*int64` | Identificador da conta dona do robô, quando ele é restrito a uma conta específica. |
| `AccessToken` | `Secret` | Token secreto de autenticação do robô na API, quando devolvido pelo servidor. |
| `BotType` | `string` | Texto que identifica o tipo de implementação usada pelo robô. |
| `BotConfig` | `map[string]any` | Mapa opcional com parâmetros específicos da implementação do robô. |
| `Thumbnail` | `string` | Endereço web (URL) da imagem de avatar usada pelo robô. |
| `SystemBot` | `bool` | Indica se o robô é gerenciado internamente pelo próprio sistema. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
bot, _, err := client.Inboxes.GetAgentBot(ctx, 1, 10)
if err != nil {
	return err
}
_ = bot
```

### Inboxes.GetBrandedEmailLayout

Obtém a configuração atual de layout de email personalizado com a marca da conta.

**Quando usar:** Antes de editar a aparência dos emails enviados pela conta, para ler a configuração de marca vigente.

**Rota da API:** `GET /api/v1/accounts/{account_id}/branded_email_layout`

```go
func (s *InboxesService) GetBrandedEmailLayout(ctx context.Context, accountID int64) (BrandedEmailLayout, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `(BrandedEmailLayout, *Response, error)`. Devolve os dados do layout de email personalizado da conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BrandedEmailLayout` | `json.RawMessage` | Objeto JSON aninhado retornado quando o servidor envia a configuração encapsulada em uma chave interna. |
| `Enabled` | `*bool` | Indica se o layout personalizado de e-mail está ativo na conta. |
| `LogoURL` | `string` | Endereço web (URL) da imagem do logotipo exibido no layout de e-mail. |
| `BrandName` | `string` | Nome da marca exibido no cabeçalho ou assinatura do layout de e-mail. |
| `FooterText` | `string` | Texto opcional exibido no rodapé dos e-mails enviados. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
layout, _, err := client.Inboxes.GetBrandedEmailLayout(ctx, 1)
if err != nil {
	return err
}
_ = layout
```

### Inboxes.List

Lista todas as caixas de entrada configuradas na conta.

**Quando usar:** Para montar seletores de canais em painéis internos ou mapear os IDs de todas as caixas de entrada da conta.

**Rota da API:** `GET /api/v1/accounts/{account_id}/inboxes`

```go
func (s *InboxesService) List(ctx context.Context, accountID int64) ([]Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]Inbox, *Response, error)`. Devolve a lista de caixas de entrada da conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica esta caixa de entrada na conta do Chatwoot. |
| `Name` | `string` | Nome da caixa de entrada exibido para a equipe no painel do Chatwoot. |
| `ChannelID` | `int64` | Número que identifica o registro técnico interno do canal vinculado a esta caixa de entrada. |
| `ChannelType` | `string` | Tipo de canal no formato interno do Chatwoot, como "Channel::Whatsapp" ou "Channel::Api". |
| `AvatarURL` | `string` | Endereço da imagem exibida como foto ou ícone desta caixa de entrada. |
| `GreetingEnabled` | `bool` | Indica se o envio automático da mensagem de boas-vindas está ligado. |
| `GreetingMessage` | `string` | Texto enviado automaticamente ao cliente assim que ele inicia uma nova conversa. |
| `WorkingHoursEnabled` | `bool` | Indica se o controle de horário de funcionamento está ativado nesta caixa de entrada. |
| `WorkingHours` | `[]WorkingHour` | Lista com os dias da semana e os horários de abertura e fechamento configurados para o atendimento. |
| `Timezone` | `string` | Fuso horário usado para calcular o horário de funcionamento desta caixa de entrada, como "America/Sao_Paulo". |
| `EnableEmailCollect` | `bool` | Indica se o chat do site pede o e-mail do visitante antes ou durante o atendimento para continuar a conversa depois. |
| `CSATSurveyEnabled` | `bool` | Indica se a pesquisa de satisfação (CSAT) é enviada automaticamente quando a conversa é resolvida. |
| `Email` | `string` | Endereço de e-mail associado quando a caixa de entrada é do tipo e-mail. |
| `PhoneNumber` | `string` | Número de telefone conectado em canais de WhatsApp, SMS ou Twilio. |
| `Provider` | `string` | Identificador do provedor técnico que opera o canal, como "whatsapp_cloud". |
| `EnableAutoAssignment` | `bool` | Indica se novas conversas são distribuídas automaticamente entre os agentes disponíveis. |
| `AutoAssignmentConfig` | `json.RawMessage` | Configurações brutas em JSON que definem como a distribuição automática escolhe o agente para novas conversas. |
| `AllowMessagesAfterResolved` | `bool` | Indica se o cliente pode continuar enviando mensagens na mesma conversa depois que ela já foi marcada como resolvida. |
| `LockToSingleConversation` | `bool` | Quando verdadeiro, impede o cliente de abrir várias conversas ao mesmo tempo e mantém tudo em uma única conversa aberta. |
| `OutOfOfficeMessage` | `string` | Texto automático enviado ao cliente quando ele manda mensagem fora do horário de funcionamento. |
| `SenderNameType` | `string` | Define se o nome exibido ao cliente nas respostas será o nome amigável do agente ou o nome comercial da empresa. |
| `BusinessName` | `string` | Nome comercial da empresa exibido para os clientes neste canal. |
| `BusinessID` | `string` | Código externo da conta comercial no provedor do canal, como o identificador de empresa da Meta no WhatsApp. |
| `BotName` | `string` | Nome público exibido para o robô de atendimento vinculado à caixa de entrada, quando existe. |
| `BrandedEmailLayout` | `json.RawMessage` | Identificador ou objeto JSON com o modelo visual personalizado usado nos e-mails enviados por este canal. |
| `CallbackWebhookURL` | `string` | Endereço de webhook para onde o Chatwoot envia notificações de retorno deste canal ou integração de API. |
| `WebhookURL` | `string` | Endereço HTTP configurado em caixas de entrada do tipo API para receber eventos de saída. |
| `InboxIdentifier` | `string` | Código público desta caixa de entrada usado nas rotas da Client API (API pública do cliente). |
| `HMACMandatory` | `bool` | Indica se o canal exige verificação criptográfica (HMAC) para confirmar que o cliente é realmente quem diz ser na API pública. |
| `HMACToken` | `Secret` | Chave secreta usada para gerar e validar a assinatura HMAC de identidade do cliente na API pública (protegida como Secret para não vazar em logs). |
| `WebsiteToken` | `string` | Código público embutido no script do widget de site para identificar o canal (é público por natureza, não é senha). |
| `WebsiteURL` | `string` | Endereço do site onde o widget de chat desta caixa de entrada está configurado para rodar. |
| `WebWidgetScript` | `string` | Trecho de código HTML pronto para colar no site e carregar o botão de chat desta caixa de entrada. |
| `WelcomeTitle` | `string` | Título principal exibido na abertura do widget de chat do site. |
| `WelcomeTagline` | `string` | Subtítulo exibido logo abaixo do título de boas-vindas no widget de chat do site. |
| `WidgetColor` | `string` | Cor principal do widget de chat no site, em formato hexadecimal (por exemplo, "#1f93ff"). |
| `ReplyTime` | `string` | Texto exibido no widget do site informando ao visitante o tempo médio esperado de resposta. |
| `SelectedFeatureFlags` | `[]string` | Lista de recursos ativados especificamente no widget de site desta caixa de entrada. |
| `InstagramID` | `string` | Identificador da conta do Instagram conectada a esta caixa de entrada. |
| `LineChannelID` | `string` | Identificador do canal do aplicativo LINE conectado a esta caixa de entrada. |
| `Medium` | `string` | Meio usado na integração com a Twilio, podendo ser "sms" ou "whatsapp". |
| `MessagingServiceSID` | `string` | Código identificador do Messaging Service na conta da Twilio usada por este canal. |
| `PageID` | `string` | Identificador da página do Facebook vinculada a esta caixa de entrada. |
| `ProfileID` | `string` | Identificador do perfil do Twitter/X conectado a esta caixa de entrada. |
| `ProviderName` | `string` | Nome do provedor externo de mensageria usado pelo canal. |
| `PortalID` | `*int64` | Número identificador do portal de Central de Ajuda vinculado a esta caixa de entrada, quando houver. |
| `CSATConfig` | `*CSATConfig` | Configurações detalhadas da pesquisa de satisfação (CSAT) enviada ao fim do atendimento. |
| `AdditionalAttributes` | `map[string]any` | Mapa com configurações extras que variam conforme o tipo de canal conectado. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
inboxes, _, err := client.Inboxes.List(ctx, 1)
if err != nil {
	return err
}
_ = inboxes
```

### Inboxes.ListMembers

Lista os agentes que têm permissão para atender em uma caixa de entrada específica.

**Quando usar:** Ao auditar quais atendentes recebem conversas de um canal específico ou sincronizar permissões com um sistema externo.

**Rota da API:** `GET /api/v1/accounts/{account_id}/inbox_members/{inbox_id}`

```go
func (s *InboxesService) ListMembers(ctx context.Context, accountID, inboxID int64) ([]Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `inboxID` | `int64` | Sim | Identificador numérico da caixa de entrada cujos agentes serão listados. |

**Retorno:** `([]Agent, *Response, error)`. Devolve a lista de agentes vinculados à caixa de entrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário ou agente na conta. |
| `AccountID` | `int64` | Número que identifica a conta à qual o agente pertence. |
| `Name` | `string` | Nome completo do agente cadastrado na plataforma. |
| `AvailableName` | `string` | Nome público exibido aos clientes durante as conversas. |
| `Email` | `string` | Endereço de e-mail usado pelo agente para acesso e notificações. |
| `Role` | `AgentRole` | Nível de permissão do agente na conta ("agent" para atendente ou "administrator" para administrador). |
| `AvailabilityStatus` | `AvailabilityStatus` | Situação atual de disponibilidade do agente no atendimento ("online", "busy" ou "offline"). |
| `AutoOffline` | `bool` | Indica se o sistema deve colocar o agente como offline automaticamente quando ele fica ausente. |
| `Confirmed` | `bool` | Indica se o agente já confirmou o próprio endereço de e-mail. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil exibida para o agente. |
| `CustomRoleID` | `*int64` | Identificador da função corporativa personalizada atribuída ao agente, quando existe. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
members, _, err := client.Inboxes.ListMembers(ctx, 1, 10)
if err != nil {
	return err
}
_ = members
```

### Inboxes.ListMessageTemplates

Lista os modelos de mensagem do WhatsApp configurados em uma caixa de entrada e a data da última tentativa de sincronização.

**Quando usar:** Antes de disparar notificações ativas pelo WhatsApp, para localizar modelos aprovados pelo nome e conferir a sincronização.

**Rota da API:** `GET /api/v1/accounts/{account_id}/inboxes/{id}/message_templates`

```go
func (s *InboxesService) ListMessageTemplates(ctx context.Context, accountID, inboxID int64, nameFilter string) (MessageTemplatesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `inboxID` | `int64` | Sim | Identificador numérico da caixa de entrada onde os modelos de mensagem estão configurados. |
| `nameFilter` | `string` | Sim | Texto opcional para filtrar os modelos pelo nome. |

**Retorno:** `(MessageTemplatesResult, *Response, error)`. Devolve os metadados de sincronização e a lista de modelos de mensagem em JSON bruto, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Meta` | `MessageTemplatesMeta` | Informações sobre a última sincronização dos modelos de mensagem. |
| `Payload` | `[]json.RawMessage` | Lista de objetos JSON brutos representando cada modelo de mensagem disponível na caixa de entrada. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
templates, _, err := client.Inboxes.ListMessageTemplates(ctx, 1, 10, "boas_vindas")
if err != nil {
	return err
}
_ = templates
```

### Inboxes.RemoveMembers

Remove agentes de uma caixa de entrada, revogando o acesso deles às conversas desse canal. Esta é uma operação destrutiva de vínculo e nunca é repetida automaticamente em caso de falha.

**Quando usar:** No desligamento de um atendente ou na mudança de equipe, para retirar o acesso dele a um canal sem excluir a conta.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/inbox_members`

```go
func (s *InboxesService) RemoveMembers(ctx context.Context, accountID int64, in InboxMembersRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.InboxID` | `int64` | Sim | Identificador numérico da caixa de entrada de onde os agentes serão removidos. |
| `in.UserIDs` | `[]int64` | Sim | Lista de identificadores numéricos dos agentes que perderão acesso à caixa de entrada. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da exclusão e um erro se a chamada falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
_, err := client.Inboxes.RemoveMembers(ctx, 1, chatwoot.InboxMembersRequest{
	InboxID: 10,
	UserIDs: []int64{7},
})
if err != nil {
	return err
}
```

### Inboxes.SetAgentBot

Vincula um bot de atendimento a uma caixa de entrada ou remove o vínculo atual quando nenhum bot é informado. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para ativar um bot de triagem em um canal específico ou desativar a automação passando nil.

**Rota da API:** `POST /api/v1/accounts/{account_id}/inboxes/{id}/set_agent_bot`

```go
func (s *InboxesService) SetAgentBot(ctx context.Context, accountID, inboxID int64, agentBotID *int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `inboxID` | `int64` | Sim | Identificador numérico da caixa de entrada onde o bot será vinculado ou removido. |
| `agentBotID` | `*int64` | Não | Ponteiro para o identificador numérico do bot a vincular; passe nil para desvincular o bot atual da caixa de entrada. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da operação e um erro se a chamada falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
botID := int64(3)
_, err := client.Inboxes.SetAgentBot(ctx, 1, 10, &botID)
if err != nil {
	return err
}
```

### Inboxes.Update

Atualiza parcialmente as configurações gerais, regras de pesquisa de satisfação ou dados do canal de uma caixa de entrada existente. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para renomear um canal, ligar pesquisa de satisfação ou ajustar a mensagem fora de expediente sem recriar a caixa.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/inboxes/{id}`

```go
func (s *InboxesService) Update(ctx context.Context, accountID, inboxID int64, in InboxUpdate) (Inbox, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `inboxID` | `int64` | Sim | Identificador numérico da caixa de entrada que será atualizada. |
| `in.Name` | `*string` | Não | Nome de exibição da caixa de entrada no painel da conta. |
| `in.Avatar` | `*string` | Não | Endereço da imagem ou conteúdo em base64 usado como foto da caixa de entrada. |
| `in.EnableAutoAssignment` | `*bool` | Não | Quando verdadeiro, distribui automaticamente as conversas recebidas entre os agentes da caixa de entrada. |
| `in.EnableEmailCollect` | `*bool` | Não | Quando verdadeiro, solicita o email do visitante antes ou durante o atendimento no chat. |
| `in.CSATSurveyEnabled` | `*bool` | Não | Quando verdadeiro, envia automaticamente a pesquisa de satisfação ao cliente quando a conversa é resolvida. |
| `in.GreetingEnabled` | `*bool` | Não | Quando verdadeiro, envia a mensagem automática de boas-vindas configurada na caixa de entrada. |
| `in.GreetingMessage` | `*string` | Não | Texto da mensagem automática de boas-vindas exibida ao iniciar uma conversa. |
| `in.WorkingHoursEnabled` | `*bool` | Não | Quando verdadeiro, ativa o controle de horário de atendimento configurado na caixa de entrada. |
| `in.Timezone` | `*string` | Não | Fuso horário IANA da caixa de entrada (por exemplo, America/Sao_Paulo), usado no horário de atendimento. |
| `in.BrandedEmailLayout` | `*string` | Não | Identificador ou configuração textual do layout de email personalizado aplicado à caixa de entrada. |
| `in.AllowMessagesAfterResolved` | `*bool` | Não | Quando verdadeiro, permite que o cliente volte a responder depois que a conversa foi marcada como resolvida. |
| `in.LockToSingleConversation` | `*bool` | Não | Quando verdadeiro, mantém o cliente restrito a uma única conversa aberta por vez nessa caixa de entrada. |
| `in.OutOfOfficeMessage` | `*string` | Não | Mensagem automática enviada quando o cliente escreve fora do horário de atendimento. |
| `in.BusinessName` | `*string` | Não | Nome comercial da empresa exibido para os clientes nessa caixa de entrada. |
| `in.SenderNameType` | `*string` | Não | Define como o nome do remetente aparece para o cliente, em estilo amigável (friendly) ou profissional (professional). |
| `in.PortalID` | `*int64` | Não | Identificador numérico do portal de Central de Ajuda vinculado à caixa de entrada. |
| `in.CSATConfig.DisplayType` | `string` | Não | Formato visual da pesquisa de satisfação, como emoji ou estrelas (star). |
| `in.CSATConfig.Message` | `string` | Não | Texto de convite exibido ao cliente junto com a pesquisa de satisfação. |
| `in.CSATConfig.ButtonText` | `string` | Não | Texto exibido no botão de ação da pesquisa de satisfação enviada ao cliente. |
| `in.CSATConfig.Language` | `string` | Não | Código do idioma usado nos textos da pesquisa de satisfação. |
| `in.CSATConfig.ResponseWindowDays` | `*int` | Não | Quantidade de dias em que o cliente ainda consegue responder à pesquisa de satisfação. |
| `in.CSATConfig.SurveyRules.Operator` | `string` | Não | Operador usado para avaliar a regra que decide quais conversas recebem a pesquisa de satisfação (por exemplo, contains). |
| `in.CSATConfig.SurveyRules.Values` | `[]string` | Não | Lista de etiquetas ou valores comparados pelo operador para decidir se a pesquisa de satisfação será enviada. |
| `in.Channel.Type` | `string` | Não | Tipo de canal da caixa de entrada (por exemplo, web_widget, api, email, line, telegram, whatsapp ou sms). |
| `in.Channel.WebsiteURL` | `*string` | Não | Endereço do site onde o widget de chat será instalado. |
| `in.Channel.WelcomeTitle` | `*string` | Não | Título principal de boas-vindas exibido no topo do chat do site. |
| `in.Channel.WelcomeTagline` | `*string` | Não | Subtítulo de boas-vindas exibido no topo do chat do site. |
| `in.Channel.WidgetColor` | `*string` | Não | Cor principal do widget de chat do site em código hexadecimal. |
| `in.Channel.AllowedDomains` | `*string` | Não | Lista de domínios de site autorizados a carregar o chat da caixa de entrada de website. |
| `in.Channel.ContinuityViaEmail` | `*bool` | Não | Quando verdadeiro, permite continuar por email conversas iniciadas no chat do site. |
| `in.Channel.PreChatFormEnabled` | `*bool` | Não | Quando verdadeiro, exibe um formulário antes do início do chat no site para coletar dados do visitante. |
| `in.Channel.PreChatFormOptions` | `map[string]any` | Não | Configuração dos campos e textos exibidos no formulário pré-chat do site. |
| `in.Channel.ReplyTime` | `*string` | Não | Rótulo de tempo estimado de resposta exibido no chat do site. |
| `in.Channel.SelectedFeatureFlags` | `[]string` | Não | Lista de recursos opcionais ativados no chat do site. |
| `in.Channel.HMACMandatory` | `*bool` | Não | Quando verdadeiro, exige validação criptográfica HMAC para confirmar a identidade do contato em canais de site ou API. |
| `in.Channel.WebhookURL` | `*string` | Não | Endereço HTTP de retorno chamado pelo Chatwoot em caixas de entrada do tipo API. |
| `in.Channel.AdditionalAttributes` | `map[string]any` | Não | Mapa de atributos extras específicos do canal escolhido. |
| `in.Channel.Email` | `*string` | Não | Endereço de email conectado à caixa de entrada de canal de email. |
| `in.Channel.Provider` | `*string` | Não | Identificador do provedor do canal (por exemplo, whatsapp_cloud ou microsoft). |
| `in.Channel.IMAPEnabled` | `*bool` | Não | Quando verdadeiro, liga a leitura periódica de emails recebidos via IMAP. |
| `in.Channel.IMAPAddress` | `*string` | Não | Endereço do servidor IMAP usado para buscar emails recebidos. |
| `in.Channel.IMAPPort` | `*int` | Não | Número da porta TCP usada para conectar ao servidor IMAP. |
| `in.Channel.IMAPLogin` | `*string` | Não | Nome de usuário usado para autenticar no servidor IMAP. |
| `in.Channel.IMAPPassword` | `Secret` | Não | Senha secreta da conta usada para autenticar no servidor IMAP. |
| `in.Channel.IMAPEnableSSL` | `*bool` | Não | Quando verdadeiro, ativa criptografia SSL/TLS na conexão com o servidor IMAP. |
| `in.Channel.IMAPAuthentication` | `*string` | Não | Método de autenticação usado na conexão com o servidor IMAP. |
| `in.Channel.SMTPEnabled` | `*bool` | Não | Quando verdadeiro, ativa o envio de emails de resposta pelo servidor SMTP configurado. |
| `in.Channel.SMTPAddress` | `*string` | Não | Endereço do servidor SMTP usado para enviar emails de resposta. |
| `in.Channel.SMTPPort` | `*int` | Não | Número da porta TCP usada para conectar ao servidor SMTP. |
| `in.Channel.SMTPLogin` | `*string` | Não | Nome de usuário usado para autenticar no servidor SMTP. |
| `in.Channel.SMTPPassword` | `Secret` | Não | Senha secreta da conta usada para autenticar no servidor SMTP. |
| `in.Channel.SMTPDomain` | `*string` | Não | Domínio informado pelo servidor na negociação HELO/EHLO do protocolo SMTP. |
| `in.Channel.SMTPEnableStartTLSAuto` | `*bool` | Não | Quando verdadeiro, negocia criptografia STARTTLS automaticamente na conexão SMTP quando o servidor oferece suporte. |
| `in.Channel.SMTPEnableSSLTLS` | `*bool` | Não | Quando verdadeiro, usa criptografia SSL/TLS implícita desde o início da conexão SMTP. |
| `in.Channel.SMTPOpenSSLVerifyMode` | `*string` | Não | Modo de verificação de certificado TLS usado pelo OpenSSL na conexão SMTP. |
| `in.Channel.SMTPAuthentication` | `*string` | Não | Método de autenticação usado na conexão com o servidor SMTP. |
| `in.Channel.VerifiedForSending` | `*bool` | Não | Quando verdadeiro, indica que o endereço de email do canal já foi verificado para enviar mensagens. |
| `in.Channel.LineChannelID` | `*string` | Não | Identificador do canal fornecido pelo LINE para conectar a caixa de entrada. |
| `in.Channel.LineChannelSecret` | `Secret` | Não | Chave secreta do canal LINE usada para autenticar a integração. |
| `in.Channel.LineChannelToken` | `Secret` | Não | Token secreto de acesso do canal LINE usado para enviar e receber mensagens. |
| `in.Channel.BotToken` | `Secret` | Não | Token secreto do bot do Telegram usado para receber e enviar mensagens nesse canal. |
| `in.Channel.PhoneNumber` | `*string` | Não | Número de telefone em formato internacional E.164 usado em canais de WhatsApp ou SMS. |
| `in.Channel.ProviderConfig.APIKey` | `Secret` | Não | Chave secreta de API do provedor (como WhatsApp Cloud ou 360dialog) para autenticar envios. |
| `in.Channel.ProviderConfig.AppSecret` | `Secret` | Não | Chave secreta do aplicativo na Meta usada para conferir a assinatura dos webhooks recebidos. |
| `in.Channel.ProviderConfig.BusinessAccountID` | `string` | Não | Identificador da conta comercial do WhatsApp (WABA) na Meta. |
| `in.Channel.ProviderConfig.PhoneNumberID` | `string` | Não | Identificador numérico do telefone configurado na API do WhatsApp Cloud. |
| `in.Channel.ProviderConfig.AccountID` | `string` | Não | Identificador da conta no provedor de SMS Bandwidth. |
| `in.Channel.ProviderConfig.ApplicationID` | `string` | Não | Identificador da aplicação cadastrada no provedor de SMS Bandwidth. |
| `in.Channel.ProviderConfig.ClientID` | `string` | Não | Identificador público do cliente OAuth no provedor de SMS Bandwidth. |
| `in.Channel.ProviderConfig.ClientSecret` | `Secret` | Não | Segredo do cliente OAuth no provedor de SMS Bandwidth. |

**Retorno:** `(Inbox, *Response, error)`. Devolve a caixa de entrada atualizada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica esta caixa de entrada na conta do Chatwoot. |
| `Name` | `string` | Nome da caixa de entrada exibido para a equipe no painel do Chatwoot. |
| `ChannelID` | `int64` | Número que identifica o registro técnico interno do canal vinculado a esta caixa de entrada. |
| `ChannelType` | `string` | Tipo de canal no formato interno do Chatwoot, como "Channel::Whatsapp" ou "Channel::Api". |
| `AvatarURL` | `string` | Endereço da imagem exibida como foto ou ícone desta caixa de entrada. |
| `GreetingEnabled` | `bool` | Indica se o envio automático da mensagem de boas-vindas está ligado. |
| `GreetingMessage` | `string` | Texto enviado automaticamente ao cliente assim que ele inicia uma nova conversa. |
| `WorkingHoursEnabled` | `bool` | Indica se o controle de horário de funcionamento está ativado nesta caixa de entrada. |
| `WorkingHours` | `[]WorkingHour` | Lista com os dias da semana e os horários de abertura e fechamento configurados para o atendimento. |
| `Timezone` | `string` | Fuso horário usado para calcular o horário de funcionamento desta caixa de entrada, como "America/Sao_Paulo". |
| `EnableEmailCollect` | `bool` | Indica se o chat do site pede o e-mail do visitante antes ou durante o atendimento para continuar a conversa depois. |
| `CSATSurveyEnabled` | `bool` | Indica se a pesquisa de satisfação (CSAT) é enviada automaticamente quando a conversa é resolvida. |
| `Email` | `string` | Endereço de e-mail associado quando a caixa de entrada é do tipo e-mail. |
| `PhoneNumber` | `string` | Número de telefone conectado em canais de WhatsApp, SMS ou Twilio. |
| `Provider` | `string` | Identificador do provedor técnico que opera o canal, como "whatsapp_cloud". |
| `EnableAutoAssignment` | `bool` | Indica se novas conversas são distribuídas automaticamente entre os agentes disponíveis. |
| `AutoAssignmentConfig` | `json.RawMessage` | Configurações brutas em JSON que definem como a distribuição automática escolhe o agente para novas conversas. |
| `AllowMessagesAfterResolved` | `bool` | Indica se o cliente pode continuar enviando mensagens na mesma conversa depois que ela já foi marcada como resolvida. |
| `LockToSingleConversation` | `bool` | Quando verdadeiro, impede o cliente de abrir várias conversas ao mesmo tempo e mantém tudo em uma única conversa aberta. |
| `OutOfOfficeMessage` | `string` | Texto automático enviado ao cliente quando ele manda mensagem fora do horário de funcionamento. |
| `SenderNameType` | `string` | Define se o nome exibido ao cliente nas respostas será o nome amigável do agente ou o nome comercial da empresa. |
| `BusinessName` | `string` | Nome comercial da empresa exibido para os clientes neste canal. |
| `BusinessID` | `string` | Código externo da conta comercial no provedor do canal, como o identificador de empresa da Meta no WhatsApp. |
| `BotName` | `string` | Nome público exibido para o robô de atendimento vinculado à caixa de entrada, quando existe. |
| `BrandedEmailLayout` | `json.RawMessage` | Identificador ou objeto JSON com o modelo visual personalizado usado nos e-mails enviados por este canal. |
| `CallbackWebhookURL` | `string` | Endereço de webhook para onde o Chatwoot envia notificações de retorno deste canal ou integração de API. |
| `WebhookURL` | `string` | Endereço HTTP configurado em caixas de entrada do tipo API para receber eventos de saída. |
| `InboxIdentifier` | `string` | Código público desta caixa de entrada usado nas rotas da Client API (API pública do cliente). |
| `HMACMandatory` | `bool` | Indica se o canal exige verificação criptográfica (HMAC) para confirmar que o cliente é realmente quem diz ser na API pública. |
| `HMACToken` | `Secret` | Chave secreta usada para gerar e validar a assinatura HMAC de identidade do cliente na API pública (protegida como Secret para não vazar em logs). |
| `WebsiteToken` | `string` | Código público embutido no script do widget de site para identificar o canal (é público por natureza, não é senha). |
| `WebsiteURL` | `string` | Endereço do site onde o widget de chat desta caixa de entrada está configurado para rodar. |
| `WebWidgetScript` | `string` | Trecho de código HTML pronto para colar no site e carregar o botão de chat desta caixa de entrada. |
| `WelcomeTitle` | `string` | Título principal exibido na abertura do widget de chat do site. |
| `WelcomeTagline` | `string` | Subtítulo exibido logo abaixo do título de boas-vindas no widget de chat do site. |
| `WidgetColor` | `string` | Cor principal do widget de chat no site, em formato hexadecimal (por exemplo, "#1f93ff"). |
| `ReplyTime` | `string` | Texto exibido no widget do site informando ao visitante o tempo médio esperado de resposta. |
| `SelectedFeatureFlags` | `[]string` | Lista de recursos ativados especificamente no widget de site desta caixa de entrada. |
| `InstagramID` | `string` | Identificador da conta do Instagram conectada a esta caixa de entrada. |
| `LineChannelID` | `string` | Identificador do canal do aplicativo LINE conectado a esta caixa de entrada. |
| `Medium` | `string` | Meio usado na integração com a Twilio, podendo ser "sms" ou "whatsapp". |
| `MessagingServiceSID` | `string` | Código identificador do Messaging Service na conta da Twilio usada por este canal. |
| `PageID` | `string` | Identificador da página do Facebook vinculada a esta caixa de entrada. |
| `ProfileID` | `string` | Identificador do perfil do Twitter/X conectado a esta caixa de entrada. |
| `ProviderName` | `string` | Nome do provedor externo de mensageria usado pelo canal. |
| `PortalID` | `*int64` | Número identificador do portal de Central de Ajuda vinculado a esta caixa de entrada, quando houver. |
| `CSATConfig` | `*CSATConfig` | Configurações detalhadas da pesquisa de satisfação (CSAT) enviada ao fim do atendimento. |
| `AdditionalAttributes` | `map[string]any` | Mapa com configurações extras que variam conforme o tipo de canal conectado. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
name := "Suporte Web"
autoAssign := true
inbox, _, err := client.Inboxes.Update(ctx, 1, 10, chatwoot.InboxUpdate{
	Name:                 &name,
	EnableAutoAssignment: &autoAssign,
})
if err != nil {
	return err
}
_ = inbox
```

### Inboxes.UpdateBrandedEmailLayout

Atualiza a configuração do layout de email personalizado com a marca da conta. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao aplicar logotipo, nome da empresa ou rodapé nos emails transacionais enviados pelos canais de email da conta.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/branded_email_layout`

```go
func (s *InboxesService) UpdateBrandedEmailLayout(ctx context.Context, accountID int64, in map[string]any) (BrandedEmailLayout, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in` | `map[string]any` | Sim | Mapa livre com os campos do layout de email personalizado aceitos pela API da conta (como logo, nome da marca e rodapé). |

**Retorno:** `(BrandedEmailLayout, *Response, error)`. Devolve o layout de email atualizado da conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BrandedEmailLayout` | `json.RawMessage` | Objeto JSON aninhado retornado quando o servidor envia a configuração encapsulada em uma chave interna. |
| `Enabled` | `*bool` | Indica se o layout personalizado de e-mail está ativo na conta. |
| `LogoURL` | `string` | Endereço web (URL) da imagem do logotipo exibido no layout de e-mail. |
| `BrandName` | `string` | Nome da marca exibido no cabeçalho ou assinatura do layout de e-mail. |
| `FooterText` | `string` | Texto opcional exibido no rodapé dos e-mails enviados. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
layout, _, err := client.Inboxes.UpdateBrandedEmailLayout(ctx, 1, map[string]any{
	"enabled":    true,
	"brand_name": "Exemplo Ltda",
})
if err != nil {
	return err
}
_ = layout
```

### Inboxes.UpdateMembers

Substitui completamente a lista de agentes vinculados a uma caixa de entrada pelos usuários informados. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Para alinhar de uma vez o quadro completo de atendentes de um canal a partir de uma lista fechada de usuários.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/inbox_members`

```go
func (s *InboxesService) UpdateMembers(ctx context.Context, accountID int64, in InboxMembersRequest) ([]Agent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.InboxID` | `int64` | Sim | Identificador numérico da caixa de entrada cuja equipe será substituída. |
| `in.UserIDs` | `[]int64` | Sim | Lista completa de identificadores numéricos dos agentes que passarão a compor a caixa de entrada. |

**Retorno:** `([]Agent, *Response, error)`. Devolve a nova lista de agentes vinculados à caixa de entrada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o usuário ou agente na conta. |
| `AccountID` | `int64` | Número que identifica a conta à qual o agente pertence. |
| `Name` | `string` | Nome completo do agente cadastrado na plataforma. |
| `AvailableName` | `string` | Nome público exibido aos clientes durante as conversas. |
| `Email` | `string` | Endereço de e-mail usado pelo agente para acesso e notificações. |
| `Role` | `AgentRole` | Nível de permissão do agente na conta ("agent" para atendente ou "administrator" para administrador). |
| `AvailabilityStatus` | `AvailabilityStatus` | Situação atual de disponibilidade do agente no atendimento ("online", "busy" ou "offline"). |
| `AutoOffline` | `bool` | Indica se o sistema deve colocar o agente como offline automaticamente quando ele fica ausente. |
| `Confirmed` | `bool` | Indica se o agente já confirmou o próprio endereço de e-mail. |
| `Thumbnail` | `string` | Endereço web (URL) da foto de perfil exibida para o agente. |
| `CustomRoleID` | `*int64` | Identificador da função corporativa personalizada atribuída ao agente, quando existe. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
members, _, err := client.Inboxes.UpdateMembers(ctx, 1, chatwoot.InboxMembersRequest{
	InboxID: 10,
	UserIDs: []int64{7, 8},
})
if err != nil {
	return err
}
_ = members
```

