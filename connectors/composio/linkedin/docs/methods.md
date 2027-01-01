# Referência de métodos do LinkedIn (Composio) SDK para Go

SDK da Promovaweb para você integrar o LinkedIn pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.CreateArticleShare`](#clientcreatearticleshare): Publica um link ou artigo com comentário no feed do perfil pessoal ou da Página da empresa. Com LifecycleState igual a PUBLISHED, o conteúdo fica visível conforme a regra definida em Visibility.
  - [`Client.CreateComment`](#clientcreatecomment): Publica um comentário público em um post do LinkedIn ou uma resposta embaixo de um comentário existente, usando o nome do perfil ou da Página informada em Actor.
  - [`Client.CreatePost`](#clientcreatepost): Publica um post de texto ou com até 20 imagens já enviadas no feed do perfil pessoal, de uma Página de Empresa ou de um grupo. Quem vê a publicação depende de Visibility (PUBLIC, CONNECTIONS ou LOGGED_IN).
  - [`Client.CreateVideoPost`](#clientcreatevideopost): Publica no feed do LinkedIn um vídeo já enviado antes por UploadVideo e pronto no estado AVAILABLE. Quem visualiza o vídeo segue o nível escolhido em Visibility.
  - [`Client.DeleteComment`](#clientdeletecomment): Remove definitivamente um comentário de uma publicação no LinkedIn. Depois de excluído, o texto deixa de aparecer para todos e não pode ser recuperado.
  - [`Client.DeletePost`](#clientdeletepost): Exclui permanentemente uma publicação do LinkedIn usando o URN completo (share ou ugcPost). O post some do feed imediatamente e não pode ser restaurado.
  - [`Client.DeleteSharePost`](#clientdeletesharepost): Apaga permanentemente uma publicação do LinkedIn informando apenas o share_id sem prefixo URN.
  - [`Client.DeleteUGCPost`](#clientdeleteugcpost): Ferramenta descontinuada da antiga API UGC que apaga definitivamente um post pelo ugc_post_urn.
  - [`Client.GetAdTargetingFacets`](#clientgetadtargetingfacets): Lista todas as categorias de segmentação aceitas pelo LinkedIn Ads (como cargo, setor, porte da empresa e localização). Consulta somente leitura que não cria anúncio nem gasta verba.
  - [`Client.GetAudienceCounts`](#clientgetaudiencecounts): Calcula o tamanho estimado de um público no LinkedIn a partir dos critérios de segmentação informados. É uma consulta de planejamento e não gasta verba de mídia.
  - [`Client.GetCompanyInfo`](#clientgetcompanyinfo): Lista as Páginas de Empresa do LinkedIn nas quais a conta conectada possui permissão administrativa ou editorial.
  - [`Client.GetDocument`](#clientgetdocument): Consulta o estado de processamento (WAITING_UPLOAD, PROCESSING, AVAILABLE ou PROCESSING_FAILED) e os dados de um documento enviado ao LinkedIn.
  - [`Client.GetGroupDefinition`](#clientgetgroupdefinition): Busca o nome, descrição e configurações básicas de um grupo específico do LinkedIn pelo identificador numérico.
  - [`Client.GetImage`](#clientgetimage): Consulta o estado de processamento e os detalhes de uma única imagem enviada ao LinkedIn.
  - [`Client.GetImages`](#clientgetimages): Busca o estado e os detalhes de várias imagens enviadas ao LinkedIn em uma única chamada em lote.
  - [`Client.GetMyInfo`](#clientgetmyinfo): Lê nome, e-mail e identificador do perfil pessoal autenticado na conexão ativa do LinkedIn.
  - [`Client.GetNetworkSize`](#clientgetnetworksize): Consulta quantos seguidores ou conexões de primeiro grau uma organização possui no LinkedIn.
  - [`Client.GetOrgPageStats`](#clientgetorgpagestats): Retorna estatísticas de visualizações e visitas da Página da empresa agrupadas por dia ou por mês.
  - [`Client.GetPerson`](#clientgetperson): Consulta os dados públicos e cadastrais de um membro específico do LinkedIn pelo seu identificador.
  - [`Client.GetPostContent`](#clientgetpostcontent): Lê o texto, autor, visibilidade e anexos de uma publicação específica do LinkedIn pelo URN.
  - [`Client.GetShareStats`](#clientgetsharestats): Traz indicadores de impressões, cliques, curtidas, comentários e compartilhamentos das publicações de uma Página de Empresa.
  - [`Client.GetVideos`](#clientgetvideos): Consulta o status de processamento e os metadados de um vídeo individual ou de um lote de vídeos enviados ao LinkedIn.
  - [`Client.InitializeDocumentUpload`](#clientinitializedocumentupload): Reserva um URN de documento no LinkedIn e gera uma URL assinada para envio dos bytes do arquivo. Não faz o upload dos bytes nem publica nenhum post.
  - [`Client.InitializeImageUpload`](#clientinitializeimageupload): Reserva um URN de imagem no LinkedIn e retorna a URL assinada para enviar os bytes da foto. Esta chamada apenas prepara o upload e não publica nada no feed.
  - [`Client.ListReactions`](#clientlistreactions): Lista as reações (curtir, parabéns, apoio, genial) deixadas em um post, share ou comentário do LinkedIn.
  - [`Client.PublishImagePost`](#clientpublishimagepost): Executa o fluxo completo de um post com imagem: inicializa o upload, envia os bytes para a URL assinada sem expor credenciais do Composio, aguarda AVAILABLE e publica no feed.
  - [`Client.PublishVideoPost`](#clientpublishvideopost): Sobe um vídeo por UploadVideo, aguarda o processamento atingir AVAILABLE em GetVideos e publica o post de vídeo no feed do LinkedIn.
  - [`Client.RegisterImageUpload`](#clientregisterimageupload): Ferramenta descontinuada que registra uma intenção de upload de imagem na API legada do LinkedIn, sem publicar nada no feed.
  - [`Client.SearchAdTargetingEntities`](#clientsearchadtargetingentities): Pesquisa URNs válidos de cargos, empresas, setores ou regiões para montar públicos de anúncios no LinkedIn. Apenas consulta o catálogo, sem criar campanha nem consumir verba.
  - [`Client.UploadDocument`](#clientuploaddocument): Envia um documento (PDF, DOC, DOCX, PPT ou PPTX) ao LinkedIn e devolve o URN do ativo. Esta ação apenas sobe o arquivo e não cria nenhuma publicação no feed.
  - [`Client.UploadDocumentAndWait`](#clientuploaddocumentandwait): Inicializa o upload de um PDF, PPTX ou DOCX, envia os bytes para a URL assinada do LinkedIn e aguarda o status AVAILABLE. Não publica post no feed porque o toolkit atual não expõe publicação direta por URN de documento.
  - [`Client.UploadImage`](#clientuploadimage): Envia um arquivo de imagem (JPEG, PNG ou GIF) para o LinkedIn e retorna o URN gerado. O envio ainda não publica nada; passe o URN depois em CreatePost.
  - [`Client.UploadVideo`](#clientuploadvideo): Envia um vídeo MP4 ao LinkedIn e devolve o video_urn para acompanhamento. O vídeo ainda não aparece no feed até você confirmar AVAILABLE em GetVideos e chamar CreateVideoPost.
  - [`Client.Version`](#clientversion): Retorna a versão do toolkit do LinkedIn atualmente fixada nesta instância do cliente.
  - [`Client.WhoAmI`](#clientwhoami): Identifica qual conta do LinkedIn está autenticada na conexão ativa do Composio.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do LinkedIn no Composio enviado em todas as chamadas do cliente.
  - [`WithMaxPollAttempts`](#withmaxpollattempts): Altera o número máximo de verificações de status feitas por PublishImagePost, PublishVideoPost e UploadDocumentAndWait antes de abortar.
  - [`WithPollInterval`](#withpollinterval): Define o intervalo de espera entre consultas consecutivas de status nos atalhos multi-etapa do LinkedIn.
  - [`WithUserID`](#withuserid): Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do LinkedIn.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada (DefaultVersion) do toolkit do LinkedIn usada em cada chamada ao Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`EscapeLittleText`](#escapelittletext): Escapa com barra invertida os 15 caracteres reservados do formato little text da Posts API do LinkedIn (| { } @ [ ] ( ) < > # \ * _ ~).
  - [`ImageFromFile`](#imagefromfile): Monta um ImageAttachment a partir de um arquivo já enviado ao armazenamento do Composio (nome, tipo MIME e s3key).
  - [`ImageFromURN`](#imagefromurn): Monta um ImageAttachment a partir de um URN de imagem do LinkedIn (urn:li:image:...) já enviado e pronto.
  - [`NewClient`](#newclient): Constrói um cliente tipado do LinkedIn reutilizando um cliente base *composio.Client já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Cria o cliente base do Composio e o cliente do LinkedIn lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_LINKEDIN_* do ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado que executa as 31 ferramentas do LinkedIn no Composio e oferece 3 atalhos multi-etapa (PublishImagePost, PublishVideoPost e UploadDocumentAndWait) com espera de processamento. É seguro para uso concorrente.

### Client.CreateArticleShare

Publica um link ou artigo com comentário no feed do perfil pessoal ou da Página da empresa. Com LifecycleState igual a PUBLISHED, o conteúdo fica visível conforme a regra definida em Visibility.

**Quando usar:** Para divulgar um post do blog, estudo de caso ou página de lançamento com cartão de prévia no LinkedIn.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateArticleShare(ctx context.Context, in CreateArticleShareParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Author` | `string` | Sim | URN obrigatório de quem publica: perfil pessoal ("urn:li:person:...") ou Página de Empresa ("urn:li:organization:..."). |
| `in.Visibility` | `json.RawMessage` | Sim | Objeto JSON obrigatório que define quem pode ver o post (como público geral ou apenas conexões). |
| `in.LifecycleState` | `string` | Não | Estado da publicação no LinkedIn, como "PUBLISHED" para ir ao ar ou "DRAFT" para rascunho. |
| `in.SpecificContent` | `json.RawMessage` | Sim | Objeto JSON obrigatório com o texto de comentário, categoria de mídia e URL do artigo compartilhado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do compartilhamento criado em ToolResult.Data, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.CreateArticleShare(ctx, linkedin.CreateArticleShareParams{
	Author:         "urn:li:person:exemplo01",
	LifecycleState: "PUBLISHED",
	Visibility:     json.RawMessage(`{"com.linkedin.ugc.MemberNetworkVisibility":"PUBLIC"}`),
	SpecificContent: json.RawMessage(`{"com.linkedin.ugc.ShareContent":{"shareCommentary":{"text":"Novo guia publicado no blog."},"shareMediaCategory":"ARTICLE","media":[{"status":"READY","originalUrl":"https://example.com/guia"}]}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateComment

Publica um comentário público em um post do LinkedIn ou uma resposta embaixo de um comentário existente, usando o nome do perfil ou da Página informada em Actor.

**Quando usar:** Para responder perguntas de clientes ou agradecer comentários diretamente em uma publicação da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Actor` | `string` | Sim | URN obrigatório da pessoa ou Página da empresa que assina o comentário. |
| `in.Object` | `string` | Sim | URN obrigatório do share ou ugcPost onde o comentário aparecerá. |
| `in.Content` | `[]json.RawMessage` | Não | Lista opcional de anexos JSON, como imagens incluídas junto ao comentário. |
| `in.Message` | `json.RawMessage` | Não | Objeto JSON obrigatório com o texto do comentário e eventuais @menções. |
| `in.TargetURN` | `string` | Sim | URN obrigatório do post ou do comentário alvo que receberá a interação. |
| `in.ParentComment` | `string` | Não | URN opcional do comentário pai quando você estiver escrevendo uma resposta aninhada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados do comentário publicado (incluindo o URN criado), resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.CreateComment(ctx, linkedin.CreateCommentParams{
	Actor:     "urn:li:organization:123456",
	Object:    "urn:li:share:7000000000000000001",
	TargetURN: "urn:li:share:7000000000000000001",
	Message:   json.RawMessage(`{"text":"Obrigado pelo comentário! Enviamos os detalhes por mensagem."}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePost

Publica um post de texto ou com até 20 imagens já enviadas no feed do perfil pessoal, de uma Página de Empresa ou de um grupo. Quem vê a publicação depende de Visibility (PUBLIC, CONNECTIONS ou LOGGED_IN).

**Quando usar:** Para publicar atualizações de texto puro, posts com botão de ação ou posts com imagens já prontas via ImageFromURN.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Author` | `string` | Sim | URN obrigatório do autor: membro ("urn:li:person:...") ou empresa ("urn:li:organization:..."). |
| `in.Images` | `[]ImageAttachment` | Não | Lista opcional de 1 a 20 imagens montadas com ImageFromURN (imagem já enviada ao LinkedIn) ou ImageFromFile. |
| `in.Container` | `string` | Não | URN opcional de contêiner para publicar dentro de um espaço específico, como um grupo ("urn:li:group:123456"). |
| `in.Commentary` | `string` | Sim | Texto principal obrigatório exibido no feed do LinkedIn. |
| `in.Visibility` | `string` | Não | Quem pode ver a publicação: "PUBLIC" (todos), "CONNECTIONS" (só conexões) ou "LOGGED_IN" (usuários conectados). |
| `in.Distribution` | `json.RawMessage` | Não | Regras JSON opcionais de distribuição no feed e segmentação orgânica. |
| `in.LifecycleState` | `string` | Não | Estado da publicação, como "PUBLISHED" ou "DRAFT". |
| `in.ReshareContext` | `json.RawMessage` | Não | Objeto JSON opcional usado ao republicar um post existente com comentário. |
| `in.ContentLandingPage` | `string` | Não | URL de destino aberta quando alguém clica no botão de chamada para ação do post. |
| `in.ContentCallToActionLabel` | `string` | Não | Rótulo opcional de botão de chamada para ação aceito pelo LinkedIn, como LEARN_MORE, SIGN_UP ou SHOP_NOW. |
| `in.IsReshareDisabledByAuthor` | `*bool` | Não | Quando verdadeiro, bloqueia o botão de recompartilhar para outros usuários. |

**Retorno:** `(ToolResult, *composio.Response, error)`. URN da publicação criada no feed dentro de ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.CreatePost(ctx, linkedin.CreatePostParams{
	Author:     "urn:li:person:exemplo01",
	Commentary: "Abrimos as inscrições para a oficina prática da próxima semana.",
	Visibility: "PUBLIC",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateVideoPost

Publica no feed do LinkedIn um vídeo já enviado antes por UploadVideo e pronto no estado AVAILABLE. Quem visualiza o vídeo segue o nível escolhido em Visibility.

**Quando usar:** Na etapa final do fluxo manual de vídeo, depois de confirmar em GetVideos que a transcodificação terminou.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateVideoPost(ctx context.Context, in CreateVideoPostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Title` | `string` | Não | Título opcional mostrado para o vídeo. |
| `in.VideoURN` | `string` | Sim | URN obrigatório do vídeo já enviado por UploadVideo e pronto para publicação. |
| `in.Commentary` | `string` | Sim | Texto obrigatório exibido junto com o vídeo no feed. |
| `in.Visibility` | `string` | Não | Quem verá o post de vídeo: "PUBLIC", "CONNECTIONS" ou "LOGGED_IN". |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da publicação de vídeo já no ar, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.CreateVideoPost(ctx, linkedin.CreateVideoPostParams{
	VideoURN:   "urn:li:video:C4E10AQExemplo01",
	Title:      "Bastidores da operação",
	Commentary: "Mostramos em 2 minutos como organizamos os envios diários.",
	Visibility: "PUBLIC",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteComment

Remove definitivamente um comentário de uma publicação no LinkedIn. Depois de excluído, o texto deixa de aparecer para todos e não pode ser recuperado.

**Quando usar:** Para moderar spam, links indesejados ou remover um comentário publicado por engano na Página da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Actor` | `string` | Não | URN opcional da organização que está removendo o comentário em seu nome. |
| `in.CommentID` | `string` | Sim | Identificador único obrigatório do comentário a apagar. |
| `in.EntityURN` | `string` | Sim | URN obrigatório do post (share ou ugcPost) que contém o comentário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da exclusão no payload bruto, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.DeleteComment(ctx, linkedin.DeleteCommentParams{
	Actor:     "urn:li:organization:123456",
	EntityURN: "urn:li:share:7000000000000000001",
	CommentID: "7000000000000000999",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeletePost

Exclui permanentemente uma publicação do LinkedIn usando o URN completo (share ou ugcPost). O post some do feed imediatamente e não pode ser restaurado.

**Quando usar:** Como opção principal sempre que precisar retirar um post do ar; prefira este método a DeleteSharePost e ao legado DeleteUGCPost.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PostURN` | `string` | Sim | URN completo obrigatório do post a remover (como "urn:li:share:..." ou "urn:li:ugcPost:..."). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção do post no payload do Composio, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.DeletePost(ctx, linkedin.DeletePostParams{
	PostURN: "urn:li:share:7000000000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteSharePost

Apaga permanentemente uma publicação do LinkedIn informando apenas o share_id sem prefixo URN.

**Quando usar:** Somente quando seu banco guardou apenas o identificador curto do share; se tiver o URN completo, prefira DeletePost.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteSharePost(ctx context.Context, in DeleteSharePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ShareID` | `string` | Sim | Identificador obrigatório do share a excluir. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado da exclusão do share em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.DeleteSharePost(ctx, linkedin.DeleteSharePostParams{
	ShareID: "7000000000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteUGCPost

Ferramenta descontinuada da antiga API UGC que apaga definitivamente um post pelo ugc_post_urn.

**Quando usar:** Apenas em código legado que ainda aponta para LINKEDIN_DELETE_UGC_POST; em código novo, use DeletePost.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteUGCPost(ctx context.Context, in DeleteUGCPostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UGCPostURN` | `string` | Sim | URN obrigatório do post UGC ou share a excluir. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção na API legada em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.DeleteUGCPost(ctx, linkedin.DeleteUGCPostParams{
	UGCPostURN: "urn:li:ugcPost:7000000000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetAdTargetingFacets

Lista todas as categorias de segmentação aceitas pelo LinkedIn Ads (como cargo, setor, porte da empresa e localização). Consulta somente leitura que não cria anúncio nem gasta verba.

**Quando usar:** Antes de chamar SearchAdTargetingEntities para descobrir qual URN de faceta usar na pesquisa de público.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAdTargetingFacets(ctx context.Context, in GetAdTargetingFacetsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `GetAdTargetingFacetsParams` | Sim | Estrutura sem campos exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista JSON com os URNs e nomes dos critérios de segmentação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
var params linkedin.GetAdTargetingFacetsParams
res, _, err := client.GetAdTargetingFacets(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetAudienceCounts

Calcula o tamanho estimado de um público no LinkedIn a partir dos critérios de segmentação informados. É uma consulta de planejamento e não gasta verba de mídia.

**Quando usar:** Para validar se a segmentação escolhida (por cargo, região ou setor) tem alcance suficiente antes de subir uma campanha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAudienceCounts(ctx context.Context, in GetAudienceCountsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Q` | `string` | Não | Tipo de consulta aceito pelo endpoint de estimativa de audiência. |
| `in.TargetingCriteria` | `string` | Sim | Critérios obrigatórios de segmentação com URNs codificados em URL. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estimativa numérica de perfis alcançáveis em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetAudienceCounts(ctx, linkedin.GetAudienceCountsParams{
	Q:                 "targetingCriteriaV2",
	TargetingCriteria: "(include:(and:List((or:(urn%3Ali%3AadTargetingFacet%3Alocations:List(urn%3Ali%3Ageo%3A106057199))))))",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCompanyInfo

Lista as Páginas de Empresa do LinkedIn nas quais a conta conectada possui permissão administrativa ou editorial.

**Quando usar:** Para descobrir o URN urn:li:organization:... da empresa antes de publicar posts corporativos ou puxar relatórios da Página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCompanyInfo(ctx context.Context, in GetCompanyInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Role` | `string` | Não | Filtro opcional pelo papel na Página, como "ADMINISTRATOR", "CONTENT_ADMIN" ou "ANALYST". |
| `in.Count` | `*int64` | Não | Quantidade de registros de permissão retornados por página. |
| `in.Start` | `*int64` | Não | Posição inicial para paginação (quantos registros pular). |
| `in.State` | `string` | Não | Filtro opcional pelo estado da permissão, como "APPROVED" ou "REQUESTED". |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de permissões e URNs das organizações acessíveis, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.GetCompanyInfo(ctx, linkedin.GetCompanyInfoParams{
	Role:  "ADMINISTRATOR",
	State: "APPROVED",
	Count: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetDocument

Consulta o estado de processamento (WAITING_UPLOAD, PROCESSING, AVAILABLE ou PROCESSING_FAILED) e os dados de um documento enviado ao LinkedIn.

**Quando usar:** Depois de enviar um PDF, PPTX ou DOCX para confirmar se o LinkedIn já concluiu o processamento do arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.DocumentURN` | `string` | Sim | URN completo ou identificador obrigatório do documento consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON com o status atual e metadados do documento, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetDocument(ctx, linkedin.GetDocumentParams{
	DocumentURN: "urn:li:document:C4E10AQExemplo01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetGroupDefinition

Busca o nome, descrição e configurações básicas de um grupo específico do LinkedIn pelo identificador numérico.

**Quando usar:** Para confirmar os dados de um grupo antes de publicar conteúdo nele usando o campo Container de CreatePost.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetGroupDefinition(ctx context.Context, in GetGroupDefinitionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.GroupID` | `string` | Sim | Identificador numérico positivo obrigatório do grupo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados do grupo em JSON bruto, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetGroupDefinition(ctx, linkedin.GetGroupDefinitionParams{
	GroupID: "123456",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetImage

Consulta o estado de processamento e os detalhes de uma única imagem enviada ao LinkedIn.

**Quando usar:** Entre o envio dos bytes da foto e CreatePost para garantir que a imagem chegou a AVAILABLE antes de publicar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetImage(ctx context.Context, in GetImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ImageURN` | `string` | Sim | URN obrigatório da imagem devolvida na inicialização ou upload. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados e status atual da imagem em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetImage(ctx, linkedin.GetImageParams{
	ImageURN: "urn:li:image:C4E10AQExemplo01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetImages

Busca o estado e os detalhes de várias imagens enviadas ao LinkedIn em uma única chamada em lote.

**Quando usar:** Ao preparar um post com várias fotos e checar de uma vez se todas as imagens já ficaram prontas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetImages(ctx context.Context, in GetImagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.IDs` | `[]string` | Sim | Lista obrigatória de URNs de imagens a consultar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Mapa JSON com os detalhes de cada URN consultado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetImages(ctx, linkedin.GetImagesParams{
	IDs: []string{"urn:li:image:C4E10AQExemplo01", "urn:li:image:C4E10AQExemplo02"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMyInfo

Lê nome, e-mail e identificador do perfil pessoal autenticado na conexão ativa do LinkedIn.

**Quando usar:** Logo após conectar a conta para descobrir o URN urn:li:person:... usado como Author nas publicações pessoais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMyInfo(ctx context.Context, in GetMyInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `GetMyInfoParams` | Sim | Estrutura sem campos exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados do perfil autenticado em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
var params linkedin.GetMyInfoParams
res, _, err := client.GetMyInfo(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetNetworkSize

Consulta quantos seguidores ou conexões de primeiro grau uma organização possui no LinkedIn.

**Quando usar:** Para exibir o total atualizado de seguidores da Página da empresa em painéis de acompanhamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetNetworkSize(ctx context.Context, in GetNetworkSizeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.EdgeType` | `string` | Não | Tipo de relação de rede contabilizada, como seguidores da Página. |
| `in.OrganizationID` | `string` | Sim | Identificador obrigatório da organização no LinkedIn. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Contagem de rede da organização em JSON, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetNetworkSize(ctx, linkedin.GetNetworkSizeParams{
	OrganizationID: "123456",
	EdgeType:       "CompanyFollowedByMember",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetOrgPageStats

Retorna estatísticas de visualizações e visitas da Página da empresa agrupadas por dia ou por mês.

**Quando usar:** Para acompanhar a evolução de tráfego na Página corporativa ao longo de campanhas ou períodos mensais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetOrgPageStats(ctx context.Context, in GetOrgPageStatsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Organization` | `string` | Sim | URN obrigatório da empresa no formato "urn:li:organization:{id}". |
| `in.TimeRangeEnd` | `*int64` | Não | Timestamp final inclusivo em milissegundos Unix. |
| `in.TimeRangeStart` | `*int64` | Não | Timestamp inicial exclusivo em milissegundos Unix. |
| `in.TimeGranularityType` | `string` | Não | Agrupamento temporal das métricas: "DAY" ou "MONTH". |

**Retorno:** `(ToolResult, *composio.Response, error)`. Série estatística da Página da empresa em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetOrgPageStats(ctx, linkedin.GetOrgPageStatsParams{
	Organization:        "urn:li:organization:123456",
	TimeGranularityType: "DAY",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPerson

Consulta os dados públicos e cadastrais de um membro específico do LinkedIn pelo seu identificador.

**Quando usar:** Para enriquecer registros internos com o nome e os dados básicos de um autor ou contato já identificado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPerson(ctx context.Context, in GetPersonParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PersonID` | `string` | Sim | Identificador obrigatório do membro consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Perfil do membro encontrado em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetPerson(ctx, linkedin.GetPersonParams{
	PersonID: "exemplo01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPostContent

Lê o texto, autor, visibilidade e anexos de uma publicação específica do LinkedIn pelo URN.

**Quando usar:** Para conferir o conteúdo publicado ou confirmar se um post ainda existe antes de responder ou excluir.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPostContent(ctx context.Context, in GetPostContentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PostID` | `string` | Sim | URN obrigatório da publicação ("urn:li:ugcPost:{id}" ou "urn:li:share:{id}"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON completo da publicação consultada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetPostContent(ctx, linkedin.GetPostContentParams{
	PostID: "urn:li:share:7000000000000000001",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetShareStats

Traz indicadores de impressões, cliques, curtidas, comentários e compartilhamentos das publicações de uma Página de Empresa.

**Quando usar:** Para montar relatórios de desempenho do conteúdo orgânico publicado pela marca no LinkedIn.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetShareStats(ctx context.Context, in GetShareStatsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.TimeIntervals` | `string` | Não | Filtro opcional de período em formato RestLi 2.0 com intervalo e granularidade. |
| `in.OrganizationalEntity` | `string` | Sim | URN obrigatório da organização cujas estatísticas serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Métricas consolidadas de compartilhamento da organização em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetShareStats(ctx, linkedin.GetShareStatsParams{
	OrganizationalEntity: "urn:li:organization:123456",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetVideos

Consulta o status de processamento e os metadados de um vídeo individual ou de um lote de vídeos enviados ao LinkedIn.

**Quando usar:** Depois de UploadVideo para verificar se o vídeo já atingiu AVAILABLE antes de publicá-lo com CreateVideoPost.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetVideos(ctx context.Context, in GetVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.VideoIDs` | `[]string` | Não | Lista de URNs de vídeos para consulta em lote; não combine com VideoURN. |
| `in.VideoURN` | `string` | Não | URN de um único vídeo para consulta individual; não combine com VideoIDs. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados e status de processamento do vídeo ou dos vídeos pedidos, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.GetVideos(ctx, linkedin.GetVideosParams{
	VideoURN: "urn:li:video:C4E10AQExemplo01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InitializeDocumentUpload

Reserva um URN de documento no LinkedIn e gera uma URL assinada para envio dos bytes do arquivo. Não faz o upload dos bytes nem publica nenhum post.

**Quando usar:** Na primeira etapa manual de envio de PDF, PPTX ou DOCX; para o fluxo completo até AVAILABLE, prefira UploadDocumentAndWait.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InitializeDocumentUpload(ctx context.Context, in InitializeDocumentUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Owner` | `string` | Sim | URN obrigatório da pessoa ou organização dona do documento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. URN do documento reservado e uploadUrl assinada em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.InitializeDocumentUpload(ctx, linkedin.InitializeDocumentUploadParams{
	Owner: "urn:li:person:exemplo01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InitializeImageUpload

Reserva um URN de imagem no LinkedIn e retorna a URL assinada para enviar os bytes da foto. Esta chamada apenas prepara o upload e não publica nada no feed.

**Quando usar:** Na primeira etapa do fluxo manual de imagem antes de subir os bytes, aguardar AVAILABLE em GetImage e publicar com CreatePost.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InitializeImageUpload(ctx context.Context, in InitializeImageUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Owner` | `string` | Sim | URN obrigatório da pessoa ou organização dona da imagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. URN da imagem e uploadUrl assinada no payload bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.InitializeImageUpload(ctx, linkedin.InitializeImageUploadParams{
	Owner: "urn:li:person:exemplo01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListReactions

Lista as reações (curtir, parabéns, apoio, genial) deixadas em um post, share ou comentário do LinkedIn.

**Quando usar:** Para medir quem interagiu com uma publicação importante da marca ou acompanhar engajamento em campanhas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListReactions(ctx context.Context, in ListReactionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Sort` | `string` | Não | Ordenação das reações: "RELEVANCE" ou "CHRONOLOGICAL". |
| `in.Count` | `*int64` | Não | Quantidade máxima de reações devolvidas por página. |
| `in.Start` | `*int64` | Não | Posição inicial para paginação (quantas reações pular). |
| `in.Entity` | `string` | Sim | URN obrigatório do post, share ou comentário analisado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com as reações e autores correspondentes, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListReactions(ctx, linkedin.ListReactionsParams{
	Entity: "urn:li:share:7000000000000000001",
	Sort:   "CHRONOLOGICAL",
	Count:  &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PublishImagePost

Executa o fluxo completo de um post com imagem: inicializa o upload, envia os bytes para a URL assinada sem expor credenciais do Composio, aguarda AVAILABLE e publica no feed.

**Quando usar:** Como caminho principal para publicar uma foto com texto no LinkedIn sem gerenciar upload assinado nem polling manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishImagePost(ctx context.Context, req PublishImagePostRequest) (PublishImagePostResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `req.Author` | `string` | Não | URN obrigatório do autor ("urn:li:person:..." ou "urn:li:organization:..."). |
| `req.Commentary` | `string` | Não | Texto obrigatório do post exibido no feed. |
| `req.Visibility` | `string` | Não | Quem vê a publicação: "PUBLIC" (padrão quando vazio), "CONNECTIONS" ou "LOGGED_IN". |
| `req.Body` | `io.Reader` | Não | Leitor obrigatório com os bytes da imagem a enviar para a URL assinada do LinkedIn. |
| `req.ContentType` | `string` | Não | Tipo MIME da imagem, como "image/jpeg" ou "image/png". |
| `req.ContentLength` | `int64` | Não | Tamanho opcional em bytes do fluxo enviado em Body. |

**Retorno:** `(PublishImagePostResult, error)`. PublishImagePostResult com ImageURN, Status final, PostID publicado e PublishLogID, além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ImageURN` | `string` | URN da imagem criada na inicialização do upload. |
| `Status` | `string` | Último estado de processamento observado durante o polling da imagem. |
| `PostID` | `string` | Identificador ou URN da publicação já no ar no LinkedIn. |
| `PublishLogID` | `string` | Identificador do log de execução da etapa final de publicação no Composio. |

**Erros para tratar:**

- `ErrAssetNotReady`: A imagem falhou no processamento ou não ficou AVAILABLE dentro do limite de tentativas; nada é publicado.
- `ErrPublishResultUncertain`: A publicação concluiu sem devolver o identificador do post. Confira o feed antes de repetir.
- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, err := client.PublishImagePost(ctx, linkedin.PublishImagePostRequest{
	Author:      "urn:li:person:exemplo01",
	Commentary:  "Confira o resumo visual do nosso trimestre.",
	Visibility:  "PUBLIC",
	Body:        strings.NewReader("bytes-ficticios-de-imagem"),
	ContentType: "image/png",
})
if err != nil {
	return err
}
fmt.Println(res.PostID)
```

### Client.PublishVideoPost

Sobe um vídeo por UploadVideo, aguarda o processamento atingir AVAILABLE em GetVideos e publica o post de vídeo no feed do LinkedIn.

**Quando usar:** Sempre que quiser publicar um vídeo com título e legenda sem escrever o laço de verificação de processamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishVideoPost(ctx context.Context, req PublishVideoPostRequest) (PublishVideoPostResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `req.Commentary` | `string` | Não | Texto obrigatório exibido junto ao vídeo no feed. |
| `req.Title` | `string` | Não | Título opcional exibido no vídeo. |
| `req.Visibility` | `string` | Não | Quem vê o post: "PUBLIC" (padrão quando vazio), "CONNECTIONS" ou "LOGGED_IN". |
| `req.UploadParams.File` | `json.RawMessage` | Não | Arquivo de vídeo entregue diretamente à ferramenta. |
| `req.UploadParams.VideoURL` | `string` | Não | Endereço HTTP/HTTPS público de um vídeo MP4. |

**Retorno:** `(PublishVideoPostResult, error)`. PublishVideoPostResult contendo VideoURN, Status, PostID no ar e PublishLogID, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `VideoURN` | `string` | URN do vídeo devolvido por UploadVideo. |
| `Status` | `string` | Último estado de processamento observado para o vídeo. |
| `PostID` | `string` | Identificador ou URN do post de vídeo publicado no feed. |
| `PublishLogID` | `string` | Identificador do log no Composio referente à chamada final de publicação. |

**Erros para tratar:**

- `ErrAssetNotReady`: O vídeo falhou no processamento ou não atingiu AVAILABLE dentro do limite configurado.
- `ErrPublishResultUncertain`: A chamada final não retornou post_id. Verifique o feed antes de tentar novamente.
- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, err := client.PublishVideoPost(ctx, linkedin.PublishVideoPostRequest{
	Commentary: "Demonstração rápida do recurso lançado hoje.",
	Title:      "Lançamento da semana",
	Visibility: "PUBLIC",
	UploadParams: linkedin.UploadVideoParams{
		VideoURL: "https://cdn.example.com/demo.mp4",
	},
})
if err != nil {
	return err
}
fmt.Println(res.PostID)
```

### Client.RegisterImageUpload

Ferramenta descontinuada que registra uma intenção de upload de imagem na API legada do LinkedIn, sem publicar nada no feed.

**Quando usar:** Apenas para manter código antigo acoplado a LINKEDIN_REGISTER_IMAGE_UPLOAD; em código novo, use InitializeImageUpload ou PublishImagePost.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RegisterImageUpload(ctx context.Context, in RegisterImageUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Recipe` | `string` | Não | URN da receita de mídia digital que define como o LinkedIn processa a imagem. |
| `in.OwnerURN` | `string` | Sim | URN obrigatório da pessoa ou organização dona da imagem. |
| `in.SupportedUploadMechanism` | `[]json.RawMessage` | Não | Lista opcional de mecanismos de upload aceitos pelo chamador. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Instruções de upload e identificador do ativo em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.RegisterImageUpload(ctx, linkedin.RegisterImageUploadParams{
	OwnerURN: "urn:li:person:exemplo01",
	Recipe:   "urn:li:digitalmediaRecipe:feedshare-image",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SearchAdTargetingEntities

Pesquisa URNs válidos de cargos, empresas, setores ou regiões para montar públicos de anúncios no LinkedIn. Apenas consulta o catálogo, sem criar campanha nem consumir verba.

**Quando usar:** Para traduzir termos digitados pelo usuário (como "São Paulo" ou "engenheiro de software") nos URNs aceitos por GetAudienceCounts.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchAdTargetingEntities(ctx context.Context, in SearchAdTargetingEntitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Count` | `*int64` | Não | Quantidade máxima de entidades retornadas por página. |
| `in.Facet` | `string` | Sim | URN obrigatório do critério pesquisado, como "urn:li:adTargetingFacet:locations". |
| `in.Query` | `string` | Sim | Texto obrigatório de busca, como "Sao Paulo" ou "marketing". |
| `in.Start` | `*int64` | Não | Índice inicial para paginação. |
| `in.QueryVersion` | `string` | Não | Versão opcional do motor de consulta de segmentação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de entidades de segmentação compatíveis com a busca, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.SearchAdTargetingEntities(ctx, linkedin.SearchAdTargetingEntitiesParams{
	Facet: "urn:li:adTargetingFacet:locations",
	Query: "Sao Paulo",
	Count: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadDocument

Envia um documento (PDF, DOC, DOCX, PPT ou PPTX) ao LinkedIn e devolve o URN do ativo. Esta ação apenas sobe o arquivo e não cria nenhuma publicação no feed.

**Quando usar:** Quando você quer subir um documento diretamente por URL pública ou arquivo pela ferramenta do Composio sem gerenciar URL assinada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadDocument(ctx context.Context, in UploadDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.File` | `json.RawMessage` | Não | Arquivo local encaminhado diretamente para a ferramenta. |
| `in.DocumentURL` | `string` | Não | Endereço HTTP/HTTPS público do documento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados e URN do documento enviado em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.UploadDocument(ctx, linkedin.UploadDocumentParams{
	DocumentURL: "https://cdn.example.com/apresentacao.pdf",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadDocumentAndWait

Inicializa o upload de um PDF, PPTX ou DOCX, envia os bytes para a URL assinada do LinkedIn e aguarda o status AVAILABLE. Não publica post no feed porque o toolkit atual não expõe publicação direta por URN de documento.

**Quando usar:** Quando você precisa deixar o documento pronto e validado no LinkedIn para referenciá-lo depois pela API de Posts.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadDocumentAndWait(ctx context.Context, req UploadDocumentRequest) (UploadDocumentResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `req.Owner` | `string` | Não | URN obrigatório do membro ou organização dona do documento. |
| `req.Body` | `io.Reader` | Não | Leitor obrigatório com os bytes do arquivo PDF, PPTX ou DOCX. |
| `req.ContentType` | `string` | Não | Tipo MIME do documento, como "application/pdf". |
| `req.ContentLength` | `int64` | Não | Tamanho opcional em bytes do documento. |

**Retorno:** `(UploadDocumentResult, error)`. UploadDocumentResult com DocumentURN e Status final (AVAILABLE), além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DocumentURN` | `string` | URN do documento criado na inicialização do upload. |
| `Status` | `string` | Último estado de processamento observado (AVAILABLE em caso de sucesso). |

**Erros para tratar:**

- `ErrAssetNotReady`: O documento falhou no processamento ou não ficou AVAILABLE no prazo configurado.
- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, err := client.UploadDocumentAndWait(ctx, linkedin.UploadDocumentRequest{
	Owner:       "urn:li:person:exemplo01",
	Body:        strings.NewReader("%PDF-1.4 exemplo"),
	ContentType: "application/pdf",
})
if err != nil {
	return err
}
fmt.Println(res.DocumentURN, res.Status)
```

### Client.UploadImage

Envia um arquivo de imagem (JPEG, PNG ou GIF) para o LinkedIn e retorna o URN gerado. O envio ainda não publica nada; passe o URN depois em CreatePost.

**Quando usar:** Quando você quer subir a imagem diretamente pela ferramenta do Composio antes de montar um post com várias fotos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadImage(ctx context.Context, in UploadImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.File` | `json.RawMessage` | Sim | Objeto JSON obrigatório com os bytes ou referência do arquivo de imagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. URN da imagem registrada no LinkedIn em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.UploadImage(ctx, linkedin.UploadImageParams{
	File: json.RawMessage(`{"name":"capa.png","mimetype":"image/png","s3key":"uploads/capa.png"}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadVideo

Envia um vídeo MP4 ao LinkedIn e devolve o video_urn para acompanhamento. O vídeo ainda não aparece no feed até você confirmar AVAILABLE em GetVideos e chamar CreateVideoPost.

**Quando usar:** Na primeira etapa do fluxo manual de vídeo quando você precisa separar o upload da publicação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.File` | `json.RawMessage` | Não | Arquivo de vídeo entregue diretamente à ferramenta. |
| `in.VideoURL` | `string` | Não | Endereço HTTP/HTTPS público de um vídeo MP4. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador video_urn e dados do envio em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
res, _, err := client.UploadVideo(ctx, linkedin.UploadVideoParams{
	VideoURL: "https://cdn.example.com/apresentacao.mp4",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Retorna a versão do toolkit do LinkedIn atualmente fixada nesta instância do cliente.

**Quando usar:** Para registrar em logs ou diagnósticos qual revisão do toolkit está ativa nas chamadas ao Composio.

**Rota da API:** Leitura local do campo guardado no cliente Go, sem requisição de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com a versão configurada do toolkit (padrão DefaultVersion).

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
fmt.Println(client.Version())
```

### Client.WhoAmI

Identifica qual conta do LinkedIn está autenticada na conexão ativa do Composio.

**Quando usar:** Para conferir rapidamente se a conexão está ativa e qual usuário responderá pelas ações antes de publicar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `WhoAmIParams` | Sim | Estrutura sem campos exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resumo de identidade da conta conectada em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
var params linkedin.WhoAmIParams
res, _, err := client.WhoAmI(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do LinkedIn no Composio enviado em todas as chamadas do cliente.

**Quando usar:** Passe em NewClient ou NewClientFromEnv quando o cliente operar sempre sobre a mesma conta conectada.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio da conta conectada no Composio (como "ca_exemplo_01"). |

**Retorno:** `Option`. Option que grava a conta conectada padrão no cliente.

**Exemplo:**

```go
c, err := linkedin.NewClientFromEnv(linkedin.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithMaxPollAttempts

Altera o número máximo de verificações de status feitas por PublishImagePost, PublishVideoPost e UploadDocumentAndWait antes de abortar.

**Quando usar:** Ao enviar vídeos ou documentos maiores que levam mais tempo para o LinkedIn finalizar o processamento.

```go
func WithMaxPollAttempts(n int) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int` | Sim | Número inteiro maior ou igual a 1 indicando o teto de tentativas (padrão 20). |

**Retorno:** `Option`. Option que redefine o limite de polling no cliente.

**Exemplo:**

```go
c, err := linkedin.NewClientFromEnv(linkedin.WithMaxPollAttempts(40))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithPollInterval

Define o intervalo de espera entre consultas consecutivas de status nos atalhos multi-etapa do LinkedIn.

**Quando usar:** Para espaçar as verificações em vídeos longos ou acelerar testes automatizados.

```go
func WithPollInterval(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva de espera entre tentativas (padrão 3 segundos). |

**Retorno:** `Option`. Option que ajusta o intervalo de polling no cliente.

**Exemplo:**

```go
c, err := linkedin.NewClientFromEnv(linkedin.WithPollInterval(5 * time.Second))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do LinkedIn.

**Quando usar:** Em sistemas multiusuário nos quais o Composio seleciona a conta conectada a partir do identificador do usuário.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final registrado no Composio. |

**Retorno:** `Option`. Option que grava o usuário final padrão no cliente.

**Exemplo:**

```go
c, err := linkedin.NewClientFromEnv(linkedin.WithUserID("empresa_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada (DefaultVersion) do toolkit do LinkedIn usada em cada chamada ao Composio.

**Quando usar:** Para testar ou fixar uma revisão diferente do toolkit sem alterar a versão padrão do pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Texto não vazio com a versão do toolkit do LinkedIn. |

**Retorno:** `Option`. Option que ajusta a versão do toolkit no cliente.

**Exemplo:**

```go
c, err := linkedin.NewClientFromEnv(linkedin.WithVersion("20261225_00"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### EscapeLittleText

Escapa com barra invertida os 15 caracteres reservados do formato little text da Posts API do LinkedIn (| { } @ [ ] ( ) < > # \ * _ ~).

**Quando usar:** Quando você quiser publicar texto literal em CreatePostParams.Commentary sem que o LinkedIn interprete caracteres reservados como menções, hashtags ou formatação. O SDK não chama esta função sozinho para preservar menções e hashtags montadas de propósito.

```go
func EscapeLittleText(text string) string
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `text` | `string` | Sim | Texto comum a ser escapado antes do envio em Commentary. |

**Retorno:** `string`. Texto com cada caractere reservado precedido de barra invertida (\).

**Exemplo:**

```go
texto := linkedin.EscapeLittleText("Preço (R$ 100) * 2 | [promo]")
fmt.Println(texto)
```

### ImageFromFile

Monta um ImageAttachment a partir de um arquivo já enviado ao armazenamento do Composio (nome, tipo MIME e s3key).

**Quando usar:** Ao anexar imagens em CreatePostParams.Images usando arquivos subidos pelo serviço de arquivos do Composio.

```go
func ImageFromFile(name, mimeType, s3Key string) ImageAttachment
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Nome original do arquivo de imagem. |
| `mimeType` | `string` | Sim | Tipo MIME da imagem, como "image/png" ou "image/jpeg". |
| `s3Key` | `string` | Sim | Chave S3 devolvida pelo upload de arquivos do Composio. |

**Retorno:** `ImageAttachment`. Valor ImageAttachment pronto para entrar na lista Images de CreatePostParams.

**Exemplo:**

```go
anexo := linkedin.ImageFromFile("banner.png", "image/png", "uploads/banner.png")
fmt.Println(anexo)
```

### ImageFromURN

Monta um ImageAttachment a partir de um URN de imagem do LinkedIn (urn:li:image:...) já enviado e pronto.

**Quando usar:** Ao anexar em CreatePostParams.Images uma imagem obtida por InitializeImageUpload ou UploadImage.

```go
func ImageFromURN(urn string) ImageAttachment
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `urn` | `string` | Sim | URN da imagem no LinkedIn, como "urn:li:image:C4E10AQExemplo01". |

**Retorno:** `ImageAttachment`. Valor ImageAttachment serializado como string URN na chamada de CreatePost.

**Exemplo:**

```go
anexo := linkedin.ImageFromURN("urn:li:image:C4E10AQExemplo01")
fmt.Println(anexo)
```

### NewClient

Constrói um cliente tipado do LinkedIn reutilizando um cliente base *composio.Client já inicializado.

**Quando usar:** Quando sua aplicação compartilha o mesmo *composio.Client entre vários SDKs ou aplica transporte HTTP próprio.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base *composio.Client já autenticado; não pode ser nulo. |
| `opts` | `...Option` | Não | Opções opcionais como WithConnectedAccountID, WithUserID, WithVersion, WithPollInterval e WithMaxPollAttempts. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para uso concorrente, ou erro se base ou alguma opção for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := linkedin.NewClient(
	base,
	linkedin.WithConnectedAccountID("ca_exemplo_01"),
	linkedin.WithUserID("empresa_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Cria o cliente base do Composio e o cliente do LinkedIn lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_LINKEDIN_* do ambiente.

**Quando usar:** Na inicialização rápida de servidores, workers e CLIs configurados por variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais que prevalecem sobre os valores do ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para Client configurado, ou erro se faltarem credenciais obrigatórias ou alguma opção falhar.

**Erros para tratar:**

- `ErrProviderAPI`: A API do LinkedIn recusou a operação (por exemplo, falta de permissão w_organization_social para publicar em Página de Empresa, token expirado 401 ou URN inexistente 404). Use errors.As com *ProviderError para inspecionar Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio barrou a execução antes da chamada ao LinkedIn por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Verifique ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, vencida ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial usada no cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do LinkedIn foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em publicações, comentários, uploads ou exclusões, confira o perfil ou a Página antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Consulte o feed do LinkedIn antes de reenviar para evitar post ou comentário duplicado.

**Exemplo:**

```go
c, err := linkedin.NewClientFromEnv(linkedin.WithVersion(linkedin.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultMaxPollAttempts` | `20` | Limite padrão de 20 consultas de status antes de um atalho de upload ou publicação desistir com ErrAssetNotReady. |
| `DefaultPollInterval` | `-` | Espera padrão de 3 segundos entre consultas consecutivas de processamento de imagem, documento ou vídeo. |
| `DefaultVersion` | `"20261225_00"` | Versão fixada do toolkit do LinkedIn no Composio ("20261225_00") usada por NewClient quando WithVersion não é informada. |
| `SlugCreateArticleShare` | `"LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE"` | Identificador LINKEDIN_CREATE_ARTICLE_OR_URL_SHARE da ferramenta que publica um link ou artigo com comentário no feed. |
| `SlugCreateComment` | `"LINKEDIN_CREATE_COMMENT_ON_POST"` | Identificador LINKEDIN_CREATE_COMMENT_ON_POST da ferramenta que publica um comentário ou resposta em um post do LinkedIn. |
| `SlugCreatePost` | `"LINKEDIN_CREATE_LINKED_IN_POST"` | Identificador LINKEDIN_CREATE_LINKED_IN_POST da ferramenta que publica um post de texto ou com imagens no perfil ou na Página da empresa. |
| `SlugCreateVideoPost` | `"LINKEDIN_CREATE_VIDEO_POST"` | Identificador LINKEDIN_CREATE_VIDEO_POST da ferramenta que publica no feed um vídeo já enviado e processado. |
| `SlugDeleteComment` | `"LINKEDIN_DELETE_COMMENT"` | Identificador LINKEDIN_DELETE_COMMENT da ferramenta que apaga definitivamente um comentário de um post. |
| `SlugDeletePost` | `"LINKEDIN_DELETE_POST"` | Identificador LINKEDIN_DELETE_POST da ferramenta atual que exclui uma publicação usando o URN completo do post. |
| `SlugDeleteSharePost` | `"LINKEDIN_DELETE_LINKED_IN_POST"` | Identificador LINKEDIN_DELETE_LINKED_IN_POST da ferramenta que exclui uma publicação a partir de um share_id sem prefixo URN. |
| `SlugDeleteUGCPost` | `"LINKEDIN_DELETE_UGC_POST"` | Identificador LINKEDIN_DELETE_UGC_POST da ferramenta descontinuada da antiga API de posts UGC para excluir publicações. |
| `SlugGetAdTargetingFacets` | `"LINKEDIN_GET_AD_TARGETING_FACETS"` | Identificador LINKEDIN_GET_AD_TARGETING_FACETS da ferramenta que lista os critérios disponíveis para segmentação de público de anúncios. |
| `SlugGetAudienceCounts` | `"LINKEDIN_GET_AUDIENCE_COUNTS"` | Identificador LINKEDIN_GET_AUDIENCE_COUNTS da ferramenta que estima o tamanho de um público segmentado para anúncios, sem gastar verba. |
| `SlugGetCompanyInfo` | `"LINKEDIN_GET_COMPANY_INFO"` | Identificador LINKEDIN_GET_COMPANY_INFO da ferramenta que lista as Páginas de Empresa em que a conta conectada possui papel administrativo. |
| `SlugGetDocument` | `"LINKEDIN_GET_DOCUMENT"` | Identificador LINKEDIN_GET_DOCUMENT da ferramenta que consulta o status e os dados de um documento (PDF, PPTX ou DOCX) enviado. |
| `SlugGetGroupDefinition` | `"LINKEDIN_GET_GROUP_DEFINITION"` | Identificador LINKEDIN_GET_GROUP_DEFINITION da ferramenta que consulta nome e metadados de um grupo do LinkedIn pelo ID numérico. |
| `SlugGetImage` | `"LINKEDIN_GET_IMAGE"` | Identificador LINKEDIN_GET_IMAGE da ferramenta que verifica o status de processamento e os detalhes de uma imagem enviada. |
| `SlugGetImages` | `"LINKEDIN_GET_IMAGES"` | Identificador LINKEDIN_GET_IMAGES da ferramenta que consulta detalhes de várias imagens enviadas em uma única chamada. |
| `SlugGetMyInfo` | `"LINKEDIN_GET_MY_INFO"` | Identificador LINKEDIN_GET_MY_INFO da ferramenta que retorna dados do perfil pessoal autenticado na conta conectada. |
| `SlugGetNetworkSize` | `"LINKEDIN_GET_NETWORK_SIZE"` | Identificador LINKEDIN_GET_NETWORK_SIZE da ferramenta que consulta o tamanho da rede ou total de seguidores de uma organização. |
| `SlugGetOrgPageStats` | `"LINKEDIN_GET_ORG_PAGE_STATS"` | Identificador LINKEDIN_GET_ORG_PAGE_STATS da ferramenta que retorna estatísticas de visitas e visualizações da Página da empresa. |
| `SlugGetPerson` | `"LINKEDIN_GET_PERSON"` | Identificador LINKEDIN_GET_PERSON da ferramenta que consulta os dados de perfil de um membro específico do LinkedIn. |
| `SlugGetPostContent` | `"LINKEDIN_GET_POST_CONTENT"` | Identificador LINKEDIN_GET_POST_CONTENT da ferramenta que lê o conteúdo e metadados de uma publicação específica pelo URN. |
| `SlugGetShareStats` | `"LINKEDIN_GET_SHARE_STATS"` | Identificador LINKEDIN_GET_SHARE_STATS da ferramenta que traz métricas de alcance, cliques e engajamento das publicações da empresa. |
| `SlugGetVideos` | `"LINKEDIN_GET_VIDEOS"` | Identificador LINKEDIN_GET_VIDEOS da ferramenta que consulta status de processamento e detalhes de um ou mais vídeos enviados. |
| `SlugInitializeDocumentUpload` | `"LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD"` | Identificador LINKEDIN_INITIALIZE_DOCUMENT_UPLOAD da ferramenta que reserva um URN de documento e gera a URL assinada para envio dos bytes. |
| `SlugInitializeImageUpload` | `"LINKEDIN_INITIALIZE_IMAGE_UPLOAD"` | Identificador LINKEDIN_INITIALIZE_IMAGE_UPLOAD da ferramenta que reserva um URN de imagem e gera a URL assinada para envio dos bytes. |
| `SlugListReactions` | `"LINKEDIN_LIST_REACTIONS"` | Identificador LINKEDIN_LIST_REACTIONS da ferramenta que lista as reações (curtir, parabéns, apoio) recebidas por um post ou comentário. |
| `SlugRegisterImageUpload` | `"LINKEDIN_REGISTER_IMAGE_UPLOAD"` | Identificador LINKEDIN_REGISTER_IMAGE_UPLOAD da ferramenta descontinuada para registrar um upload de imagem. |
| `SlugSearchAdTargetingEntities` | `"LINKEDIN_SEARCH_AD_TARGETING_ENTITIES"` | Identificador LINKEDIN_SEARCH_AD_TARGETING_ENTITIES da ferramenta que pesquisa cargos, setores ou locais para montar segmentação de anúncios. |
| `SlugUploadDocument` | `"LINKEDIN_UPLOAD_DOCUMENT"` | Identificador LINKEDIN_UPLOAD_DOCUMENT da ferramenta que sobe um arquivo PDF, DOC, DOCX, PPT ou PPTX para o LinkedIn sem publicar post. |
| `SlugUploadImage` | `"LINKEDIN_UPLOAD_IMAGE"` | Identificador LINKEDIN_UPLOAD_IMAGE da ferramenta que envia uma imagem JPEG, PNG ou GIF ao LinkedIn para uso posterior em um post. |
| `SlugUploadVideo` | `"LINKEDIN_UPLOAD_VIDEO"` | Identificador LINKEDIN_UPLOAD_VIDEO da ferramenta que sobe um vídeo MP4 ao LinkedIn e devolve o video_urn antes da publicação. |
| `SlugWhoAmI` | `"LINKEDIN_WHO_AM_I"` | Identificador LINKEDIN_WHO_AM_I da ferramenta que identifica o perfil autenticado na conexão ativa do Composio. |
| `StatusAvailable` | `"AVAILABLE"` | Estado "AVAILABLE" indicando que a imagem, documento ou vídeo terminou de processar no LinkedIn e está pronto para uso. |
| `StatusFailed` | `"PROCESSING_FAILED"` | Estado "PROCESSING_FAILED" indicando que o LinkedIn não conseguiu processar o arquivo enviado. |
| `StatusProcessing` | `"PROCESSING"` | Estado "PROCESSING" indicando que o LinkedIn ainda está processando o arquivo após o upload. |
| `StatusWaitingUpload` | `"WAITING_UPLOAD"` | Estado "WAITING_UPLOAD" indicando que o URN foi reservado, mas os bytes do arquivo ainda não foram enviados. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAssetNotReady` | A imagem, documento ou vídeo enviado falhou no processamento (PROCESSING_FAILED) ou não chegou a AVAILABLE dentro do limite de tentativas. Nenhum atalho tenta publicar nesse estado. |
| `ErrProviderAPI` | A API do LinkedIn rejeitou a chamada por permissão ausente, escopo insuficiente para Página de Empresa, token vencido ou URN inválido. Extraia *ProviderError com errors.As para ler Code, Status e Message. |
| `ErrPublishResultUncertain` | A publicação terminou sem devolver o identificador ou URN do post. A publicação pode já estar visível no feed; confira o LinkedIn antes de tentar de novo. |

