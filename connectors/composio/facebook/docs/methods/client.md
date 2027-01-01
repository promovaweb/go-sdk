# Client (Facebook (Composio) SDK para Go)

Cliente tipado que executa as 146 ferramentas do Facebook no Composio e oferece 6 atalhos de alto nível (ListPages, PublishPost, RescheduleScheduledPost, ReplyComment, SendMessenger e PageMetricsSummary). É seguro para uso concorrente.

### Client.AddPageLocation

Cadastra uma loja física nova ou vincula uma Página de filial já existente à Página matriz no Facebook, definindo endereço, telefone, horários e opções de retirada visíveis para quem busca unidades próximas.

**Quando usar:** Ao abrir uma filial nova ou conectar uma unidade já criada no Facebook à Página principal da rede para centralizar endereços e horários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddPageLocation(ctx context.Context, in AddPageLocationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Hours` | `json.RawMessage` | Não | Objeto JSON com horários de abertura e fechamento por dia da semana, como mon_1_open e mon_1_close (até dois turnos por dia). |
| `in.Phone` | `string` | Não | Telefone da filial; obrigatório ao criar uma nova Página de localização. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página matriz administrada. |
| `in.Location` | `json.RawMessage` | Não | Objeto JSON com o endereço físico da loja; obrigatório ao criar uma nova Página de localização. |
| `in.IsFranchise` | `*bool` | Não | Informa se a unidade cadastrada opera no modelo de franquia. |
| `in.MainPageID` | `string` | Sim | Identificador obrigatório da Página principal (matriz) enviado no corpo da requisição. |
| `in.PlaceTopics` | `[]int64` | Não | Lista de códigos inteiros de categorias de local da Meta; obrigatória ao criar uma nova unidade. |
| `in.StoreNumber` | `int64` | Sim | Número inteiro obrigatório definido pelo seu sistema para identificar a filial. |
| `in.PickupOptions` | `[]string` | Não | Lista de modalidades de retirada no local disponíveis nesta loja. |
| `in.IgnoreWarnings` | `*bool` | Não | Quando verdadeiro, ignora alertas não impeditivos da Meta, como divergência leve entre endereço e coordenadas. |
| `in.LocationPageID` | `string` | Não | Identificador de uma Página de unidade já existente que será vinculada ou atualizada. |
| `in.TemporaryStatus` | `string` | Não | Situação temporária de funcionamento da loja, como fechamento temporário ou operação parcial. |
| `in.PermanentlyClosed` | `*bool` | Não | Sinaliza se esta unidade encerrou as atividades de forma definitiva. |
| `in.DifferentlyOpenOfferings` | `json.RawMessage` | Não | Objeto JSON indicando quais serviços seguem ativos ou suspensos quando o status temporário é differently_open. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com a confirmação da unidade registrada, a resposta HTTP do Composio e erro se houver recusa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
franquia := false
res, _, err := client.AddPageLocation(ctx, facebook.AddPageLocationParams{
	PageID:      "100000000000001",
	MainPageID:  "100000000000001",
	StoreNumber: 12,
	Phone:       "(11) 0000-0000",
	IsFranchise: &franquia,
	PlaceTopics: []int64{192119584190796},
	Location:    json.RawMessage(`{"street":"Av. Paulista, 1000","city":"Sao Paulo","zip":"01310-100","country":"Brazil"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AssignPageAgency

Libera o acesso de uma Página do Facebook para uma agência parceira no Gerenciador de Negócios, limitando o trabalho apenas às tarefas autorizadas. A mudança entra em vigor assim que a Meta confirma a solicitação.

**Quando usar:** Quando você contrata uma agência de mídia ou social media e precisa conceder acesso controlado à Página sem compartilhar senha pessoal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AssignPageAgency(ctx context.Context, in AssignPageAgencyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook que será compartilhada. |
| `in.Business` | `string` | Sim | Identificador numérico obrigatório do negócio da agência no Gerenciador de Negócios (não é ID de pessoa). |
| `in.PermittedTasks` | `[]string` | Não | Lista opcional de tarefas permitidas para a agência, como publicar conteúdo ou moderar mensagens. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult trazendo o JSON da autorização, a resposta bruta do Composio e erro em caso de falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.AssignPageAgency(ctx, facebook.AssignPageAgencyParams{
	PageID:         "100000000000001",
	Business:       "880000000000123",
	PermittedTasks: []string{"ADVERTISE", "ANALYZE", "CREATE_CONTENT"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AssignPageTask

Atribui tarefas específicas de operação na Página, como publicar posts, responder comentários ou ver métricas, a um integrante da equipe ou usuário de sistema dentro do Gerenciador de Negócios.

**Quando usar:** No cadastro de um novo colaborador ou de uma integração técnica que precisa atuar na Página com permissões restritas ao necessário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AssignPageTask(ctx context.Context, in AssignPageTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.User` | `string` | Sim | Identificador obrigatório do usuário vinculado ao negócio ou do usuário de sistema. |
| `in.Tasks` | `[]string` | Sim | Lista obrigatória de tarefas concedidas na Página, como MANAGE, CREATE_CONTENT ou MODERATE. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página onde as tarefas serão liberadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega ToolResult com a confirmação das permissões gravadas, a resposta do Composio e erro se a Meta recusar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.AssignPageTask(ctx, facebook.AssignPageTaskParams{
	PageID: "100000000000001",
	User:   "120000000000456",
	Tasks:  []string{"CREATE_CONTENT", "MODERATE"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BlockPageUsers

Bloqueia perfis ou outras Páginas na sua Página do Facebook, impedindo imediatamente que essas contas publiquem comentários, reajam às postagens ou enviem mensagens no Messenger.

**Quando usar:** Para moderar spam, golpes ou contas abusivas que estejam atrapalhando os comentários ou a caixa de entrada da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BlockPageUsers(ctx context.Context, in BlockPageUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Asid` | `[]string` | Não | Identificadores de usuário no escopo do aplicativo (ASID) para bloquear. |
| `in.Psid` | `[]string` | Não | Identificadores de usuário no escopo da Página (PSID) para bloquear. |
| `in.User` | `[]string` | Sim | Lista obrigatória de IDs de usuários ou Páginas que deixarão de poder comentar ou enviar mensagens. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página onde o bloqueio será aplicado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz um ToolResult indicando o resultado por conta bloqueada, junto da resposta HTTP do Composio e eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.BlockPageUsers(ctx, facebook.BlockPageUsersParams{
	PageID: "100000000000001",
	User:   []string{"990000000000777"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ConfigureMessengerNLP

Ativa, desativa ou ajusta o reconhecimento automático de idioma e intenções nas mensagens recebidas no bate-papo da Página, mudando como o atendimento interpreta frases de clientes.

**Quando usar:** Ao ligar o entendimento automático de datas, cumprimentos e intenções no Messenger da loja ou ajustar o idioma usado pelo robô.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ConfigureMessengerNLP(ctx context.Context, in ConfigureMessengerNLPParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Model` | `string` | Não | Modelo de idioma integrado usado em produção para interpretar mensagens recebidas. |
| `in.NBest` | `*int64` | Não | Quantidade de intenções e atributos adicionais retornados além do melhor palpite. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.APIVersion` | `string` | Não | Versão opcional da API de linguagem natural; normalmente omitida para usar o padrão da Meta. |
| `in.NlpEnabled` | `*bool` | Não | Liga (true) ou desliga (false) o reconhecimento automático de linguagem natural na Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult confirmando a configuração gravada no Messenger, a resposta do Composio e erro quando falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
ativar := true
res, _, err := client.ConfigureMessengerNLP(ctx, facebook.ConfigureMessengerNLPParams{
	PageID:     "100000000000001",
	NlpEnabled: &ativar,
	Model:      "PORTUGUESE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateAd

Registra um anúncio novo na conta de anúncios conectando um criativo a um conjunto de anúncios. O anúncio nasce no estado informado: em pausado (PAUSED) não consome verba, enquanto em ativo (ACTIVE) começa a gastar o orçamento do conjunto assim que a Meta aprova a peça.

**Quando usar:** Depois de já ter o conjunto de anúncios e o criativo prontos, para colocar a peça na fila de revisão da Meta ou deixá-la pausada para conferência.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateAd(ctx context.Context, in CreateAdParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome obrigatório do anúncio exibido no painel da Meta; aceita emojis. |
| `in.Status` | `string` | Não | Estado inicial do anúncio; a Meta usa pausado (PAUSED) por padrão para evitar gasto acidental. |
| `in.Adlabels` | `[]json.RawMessage` | Não | Lista de etiquetas JSON para organizar e filtrar o anúncio no Gerenciador de Anúncios. |
| `in.AdsetID` | `string` | Não | Identificador de um conjunto de anúncios já existente onde o anúncio será inserido. |
| `in.Creative` | `json.RawMessage` | Sim | Objeto JSON obrigatório que referencia o criativo (por exemplo, com creative_id). |
| `in.Priority` | `*int64` | Não | Número de prioridade do anúncio na entrega. |
| `in.AdsetSpec` | `json.RawMessage` | Não | Definição JSON de um novo conjunto de anúncios criado junto com o anúncio, como alternativa a AdsetID. |
| `in.AudienceID` | `string` | Não | Identificador de público associado ao anúncio, quando aplicável. |
| `in.DateFormat` | `string` | Não | Formato de data adotado na requisição. |
| `in.SourceAdID` | `string` | Não | Identificador de um anúncio de origem quando o novo anúncio nasce de uma cópia. |
| `in.AdAccountID` | `string` | Sim | Identificador obrigatório da conta de anúncios, apenas com dígitos ou com prefixo act_. |
| `in.TrackingSpecs` | `json.RawMessage` | Não | Objeto ou lista JSON com regras de rastreamento de conversões e pixels. |
| `in.DisplaySequence` | `*int64` | Não | Posição de exibição do anúncio dentro da sequência da campanha. |
| `in.ConversionDomain` | `string` | Não | Domínio verificado usado para atribuição de conversões, como example.com. |
| `in.ExecutionOptions` | `[]string` | Não | Opções de execução da Meta; enviar validate_only valida os dados sem criar o anúncio. |
| `in.EngagementAudience` | `*bool` | Não | Quando verdadeiro, cria um público com quem interagir com este anúncio. |
| `in.AdScheduleEndTime` | `string` | Não | Data e hora de término individual do anúncio, aceitas apenas em campanhas de vendas ou promoção de app. |
| `in.AdScheduleStartTime` | `string` | Não | Data e hora de início individual do anúncio, válidas apenas em campanhas de vendas ou promoção de app. |
| `in.IncludeDemolinkHashes` | `*bool` | Não | Quando verdadeiro, inclui hashes de link de demonstração na resposta. |
| `in.CreativeAssetGroupsSpec` | `string` | Não | Especificação serializada de grupos de ativos criativos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult contendo o ID do anúncio novo no JSON da Meta, acompanhado da resposta HTTP e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateAd(ctx, facebook.CreateAdParams{
	AdAccountID: "act_450000000000001",
	Name:        "Promocao Vitrine Outono",
	AdsetID:     "23850000000000010",
	Status:      "PAUSED",
	Creative:    json.RawMessage(`{"creative_id":"23850000000000099"}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateAdCreative

Salva na biblioteca da conta de anúncios apenas o criativo, reunindo arte, texto, link e botão de ação. Esta chamada não cria anúncio nem gasta verba sozinha até ser associada a um anúncio ativo.

**Quando usar:** Antes de criar o anúncio propriamente dito, para preparar o texto e a imagem da oferta ou reaproveitar um post da Página como peça publicitária.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateAdCreative(ctx context.Context, in CreateAdCreativeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Body` | `string` | Não | Texto principal exibido no anúncio; aceita emojis. |
| `in.Name` | `string` | Não | Nome interno do criativo na biblioteca de anúncios. |
| `in.Title` | `string` | Não | Título usado em anúncios de curtidas na Página. |
| `in.ActorID` | `string` | Não | Identificador da Página que aparece como autora do anúncio. |
| `in.Adlabels` | `[]json.RawMessage` | Não | Lista de etiquetas JSON para classificar o criativo na conta. |
| `in.LinkURL` | `string` | Não | Endereço da aba de destino em uma Página do Facebook. |
| `in.URLTags` | `string` | Não | Parâmetros de rastreamento (como UTMs) anexados automaticamente às URLs compatíveis. |
| `in.ImageURL` | `string` | Não | URL de imagem hospedada pelo anunciante (não usar links internos retornados pelo Facebook). |
| `in.ObjectID` | `string` | Não | Identificador do objeto do Facebook que está sendo promovido. |
| `in.ImageFile` | `json.RawMessage` | Não | Arquivo de imagem enviado diretamente para o criativo, com limite de 8 MB. |
| `in.ImageHash` | `string` | Não | Hash de imagem já enviada à biblioteca; ignorado se ObjectStorySpec ou ObjectStoryID for informado. |
| `in.LinkOgID` | `string` | Não | Identificador Open Graph do link anunciado. |
| `in.ObjectURL` | `string` | Não | Link de destino do clique quando o anúncio não está ligado a uma Página. |
| `in.ImageCrops` | `json.RawMessage` | Não | Objeto JSON com recortes de imagem definidos por proporção de tela. |
| `in.ObjectType` | `string` | Não | Tipo de objeto do Facebook promovido pelo criativo. |
| `in.ReferralID` | `string` | Não | Identificador de configuração de anúncio de indicação. |
| `in.TemplateURL` | `string` | Não | URL de produto que substitui o link padrão vindo do feed do catálogo. |
| `in.AdAccountID` | `string` | Sim | Identificador obrigatório da conta de anúncios, com ou sem o prefixo act_. |
| `in.ThumbnailURL` | `string` | Não | Endereço da imagem de miniatura exibida para vídeos ou prévias. |
| `in.CallToAction` | `json.RawMessage` | Não | Objeto JSON do botão de chamada para ação com tipo obrigatório e destino opcional. |
| `in.ProductSetID` | `string` | Não | Identificador do conjunto de produtos do catálogo usado em anúncios dinâmicos. |
| `in.AssetFeedSpec` | `json.RawMessage` | Não | Objeto JSON com variações de imagens, vídeos, textos, títulos e links para criativo dinâmico. |
| `in.BrandedContent` | `json.RawMessage` | Não | Objeto JSON com a configuração de parceria de conteúdo de marca. |
| `in.ObjectStoryID` | `string` | Não | Identificador de uma publicação já existente na Página (formato PAGE_ID_POST_ID). |
| `in.ThreadsUserID` | `string` | Não | Identificador de perfil no Threads vinculado ao criativo. |
| `in.BundleFolderID` | `string` | Não | Identificador da pasta de pacotes em anúncios dinâmicos. |
| `in.DynamicAdVoice` | `string` | Não | Voz da Página exibida em anúncios dinâmicos locais. |
| `in.ApplinkTreatment` | `string` | Não | Comportamento de redirecionamento quando o link do aplicativo não abre em anúncios dinâmicos. |
| `in.ExecutionOptions` | `[]string` | Não | Lista de opções da Meta; enviar validate_only checa o criativo sem salvá-lo. |
| `in.InstagramUserID` | `string` | Não | Identificador da conta do Instagram associada ao criativo. |
| `in.ObjectStorySpec` | `json.RawMessage` | Não | Objeto JSON de publicação nova não listada contendo page_id e dados de link, foto, vídeo, texto ou catálogo. |
| `in.PlacePageSetID` | `string` | Não | Identificador do conjunto de Páginas de lojas para anúncios dinâmicos locais. |
| `in.PlayableAssetID` | `string` | Não | Identificador de ativo jogável interativo para anúncios de jogos ou apps. |
| `in.TemplateURLSpec` | `json.RawMessage` | Não | Objeto JSON com modelos de link web e deep link de aplicativo. |
| `in.AdDisclaimerSpec` | `json.RawMessage` | Não | Objeto JSON de aviso legal com título obrigatório e texto ou URL opcionais. |
| `in.DestinationSetID` | `string` | Não | Identificador do conjunto de produtos de destino no catálogo. |
| `in.ExistingPostTitle` | `string` | Não | Título associado a uma publicação já existente promovida como anúncio. |
| `in.MediaSourcingSpec` | `json.RawMessage` | Não | Objeto JSON com fontes extras de imagem ou vídeo para o criativo. |
| `in.ContextualMultiAds` | `json.RawMessage` | Não | Objeto JSON que define participação e elegibilidade em formatos multianúncio. |
| `in.PageWelcomeMessage` | `string` | Não | Saudação inicial no Messenger; para WhatsApp, configure dentro de ObjectStorySpec. |
| `in.RecommenderSettings` | `json.RawMessage` | Não | Objeto JSON com regras de recomendação de itens em anúncios dinâmicos. |
| `in.CategoryMediaSource` | `string` | Não | Modo de exibição de mídia para anúncios dinâmicos por categoria. |
| `in.EnableDirectInstall` | `*bool` | Não | Ativa instalação direta de aplicativo em aparelhos compatíveis. |
| `in.AuthorizationCategory` | `string` | Não | Categoria de autorização para conteúdo político ou de tema social; não vale para anúncios dinâmicos. |
| `in.CategorizationCriteria` | `string` | Não | Critério de categorização usado em anúncios dinâmicos por categoria. |
| `in.DegreesOfFreedomSpec` | `json.RawMessage` | Não | Objeto JSON que libera ou restringe ajustes automáticos do criativo pela Meta. |
| `in.InstagramPermalinkURL` | `string` | Não | Endereço público de uma publicação do Instagram para rodar como anúncio. |
| `in.PlatformCustomizations` | `json.RawMessage` | Não | Objeto JSON com substituições de imagem ou vídeo específicas por posicionamento. |
| `in.PortraitCustomizations` | `json.RawMessage` | Não | Objeto JSON de aparência personalizada para posicionamentos verticais. |
| `in.UsePageActorOverride` | `*bool` | Não | Exibe a Página como remetente em anúncios de aplicativos móveis. |
| `in.FacebookBrandedContent` | `json.RawMessage` | Não | Objeto JSON com sponsor_page_id e status de compartilhamento de conteúdo de marca no Facebook. |
| `in.EnableLaunchInstantApp` | `*bool` | Não | Ativa abertura de aplicativo instantâneo em aparelhos compatíveis. |
| `in.InstagramBrandedContent` | `json.RawMessage` | Não | Objeto JSON com sponsor_id e sponsor_asset_id para parceria no Instagram. |
| `in.SourceInstagramMediaID` | `string` | Não | Identificador de mídia do Instagram usada como base do anúncio. |
| `in.FormatTransformationSpec` | `[]json.RawMessage` | Não | Lista JSON de regras de adaptação de formato do criativo. |
| `in.InteractiveComponentsSpec` | `json.RawMessage` | Não | Objeto JSON de elementos interativos sobrepostos à mídia, como enquetes. |
| `in.WamoWhatsappIdentitySpec` | `json.RawMessage` | Não | Objeto JSON com identificador e número de telefone de marketing no WhatsApp. |
| `in.BrandedContentSponsorPageID` | `string` | Não | Identificador da Página patrocinadora em anúncios de conteúdo de marca. |
| `in.MarketingMessageStructuredSpec` | `json.RawMessage` | Não | Objeto JSON com ajustes opcionais de mensagem de marketing no WhatsApp. |
| `in.RegionalRegulationDisclaimerSpec` | `json.RawMessage` | Não | Objeto JSON de aviso regulatório exigido por região. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega um ToolResult com o ID do criativo gravado na conta, a resposta do Composio e erro se algo falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateAdCreative(ctx, facebook.CreateAdCreativeParams{
	AdAccountID: "act_450000000000001",
	Name:        "Criativo Colecao Inverno",
	ObjectStorySpec: json.RawMessage(`{"page_id":"100000000000001","link_data":{"message":"Nova colecao com frete gratis hoje.","link":"https://example.com/inverno","image_hash":"abc123def456"}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateAdSet

Monta um conjunto de anúncios dentro da conta definindo público, orçamento, lance e período de entrega. O gasto depende do estado escolhido: em pausado (PAUSED) nada é cobrado, já em ativo (ACTIVE) o orçamento fica liberado assim que houver anúncios ativos e aprovados nesse conjunto.

**Quando usar:** Logo após definir a campanha, para segmentar cidade, idade, orçamento diário ou total e objetivo de otimização antes de anexar os anúncios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateAdSet(ctx context.Context, in CreateAdSetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome obrigatório do conjunto de anúncios no painel; aceita emojis. |
| `in.Status` | `string` | Não | Estado inicial do conjunto; pausado (PAUSED) por padrão para impedir gasto imediato. |
| `in.Adlabels` | `[]json.RawMessage` | Não | Lista de etiquetas JSON associadas ao conjunto de anúncios. |
| `in.EndTime` | `string` | Não | Data e hora de término (ISO 8601 ou timestamp Unix); obrigatório quando LifetimeBudget é usado. |
| `in.DsaPayor` | `string` | Não | Nome de quem paga pelos anúncios voltados à União Europeia e territórios associados. |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON de segmentação de público, incluindo países, idades, interesses e posicionamentos. |
| `in.TimeStop` | `string` | Não | Horário de parada alternativo em ISO 8601 ou timestamp Unix. |
| `in.BidAmount` | `*int64` | Não | Limite de lance ou custo-alvo na menor unidade da moeda da conta (centavos em BRL e USD). |
| `in.DailyImps` | `*int64` | Não | Limite de impressões diárias; aceito apenas em campanhas FIXED_CPM. |
| `in.StartTime` | `string` | Não | Data e hora de início da veiculação (ISO 8601 ou timestamp Unix). |
| `in.TimeStart` | `string` | Não | Horário de início alternativo em ISO 8601 ou timestamp Unix. |
| `in.AdSetGoal` | `json.RawMessage` | Não | Objeto JSON de estratégia de ciclo de vida do cliente; exige campanha OUTCOME_SALES e liberação na conta. |
| `in.CampaignID` | `string` | Não | Identificador de uma campanha já existente; informe este campo ou CampaignSpec. |
| `in.PacingType` | `[]string` | Não | Ritmo de entrega do orçamento, como standard ou agendamento por faixa horária. |
| `in.BidStrategy` | `string` | Não | Estratégia de lance aplicada pela Meta no leilão. |
| `in.DailyBudget` | `*int64` | Não | Orçamento diário na menor unidade da moeda da conta (por exemplo, 5000 representa R$ 50,00 em BRL). |
| `in.AdAccountID` | `string` | Sim | Identificador obrigatório da conta de anúncios, como dígitos puros ou com prefixo act_. |
| `in.BillingEvent` | `string` | Não | Evento cobrado no faturamento (como IMPRESSIONS); CLICKS está descontinuado. |
| `in.BudgetSource` | `string` | Não | Origem do orçamento utilizado pelo conjunto. |
| `in.CampaignSpec` | `json.RawMessage` | Não | Objeto JSON para criar uma campanha nova junto com o conjunto em vez de passar CampaignID. |
| `in.LifetimeImps` | `*int64` | Não | Limite total de impressões; aceito apenas em campanhas FIXED_CPM. |
| `in.AdsetSchedule` | `[]json.RawMessage` | Não | Lista JSON com dias e horários permitidos para veiculação dos anúncios. |
| `in.RelativeValue` | `*float64` | Não | Valor relativo usado em ajustes de lance ou entrega. |
| `in.DailySpendCap` | `*int64` | Não | Teto diário de gasto na menor unidade da moeda; exige orçamento diário na campanha. |
| `in.DsaBeneficiary` | `string` | Não | Nome de quem se beneficia dos anúncios voltados à União Europeia e territórios associados. |
| `in.LifetimeBudget` | `*int64` | Não | Orçamento total do período na menor unidade da moeda da conta; exige EndTime. |
| `in.PromotedObject` | `json.RawMessage` | Não | Objeto JSON promovido, como Página, pixel com evento, aplicativo ou conjunto de produtos do catálogo. |
| `in.SourceAdsetID` | `string` | Não | Identificador de um conjunto original quando este conjunto é criado como cópia. |
| `in.AttributionSpec` | `[]json.RawMessage` | Não | Lista JSON de janelas de atribuição de conversão. |
| `in.DestinationType` | `string` | Não | Destino principal do clique ou conversão dos anúncios deste conjunto. |
| `in.RfPredictionID` | `string` | Não | Identificador de previsão de Alcance e Frequência reservada. |
| `in.CreativeSequence` | `[]string` | Não | Lista ordenada de IDs de anúncios para exibição sequencial ao mesmo público. |
| `in.ExecutionOptions` | `[]string` | Não | Lista de opções da Meta; enviar validate_only valida o conjunto sem gravá-lo. |
| `in.OptimizationGoal` | `string` | Não | Objetivo de otimização da entrega, conforme o objetivo da campanha. |
| `in.TuneForCategory` | `string` | Não | Ajuste específico para categorias especiais de anúncio. |
| `in.ValueRuleSetID` | `string` | Não | Identificador do conjunto de regras de valor aplicado ao leilão. |
| `in.LifetimeSpendCap` | `*int64` | Não | Teto total de gasto na menor unidade da moeda; exige orçamento total na campanha. |
| `in.BudgetSplitSetID` | `string` | Não | Identificador do grupo de divisão de orçamento. |
| `in.IsDynamicCreative` | `*bool` | Não | Quando verdadeiro, restringe o conjunto a criativos dinâmicos. |
| `in.ValueRulesApplied` | `*bool` | Não | Indica se as regras de valor configuradas estão ativas neste conjunto. |
| `in.CampaignAttribution` | `string` | Não | Enumeração de atribuição da campanha aceita pela Meta. |
| `in.BudgetScheduleSpecs` | `[]json.RawMessage` | Não | Lista JSON de reforços temporários de orçamento para períodos de alta demanda. |
| `in.AutomaticManualState` | `string` | Não | Modo automático ou manual de gerenciamento do conjunto. |
| `in.DailyMinSpendTarget` | `*int64` | Não | Meta mínima diária de gasto na menor unidade da moeda; exige orçamento diário na campanha. |
| `in.IsDcFollowOptimized` | `*bool` | Não | Indica se a otimização de seguimento está ativa no conjunto. |
| `in.OptimizationSubEvent` | `string` | Não | Sub-evento específico usado para refinar a otimização. |
| `in.FrequencyControlSpecs` | `[]json.RawMessage` | Não | Lista JSON de limites de frequência por pessoa; aceita apenas nos objetivos REACH e THRUPLAY. |
| `in.ContextualBundlingSpec` | `json.RawMessage` | Não | Objeto JSON de agrupamento contextual com status OPT_IN ou OPT_OUT. |
| `in.LifetimeMinSpendTarget` | `*int64` | Não | Meta mínima total de gasto na menor unidade da moeda; exige orçamento total na campanha. |
| `in.IsSacCfcaTermsCertified` | `*bool` | Não | Confirmação de termos CFCA para categorias especiais de anúncios. |
| `in.MaxBudgetSpendPercentage` | `*int64` | Não | Percentual máximo permitido de gasto do orçamento. |
| `in.MinBudgetSpendPercentage` | `*int64` | Não | Percentual mínimo previsto de gasto do orçamento. |
| `in.RegionalRegulatedCategories` | `[]string` | Não | Lista de categorias sujeitas a regulação regional aplicáveis ao conjunto. |
| `in.MultiOptimizationGoalWeight` | `string` | Não | Peso atribuído quando há mais de um objetivo de otimização. |
| `in.RegionalRegulationIdentities` | `json.RawMessage` | Não | Objeto JSON com identidades verificadas de pagador e beneficiário para categorias reguladas. |
| `in.TimeBasedAdRotationIDBlocks` | `[]json.RawMessage` | Não | Lista JSON de blocos de IDs de anúncios para rotação por horário. |
| `in.TimeBasedAdRotationIntervals` | `[]int64` | Não | Timestamps Unix de início de cada janela de rotação por horário. |
| `in.ExistingCustomerBudgetPercentage` | `*int64` | Não | Percentual do orçamento reservado para clientes que já compraram. |
| `in.MultiEventConversionAttributionWindowSeconds` | `*int64` | Não | Janela em segundos para atribuição de múltiplos eventos de conversão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult preenchido com o ID do conjunto de anúncios criado, resposta HTTP do Composio e erro de execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
orcamentoDiario := int64(5000)
res, _, err := client.CreateAdSet(ctx, facebook.CreateAdSetParams{
	AdAccountID:      "act_450000000000001",
	CampaignID:       "23850000000000001",
	Name:             "Publico Local Sao Paulo",
	Status:           "PAUSED",
	DailyBudget:      &orcamentoDiario,
	BillingEvent:     "IMPRESSIONS",
	OptimizationGoal: "LINK_CLICKS",
	Targeting:        json.RawMessage(`{"geo_locations":{"countries":["BR"]}}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateBusiness

Abre uma conta nova no Gerenciador de Negócios da Meta em nome da empresa informada, definindo setor de atuação, fuso horário e Página principal para agrupar ativos comerciais.

**Quando usar:** Na estruturação inicial de uma operação que ainda não possui Gerenciador de Negócios para organizar Páginas, catálogos e contas de anúncios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateBusiness(ctx context.Context, in CreateBusinessParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome obrigatório da empresa no Gerenciador de Negócios. |
| `in.Email` | `string` | Não | E-mail corporativo da pessoa administradora da conta empresarial. |
| `in.UserID` | `string` | Não | Identificador do usuário criador ou "me" para usar o titular do token conectado. |
| `in.Vertical` | `string` | Sim | Ramo de atividade obrigatório da empresa conforme tabela da Meta. |
| `in.TimezoneID` | `*int64` | Não | Código numérico de fuso horário da Meta (0 a 592). |
| `in.PrimaryPage` | `string` | Não | Identificador da Página principal do Facebook vinculada a este negócio. |
| `in.SalesRepEmail` | `string` | Não | E-mail do representante comercial da Meta, quando houver atendimento dedicado. |
| `in.SurveyNumAssets` | `*int64` | Não | Quantidade estimada de ativos (Páginas, contas de anúncios) da empresa. |
| `in.SurveyNumPeople` | `*int64` | Não | Quantidade estimada de pessoas da equipe que vão operar o negócio. |
| `in.SurveyBusinessType` | `string` | Não | Tipo de negócio informado no questionário inicial de configuração. |
| `in.ChildBusinessExternalID` | `string` | Não | Código externo opcional para identificar uma empresa filha no seu sistema. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve um ToolResult trazendo o ID do novo Gerenciador de Negócios, a resposta do Composio e erro se recusado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateBusiness(ctx, facebook.CreateBusinessParams{
	Name:        "Loja Exemplo Ltda",
	Vertical:    "ECOMMERCE",
	Email:       "contato@example.com",
	PrimaryPage: "100000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateComment

Publica um comentário imediatamente em uma postagem da Página ou responde direto a um comentário de cliente, ficando visível para qualquer visitante que abrir aquela publicação. Não há modo de rascunho nem agendamento.

**Quando usar:** Para responder dúvidas sobre preço, estoque ou entrega direto nos comentários do post, inclusive anexando uma foto ou GIF ilustrativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Sim | Texto obrigatório do comentário que será exibido publicamente. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório da publicação ou do comentário que receberá a resposta. |
| `in.AttachmentID` | `string` | Não | Identificador de uma foto já enviada como não publicada para anexar ao comentário. |
| `in.AttachmentURL` | `string` | Não | Endereço público de uma imagem para anexar ao comentário. |
| `in.AttachmentShareURL` | `string` | Não | Endereço público de um GIF para incluir no comentário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna um ToolResult com o ID do comentário recém-publicado, a resposta HTTP do Composio e erro se houver recusa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateComment(ctx, facebook.CreateCommentParams{
	PageID:   "100000000000001",
	ObjectID: "100000000000001_99010",
	Message:  "Temos esse modelo do P ao GG pronto para envio hoje!",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateMessengerPersona

Cria um perfil de atendente com nome e foto próprios no Messenger da Página para que o cliente veja quem está respondendo dentro da conversa, em vez de aparecer apenas o nome genérico da loja.

**Quando usar:** Quando sua equipe de atendimento humano ou setores distintos (como vendas e pós-venda) querem se apresentar com nome e foto no chat do Messenger.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMessengerPersona(ctx context.Context, in CreateMessengerPersonaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome de exibição do atendente no chat, com no máximo 50 caracteres. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada (não aceita "me"). |
| `in.ProfilePictureURL` | `string` | Sim | URL pública obrigatória da foto de perfil exibida para o cliente no Messenger. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece ToolResult contendo o ID da persona pronta para usar no chat, a resposta do Composio e erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateMessengerPersona(ctx, facebook.CreateMessengerPersonaParams{
	PageID:            "100000000000001",
	Name:              "Camila - Atendimento",
	ProfilePictureURL: "https://cdn.example.com/equipe/camila.jpg",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateMultiPhotoPost

Publica na hora uma única postagem contendo várias fotos juntas no feed da Página, ficando visível imediatamente para seguidores e visitantes. Esta operação não oferece rascunho nem agendamento.

**Quando usar:** Para divulgar um lançamento, vitrine ou bastidores com várias imagens em um mesmo post sem precisar subir cada foto separadamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMultiPhotoPost(ctx context.Context, in CreateMultiPhotoPostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Não | Texto opcional exibido acima do conjunto de fotos na publicação. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página que fará a postagem. |
| `in.PhotoURLs` | `[]string` | Sim | Lista obrigatória com uma ou mais URLs HTTPS públicas de imagens acessíveis pela Meta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo o ID da postagem de galeria criada na Página, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateMultiPhotoPost(ctx, facebook.CreateMultiPhotoPostParams{
	PageID:  "100000000000001",
	Message: "Chegaram as novas cores da semana na loja!",
	PhotoURLs: []string{
		"https://cdn.example.com/produtos/bolsa-azul.jpg",
		"https://cdn.example.com/produtos/bolsa-verde.jpg",
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreatePageCanvas

Monta uma Experiência Instantânea em tela cheia na Página combinando blocos visuais já criados. Por padrão ela nasce salva como rascunho, sem aparecer para clientes até você publicar ou usar em um anúncio.

**Quando usar:** Quando você quer montar uma vitrine rápida que abre em tela cheia no celular ao tocar em um anúncio ou publicação da Página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePageCanvas(ctx context.Context, in CreatePageCanvasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Não | Rótulo interno no editor; quando omitido, a Meta usa Untitled Canvas. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada (não aceita perfil pessoal). |
| `in.IsHidden` | `*bool` | Não | Define se a Experiência Instantânea fica oculta na listagem. |
| `in.IsPublished` | `*bool` | Não | Define se a experiência é publicada (true) ou mantida como rascunho (false, padrão). |
| `in.BackgroundColor` | `string` | Não | Cor de fundo hexadecimal da tela; o padrão da Meta é FFFFFFFF. |
| `in.BodyElementIDs` | `[]string` | Não | Lista ordenada dos identificadores de elementos que compõem o corpo da experiência. |
| `in.SourceTemplateID` | `string` | Não | Identificador de um modelo base da Meta usado para gerar a experiência. |
| `in.EnableSwipeToOpen` | `*bool` | Não | Quando verdadeiro, permite abrir a experiência deslizando a tela; padrão false. |
| `in.HeroAssetFacebookPostID` | `string` | Não | Identificador de um post do Facebook usado como mídia de destaque no topo. |
| `in.HeroAssetInstagramMediaID` | `string` | Não | Identificador de uma mídia do Instagram usada como destaque no topo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega ToolResult com o ID da Experiência Instantânea salva, a resposta do Composio e erro em caso de recusa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
publicado := false
res, _, err := client.CreatePageCanvas(ctx, facebook.CreatePageCanvasParams{
	PageID:          "100000000000001",
	Name:            "Vitrine Dia das Maes",
	BackgroundColor: "FFFFFF",
	IsPublished:     &publicado,
	BodyElementIDs:  []string{"770000000000101", "770000000000102"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePageCanvasElement

Cria um bloco individual, como texto, foto, vídeo, botão, carrossel, vitrine de catálogo ou formulário de cadastro, guardado na Página para ser encaixado dentro de uma Experiência Instantânea. Não aparece no feed sozinho.

**Quando usar:** Antes de chamar CreatePageCanvas, para construir cada pedaço visual que fará parte da Experiência Instantânea da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePageCanvasElement(ctx context.Context, in CreatePageCanvasElementParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página dona do elemento. |
| `in.CanvasText` | `json.RawMessage` | Não | Objeto JSON de bloco de texto formatado com rich_text obrigatório. |
| `in.CanvasPhoto` | `json.RawMessage` | Não | Objeto JSON de foto com photo_id ou photo_url, ação de clique e estilo de ajuste. |
| `in.CanvasVideo` | `json.RawMessage` | Não | Objeto JSON de vídeo com video_id ou video_url, estilo de enquadramento e espaçamento. |
| `in.CanvasButton` | `json.RawMessage` | Não | Objeto JSON de botão clicável contendo rich_text obrigatório. |
| `in.CanvasFooter` | `json.RawMessage` | Não | Objeto JSON de rodapé com a lista obrigatória de child_elements (em geral botões). |
| `in.CanvasHeader` | `json.RawMessage` | Não | Objeto JSON de cabeçalho com nome opcional, child_elements (em geral fotos) e cor de fundo. |
| `in.CanvasCarousel` | `json.RawMessage` | Não | Objeto JSON de carrossel com a lista obrigatória de child_elements. |
| `in.CanvasLeadForm` | `json.RawMessage` | Não | Objeto JSON que embute um formulário de cadastro publicado via leadgen_data_id. |
| `in.CanvasProductSet` | `json.RawMessage` | Não | Objeto JSON de vitrine dinâmica ligada a product_set_id do catálogo. |
| `in.CanvasProductList` | `json.RawMessage` | Não | Objeto JSON de lista manual de produtos com product_id_list, título e descrição. |
| `in.CanvasExistingPost` | `json.RawMessage` | Não | Objeto JSON referenciando um post já existente do Facebook ou do Instagram. |
| `in.CanvasStoreLocator` | `json.RawMessage` | Não | Objeto JSON de localizador de lojas com nome, fonte e cor do cabeçalho. |
| `in.CanvasTemplateVideo` | `json.RawMessage` | Não | Objeto JSON de vídeo gerado por modelo de catálogo com product_set_id e template_video_spec. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult contendo o ID do bloco visual registrado, a resposta HTTP do Composio e erro se os dados falharem.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreatePageCanvasElement(ctx, facebook.CreatePageCanvasElementParams{
	PageID:     "100000000000001",
	CanvasText: json.RawMessage(`{"rich_text":{"text":"Descontos exclusivos nesta semana"}}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreatePageImageCopyright

Registra os direitos autorais de uma fotografia da Página no Rights Manager da Meta, definindo os países protegidos e o link de licenciamento sem publicar a imagem de referência no feed.

**Quando usar:** Para proteger fotos autorais de produtos ou campanhas da marca contra uso indevido por terceiros no Facebook e no Instagram.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePageImageCopyright(ctx context.Context, in CreatePageImageCopyrightParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Title` | `string` | Não | Título descritivo da imagem protegida. |
| `in.Artist` | `string` | Não | Nome do fotógrafo ou artista responsável pela imagem. |
| `in.Creator` | `string` | Não | Nome do criador ou agência que produziu a peça. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.Filename` | `string` | Sim | Nome obrigatório do arquivo da imagem registrada. |
| `in.CustomID` | `string` | Não | Código interno de controle do titular dos direitos autorais. |
| `in.Description` | `string` | Não | Descrição da imagem protegida para conferência interna. |
| `in.GeoOwnership` | `[]string` | Sim | Lista obrigatória de países ou territórios onde você detém os direitos autorais. |
| `in.ReferencePhoto` | `string` | Sim | Identificador obrigatório de uma foto temporária não publicada já enviada como referência. |
| `in.AttributionLink` | `string` | Não | Link oficial onde terceiros podem consultar ou licenciar o uso da imagem. |
| `in.OriginalContentCreationDate` | `*int64` | Não | Timestamp Unix de criação original da obra. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult com os dados do registro de direito autoral, a resposta HTTP do Composio e erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreatePageImageCopyright(ctx, facebook.CreatePageImageCopyrightParams{
	PageID:          "100000000000001",
	Filename:        "campanha-verao-01.jpg",
	Title:           "Ensaio Verao Loja Exemplo",
	GeoOwnership:    []string{"BR"},
	ReferencePhoto:  "100000000000321",
	AttributionLink: "https://example.com/licenciamento",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePageLeadForm

Cria um formulário de cadastro (lead) vinculado à Página com perguntas personalizadas, política de privacidade e tela de agradecimento, pronto para captar contatos interessados em anúncios de geração de cadastros.

**Quando usar:** Quando você quer captar nome, telefone ou e-mail de interessados direto no Facebook sem tirar o cliente do aplicativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePageLeadForm(ctx context.Context, in CreatePageLeadFormParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome obrigatório que identifica o formulário no painel da Página. |
| `in.Locale` | `string` | Não | Idioma das perguntas pré-definidas da Meta, como PT_BR. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.Questions` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON definindo cada campo solicitado ao interessado. |
| `in.CoverPhoto` | `json.RawMessage` | Não | Objeto JSON de imagem de capa personalizada do cartão introdutório; exige permissão pages_manage_posts. |
| `in.ContextCard` | `json.RawMessage` | Não | Objeto JSON com cartão introdutório opcional explicando a oferta antes das perguntas. |
| `in.IsForCanvas` | `*bool` | Não | Indica se o formulário será usado dentro de uma Experiência Instantânea; padrão false. |
| `in.PrivacyPolicy` | `json.RawMessage` | Não | Objeto JSON com link e texto da política de privacidade do anunciante. |
| `in.ThankYouPage` | `json.RawMessage` | Não | Objeto JSON da tela de conclusão exibida após o envio do formulário. |
| `in.CustomDisclaimer` | `json.RawMessage` | Não | Objeto JSON com aviso personalizado e caixas de consentimento. |
| `in.UploadGatedFile` | `json.RawMessage` | Não | Objeto JSON de arquivo liberado após o preenchimento (use botão VIEW_ON_FACEBOOK na tela final). |
| `in.TrackingParameters` | `json.RawMessage` | Não | Objeto JSON com pares chave-valor extras anexados a cada cadastro recebido. |
| `in.FollowUpActionURL` | `string` | Não | URL final aberta quando o interessado toca no botão de visitar o site. |
| `in.IsOptimizedForQuality` | `*bool` | Não | Otimiza o formulário para maior intenção de compra com etapa extra de revisão; padrão false. |
| `in.ShouldEnforceWorkEmail` | `*bool` | Não | Quando verdadeiro, exige endereço de e-mail corporativo em vez de provedores pessoais. |
| `in.IsPhoneSMSVerifyEnabled` | `*bool` | Não | Exige confirmação do telefone por código SMS antes de concluir o envio. |
| `in.AllowOrganicLeadRetrieval` | `*bool` | Não | Campo descontinuado e ignorado pela Meta; prefira BlockDisplayForNonTargetedViewer. |
| `in.QuestionPageCustomHeadline` | `string` | Não | Título personalizado exibido no topo da etapa de perguntas. |
| `in.IsLeadCaptureAiAgentEnabled` | `*bool` | Não | Ativa o agente de IA de captura de cadastros; padrão false. |
| `in.BlockDisplayForNonTargetedViewer` | `*bool` | Não | Quando verdadeiro, oculta o formulário orgânico para quem não foi alcançado pelo anúncio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz ToolResult com o ID do formulário de cadastro pronto para uso, a resposta do Composio e erro caso recusado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreatePageLeadForm(ctx, facebook.CreatePageLeadFormParams{
	PageID: "100000000000001",
	Name:   "Orcamento Atacado 2027",
	Locale: "PT_BR",
	Questions: []json.RawMessage{
		json.RawMessage(`{"type":"FULL_NAME"}`),
		json.RawMessage(`{"type":"PHONE"}`),
	},
	PrivacyPolicy:     json.RawMessage(`{"url":"https://example.com/privacidade","link_text":"Politica de Privacidade"}`),
	FollowUpActionURL: "https://example.com/obrigado",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreatePageLiveVideo

Prepara ou inicia uma transmissão ao vivo na Página e devolve os dados de envio do vídeo. Dependendo do estado escolhido, a live entra no ar para o público na hora ou fica agendada e oculta até começar.

**Quando usar:** Para abrir uma live de lançamento, plantão de dúvidas ou evento da loja conectado a um programa de transmissão como OBS.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePageLiveVideo(ctx context.Context, in CreatePageLiveVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Title` | `string` | Não | Título da transmissão ao vivo, com até 254 caracteres. |
| `in.Status` | `string` | Não | Estado da transmissão, como LIVE_NOW, SCHEDULED_UNPUBLISHED ou UNPUBLISHED. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página que transmitirá o vídeo. |
| `in.Privacy` | `json.RawMessage` | Não | Objeto JSON de privacidade da Meta controlando quem pode assistir. |
| `in.GameShow` | `json.RawMessage` | Não | Objeto JSON que habilita recursos interativos de programa de perguntas na transmissão. |
| `in.Published` | `*bool` | Não | Campo descontinuado pela Meta; prefira controlar o estado pelo campo Status. |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON de restrição de audiência por localização, idioma, fuso e idade mínima. |
| `in.Projection` | `string` | Não | Tipo de projeção 360 graus; o padrão da Meta é EQUIRECTANGULAR. |
| `in.Description` | `string` | Não | Descrição exibida junto à transmissão ao vivo. |
| `in.ContentTags` | `[]string` | Não | Lista de IDs numéricos de interesses ou tópicos associados à transmissão. |
| `in.EventParams` | `json.RawMessage` | Não | Objeto JSON de evento online ao vivo com start_time (Unix) e URL da capa. |
| `in.IsSpherical` | `*bool` | Não | Sinaliza quando a transmissão ao vivo usa câmera 360 graus. |
| `in.OriginalFov` | `*int64` | Não | Campo de visão original da câmera em graus. |
| `in.CustomLabels` | `[]string` | Não | Etiquetas internas visíveis apenas nos relatórios de métricas. |
| `in.FrontZRotation` | `*float64` | Não | Rotação frontal em graus no eixo Z para câmeras olho de peixe. |
| `in.EncodingSettings` | `string` | Não | Identificador de perfil de codificação para transmissões ao vivo em 360 graus. |
| `in.StereoscopicMode` | `string` | Não | Modo estereoscópico usado em transmissões 3D. |
| `in.CrosspostingActions` | `[]json.RawMessage` | Não | Lista JSON de regras de transmissão simultânea em outras Páginas parceiras. |
| `in.EnableBackupIngest` | `*bool` | Não | Ativa servidor RTMP de reserva; faz StopOnDeleteStream adotar false como padrão. |
| `in.SpatialAudioFormat` | `string` | Não | Formato de áudio espacial; deixe vazio para transmissões mono ou estéreo. |
| `in.FisheyeVideoCropped` | `*bool` | Não | Informa se o vídeo olho de peixe único está recortado. |
| `in.StopOnDeleteStream` | `*bool` | Não | Encerra a transmissão automaticamente ao receber o comando RTMP deleteStream. |
| `in.DonateButtonCharityID` | `string` | Não | Identificador de instituição beneficente para exibir botão de doação na live. |
| `in.ScheduleCustomProfileImage` | `json.RawMessage` | Não | Arquivo JSON de imagem personalizada para a sala de espera e aviso de live agendada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece um ToolResult contendo o ID da live e a URL RTMP da Meta, mais resposta HTTP e erro da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreatePageLiveVideo(ctx, facebook.CreatePageLiveVideoParams{
	PageID:      "100000000000001",
	Title:       "Lancamento da Nova Colecao ao Vivo",
	Description: "Mostrando todas as pecas e tirando duvidas em tempo real.",
	Status:      "UNPUBLISHED",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePageMessageTemplate

Cadastra um modelo de mensagem utilitária no Messenger da Página com cabeçalho, corpo e botões para análise da Meta. Só pode ser disparado aos clientes depois que a Meta aprova o modelo.

**Quando usar:** Para padronizar avisos úteis no Messenger, como confirmação de pedido, atualização de entrega ou lembrete de horário agendado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePageMessageTemplate(ctx context.Context, in CreatePageMessageTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome obrigatório do modelo de mensagem na Página. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.Category` | `string` | Sim | Categoria obrigatória do modelo; a Meta aceita apenas UTILITY nesta rota. |
| `in.Language` | `string` | Sim | Código obrigatório de idioma do modelo, como pt_BR ou en_US. |
| `in.Components` | `[]json.RawMessage` | Sim | Lista obrigatória de componentes JSON formando cabeçalho (HEADER), corpo (BODY) e botões (BUTTONS). |
| `in.ParameterFormat` | `string` | Não | Formato das variáveis no texto: NAMED para nomes explícitos ou POSITIONAL (padrão). |
| `in.LibraryTemplateName` | `string` | Não | Nome do modelo pronto da biblioteca da Meta usado como ponto de partida. |
| `in.LibraryTemplateButtonInputs` | `[]json.RawMessage` | Não | Lista JSON de configurações de botões quando o modelo deriva da biblioteca da Meta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult informando o ID e o status de análise do modelo, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreatePageMessageTemplate(ctx, facebook.CreatePageMessageTemplateParams{
	PageID:   "100000000000001",
	Name:     "atualizacao_entrega_pedido",
	Category: "UTILITY",
	Language: "pt_BR",
	Components: []json.RawMessage{
		json.RawMessage(`{"type":"BODY","text":"Ola {{1}}, seu pedido {{2}} saiu para entrega hoje."}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreatePhotoPost

Envia uma imagem com legenda para a Página do Facebook. Se publicada na hora, fica visível imediatamente no feed para os seguidores; desmarcando a publicação imediata, ela fica guardada como rascunho ou agendada para o horário futuro informado.

**Quando usar:** Para divulgar um produto, promoção ou comunicado visual na Página, tanto de imediato quanto programado no calendário editorial.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePhotoPost(ctx context.Context, in CreatePhotoPostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.URL` | `string` | Não | Endereço público acessível pela Meta de uma imagem pronta para upload. |
| `in.Media` | `json.RawMessage` | Não | Apelido alternativo para o campo Photo no envio de arquivo. |
| `in.Photo` | `json.RawMessage` | Não | Arquivo de imagem local enviado diretamente (como JPG, PNG ou GIF). |
| `in.Message` | `string` | Não | Legenda publicada junto com a imagem. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página onde a foto entrará. |
| `in.Published` | `*bool` | Não | Define se a foto aparece logo no feed (true) ou fica não publicada (false). |
| `in.BackdatedTime` | `*int64` | Não | Timestamp Unix usado para exibir a foto com data retroativa na linha do tempo. |
| `in.ScheduledPublishTime` | `*int64` | Não | Timestamp Unix futuro em UTC para agendar a foto quando Published for false. |
| `in.BackdatedTimeGranularity` | `string` | Não | Precisão da data retroativa exibida: year, month, day, hour ou min. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega um ToolResult trazendo os IDs da foto e do post criados, a resposta HTTP do Composio e erro se houver falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
publicarAgora := true
res, _, err := client.CreatePhotoPost(ctx, facebook.CreatePhotoPostParams{
	PageID:    "100000000000001",
	URL:       "https://cdn.example.com/posts/oferta-semana.jpg",
	Message:   "Oferta especial valida ate domingo em todas as unidades.",
	Published: &publicarAgora,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePost

Cria uma publicação de texto ou link na linha do tempo da Página. Com publicação imediata ativa, seguidores e visitantes veem o post no mesmo instante; caso contrário, ele permanece como rascunho ou agendado para a data programada.

**Quando usar:** Para publicar avisos rápidos, novidades ou links do site na Página, ou deixar postagens programadas para sair em horários estratégicos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePost(ctx context.Context, in CreatePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Link` | `string` | Não | URL opcional anexada ao post para gerar prévia clicável. |
| `in.Message` | `string` | Sim | Texto obrigatório da postagem exibido na linha do tempo da Página. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página que receberá o post. |
| `in.Published` | `*bool` | Não | Define se o post vai ao ar na hora (true) ou fica como rascunho/agendado (false). |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON que restringe quais públicos orgânicos da Página veem a publicação. |
| `in.ScheduledPublishTime` | `*int64` | Não | Timestamp Unix futuro em UTC indicando quando o post agendado será publicado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult com o ID da publicação gravada na Página, a resposta do Composio e erro se a Meta negar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
publicarAgora := true
res, _, err := client.CreatePost(ctx, facebook.CreatePostParams{
	PageID:    "100000000000001",
	Message:   "Confira o guia completo de tamanhos no nosso site!",
	Link:      "https://example.com/guia-tamanhos",
	Published: &publicarAgora,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateVideoPost

Envia um vídeo com título e descrição para a Página do Facebook. Quando publicado de imediato, aparece no feed e na aba de vídeos para todo o público assim que a Meta conclui o processamento; também pode ficar oculto ou agendado para uma data futura.

**Quando usar:** Para publicar demonstrações de produtos, tutoriais ou bastidores em vídeo na Página, imediatamente ou com lançamento programado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateVideoPost(ctx context.Context, in CreateVideoPostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Title` | `string` | Não | Título principal do vídeo exibido na aba de vídeos da Página. |
| `in.Video` | `json.RawMessage` | Não | Arquivo de vídeo local enviado pelo protocolo retomável da Meta. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada (não aceita perfil pessoal). |
| `in.FileURL` | `string` | Não | Endereço público do arquivo de vídeo para a Meta baixar e processar. |
| `in.Published` | `*bool` | Não | Controla se o vídeo fica público assim que processado (true) ou permanece oculto/agendado (false). |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON de segmentação orgânica de quem pode visualizar o vídeo. |
| `in.Description` | `string` | Não | Texto descritivo exibido abaixo do vídeo na Página. |
| `in.ScheduledPublishTime` | `*int64` | Não | Timestamp Unix futuro em UTC (pelo menos 10 minutos à frente) para agendar com Published igual a false. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz um ToolResult com o ID do vídeo recebido pela Meta, a resposta HTTP do Composio e erro se o envio falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
publicarAgora := false
agendamento := time.Now().UTC().Add(2 * time.Hour).Unix()
res, _, err := client.CreateVideoPost(ctx, facebook.CreateVideoPostParams{
	PageID:               "100000000000001",
	Title:                "Como cuidar da sua peca em couro",
	Description:          "Tres passos simples para manter o brilho por anos.",
	FileURL:              "https://cdn.example.com/videos/cuidados-couro.mp4",
	Published:            &publicarAgora,
	ScheduledPublishTime: &agendamento,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteComment

Apaga definitivamente um comentário de uma publicação da Página, retirando o texto da vista de todos os visitantes no mesmo instante. A exclusão não pode ser desfeita depois de confirmada.

**Quando usar:** Para limpar spam, informações incorretas ou comentários que violam as regras da Página em qualquer postagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página proprietária do comentário. |
| `in.CommentID` | `string` | Sim | Identificador obrigatório do comentário que será removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirma a remoção em ToolResult, junto com a resposta do Composio e erro caso o comentário não possa ser apagado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteComment(ctx, facebook.DeleteCommentParams{
	PageID:    "100000000000001",
	CommentID: "100000000000001_99010_44001",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeleteMessengerPersona

Remove da Página um perfil de atendente criado anteriormente no Messenger. Ele deixa imediatamente de poder ser usado em novas mensagens enviadas aos clientes.

**Quando usar:** Quando um atendente sai da equipe ou um setor deixa de atender no Messenger e você precisa retirar aquele perfil de uso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMessengerPersona(ctx context.Context, in DeleteMessengerPersonaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada (não aceita "me"). |
| `in.PersonaID` | `string` | Sim | Identificador obrigatório da persona do Messenger que será excluída. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Reporta o resultado da exclusão em ToolResult, acompanhado da resposta HTTP do Composio e erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteMessengerPersona(ctx, facebook.DeleteMessengerPersonaParams{
	PageID:    "100000000000001",
	PersonaID: "660000000000222",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteMessengerProfileProperties

Exclui configurações salvas no perfil de atendimento da Página, como saudação inicial, botão Começar ou menu fixo. Quem abrir uma conversa nova com a loja deixa de ver esses elementos na hora.

**Quando usar:** Para resetar o menu persistente, a mensagem de boas-vindas ou perguntas frequentes antigas antes de reconfigurar o Messenger.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMessengerProfileProperties(ctx context.Context, in DeleteMessengerProfilePropertiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `[]string` | Sim | Lista obrigatória com os nomes das propriedades a apagar, como greeting, get_started ou persistent_menu. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Informa a limpeza das propriedades em ToolResult, mais a resposta HTTP do Composio e erro caso alguma falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteMessengerProfileProperties(ctx, facebook.DeleteMessengerProfilePropertiesParams{
	PageID: "100000000000001",
	Fields: []string{"greeting", "persistent_menu"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeletePageMessageTemplate

Exclui permanentemente um modelo de mensagem utilitária cadastrado na Página, impedindo imediatamente novos envios baseados naquele modelo no Messenger.

**Quando usar:** Para retirar de circulação modelos antigos, desatualizados ou rejeitados na revisão da Meta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePageMessageTemplate(ctx context.Context, in DeletePageMessageTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome obrigatório do modelo de mensagem que será excluído. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.TemplateID` | `string` | Não | Identificador opcional de uma versão específica do modelo; mesmo informando-o, Name continua obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Registra a exclusão do modelo em ToolResult, além da resposta do Composio e erro se o nome não existir.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeletePageMessageTemplate(ctx, facebook.DeletePageMessageTemplateParams{
	PageID: "100000000000001",
	Name:   "atualizacao_entrega_antiga",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeletePost

Apaga definitivamente uma publicação da Página do Facebook. O post some do feed para todos os seguidores e a remoção não pode ser desfeita.

**Quando usar:** Quando uma oferta venceu, houve erro grave de preço ou a loja precisa retirar uma postagem do ar imediatamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePost(ctx context.Context, in DeletePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.PostID` | `string` | Sim | Identificador obrigatório do post que será apagado; o token precisa ter permissão de exclusão na Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a confirmação em JSON da exclusão e LogID, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeletePost(ctx, facebook.DeletePostParams{
	PageID: "100000000000001",
	PostID: "100000000000001_99001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ExtendMessengerThreadControl

Prolonga por até sete dias o prazo em que o aplicativo atual mantém o comando de uma conversa com cliente na caixa de mensagens da Página.

**Quando usar:** Durante um atendimento longo no Messenger em que o robô ou painel de suporte precisa continuar respondendo sem perder o controle da conversa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExtendMessengerThreadControl(ctx context.Context, in ExtendMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito da Página gerenciada (não aceita "me"). |
| `in.Duration` | `*int64` | Não | Duração opcional em segundos para estender o controle da conversa, com limite de até 7 dias (604800 segundos). |
| `in.Recipient` | `json.RawMessage` | Sim | Objeto JSON obrigatório identificando o cliente pelo PSID no campo id. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o retorno da Meta sobre a extensão de prazo, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
duracao := int64(86400)
res, _, err := client.ExtendMessengerThreadControl(ctx, facebook.ExtendMessengerThreadControlParams{
	PageID:    "100000000000001",
	Duration:  &duracao,
	Recipient: json.RawMessage(`{"id":"2500000000000001"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GenerateAdPreview

Monta uma prévia visual em HTML de como um anúncio vai aparecer no feed ou nos stories antes de ir ao ar. Trata-se apenas de uma simulação de planejamento que não publica campanha nem gasta verba de mídia.

**Quando usar:** Para a dona da loja revisar texto, foto e botão de chamada de um anúncio com a equipe antes de aprovar qualquer veiculação paga.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GenerateAdPreview(ctx context.Context, in GenerateAdPreviewParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Post` | `json.RawMessage` | Não | Especificação JSON opcional de post de Página quando o criativo informa apenas o identificador da Página. |
| `in.Width` | `*int64` | Não | Largura opcional do iframe da prévia em pixels (valor recomendado de 280). |
| `in.Height` | `*int64` | Não | Altura opcional do iframe da prévia em pixels (valor recomendado de 280). |
| `in.Creative` | `json.RawMessage` | Sim | Objeto JSON obrigatório com a especificação do criativo do anúncio na Meta. |
| `in.EndDate` | `string` | Não | Data e hora finais opcionais para criativos de viagem. |
| `in.AdFormat` | `string` | Sim | Formato obrigatório de posicionamento da prévia, como feed do celular ou stories. |
| `in.StartDate` | `string` | Não | Data e hora iniciais opcionais para criativos de viagem. |
| `in.AdAccountID` | `string` | Sim | Identificador obrigatório da conta de anúncios, apenas dígitos ou com prefixo act_. |
| `in.PlacePageID` | `string` | Não | Identificador opcional da Página de local para prévias de anúncios locais dinâmicos. |
| `in.CreativeFeature` | `string` | Não | Recurso opcional de criativo aplicado durante a renderização da prévia. |
| `in.ProductItemIDs` | `[]string` | Não | Lista opcional de identificadores de produtos do catálogo para prévia dinâmica. |
| `in.DynamicAssetLabel` | `string` | Não | Rótulo opcional que seleciona uma variação específica de personalização de ativos. |
| `in.DynamicCreativeSpec` | `json.RawMessage` | Não | Objeto JSON opcional com a especificação de criativo dinâmico. |
| `in.DynamicCustomization` | `json.RawMessage` | Não | Objeto JSON opcional para personalização multilíngue de anúncio dinâmico. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo o código de incorporação da prévia em Data e o LogID, junto da resposta do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
largura := int64(320)
altura := int64(540)
res, _, err := client.GenerateAdPreview(ctx, facebook.GenerateAdPreviewParams{
	AdAccountID: "act_1234567890",
	AdFormat:    "MOBILE_FEED_STANDARD",
	Creative:    json.RawMessage(`{"object_story_spec":{"page_id":"100000000000001","link_data":{"link":"https://example.com/promocao","message":"Semana de ofertas na loja!"}}}`),
	Width:       &largura,
	Height:      &altura,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetAdAccountDeliveryEstimate

Estima quantas pessoas podem ser alcançadas na conta de anúncios para uma combinação de público e objetivo de campanha. É somente uma consulta de planejamento e não gasta verba de mídia.

**Quando usar:** Antes de criar uma campanha paga, para conferir se o público escolhido na cidade ou região é grande o bastante para entregar bem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAdAccountDeliveryEstimate(ctx context.Context, in GetAdAccountDeliveryEstimateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.AdAccountID` | `string` | Sim | Identificador obrigatório da conta de anúncios, numérico ou com prefixo act_. |
| `in.TargetingSpec` | `json.RawMessage` | Sim | Objeto JSON obrigatório descrevendo localização, faixa etária e interesses do público. |
| `in.PromotedObject` | `json.RawMessage` | Não | Objeto JSON opcional indicando o item promovido no formato de criação de conjunto de anúncios. |
| `in.OptimizationGoal` | `string` | Sim | Objetivo obrigatório de otimização usado na simulação, como alcance ou cliques no link. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as faixas estimadas de alcance diário e mensal no JSON retornado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetAdAccountDeliveryEstimate(ctx, facebook.GetAdAccountDeliveryEstimateParams{
	AdAccountID:      "act_1234567890",
	OptimizationGoal: "REACH",
	TargetingSpec:    json.RawMessage(`{"geo_locations":{"countries":["BR"]},"age_min":21,"age_max":55}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetAdInsights

Consulta o relatório de desempenho de uma conta de anúncios, campanha, conjunto ou anúncio específico, trazendo métricas como alcance, cliques e valor investido. Apenas lê resultados já registrados e não gasta verba de mídia.

**Quando usar:** No acompanhamento diário ou fechamento mensal para ver quais campanhas trouxeram mais cliques e vendas na loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAdInsights(ctx context.Context, in GetAdInsightsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional para avançar à próxima página do relatório. |
| `in.Limit` | `*int64` | Não | Quantidade máxima opcional de linhas de métricas retornadas por página. |
| `in.Before` | `string` | Não | Cursor opcional para voltar à página anterior do relatório. |
| `in.Fields` | `string` | Não | Lista opcional de métricas e colunas separadas por vírgula, como impressões, cliques e gasto. |
| `in.DatePreset` | `string` | Não | Janela de datas predefinida opcional para o relatório, como últimos 7 ou 30 dias. |
| `in.AdvertisingObjectID` | `string` | Sim | Identificador obrigatório da conta de anúncios, campanha, conjunto ou anúncio consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as linhas do relatório de anúncios e cursores de paginação em Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.GetAdInsights(ctx, facebook.GetAdInsightsParams{
	AdvertisingObjectID: "act_1234567890",
	Fields:              "impressions,clicks,spend,reach",
	DatePreset:          "last_7d",
	Limit:               &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetAdSetDeliveryEstimate

Busca a previsão de entrega de um conjunto de anúncios já cadastrado, permitindo inclusive testar mudanças hipotéticas de público ou objetivo sem alterar nada na campanha nem gastar verba de mídia.

**Quando usar:** Para avaliar o impacto de ampliar a faixa etária ou trocar o objetivo de um conjunto antes de editar a campanha de verdade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAdSetDeliveryEstimate(ctx context.Context, in GetAdSetDeliveryEstimateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista opcional separada por vírgula dos campos de estimativa desejados no retorno. |
| `in.AdSetID` | `string` | Sim | Identificador numérico obrigatório do conjunto de anúncios (não aceita identificador de conta act_). |
| `in.TargetingSpec` | `json.RawMessage` | Não | Objeto JSON opcional para simular uma segmentação diferente sem modificar o conjunto salvo. |
| `in.PromotedObject` | `json.RawMessage` | Não | Objeto JSON opcional para testar outro objeto promovido na simulação. |
| `in.OptimizationGoal` | `string` | Não | Objetivo de otimização opcional usado apenas para simular outro cenário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo os números de estimativa de entrega do conjunto, acompanhado da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetAdSetDeliveryEstimate(ctx, facebook.GetAdSetDeliveryEstimateParams{
	AdSetID: "23850000000001",
	Fields:  "estimate_mau_lower_bound,estimate_mau_upper_bound,estimate_ready",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetComment

Recupera o texto, o autor, a data e os metadados de um comentário específico feito em uma publicação da Página.

**Quando usar:** Ao abrir um alerta de moderação ou conferir exatamente o que um cliente perguntou antes de redigir a resposta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista opcional de campos separados por vírgula que devem vir na resposta. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona do comentário. |
| `in.CommentID` | `string` | Sim | Identificador obrigatório do comentário que será consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os campos do comentário solicitado em formato JSON, resposta do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetComment(ctx, facebook.GetCommentParams{
	PageID:    "100000000000001",
	CommentID: "100000000000001_99001_5501",
	Fields:    "id,message,from,created_time",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetComments

Lista os comentários recebidos em um post da Página ou as respostas vinculadas a um comentário, com suporte a ordenação e paginação.

**Quando usar:** Para acompanhar dúvidas, elogios e pedidos deixados pelos seguidores em uma promoção recém-publicada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetComments(ctx context.Context, in GetCommentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional de paginação para carregar os próximos comentários. |
| `in.Limit` | `*int64` | Não | Número máximo opcional de comentários por página (até 100). |
| `in.Order` | `string` | Não | Ordenação opcional: mais antigos primeiro (chronological) ou mais recentes primeiro (reverse_chronological). |
| `in.Before` | `string` | Não | Cursor opcional de paginação para retornar à página anterior. |
| `in.Fields` | `string` | Não | Lista opcional de campos separados por vírgula devolvidos para cada comentário. |
| `in.Filter` | `string` | Não | Filtro opcional: stream retorna comentários e respostas em lista única; toplevel retorna apenas comentários principais. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página proprietária do post ou comentário. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório da publicação ou do comentário pai. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a coleção de comentários e dados de paginação, junto à resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.GetComments(ctx, facebook.GetCommentsParams{
	PageID:   "100000000000001",
	ObjectID: "100000000000001_99001",
	Order:    "reverse_chronological",
	Filter:   "toplevel",
	Limit:    &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetConversationMessages

Carrega o histórico de mensagens trocadas entre a Página e um cliente dentro de uma conversa do Messenger.

**Quando usar:** Para exibir o diálogo completo no painel de atendimento da loja e entender o contexto antes de responder ao comprador.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetConversationMessages(ctx context.Context, in GetConversationMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional para buscar o bloco seguinte de mensagens. |
| `in.Limit` | `*int64` | Não | Quantidade máxima opcional de mensagens por página (limite de 25). |
| `in.Before` | `string` | Não | Cursor opcional para voltar ao bloco anterior de mensagens. |
| `in.Fields` | `string` | Não | Campos opcionais separados por vírgula a trazer de cada mensagem. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página dona da conversa. |
| `in.ConversationID` | `string` | Sim | Identificador obrigatório da conversa no formato t_ seguido de números. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo a lista paginada de mensagens da conversa em Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(15)
res, _, err := client.GetConversationMessages(ctx, facebook.GetConversationMessagesParams{
	PageID:         "100000000000001",
	ConversationID: "t_3638640842939952",
	Fields:         "id,message,from,created_time",
	Limit:          &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCurrentUser

Lê os dados básicos do perfil pessoal do Facebook conectado na integração, como nome e identificador.

**Quando usar:** Na tela de configurações da integração para confirmar qual conta pessoal autorizou o acesso às Páginas da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCurrentUser(ctx context.Context, in GetCurrentUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos opcionais separados por vírgula do perfil conectado; campos sem permissão podem vir ausentes ou nulos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o JSON do perfil conectado, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetCurrentUser(ctx, facebook.GetCurrentUserParams{
	Fields: "id,name",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetGraphObject

Consulta diretamente um único objeto no Facebook usando o identificador dele e os campos desejados.

**Quando usar:** Quando você já tem o identificador de um post, foto, álbum ou Página e precisa ler propriedades específicas fora dos atalhos prontos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetGraphObject(ctx context.Context, in GetGraphObjectParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista opcional de campos separados por vírgula suportados pelo tipo de objeto consultado. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório do objeto no Facebook, ou "me" para o usuário conectado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o objeto JSON devolvido pela Graph API, mais a resposta do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetGraphObject(ctx, facebook.GetGraphObjectParams{
	ObjectID: "100000000000001",
	Fields:   "id,name,category",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetGraphObjects

Busca vários objetos do Facebook de uma só vez a partir de uma lista de identificadores, reduzindo a quantidade de chamadas separadas.

**Quando usar:** Ao montar um painel que precisa carregar nome ou status de diversas postagens, fotos ou Páginas em uma única requisição.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetGraphObjects(ctx context.Context, in GetGraphObjectsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista opcional de campos separados por vírgula solicitados para todos os objetos pedidos. |
| `in.ObjectIDs` | `[]string` | Sim | Lista obrigatória de identificadores distintos do Facebook a ler; aceita "me" para o usuário conectado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o mapa JSON com cada objeto encontrado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetGraphObjects(ctx, facebook.GetGraphObjectsParams{
	ObjectIDs: []string{"100000000000001", "100000000000002"},
	Fields:    "id,name",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessageDetails

Obtém o conteúdo completo de uma mensagem isolada do Messenger, incluindo texto, remetente, horário e anexos enviados pelo cliente.

**Quando usar:** Depois de receber uma notificação com o identificador de uma mensagem nova para baixar o texto ou a foto do comprovante enviado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessageDetails(ctx context.Context, in GetMessageDetailsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista opcional de campos separados por vírgula a retornar sobre a mensagem. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da conversa. |
| `in.MessageID` | `string` | Sim | Identificador obrigatório da mensagem cujos detalhes serão lidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os detalhes da mensagem em JSON, resposta do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetMessageDetails(ctx, facebook.GetMessageDetailsParams{
	PageID:    "100000000000001",
	MessageID: "m_abc1234567890",
	Fields:    "id,message,from,to,created_time,attachments",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessengerCallPermissions

Verifica se a Página está liberada para iniciar ligações de voz ou vídeo no bate-papo com um cliente específico.

**Quando usar:** Antes de exibir o botão de ligação no sistema de atendimento para um comprador que pediu suporte por chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessengerCallPermissions(ctx context.Context, in GetMessengerCallPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Psid` | `string` | Sim | Identificador obrigatório do cliente no escopo da Página (PSID). |
| `in.After` | `string` | Não | Cursor opcional para avançar na paginação, quando retornado pela Meta. |
| `in.Limit` | `*int64` | Não | Quantidade opcional de itens por página. |
| `in.Before` | `string` | Não | Cursor opcional para retroceder na paginação. |
| `in.Fields` | `string` | Não | Campos ou expansões opcionais separados por vírgula. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult informando o estado de autorização de chamada para aquele cliente, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetMessengerCallPermissions(ctx, facebook.GetMessengerCallPermissionsParams{
	PageID: "100000000000001",
	Psid:   "2500000000000001",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessengerCallSettings

Lê as configurações de ligações de voz e vídeo ativadas na caixa de mensagens da Página, incluindo horários de atendimento e roteamento.

**Quando usar:** Para auditar se as ligações pelo Messenger estão ligadas apenas no horário comercial da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessengerCallSettings(ctx context.Context, in GetMessengerCallSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional da próxima página devolvido pela Graph API. |
| `in.Limit` | `*int64` | Não | Tamanho opcional de página da consulta. |
| `in.Before` | `string` | Não | Cursor opcional da página anterior devolvido pela Graph API. |
| `in.Fields` | `string` | Não | Campos opcionais separados por vírgula, como habilitação de áudio, vídeo, ícone, horários e roteamento. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os parâmetros de chamada configurados na Página, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetMessengerCallSettings(ctx, facebook.GetMessengerCallSettingsParams{
	PageID: "100000000000001",
	Fields: "audio_enabled,video_enabled,icon_enabled,call_hours",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessengerPersona

Consulta o nome e a foto de perfil de um atendente cadastrado para assinar respostas na caixa de mensagens da Página.

**Quando usar:** Para confirmar se a atendente virtual ou o perfil da equipe de vendas aparece com o nome e a foto corretos antes de enviar mensagens.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessengerPersona(ctx context.Context, in GetMessengerPersonaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos opcionais separados por vírgula da persona, como nome e URL da foto. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada (não aceita "me"). |
| `in.PersonaID` | `string` | Sim | Identificador obrigatório da persona pertencente à Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo nome, imagem e metadados da persona em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetMessengerPersona(ctx, facebook.GetMessengerPersonaParams{
	PageID:    "100000000000001",
	PersonaID: "440000000000001",
	Fields:    "id,name,profile_picture_url",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessengerProfile

Recupera as configurações visíveis de boas-vindas do Messenger da Página, como texto de saudação, botão inicial, menu fixo e perguntas frequentes.

**Quando usar:** Antes de atualizar o menu do Messenger ou revisar a mensagem que o cliente vê ao abrir o chat da loja pela primeira vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessengerProfile(ctx context.Context, in GetMessengerProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Sim | Lista obrigatória separada por vírgula das propriedades do perfil do Messenger a consultar, como saudação e menu fixo. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as propriedades solicitadas do perfil do Messenger, junto da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetMessengerProfile(ctx, facebook.GetMessengerProfileParams{
	PageID: "100000000000001",
	Fields: "greeting,get_started,persistent_menu",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetMessengerThreadOwner

Mostra qual aplicativo integrado à Página está no comando da conversa de um cliente específico na caixa de mensagens neste momento.

**Quando usar:** Quando a loja usa mais de uma ferramenta de atendimento e precisa saber se a conversa está com o robô ou com a caixa de entrada humana.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessengerThreadOwner(ctx context.Context, in GetMessengerThreadOwnerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional para a próxima página, se devolvido. |
| `in.Limit` | `*int64` | Não | Tamanho opcional de página da consulta. |
| `in.Before` | `string` | Não | Cursor opcional para a página anterior, se devolvido. |
| `in.Fields` | `string` | Não | Campos ou expansões opcionais separados por vírgula. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |
| `in.Recipient` | `string` | Sim | Identificador numérico em texto (PSID) obrigatório do cliente dono da conversa nessa Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult indicando o aplicativo dono atual da conversa em Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetMessengerThreadOwner(ctx, facebook.GetMessengerThreadOwnerParams{
	PageID:    "100000000000001",
	Recipient: "2500000000000001",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageChatPlugin

Lê as configurações do widget de chat do Messenger vinculado à Página para uso no site da loja.

**Quando usar:** Para conferir cor do tema, saudação e domínios autorizados do balão de chat instalado na loja virtual.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageChatPlugin(ctx context.Context, in GetPageChatPluginParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional da próxima página, se houver. |
| `in.Limit` | `*int64` | Não | Tamanho opcional de página para o retorno. |
| `in.Before` | `string` | Não | Cursor opcional da página anterior, se houver. |
| `in.Fields` | `string` | Não | Seleção opcional de campos da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as propriedades do plugin de chat em JSON, resposta do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPageChatPlugin(ctx, facebook.GetPageChatPluginParams{
	PageID: "100000000000001",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageConfiguration

Consulta a lista de configurações gerais aplicadas à Página do Facebook, mostrando o estado atual de cada opção.

**Quando usar:** Em auditorias da Página para checar se mensagens, marcações e recursos administrativos estão configurados conforme o esperado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageConfiguration(ctx context.Context, in GetPageConfigurationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional para seguir à próxima página de ajustes. |
| `in.Limit` | `*int64` | Não | Quantidade máxima opcional de configurações por página. |
| `in.Before` | `string` | Não | Cursor opcional para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos opcionais separados por vírgula, como nome da configuração e valor atual. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os pares de configuração e valor devolvidos pela Meta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPageConfiguration(ctx, facebook.GetPageConfigurationParams{
	PageID: "100000000000001",
	Fields: "setting,value",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageConversations

Lista as conversas abertas na caixa de entrada da Página no Messenger, permitindo navegar por páginas de resultados.

**Quando usar:** Para montar a fila de atendimentos da loja e localizar rapidamente clientes que mandaram mensagem recentemente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageConversations(ctx context.Context, in GetPageConversationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional para carregar a próxima página de conversas. |
| `in.Limit` | `*int64` | Não | Número máximo opcional de conversas retornadas por chamada (até 25). |
| `in.Before` | `string` | Não | Cursor opcional para voltar à página anterior de conversas. |
| `in.Fields` | `string` | Não | Campos opcionais separados por vírgula devolvidos em cada conversa. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista paginada de conversas e cursores em Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.GetPageConversations(ctx, facebook.GetPageConversationsParams{
	PageID: "100000000000001",
	Fields: "id,updated_time,snippet,participants",
	Limit:  &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageCustomUserSettings

Consulta configurações personalizadas do Messenger definidas especificamente para um cliente da Página, como um menu adaptado ao perfil dele.

**Quando usar:** Para verificar se um cliente VIP ou cadastrado já possui atalhos exclusivos configurados no chat da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageCustomUserSettings(ctx context.Context, in GetPageCustomUserSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Psid` | `string` | Sim | Identificador numérico em texto (PSID) obrigatório do cliente nessa Página. |
| `in.After` | `string` | Não | Cursor opcional para avançar na lista, quando presente. |
| `in.Limit` | `*int64` | Não | Quantidade opcional de registros por página. |
| `in.Before` | `string` | Não | Cursor opcional para retornar na lista, quando presente. |
| `in.Fields` | `string` | Não | Campos ou expansões opcionais separados por vírgula. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo as configurações individuais ativas para aquele cliente, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPageCustomUserSettings(ctx, facebook.GetPageCustomUserSettingsParams{
	PageID: "100000000000001",
	Psid:   "2500000000000001",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageDetails

Lê os dados cadastrais da Página do Facebook, como nome, categoria, contagem de seguidores e descrição. A resposta pode conter um token de acesso da Página, portanto trate o retorno como dado sensível e nunca grave o conteúdo bruto em log.

**Quando usar:** Para exibir o cabeçalho da loja no painel administrativo ou confirmar informações públicas da Página antes de publicar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageDetails(ctx context.Context, in GetPageDetailsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista opcional de campos separados por vírgula a retornar sobre a Página. |
| `in.PageID` | `string` | Sim | Identificador numérico único obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os campos da Página em Data (dado sensível que não deve ser logado) e LogID, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPageDetails(ctx, facebook.GetPageDetailsParams{
	PageID: "100000000000001",
	Fields: "id,name,category,fan_count,link",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPageInsights

Extrai séries históricas de métricas de desempenho da Página do Facebook, como novos seguidores, visualizações e engajamento no período escolhido.

**Quando usar:** Para acompanhar o crescimento semanal ou mensal da Página e comparar semanas com e sem promoções na loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageInsights(ctx context.Context, in GetPageInsightsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Since` | `string` | Não | Início opcional do intervalo consultado em timestamp Unix ou data ISO 8601. |
| `in.Until` | `string` | Não | Fim opcional do intervalo consultado em timestamp Unix ou data ISO 8601. |
| `in.Period` | `string` | Não | Granularidade opcional da agregação: day, week, days_28, month ou lifetime (evite combinar lifetime com intervalos fechados de datas). |
| `in.Metrics` | `string` | Não | Lista opcional de métricas da Página separadas por vírgula. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página; nomes de página, URLs e perfis pessoais são rejeitados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as séries de métricas da Página no intervalo pedido, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPageInsights(ctx, facebook.GetPageInsightsParams{
	PageID:  "100000000000001",
	Metrics: "page_follows,page_post_engagements",
	Period:  "day",
	Since:   "2026-12-01",
	Until:   "2026-12-31",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageMessagingFeatureReview

Consulta quais recursos especiais de mensagens da Página já foram aprovados, rejeitados ou ainda aguardam análise pela Meta.

**Quando usar:** Antes de ativar recursos avançados do Messenger na loja, para conferir se a Página já recebeu aprovação da Meta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageMessagingFeatureReview(ctx context.Context, in GetPageMessagingFeatureReviewParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opcional para a página seguinte de recursos revisados. |
| `in.Limit` | `*int64` | Não | Quantidade máxima opcional de itens por página; omita para usar o padrão da Meta. |
| `in.Before` | `string` | Não | Cursor opcional para a página anterior. |
| `in.Fields` | `string` | Não | Campos opcionais separados por vírgula, como nome do recurso e situação da aprovação. |
| `in.PageID` | `string` | Sim | Identificador numérico explícito obrigatório da Página gerenciada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista de recursos avaliados e seus respectivos status, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPageMessagingFeatureReview(ctx, facebook.GetPageMessagingFeatureReviewParams{
	PageID: "100000000000001",
	Fields: "feature,status",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageMessagingOptimizationEligibility

Verifica se a Página está apta a rodar otimizações de anúncios focados em iniciar conversas por mensagem, sem alterar nenhuma configuração ativa.

**Quando usar:** Antes de criar uma campanha de mensagens para a loja, para confirmar se a Meta já liberou esse recurso na Página escolhida.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageMessagingOptimizationEligibility(ctx context.Context, in GetPageMessagingOptimizationEligibilityParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opaco para avançar para a próxima página de resultados. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de registros retornados por página; quando omitido, vale o padrão da Meta. |
| `in.Before` | `string` | Não | Cursor opaco para voltar à página anterior de resultados. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de elegibilidade ou expansões da Graph API desejados, como ctm. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada, obtido pela listagem de Páginas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com os dados de elegibilidade em JSON, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.GetPageMessagingOptimizationEligibility(ctx, facebook.GetPageMessagingOptimizationEligibilityParams{
	PageID: "100000000000001",
	Fields: "ctm",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPagePhotos

Busca as fotos já enviadas pela Página ou as imagens em que ela foi marcada, devolvendo metadados e cursores de paginação.

**Quando usar:** Ao montar uma galeria interna no painel ou conferir quais fotos da loja já estão publicadas na Página antes de subir novas imagens.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPagePhotos(ctx context.Context, in GetPagePhotosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Type` | `string` | Não | Filtro do tipo de foto: "uploaded" para imagens enviadas pela Página ou "tagged" para marcações. |
| `in.Limit` | `*int64` | Não | Quantidade de fotos retornadas nesta chamada (máximo de 100); use os cursores da resposta para percorrer bibliotecas maiores. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de foto válidos que a Graph API deve devolver. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult trazendo a lista de fotos e os cursores em Data, junto da resposta do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.GetPagePhotos(ctx, facebook.GetPagePhotosParams{
	PageID: "100000000000001",
	Type:   "uploaded",
	Fields: "id,name,created_time,images",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPagePosts

Recupera a linha do tempo de publicações da Página dentro do intervalo de datas escolhido, permitindo acompanhar o que já está no ar.

**Quando usar:** Para exibir o histórico recente de posts da loja em um calendário editorial ou localizar o identificador de uma publicação específica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPagePosts(ctx context.Context, in GetPagePostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de publicações retornadas por requisição (até 100). |
| `in.Since` | `string` | Não | Filtra publicações atualizadas a partir desta data ou timestamp. |
| `in.Until` | `string` | Não | Filtra publicações atualizadas até esta data ou timestamp. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos desejados para cada publicação. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |
| `in.RemovedDeprecatedFields` | `[]string` | Não | Lista interna usada para registrar campos obsoletos removidos automaticamente antes da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega ToolResult com as publicações coletadas em JSON, a resposta bruta do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(15)
res, _, err := client.GetPagePosts(ctx, facebook.GetPagePostsParams{
	PageID: "100000000000001",
	Since:  "2027-01-01T00:00:00Z",
	Fields: "id,message,created_time,permalink_url",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPageProfilePicture

Consulta o endereço e as dimensões da foto de perfil atual da Página em JSON, sem modificar a imagem exibida aos visitantes.

**Quando usar:** Para mostrar o avatar atualizado da Página no topo do seu painel administrativo ou validar se a troca de marca já refletiu no Facebook.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageProfilePicture(ctx context.Context, in GetPageProfilePictureParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Type` | `string` | Não | Predefinição de tamanho da foto de perfil aceita pela Meta, como "small", "normal" ou "large". |
| `in.Width` | `*int64` | Não | Largura desejada em pixels para a imagem de perfil retornada. |
| `in.Height` | `*int64` | Não | Altura desejada em pixels para a imagem de perfil retornada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.Redirect` | `*bool` | Não | Deve permanecer false para receber metadados em JSON em vez de redirecionamento direto para os bytes da imagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz ToolResult com a URL e as medidas da foto de perfil, acompanhado da resposta HTTP e do erro da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
redirect := false
width := int64(320)
res, _, err := client.GetPageProfilePicture(ctx, facebook.GetPageProfilePictureParams{
	PageID:   "100000000000001",
	Width:    &width,
	Redirect: &redirect,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageRoles

Lista as pessoas e contas que possuem funções de administração, edição ou moderação na Página, apenas para conferência.

**Quando usar:** Em revisões periódicas de segurança da equipe, para confirmar quem ainda tem acesso à Página da loja e remover permissões antigas quando necessário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageRoles(ctx context.Context, in GetPageRolesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar para a página seguinte da listagem de funções. |
| `in.Limit` | `*int64` | Não | Número máximo de registros de funções retornados por chamada. |
| `in.Before` | `string` | Não | Cursor para retornar à página anterior da listagem de funções. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a resposta HTTP do Composio, o erro e ToolResult com os papéis atribuídos na Página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(50)
res, _, err := client.GetPageRoles(ctx, facebook.GetPageRolesParams{
	PageID: "100000000000001",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPageShopSetupStatus

Mostra o andamento da configuração comercial da Loja vinculada à Página, indicando etapas concluídas ou pendentes na Meta.

**Quando usar:** Enquanto prepara a vitrine de produtos no Facebook, para acompanhar se a conta comercial da Página já foi aprovada e está pronta para vender.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageShopSetupStatus(ctx context.Context, in GetPageShopSetupStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opaco da página seguinte de resultados. |
| `in.Limit` | `*int64` | Não | Número máximo de itens por página; omita para usar o padrão da Meta. |
| `in.Before` | `string` | Não | Cursor opaco da página anterior de resultados. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de status de configuração comercial ou expansões desejadas. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o status da configuração comercial dentro de ToolResult, mais a resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPageShopSetupStatus(ctx, facebook.GetPageShopSetupStatusParams{
	PageID: "100000000000001",
	Fields: "commerce_merchant_settings_setup_status",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPageTaggedPosts

Encontra publicações feitas por clientes ou parceiros em que a Página foi marcada, dentro do recorte temporal solicitado.

**Quando usar:** Para monitorar menções espontâneas à loja, descobrir avaliações de clientes com foto e decidir quais interações merecem resposta da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageTaggedPosts(ctx context.Context, in GetPageTaggedPostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de publicações retornadas por requisição (até 100). |
| `in.Since` | `string` | Não | Retorna apenas publicações marcadas atualizadas depois deste marco temporal. |
| `in.Until` | `string` | Não | Retorna apenas publicações marcadas atualizadas antes deste marco temporal. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos retornados para cada publicação marcada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega as publicações com marcação no campo Data de ToolResult, a resposta HTTP do Composio e eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.GetPageTaggedPosts(ctx, facebook.GetPageTaggedPostsParams{
	PageID: "100000000000001",
	Fields: "id,message,created_time,from",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageVideos

Lista os vídeos enviados pela Página ou em que ela foi marcada, trazendo metadados e links temporários de mídia quando solicitados.

**Quando usar:** Ao catalogar os vídeos já publicados pela loja no Facebook ou localizar o identificador de um vídeo para trocar a capa e acompanhar resultados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageVideos(ctx context.Context, in GetPageVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Type` | `string` | Não | Filtro do tipo de vídeo: "uploaded" para vídeos próprios ou "tagged" para vídeos com marcação. |
| `in.Limit` | `*int64` | Não | Quantidade de vídeos no primeiro lote (máximo 100); use os cursores de paginação para avançar. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de vídeo; quando inclui source, a URL devolvida expira em pouco tempo. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz a coleção de vídeos e os cursores em ToolResult, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.GetPageVideos(ctx, facebook.GetPageVideosParams{
	PageID: "100000000000001",
	Type:   "uploaded",
	Fields: "id,title,description,length,created_time",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPost

Lê os dados atuais de uma única publicação do Facebook, incluindo texto, data e campos extras pedidos na consulta.

**Quando usar:** Quando você já conhece o identificador de um post da Página e precisa conferir o texto publicado ou carregar os detalhes antes de editá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPost(ctx context.Context, in GetPostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos do post que devem ser retornados. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.PostID` | `string` | Sim | Identificador obrigatório da publicação que será consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece ToolResult contendo o objeto JSON da publicação consultada, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPost(ctx, facebook.GetPostParams{
	PageID: "100000000000001",
	PostID: "100000000000001_9876543210",
	Fields: "id,message,created_time,permalink_url",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPostInsights

Coleta os números de desempenho de uma publicação específica, como alcance e interações registradas pela Meta.

**Quando usar:** Para avaliar se uma oferta ou novidade divulgada na Página gerou atenção e engajamento suficientes após ir ao ar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPostInsights(ctx context.Context, in GetPostInsightsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Period` | `string` | Não | Período de agregação aplicado às métricas compatíveis, como "lifetime". |
| `in.Metrics` | `string` | Não | Lista separada por vírgulas com os nomes das métricas de desempenho desejadas. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.PostID` | `string` | Sim | Identificador obrigatório da publicação cujas métricas serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve as séries de métricas do post em ToolResult, junto com a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPostInsights(ctx, facebook.GetPostInsightsParams{
	PageID:  "100000000000001",
	PostID:  "100000000000001_9876543210",
	Metrics: "post_impressions,post_engaged_users",
	Period:  "lifetime",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPostReactions

Retorna as reações deixadas pelo público em uma publicação, podendo filtrar por tipo e somar o total no resumo.

**Quando usar:** Ao medir a recepção de um lançamento ou comunicado na Página, separando curtidas, reações positivas e sinais de insatisfação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPostReactions(ctx context.Context, in GetPostReactionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Type` | `string` | Não | Filtro opcional por tipo de reação: LIKE, LOVE, WOW, HAHA, SAD, ANGRY ou THANKFUL. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de reações retornadas na chamada (até 100). |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.PostID` | `string` | Sim | Identificador obrigatório da publicação analisada. |
| `in.Summary` | `*bool` | Não | Quando verdadeiro, inclui o resumo com o total acumulado de reações. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna as reações e o resumo opcional em ToolResult, mais a resposta bruta do Composio e eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(50)
summary := true
res, _, err := client.GetPostReactions(ctx, facebook.GetPostReactionsParams{
	PageID:  "100000000000001",
	PostID:  "100000000000001_9876543210",
	Type:    "LOVE",
	Limit:   &limit,
	Summary: &summary,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetResumableUploadOffset

Consulta em qual posição em bytes a Meta parou de receber um arquivo grande em envio retomável, sem reiniciar a transferência.

**Quando usar:** Após uma queda de conexão durante o envio de uma mídia pesada para a Página, para retomar o upload exatamente de onde interrompeu.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetResumableUploadOffset(ctx context.Context, in GetResumableUploadOffsetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UploadSessionID` | `string` | Sim | Identificador completo e opaco da sessão devolvido ao iniciar o envio retomável, incluindo o prefixo "upload:" e eventuais assinaturas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o deslocamento atual em bytes dentro de ToolResult, acompanhado da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetResumableUploadOffset(ctx, facebook.GetResumableUploadOffsetParams{
	UploadSessionID: "upload:MTphdHRhY2htZW50OjAwMDE?sig=exemplo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetScheduledPosts

Lista as publicações já programadas na Página que ainda aguardam o horário definido para entrar no feed público.

**Quando usar:** Para revisar a fila de postagens futuras da loja, conferir datas combinadas com a equipe e localizar posts que precisem de ajuste de horário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetScheduledPosts(ctx context.Context, in GetScheduledPostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de posts agendados retornados por consulta (até 100). |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos retornados para cada post agendado. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz os posts agendados em ToolResult, a resposta do Composio e o erro caso a leitura falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.GetScheduledPosts(ctx, facebook.GetScheduledPostsParams{
	PageID: "100000000000001",
	Fields: "id,message,scheduled_publish_time",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetUserPages

Consulta legada que lista as Páginas ligadas ao usuário conectado; foi marcada como obsoleta e pode trazer tokens sensíveis na resposta bruta.

**Quando usar:** Apenas ao manter integrações antigas que dependam desse slug; para código novo, prefira ListManagedPages ou o atalho ListPages.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserPages(ctx context.Context, in GetUserPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação para avançar para a página seguinte. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de Páginas devolvidas em uma requisição. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos solicitados para cada Página. |
| `in.UserID` | `string` | Não | Identificador opcional do usuário no Facebook cujas Páginas serão consultadas. |
| `in.ComposioExecutionMessage` | `string` | Não | Mensagem auxiliar de pré-processamento usada internamente pelo Composio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult cujo campo Data pode conter tokens de acesso da Meta (nunca grave em log), mais resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.GetUserPages(ctx, facebook.GetUserPagesParams{
	UserID: "me",
	Fields: "id,name,category",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.LikePostOrComment

Registra uma curtida pública em nome da Página sobre uma publicação ou sobre o comentário de um cliente no Facebook.

**Quando usar:** Quando a loja quer sinalizar atenção rápida a um elogio nos comentários sem escrever uma resposta longa, sabendo que a curtida fica visível publicamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LikePostOrComment(ctx context.Context, in LikePostOrCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Type` | `string` | Não | Tipo de reação enviado; atualmente a API aceita apenas "LIKE". |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação ou do comentário. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório da publicação ou do comentário que receberá a curtida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna a confirmação da curtida em ToolResult, além da resposta HTTP do Composio e eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A curtida foi aceita com HTTP 2xx, mas a resposta não pôde ser lida; confira o post ou comentário antes de repetir, pois escritas não são refeitas automaticamente.
- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.LikePostOrComment(ctx, facebook.LikePostOrCommentParams{
	PageID:   "100000000000001",
	ObjectID: "100000000000001_9876543210",
	Type:     "LIKE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListAdAccountCampaigns

Exibe as campanhas cadastradas em uma conta de anúncios, com filtro por status e período; é uma leitura pura que não altera lances nem consome orçamento.

**Quando usar:** Para acompanhar quais campanhas da loja estão ativas, pausadas ou encerradas no Gerenciador de Anúncios sem disparar cobranças.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAdAccountCampaigns(ctx context.Context, in ListAdAccountCampaignsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação para buscar a próxima página de campanhas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de campanhas solicitadas por página. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior de campanhas. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de campanha solicitados. |
| `in.TimeRange` | `json.RawMessage` | Não | Objeto JSON com intervalo personalizado de datas para agregar métricas de desempenho. |
| `in.DatePreset` | `string` | Não | Janela de datas predefinida usada para agregar métricas, como "last_30d". |
| `in.IsCompleted` | `*bool` | Não | Quando informado, filtra se campanhas já concluídas devem aparecer no resultado. |
| `in.AdAccountID` | `string` | Sim | Identificador numérico obrigatório da conta de anúncios, com ou sem o prefixo "act_". |
| `in.EffectiveStatus` | `[]string` | Não | Lista de status efetivos de campanha para filtrar a listagem, como "ACTIVE" ou "PAUSED". |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega a listagem de campanhas e cursores em ToolResult, a resposta HTTP do Composio e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListAdAccountCampaigns(ctx, facebook.ListAdAccountCampaignsParams{
	AdAccountID:     "act_1234567890",
	Fields:          "id,name,status,effective_status,objective",
	EffectiveStatus: []string{"ACTIVE", "PAUSED"},
	DatePreset:      "last_30d",
	Limit:           &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListAdAccounts

Traz todas as contas de anúncios acessíveis pela conta conectada no Facebook; trata-se apenas de consulta e não gera cobrança nem veicula anúncios.

**Quando usar:** No primeiro passo da integração de tráfego pago, para escolher qual conta de anúncios pertence à loja antes de listar campanhas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAdAccounts(ctx context.Context, in ListAdAccountsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação para carregar a próxima página de contas de anúncios. |
| `in.Limit` | `*int64` | Não | Número máximo de contas de anúncios devolvidas por requisição (1 a 100). |
| `in.Before` | `string` | Não | Cursor para retornar à página anterior da listagem. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos retornados para cada conta de anúncios. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece as contas de anúncios disponíveis em ToolResult, junto da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListAdAccounts(ctx, facebook.ListAdAccountsParams{
	Fields: "id,name,account_status,currency",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListAds

Lista os anúncios vinculados a uma conta de anúncios, campanha ou conjunto de anúncios; realiza somente leitura e não movimenta verba de mídia.

**Quando usar:** Ao revisar os criativos que estão rodando ou pausados em uma campanha da loja para conferir títulos, status e identificadores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAds(ctx context.Context, in ListAdsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação para avançar para a próxima página de anúncios. |
| `in.Limit` | `*int64` | Não | Número máximo de anúncios solicitados em uma página. |
| `in.Before` | `string` | Não | Cursor para retornar à página anterior de anúncios. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de anúncio desejados. |
| `in.ParentID` | `string` | Sim | Identificador obrigatório do recurso pai; quando for uma conta de anúncios, use o prefixo "act_". |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz os anúncios retornados e os cursores em ToolResult, acompanhado da resposta do Composio e de eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(30)
res, _, err := client.ListAds(ctx, facebook.ListAdsParams{
	ParentID: "act_1234567890",
	Fields:   "id,name,status,effective_status",
	Limit:    &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListAlbumPhotos

Percorre as fotos organizadas dentro de um álbum específico da Página, respeitando a paginação definida nos parâmetros.

**Quando usar:** Para consultar as imagens de uma coleção ou catálogo guardado em álbum separado da loja, como fotos de uma vitrine sazonal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAlbumPhotos(ctx context.Context, in ListAlbumPhotosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opaco para buscar a próxima página de fotos do álbum. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de fotos devolvidas por página. |
| `in.Before` | `string` | Não | Cursor opaco para voltar à página anterior de fotos. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de foto e expansões desejadas. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada, usado para obter a autorização da Página. |
| `in.AlbumID` | `string` | Sim | Identificador obrigatório do álbum pertencente à Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve as fotos do álbum em ToolResult, mais a resposta HTTP do Composio e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListAlbumPhotos(ctx, facebook.ListAlbumPhotosParams{
	PageID:  "100000000000001",
	AlbumID: "200000000000002",
	Fields:  "id,name,created_time,images",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListAssignedAdAccounts

Mostra quais contas de anúncios estão atribuídas a um colaborador específico no Gerenciador de Negócios; a chamada é somente leitura e não gasta verba.

**Quando usar:** Para auditar quais contas de anúncios um membro da equipe ou gestor de tráfego consegue visualizar e operar dentro do negócio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAssignedAdAccounts(ctx context.Context, in ListAssignedAdAccountsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar para a página seguinte de contas atribuídas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de contas de anúncios retornadas nesta página. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos retornados para cada conta de anúncios atribuída. |
| `in.BusinessUserID` | `string` | Sim | Identificador obrigatório do usuário vinculado ao negócio cujas contas de anúncios serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna as contas atribuídas ao usuário corporativo em ToolResult, a resposta do Composio e o erro da requisição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListAssignedAdAccounts(ctx, facebook.ListAssignedAdAccountsParams{
	BusinessUserID: "300000000000003",
	Fields:         "id,name,account_status",
	Limit:          &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListBusinessAdAccounts

Recupera as contas de anúncios de clientes conectadas a um Gerenciador de Negócios, com busca por texto; é apenas leitura e não gera despesas em anúncios.

**Quando usar:** Quando uma agência ou operação multilojas precisa localizar rapidamente a conta de anúncios de um cliente dentro do Business Manager.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListBusinessAdAccounts(ctx context.Context, in ListBusinessAdAccountsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação devolvido na resposta anterior. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de contas retornadas por página (1 a 100). |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de conta de anúncios desejados. |
| `in.BusinessID` | `string` | Sim | Identificador obrigatório do Gerenciador de Negócios no Facebook. |
| `in.SearchQuery` | `string` | Não | Texto livre usado para filtrar pelo nome as contas de anúncios de clientes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega as contas de anúncios de clientes encontradas em ToolResult, a resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListBusinessAdAccounts(ctx, facebook.ListBusinessAdAccountsParams{
	BusinessID:  "400000000000004",
	SearchQuery: "Loja Centro",
	Fields:      "id,name,currency",
	Limit:       &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListBusinesses

Lista os Gerenciadores de Negócios aos quais a conta conectada tem acesso no Facebook, sem fazer alterações nos ativos cadastrados.

**Quando usar:** Ao descobrir o identificador do negócio da empresa antes de consultar Páginas de clientes ou contas de anúncios vinculadas a ele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListBusinesses(ctx context.Context, in ListBusinessesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opaco para carregar a página seguinte de negócios. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de negócios retornados por página (1 a 100). |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior da listagem. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de negócio retornados pela Meta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece a lista de negócios em JSON dentro de ToolResult, junto com a resposta do Composio e eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListBusinesses(ctx, facebook.ListBusinessesParams{
	Fields: "id,name,verification_status",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListClientPages

Consulta as Páginas de clientes compartilhadas com o Gerenciador de Negócios informado, podendo incluir o total no resumo.

**Quando usar:** Em agências que atendem várias lojas, para listar todas as Páginas de clientes autorizadas dentro do mesmo Gerenciador de Negócios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListClientPages(ctx context.Context, in ListClientPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opaco para avançar para a página seguinte. |
| `in.Limit` | `*int64` | Não | Número máximo de Páginas de clientes solicitadas em uma página. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos retornados para cada Página. |
| `in.Summary` | `string` | Não | Quando preenchido com "total_count", pede ao Facebook o total acumulado de Páginas no resumo. |
| `in.BusinessID` | `string` | Sim | Identificador obrigatório do Gerenciador de Negócios cujas Páginas de clientes serão listadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz as Páginas de clientes e o resumo opcional em ToolResult, acompanhado da resposta HTTP e de possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListClientPages(ctx, facebook.ListClientPagesParams{
	BusinessID: "400000000000004",
	Fields:     "id,name,category",
	Summary:    "total_count",
	Limit:      &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListGlobalBrandChildPages

Recupera as Páginas regionais associadas a uma Página principal de marca global, permitindo ver a estrutura de filiais no Facebook.

**Quando usar:** Quando a marca mantém Páginas locais separadas por país ou região e precisa mapear quais filiais estão ligadas à Página matriz.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListGlobalBrandChildPages(ctx context.Context, in ListGlobalBrandChildPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opaco para avançar para a próxima página de Páginas filhas. |
| `in.Limit` | `*int64` | Não | Quantidade solicitada de Páginas por página de resultado. |
| `in.Before` | `string` | Não | Cursor opaco para voltar à página anterior. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de Página ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve as Páginas filhas e cursores de paginação em ToolResult, além da resposta HTTP e do erro da operação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListGlobalBrandChildPages(ctx, facebook.ListGlobalBrandChildPagesParams{
	PageID: "100000000000001",
	Fields: "id,name,global_brand_page_name",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListManagedPages

Lista as Páginas do Facebook administradas pela conta conectada; a resposta bruta da Meta pode incluir tokens sensíveis que nunca devem ir para logs.

**Quando usar:** Quando você precisa controlar manualmente os cursores da listagem de Páginas; para uso cotidiano mais seguro, prefira o atalho ListPages.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListManagedPages(ctx context.Context, in ListManagedPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar para a página seguinte da listagem. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de Páginas devolvidas em uma requisição. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior da listagem. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos solicitados para cada Página administrada. |
| `in.UserID` | `string` | Não | Identificador opcional do usuário no Facebook cujas Páginas administradas serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult cuja propriedade Data pode conter tokens de Página da Meta (evite registrar em log), resposta HTTP e eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListManagedPages(ctx, facebook.ListManagedPagesParams{
	UserID: "me",
	Fields: "id,name,category,tasks",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMessengerLeadForms

Consulta os formulários de perguntas que captam contatos diretamente dentro das conversas do Messenger da Página.

**Quando usar:** Quando você quer conferir quais questionários de orçamento ou cadastro estão prontos para disparar no chat da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMessengerLeadForms(ctx context.Context, in ListMessengerLeadFormsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação devolvido pela Meta para avançar à próxima página de formulários. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de formulários solicitados por página de resposta. |
| `in.Before` | `string` | Não | Cursor de paginação devolvido pela Meta para voltar à página anterior de formulários. |
| `in.Fields` | `string` | Não | Lista opcional de campos da Graph API separados por vírgula, como id, privacy_url e first_step_id. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada no Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult com o JSON dos formulários e cursores, o *composio.Response e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListMessengerLeadForms(ctx, facebook.ListMessengerLeadFormsParams{
	PageID: "100000000000001",
	Fields: "id,privacy_url,first_step_id",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListMessengerPersonas

Mostra os perfis de atendentes cadastrados no Messenger da Página, com o nome e a foto que aparecem para quem manda mensagem.

**Quando usar:** Para verificar quais atendentes virtuais ou membros da equipe já têm perfil próprio no chat antes de criar novos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMessengerPersonas(ctx context.Context, in ListMessengerPersonasParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação obtido em paging.cursors.after para ler a página seguinte. |
| `in.Limit` | `*int64` | Não | Tamanho máximo de página solicitado na listagem de personas. |
| `in.Before` | `string` | Não | Cursor reverso obtido em paging.cursors.before para ler a página anterior. |
| `in.Fields` | `string` | Não | Campos opcionais da persona separados por vírgula, como id, name e profile_picture_url. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada no Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult contendo os perfis de persona em JSON bruto, a resposta HTTP da execução e erro quando houver falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(15)
res, _, err := client.ListMessengerPersonas(ctx, facebook.ListMessengerPersonasParams{
	PageID: "100000000000001",
	Fields: "id,name,profile_picture_url",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListObjectAttachments

Recupera fotos, vídeos, cartões e links anexados a uma publicação específica da Página ou a outro item do Facebook.

**Quando usar:** Ao montar um histórico das postagens da loja e precisar exibir todas as mídias ligadas a um post de carrossel ou link.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListObjectAttachments(ctx context.Context, in ListObjectAttachmentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para avançar na paginação de anexos. |
| `in.Limit` | `*int64` | Não | Número máximo de anexos retornados na chamada, entre 1 e 100. |
| `in.Fields` | `string` | Não | Campos opcionais dos anexos separados por vírgula a incluir na resposta. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório do objeto no Facebook, em geral o ID composto de uma publicação da Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega ToolResult com a coleção de anexos no campo Data, acompanhado do *composio.Response e do erro da operação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListObjectAttachments(ctx, facebook.ListObjectAttachmentsParams{
	ObjectID: "100000000000001_99015",
	Fields:   "title,type,url,media",
	Limit:    &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListObjectLikes

Traz as curtidas registradas em uma publicação ou comentário da Página, com opção de pedir a contagem total aproximada.

**Quando usar:** Para medir rapidamente o engajamento de um post promocional ou saber quantas pessoas curtiram uma resposta da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListObjectLikes(ctx context.Context, in ListObjectLikesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação para seguir para a próxima página de curtidas. |
| `in.Limit` | `*int64` | Não | Quantidade desejada de curtidas por página de resposta. |
| `in.Before` | `string` | Não | Cursor de paginação para retornar à página anterior de curtidas. |
| `in.Fields` | `string` | Não | Campos ou expansões da Graph API separados por vírgula nos perfis retornados, sujeitos às permissões concedidas. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página usada para resolver o token de acesso. |
| `in.Summary` | `*bool` | Não | Quando verdadeiro, pede o resumo com total aproximado de curtidas (summary.total_count), sujeito a filtros de privacidade. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório do post ou comentário, aceitando IDs numéricos ou compostos separados por sublinhado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo a lista de curtidas e o resumo opcional em Data, junto com os metadados HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(50)
withSummary := true
res, _, err := client.ListObjectLikes(ctx, facebook.ListObjectLikesParams{
	PageID:   "100000000000001",
	ObjectID: "100000000000001_99015",
	Limit:    &limit,
	Summary:  &withSummary,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListOwnedAdAccounts

Lista todas as contas de anúncios que pertencem ao Gerenciador de Negócios da empresa, podendo buscar por nome ou incluir contas compartilhadas.

**Quando usar:** No início da integração de tráfego pago, para exibir ao gestor quais contas de anúncios da empresa estão disponíveis para campanhas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListOwnedAdAccounts(ctx context.Context, in ListOwnedAdAccountsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação retornado por uma consulta anterior para buscar a próxima página. |
| `in.Limit` | `*int64` | Não | Número máximo de contas de anúncios solicitadas em uma página. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos da conta de anúncios separados por vírgula para retornar em cada item. |
| `in.BusinessID` | `string` | Sim | Identificador obrigatório do negócio no Business Manager dono das contas de anúncios. |
| `in.SearchQuery` | `string` | Não | Texto de busca aceito pela Meta para filtrar as contas de anúncios pelo nome ou termo. |
| `in.IncludeSharedAdAccounts` | `*bool` | Não | Quando verdadeiro, inclui também contas de anúncios compartilhadas onde a Meta aceitar esse filtro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Carrega em ToolResult as contas de anúncios em JSON, além da resposta da camada HTTP e de eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
includeShared := true
res, _, err := client.ListOwnedAdAccounts(ctx, facebook.ListOwnedAdAccountsParams{
	BusinessID:              "220000000000001",
	Fields:                  "id,name,account_status,currency",
	SearchQuery:             "Loja Principal",
	Limit:                   &limit,
	IncludeSharedAdAccounts: &includeShared,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListOwnedPages

Retorna as Páginas do Facebook cuja propriedade está registrada diretamente no Gerenciador de Negócios informado.

**Quando usar:** Quando uma empresa administra várias marcas ou filiais no Business Manager e precisa enxergar todas as Páginas próprias em um só lugar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListOwnedPages(ctx context.Context, in ListOwnedPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para avançar para a próxima página. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de Páginas por requisição, variando de 1 a 100. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos da Página separados por vírgula que devem aparecer na resposta. |
| `in.Summary` | `string` | Não | Informe "total_count" para incluir a contagem total de Páginas próprias em summary.total_count. |
| `in.BusinessID` | `string` | Sim | Identificador obrigatório do Business Manager cujas Páginas próprias serão listadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados das Páginas próprias e contagem opcional, mais a resposta HTTP e erro se ocorrer.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListOwnedPages(ctx, facebook.ListOwnedPagesParams{
	BusinessID: "220000000000001",
	Fields:     "id,name,category,fan_count",
	Summary:    "total_count",
	Limit:      &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageAdsPosts

Busca as publicações criadas para rodar como anúncios na Página, inclusive peças que não aparecem no feed orgânico.

**Quando usar:** Para auditar criativos usados em campanhas pagas de um período específico ou separar anúncios comuns de anúncios dinâmicos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageAdsPosts(ctx context.Context, in ListPageAdsPostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de avanço retornado na chamada anterior para continuar a listagem. |
| `in.Limit` | `*int64` | Não | Máximo de publicações de anúncios retornadas por página, entre 1 e 100. |
| `in.Since` | `string` | Não | Limite inicial de tempo aceito pela Graph API, como um timestamp Unix. |
| `in.Until` | `string` | Não | Limite final de tempo aceito pela Graph API, como um timestamp Unix. |
| `in.Before` | `string` | Não | Cursor de retorno obtido em paging.cursors.before para revisar a página anterior. |
| `in.Fields` | `string` | Não | Campos de publicação da Página separados por vírgula a trazer em cada registro. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página gerenciada pela conta conectada. |
| `in.ExcludeDynamicAds` | `*bool` | Não | Quando verdadeiro, remove da listagem as publicações geradas para anúncios dinâmicos. |
| `in.IncludeInlineCreate` | `*bool` | Não | Quando verdadeiro, inclui publicações criadas diretamente durante a montagem do anúncio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece ToolResult com o conjunto de posts de anúncios em Data, *composio.Response da requisição e erro caso falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(30)
excludeDynamic := true
res, _, err := client.ListPageAdsPosts(ctx, facebook.ListPageAdsPostsParams{
	PageID:            "100000000000001",
	Since:             "1735689600",
	Until:             "1738281600",
	Fields:            "id,message,created_time",
	Limit:             &limit,
	ExcludeDynamicAds: &excludeDynamic,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageAgencies

Lista as agências parceiras que hoje têm acesso concedido para operar a Página em nome da loja.

**Quando usar:** Ao revisar a segurança da conta após trocar de fornecedor de marketing, conferindo quais agências ainda têm acesso ativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageAgencies(ctx context.Context, in ListPageAgenciesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação obtido em paging.cursors.after para avançar a lista. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de agências por página; a Meta pode devolver menos itens. |
| `in.Before` | `string` | Não | Cursor de paginação obtido em paging.cursors.before para retroceder a lista. |
| `in.Fields` | `string` | Não | Campos de negócio e permissões de agência separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada no Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as agências parceiras e suas permissões em JSON, seguido da resposta HTTP e de possível falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageAgencies(ctx, facebook.ListPageAgenciesParams{
	PageID: "100000000000001",
	Fields: "id,name,permitted_tasks",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageAlbums

Obtém os álbuns de fotos organizados na Página do Facebook, como coleções sazonais, fotos de capa ou vitrines de produtos.

**Quando usar:** Antes de subir novas fotos de catálogo para saber o identificador do álbum certo onde as imagens devem entrar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageAlbums(ctx context.Context, in ListPageAlbumsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação devolvido em uma consulta anterior para ler mais álbuns. |
| `in.Limit` | `*int64` | Não | Número máximo de álbuns pedidos nesta página, entre 1 e 100. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para voltar à página anterior de álbuns. |
| `in.Fields` | `string` | Não | Campos de álbum separados por vírgula para incluir em cada item retornado. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página gerenciada pela conta conectada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os álbuns encontrados no campo Data do ToolResult, além de *composio.Response e erro da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageAlbums(ctx, facebook.ListPageAlbumsParams{
	PageID: "100000000000001",
	Fields: "id,name,count,created_time",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageAssignedUsers

Exibe as pessoas vinculadas à Página dentro do Gerenciador de Negócios junto com as tarefas que cada uma pode executar.

**Quando usar:** Para auditar quem da equipe ainda publica conteúdo, responde mensagens ou gerencia anúncios na Página da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageAssignedUsers(ctx context.Context, in ListPageAssignedUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para ler a página seguinte de usuários. |
| `in.Limit` | `*int64` | Não | Máximo de pessoas retornadas por página, de 1 a 100. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos de usuário atribuído separados por vírgula, como id, name, tasks e permitted_tasks. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.Summary` | `string` | Não | Campos de resumo solicitados à Meta, como "total_count". |
| `in.Business` | `string` | Sim | Identificador numérico obrigatório do Gerenciador de Negócios associado à Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os usuários atribuídos e suas tarefas em JSON bruto, resposta HTTP e erro em caso de recusa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListPageAssignedUsers(ctx, facebook.ListPageAssignedUsersParams{
	PageID:   "100000000000001",
	Business: "220000000000001",
	Fields:   "id,name,tasks,permitted_tasks",
	Summary:  "total_count",
	Limit:    &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageAuthoredPosts

Consulta somente as publicações criadas pela própria Página, aceitando busca por palavra, filtro de data e exibição de itens ocultos ou expirados.

**Quando usar:** Quando você quer localizar uma promoção antiga da loja sem misturar com posts feitos por visitantes na linha do tempo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageAuthoredPosts(ctx context.Context, in ListPageAuthoredPostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Q` | `string` | Não | Trecho de texto usado para pesquisar dentro das publicações criadas pela Página. |
| `in.After` | `string` | Não | Cursor de continuação obtido da resposta anterior para buscar a próxima página. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de publicações solicitadas em uma página, de 1 a 100. |
| `in.Since` | `string` | Não | Data ou hora mínima da publicação em formato timestamp Unix ou ISO 8601. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos da publicação separados por vírgula que devem ser devolvidos. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página gerenciada pela conta conectada. |
| `in.ShowExpired` | `*bool` | Não | Quando verdadeiro, inclui publicações da Página cuja validade já expirou. |
| `in.IncludeHidden` | `*bool` | Não | Quando verdadeiro, inclui também publicações da Página marcadas como ocultas. |
| `in.LocationFilter` | `string` | Não | Defina como "LOCATION" para restringir o resultado a publicações ligadas a uma localização. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz as publicações autorais em ToolResult.Data, com os detalhes HTTP em *composio.Response e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
includeHidden := false
res, _, err := client.ListPageAuthoredPosts(ctx, facebook.ListPageAuthoredPostsParams{
	PageID:        "100000000000001",
	Q:             "frete grátis",
	Since:         "2026-01-01T00:00:00Z",
	Fields:        "id,message,created_time,permalink_url",
	Limit:         &limit,
	IncludeHidden: &includeHidden,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageBlockedUsers

Traz a lista de pessoas bloqueadas pela Página que estão impedidas de comentar ou interagir nas publicações.

**Quando usar:** Para conferir se um cliente foi bloqueado por engano durante a moderação de comentários e localizar o perfil antes de desbloquear.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageBlockedUsers(ctx context.Context, in ListPageBlockedUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Uid` | `*int64` | Não | Identificador numérico opcional de uma pessoa específica para filtrar a busca. |
| `in.User` | `*int64` | Não | Identificador numérico alternativo de um usuário bloqueado para filtrar o resultado. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para avançar na listagem de bloqueados. |
| `in.Limit` | `*int64` | Não | Máximo de perfis devolvidos por página, entre 1 e 100. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos opcionais de perfil separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os perfis bloqueados no payload JSON, resposta HTTP e erro se a Graph API recusar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListPageBlockedUsers(ctx, facebook.ListPageBlockedUsersParams{
	PageID: "100000000000001",
	Fields: "id,name",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageCallToActions

Consulta os botões de ação configurados no topo da Página, como Fale conosco, Comprar agora ou Agendar horário.

**Quando usar:** Para conferir se o botão principal da Página ainda aponta para o link atualizado da loja virtual ou do atendimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageCallToActions(ctx context.Context, in ListPageCallToActionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para avançar à próxima página. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de resultados por página; a Meta pode retornar menos. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos de PageCallToAction separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página no Facebook, não de um perfil pessoal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna os botões de ação configurados em ToolResult.Data, a resposta da chamada no Composio e erro de execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListPageCallToActions(ctx, facebook.ListPageCallToActionsParams{
	PageID: "100000000000001",
	Fields: "id,type,status,web_url",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageCanvasElements

Recupera os blocos internos de texto, foto, botão ou carrossel que compõem as Experiências Instantâneas da Página.

**Quando usar:** Ao revisar ou reaproveitar peças visuais montadas dentro das páginas de carregamento rápido usadas em campanhas móveis.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageCanvasElements(ctx context.Context, in ListPageCanvasElementsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para consultar a próxima página de elementos. |
| `in.Limit` | `*int64` | Não | Quantidade solicitada de elementos por página de resposta. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos de CanvasBodyElement separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os elementos de Canvas em Data, *composio.Response e erro quando não for possível consultar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageCanvasElements(ctx, facebook.ListPageCanvasElementsParams{
	PageID: "100000000000001",
	Fields: "id,name,type",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageCanvases

Lista as Experiências Instantâneas (páginas em tela cheia para celular) criadas na Página, podendo separar publicadas, rascunhos e ocultas.

**Quando usar:** Antes de vincular uma vitrine interativa em tela cheia a um novo anúncio da loja, para conferir quais já estão publicadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageCanvases(ctx context.Context, in ListPageCanvasesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para seguir para a próxima página. |
| `in.Limit` | `*int64` | Não | Máximo de itens solicitados por página; a Meta pode retornar menos. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos de Canvas separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.IsHidden` | `*bool` | Não | Filtra Experiências Instantâneas ocultas (true) ou visíveis (false). |
| `in.IsPublished` | `*bool` | Não | Filtra Experiências Instantâneas já publicadas (true) ou em rascunho (false). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Inclui a relação de Experiências Instantâneas em ToolResult, a resposta HTTP e erro se a leitura falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(15)
published := true
res, _, err := client.ListPageCanvases(ctx, facebook.ListPageCanvasesParams{
	PageID:      "100000000000001",
	Fields:      "id,name,is_published,update_time",
	Limit:       &limit,
	IsPublished: &published,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageCrosspostPages

Mostra quais outras Páginas do Facebook têm autorização para publicar vídeos em parceria com a sua Página.

**Quando usar:** Para verificar se as Páginas de filiais, parceiros ou influenciadores estão liberadas para compartilhar os vídeos da marca.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageCrosspostPages(ctx context.Context, in ListPageCrosspostPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para avançar na listagem. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de Páginas por página de resultado; a Meta pode devolver menos. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos da Página separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as Páginas parceiras de crossposting no campo Data, resposta HTTP e erro caso haja bloqueio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageCrosspostPages(ctx, facebook.ListPageCrosspostPagesParams{
	PageID: "100000000000001",
	Fields: "id,name",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageCustomLabels

Lista as etiquetas personalizadas criadas na Página para classificar clientes e conversas no Messenger.

**Quando usar:** Ao sincronizar tags de atendimento como Cliente VIP, Aguardando pagamento ou Pedido enviado entre o Messenger e o CRM.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageCustomLabels(ctx context.Context, in ListPageCustomLabelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação obtido em paging.cursors.after para a próxima página. |
| `in.Limit` | `*int64` | Não | Número desejado de etiquetas por página de resposta. |
| `in.Before` | `string` | Não | Cursor de paginação obtido em paging.cursors.before para a página anterior. |
| `in.Fields` | `string` | Não | Campos de etiqueta de conversa separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna as etiquetas personalizadas em ToolResult.Data, acompanhadas da resposta HTTP e de eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(30)
res, _, err := client.ListPageCustomLabels(ctx, facebook.ListPageCustomLabelsParams{
	PageID: "100000000000001",
	Fields: "id,page_label_name",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageEvents

Consulta os eventos divulgados pela Página, permitindo filtrar apenas datas futuras ou eventos já encerrados.

**Quando usar:** Para exibir no site da loja a agenda de lançamentos, oficinas ou liquidações presenciais cadastradas no Facebook.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageEvents(ctx context.Context, in ListPageEventsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação obtido em uma chamada anterior para carregar mais eventos. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de eventos por página, de 1 a 100. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos de evento separados por vírgula a retornar em cada item. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página gerenciada pela conta conectada. |
| `in.TimeFilter` | `string` | Não | Filtro temporal para trazer apenas eventos passados ou futuros (como "upcoming" ou "past"). |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os eventos retornados pela Meta em Data, os metadados da resposta HTTP e erro se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListPageEvents(ctx, facebook.ListPageEventsParams{
	PageID:     "100000000000001",
	TimeFilter: "upcoming",
	Fields:     "id,name,start_time,end_time,place",
	Limit:      &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageImageCopyrights

Lista os registros de proteção autoral de fotos e artes cadastrados pela Página para impedir uso sem permissão.

**Quando usar:** Para acompanhar quais fotos exclusivas dos seus produtos já estão protegidas contra cópia por outras Páginas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageImageCopyrights(ctx context.Context, in ListPageImageCopyrightsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de paginação obtido em paging.cursors.after para ler a página seguinte. |
| `in.Limit` | `*int64` | Não | Quantidade desejada de registros de direitos autorais por página. |
| `in.Before` | `string` | Não | Cursor de paginação obtido em paging.cursors.before para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos de ImageCopyright separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega os registros autorais de imagens em ToolResult, o *composio.Response da requisição e erro de rede ou API.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageImageCopyrights(ctx, facebook.ListPageImageCopyrightsParams{
	PageID: "100000000000001",
	Fields: "id,creation_time,reference_file_status",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageLeadgenForms

Recupera os formulários instantâneos de captação de cadastros criados na Página para campanhas de anúncios de geração de leads.

**Quando usar:** Para listar os formulários ativos da loja e conferir quantos cadastros cada um acumulou antes de puxar os contatos para o CRM.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageLeadgenForms(ctx context.Context, in ListPageLeadgenFormsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação devolvido em uma consulta anterior para avançar a listagem. |
| `in.Limit` | `*int64` | Não | Máximo de formulários retornados nesta página, variando de 1 a 100. |
| `in.Fields` | `string` | Não | Campos de metadados do formulário separados por vírgula, como id, name, status, locale, created_time, leads_count, page_id e privacy_policy_url. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página gerenciada pela conta conectada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados dos formulários de cadastro em Data, resposta do Composio e erro se não concluir.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListPageLeadgenForms(ctx, facebook.ListPageLeadgenFormsParams{
	PageID: "100000000000001",
	Fields: "id,name,status,locale,leads_count,privacy_policy_url",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageLikedPages

Informa quais outras Páginas do Facebook foram curtidas pela sua Página, com opção de checar uma Página específica.

**Quando usar:** Para conferir parcerias públicas exibidas na Página ou confirmar se a loja já curte a Página de um fornecedor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageLikedPages(ctx context.Context, in ListPageLikedPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para consultar a próxima página. |
| `in.Limit` | `*int64` | Não | Tamanho de página solicitado; a Graph API pode devolver menos itens. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos da Página separados por vírgula ou expansões da Graph API; campos restritos exigem permissões extras. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.TargetID` | `string` | Não | Identificador numérico opcional de uma Página específica para verificar se ela está entre as curtidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz a lista de Páginas curtidas em ToolResult.Data, junto ao envelope HTTP e erro de chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageLikedPages(ctx, facebook.ListPageLikedPagesParams{
	PageID:   "100000000000001",
	TargetID: "100000000000099",
	Fields:   "id,name,category",
	Limit:    &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageLocations

Busca todas as Páginas de filiais e endereços físicos vinculados a uma Página matriz da rede.

**Quando usar:** Quando a marca possui várias lojas físicas e precisa conferir os endereços e páginas locais ligados à matriz.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageLocations(ctx context.Context, in ListPageLocationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para avançar na listagem de unidades. |
| `in.Limit` | `*int64` | Não | Quantidade solicitada de Páginas de localização por página de resposta. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos da Página separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página matriz administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult carregando as Páginas de localização em JSON bruto, resposta HTTP da execução e erro quando falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListPageLocations(ctx, facebook.ListPageLocationsParams{
	PageID: "100000000000001",
	Fields: "id,name,location,store_number",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageMediaFingerprints

Retorna as assinaturas digitais de vídeos ou áudios cadastradas pela Página para identificar republicações não autorizadas.

**Quando usar:** Para consultar os conteúdos originais monitorados pela marca ou localizar um arquivo específico pelo código interno.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageMediaFingerprints(ctx context.Context, in ListPageMediaFingerprintsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para ler a página seguinte de assinaturas. |
| `in.Limit` | `*int64` | Não | Quantidade solicitada de assinaturas por página. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos de MediaFingerprint separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.UniversalContentID` | `string` | Não | Código personalizado definido pelo titular da assinatura para filtrar o resultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve as assinaturas de mídia no payload Data de ToolResult, a resposta HTTP do Composio e erro de consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageMediaFingerprints(ctx, facebook.ListPageMediaFingerprintsParams{
	PageID:             "100000000000001",
	UniversalContentID: "CAMPANHA-VERAO-01",
	Fields:             "id,title,universal_content_id",
	Limit:              &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageMessageTemplates

Consulta os modelos de mensagem utilitária cadastrados no Messenger da Página, com filtros por nome, texto, idioma e status de aprovação.

**Quando usar:** Antes de disparar avisos de pedido ou entrega no Messenger, para conferir quais modelos já foram aprovados pela Meta em português.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageMessageTemplates(ctx context.Context, in ListPageMessageTemplatesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Name` | `string` | Não | Filtro exato ou parcial pelo nome cadastrado do modelo. |
| `in.After` | `string` | Não | Cursor de próxima página obtido em paging.cursors.after. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de modelos devolvidos por página de resposta. |
| `in.Before` | `string` | Não | Cursor de página anterior obtido em paging.cursors.before. |
| `in.Fields` | `string` | Não | Campos de MessengerBusinessTemplate separados por vírgula ou expansões da Graph API. |
| `in.Status` | `[]string` | Não | Lista de status de revisão para filtrar os modelos, como aprovados ou pendentes. |
| `in.Content` | `string` | Não | Trecho de texto para buscar dentro do corpo dos modelos de mensagem. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada, obtido pela listagem de Páginas gerenciadas. |
| `in.Category` | `[]string` | Não | Lista de categorias para filtrar os modelos; a Meta aceita apenas "UTILITY". |
| `in.Language` | `[]string` | Não | Códigos de idioma para filtrar os modelos, como "pt_BR" ou "en_US". |
| `in.NameOrContent` | `string` | Não | Termo de busca aplicado tanto ao nome quanto ao texto do modelo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os modelos de mensagem filtrados em JSON, *composio.Response e erro se a Meta rejeitar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageMessageTemplates(ctx, facebook.ListPageMessageTemplatesParams{
	PageID:   "100000000000001",
	Category: []string{"UTILITY"},
	Language: []string{"pt_BR"},
	Status:   []string{"APPROVED"},
	Fields:   "id,name,status,language,category",
	Limit:    &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageProductCatalogs

Exibe os catálogos de produtos conectados à Página do Facebook para uso na loja e em anúncios de catálogo.

**Quando usar:** Ao integrar o estoque da loja virtual com o Facebook para descobrir qual catálogo já está ligado à Página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageProductCatalogs(ctx context.Context, in ListPageProductCatalogsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor obtido em paging.cursors.after para ler a próxima página de catálogos. |
| `in.Limit` | `*int64` | Não | Tamanho de página solicitado; a Meta pode retornar menos catálogos. |
| `in.Before` | `string` | Não | Cursor obtido em paging.cursors.before para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos de ProductCatalog separados por vírgula ou expansões da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna os catálogos de produtos em ToolResult.Data, o *composio.Response da chamada e erro de autenticação ou rede.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(15)
res, _, err := client.ListPageProductCatalogs(ctx, facebook.ListPageProductCatalogsParams{
	PageID: "100000000000001",
	Fields: "id,name,product_count",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageRecommendations

Lê as recomendações e avaliações que clientes deixaram na Página da sua loja, permitindo acompanhar elogios e reclamações sem alterar nada no perfil.

**Quando usar:** Ao montar um painel de reputação da loja ou conferir novos depoimentos de compradores antes de responder manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageRecommendations(ctx context.Context, in ListPageRecommendationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação da página seguinte retornado em uma consulta anterior. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de recomendações solicitada por página; a Meta pode devolver menos itens. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior da listagem. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos campos de recomendação desejados na resposta da Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo os registros de recomendações em JSON bruto, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageRecommendations(ctx, facebook.ListPageRecommendationsParams{
	PageID: "100000000000001",
	Fields: "reviewer,recommendation_type,review_text,created_time",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageReels

Consulta os Reels já publicados ou salvos na Página para conferir histórico de vídeos curtos, datas de postagem e identificadores.

**Quando usar:** Quando você precisa listar o catálogo de vídeos curtos da loja para acompanhar desempenho ou escolher um Reel para destaque.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageReels(ctx context.Context, in ListPageReelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de avanço obtido na chamada anterior. |
| `in.Limit` | `*int64` | Não | Número máximo opcional de Reels pedidos nesta página. |
| `in.Since` | `string` | Não | Limite inicial opcional de data ou horário aceito pelo Facebook, como timestamp Unix. |
| `in.Until` | `string` | Não | Limite final opcional de data ou horário aceito pelo Facebook, como timestamp Unix. |
| `in.Before` | `string` | Não | Cursor de retorno para a página anterior. |
| `in.Fields` | `string` | Não | Campos do vídeo do Reel separados por vírgula a retornar na resposta. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook gerenciada pela conta conectada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Envelope ToolResult com os dados dos Reels recuperados, o ponteiro de resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(15)
res, _, err := client.ListPageReels(ctx, facebook.ListPageReelsParams{
	PageID: "100000000000001",
	Fields: "id,description,created_time,permalink_url",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageStories

Recupera os stories criados pela Página dentro de um período ou status, mostrando o que esteve ou está no ar nas últimas horas.

**Quando usar:** Para auditar a frequência diária de stories da loja ou confirmar se um story de oferta entrou corretamente no ar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageStories(ctx context.Context, in ListPageStoriesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar à próxima página de stories. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de stories pedida nesta requisição. |
| `in.Since` | `string` | Não | Início do intervalo de criação em formato ISO 8601, timestamp Unix ou texto aceito pela Meta. |
| `in.Until` | `string` | Não | Fim do intervalo de criação em formato ISO 8601, timestamp Unix ou texto aceito pela Meta. |
| `in.Before` | `string` | Não | Cursor para retornar à página anterior de stories. |
| `in.Fields` | `[]string` | Não | Lista de campos do story a incluir na resposta. |
| `in.Status` | `[]string` | Não | Lista de status de publicação dos stories que devem aparecer no resultado. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook gerenciada pela conta conectada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com a lista de stories retornada pela Meta, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListPageStories(ctx, facebook.ListPageStoriesParams{
	PageID: "100000000000001",
	Fields: []string{"post_id", "status", "creation_time", "url"},
	Status: []string{"PUBLISHED"},
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageSubscribedApps

Mostra quais aplicativos externos estão conectados aos eventos da Página, como ferramentas de atendimento, robôs de Messenger ou CRMs.

**Quando usar:** Antes de integrar um novo sistema à Página ou ao investigar por que mensagens e comentários estão acionando automações inesperadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageSubscribedApps(ctx context.Context, in ListPageSubscribedAppsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor opaco para buscar a próxima página de aplicativos inscritos. |
| `in.Fields` | `string` | Não | Campos dos aplicativos separados por vírgula para incluir na resposta. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult trazendo os aplicativos inscritos na Página, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ListPageSubscribedApps(ctx, facebook.ListPageSubscribedAppsParams{
	PageID: "100000000000001",
	Fields: "id,name,subscribed_fields",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageTabs

Lista as abas configuradas no menu da Página da loja, ajudando a conferir quais seções aparecem para quem visita o perfil.

**Quando usar:** Ao revisar a estrutura visual da Página ou verificar se uma aba específica de aplicativo continua ativa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageTabs(ctx context.Context, in ListPageTabsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Tab` | `[]string` | Não | Lista opcional de identificadores de abas específicas para filtrar o retorno. |
| `in.After` | `string` | Não | Cursor de continuação para a próxima página de abas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de abas pedida por página; a Meta pode retornar menos. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior de abas. |
| `in.Fields` | `string` | Não | Campos de aba separados por vírgula a retornar pela Graph API. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as abas cadastradas em JSON, o objeto de resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.ListPageTabs(ctx, facebook.ListPageTabsParams{
	PageID: "100000000000001",
	Fields: "id,name,position,is_permanent",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPageVideoPlaylists

Busca as playlists de vídeo organizadas na Página, com título, descrição e datas de atualização de cada coleção.

**Quando usar:** Quando a equipe organiza tutoriais, demonstrações de produtos ou séries de vídeos em listas e precisa consultar seus identificadores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageVideoPlaylists(ctx context.Context, in ListPageVideoPlaylistsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para buscar a próxima página de playlists. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de playlists solicitada por página. |
| `in.Before` | `string` | Não | Cursor para retornar à página anterior de playlists. |
| `in.Fields` | `string` | Não | Campos de playlist separados por vírgula, como id, title, description e creation_time. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estrutura ToolResult com as playlists da Página, acompanhada da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListPageVideoPlaylists(ctx, facebook.ListPageVideoPlaylistsParams{
	PageID: "100000000000001",
	Fields: "id,title,description,creation_time",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPageVisitorPosts

Traz publicações que visitantes escreveram diretamente na Página da loja, incluindo opção de consultar posts ocultos ou expirados.

**Quando usar:** Para moderar recados deixados por clientes no mural da Página e garantir que nenhuma dúvida fique sem resposta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPageVisitorPosts(ctx context.Context, in ListPageVisitorPostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.With` | `string` | Não | Filtro opcional para trazer apenas publicações associadas a uma localização. |
| `in.After` | `string` | Não | Cursor para avançar à próxima página de posts de visitantes. |
| `in.Limit` | `*int64` | Não | Número máximo positivo de publicações de visitantes a retornar. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos de cada publicação de visitante separados por vírgula. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.ShowExpired` | `*bool` | Não | Quando verdadeiro, inclui publicações que já expiraram. |
| `in.IncludeHidden` | `*bool` | Não | Quando verdadeiro, inclui também publicações ocultadas da Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo os posts de visitantes retornados pela Graph API, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(15)
includeHidden := false
res, _, err := client.ListPageVisitorPosts(ctx, facebook.ListPageVisitorPostsParams{
	PageID:        "100000000000001",
	Fields:        "id,message,created_time,from",
	Limit:         &limit,
	IncludeHidden: &includeHidden,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPages

Lista todas as Páginas do Facebook administradas pela conta conectada percorrendo páginas de cursor automaticamente, sem expor tokens de acesso nos campos estruturados.

**Quando usar:** Logo após conectar a conta no Composio para mostrar a lista de Páginas disponíveis e escolher qual PageID o sistema vai gerenciar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPages(ctx context.Context, in ListPagesInput) (ListPagesResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Identificador do usuário no Facebook cujas Páginas serão listadas (padrão "me"). |
| `in.Fields` | `string` | Não | Campos opcionais da Graph API separados por vírgula para pedir em cada Página. |
| `in.Limit` | `int64` | Não | Quantidade máxima de Páginas solicitadas em cada página da consulta. |
| `in.After` | `string` | Não | Cursor opcional de continuação obtido em ListPagesResult.NextCursor. |
| `in.MaxPages` | `int` | Não | Limite máximo de páginas de cursor lidas (padrão 10). |
| `in.MaxItems` | `int` | Não | Interrompe novas requisições assim que acumular pelo menos essa quantidade de Páginas, sem descartar itens da última página lida. |

**Retorno:** `(ListPagesResult, error)`. ListPagesResult com as Páginas normalizadas, NextCursor, LogIDs e payloads brutos, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `[]ManagedPage` | Lista de Páginas do Facebook normalizadas sem tokens sensíveis. |
| `NextCursor` | `string` | Cursor para continuar a listagem caso existam mais Páginas. |
| `LogID` | `string` | Identificador do log de execução da última chamada no Composio. |
| `LogIDs` | `[]string` | Todos os identificadores de log do Composio gerados em ordem durante a paginação. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última requisição; trate como dado sensível por poder conter tokens da Meta. |
| `PageRaw` | `[]json.RawMessage` | Payloads JSON brutos de cada página lida; podem conter tokens de Página da Meta e não devem ser gravados em log. |

**Erros para tratar:**

- `ErrCursorLoop`: A Meta repetiu um cursor de paginação já visitado; as Páginas coletadas antes do laço são preservadas.
- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, err := client.ListPages(ctx, facebook.ListPagesInput{
	Limit:    25,
	MaxPages: 3,
})
if err != nil {
	return err
}
fmt.Println(len(res.Pages), res.NextCursor)
```

### Client.ListPermissions

Verifica a lista de permissões concedidas ou recusadas pela conta conectada no Facebook, mostrando o que a integração tem autorização para fazer.

**Quando usar:** Durante o diagnóstico de falhas de acesso para confirmar se a conta liberou permissões como gestão de Página, mensagens ou anúncios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPermissions(ctx context.Context, in ListPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Status` | `string` | Não | Status da permissão desejado na filtragem, como "granted" ou "declined". |
| `in.Permission` | `string` | Não | Nome específico de uma permissão para filtrar, como "email" ou "business_management". |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com cada permissão e seu status atual, mais a resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ListPermissions(ctx, facebook.ListPermissionsParams{
	Status: "granted",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPublishedPagePosts

Lista apenas as publicações oficiais da própria Página que já foram ao ar, separando o conteúdo publicado de rascunhos e posts de visitantes.

**Quando usar:** Ao montar o histórico editorial da loja ou sincronizar as postagens recentes do Facebook com relatórios internos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPublishedPagePosts(ctx context.Context, in ListPublishedPagePostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.With` | `string` | Não | Filtro opcional para limitar o retorno a posts ligados a uma localização. |
| `in.After` | `string` | Não | Cursor de continuação para a próxima página de posts publicados. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de posts publicados por página (de 1 a 100). |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos de cada post publicado separados por vírgula. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.ShowExpired` | `*bool` | Não | Quando verdadeiro, inclui publicações já expiradas. |
| `in.IncludeHidden` | `*bool` | Não | Quando verdadeiro, inclui posts publicados que foram ocultados da linha do tempo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Envelope ToolResult com os posts já publicados na Página, o ponteiro de resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(25)
showExpired := false
res, _, err := client.ListPublishedPagePosts(ctx, facebook.ListPublishedPagePostsParams{
	PageID:      "100000000000001",
	Fields:      "id,message,created_time,permalink_url",
	Limit:       &limit,
	ShowExpired: &showExpired,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListVideoCaptions

Consulta as faixas de legenda cadastradas em um vídeo da Página, permitindo conferir idiomas disponíveis e se a legenda padrão já está ativa.

**Quando usar:** Antes de impulsionar um vídeo ou ao conferir acessibilidade para clientes que assistem no celular sem som.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListVideoCaptions(ctx context.Context, in ListVideoCaptionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar à próxima página de legendas. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de faixas de legenda por página (de 1 a 100). |
| `in.Before` | `string` | Não | Cursor para retornar à página anterior. |
| `in.Fields` | `string` | Não | Campos de legenda separados por vírgula a retornar pela Meta. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página dona do vídeo. |
| `in.VideoID` | `string` | Sim | Identificador numérico obrigatório do vídeo cujas legendas serão listadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult com as faixas de legenda do vídeo, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListVideoCaptions(ctx, facebook.ListVideoCaptionsParams{
	PageID:  "100000000000001",
	VideoID: "987654321098765",
	Fields:  "locale,locale_name,is_default,is_auto_generated",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListVideoTags

Lê as marcações de pessoas ou contas presentes em um vídeo da Página para conferir quem aparece vinculado àquele conteúdo.

**Quando usar:** Ao revisar vídeos feitos em parceria com fornecedores, influenciadores ou clientes antes de reaproveitar a gravação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListVideoTags(ctx context.Context, in ListVideoTagsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de continuação obtido na página anterior. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de marcações pedida por página (de 1 a 100). |
| `in.Fields` | `string` | Não | Campos das marcações separados por vírgula, como id e name. |
| `in.VideoID` | `string` | Sim | Identificador obrigatório do vídeo cujas marcações serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo os registros de marcações do vídeo, acompanhado da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(20)
res, _, err := client.ListVideoTags(ctx, facebook.ListVideoTagsParams{
	VideoID: "987654321098765",
	Fields:  "id,name",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListVideoThumbnails

Lista as opções de capa disponíveis para um vídeo da Página, mostrando qual miniatura está escolhida como imagem principal.

**Quando usar:** Para inspecionar os quadros gerados automaticamente pelo Facebook e escolher o identificador certo antes de trocar a capa do vídeo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListVideoThumbnails(ctx context.Context, in ListVideoThumbnailsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor para avançar à próxima página de miniaturas. |
| `in.Limit` | `*int64` | Não | Número máximo de miniaturas solicitado por página. |
| `in.Before` | `string` | Não | Cursor para voltar à página anterior. |
| `in.Fields` | `string` | Não | Campos das miniaturas separados por vírgula a incluir no retorno. |
| `in.VideoID` | `string` | Sim | Identificador obrigatório do vídeo no Facebook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estrutura ToolResult com a coleção de miniaturas e URLs de prévia, mais resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.ListVideoThumbnails(ctx, facebook.ListVideoThumbnailsParams{
	VideoID: "987654321098765",
	Fields:  "id,uri,is_preferred,height,width",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.MarkMessageSeen

Sinaliza ao cliente no Messenger que a Página abriu e leu a última mensagem enviada na conversa.

**Quando usar:** Assim que um atendente abre o chamado no sistema ou o fluxo automático recebe o recado, dando retorno imediato de visualização ao comprador.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MarkMessageSeen(ctx context.Context, in MarkMessageSeenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página que atende no Messenger. |
| `in.RecipientID` | `string` | Sim | Identificador PSID obrigatório do cliente cuja mensagem será marcada como vista. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando o envio do recibo de leitura no Messenger, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.MarkMessageSeen(ctx, facebook.MarkMessageSeenParams{
	PageID:      "100000000000001",
	RecipientID: "2468135790123456",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PageMetricsSummary

Coleta as métricas de desempenho da Página e, quando PostIDs é informado, busca também as métricas de cada post em sequência preservando dados parciais se algum falhar.

**Quando usar:** Para gerar relatórios consolidados semanais ou mensais da Página e dos posts de uma campanha em uma única chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PageMetricsSummary(ctx context.Context, in PageMetricsSummaryInput) (PageMetricsSummaryResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook. |
| `in.Metrics` | `string` | Não | Lista separada por vírgulas dos nomes das métricas da Página. |
| `in.Period` | `string` | Não | Período de agregação das métricas da Página, como "day" ou "week". |
| `in.Since` | `string` | Não | Início opcional do intervalo consultado (timestamp Unix ou ISO 8601). |
| `in.Until` | `string` | Não | Fim opcional do intervalo consultado (timestamp Unix ou ISO 8601). |
| `in.PostIDs` | `[]string` | Não | Lista opcional de identificadores de posts para buscar métricas individuais de cada um. |
| `in.PostMetrics` | `string` | Não | Lista opcional separada por vírgulas de métricas por post (exige PostIDs). |
| `in.PostPeriod` | `string` | Não | Período de agregação das métricas de cada post (exige PostIDs). |

**Retorno:** `(PageMetricsSummaryResult, error)`. PageMetricsSummaryResult com séries decodificadas da Página, mapa de séries por post, FailedPostID e logs, além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PageMetrics` | `[]MetricSeries` | Séries decodificadas de métricas no nível da Página. |
| `PostMetrics` | `map[string][]MetricSeries` | Mapa que associa cada PostID às suas séries decodificadas de métricas. |
| `PageRaw` | `json.RawMessage` | Payload JSON bruto devolvido pela consulta de métricas da Página. |
| `PostRaw` | `map[string]json.RawMessage` | Mapa com o JSON bruto retornado para cada PostID (inclusive o que falhou). |
| `FailedPostID` | `string` | Identificador do post que falhou no meio do lote, mantendo intactos os dados já coletados antes dele. |
| `LogID` | `string` | Identificador do log da última chamada no Composio. |
| `LogIDs` | `[]string` | Lista ordenada de todos os logs do Composio gerados pela coleta. |
| `Raw` | `json.RawMessage` | Payload JSON bruto da última chamada executada. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, err := client.PageMetricsSummary(ctx, facebook.PageMetricsSummaryInput{
	PageID:  "100000000000001",
	Metrics: "page_follows,page_post_engagements",
	Period:  "day",
})
if err != nil {
	return err
}
fmt.Println(len(res.PageMetrics), res.LogID)
```

### Client.PassMessengerThreadControl

Entrega o comando de uma conversa no bate-papo da Página para outro aplicativo ou diretamente para a caixa de entrada humana, encerrando a vez do robô atual.

**Quando usar:** Quando o atendimento automático termina a triagem inicial ou o cliente pede para falar com um vendedor humano na caixa de entrada da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PassMessengerThreadControl(ctx context.Context, in PassMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página (não aceita "me"). |
| `in.Metadata` | `string` | Não | Texto opcional com contexto do atendimento entregue ao próximo responsável pela conversa. |
| `in.Recipient` | `json.RawMessage` | Sim | Objeto JSON obrigatório contendo o PSID do cliente no campo id. |
| `in.TargetAppID` | `string` | Não | Identificador do aplicativo de destino que assumirá o atendimento, como a caixa de entrada da Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com a confirmação da transferência da conversa, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.PassMessengerThreadControl(ctx, facebook.PassMessengerThreadControlParams{
	PageID:      "100000000000001",
	Recipient:   json.RawMessage(`{"id":"2468135790123456"}`),
	TargetAppID: "263902037430900",
	Metadata:    "Cliente solicitou atendimento humano sobre troca de pedido",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PublishPagePhotoStory

Coloca no ar imediatamente, como story público da Página por 24 horas, uma foto já enviada como rascunho. Todos os seguidores e visitantes da Página passam a ver esse story assim que a chamada conclui.

**Quando usar:** Depois de subir a imagem da promoção do dia sem publicar, no momento exato em que ela precisa aparecer nos stories da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishPagePhotoStory(ctx context.Context, in PublishPagePhotoStoryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.PhotoID` | `string` | Sim | Identificador obrigatório de uma foto ainda não publicada pertencente à Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Envelope ToolResult com o identificador do story publicado na Página, o ponteiro de resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.PublishPagePhotoStory(ctx, facebook.PublishPagePhotoStoryParams{
	PageID:  "100000000000001",
	PhotoID: "112233445566778",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PublishPageReel

Envia um vídeo curto para a Página e define se ele vai ao ar imediatamente para o público, fica agendado para uma data futura ou permanece salvo em rascunho. Quando publicado, o Reel aparece na aba de Reels e no Feed dos seguidores, respeitando restrições de audiência se informadas.

**Quando usar:** Para lançar demonstrações rápidas de produtos, novidades da vitrine ou campanhas em vídeo vertical diretamente na Página da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishPageReel(ctx context.Context, in PublishPageReelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Place` | `string` | Não | Identificador opcional da Página de local físico associada ao Reel. |
| `in.Title` | `string` | Não | Título opcional aplicado ao Reel. |
| `in.Video` | `json.RawMessage` | Não | Arquivo local de vídeo enviado diretamente em JSON para o Facebook. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |
| `in.FileURL` | `string` | Não | URL HTTP ou HTTPS pública do arquivo de vídeo do Reel. |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON opcional com restrições de audiência que limitam quem pode ver o Reel. |
| `in.Description` | `string` | Não | Legenda opcional aplicada ao Reel no momento da finalização. |
| `in.VideoState` | `string` | Não | Estado final desejado: "DRAFT" salva em rascunho, "SCHEDULED" agenda e "PUBLISHED" publica para o público. |
| `in.FeedTargeting` | `json.RawMessage` | Não | Objeto JSON opcional com preferências de distribuição no Feed; pessoas fora desse recorte ainda podem assistir ao Reel. |
| `in.IsAiGenerated` | `*bool` | Não | Informa se o vídeo do Reel foi produzido com inteligência artificial. |
| `in.ScheduledPublishTime` | `*int64` | Não | Timestamp Unix opcional com o horário futuro em que o Reel agendado entrará no ar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult com os dados e identificador do Reel criado na Meta, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
aiGenerated := false
res, _, err := client.PublishPageReel(ctx, facebook.PublishPageReelParams{
	PageID:        "100000000000001",
	FileURL:       "https://cdn.example.com/videos/lancamento-verao.mp4",
	Title:         "Nova colecao na vitrine",
	Description:   "Confira as cores que chegaram hoje na loja.",
	VideoState:    "PUBLISHED",
	IsAiGenerated: &aiGenerated,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PublishPost

Publica, salva como rascunho ou agenda um post de texto, link, foto única ou várias fotos na Página do Facebook. Quando publicado, aparece imediatamente no feed da Página para os seguidores.

**Quando usar:** Como caminho principal para publicar conteúdo na Página com validação prévia de regras de agendamento e extração automática de PostID e PhotoID.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishPost(ctx context.Context, in PublishPostInput) (PublishPostResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página do Facebook onde o post será criado. |
| `in.Message` | `string` | Não | Texto principal da publicação ou legenda da foto, enviado sem aparar espaços. |
| `in.Link` | `string` | Não | URL opcional anexada a um post de texto; não pode ser combinada com fotos. |
| `in.PhotoURL` | `string` | Não | URL HTTPS pública de uma única foto para publicação simples. |
| `in.PhotoURLs` | `[]string` | Não | Lista de URLs HTTPS públicas para publicar várias fotos juntas (não aceita agendamento). |
| `in.ScheduledAt` | `*time.Time` | Não | Horário futuro opcional em UTC para agendar posts de texto (mínimo 10 min à frente) ou de foto única. |
| `in.Published` | `*bool` | Não | Controla se o post vai ao ar na hora (true) ou fica salvo como rascunho não publicado (false) quando ScheduledAt está vazio. |

**Retorno:** `(PublishPostResult, error)`. PublishPostResult contendo PostID, PhotoID, ScheduledAt e LogID, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PostID` | `string` | Identificador da publicação criada na Página do Facebook. |
| `PhotoID` | `string` | Identificador da foto criada quando a publicação usa PhotoURL. |
| `ScheduledAt` | `*time.Time` | Horário agendado em UTC quando a publicação foi programada para o futuro. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto original devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrScheduleOutOfRange`: A data em ScheduledAt está fora da janela futura exigida pela Meta.
- `ErrPublishResultUncertain`: A chamada concluiu sem retornar PostID nem PhotoID; confira a Página antes de tentar de novo.
- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, err := client.PublishPost(ctx, facebook.PublishPostInput{
	PageID:  "100000000000001",
	Message: "Abrimos a loja hoje com descontos especiais de fim de semana!",
})
if err != nil {
	return err
}
fmt.Println(res.PostID)
```

### Client.PublishScheduledPost

Antecipa um post que estava agendado ou guardado em rascunho e o coloca no ar na mesma hora na Página. Assim que a chamada conclui, o conteúdo fica visível no feed para seguidores e visitantes.

**Quando usar:** Quando uma promoção ou aviso precisa sair antes do horário programado sem recriar o texto e as imagens do zero.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishScheduledPost(ctx context.Context, in PublishScheduledPostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.PostID` | `string` | Sim | Identificador obrigatório do post agendado ou rascunho que irá ao ar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a publicação imediata do post na Página, acompanhado da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.PublishScheduledPost(ctx, facebook.PublishScheduledPostParams{
	PageID: "100000000000001",
	PostID: "100000000000001_100000000000112",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RefreshURLScrape

Pede ao Facebook para visitar de novo um endereço do seu site e atualizar o título, a descrição e a imagem exibidos na prévia de links compartilhados.

**Quando usar:** Logo após trocar a foto de capa ou o texto de uma página de produto na loja virtual para evitar que o Facebook continue mostrando a prévia antiga.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RefreshURLScrape(ctx context.Context, in RefreshURLScrapeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.URL` | `string` | Sim | Endereço HTTP ou HTTPS público cuja prévia (título, imagem e descrição) deve ser recarregada. |
| `in.Fields` | `string` | Não | Campos opcionais de metadados da URL separados por vírgula a devolver após a atualização. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estrutura ToolResult com os metadados recém-lidos da URL, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.RefreshURLScrape(ctx, facebook.RefreshURLScrapeParams{
	URL:    "https://example.com/produtos/bolsa-couro",
	Fields: "id,og_object{title,description,updated_time}",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ReleaseMessengerThreadControl

Devolve o comando de uma conversa no bate-papo para o aplicativo principal configurado na Página, encerrando a atuação temporária do aplicativo secundário.

**Quando usar:** Ao finalizar um atendimento especializado ou suporte humano em um app secundário para que o robô principal volte a receber as próximas mensagens do cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReleaseMessengerThreadControl(ctx context.Context, in ReleaseMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página (não aceita "me"). |
| `in.Recipient` | `json.RawMessage` | Sim | Objeto JSON obrigatório com o PSID do cliente no campo id. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a devolução da conversa ao receptor principal, além da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ReleaseMessengerThreadControl(ctx, facebook.ReleaseMessengerThreadControlParams{
	PageID:    "100000000000001",
	Recipient: json.RawMessage(`{"id":"2468135790123456"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.RemovePageLocation

Desvincula uma ou mais páginas de unidades físicas da Página matriz da rede, removendo a associação entre a loja principal e aquelas filiais.

**Quando usar:** Quando uma filial encerra as atividades ou deixa de fazer parte da estrutura de endereços ligada à Página principal da marca.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemovePageLocation(ctx context.Context, in RemovePageLocationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página matriz administrada. |
| `in.StoreNumbers` | `[]string` | Sim | Lista obrigatória com os códigos internos das lojas correspondentes às unidades removidas. |
| `in.LocationPageIDs` | `[]string` | Sim | Lista obrigatória com os identificadores das Páginas filhas de localização a desvincular. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com a confirmação da desvinculação das lojas, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.RemovePageLocation(ctx, facebook.RemovePageLocationParams{
	PageID:          "100000000000001",
	StoreNumbers:    []string{"104"},
	LocationPageIDs: []string{"100000000000104"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RemovePageTask

Retira de um colaborador as tarefas e permissões que ele tinha para gerenciar a Página, revogando o acesso operacional imediatamente.

**Quando usar:** Quando um funcionário, freelancer ou agência deixa de atender a loja e precisa perder o acesso administrativo à Página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemovePageTask(ctx context.Context, in RemovePageTaskParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.User` | `string` | Sim | Identificador ou nome de usuário obrigatório do colaborador cujo acesso será revogado. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Envelope ToolResult indicando a remoção do colaborador na Página, mais a resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.RemovePageTask(ctx, facebook.RemovePageTaskParams{
	PageID: "100000000000001",
	User:   "900123456789012",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ReplyComment

Publica um comentário público em uma postagem da Página ou responde diretamente a um comentário existente com texto e anexo opcional.

**Quando usar:** Para responder dúvidas de clientes nos comentários da Página já recebendo o CommentID validado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplyComment(ctx context.Context, in ReplyCommentInput) (ReplyCommentResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório do post ou do comentário que receberá a resposta. |
| `in.Message` | `string` | Sim | Texto obrigatório do comentário ou resposta, enviado sem aparar espaços. |
| `in.AttachmentID` | `string` | Não | Identificador opcional de uma foto não publicada já enviada para anexar ao comentário. |
| `in.AttachmentURL` | `string` | Não | URL pública opcional de uma imagem para anexar ao comentário. |
| `in.AttachmentShareURL` | `string` | Não | URL opcional de um GIF para anexar ao comentário. |

**Retorno:** `(ReplyCommentResult, error)`. ReplyCommentResult com CommentID, LogID e Raw, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CommentID` | `string` | Identificador único do comentário recém-criado no Facebook. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrCommentResultUncertain`: A chamada terminou sem devolver o identificador do comentário; verifique o post antes de reenviar.
- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, err := client.ReplyComment(ctx, facebook.ReplyCommentInput{
	PageID:   "100000000000001",
	ObjectID: "100000000000001_99001",
	Message:  "Oi! Temos entrega para toda a cidade, te mandei o link no Messenger.",
})
if err != nil {
	return err
}
fmt.Println(res.CommentID)
```

### Client.RequestMessengerThreadControl

Envia um pedido formal ao aplicativo ou caixa de entrada que hoje comanda a conversa no bate-papo para que ele transfira o atendimento de volta.

**Quando usar:** Quando um sistema de suporte ou robô secundário precisa assumir um diálogo que está sob posse de outro aplicativo, sem tomar o controle à força.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RequestMessengerThreadControl(ctx context.Context, in RequestMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página (não aceita "me"). |
| `in.Metadata` | `string` | Não | Texto opcional com o motivo do pedido ou contexto enviado ao responsável atual da conversa. |
| `in.Recipient` | `json.RawMessage` | Sim | Objeto JSON obrigatório com o PSID do cliente no campo id. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult registrando o envio da solicitação de controle da conversa, a resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.RequestMessengerThreadControl(ctx, facebook.RequestMessengerThreadControlParams{
	PageID:    "100000000000001",
	Recipient: json.RawMessage(`{"id":"2468135790123456"}`),
	Metadata:  "Retomando fluxo de acompanhamento de entrega",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ReschedulePost

Altera a data e a hora em que um post já agendado será publicado na Página. O conteúdo continua oculto para o público até o novo horário escolhido e só aparece no feed quando esse momento chegar.

**Quando usar:** Ao reorganizar o calendário de campanhas da loja, adiando ou antecipando o lançamento de uma oferta sem perder o post já preparado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReschedulePost(ctx context.Context, in ReschedulePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona da publicação. |
| `in.PostID` | `string` | Sim | Identificador obrigatório do post agendado que mudará de horário. |
| `in.ScheduledPublishTime` | `int64` | Sim | Novo timestamp Unix obrigatório indicando quando o post deverá entrar no ar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando o novo agendamento gravado na Meta, o ponteiro de resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ReschedulePost(ctx, facebook.ReschedulePostParams{
	PageID:               "100000000000001",
	PostID:               "100000000000001_100000000000112",
	ScheduledPublishTime: time.Now().Add(48 * time.Hour).Unix(),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RescheduleScheduledPost

Altera a data e a hora de um post já agendado na Página depois de confirmar que o novo horário está entre 10 minutos e 6 meses no futuro.

**Quando usar:** Quando o calendário editorial muda e você precisa mover um post programado sem apagar nem recriar a publicação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RescheduleScheduledPost(ctx context.Context, in RescheduleScheduledPostInput) (RescheduleScheduledPostResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Não | Identificador numérico opcional da Página dona do post agendado. |
| `in.PostID` | `string` | Sim | Identificador obrigatório da publicação agendada. |
| `in.ScheduledAt` | `time.Time` | Não | Nova data e hora obrigatórias em UTC entre 10 minutos e 6 meses no futuro. |

**Retorno:** `(RescheduleScheduledPostResult, error)`. RescheduleScheduledPostResult com PostID, novo ScheduledAt em UTC e LogID, além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PostID` | `string` | Identificador da publicação cujo horário foi alterado. |
| `ScheduledAt` | `time.Time` | Novo horário agendado em UTC gravado no Facebook. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrScheduleOutOfRange`: O novo horário está antes de 10 minutos ou além de 6 meses a partir de agora.
- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
novoHorario := time.Now().UTC().Add(48 * time.Hour)
res, err := client.RescheduleScheduledPost(ctx, facebook.RescheduleScheduledPostInput{
	PageID:      "100000000000001",
	PostID:      "100000000000001_99002",
	ScheduledAt: novoHorario,
})
if err != nil {
	return err
}
fmt.Println(res.PostID, res.ScheduledAt)
```

### Client.SearchAdTargetingOptions

Pesquisa interesses, comportamentos, cargos e categorias de audiência disponíveis na Meta para planejar a segmentação de campanhas. É apenas uma consulta de planejamento e não cria anúncios nem gasta verba.

**Quando usar:** Na fase de planejamento de público de uma campanha, para descobrir os identificadores oficiais de interesses antes de montar um conjunto de anúncios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchAdTargetingOptions(ctx context.Context, in SearchAdTargetingOptionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Type` | `string` | Sim | Categoria obrigatória da pesquisa de segmentação na Meta, como "adinterest" ou "adgeolocation". |
| `in.After` | `string` | Não | Cursor para carregar a próxima página de sugestões de segmentação. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de opções de segmentação devolvida por página. |
| `in.Query` | `string` | Sim | Texto obrigatório de busca enviado à Meta para encontrar opções compatíveis. |
| `in.RegionID` | `string` | Não | Identificador de região usado para restringir buscas geográficas. |
| `in.CountryCode` | `string` | Não | Código ISO de país usado para restringir resultados em buscas geográficas. |
| `in.LocationTypes` | `[]string` | Não | Tipos de resultado geográfico aceitos quando a busca envolve regiões. |
| `in.MatchCountryCode` | `*bool` | Não | Quando verdadeiro em buscas geográficas, compara o termo também com códigos de país. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estrutura ToolResult com a lista de opções de público compatíveis e seus identificadores, mais resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.SearchAdTargetingOptions(ctx, facebook.SearchAdTargetingOptionsParams{
	Type:  "adinterest",
	Query: "moda feminina",
	Limit: &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SearchGeographicTargetingLocations

Busca países, estados, cidades e regiões aceitos pela Meta para definir onde um anúncio será exibido. Serve somente para pesquisar locais no planejamento de público e não gasta verba.

**Quando usar:** Ao planejar campanhas locais da loja física ou entregas regionais, para obter as chaves geográficas exatas de cada cidade ou estado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchGeographicTargetingLocations(ctx context.Context, in SearchGeographicTargetingLocationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.After` | `string` | Não | Cursor de avanço para a próxima página de localidades. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de localidades retornada por chamada (de 1 a 1000). |
| `in.Query` | `string` | Sim | Prefixo obrigatório de texto usado para autocompletar nomes de locais. |
| `in.Before` | `string` | Não | Cursor de retorno para a página anterior de localidades. |
| `in.RegionID` | `string` | Não | Identificador de estado ou região da Meta para estreitar os resultados. |
| `in.CountryCode` | `string` | Não | Código ISO de país para limitar a busca geográfica, como "BR". |
| `in.LocationTypes` | `[]string` | Não | Categorias geográficas incluídas na busca, como "city", "region" ou "country". |
| `in.MatchCountryCode` | `*bool` | Não | Quando verdadeiro, compara o termo digitado com códigos de país em vez de nomes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com as localidades encontradas e suas chaves de segmentação, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.SearchGeographicTargetingLocations(ctx, facebook.SearchGeographicTargetingLocationsParams{
	Query:         "Curitiba",
	CountryCode:   "BR",
	LocationTypes: []string{"city"},
	Limit:         &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SearchPages

Pesquisa Páginas públicas no Facebook a partir de um nome comercial, marca ou tema para localizar seus identificadores e dados básicos.

**Quando usar:** Quando você precisa descobrir o identificador de uma Página parceira, de um local físico ou de uma marca antes de mencioná-la ou consultá-la.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchPages(ctx context.Context, in SearchPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Limit` | `*int64` | Não | Quantidade máxima opcional de Páginas devolvidas na busca (até 100). |
| `in.Query` | `string` | Sim | Termo obrigatório de pesquisa, como o nome de um negócio, marca ou assunto. |
| `in.Fields` | `string` | Não | Lista opcional de campos da Página separados por vírgula que a Meta deve incluir em cada resultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult com as Páginas encontradas na busca, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limit := int64(10)
res, _, err := client.SearchPages(ctx, facebook.SearchPagesParams{
	Query:  "Padaria Aurora",
	Fields: "id,name,category",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SendMediaMessage

Entrega uma imagem, vídeo, áudio ou arquivo diretamente ao cliente na conversa do Messenger da Página.

**Quando usar:** Para mandar catálogo em PDF, foto de produto, comprovante ou áudio de atendimento pelo chat do Messenger.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendMediaMessage(ctx context.Context, in SendMediaMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Tag` | `string` | Não | Etiqueta obrigatória somente quando MessagingType for MESSAGE_TAG. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página que envia o anexo. |
| `in.MediaURL` | `string` | Sim | Endereço público obrigatório de onde a Meta baixa o arquivo para entregar no chat. |
| `in.MediaType` | `string` | Sim | Categoria obrigatória do arquivo enviado: image, video, audio ou file. |
| `in.IsReusable` | `*bool` | Não | Indica se o anexo pode ser guardado pela Meta para reaproveitar em envios posteriores. |
| `in.RecipientID` | `string` | Sim | Identificador do cliente (PSID ou ID de usuário) que vai receber a mídia no Messenger. |
| `in.MessagingType` | `string` | Não | Classificação do envio conforme a política do Messenger: RESPONSE, UPDATE ou MESSAGE_TAG. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo a confirmação de entrega da mídia e o LogID, acompanhado do ponteiro *composio.Response e do erro de execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
reusable := true
res, _, err := client.SendMediaMessage(ctx, facebook.SendMediaMessageParams{
	PageID:        "100000000000001",
	RecipientID:   "2500000000000001",
	MediaType:     "image",
	MediaURL:      "https://cdn.example.com/produtos/bolsa-verao.jpg",
	MessagingType: "RESPONSE",
	IsReusable:    &reusable,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendMessage

Entrega uma mensagem de texto diretamente ao cliente no Messenger em nome da Página do Facebook.

**Quando usar:** Ao responder dúvidas de compra, confirmar pedidos ou enviar atualizações diretas no chat da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendMessage(ctx context.Context, in SendMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Tag` | `string` | Não | Etiqueta exigida apenas quando MessagingType for MESSAGE_TAG. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página remetente, sem usar nome de usuário. |
| `in.MessageText` | `string` | Sim | Conteúdo textual obrigatório entregue na conversa do cliente. |
| `in.RecipientID` | `string` | Sim | Identificador numérico obrigatório do destinatário (PSID), sem usar nome de exibição. |
| `in.MessagingType` | `string` | Não | Categoria da mensagem segundo as regras do Messenger: RESPONSE, UPDATE ou MESSAGE_TAG. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult com o identificador da mensagem entregue no Messenger, junto com *composio.Response e qualquer falha ocorrida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.SendMessage(ctx, facebook.SendMessageParams{
	PageID:        "100000000000001",
	RecipientID:   "2500000000000001",
	MessageText:   "Oi! Separamos o seu pedido e ele sai para entrega hoje a tarde.",
	MessagingType: "RESPONSE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendMessenger

Envia uma mensagem de texto ou um anexo de mídia (imagem, vídeo, áudio ou arquivo) pela Página do Facebook diretamente para o Messenger de um cliente.

**Quando usar:** Como caminho unificado de atendimento no Messenger sem precisar alternar manualmente entre SendMessage e SendMediaMessage.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendMessenger(ctx context.Context, in SendMessengerInput) (SendMessengerResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página remetente. |
| `in.RecipientID` | `string` | Sim | Identificador PSID obrigatório do destinatário no Messenger. |
| `in.Text` | `string` | Não | Corpo da mensagem de texto enviado sem aparar espaços; não pode ser combinado com MediaURL. |
| `in.MediaURL` | `string` | Não | URL HTTPS pública do arquivo enviado; não pode ser combinada com Text. |
| `in.MediaType` | `string` | Não | Tipo de mídia quando MediaURL é informado: "image", "video", "audio" ou "file". |
| `in.IsReusable` | `*bool` | Não | Quando verdadeiro com MediaURL, permite reutilizar o anexo enviado em mensagens futuras. |
| `in.MessagingType` | `string` | Não | Categoria de envio aceita pela Meta, como "RESPONSE", "UPDATE" ou "MESSAGE_TAG". |
| `in.Tag` | `string` | Não | Tag opcional da Meta para envios fora da janela padrão, como "HUMAN_AGENT". |

**Retorno:** `(SendMessengerResult, error)`. SendMessengerResult contendo MessageID, RecipientID e LogID, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `string` | Identificador único da mensagem enviada no Messenger. |
| `RecipientID` | `string` | PSID do destinatário confirmado pela Meta ou pela requisição. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta. |

**Erros para tratar:**

- `ErrMessageResultUncertain`: O envio concluiu sem retornar MessageID; confira a conversa antes de mandar novamente.
- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, err := client.SendMessenger(ctx, facebook.SendMessengerInput{
	PageID:      "100000000000001",
	RecipientID: "2500000000000001",
	Text:        "Seu pedido #1042 já saiu para entrega hoje cedo!",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID)
```

### Client.SetPageProfilePicture

Troca a foto de perfil exibida no topo da Página do Facebook usando uma imagem hospedada em endereço público.

**Quando usar:** Sempre que a loja atualizar o logotipo, lançar uma campanha sazonal ou padronizar a identidade visual da Página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetPageProfilePicture(ctx context.Context, in SetPageProfilePictureParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada pela conta conectada. |
| `in.PictureURL` | `string` | Sim | Endereço HTTP ou HTTPS acessível publicamente contendo a nova foto de perfil. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega ToolResult com o retorno da atualização da imagem de perfil, o ponteiro *composio.Response e eventual erro de chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.SetPageProfilePicture(ctx, facebook.SetPageProfilePictureParams{
	PageID:     "100000000000001",
	PictureURL: "https://cdn.example.com/marca/logo-natal.png",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetVideoThumbnail

Envia uma imagem personalizada e a define como capa de um vídeo já publicado na Página do Facebook.

**Quando usar:** Depois de subir um vídeo da loja e querer substituir o quadro automático por uma capa mais clara e chamativa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetVideoThumbnail(ctx context.Context, in SetVideoThumbnailParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Source` | `json.RawMessage` | Sim | Payload JSON obrigatório com o arquivo de imagem usado como miniatura. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página proprietária do vídeo. |
| `in.VideoID` | `string` | Sim | Identificador numérico obrigatório do vídeo existente na Página. |
| `in.IsPreferred` | `*bool` | Não | Quando verdadeiro, define a imagem enviada como capa principal exibida no player. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece ToolResult confirmando a gravação da miniatura, a resposta HTTP do Composio e erro se houver falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
preferred := true
res, _, err := client.SetVideoThumbnail(ctx, facebook.SetVideoThumbnailParams{
	PageID:      "100000000000001",
	VideoID:     "880000000000012",
	Source:      json.RawMessage(`{"url":"https://cdn.example.com/videos/capa-lancamento.jpg"}`),
	IsPreferred: &preferred,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.StartResumableUpload

Abre uma sessão de envio retomável nos servidores da Meta e devolve o identificador da sessão para a próxima etapa. Primeiro você chama este método declarando nome, tipo e tamanho do arquivo; depois transmite os bytes com UploadResumableFile; só no final usa o identificador resultante em outra ação da Página.

**Quando usar:** Como primeiro passo obrigatório ao preparar arquivos maiores ou envios que precisam continuar do ponto onde pararam em caso de queda de conexão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) StartResumableUpload(ctx context.Context, in StartResumableUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.AppID` | `string` | Sim | Identificador numérico obrigatório do aplicativo na Meta, diferente do ID da Página ou do usuário. |
| `in.FileName` | `string` | Sim | Nome obrigatório do arquivo que será enviado na etapa seguinte. |
| `in.FileType` | `string` | Sim | Tipo MIME obrigatório do arquivo, como image/jpeg ou video/mp4. |
| `in.FileLength` | `int64` | Sim | Tamanho exato do arquivo em bytes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Produz ToolResult trazendo o identificador da sessão de upload retomável, *composio.Response e erro caso a chamada falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.StartResumableUpload(ctx, facebook.StartResumableUploadParams{
	AppID:      "123456789012345",
	FileName:   "catalogo-inverno.jpg",
	FileType:   "image/jpeg",
	FileLength: 452180,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SubscribePageApp

Inscreve o aplicativo conectado para receber notificações automáticas da Página quando chegarem novas mensagens, comentários ou leads.

**Quando usar:** Durante a configuração inicial de uma Página da loja para ativar o recebimento de eventos em tempo real no seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SubscribePageApp(ctx context.Context, in SubscribePageAppParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador explícito e obrigatório da Página administrada. |
| `in.SubscribedFields` | `[]string` | Sim | Lista obrigatória dos eventos de webhook desejados, como feed, messages, leadgen ou conversations. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz ToolResult indicando se a inscrição nos eventos foi aceita, a resposta *composio.Response e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.SubscribePageApp(ctx, facebook.SubscribePageAppParams{
	PageID:           "100000000000001",
	SubscribedFields: []string{"feed", "messages", "leadgen"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.TakeMessengerThreadControl

Puxa imediatamente o controle da conversa de um cliente no Messenger para o aplicativo principal da Página, tirando o atendimento de outro bot ou caixa de entrada secundária.

**Quando usar:** Quando um atendente ou sistema principal precisa retomar o papo com o cliente no Messenger sem deixar o outro aplicativo respondendo junto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) TakeMessengerThreadControl(ctx context.Context, in TakeMessengerThreadControlParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador explícito e obrigatório da Página administrada (não aceita "me"). |
| `in.Metadata` | `string` | Não | Observação opcional repassada ao aplicativo anterior junto ao aviso de troca de controle. |
| `in.Recipient` | `json.RawMessage` | Sim | Objeto JSON obrigatório contendo o identificador PSID do cliente na chave id. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult confirmando a transferência de controle da conversa, mais *composio.Response e o erro retornado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.TakeMessengerThreadControl(ctx, facebook.TakeMessengerThreadControlParams{
	PageID:    "100000000000001",
	Recipient: json.RawMessage(`{"id":"2500000000000001"}`),
	Metadata:  "Atendimento assumido pela equipe da loja",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ToggleTypingIndicator

Mostra ou esconde o indicador de digitando na janela do Messenger do cliente enquanto a Página prepara a resposta.

**Quando usar:** Antes de gerar uma resposta automática mais demorada para avisar o cliente que a loja já está escrevendo, e logo depois para desligar o aviso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ToggleTypingIndicator(ctx context.Context, in ToggleTypingIndicatorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador obrigatório da Página que conversa com o cliente. |
| `in.TypingOn` | `bool` | Sim | Define true para exibir o indicador de digitação e false para escondê-lo. |
| `in.RecipientID` | `string` | Sim | Identificador PSID obrigatório do cliente na conversa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a confirmação da ação no chat, mais *composio.Response e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ToggleTypingIndicator(ctx, facebook.ToggleTypingIndicatorParams{
	PageID:      "100000000000001",
	RecipientID: "2500000000000001",
	TypingOn:    true,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UnblockPageUser

Remove o bloqueio de uma pessoa na Página do Facebook, permitindo que ela volte a comentar, reagir e interagir normalmente.

**Quando usar:** Quando um cliente foi bloqueado por engano ou após resolver um incidente de moderação na Página da loja.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnblockPageUser(ctx context.Context, in UnblockPageUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Asid` | `string` | Não | Identificador numérico do usuário no escopo do aplicativo, como alternativa a User e Psid. |
| `in.Psid` | `string` | Não | Identificador numérico do usuário no escopo da Página, como alternativa a User e Asid. |
| `in.User` | `string` | Não | Identificador numérico individual do usuário ou da Página a desbloquear. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult confirmando a liberação do usuário na Página, a resposta HTTP e erro se ocorrer.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UnblockPageUser(ctx, facebook.UnblockPageUserParams{
	PageID: "100000000000001",
	User:   "2500000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UnlikePostOrComment

Retira a curtida que a Página havia dado anteriormente em uma publicação ou em um comentário.

**Quando usar:** Se a Página curtiu por engano um comentário inadequado ou você precisa reverter uma reação registrada em um post.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnlikePostOrComment(ctx context.Context, in UnlikePostOrCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Não | Identificador opcional da Página dona da publicação ou do comentário. |
| `in.ObjectID` | `string` | Sim | Identificador obrigatório do post ou do comentário do qual a curtida será retirada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega ToolResult com a confirmação de remoção da curtida, além de *composio.Response e erro quando falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UnlikePostOrComment(ctx, facebook.UnlikePostOrCommentParams{
	PageID:   "100000000000001",
	ObjectID: "100000000000001_99001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateComment

Altera o texto de um comentário já publicado na Página e também permite ocultá-lo ou voltar a exibi-lo para os demais visitantes.

**Quando usar:** Para corrigir um preço ou erro de digitação em uma resposta da loja, ou esconder um comentário indesejado sem apagá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Sim | Novo texto obrigatório que substituirá o conteúdo anterior do comentário. |
| `in.PageID` | `string` | Não | Identificador opcional da Página proprietária do comentário. |
| `in.IsHidden` | `*bool` | Não | Quando informado, oculta (true) ou volta a exibir (false) o comentário para outros visitantes. |
| `in.CommentID` | `string` | Sim | Identificador obrigatório do comentário que será modificado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece ToolResult confirmando a edição do comentário, o objeto *composio.Response e eventual falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
hidden := false
res, _, err := client.UpdateComment(ctx, facebook.UpdateCommentParams{
	PageID:    "100000000000001",
	CommentID: "99001_450012",
	Message:   "Corrigindo: a promocao vale ate sabado as 18h!",
	IsHidden:  &hidden,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateMessengerProfile

Atualiza a tela de entrada e os atalhos fixos do Messenger da Página, mudando mensagem de boas-vindas, botão Começar, perguntas prontas, menu persistente e domínios liberados.

**Quando usar:** Ao montar ou renovar a recepção automática do Messenger da loja para guiar quem abre a conversa pela primeira vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateMessengerProfile(ctx context.Context, in UpdateMessengerProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageID` | `string` | Sim | Identificador explícito e obrigatório da Página administrada. |
| `in.Commands` | `[]json.RawMessage` | Não | Lista opcional de comandos exibidos no menu de atalhos do bot. |
| `in.Greeting` | `[]json.RawMessage` | Não | Mensagens de boas-vindas por idioma mostradas antes da primeira conversa. |
| `in.GetStarted` | `json.RawMessage` | Não | Objeto JSON do botão Começar com o payload enviado quando o cliente inicia o chat. |
| `in.IceBreakers` | `[]json.RawMessage` | Não | Perguntas prontas sugeridas ao cliente ao abrir o Messenger pela primeira vez. |
| `in.PersistentMenu` | `[]json.RawMessage` | Não | Menu fixo exibido na parte inferior da conversa com botões de ação. |
| `in.AccountLinkingURL` | `string` | Não | Endereço HTTPS usado para autenticar e vincular contas de clientes pelo Messenger. |
| `in.WhitelistedDomains` | `[]string` | Não | Domínios liberados para extensões do Messenger e plugins integrados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Produz ToolResult confirmando a gravação do perfil do Messenger, junto de *composio.Response e erro de validação ou rede.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdateMessengerProfile(ctx, facebook.UpdateMessengerProfileParams{
	PageID:             "100000000000001",
	GetStarted:         json.RawMessage(`{"payload":"INICIAR_ATENDIMENTO"}`),
	Greeting:           []json.RawMessage{json.RawMessage(`{"locale":"default","text":"Ola! Como podemos ajudar hoje?"}`)},
	WhitelistedDomains: []string{"https://example.com"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePageConfiguration

Grava uma única opção técnica de configuração diretamente na Página do Facebook; este método está marcado como obsoleto no toolkit, então prefira UpdatePageSettings para dados da Página.

**Quando usar:** Somente ao manter integrações antigas que alteram uma configuração isolada da Página ainda não coberta por UpdatePageSettings.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePageConfiguration(ctx context.Context, in UpdatePageConfigurationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Option` | `json.RawMessage` | Sim | Objeto JSON obrigatório contendo exatamente uma configuração documentada e seu novo valor. |
| `in.PageID` | `string` | Sim | Identificador explícito e obrigatório da Página administrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz ToolResult confirmando a mudança da opção informada, a resposta HTTP bruta e o status de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdatePageConfiguration(ctx, facebook.UpdatePageConfigurationParams{
	PageID: "100000000000001",
	Option: json.RawMessage(`{"setting":"USERS_CAN_POST","value":true}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePageSettings

Atualiza as informações públicas da aba Sobre da Página do Facebook, alterando telefone, site, e-mails, resumo e descrição visíveis aos clientes.

**Quando usar:** Quando a loja troca de número de telefone, muda o endereço do site ou atualiza o texto de apresentação no Facebook.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePageSettings(ctx context.Context, in UpdatePageSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.About` | `string` | Não | Texto curto de apresentação exibido no resumo da Página. |
| `in.Phone` | `string` | Não | Telefone comercial exibido na Página. |
| `in.Emails` | `[]string` | Não | Lista de endereços de e-mail públicos de contato da empresa. |
| `in.PageID` | `string` | Sim | Identificador obrigatório da Página que terá os dados atualizados. |
| `in.Website` | `string` | Não | Endereço oficial do site da empresa. |
| `in.Description` | `string` | Não | Descrição detalhada sobre o negócio, produtos ou serviços da Página. |
| `in.GeneralInfo` | `string` | Não | Informações gerais adicionais mostradas aos visitantes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve ToolResult indicando que os dados da Página foram salvos, *composio.Response e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdatePageSettings(ctx, facebook.UpdatePageSettingsParams{
	PageID:      "100000000000001",
	About:       "Moda feminina com envio para todo o Brasil.",
	Phone:       "+55 11 99999-0000",
	Emails:      []string{"contato@example.com"},
	Website:     "https://example.com",
	Description: "Loja aberta de segunda a sabado com novidades toda semana.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePost

Edita o texto e os metadados de uma publicação que já está no ar na Página do Facebook, atualizando imediatamente o conteúdo visto pelos seguidores.

**Quando usar:** Para corrigir um horário, ajustar um link no texto ou completar uma oferta em um post já publicado sem perder curtidas nem comentários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePost(ctx context.Context, in UpdatePostParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Message` | `string` | Não | Novo texto da publicação que substituirá o texto atual. |
| `in.PageID` | `string` | Não | Identificador opcional da Página dona da publicação. |
| `in.PostID` | `string` | Sim | Identificador obrigatório do post que será editado. |
| `in.OgPhrase` | `string` | Não | Frase opcional de contexto Open Graph. |
| `in.OgIconID` | `string` | Não | Identificador opcional do ícone Open Graph associado ao post. |
| `in.OgObjectID` | `string` | Não | Identificador opcional do objeto Open Graph vinculado. |
| `in.OgActionTypeID` | `string` | Não | Identificador opcional do tipo de ação Open Graph. |
| `in.OgSuggestionMechanism` | `string` | Não | Mecanismo opcional de sugestão Open Graph. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a confirmação da atualização do post, seguido de *composio.Response e erro na operação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdatePost(ctx, facebook.UpdatePostParams{
	PageID:  "100000000000001",
	PostID:  "100000000000001_99002",
	Message: "Colecao nova disponivel na loja e em https://example.com/novidades.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadAlbumPhoto

Envia uma foto para um álbum específico da Página do Facebook; por padrão ela vai ao ar imediatamente no álbum, mas você pode mantê-la não publicada para usar depois ou ocultar a história automática no Feed.

**Quando usar:** Para organizar fotos de catálogos, coleções ou eventos dentro de um álbum próprio da loja sem misturar tudo em posts soltos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadAlbumPhoto(ctx context.Context, in UploadAlbumPhotoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Qn` | `string` | Não | Identificador interno de fluxo de envio de fotos (waterfall). |
| `in.URL` | `string` | Não | Endereço público de uma imagem que o Facebook pode baixar, como alternativa a Source. |
| `in.Tags` | `[]json.RawMessage` | Não | Lista JSON de marcações aplicadas sobre a foto. |
| `in.Place` | `string` | Não | Identificador da Página de um local associado à foto. |
| `in.Source` | `json.RawMessage` | Não | Payload JSON com o anexo do arquivo de imagem, como alternativa a URL. |
| `in.Attempt` | `*int64` | Não | Número da tentativa de envio registrado pelo cliente. |
| `in.Caption` | `string` | Não | Legenda exibida abaixo da foto dentro do álbum. |
| `in.PageID` | `string` | Sim | Identificador numérico obrigatório da Página administrada que detém o álbum. |
| `in.Privacy` | `json.RawMessage` | Não | Objeto JSON de privacidade aceito pela Graph API, sem ampliar o escopo autorizado ao app. |
| `in.AlbumID` | `string` | Sim | Identificador numérico obrigatório do álbum pertencente à Página. |
| `in.NoStory` | `*bool` | Não | Quando verdadeiro, adiciona a foto ao álbum sem gerar história automática no Feed. |
| `in.OgPhrase` | `string` | Não | Frase opcional de contexto Open Graph. |
| `in.Published` | `*bool` | Não | Define se a foto fica visível imediatamente (padrão true) ou permanece não publicada (false). |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON de segmentação de público da Página, como localização e idade mínima. |
| `in.OfflineID` | `string` | Não | Identificador offline opcional para rastreamento do envio. |
| `in.OgIconID` | `string` | Não | Identificador opcional do ícone Open Graph. |
| `in.SponsorID` | `string` | Não | Identificador da Página marcada como patrocinadora da publicação. |
| `in.FilterType` | `*int64` | Não | Código numérico opcional de filtro aplicado pelo provedor. |
| `in.AudienceExp` | `*bool` | Não | Sinalizador opcional de experimento de audiência. |
| `in.OgObjectID` | `string` | Não | Identificador ou URL de objeto Open Graph vinculado. |
| `in.IosBundleID` | `string` | Não | Identificador do pacote iOS associado ao envio. |
| `in.ApplicationID` | `string` | Não | Identificador de aplicativo na iTunes usado pelo diálogo de compartilhamento do iOS. |
| `in.BackdatedTime` | `string` | Não | Data e hora retroativas (texto ou timestamp Unix) atribuídas à foto. |
| `in.FeedTargeting` | `json.RawMessage` | Não | Objeto JSON com regras de segmentação no Feed (locais, idiomas, faixa etária e interesses). |
| `in.ManualPrivacy` | `*bool` | Não | Sinalizador de privacidade definida manualmente. |
| `in.ProxiedAppID` | `string` | Não | Identificador opcional de aplicativo intermediário. |
| `in.AltTextCustom` | `string` | Não | Texto alternativo personalizado para acessibilidade da imagem. |
| `in.AndroidKeyHash` | `string` | Não | Hash de chave Android usado quando o envio se vincula a um app móvel. |
| `in.IsExplicitPlace` | `*bool` | Não | Informa se a marcação representa um local físico em vez de uma pessoa. |
| `in.OgActionTypeID` | `string` | Não | Identificador opcional do tipo de ação Open Graph. |
| `in.SphericalMetadata` | `json.RawMessage` | Não | Metadados JSON de foto esférica que sobrescrevem os dados embutidos no arquivo. |
| `in.UserSelectedTags` | `*bool` | Não | Indica se as marcações da foto foram escolhidas manualmente pelo usuário. |
| `in.ComposerSessionID` | `string` | Não | Identificador da sessão do compositor usada no envio. |
| `in.DirectShareStatus` | `*int64` | Não | Código numérico que indica se o patrocinador pode impulsionar diretamente a foto. |
| `in.IsExplicitLocation` | `*bool` | Não | Informa se a localização marcada foi escolhida explicitamente. |
| `in.OgSetProfileBadge` | `*bool` | Não | Indica se deve criar selo de perfil via Open Graph. |
| `in.SponsorRelationship` | `*int64` | Não | Código numérico que descreve a relação de patrocínio. |
| `in.AllowSphericalPhoto` | `*bool` | Não | Permite que a Meta interprete a imagem como foto 360 graus. |
| `in.OgSuggestionMechanism` | `string` | Não | Mecanismo opcional de sugestão Open Graph. |
| `in.FullResIsComingLater` | `*bool` | Não | Indica se a versão em resolução máxima será enviada depois. |
| `in.TimeSinceOriginalPost` | `*int64` | Não | Intervalo de tempo decorrido desde a criação original da foto. |
| `in.UnpublishedContentType` | `string` | Não | Categoria do conteúdo quando a foto é enviada como não publicada. |
| `in.BackdatedTimeGranularity` | `string` | Não | Granularidade da data retroativa informada em BackdatedTime. |
| `in.InitialViewPitchOverrideDegrees` | `*int64` | Não | Ângulo vertical inicial em graus para fotos 360. |
| `in.InitialViewHeadingOverrideDegrees` | `*int64` | Não | Ângulo horizontal inicial em graus para fotos 360. |
| `in.InitialViewVerticalFovOverrideDegrees` | `*int64` | Não | Campo de visão vertical inicial em graus para fotos 360. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna ToolResult com o identificador da foto salva no álbum, mais *composio.Response e erro da requisição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
published := true
noStory := false
res, _, err := client.UploadAlbumPhoto(ctx, facebook.UploadAlbumPhotoParams{
	PageID:    "100000000000001",
	AlbumID:   "440000000000005",
	URL:       "https://cdn.example.com/colecao/vestido-linho.jpg",
	Caption:   "Vestido de linho disponivel nos tamanhos P ao GG.",
	Published: &published,
	NoStory:   &noStory,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadPhoto

Sobe uma foto para a Página do Facebook podendo publicá-la imediatamente, deixá-la não publicada para anexar em um post futuro ou programá-la para um horário adiante; está marcado como obsoleto no toolkit, então prefira CreatePhotoPost.

**Quando usar:** Apenas ao manter fluxos antigos de envio de imagem única ou quando precisar subir uma foto não publicada em integrações legadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadPhoto(ctx context.Context, in UploadPhotoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.URL` | `string` | Não | Endereço público da imagem acessível pelos servidores do Facebook. |
| `in.Tags` | `[]json.RawMessage` | Não | Lista JSON de pessoas marcadas com identificador e coordenadas x e y. |
| `in.Photo` | `json.RawMessage` | Não | Payload JSON do arquivo de imagem (limite de 10 MB), alternativo a URL. |
| `in.Caption` | `string` | Não | Legenda exibida junto à foto na Página. |
| `in.PageID` | `string` | Sim | Identificador obrigatório da Página que receberá a foto. |
| `in.Published` | `*bool` | Não | Define se a foto aparece imediatamente (true) ou fica guardada sem publicar (false). |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON com critérios de público que podem ver a foto. |
| `in.ScheduledPublishTime` | `*int64` | Não | Timestamp Unix futuro em UTC para agendar a publicação (exige Published igual a false). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega ToolResult contendo o identificador da foto enviada, a resposta *composio.Response e erro se existir.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
published := false
scheduled := time.Now().UTC().Add(24 * time.Hour).Unix()
res, _, err := client.UploadPhoto(ctx, facebook.UploadPhotoParams{
	PageID:               "100000000000001",
	URL:                  "https://cdn.example.com/ofertas/banner-semana.jpg",
	Caption:              "Semana de descontos comeca amanha!",
	Published:            &published,
	ScheduledPublishTime: &scheduled,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadPhotosBatch

Envia várias fotos de uma só vez para a Página ou para um álbum, permitindo publicar tudo imediatamente ou guardar as imagens como não publicadas para montar um post futuro com múltiplas fotos.

**Quando usar:** Quando você precisa subir de uma vez as fotos de uma coleção inteira, seja para publicar direto no álbum ou para reunir os identificadores antes de criar um carrossel.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadPhotosBatch(ctx context.Context, in UploadPhotosBatchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Photos` | `[]json.RawMessage` | Não | Lista JSON de arquivos de imagem para envio em lote (até 50 fotos). |
| `in.PageID` | `string` | Sim | Identificador obrigatório da Página de destino. |
| `in.AlbumID` | `string` | Não | Identificador opcional do álbum onde as fotos serão organizadas. |
| `in.Published` | `*bool` | Não | Controla se as fotos vão ao ar imediatamente (true) ou ficam não publicadas (false) para compor um post posterior. |
| `in.PhotoURLs` | `[]string` | Não | Lista de endereços HTTPS diretos e públicos das fotos, sem redirecionamentos, como alternativa a Photos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Fornece ToolResult com os identificadores das fotos carregadas no lote, *composio.Response e eventual erro de envio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
published := false
res, _, err := client.UploadPhotosBatch(ctx, facebook.UploadPhotosBatchParams{
	PageID:    "100000000000001",
	AlbumID:   "440000000000005",
	Published: &published,
	PhotoURLs: []string{
		"https://cdn.example.com/colecao/foto-01.jpg",
		"https://cdn.example.com/colecao/foto-02.jpg",
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadResumableFile

Transmite os bytes do arquivo para uma sessão aberta antes por StartResumableUpload e devolve o identificador final do arquivo enviado. Siga sempre a ordem: inicie a sessão primeiro, envie o conteúdo com este método e só então informe o identificador obtido na ação que vai usar o arquivo.

**Quando usar:** Na segunda etapa de um envio retomável, logo após abrir a sessão ou ao retomar um upload interrompido a partir do byte onde parou.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadResumableFile(ctx context.Context, in UploadResumableFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Source` | `json.RawMessage` | Sim | Payload JSON obrigatório contendo o conteúdo binário do arquivo ou o pedaço restante. |
| `in.FileOffset` | `*int64` | Não | Deslocamento inicial em bytes enviado no cabeçalho para continuar um envio interrompido. |
| `in.UploadSessionID` | `string` | Sim | Identificador completo da sessão devolvido por StartResumableUpload, mantendo prefixo e assinatura. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Produz ToolResult com o identificador do arquivo recebido pela Meta, o ponteiro *composio.Response e erro do upload.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
offset := int64(0)
res, _, err := client.UploadResumableFile(ctx, facebook.UploadResumableFileParams{
	UploadSessionID: "upload:MTphdHRhY2htZW50OmV4ZW1wbG8xMjM=",
	FileOffset:      &offset,
	Source:          json.RawMessage(`{"url":"https://cdn.example.com/uploads/catalogo-inverno.jpg"}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadVideo

Sobe um vídeo para a Página do Facebook com opção de ir ao ar imediatamente após o processamento, ficar não publicado para uso posterior ou estrear em data agendada; está marcado como obsoleto no toolkit, então prefira CreateVideoPost.

**Quando usar:** Somente ao manter automações legadas que ainda dependem dessa ferramenta antiga para subir vídeos na Página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Title` | `string` | Não | Título exibido em destaque para o vídeo. |
| `in.Video` | `json.RawMessage` | Não | Payload JSON do arquivo de vídeo (limite de 10 GB; recomendado abaixo de 1 GB). |
| `in.PageID` | `string` | Sim | Identificador obrigatório da Página onde o vídeo será enviado. |
| `in.FileURL` | `string` | Não | Endereço público do arquivo de vídeo que a Meta vai baixar. |
| `in.Published` | `*bool` | Não | Define se o vídeo vai ao ar assim que terminar o processamento (true) ou fica não publicado (false). |
| `in.Targeting` | `json.RawMessage` | Não | Objeto JSON com regras de segmentação do público do vídeo. |
| `in.Description` | `string` | Não | Texto descritivo exibido abaixo do vídeo na Página. |
| `in.ContentTags` | `[]string` | Não | Lista de etiquetas temáticas que ajudam a classificar o vídeo. |
| `in.CustomLabels` | `[]string` | Não | Rótulos internos usados para organizar e filtrar vídeos na gestão da Página. |
| `in.ScheduledPublishTime` | `*int64` | Não | Timestamp Unix futuro em UTC para programar a estreia (exige Published igual a false). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Traz ToolResult com o identificador do vídeo carregado, acompanhado de *composio.Response e erro caso recuse.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
published := false
scheduled := time.Now().UTC().Add(48 * time.Hour).Unix()
res, _, err := client.UploadVideo(ctx, facebook.UploadVideoParams{
	PageID:               "100000000000001",
	Title:                "Tour pela vitrine de inverno",
	Description:          "Confira as pecas que acabaram de chegar na loja.",
	FileURL:              "https://cdn.example.com/videos/vitrine-inverno.mp4",
	Published:            &published,
	ScheduledPublishTime: &scheduled,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Devolve a versão do toolkit do Facebook atualmente fixada nesta instância do cliente.

**Quando usar:** Para registrar em logs ou diagnósticos qual revisão do toolkit está ativa nas chamadas ao Composio.

**Rota da API:** Leitura local do campo guardado no cliente Go, sem requisição de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com a versão configurada do toolkit (padrão DefaultVersion).

**Erros para tratar:**

- `ErrProviderAPI`: A Graph API da Meta recusou a chamada (por exemplo, token expirado 190, bloqueio temporário 368, falta de permissão 10 ou 200). Use errors.As com *ProviderError para inspecionar Code, Subcode, Status, Message e FBTraceID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes da chamada à Meta por conta conectada ausente, configuração de autenticação inválida ou campo obrigatório vazio. Confira ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial informada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou da Meta foi atingido (HTTP 429). Aguarde o intervalo informado antes de repetir leituras.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em publicações, comentários, mensagens ou anúncios, confira a Página ou o Gerenciador de Anúncios antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta não pôde ser lida. Verifique na Página do Facebook ou no Messenger se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
fmt.Println(client.Version())
```

