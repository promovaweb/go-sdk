# Referência de métodos do Instagram (Composio) SDK para Go

SDK da Promovaweb para você integrar o Instagram pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.CreateCarousel`](#clientcreatecarousel): Monta o contêiner pai de um carrossel reunindo de 2 a 20 fotos ou vídeos, mas ainda não publica no perfil. Depois que o contêiner atingir FINISHED em GetPostStatus, chame PublishMedia para colocar o carrossel no ar.
  - [`Client.CreateComment`](#clientcreatecomment): Publica um novo comentário em uma foto, vídeo, Reel ou carrossel com o nome da conta conectada. O comentário aparece na hora abaixo da publicação.
  - [`Client.CreateCommentReply`](#clientcreatecommentreply): Publica uma resposta com o nome do perfil diretamente embaixo de um comentário existente na mídia.
  - [`Client.CreateMedia`](#clientcreatemedia): Prepara uma foto, vídeo, Reel, Story ou slide de carrossel em um contêiner rascunho na Meta, sem publicar ainda no perfil. O post só vai ao ar depois de aguardar o status FINISHED em GetPostStatus e chamar PublishMedia.
  - [`Client.CreateMediaContainer`](#clientcreatemediacontainer): Ferramenta descontinuada que prepara o arquivo de foto, vídeo, Reel ou Story em um contêiner na Meta sem publicar nada ainda no perfil. Após o processamento terminar, é obrigatório chamar PublishMedia (ou o método legado CreatePost) para publicar.
  - [`Client.CreatePost`](#clientcreatepost): Ferramenta descontinuada que publica no perfil do Instagram um contêiner já preparado e finalizado por CreateMediaContainer ou CreateCarousel. Assim que a chamada conclui, o post fica visível para os seguidores.
  - [`Client.CreateWelcomeFlow`](#clientcreatewelcomeflow): Cadastra um fluxo automático de mensagens de boas-vindas no Direct com etapas ordenadas para receber novos clientes.
  - [`Client.DeleteComment`](#clientdeletecomment): Remove definitivamente um comentário de uma publicação da conta. Depois de apagado, o comentário some para todos e não pode ser recuperado.
  - [`Client.DeleteMessengerProfile`](#clientdeletemessengerprofile): Apaga propriedades configuradas no perfil de mensagens da conta, como as perguntas iniciais (quebra-gelos) exibidas ao abrir o Direct.
  - [`Client.DeleteWelcomeFlow`](#clientdeletewelcomeflow): Exclui permanentemente um fluxo de mensagens de boas-vindas da conta profissional.
  - [`Client.EnableWebhooks`](#clientenablewebhooks): Ativa a assinatura de eventos em tempo real (webhooks) na conta profissional do Instagram para que seu servidor seja avisado de novos comentários ou mensagens.
  - [`Client.GetComment`](#clientgetcomment): Lê texto, nome de usuário do autor, horário e status de ocultação de um comentário específico.
  - [`Client.GetConversation`](#clientgetconversation): Consulta os dados de uma conversa específica do Instagram Direct, incluindo participantes e data da última interação.
  - [`Client.GetMedia`](#clientgetmedia): Consulta os detalhes de uma publicação específica do perfil, como legenda, formato, data de publicação, link permanente e endereço da mídia.
  - [`Client.GetMediaInsights`](#clientgetmediainsights): Busca métricas de desempenho de uma publicação específica, como alcance, curtidas, comentários, compartilhamentos e salvamentos.
  - [`Client.GetMessage`](#clientgetmessage): Lê o texto, remetente, anexos e horário de uma única mensagem do Instagram Direct pelo seu identificador.
  - [`Client.GetMessagingUserProfile`](#clientgetmessaginguserprofile): Consulta o nome, o @usuário e a foto de perfil da pessoa que mandou mensagem no Instagram Direct.
  - [`Client.GetMessengerProfile`](#clientgetmessengerprofile): Lê as configurações atuais do perfil de mensagens da conta, como as perguntas de quebra-gelo exibidas no Direct.
  - [`Client.GetMultipleNodes`](#clientgetmultiplenodes): Consulta até 50 objetos do Instagram Graph (como vários posts ou comentários) em uma única chamada em lote.
  - [`Client.GetPostInsights`](#clientgetpostinsights): Ferramenta descontinuada que consulta métricas de desempenho de uma publicação usando nomes soltos ou pacotes prontos (como image_basic e reels_basic).
  - [`Client.GetPostStatus`](#clientgetpoststatus): Verifica em que estágio está o processamento de um contêiner criado na Meta (IN_PROGRESS, FINISHED, ERROR, EXPIRED ou PUBLISHED).
  - [`Client.GetPublishingLimit`](#clientgetpublishinglimit): Consulta quantas publicações via API a conta já fez na janela móvel de 24 horas e qual é o limite total liberado pela Meta.
  - [`Client.GetUserInfo`](#clientgetuserinfo): Busca os dados públicos e cadastrais da conta profissional conectada, como @usuário, nome, biografia, foto de perfil e total de seguidores.
  - [`Client.GetUserInsights`](#clientgetuserinsights): Lê métricas agregadas da conta profissional no período escolhido, incluindo alcance, visitas ao perfil e perfil demográfico da audiência.
  - [`Client.GetWelcomeFlow`](#clientgetwelcomeflow): Consulta o nome, as plataformas elegíveis e todas as etapas configuradas em um fluxo de boas-vindas específico.
  - [`Client.ListCommentReplies`](#clientlistcommentreplies): Lista as respostas publicadas embaixo de um comentário específico, com suporte a paginação.
  - [`Client.ListConversations`](#clientlistconversations): Lista as conversas da caixa de mensagens diretas da conta profissional, podendo filtrar por uma pessoa específica.
  - [`Client.ListLiveMedia`](#clientlistlivemedia): Lista as transmissões ao vivo que estão acontecendo na conta profissional dentro do intervalo informado.
  - [`Client.ListMedia`](#clientlistmedia): Ferramenta descontinuada que pagina as publicações recentes do perfil profissional.
  - [`Client.ListMediaChildren`](#clientlistmediachildren): Lista todas as fotos e vídeos individuais que fazem parte de um carrossel já publicado.
  - [`Client.ListMediaComments`](#clientlistmediacomments): Ferramenta descontinuada que lista os comentários feitos em uma foto, vídeo, Reel ou carrossel da conta.
  - [`Client.ListMessages`](#clientlistmessages): Lista as mensagens trocadas dentro de uma conversa específica do Instagram Direct.
  - [`Client.ListPageConversations`](#clientlistpageconversations): Lista conversas do Direct vinculadas à conta profissional com filtro opcional por IGSID do cliente ou plataforma.
  - [`Client.ListPostComments`](#clientlistpostcomments): Ferramenta descontinuada que retorna os comentários de uma publicação específica do Instagram.
  - [`Client.ListStories`](#clientliststories): Lista os Stories que ainda estão visíveis no perfil profissional (publicados nas últimas 24 horas).
  - [`Client.ListSubscribedApps`](#clientlistsubscribedapps): Lista quais aplicativos da Meta estão inscritos para receber notificações de webhook da conta conectada.
  - [`Client.ListTaggedMedia`](#clientlisttaggedmedia): Lista publicações feitas por outras contas do Instagram nas quais o seu perfil foi marcado.
  - [`Client.ListUserMedia`](#clientlistusermedia): Ferramenta descontinuada que lista as publicações de uma conta com filtros de período (Since e Until) e seleção de campos.
  - [`Client.ListWelcomeFlows`](#clientlistwelcomeflows): Lista todos os fluxos de mensagens de boas-vindas cadastrados na conta profissional.
  - [`Client.MarkSeen`](#clientmarkseen): Marca como visualizadas as mensagens enviadas por um cliente no Instagram Direct, exibindo a confirmação de leitura na conversa.
  - [`Client.PublishCarousel`](#clientpublishcarousel): Executa o fluxo completo de um carrossel de 2 a 20 slides: cria cada contêiner filho, aguarda todos atingirem FINISHED, monta o contêiner pai, espera novamente e publica no feed.
  - [`Client.PublishMedia`](#clientpublishmedia): Publica imediatamente no perfil do Instagram um contêiner já criado por CreateMedia ou CreateCarousel e pronto no estado FINISHED. A publicação aparece na hora para os seguidores.
  - [`Client.PublishPhoto`](#clientpublishphoto): Cria o contêiner de uma foto, aguarda o processamento atingir FINISHED na Meta e publica a imagem no feed da conta em uma única chamada.
  - [`Client.PublishVideo`](#clientpublishvideo): Envia a URL de um vídeo para criar o contêiner (Reel por padrão ou Story), aguarda a transcodificação atingir FINISHED e publica no perfil.
  - [`Client.ReactToMessage`](#clientreacttomessage): Adiciona ou remove uma reação com emoji em uma mensagem específica dentro do Instagram Direct.
  - [`Client.ReplyToComment`](#clientreplytocomment): Ferramenta descontinuada que publica uma resposta embaixo de um comentário em uma mídia da própria conta.
  - [`Client.ReplyToMention`](#clientreplytomention): Publica um comentário em uma foto, vídeo ou comentário de outra conta onde o seu perfil foi marcado com @menção.
  - [`Client.SendAttachment`](#clientsendattachment): Envia um arquivo de áudio, vídeo ou PDF dentro de uma conversa no Instagram Direct.
  - [`Client.SendButtonTemplate`](#clientsendbuttontemplate): Envia no Direct uma mensagem com texto acompanhado de botões clicáveis (como abrir site ou disparar uma opção do atendimento).
  - [`Client.SendGenericTemplate`](#clientsendgenerictemplate): Envia cartões em formato de carrossel no Instagram Direct, cada um com imagem, título, subtítulo e botões.
  - [`Client.SendImage`](#clientsendimage): Envia uma foto por URL pública diretamente para um cliente em uma conversa do Instagram Direct.
  - [`Client.SendImages`](#clientsendimages): Envia várias fotos juntas em uma única mensagem dentro do Instagram Direct.
  - [`Client.SendPrivateReply`](#clientsendprivatereply): Envia uma mensagem privada no Instagram Direct para a pessoa que escreveu um comentário público em uma publicação da conta.
  - [`Client.SendQuickReplies`](#clientsendquickreplies): Envia uma pergunta no Direct acompanhada de botões de resposta rápida que somem assim que o cliente toca em uma opção.
  - [`Client.SendSticker`](#clientsendsticker): Envia uma figurinha do Instagram (como o coração like_heart) em uma conversa do Direct.
  - [`Client.SendTextMessage`](#clientsendtextmessage): Envia uma mensagem de texto no Instagram Direct para um cliente, podendo responder citando uma mensagem anterior pelo ReplyToMessageID.
  - [`Client.SetCommentHidden`](#clientsetcommenthidden): Esconde ou volta a exibir um comentário em uma mídia da conta. Quando oculto, outros seguidores deixam de vê-lo, mas o autor continua vendo o próprio comentário.
  - [`Client.SetCommentsEnabled`](#clientsetcommentsenabled): Abre ou fecha a caixa de comentários de uma publicação já no ar no perfil da conta.
  - [`Client.SetPersistentMenu`](#clientsetpersistentmenu): Configura o menu fixo exibido dentro da conversa do Direct para que o cliente acesse atalhos da loja a qualquer momento.
  - [`Client.SetTypingIndicator`](#clientsettypingindicator): Liga ou desliga o indicador visual de digitando na janela do Direct para o cliente saber que a resposta está sendo preparada.
  - [`Client.SharePostInMessage`](#clientsharepostinmessage): Compartilha uma publicação já no ar da própria conta dentro de uma conversa no Instagram Direct.
  - [`Client.UpdateMessengerProfile`](#clientupdatemessengerprofile): Grava ou substitui as perguntas iniciais (quebra-gelos) que aparecem como atalhos clicáveis quando um cliente abre o Direct da conta pela primeira vez.
  - [`Client.UpdateWelcomeFlow`](#clientupdatewelcomeflow): Altera o nome, as plataformas elegíveis ou as etapas de um fluxo de mensagens de boas-vindas já cadastrado.
  - [`Client.UploadAttachment`](#clientuploadattachment): Faz o upload prévio de uma imagem na Meta para gerar um attachment_id reutilizável em vários envios no Direct sem subir o arquivo toda vez.
  - [`Client.Version`](#clientversion): Devolve a versão do toolkit do Instagram atualmente configurada nesta instância do cliente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Configura o identificador padrão da conta conectada do Instagram no Composio enviado em todas as chamadas.
  - [`WithMaxPollAttempts`](#withmaxpollattempts): Altera o limite máximo de consultas de status feitas pelos atalhos PublishPhoto, PublishVideo e PublishCarousel antes de desistir.
  - [`WithPollInterval`](#withpollinterval): Define o tempo de espera entre cada verificação de status de processamento nos atalhos de publicação.
  - [`WithUserID`](#withuserid): Define o identificador padrão do usuário final no Composio enviado em cada execução de ferramenta.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada (DefaultVersion) do toolkit do Instagram usada nas chamadas ao Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Constrói um cliente tipado do Instagram usando um cliente base *composio.Client já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente base do Composio e o cliente do Instagram lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_INSTAGRAM_* do ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado que executa as 61 ferramentas do Instagram no Composio e oferece 3 atalhos completos de publicação (PublishPhoto, PublishVideo e PublishCarousel) com espera automática de processamento. É seguro para uso concorrente.

### Client.CreateCarousel

Monta o contêiner pai de um carrossel reunindo de 2 a 20 fotos ou vídeos, mas ainda não publica no perfil. Depois que o contêiner atingir FINISHED em GetPostStatus, chame PublishMedia para colocar o carrossel no ar.

**Quando usar:** Quando você quer controlar cada etapa de um carrossel manualmente (como adicionar colaboradores ou local) antes de liberar a publicação no feed.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateCarousel(ctx context.Context, in CreateCarouselParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Caption` | `string` | Não | Legenda exibida abaixo do carrossel, com limite de 2.200 caracteres e até 30 hashtags. |
| `in.Children` | `[]string` | Não | Lista com os identificadores dos contêineres filhos já prontos (entre 2 e 20 itens). |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta Comercial ou de Criador que vai receber o carrossel. |
| `in.LocationID` | `string` | Não | Identificador da Página do Facebook correspondente ao local marcado no post. |
| `in.TrialParams` | `json.RawMessage` | Não | Configurações de teste (Trial) aceitas pelo Instagram para avaliar o alcance antes da distribuição geral. |
| `in.Collaborators` | `[]json.RawMessage` | Não | Até 3 nomes de usuário do Instagram convidados como colaboradores da publicação. |
| `in.ShareToFeed` | `*bool` | Não | Campo mantido por compatibilidade; o Instagram ignora essa opção em contêineres de carrossel. |
| `in.IsAiGenerated` | `*bool` | Não | Sinaliza à Meta que o conteúdo visual do carrossel foi gerado com inteligência artificial. |
| `in.ChildImageURLs` | `[]json.RawMessage` | Não | Endereços públicos de fotos usados como slides quando os contêineres filhos não foram criados antes. |
| `in.ChildVideoURLs` | `[]json.RawMessage` | Não | Endereços públicos de vídeos usados como slides do carrossel. |
| `in.ChildImageFiles` | `[]json.RawMessage` | Não | Arquivos locais de imagem enviados diretamente como slides do carrossel. |
| `in.ChildVideoFiles` | `[]json.RawMessage` | Não | Arquivos locais de vídeo enviados diretamente como slides do carrossel. |
| `in.GraphAPIVersion` | `string` | Não | Versão específica da Graph API usada na criação do contêiner. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Envelope com o identificador do contêiner de carrossel criado (creation_id), resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.CreateCarousel(ctx, instagram.CreateCarouselParams{
	IGUserID: "17841400000000001",
	Children: []string{"17890000000000011", "17890000000000012"},
	Caption:  "Coleção de outono chegou na loja. Arraste para o lado para ver todas as cores.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateComment

Publica um novo comentário em uma foto, vídeo, Reel ou carrossel com o nome da conta conectada. O comentário aparece na hora abaixo da publicação.

**Quando usar:** Para fixar uma informação complementar da loja (como link na bio ou aviso de estoque) logo após publicar o post.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Sim | Texto obrigatório do comentário publicado no post. |
| `in.IGMediaID` | `string` | Sim | Identificador numérico obrigatório da publicação que receberá o comentário. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada ao enviar o comentário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do comentário recém-publicado em ToolResult.Data, mais a resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.CreateComment(ctx, instagram.CreateCommentParams{
	IGMediaID: "17858625294504375",
	Message:   "Tamanhos do P ao GG disponíveis na loja e no site hoje!",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateCommentReply

Publica uma resposta com o nome do perfil diretamente embaixo de um comentário existente na mídia.

**Quando usar:** Para responder publicamente à dúvida de um cliente sobre preço, prazo ou disponibilidade logo abaixo do comentário dele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateCommentReply(ctx context.Context, in CreateCommentReplyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Sim | Texto obrigatório da resposta exibida abaixo do comentário. |
| `in.IGCommentID` | `string` | Sim | Identificador numérico obrigatório do comentário que será respondido. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados do comentário-resposta criado (incluindo o novo ID), resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.CreateCommentReply(ctx, instagram.CreateCommentReplyParams{
	IGCommentID: "17900000000000099",
	Message:     "Olá! Ainda temos no tamanho M, te enviei os detalhes no Direct.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateMedia

Prepara uma foto, vídeo, Reel, Story ou slide de carrossel em um contêiner rascunho na Meta, sem publicar ainda no perfil. O post só vai ao ar depois de aguardar o status FINISHED em GetPostStatus e chamar PublishMedia.

**Quando usar:** Use na primeira etapa do fluxo manual de publicação quando precisar de opções extras como marcação de usuários, colaboradores, Story de imagem ou slides individuais de carrossel.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMedia(ctx context.Context, in CreateMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Caption` | `string` | Não | Legenda que acompanhará o post quando for publicado. |
| `in.AltText` | `string` | Não | Texto alternativo de acessibilidade para foto única ou slide de imagem em carrossel. |
| `in.Children` | `[]string` | Não | Identificadores de 2 a 20 contêineres filhos quando o tipo for carrossel. |
| `in.CoverURL` | `string` | Não | Endereço HTTP/HTTPS público da imagem de capa personalizada de um Reel. |
| `in.ImageURL` | `string` | Não | Endereço HTTP/HTTPS público de uma imagem JPEG acessível pela Meta. |
| `in.UserTags` | `[]json.RawMessage` | Não | Objetos JSON com nome de usuário e posição para marcar perfis públicos na foto. |
| `in.VideoURL` | `string` | Não | Endereço HTTP/HTTPS público do arquivo MP4 para vídeo, Story ou Reel. |
| `in.AudioName` | `string` | Não | Título personalizado para o áudio original de um Reel. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta Comercial ou de Criador. |
| `in.ImageFile` | `json.RawMessage` | Não | Arquivo de foto enviado pela ferramenta quando a imagem não está hospedada em URL pública. |
| `in.MediaType` | `string` | Não | Formato do contêiner na Meta: IMAGE, VIDEO, REELS, STORIES ou CAROUSEL. |
| `in.VideoFile` | `json.RawMessage` | Não | Arquivo de vídeo enviado diretamente quando não há link público. |
| `in.LocationID` | `string` | Não | Identificador da Página do Facebook do endereço ou estabelecimento marcado. |
| `in.ThumbOffset` | `*int64` | Não | Deslocamento em milissegundos do vídeo para capturar a miniatura de capa. |
| `in.TrialParams` | `json.RawMessage` | Não | Regras de Reel de teste (Trial Reel) aceitas pela Meta. |
| `in.Collaborators` | `[]json.RawMessage` | Não | Até 3 perfis do Instagram convidados como coautores do post. |
| `in.ShareToFeed` | `*bool` | Não | Em Reels, controla se o vídeo entra também na aba principal do perfil. |
| `in.IsAiGenerated` | `*bool` | Não | Informa à Meta que o material foi produzido com inteligência artificial. |
| `in.IsCarouselItem` | `*bool` | Não | Quando verdadeiro, prepara a mídia como um slide interno que ainda será agrupado em um carrossel. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na criação do contêiner. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do contêiner recém-criado dentro de ToolResult.Data, acompanhado da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
criado, _, err := client.CreateMedia(ctx, instagram.CreateMediaParams{
	IGUserID: "17841400000000001",
	ImageURL: "https://cdn.example.com/vitrine-outono.jpg",
	Caption:  "Vitrine nova montada hoje cedo na loja.",
	AltText:  "Arara com casacos bege e bolsas de couro na vitrine da loja",
})
if err != nil {
	return err
}
fmt.Println(string(criado.Data))
```

### Client.CreateMediaContainer

Ferramenta descontinuada que prepara o arquivo de foto, vídeo, Reel ou Story em um contêiner na Meta sem publicar nada ainda no perfil. Após o processamento terminar, é obrigatório chamar PublishMedia (ou o método legado CreatePost) para publicar.

**Quando usar:** Apenas em integrações antigas que dependem do slug legado INSTAGRAM_CREATE_MEDIA_CONTAINER; em código novo, prefira CreateMedia ou os atalhos PublishPhoto e PublishVideo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMediaContainer(ctx context.Context, in CreateMediaContainerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Caption` | `string` | Não | Legenda da publicação. |
| `in.AltText` | `string` | Não | Texto alternativo de acessibilidade para imagem única ou foto de carrossel. |
| `in.CoverURL` | `string` | Não | Endereço público da imagem de capa exibida em vídeos e Reels. |
| `in.ImageURL` | `string` | Não | Endereço HTTP/HTTPS público da foto. |
| `in.UserTags` | `[]json.RawMessage` | Não | Lista de marcações de perfis públicos com coordenadas sobre a imagem. |
| `in.VideoURL` | `string` | Não | Endereço HTTP/HTTPS público do vídeo. |
| `in.AudioName` | `string` | Não | Nome personalizado exibido para a faixa de áudio em Reels. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional no Instagram. |
| `in.ImageFile` | `json.RawMessage` | Não | Arquivo de imagem enviado para gerar uma URL temporária que a Meta consiga baixar. |
| `in.MediaType` | `string` | Não | Tipo do contêiner na Meta, como IMAGE, VIDEO, REELS, STORIES ou CAROUSEL. |
| `in.VideoFile` | `json.RawMessage` | Não | Arquivo de vídeo enviado para hospedagem temporária antes de a Meta baixar. |
| `in.LocationID` | `string` | Não | Identificador da Página do Facebook do local marcado na publicação. |
| `in.ContentType` | `string` | Não | Formato desejado para o conteúdo, como photo, video, reel ou story. |
| `in.ThumbOffset` | `*int64` | Não | Posição em milissegundos no vídeo usada para extrair o quadro de capa. |
| `in.TrialParams` | `json.RawMessage` | Não | Parâmetros de Reel de teste (Trial Reel), como a estratégia de liberação. |
| `in.Collaborators` | `[]json.RawMessage` | Não | Até 3 nomes de usuário do Instagram convidados como colaboradores. |
| `in.ShareToFeed` | `*bool` | Não | Em Reels, define se o vídeo também aparece na grade principal do feed. |
| `in.IsAiGenerated` | `*bool` | Não | Indica se a mídia foi criada com ferramentas de inteligência artificial. |
| `in.IsCarouselItem` | `*bool` | Não | Marca legada que identifica o contêiner como item interno de um carrossel. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API da Meta aplicada à requisição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload bruto contendo o ID do contêiner preparado, junto à resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.CreateMediaContainer(ctx, instagram.CreateMediaContainerParams{
	IGUserID:  "17841400000000001",
	MediaType: "IMAGE",
	ImageURL:  "https://cdn.example.com/promocao-semana.jpg",
	Caption:   "Desconto de 20% em toda a linha de bolsas até sábado.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePost

Ferramenta descontinuada que publica no perfil do Instagram um contêiner já preparado e finalizado por CreateMediaContainer ou CreateCarousel. Assim que a chamada conclui, o post fica visível para os seguidores.

**Quando usar:** Somente para manter código legado acoplado ao slug INSTAGRAM_CREATE_POST; em fluxos novos, prefira PublishMedia.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta profissional onde o post será publicado. |
| `in.CreationID` | `string` | Sim | Identificador obrigatório do contêiner devolvido na etapa de preparo da mídia ou do carrossel. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API da Meta usada na chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados brutos com o identificador da publicação já no ar, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.CreatePost(ctx, instagram.CreatePostParams{
	IGUserID:   "17841400000000001",
	CreationID: "17890000000000055",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateWelcomeFlow

Cadastra um fluxo automático de mensagens de boas-vindas no Direct com etapas ordenadas para receber novos clientes.

**Quando usar:** Para automatizar o primeiro atendimento de quem chega por anúncios de clique para Direct ou abre o chat da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateWelcomeFlow(ctx context.Context, in CreateWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome obrigatório usado para identificar o fluxo de boas-vindas no painel. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional dona do fluxo. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada ao gravar o fluxo. |
| `in.EligiblePlatforms` | `[]json.RawMessage` | Não | Plataformas em que o fluxo de boas-vindas pode ser acionado. |
| `in.WelcomeMessageFlow` | `[]json.RawMessage` | Sim | Lista obrigatória e ordenada das etapas de mensagens e opções do fluxo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do fluxo de boas-vindas criado em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.CreateWelcomeFlow(ctx, instagram.CreateWelcomeFlowParams{
	IGUserID: "17841400000000001",
	Name:     "Boas-vindas catálogo",
	WelcomeMessageFlow: []json.RawMessage{
		json.RawMessage(`{"message":{"text":"Olá! Como podemos ajudar hoje?"}}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteComment

Remove definitivamente um comentário de uma publicação da conta. Depois de apagado, o comentário some para todos e não pode ser recuperado.

**Quando usar:** Na moderação de spam, golpes ou ofensas nos posts da loja quando ocultar o comentário não for suficiente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGCommentID` | `string` | Sim | Identificador numérico obrigatório do comentário a remover. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na exclusão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de exclusão no payload bruto, acompanhada da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DeleteComment(ctx, instagram.DeleteCommentParams{
	IGCommentID: "17900000000000099",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteMessengerProfile

Apaga propriedades configuradas no perfil de mensagens da conta, como as perguntas iniciais (quebra-gelos) exibidas ao abrir o Direct.

**Quando usar:** Ao desligar uma campanha sazonal de perguntas prontas no Direct ou limpar configurações antigas antes de gravar novas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMessengerProfile(ctx context.Context, in DeleteMessengerProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `[]string` | Sim | Lista obrigatória com os nomes das propriedades do perfil de mensagens a apagar. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta Comercial que terá os campos removidos. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na remoção. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado da remoção no payload JSON do Composio, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DeleteMessengerProfile(ctx, instagram.DeleteMessengerProfileParams{
	IGUserID: "17841400000000001",
	Fields:   []string{"ice_breakers"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteWelcomeFlow

Exclui permanentemente um fluxo de mensagens de boas-vindas da conta profissional.

**Quando usar:** Ao encerrar uma campanha ou retirar do ar um roteiro de boas-vindas que não será mais usado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteWelcomeFlow(ctx context.Context, in DeleteWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.FlowID` | `string` | Sim | Identificador obrigatório do fluxo de boas-vindas a excluir. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na exclusão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da exclusão do fluxo no payload bruto, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.DeleteWelcomeFlow(ctx, instagram.DeleteWelcomeFlowParams{
	IGUserID: "17841400000000001",
	FlowID:   "flow_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.EnableWebhooks

Ativa a assinatura de eventos em tempo real (webhooks) na conta profissional do Instagram para que seu servidor seja avisado de novos comentários ou mensagens.

**Quando usar:** Ao configurar o recebimento automático de avisos de atendimento ou moderação logo após conectar a conta da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EnableWebhooks(ctx context.Context, in EnableWebhooksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada para registrar as assinaturas. |
| `in.SubscribedFields` | `[]json.RawMessage` | Sim | Lista obrigatória de eventos do Instagram Login a assinar, como comentários ou mensagens. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da ativação dos campos assinados no payload bruto, mais a resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.EnableWebhooks(ctx, instagram.EnableWebhooksParams{
	SubscribedFields: []json.RawMessage{
		json.RawMessage(`"comments"`),
		json.RawMessage(`"messages"`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetComment

Lê texto, nome de usuário do autor, horário e status de ocultação de um comentário específico.

**Quando usar:** Ao receber o ID de um comentário via webhook e precisar ler o texto completo antes de decidir se responde ou modera.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos separados por vírgula devolvidos para o comentário, como id, text, username e hidden. |
| `in.IGCommentID` | `string` | Sim | Identificador numérico obrigatório do comentário consultado. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na leitura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON com os atributos pedidos do comentário, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetComment(ctx, instagram.GetCommentParams{
	IGCommentID: "17900000000000099",
	Fields:      "id,text,username,timestamp,hidden",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetConversation

Consulta os dados de uma conversa específica do Instagram Direct, incluindo participantes e data da última interação.

**Quando usar:** Quando você já tem o identificador da conversa e precisa conferir quem está participando antes de listar as mensagens.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetConversation(ctx context.Context, in GetConversationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ConversationID` | `string` | Sim | Identificador obrigatório da conversa no Direct. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta (padrão "v26.0"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados da conversa em ToolResult.Data, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetConversation(ctx, instagram.GetConversationParams{
	ConversationID: "conv_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMedia

Consulta os detalhes de uma publicação específica do perfil, como legenda, formato, data de publicação, link permanente e endereço da mídia.

**Quando usar:** Depois de listar ou receber o ID de um post para exibir a prévia completa ou conferir se ele ainda está no ar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMedia(ctx context.Context, in GetMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos separados por vírgula que a Meta deve devolver, como caption, media_type e permalink. |
| `in.IGMediaID` | `string` | Sim | Identificador numérico obrigatório da mídia na Graph API (não use o código curto da URL do Instagram). |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na leitura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON da publicação com os campos solicitados, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetMedia(ctx, instagram.GetMediaParams{
	IGMediaID: "17858625294504375",
	Fields:    "id,caption,media_type,permalink,timestamp",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMediaInsights

Busca métricas de desempenho de uma publicação específica, como alcance, curtidas, comentários, compartilhamentos e salvamentos.

**Quando usar:** Para montar relatórios de resultado de campanha ou descobrir quais fotos e Reels geraram mais salvamentos na conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMediaInsights(ctx context.Context, in GetMediaInsightsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Metric` | `[]json.RawMessage` | Sim | Lista obrigatória com os nomes das métricas pedidas (como reach, saved ou shares). |
| `in.Period` | `string` | Não | Período de agregação esperado pela métrica consultada. |
| `in.Breakdown` | `string` | Não | Dimensão opcional para quebrar os números, como tipo de produto de mídia ou se o público já segue a conta. |
| `in.IGMediaID` | `string` | Sim | Identificador numérico obrigatório da publicação analisada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API aplicada à consulta de métricas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de métricas com valores e descrições em JSON bruto, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetMediaInsights(ctx, instagram.GetMediaInsightsParams{
	IGMediaID: "17858625294504375",
	Metric: []json.RawMessage{
		json.RawMessage(`"reach"`),
		json.RawMessage(`"saved"`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessage

Lê o texto, remetente, anexos e horário de uma única mensagem do Instagram Direct pelo seu identificador.

**Quando usar:** Para abrir o conteúdo completo de uma mensagem específica recebida em um evento de atendimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos separados por vírgula pedidos para a mensagem, como id, message, from e created_time. |
| `in.MessageID` | `string` | Sim | Identificador opaco obrigatório da mensagem no Direct. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na leitura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estrutura JSON da mensagem solicitada, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetMessage(ctx, instagram.GetMessageParams{
	MessageID: "mid_exemplo_01",
	Fields:    "id,message,from,created_time",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessagingUserProfile

Consulta o nome, o @usuário e a foto de perfil da pessoa que mandou mensagem no Instagram Direct.

**Quando usar:** Para identificar o cliente pelo nome no painel de atendimento logo após receber o IGSID dele no webhook.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessagingUserProfile(ctx context.Context, in GetMessagingUserProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos separados por vírgula pedidos para o contato, como name, username e profile_pic. |
| `in.RecipientID` | `string` | Sim | Identificador numérico IGSID obrigatório recebido via webhook ou listagem de conversas. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Perfil público do contato do Direct em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetMessagingUserProfile(ctx, instagram.GetMessagingUserProfileParams{
	RecipientID: "17841400000000999",
	Fields:      "name,username,profile_pic",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessengerProfile

Lê as configurações atuais do perfil de mensagens da conta, como as perguntas de quebra-gelo exibidas no Direct.

**Quando usar:** Para conferir quais perguntas rápidas estão ativas no Direct da loja antes de alterá-las ou removê-las.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessengerProfile(ctx context.Context, in GetMessengerProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos separados por vírgula do perfil de mensagens a consultar, como ice_breakers. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta profissional. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na leitura (padrão "v26.0"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Configurações do perfil de mensagens em ToolResult.Data, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetMessengerProfile(ctx, instagram.GetMessengerProfileParams{
	IGUserID: "17841400000000001",
	Fields:   "ice_breakers",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMultipleNodes

Consulta até 50 objetos do Instagram Graph (como vários posts ou comentários) em uma única chamada em lote.

**Quando usar:** Para reduzir chamadas ao Composio quando seu painel precisa carregar detalhes de dezenas de publicações ou comentários de uma vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMultipleNodes(ctx context.Context, in GetMultipleNodesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista opcional de campos separados por vírgula válida para todos os objetos pedidos. |
| `in.ObjectIDs` | `[]string` | Sim | Lista obrigatória com até 50 identificadores de mídias, comentários ou outros nós do Graph. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na leitura em lote. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Mapa JSON indexado pelo ID de cada objeto consultado, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetMultipleNodes(ctx, instagram.GetMultipleNodesParams{
	ObjectIDs: []string{"17858625294504375", "17858625294504376"},
	Fields:    "id,caption,media_type",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPostInsights

Ferramenta descontinuada que consulta métricas de desempenho de uma publicação usando nomes soltos ou pacotes prontos (como image_basic e reels_basic).

**Quando usar:** Somente ao manter rotinas antigas que dependem de MetricPreset; em relatórios novos, prefira GetMediaInsights.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPostInsights(ctx context.Context, in GetPostInsightsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Metric` | `string` | Não | Métricas específicas pedidas para a publicação. |
| `in.Breakdown` | `string` | Não | Dimensão opcional de segmentação das métricas, como tipo de seguidor. |
| `in.IGPostID` | `string` | Sim | Identificador numérico obrigatório da publicação (não o código da URL). |
| `in.MetricPreset` | `string` | Não | Pacote pronto de métricas, como image_basic, video_basic ou reels_basic. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Indicadores numéricos da publicação em JSON bruto, acompanhados da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetPostInsights(ctx, instagram.GetPostInsightsParams{
	IGPostID:     "17858625294504375",
	MetricPreset: "image_basic",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPostStatus

Verifica em que estágio está o processamento de um contêiner criado na Meta (IN_PROGRESS, FINISHED, ERROR, EXPIRED ou PUBLISHED).

**Quando usar:** Entre CreateMedia (ou CreateCarousel) e PublishMedia para ter certeza de que o vídeo ou foto terminou de processar antes de tentar publicar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPostStatus(ctx context.Context, in GetPostStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos extras separados por vírgula, como status_code e status. |
| `in.CreationID` | `string` | Sim | Identificador obrigatório do contêiner criado antes da publicação. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada para checar o contêiner. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estado atual do contêiner (status_code e status) em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetPostStatus(ctx, instagram.GetPostStatusParams{
	CreationID: "17890000000000055",
	Fields:     "status_code,status",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPublishingLimit

Consulta quantas publicações via API a conta já fez na janela móvel de 24 horas e qual é o limite total liberado pela Meta.

**Quando usar:** Antes de disparar uma fila agendada de posts ou carrosséis para evitar estourar a cota diária da conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPublishingLimit(ctx context.Context, in GetPublishingLimitParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Since` | `*int64` | Não | Timestamp Unix de início da janela de 24 horas medida. |
| `in.Fields` | `string` | Não | Campos separados por vírgula a retornar, como config e quota_usage. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional consultada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta da cota. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Contagem de uso atual e configuração de cota da conta em JSON, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetPublishingLimit(ctx, instagram.GetPublishingLimitParams{
	IGUserID: "17841400000000001",
	Fields:   "config,quota_usage",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetUserInfo

Busca os dados públicos e cadastrais da conta profissional conectada, como @usuário, nome, biografia, foto de perfil e total de seguidores.

**Quando usar:** Logo após conectar a conta no Composio para mostrar qual perfil do Instagram está ativo e descobrir o IGUserID numérico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserInfo(ctx context.Context, in GetUserInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos exatos separados por vírgula, como username, name, biography e followers_count. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional do Instagram. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta do perfil. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Perfil resumido da conta em ToolResult.Data, acompanhado da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetUserInfo(ctx, instagram.GetUserInfoParams{
	IGUserID: "17841400000000001",
	Fields:   "id,username,name,followers_count,media_count",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetUserInsights

Lê métricas agregadas da conta profissional no período escolhido, incluindo alcance, visitas ao perfil e perfil demográfico da audiência.

**Quando usar:** Para alimentar painéis semanais ou mensais de crescimento da conta sem precisar somar post por post.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserInsights(ctx context.Context, in GetUserInsightsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Since` | `*int64` | Não | Timestamp Unix em segundos marcando o início inclusivo do intervalo. |
| `in.Until` | `*int64` | Não | Timestamp Unix em segundos marcando o fim inclusivo do intervalo. |
| `in.Metric` | `[]json.RawMessage` | Não | Lista de métricas desejadas para a conta, como reach ou profile_views. |
| `in.Period` | `string` | Não | Granularidade da métrica: day, week, days_28 ou lifetime. |
| `in.Breakdown` | `string` | Não | Dimensão opcional para segmentar os dados, como formato de mídia ou status de seguidor. |
| `in.Timeframe` | `string` | Não | Janela móvel para dados demográficos e de audiência, como last_14_days, last_30_days ou last_90_days. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional (não aceita identificador ca_ do Composio). |
| `in.MetricType` | `string` | Não | Forma de agregação aceita pela Graph API, como time_series ou total_value. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na leitura de métricas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Séries temporais ou totais de métricas da conta no payload bruto, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetUserInsights(ctx, instagram.GetUserInsightsParams{
	IGUserID:   "17841400000000001",
	Metric:     []json.RawMessage{json.RawMessage(`"reach"`)},
	Period:     "day",
	MetricType: "total_value",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetWelcomeFlow

Consulta o nome, as plataformas elegíveis e todas as etapas configuradas em um fluxo de boas-vindas específico.

**Quando usar:** Para revisar a estrutura atual de um fluxo antes de editá-lo com UpdateWelcomeFlow.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetWelcomeFlow(ctx context.Context, in GetWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.FlowID` | `string` | Sim | Identificador obrigatório do fluxo consultado. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na leitura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Definição completa do fluxo de boas-vindas em JSON, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.GetWelcomeFlow(ctx, instagram.GetWelcomeFlowParams{
	IGUserID: "17841400000000001",
	FlowID:   "flow_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListCommentReplies

Lista as respostas publicadas embaixo de um comentário específico, com suporte a paginação.

**Quando usar:** Para conferir se a equipe já respondeu à dúvida de um cliente ou ler toda a conversa gerada em um comentário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCommentReplies(ctx context.Context, in ListCommentRepliesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar para a página seguinte de respostas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de respostas por página (até 100). |
| `in.Before` | `string` | Não | Cursor para retornar à página anterior de respostas. |
| `in.Fields` | `string` | Não | Campos separados por vírgula desejados em cada resposta. |
| `in.IGCommentID` | `string` | Sim | Identificador numérico obrigatório do comentário principal. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON de respostas do comentário com cursores de navegação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListCommentReplies(ctx, instagram.ListCommentRepliesParams{
	IGCommentID: "17900000000000099",
	Fields:      "id,text,username,timestamp",
	Limit:       &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListConversations

Lista as conversas da caixa de mensagens diretas da conta profissional, podendo filtrar por uma pessoa específica.

**Quando usar:** Para sincronizar a fila de atendimentos do Direct da loja e descobrir os identificadores das conversas abertas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListConversations(ctx context.Context, in ListConversationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor devolvido em paging.cursors.after para avançar à próxima página. |
| `in.Limit` | `*int64` | Não | Número máximo de conversas trazidas nesta página. |
| `in.Fields` | `string` | Não | Campos exatos separados por vírgula para cada conversa retornada. |
| `in.UserID` | `string` | Não | Identificador IGSID opcional para localizar a conversa com uma pessoa específica. |
| `in.Platform` | `string` | Não | Plataforma usada para filtrar conversas, como "instagram". |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional dona da caixa de entrada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de conversas do Direct em JSON bruto, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListConversations(ctx, instagram.ListConversationsParams{
	IGUserID: "17841400000000001",
	Platform: "instagram",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListLiveMedia

Lista as transmissões ao vivo que estão acontecendo na conta profissional dentro do intervalo informado.

**Quando usar:** Para detectar se há uma live no ar e acompanhar comentários ou métricas durante a transmissão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListLiveMedia(ctx context.Context, in ListLiveMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Since` | `*int64` | Não | Timestamp Unix que limita o retorno a transmissões iniciadas a partir desse instante. |
| `in.Until` | `*int64` | Não | Timestamp Unix que limita o retorno a transmissões iniciadas até esse instante. |
| `in.Fields` | `string` | Não | Campos separados por vírgula devolvidos para cada transmissão ao vivo. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta; se omitido, consulta a conta autenticada ("me"). |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Coleção JSON com as transmissões ao vivo ativas, mais a resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ListLiveMedia(ctx, instagram.ListLiveMediaParams{
	IGUserID: "17841400000000001",
	Fields:   "id,media_type,timestamp",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListMedia

Ferramenta descontinuada que pagina as publicações recentes do perfil profissional.

**Quando usar:** Em integrações legadas que ainda usam o slug INSTAGRAM_GET_USER_MEDIA para ler a grade do perfil.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMedia(ctx context.Context, in ListMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação devolvido em paging.cursors.after para avançar à página seguinte. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de publicações por página, até 100. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional (não o @usuário). |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de publicações com cursores de navegação em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListMedia(ctx, instagram.ListMediaParams{
	IGUserID: "17841400000000001",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListMediaChildren

Lista todas as fotos e vídeos individuais que fazem parte de um carrossel já publicado.

**Quando usar:** Quando você encontra um post do tipo CAROUSEL_ALBUM e precisa exibir ou auditar cada slide separadamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMediaChildren(ctx context.Context, in ListMediaChildrenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos separados por vírgula pedidos para cada slide, como id, media_type e media_url. |
| `in.IGMediaID` | `string` | Sim | Identificador obrigatório da publicação do tipo carrossel (CAROUSEL_ALBUM). |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista JSON dos itens internos do carrossel com seus IDs e tipos de mídia, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ListMediaChildren(ctx, instagram.ListMediaChildrenParams{
	IGMediaID: "17858625294504375",
	Fields:    "id,media_type,media_url",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListMediaComments

Ferramenta descontinuada que lista os comentários feitos em uma foto, vídeo, Reel ou carrossel da conta.

**Quando usar:** Em rotinas existentes de moderação ou coleta de dúvidas que ainda usam o slug INSTAGRAM_GET_IG_MEDIA_COMMENTS.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMediaComments(ctx context.Context, in ListMediaCommentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar à próxima página de comentários. |
| `in.Limit` | `*int64` | Não | Quantidade de comentários por página (normalmente entre 50 e 100). |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior de comentários. |
| `in.Fields` | `string` | Não | Campos separados por vírgula selecionados para cada comentário. |
| `in.IGMediaID` | `string` | Sim | Identificador numérico obrigatório da foto, vídeo ou carrossel. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de comentários da publicação com cursores de paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListMediaComments(ctx, instagram.ListMediaCommentsParams{
	IGMediaID: "17858625294504375",
	Fields:    "id,text,username,timestamp",
	Limit:     &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListMessages

Lista as mensagens trocadas dentro de uma conversa específica do Instagram Direct.

**Quando usar:** Depois de escolher uma conversa em ListConversations para carregar o histórico de atendimento e obter o IGSID do cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação para carregar mensagens mais antigas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de mensagens trazidas por página. |
| `in.Fields` | `string` | Não | Campos exatos separados por vírgula pedidos para cada mensagem. |
| `in.ConversationID` | `string` | Sim | Identificador obrigatório da conversa no Direct. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com as mensagens da conversa e cursor de continuação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(30)
res, _, err := client.ListMessages(ctx, instagram.ListMessagesParams{
	ConversationID: "conv_exemplo_01",
	Fields:         "id,message,from,created_time",
	Limit:          &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageConversations

Lista conversas do Direct vinculadas à conta profissional com filtro opcional por IGSID do cliente ou plataforma.

**Quando usar:** Quando você precisa encontrar rapidamente a conversa existente com um cliente específico pelo UserID dele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageConversations(ctx context.Context, in ListPageConversationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar à próxima página de conversas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de conversas por página. |
| `in.Fields` | `string` | Não | Campos exatos separados por vírgula para cada conversa. |
| `in.UserID` | `string` | Não | Identificador IGSID opcional para filtrar a conversa com um cliente específico. |
| `in.Platform` | `string` | Não | Filtro opcional de plataforma das conversas. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta Comercial. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta (padrão "v26.0"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Coleção paginada de conversas correspondentes ao filtro, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(15)
res, _, err := client.ListPageConversations(ctx, instagram.ListPageConversationsParams{
	IGUserID: "17841400000000001",
	Platform: "instagram",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPostComments

Ferramenta descontinuada que retorna os comentários de uma publicação específica do Instagram.

**Quando usar:** Ao manter fluxos antigos de triagem de comentários ligados ao slug INSTAGRAM_GET_POST_COMMENTS.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPostComments(ctx context.Context, in ListPostCommentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar à próxima página de comentários. |
| `in.Limit` | `*int64` | Não | Número máximo de comentários por página (até 100). |
| `in.Before` | `string` | Não | Cursor para retroceder à página anterior. |
| `in.Fields` | `string` | Não | Campos separados por vírgula retornados em cada comentário. |
| `in.IGPostID` | `string` | Sim | Identificador numérico obrigatório da publicação. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de comentários do post em JSON bruto, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListPostComments(ctx, instagram.ListPostCommentsParams{
	IGPostID: "17858625294504375",
	Fields:   "id,text,username,timestamp",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListStories

Lista os Stories que ainda estão visíveis no perfil profissional (publicados nas últimas 24 horas).

**Quando usar:** Para conferir os Stories ativos no ar e coletar os IDs antes de consultar o alcance ou as respostas de cada um.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListStories(ctx context.Context, in ListStoriesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar para a próxima página de Stories. |
| `in.Limit` | `*int64` | Não | Número máximo de Stories trazidos em cada página. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior de Stories. |
| `in.Fields` | `string` | Não | Campos separados por vírgula pedidos para cada Story. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta; quando vazio, consulta a conta autenticada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Coleção paginada de Stories ativos em ToolResult.Data, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.ListStories(ctx, instagram.ListStoriesParams{
	IGUserID: "17841400000000001",
	Fields:   "id,media_type,timestamp",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListSubscribedApps

Lista quais aplicativos da Meta estão inscritos para receber notificações de webhook da conta conectada.

**Quando usar:** Ao diagnosticar por que comentários ou mensagens não estão chegando ao seu servidor de webhooks.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSubscribedApps(ctx context.Context, in ListSubscribedAppsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API da Meta (padrão "v26.0"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de aplicativos inscritos e campos ativos em JSON, acompanhada da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ListSubscribedApps(ctx, instagram.ListSubscribedAppsParams{
	GraphAPIVersion: "v26.0",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListTaggedMedia

Lista publicações feitas por outras contas do Instagram nas quais o seu perfil foi marcado.

**Quando usar:** Para monitorar clientes ou parceiros que marcaram a loja em fotos e acompanhar repercussão orgânica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTaggedMedia(ctx context.Context, in ListTaggedMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para buscar a página seguinte de marcações. |
| `in.Limit` | `*int64` | Não | Quantidade de itens por página (padrão 25, máximo 100). |
| `in.Before` | `string` | Não | Cursor para retroceder à página anterior. |
| `in.Fields` | `string` | Não | Campos separados por vírgula retornados para cada mídia marcada. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta marcada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na listagem (padrão "v26.0"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de mídias onde a conta aparece marcada com cursores de paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListTaggedMedia(ctx, instagram.ListTaggedMediaParams{
	IGUserID: "17841400000000001",
	Fields:   "id,caption,permalink,timestamp",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListUserMedia

Ferramenta descontinuada que lista as publicações de uma conta com filtros de período (Since e Until) e seleção de campos.

**Quando usar:** Para varrer o histórico de posts de uma conta em um intervalo de datas quando o fluxo ainda usa INSTAGRAM_GET_IG_USER_MEDIA.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUserMedia(ctx context.Context, in ListUserMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação para continuar a leitura a partir da página anterior. |
| `in.Limit` | `*int64` | Não | Número máximo de publicações por página (padrão 25, máximo 100). |
| `in.Since` | `*int64` | Não | Timestamp Unix para trazer apenas publicações criadas depois desse horário. |
| `in.Until` | `*int64` | Não | Timestamp Unix para trazer apenas publicações criadas antes desse horário. |
| `in.Before` | `string` | Não | Cursor para navegar para a página anterior. |
| `in.Fields` | `string` | Não | Campos separados por vírgula selecionados em cada publicação. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta Comercial ou de Criador. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na consulta (como "v21.0"). |
| `in.AutoResolveFbPageID` | `*bool` | Não | Campo legado mantido sem efeito por compatibilidade. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Coleção paginada de publicações filtradas em JSON bruto, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListUserMedia(ctx, instagram.ListUserMediaParams{
	IGUserID: "17841400000000001",
	Fields:   "id,caption,media_type,permalink",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListWelcomeFlows

Lista todos os fluxos de mensagens de boas-vindas cadastrados na conta profissional.

**Quando usar:** Para exibir no painel administrativo quais fluxos existem e capturar o FlowID de cada um.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListWelcomeFlows(ctx context.Context, in ListWelcomeFlowsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para carregar a página seguinte de fluxos. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de fluxos devolvidos por página. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com os fluxos cadastrados e cursor de paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListWelcomeFlows(ctx, instagram.ListWelcomeFlowsParams{
	IGUserID: "17841400000000001",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.MarkSeen

Marca como visualizadas as mensagens enviadas por um cliente no Instagram Direct, exibindo a confirmação de leitura na conversa.

**Quando usar:** Assim que um atendente abre a conversa no painel ou o robô começa a processar a mensagem do cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MarkSeen(ctx context.Context, in MarkSeenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta Comercial. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do contato cuja conversa será marcada como vista. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na ação (como "v21.0"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação do registro de leitura no payload do Composio, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.MarkSeen(ctx, instagram.MarkSeenParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PublishCarousel

Executa o fluxo completo de um carrossel de 2 a 20 slides: cria cada contêiner filho, aguarda todos atingirem FINISHED, monta o contêiner pai, espera novamente e publica no feed.

**Quando usar:** Como caminho principal para publicar galerias de fotos e vídeos sem precisar orquestrar contêineres filhos nem polling manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishCarousel(ctx context.Context, req PublishCarouselRequest) (PublishCarouselResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `req.IGUserID` | `string` | Não | Identificador numérico obrigatório da conta profissional que publicará o carrossel. |
| `req.Items.ImageURL` | `string` | Não | Endereço HTTP/HTTPS público da foto do slide para a Meta baixar. |
| `req.Items.VideoURL` | `string` | Não | Endereço HTTP/HTTPS público do vídeo do slide para a Meta baixar e processar. |
| `req.Items.AltText` | `string` | Não | Texto alternativo de acessibilidade exibido por leitores de tela em slides de imagem (até 1.000 caracteres). |
| `req.Caption` | `string` | Não | Legenda exibida no carrossel publicado, com até 2.200 caracteres. |

**Retorno:** `(PublishCarouselResult, error)`. PublishCarouselResult com os IDs dos slides criados, o contêiner pai, o último status e o MediaID publicado, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ChildContainerIDs` | `[]string` | Identificadores dos contêineres filhos criados até o ponto em que o fluxo terminou ou falhou. |
| `CarouselContainerID` | `string` | Identificador do contêiner pai do carrossel, quando essa etapa já tiver sido concluída. |
| `LastStatus` | `string` | Último estado de processamento observado na Meta antes de encerrar. |
| `MediaID` | `string` | Identificador da publicação no ar no Instagram quando o carrossel é publicado com sucesso. |
| `PublishLogID` | `string` | Identificador de log no Composio referente à chamada final de publicação. |

**Erros para tratar:**

- `ErrMediaNotReady`: Algum slide ou o contêiner pai falhou, expirou ou não terminou o processamento dentro do limite de tentativas. Nada é publicado nesse caso.
- `ErrPublishResultUncertain`: A publicação concluiu sem devolver media_id. Confira o perfil antes de repetir para evitar carrossel duplicado.
- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, err := client.PublishCarousel(ctx, instagram.PublishCarouselRequest{
	IGUserID: "17841400000000001",
	Caption:  "Detalhes do novo tênis esportivo em 2 ângulos.",
	Items: []instagram.CarouselItem{
		{ImageURL: "https://cdn.example.com/tenis-frente.jpg", AltText: "Vista frontal do tênis branco"},
		{ImageURL: "https://cdn.example.com/tenis-lateral.jpg", AltText: "Vista lateral com solado emborrachado"},
	},
})
if err != nil {
	return err
}
fmt.Println(res.MediaID)
```

### Client.PublishMedia

Publica imediatamente no perfil do Instagram um contêiner já criado por CreateMedia ou CreateCarousel e pronto no estado FINISHED. A publicação aparece na hora para os seguidores.

**Quando usar:** Na segunda e última etapa do fluxo manual de publicação, depois de confirmar que o contêiner terminou de processar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishMedia(ctx context.Context, in PublishMediaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta profissional ou "me" para a conta autenticada. |
| `in.CreationID` | `string` | Sim | Identificador numérico obrigatório do contêiner gerado antes por CreateMedia, CreateMediaContainer ou CreateCarousel. |
| `in.MaxWaitSeconds` | `*int64` | Não | Tempo máximo em segundos que a ferramenta aguarda o contêiner chegar a FINISHED antes de publicar. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na publicação. |
| `in.PollIntervalSeconds` | `*float64` | Não | Intervalo em segundos entre verificações de status enquanto o contêiner processa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON bruto contendo o identificador da mídia publicada no perfil, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
criado, _, err := client.CreateMedia(ctx, instagram.CreateMediaParams{
	IGUserID: "17841400000000001",
	ImageURL: "https://cdn.example.com/novidade.jpg",
	Caption:  "Novidade disponível na loja física e no site.",
})
if err != nil {
	return err
}
var cont struct{ ID string `json:"id"` }
if err := criado.Decode(&cont); err != nil {
	return err
}
pub, _, err := client.PublishMedia(ctx, instagram.PublishMediaParams{
	IGUserID:   "17841400000000001",
	CreationID: cont.ID,
})
if err != nil {
	return err
}
fmt.Println(string(pub.Data))
```

### Client.PublishPhoto

Cria o contêiner de uma foto, aguarda o processamento atingir FINISHED na Meta e publica a imagem no feed da conta em uma única chamada.

**Quando usar:** Sempre que quiser publicar uma foto com legenda e texto alternativo sem gerenciar polling nem chamadas separadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishPhoto(ctx context.Context, req PublishPhotoRequest) (PublishPhotoResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `req.IGUserID` | `string` | Não | Identificador numérico obrigatório da conta Comercial ou de Criador. |
| `req.ImageURL` | `string` | Não | Endereço HTTP/HTTPS público da foto para a Meta baixar. |
| `req.Caption` | `string` | Não | Legenda opcional da foto, com até 2.200 caracteres. |
| `req.AltText` | `string` | Não | Texto alternativo opcional de acessibilidade para a imagem (até 1.000 caracteres). |

**Retorno:** `(PublishPhotoResult, error)`. PublishPhotoResult com ContainerID, Status, MediaID publicado e PublishLogID, além de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContainerID` | `string` | Identificador do contêiner rascunho criado na primeira etapa. |
| `Status` | `string` | Último estado de processamento retornado pela Meta antes de publicar ou falhar. |
| `MediaID` | `string` | Identificador da foto já publicada no perfil do Instagram. |
| `PublishLogID` | `string` | Identificador do log de execução da chamada final de publicação no Composio. |

**Erros para tratar:**

- `ErrMediaNotReady`: A imagem falhou no download pela Meta, expirou ou não chegou a FINISHED no prazo configurado.
- `ErrPublishResultUncertain`: A chamada final de publicação não trouxe media_id. Verifique o perfil antes de publicar novamente.
- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, err := client.PublishPhoto(ctx, instagram.PublishPhotoRequest{
	IGUserID: "17841400000000001",
	ImageURL: "https://cdn.example.com/cafe-manha.jpg",
	Caption:  "Pão quentinho saindo agora do forno.",
	AltText:  "Cesta de pães artesanais sobre balcão de madeira",
})
if err != nil {
	return err
}
fmt.Println(res.MediaID)
```

### Client.PublishVideo

Envia a URL de um vídeo para criar o contêiner (Reel por padrão ou Story), aguarda a transcodificação atingir FINISHED e publica no perfil.

**Quando usar:** Para publicar Reels ou Stories em vídeo com capa personalizada sem escrever o laço de verificação de status.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishVideo(ctx context.Context, req PublishVideoRequest) (PublishVideoResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `req.IGUserID` | `string` | Não | Identificador numérico obrigatório da conta profissional. |
| `req.VideoURL` | `string` | Não | Endereço HTTP/HTTPS público do arquivo de vídeo. |
| `req.MediaType` | `string` | Não | Formato do vídeo no Instagram, como "REELS" (padrão quando vazio) ou "STORIES". |
| `req.Caption` | `string` | Não | Legenda opcional exibida no vídeo publicado (até 2.200 caracteres). |
| `req.CoverURL` | `string` | Não | Endereço HTTP/HTTPS público de uma imagem de capa personalizada. |

**Retorno:** `(PublishVideoResult, error)`. PublishVideoResult contendo ContainerID, último Status, MediaID no ar e PublishLogID, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ContainerID` | `string` | Identificador do contêiner de vídeo criado na etapa inicial. |
| `Status` | `string` | Último estado observado durante a espera de processamento na Meta. |
| `MediaID` | `string` | Identificador do Reel ou Story publicado no Instagram. |
| `PublishLogID` | `string` | Identificador do log da chamada de publicação no Composio. |

**Erros para tratar:**

- `ErrMediaNotReady`: A transcodificação falhou, o contêiner expirou ou ultrapassou o limite de tentativas de polling.
- `ErrPublishResultUncertain`: O vídeo pode já estar publicado, mas sem media_id na resposta. Confira o perfil antes de repetir.
- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, err := client.PublishVideo(ctx, instagram.PublishVideoRequest{
	IGUserID:  "17841400000000001",
	VideoURL:  "https://cdn.example.com/bastidores.mp4",
	MediaType: "REELS",
	Caption:   "Um minuto nos bastidores da produção de hoje.",
	CoverURL:  "https://cdn.example.com/capa-bastidores.jpg",
})
if err != nil {
	return err
}
fmt.Println(res.MediaID)
```

### Client.ReactToMessage

Adiciona ou remove uma reação com emoji em uma mensagem específica dentro do Instagram Direct.

**Quando usar:** Para sinalizar rapidamente com um emoji que o pedido ou comprovante enviado pelo cliente foi recebido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReactToMessage(ctx context.Context, in ReactToMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Action` | `string` | Não | Ação desejada sobre a reação: "react" para aplicar ou "unreact" para remover. |
| `in.Reaction` | `string` | Não | Emoji UTF-8 não vazio aplicado à mensagem quando Action for "react". |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.MessageID` | `string` | Sim | Identificador obrigatório da mensagem que receberá ou perderá a reação. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do participante da conversa. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na reação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da reação aplicada ou removida em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ReactToMessage(ctx, instagram.ReactToMessageParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	MessageID:   "mid_exemplo_01",
	Action:      "react",
	Reaction:    "❤️",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ReplyToComment

Ferramenta descontinuada que publica uma resposta embaixo de um comentário em uma mídia da própria conta.

**Quando usar:** Somente em integrações antigas presas a INSTAGRAM_REPLY_TO_COMMENT; em código novo, use CreateCommentReply.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplyToComment(ctx context.Context, in ReplyToCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Sim | Texto obrigatório da resposta, sujeito às políticas de conteúdo do Instagram. |
| `in.IGCommentID` | `string` | Sim | Identificador obrigatório do comentário em publicação pertencente à conta conectada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload bruto com o identificador da resposta publicada, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ReplyToComment(ctx, instagram.ReplyToCommentParams{
	IGCommentID: "17900000000000099",
	Message:     "Obrigado pelo carinho! Qualquer dúvida estamos por aqui.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ReplyToMention

Publica um comentário em uma foto, vídeo ou comentário de outra conta onde o seu perfil foi marcado com @menção.

**Quando usar:** Para agradecer ou atender um cliente que mencionou o @ da loja na legenda ou nos comentários de outro perfil.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplyToMention(ctx context.Context, in ReplyToMentionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Sim | Texto obrigatório da resposta pública à menção. |
| `in.MediaID` | `string` | Sim | Identificador obrigatório da publicação onde a conta foi mencionada. |
| `in.CommentID` | `string` | Não | Identificador opcional do comentário específico onde ocorreu a menção. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta profissional que foi mencionada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do comentário criado na publicação mencionada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.ReplyToMention(ctx, instagram.ReplyToMentionParams{
	IGUserID: "17841400000000001",
	MediaID:  "17858625294509999",
	Message:  "Adoramos ver o pedido chegando aí! Muito obrigado pela marcação.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendAttachment

Envia um arquivo de áudio, vídeo ou PDF dentro de uma conversa no Instagram Direct.

**Quando usar:** Para encaminhar um catálogo em PDF, um áudio explicativo ou um vídeo curto de demonstração ao cliente no atendimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendAttachment(ctx context.Context, in SendAttachmentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário no Direct. |
| `in.AttachmentURL` | `string` | Não | Endereço HTTP/HTTPS público do áudio, vídeo ou PDF. |
| `in.AttachmentFile` | `json.RawMessage` | Não | Arquivo local de áudio, vídeo ou PDF exposto via URL temporária pela ferramenta. |
| `in.AttachmentType` | `string` | Não | Tipo do anexo enviado: "audio", "video" ou "file". |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.UseHumanAgentTag` | `*bool` | Não | Quando verdadeiro, marca o envio com a tag HUMAN_AGENT da Meta para atendimento humano elegível. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem com anexo entregue ao cliente em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendAttachment(ctx, instagram.SendAttachmentParams{
	IGUserID:       "17841400000000001",
	RecipientID:    "17841400000000999",
	AttachmentType: "file",
	AttachmentURL:  "https://cdn.example.com/catalogo-outono.pdf",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendButtonTemplate

Envia no Direct uma mensagem com texto acompanhado de botões clicáveis (como abrir site ou disparar uma opção do atendimento).

**Quando usar:** Para guiar o cliente a escolher uma ação direta no chat, como abrir a página de rastreio ou falar com o suporte.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendButtonTemplate(ctx context.Context, in SendButtonTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Text` | `string` | Sim | Texto principal obrigatório exibido acima dos botões. |
| `in.Buttons` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON definindo os botões exibidos abaixo do texto. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário no Direct. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.UseHumanAgentTag` | `*bool` | Não | Aplica a tag HUMAN_AGENT da Meta quando o envio ocorre em resposta humana elegível. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem com botões entregue na conversa, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendButtonTemplate(ctx, instagram.SendButtonTemplateParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	Text:        "Escolha o que você precisa fazer agora:",
	Buttons: []json.RawMessage{
		json.RawMessage(`{"type":"web_url","url":"https://example.com/rastreio","title":"Rastrear pedido"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendGenericTemplate

Envia cartões em formato de carrossel no Instagram Direct, cada um com imagem, título, subtítulo e botões.

**Quando usar:** Para mostrar opções de produtos com foto, preço e botão de compra direto na conversa do cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendGenericTemplate(ctx context.Context, in SendGenericTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Elements` | `[]json.RawMessage` | Sim | Lista obrigatória de cartões em JSON exibidos em carrossel na conversa. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário no Direct. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.UseHumanAgentTag` | `*bool` | Não | Sinaliza o envio com a tag HUMAN_AGENT da Meta quando elegível. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem com cartões enviada ao destinatário, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendGenericTemplate(ctx, instagram.SendGenericTemplateParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	Elements: []json.RawMessage{
		json.RawMessage(`{"title":"Jaqueta Jeans","subtitle":"R$ 249,90","image_url":"https://cdn.example.com/jaqueta.jpg"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendImage

Envia uma foto por URL pública diretamente para um cliente em uma conversa do Instagram Direct.

**Quando usar:** Para mandar a foto de um produto, tabela de medidas ou comprovante visual durante o atendimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendImage(ctx context.Context, in SendImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ImageURL` | `string` | Sim | Endereço HTTP/HTTPS público obrigatório da imagem. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta Comercial. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio (como "v21.0"). |
| `in.UseHumanAgentTag` | `*bool` | Não | Aplica a tag HUMAN_AGENT da Meta para respostas humanas dentro da janela estendida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem de imagem entregue no Direct, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendImage(ctx, instagram.SendImageParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	ImageURL:    "https://cdn.example.com/tabela-medidas.jpg",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendImages

Envia várias fotos juntas em uma única mensagem dentro do Instagram Direct.

**Quando usar:** Para mostrar mais de uma cor ou ângulo de um produto de uma vez só sem poluir a conversa com várias mensagens separadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendImages(ctx context.Context, in SendImagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Images` | `[]string` | Sim | Lista obrigatória com as URLs públicas das imagens enviadas juntas. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.UseHumanAgentTag` | `*bool` | Não | Aplica a tag HUMAN_AGENT da Meta quando a resposta humana for elegível. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem enviada com o conjunto de imagens, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendImages(ctx, instagram.SendImagesParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	Images: []string{
		"https://cdn.example.com/bolsa-preta.jpg",
		"https://cdn.example.com/bolsa-caramelo.jpg",
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendPrivateReply

Envia uma mensagem privada no Instagram Direct para a pessoa que escreveu um comentário público em uma publicação da conta.

**Quando usar:** Quando um cliente comenta "quero" ou pede preço no post e a loja quer continuar o atendimento no privado sem expor dados pessoais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendPrivateReply(ctx context.Context, in SendPrivateReplyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Sim | Texto obrigatório da mensagem enviada no privado. |
| `in.IGUserID` | `string` | Não | Identificador numérico opcional da conta profissional que envia a resposta. |
| `in.IGCommentID` | `string` | Sim | Identificador numérico obrigatório do comentário cujo autor receberá a mensagem privada. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificadores da mensagem privada enviada e do destinatário em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendPrivateReply(ctx, instagram.SendPrivateReplyParams{
	IGUserID:    "17841400000000001",
	IGCommentID: "17900000000000099",
	Message:     "Oi! Vi seu comentário na foto da jaqueta. Quer que eu te passe as medidas?",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendQuickReplies

Envia uma pergunta no Direct acompanhada de botões de resposta rápida que somem assim que o cliente toca em uma opção.

**Quando usar:** Em triagens rápidas de atendimento, como perguntar o tamanho desejado ou o motivo do contato.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendQuickReplies(ctx context.Context, in SendQuickRepliesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Text` | `string` | Sim | Pergunta ou texto obrigatório exibido acima das opções rápidas. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário. |
| `in.QuickReplies` | `[]json.RawMessage` | Sim | Lista obrigatória de opções rápidas clicáveis exibidas ao cliente. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.UseHumanAgentTag` | `*bool` | Não | Aplica a tag HUMAN_AGENT da Meta para atendimento humano elegível. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem com opções rápidas enviada, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendQuickReplies(ctx, instagram.SendQuickRepliesParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	Text:        "Qual tamanho você procura?",
	QuickReplies: []json.RawMessage{
		json.RawMessage(`{"content_type":"text","title":"Tamanho P","payload":"TAM_P"}`),
		json.RawMessage(`{"content_type":"text","title":"Tamanho M","payload":"TAM_M"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendSticker

Envia uma figurinha do Instagram (como o coração like_heart) em uma conversa do Direct.

**Quando usar:** Para encerrar um atendimento de forma simpática ou responder a um elogio sem escrever um texto longo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendSticker(ctx context.Context, in SendStickerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Sticker` | `string` | Não | Tipo de figurinha do Instagram a enviar, como "like_heart". |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.UseHumanAgentTag` | `*bool` | Não | Aplica a tag HUMAN_AGENT da Meta quando elegível. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem de figurinha enviada ao cliente, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendSticker(ctx, instagram.SendStickerParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	Sticker:     "like_heart",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendTextMessage

Envia uma mensagem de texto no Instagram Direct para um cliente, podendo responder citando uma mensagem anterior pelo ReplyToMessageID.

**Quando usar:** No atendimento diário pelo Direct para responder dúvidas, enviar links de pagamento ou atualizar o status de um pedido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendTextMessage(ctx context.Context, in SendTextMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Text` | `string` | Sim | Conteúdo textual obrigatório da mensagem entregue ao cliente. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta Comercial (opcional ao usar /me/messages). |
| `in.RecipientID` | `string` | Sim | Identificador IGSID real obrigatório obtido em ListConversations ou ListMessages. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.ReplyToMessageID` | `string` | Não | Identificador opcional (mid) de uma mensagem anterior para responder citando-a. |
| `in.UseHumanAgentTag` | `*bool` | Não | Aplica a tag HUMAN_AGENT da Meta em respostas humanas elegíveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem de texto entregue e do destinatário em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SendTextMessage(ctx, instagram.SendTextMessageParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	Text:        "Oi! Seu pedido #4821 já foi separado e sai para entrega ainda hoje.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetCommentHidden

Esconde ou volta a exibir um comentário em uma mídia da conta. Quando oculto, outros seguidores deixam de vê-lo, mas o autor continua vendo o próprio comentário.

**Quando usar:** Para moderar comentários inconvenientes ou links de concorrentes sem apagar o registro nem alertar imediatamente quem comentou.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetCommentHidden(ctx context.Context, in SetCommentHiddenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Hide` | `bool` | Sim | Quando verdadeiro, esconde o comentário dos demais visitantes; quando falso, volta a exibi-lo. |
| `in.IGCommentID` | `string` | Sim | Identificador numérico obrigatório do comentário moderado. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na moderação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação do novo estado de visibilidade do comentário em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SetCommentHidden(ctx, instagram.SetCommentHiddenParams{
	IGCommentID: "17900000000000099",
	Hide:        true,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetCommentsEnabled

Abre ou fecha a caixa de comentários de uma publicação já no ar no perfil da conta.

**Quando usar:** Para travar novos comentários em comunicados sensíveis ou reabrir a interação quando a moderação estiver disponível.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetCommentsEnabled(ctx context.Context, in SetCommentsEnabledParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGMediaID` | `string` | Sim | Identificador numérico obrigatório da publicação pertencente à conta. |
| `in.CommentEnabled` | `bool` | Sim | Quando verdadeiro, libera novos comentários; quando falso, bloqueia comentários na publicação. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na alteração. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da alteração na disponibilidade de comentários, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SetCommentsEnabled(ctx, instagram.SetCommentsEnabledParams{
	IGMediaID:      "17858625294504375",
	CommentEnabled: false,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetPersistentMenu

Configura o menu fixo exibido dentro da conversa do Direct para que o cliente acesse atalhos da loja a qualquer momento.

**Quando usar:** Para manter opções permanentes como "Ver catálogo", "Trocas e devoluções" e "Falar com atendente" sempre acessíveis no chat.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetPersistentMenu(ctx context.Context, in SetPersistentMenuParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional. |
| `in.PersistentMenu` | `[]json.RawMessage` | Não | Lista obrigatória com a definição padrão do menu e eventuais traduções por idioma. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na configuração. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da gravação do menu fixo em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SetPersistentMenu(ctx, instagram.SetPersistentMenuParams{
	IGUserID: "17841400000000001",
	PersistentMenu: []json.RawMessage{
		json.RawMessage(`{"locale":"default","call_to_actions":[{"type":"web_url","title":"Visitar loja","url":"https://example.com"}]}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetTypingIndicator

Liga ou desliga o indicador visual de digitando na janela do Direct para o cliente saber que a resposta está sendo preparada.

**Quando usar:** Enquanto o sistema consulta estoque ou gera uma resposta mais demorada, evitando que o cliente ache que a conversa travou.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetTypingIndicator(ctx context.Context, in SetTypingIndicatorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IsTyping` | `bool` | Sim | Quando verdadeiro, exibe os pontinhos de digitando; quando falso, desliga o indicador. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na ação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da mudança do indicador de digitação em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SetTypingIndicator(ctx, instagram.SetTypingIndicatorParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	IsTyping:    true,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SharePostInMessage

Compartilha uma publicação já no ar da própria conta dentro de uma conversa no Instagram Direct.

**Quando usar:** Quando um cliente pergunta sobre uma peça específica e você quer enviar o post correspondente direto no chat.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SharePostInMessage(ctx context.Context, in SharePostInMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IGPostID` | `string` | Sim | Identificador obrigatório de uma publicação no ar pertencente à conta da empresa. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional; assume "me" se omitido. |
| `in.RecipientID` | `string` | Sim | Identificador IGSID obrigatório do destinatário. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no envio. |
| `in.UseHumanAgentTag` | `*bool` | Não | Aplica a tag HUMAN_AGENT da Meta quando elegível. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da mensagem com a publicação compartilhada, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.SharePostInMessage(ctx, instagram.SharePostInMessageParams{
	IGUserID:    "17841400000000001",
	RecipientID: "17841400000000999",
	IGPostID:    "17858625294504375",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateMessengerProfile

Grava ou substitui as perguntas iniciais (quebra-gelos) que aparecem como atalhos clicáveis quando um cliente abre o Direct da conta pela primeira vez.

**Quando usar:** Para oferecer atalhos prontos como "Horário de funcionamento" ou "Acompanhar pedido" logo na entrada do Direct.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateMessengerProfile(ctx context.Context, in UpdateMessengerProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Locale` | `string` | Não | Código de idioma aplicado à lista principal de quebra-gelos, como "pt_BR". |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta Comercial. |
| `in.IceBreakers` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON com pergunta e payload exibidos no início da conversa. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na atualização. |
| `in.LocalizedIceBreakers` | `[]json.RawMessage` | Não | Conjuntos extras opcionais de quebra-gelos traduzidos para outros idiomas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da gravação do perfil de mensagens no payload bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.UpdateMessengerProfile(ctx, instagram.UpdateMessengerProfileParams{
	IGUserID: "17841400000000001",
	Locale:   "pt_BR",
	IceBreakers: []json.RawMessage{
		json.RawMessage(`{"question":"Qual o horário de funcionamento?","payload":"HORARIO"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateWelcomeFlow

Altera o nome, as plataformas elegíveis ou as etapas de um fluxo de mensagens de boas-vindas já cadastrado.

**Quando usar:** Para atualizar o texto de recepção ou ajustar opções do menu de boas-vindas sem precisar apagar e recriar o fluxo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateWelcomeFlow(ctx context.Context, in UpdateWelcomeFlowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Não | Novo nome do fluxo de boas-vindas. |
| `in.FlowID` | `string` | Sim | Identificador obrigatório do fluxo de boas-vindas a atualizar. |
| `in.IGUserID` | `string` | Não | Identificador numérico da conta profissional. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada na atualização. |
| `in.EligiblePlatforms` | `[]json.RawMessage` | Não | Nova lista de plataformas onde o fluxo poderá atuar. |
| `in.WelcomeMessageFlow` | `[]json.RawMessage` | Não | Nova sequência de etapas que substituirá o fluxo atual. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação do fluxo atualizado no payload bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.UpdateWelcomeFlow(ctx, instagram.UpdateWelcomeFlowParams{
	IGUserID: "17841400000000001",
	FlowID:   "flow_exemplo_01",
	Name:     "Boas-vindas inverno",
	WelcomeMessageFlow: []json.RawMessage{
		json.RawMessage(`{"message":{"text":"Bem-vindo à nova coleção de inverno!"}}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadAttachment

Faz o upload prévio de uma imagem na Meta para gerar um attachment_id reutilizável em vários envios no Direct sem subir o arquivo toda vez.

**Quando usar:** Quando a mesma imagem (como tabela de medidas ou banner promocional) será disparada para muitos clientes no atendimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadAttachment(ctx context.Context, in UploadAttachmentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ImageURL` | `string` | Não | Endereço HTTP/HTTPS público da imagem que a Meta armazenará para reutilização. |
| `in.IGUserID` | `string` | Sim | Identificador numérico obrigatório da conta profissional. |
| `in.ImageFile` | `json.RawMessage` | Não | Arquivo de imagem enviado pela ferramenta para hospedagem temporária e upload. |
| `in.GraphAPIVersion` | `string` | Não | Versão da Graph API usada no upload. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do anexo salvo (attachment_id) em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto com a resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.UploadAttachment(ctx, instagram.UploadAttachmentParams{
	IGUserID: "17841400000000001",
	ImageURL: "https://cdn.example.com/tabela-medidas.jpg",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Devolve a versão do toolkit do Instagram atualmente configurada nesta instância do cliente.

**Quando usar:** Para registrar em logs de inicialização ou suporte qual revisão do toolkit está fixada no cliente.

**Rota da API:** Leitura local do campo guardado no cliente Go, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com a versão ativa do toolkit (padrão DefaultVersion).

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
fmt.Println(client.Version())
```

## Opções de configuração

### WithConnectedAccountID

Configura o identificador padrão da conta conectada do Instagram no Composio enviado em todas as chamadas.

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
c, err := instagram.NewClientFromEnv(instagram.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithMaxPollAttempts

Altera o limite máximo de consultas de status feitas pelos atalhos PublishPhoto, PublishVideo e PublishCarousel antes de desistir.

**Quando usar:** Ao publicar vídeos mais longos que demoram mais para terminar a transcodificação na Meta.

```go
func WithMaxPollAttempts(n int) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int` | Sim | Número inteiro maior ou igual a 1 indicando quantas verificações executar (padrão 20). |

**Retorno:** `Option`. Option que redefine o limite de tentativas de polling no cliente.

**Exemplo:**

```go
c, err := instagram.NewClientFromEnv(instagram.WithMaxPollAttempts(40))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithPollInterval

Define o tempo de espera entre cada verificação de status de processamento nos atalhos de publicação.

**Quando usar:** Para espaçar mais as consultas em vídeos pesados ou reduzir o intervalo em testes automatizados.

```go
func WithPollInterval(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração estritamente positiva de espera entre consultas (padrão 3 segundos). |

**Retorno:** `Option`. Option que ajusta o intervalo de polling no cliente.

**Exemplo:**

```go
c, err := instagram.NewClientFromEnv(instagram.WithPollInterval(5 * time.Second))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Define o identificador padrão do usuário final no Composio enviado em cada execução de ferramenta.

**Quando usar:** Em aplicações multiusuário onde o Composio resolve a conta conectada do Instagram a partir do usuário final.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final registrado no Composio. |

**Retorno:** `Option`. Option que grava o usuário final padrão no cliente.

**Exemplo:**

```go
c, err := instagram.NewClientFromEnv(instagram.WithUserID("loja_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada (DefaultVersion) do toolkit do Instagram usada nas chamadas ao Composio.

**Quando usar:** Quando você precisa fixar ou validar uma revisão específica do toolkit antes de atualizar o padrão do sistema.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Texto não vazio com o identificador da versão do toolkit do Instagram. |

**Retorno:** `Option`. Option que substitui a versão do toolkit no cliente.

**Exemplo:**

```go
c, err := instagram.NewClientFromEnv(instagram.WithVersion("20261225_00"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Constrói um cliente tipado do Instagram usando um cliente base *composio.Client já inicializado.

**Quando usar:** Quando o sistema compartilha uma mesma conexão do Composio entre vários SDKs ou aplica transporte HTTP próprio.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base *composio.Client já autenticado com a chave da API do Composio. |
| `opts` | `...Option` | Não | Opções opcionais como WithConnectedAccountID, WithUserID, WithVersion, WithPollInterval e WithMaxPollAttempts. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para uso concorrente, ou erro se o cliente base ou alguma opção for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := instagram.NewClient(
	base,
	instagram.WithConnectedAccountID("ca_exemplo_01"),
	instagram.WithUserID("loja_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa o cliente base do Composio e o cliente do Instagram lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_INSTAGRAM_* do ambiente.

**Quando usar:** Na subida rápida de servidores, workers ou CLIs que recebem credenciais e conta conectada por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais que sobrescrevem os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para Client configurado, ou erro caso faltem credenciais obrigatórias ou alguma opção falhe.

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a operação (por exemplo, token expirado 190, mídia ainda em processamento 9007, bloqueio temporário 368 ou permissão ausente 10). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada à Meta, geralmente por conta conectada inválida, configuração de autenticação incompleta ou parâmetro obrigatório ausente. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou incorreta (HTTP 401). Confira COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo indicado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou exclusões, verifique a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Confira no Instagram se o post, comentário ou mensagem já foi registrado antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
c, err := instagram.NewClientFromEnv(instagram.WithVersion(instagram.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultMaxPollAttempts` | `20` | Quantidade padrão de 20 verificações de status antes de um atalho de publicação interromper a espera com ErrMediaNotReady. |
| `DefaultPollInterval` | `-` | Intervalo padrão de 3 segundos entre consultas consecutivas de status do contêiner nos atalhos de publicação. |
| `DefaultVersion` | `"20261225_00"` | Versão fixada do toolkit do Instagram no Composio ("20261225_00") aplicada por NewClient quando WithVersion não é informada. |
| `SlugCreateCarousel` | `"INSTAGRAM_CREATE_CAROUSEL_CONTAINER"` | Identificador INSTAGRAM_CREATE_CAROUSEL_CONTAINER da ferramenta que agrupa itens já preparados em um contêiner de carrossel, ainda sem publicar. |
| `SlugCreateComment` | `"INSTAGRAM_POST_IG_MEDIA_COMMENTS"` | Identificador INSTAGRAM_POST_IG_MEDIA_COMMENTS da ferramenta que publica um novo comentário em uma foto, vídeo, Reel ou carrossel. |
| `SlugCreateCommentReply` | `"INSTAGRAM_POST_IG_COMMENT_REPLIES"` | Identificador INSTAGRAM_POST_IG_COMMENT_REPLIES da ferramenta que publica uma resposta embaixo de um comentário existente. |
| `SlugCreateMedia` | `"INSTAGRAM_POST_IG_USER_MEDIA"` | Identificador INSTAGRAM_POST_IG_USER_MEDIA da ferramenta que cria o contêiner de mídia (foto, vídeo, Reel, Story ou item de carrossel) antes da publicação. |
| `SlugCreateMediaContainer` | `"INSTAGRAM_CREATE_MEDIA_CONTAINER"` | Identificador INSTAGRAM_CREATE_MEDIA_CONTAINER da ferramenta descontinuada para preparar um contêiner de mídia antes de publicar. |
| `SlugCreatePost` | `"INSTAGRAM_CREATE_POST"` | Identificador INSTAGRAM_CREATE_POST da ferramenta descontinuada para publicar um contêiner pronto no perfil. |
| `SlugCreateWelcomeFlow` | `"INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW"` | Identificador INSTAGRAM_CREATE_WELCOME_MESSAGE_FLOW da ferramenta que cria um fluxo automático de mensagens de boas-vindas no Direct. |
| `SlugDeleteComment` | `"INSTAGRAM_DELETE_COMMENT"` | Identificador INSTAGRAM_DELETE_COMMENT da ferramenta que apaga definitivamente um comentário em uma mídia da conta. |
| `SlugDeleteMessengerProfile` | `"INSTAGRAM_DELETE_MESSENGER_PROFILE"` | Identificador INSTAGRAM_DELETE_MESSENGER_PROFILE da ferramenta que remove configurações do perfil de mensagens, como perguntas iniciais. |
| `SlugDeleteWelcomeFlow` | `"INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW"` | Identificador INSTAGRAM_DELETE_WELCOME_MESSAGE_FLOW da ferramenta que exclui um fluxo de boas-vindas cadastrado na conta. |
| `SlugEnableWebhooks` | `"INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS"` | Identificador INSTAGRAM_ENABLE_WEBHOOK_SUBSCRIPTIONS da ferramenta que ativa o envio de eventos em tempo real (webhooks) para a conta. |
| `SlugGetComment` | `"INSTAGRAM_GET_COMMENT"` | Identificador INSTAGRAM_GET_COMMENT da ferramenta que consulta os dados de um comentário específico pelo identificador. |
| `SlugGetConversation` | `"INSTAGRAM_GET_CONVERSATION"` | Identificador INSTAGRAM_GET_CONVERSATION da ferramenta que consulta os metadados e participantes de uma conversa no Direct. |
| `SlugGetMedia` | `"INSTAGRAM_GET_IG_MEDIA"` | Identificador INSTAGRAM_GET_IG_MEDIA da ferramenta que busca legenda, tipo, link e contadores de uma publicação específica. |
| `SlugGetMediaInsights` | `"INSTAGRAM_GET_IG_MEDIA_INSIGHTS"` | Identificador INSTAGRAM_GET_IG_MEDIA_INSIGHTS da ferramenta que traz métricas de desempenho (alcance, curtidas, salvamentos) de uma publicação. |
| `SlugGetMessage` | `"INSTAGRAM_GET_MESSAGE"` | Identificador INSTAGRAM_GET_MESSAGE da ferramenta que lê o conteúdo e metadados de uma mensagem específica do Direct. |
| `SlugGetMessagingUserProfile` | `"INSTAGRAM_GET_MESSAGING_USER_PROFILE"` | Identificador INSTAGRAM_GET_MESSAGING_USER_PROFILE da ferramenta que consulta nome e foto de quem enviou mensagem no Direct. |
| `SlugGetMessengerProfile` | `"INSTAGRAM_GET_MESSENGER_PROFILE"` | Identificador INSTAGRAM_GET_MESSENGER_PROFILE da ferramenta que lê as configurações do perfil de mensagens da conta, como quebra-gelos. |
| `SlugGetMultipleNodes` | `"INSTAGRAM_GET_MULTIPLE_NODES"` | Identificador INSTAGRAM_GET_MULTIPLE_NODES da ferramenta que consulta até 50 objetos do Instagram Graph em uma única chamada. |
| `SlugGetPostInsights` | `"INSTAGRAM_GET_POST_INSIGHTS"` | Identificador INSTAGRAM_GET_POST_INSIGHTS da ferramenta descontinuada para consultar métricas de uma publicação. |
| `SlugGetPostStatus` | `"INSTAGRAM_GET_POST_STATUS"` | Identificador INSTAGRAM_GET_POST_STATUS da ferramenta que verifica se um contêiner de mídia já terminou de processar na Meta. |
| `SlugGetPublishingLimit` | `"INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT"` | Identificador INSTAGRAM_GET_IG_USER_CONTENT_PUBLISHING_LIMIT da ferramenta que consulta quantas publicações a conta ainda pode fazer nas próximas 24 horas. |
| `SlugGetUserInfo` | `"INSTAGRAM_GET_USER_INFO"` | Identificador INSTAGRAM_GET_USER_INFO da ferramenta que busca dados do perfil profissional conectado, como nome de usuário, biografia e seguidores. |
| `SlugGetUserInsights` | `"INSTAGRAM_GET_USER_INSIGHTS"` | Identificador INSTAGRAM_GET_USER_INSIGHTS da ferramenta que consulta métricas agregadas da conta, como alcance, visitas ao perfil e demografia. |
| `SlugGetWelcomeFlow` | `"INSTAGRAM_GET_WELCOME_MESSAGE_FLOW"` | Identificador INSTAGRAM_GET_WELCOME_MESSAGE_FLOW da ferramenta que traz os detalhes e etapas de um fluxo de boas-vindas. |
| `SlugListCommentReplies` | `"INSTAGRAM_GET_IG_COMMENT_REPLIES"` | Identificador INSTAGRAM_GET_IG_COMMENT_REPLIES da ferramenta que lista as respostas publicadas embaixo de um comentário. |
| `SlugListConversations` | `"INSTAGRAM_LIST_ALL_CONVERSATIONS"` | Identificador INSTAGRAM_LIST_ALL_CONVERSATIONS da ferramenta que lista as conversas da caixa de mensagens diretas da conta. |
| `SlugListLiveMedia` | `"INSTAGRAM_GET_IG_USER_LIVE_MEDIA"` | Identificador INSTAGRAM_GET_IG_USER_LIVE_MEDIA da ferramenta que lista transmissões ao vivo ativas na conta. |
| `SlugListMedia` | `"INSTAGRAM_GET_USER_MEDIA"` | Identificador INSTAGRAM_GET_USER_MEDIA da ferramenta descontinuada para listar publicações do perfil. |
| `SlugListMediaChildren` | `"INSTAGRAM_GET_IG_MEDIA_CHILDREN"` | Identificador INSTAGRAM_GET_IG_MEDIA_CHILDREN da ferramenta que lista cada foto ou vídeo interno de um carrossel publicado. |
| `SlugListMediaComments` | `"INSTAGRAM_GET_IG_MEDIA_COMMENTS"` | Identificador INSTAGRAM_GET_IG_MEDIA_COMMENTS da ferramenta descontinuada para listar comentários de uma mídia. |
| `SlugListMessages` | `"INSTAGRAM_LIST_ALL_MESSAGES"` | Identificador INSTAGRAM_LIST_ALL_MESSAGES da ferramenta que lista as mensagens trocadas dentro de uma conversa do Direct. |
| `SlugListPageConversations` | `"INSTAGRAM_GET_PAGE_CONVERSATIONS"` | Identificador INSTAGRAM_GET_PAGE_CONVERSATIONS da ferramenta que lista conversas da conta com filtro opcional por pessoa ou plataforma. |
| `SlugListPostComments` | `"INSTAGRAM_GET_POST_COMMENTS"` | Identificador INSTAGRAM_GET_POST_COMMENTS da ferramenta descontinuada para listar comentários de uma publicação. |
| `SlugListStories` | `"INSTAGRAM_GET_IG_USER_STORIES"` | Identificador INSTAGRAM_GET_IG_USER_STORIES da ferramenta que lista os Stories ativos no perfil no momento da consulta. |
| `SlugListSubscribedApps` | `"INSTAGRAM_LIST_SUBSCRIBED_APPS"` | Identificador INSTAGRAM_LIST_SUBSCRIBED_APPS da ferramenta que lista aplicativos inscritos para receber webhooks da conta. |
| `SlugListTaggedMedia` | `"INSTAGRAM_GET_IG_USER_TAGS"` | Identificador INSTAGRAM_GET_IG_USER_TAGS da ferramenta que lista publicações de outras contas onde o perfil foi marcado. |
| `SlugListUserMedia` | `"INSTAGRAM_GET_IG_USER_MEDIA"` | Identificador INSTAGRAM_GET_IG_USER_MEDIA da ferramenta descontinuada que pagina as publicações da conta. |
| `SlugListWelcomeFlows` | `"INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS"` | Identificador INSTAGRAM_LIST_WELCOME_MESSAGE_FLOWS da ferramenta que lista todos os fluxos de boas-vindas cadastrados. |
| `SlugMarkSeen` | `"INSTAGRAM_MARK_SEEN"` | Identificador INSTAGRAM_MARK_SEEN da ferramenta que marca as mensagens de um cliente no Direct como visualizadas. |
| `SlugPublishMedia` | `"INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH"` | Identificador INSTAGRAM_POST_IG_USER_MEDIA_PUBLISH da ferramenta que publica no perfil um contêiner de mídia já finalizado. |
| `SlugReactToMessage` | `"INSTAGRAM_REACT_TO_MESSAGE"` | Identificador INSTAGRAM_REACT_TO_MESSAGE da ferramenta que adiciona ou remove uma reação com emoji em uma mensagem do Direct. |
| `SlugReplyToComment` | `"INSTAGRAM_REPLY_TO_COMMENT"` | Identificador INSTAGRAM_REPLY_TO_COMMENT da ferramenta descontinuada para responder a um comentário. |
| `SlugReplyToMention` | `"INSTAGRAM_POST_IG_USER_MENTIONS"` | Identificador INSTAGRAM_POST_IG_USER_MENTIONS da ferramenta que responde a uma menção feita ao perfil em outro post ou comentário. |
| `SlugSendAttachment` | `"INSTAGRAM_SEND_ATTACHMENT"` | Identificador INSTAGRAM_SEND_ATTACHMENT da ferramenta que envia áudio, vídeo ou arquivo PDF em uma conversa do Direct. |
| `SlugSendButtonTemplate` | `"INSTAGRAM_SEND_BUTTON_TEMPLATE"` | Identificador INSTAGRAM_SEND_BUTTON_TEMPLATE da ferramenta que envia uma mensagem com texto e botões clicáveis no Direct. |
| `SlugSendGenericTemplate` | `"INSTAGRAM_SEND_GENERIC_TEMPLATE"` | Identificador INSTAGRAM_SEND_GENERIC_TEMPLATE da ferramenta que envia cartões em carrossel com imagem, título e botões no Direct. |
| `SlugSendImage` | `"INSTAGRAM_SEND_IMAGE"` | Identificador INSTAGRAM_SEND_IMAGE da ferramenta que envia uma imagem em uma conversa do Direct. |
| `SlugSendImages` | `"INSTAGRAM_SEND_IMAGES"` | Identificador INSTAGRAM_SEND_IMAGES da ferramenta que envia várias imagens juntas em uma única mensagem do Direct. |
| `SlugSendPrivateReply` | `"INSTAGRAM_SEND_PRIVATE_REPLY"` | Identificador INSTAGRAM_SEND_PRIVATE_REPLY da ferramenta que abre uma conversa privada no Direct respondendo a um comentário público. |
| `SlugSendQuickReplies` | `"INSTAGRAM_SEND_QUICK_REPLIES"` | Identificador INSTAGRAM_SEND_QUICK_REPLIES da ferramenta que envia uma pergunta com botões de resposta rápida no Direct. |
| `SlugSendSticker` | `"INSTAGRAM_SEND_STICKER"` | Identificador INSTAGRAM_SEND_STICKER da ferramenta que envia uma figurinha (como o coração) em uma conversa do Direct. |
| `SlugSendTextMessage` | `"INSTAGRAM_SEND_TEXT_MESSAGE"` | Identificador INSTAGRAM_SEND_TEXT_MESSAGE da ferramenta que envia uma mensagem de texto no Direct para um cliente. |
| `SlugSetCommentHidden` | `"INSTAGRAM_SET_COMMENT_HIDDEN"` | Identificador INSTAGRAM_SET_COMMENT_HIDDEN da ferramenta que oculta ou reexibe um comentário público em uma mídia da conta. |
| `SlugSetCommentsEnabled` | `"INSTAGRAM_SET_MEDIA_COMMENT_ENABLED"` | Identificador INSTAGRAM_SET_MEDIA_COMMENT_ENABLED da ferramenta que libera ou fecha os comentários de uma publicação. |
| `SlugSetPersistentMenu` | `"INSTAGRAM_SET_PERSISTENT_MENU"` | Identificador INSTAGRAM_SET_PERSISTENT_MENU da ferramenta que configura o menu fixo exibido na janela de conversa do Direct. |
| `SlugSetTypingIndicator` | `"INSTAGRAM_SET_TYPING_INDICATOR"` | Identificador INSTAGRAM_SET_TYPING_INDICATOR da ferramenta que mostra ou apaga o aviso de digitando no Direct. |
| `SlugSharePostInMessage` | `"INSTAGRAM_SHARE_POST_IN_MESSAGE"` | Identificador INSTAGRAM_SHARE_POST_IN_MESSAGE da ferramenta que envia uma publicação do próprio perfil dentro de uma conversa no Direct. |
| `SlugUpdateMessengerProfile` | `"INSTAGRAM_UPDATE_MESSENGER_PROFILE"` | Identificador INSTAGRAM_UPDATE_MESSENGER_PROFILE da ferramenta que atualiza perguntas iniciais (quebra-gelos) do perfil de mensagens. |
| `SlugUpdateWelcomeFlow` | `"INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW"` | Identificador INSTAGRAM_UPDATE_WELCOME_MESSAGE_FLOW da ferramenta que altera nome, plataformas ou etapas de um fluxo de boas-vindas. |
| `SlugUploadAttachment` | `"INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT"` | Identificador INSTAGRAM_UPLOAD_MESSAGE_ATTACHMENT da ferramenta que sobe uma imagem na Meta para reutilizá-la em várias mensagens do Direct. |
| `StatusError` | `"ERROR"` | Estado "ERROR" devolvido quando a Meta não conseguiu processar o arquivo de mídia do contêiner. |
| `StatusExpired` | `"EXPIRED"` | Estado "EXPIRED" devolvido quando o contêiner passou do prazo antes de ser publicado. |
| `StatusFinished` | `"FINISHED"` | Estado "FINISHED" devolvido quando o contêiner concluiu o processamento e já pode ser publicado. |
| `StatusInProgress` | `"IN_PROGRESS"` | Estado "IN_PROGRESS" devolvido enquanto a Meta ainda baixa ou transcodifica a foto ou o vídeo. |
| `StatusPublished` | `"PUBLISHED"` | Estado "PUBLISHED" devolvido quando o contêiner já foi publicado no perfil. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrMediaNotReady` | O contêiner de mídia falhou no processamento (ERROR), expirou (EXPIRED) ou não chegou a FINISHED dentro do limite de tentativas. Nenhum atalho tenta publicar nesse estado; corrija o arquivo ou ajuste o tempo de espera. |
| `ErrProviderAPI` | A Graph API da Meta rejeitou a chamada por token vencido, falta de permissão, mídia fora do padrão ou limite da conta. Extraia *ProviderError com errors.As para ler Code, Subcode, Status, Message e FBTraceID. |
| `ErrPublishResultUncertain` | A chamada de publicação terminou sem retornar o identificador da mídia publicada. O post pode já estar no ar no Instagram; consulte as publicações recentes da conta antes de tentar novamente. |

