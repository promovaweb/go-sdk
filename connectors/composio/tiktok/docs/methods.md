# Referência de métodos do TikTok (Composio) SDK para Go

SDK da Promovaweb para você integrar o TikTok pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.AddDataRequest`](#clientadddatarequest): Abre uma solicitação oficial de exportação de dados da conta TikTok nas categorias e no formato escolhidos. O arquivo não fica pronto na hora: acompanhe com CheckDataRequest e baixe com DownloadUserData.
  - [`Client.CancelDataRequest`](#clientcanceldatarequest): Cancela definitivamente uma solicitação de exportação de dados que ainda está sendo preparada pelo TikTok.
  - [`Client.CancelURLPull`](#clientcancelurlpull): Interrompe uma importação de vídeo ou foto iniciada a partir de um link que ainda está em andamento no TikTok.
  - [`Client.CheckCollabEligibility`](#clientcheckcollabeligibility): Verifica se a conta conectada do TikTok cumpre os requisitos para criar ou participar de publicações em colaboração.
  - [`Client.CheckCollabUsername`](#clientcheckcollabusername): Consulta se um determinado @usuário do TikTok está elegível para receber um convite de colaboração.
  - [`Client.CheckDataRequest`](#clientcheckdatarequest): Consulta a situação atual de um pedido de exportação de dados (como pendente, pronto para download ou expirado).
  - [`Client.DownloadUserData`](#clientdownloaduserdata): Baixa o arquivo consolidado de uma solicitação de exportação de dados que já foi concluída pelo TikTok.
  - [`Client.FetchPublishStatus`](#clientfetchpublishstatus): Consulta uma vez o estado atual de processamento de uma publicação enviada ao TikTok (em andamento, na caixa de entrada, publicada ou com falha).
  - [`Client.GetCollabInvitationStatus`](#clientgetcollabinvitationstatus): Verifica o status do convite de colaboração vinculado a um vídeo específico do TikTok.
  - [`Client.GetOEmbed`](#clientgetoembed): Obtém o código HTML incorporável (oEmbed), título, autor e miniatura de um vídeo ou perfil público do TikTok.
  - [`Client.GetUserStats`](#clientgetuserstats): Consulta os dados e contadores públicos do perfil conectado no TikTok, como seguidores, seguindo, curtidas acumuladas e total de vídeos.
  - [`Client.LeaveCollab`](#clientleavecollab): Retira definitivamente a conta de uma colaboração já aceita, exigindo ConfirmLeave igual a true para evitar saída acidental.
  - [`Client.LeaveCollaboration`](#clientleavecollaboration): Remove a conta autenticada de uma publicação em colaboração já aceita. A saída é definitiva para aquele convite e o vídeo deixa de aparecer associado ao seu perfil.
  - [`Client.ListCollabInvitations`](#clientlistcollabinvitations): Lista todos os convites de colaboração recebidos pela conta conectada que aguardam ou já receberam resposta.
  - [`Client.ListCollabPosts`](#clientlistcollabposts): Lista as publicações em colaboração às quais a conta conectada está vinculada.
  - [`Client.ListVideos`](#clientlistvideos): Pagina os vídeos públicos publicados na conta autenticada do TikTok, devolvendo até 20 itens por página.
  - [`Client.PublishPhoto`](#clientpublishphoto): Envia de 1 a 35 URLs públicas de fotos ao TikTok. Com PostMode igual a MEDIA_UPLOAD, as fotos vão como rascunho para a caixa de entrada do app; com DIRECT_POST, vão direto para o perfil conforme PrivacyLevel.
  - [`Client.PublishPhotos`](#clientpublishphotos): Valida de 1 a 35 URLs HTTPS de fotos, confere a privacidade permitida em QueryCreatorInfo quando em DIRECT_POST e envia a publicação de fotos ao TikTok (por padrão como rascunho na caixa de entrada via MEDIA_UPLOAD).
  - [`Client.PublishVideo`](#clientpublishvideo): Inicia a publicação direta de um vídeo no TikTok a partir de uma URL pública, respeitando quem pode assistir conforme PrivacyLevel. Acompanhe o processamento pelo identificador devolvido em WaitPublishStatus.
  - [`Client.QueryCreatorInfo`](#clientquerycreatorinfo): Consulta as configurações da conta do criador no TikTok, incluindo quais níveis de privacidade estão liberados e se comentários, Dueto ou Costurar podem ser usados.
  - [`Client.QueryVideos`](#clientqueryvideos): Busca título, descrição, link, duração e contadores (visualizações, curtidas, comentários e compartilhamentos) de 1 a 20 vídeos pelos seus IDs.
  - [`Client.RecentVideosSummary`](#clientrecentvideossummary): Lista os vídeos públicos recentes da conta (ou usa uma lista fixa de VideoIDs) e busca automaticamente suas métricas detalhadas em lotes de até 20 vídeos.
  - [`Client.RespondToCollabInvitation`](#clientrespondtocollabinvitation): Aceita (0) ou recusa (1) um convite de colaboração recebido pela conta. Se aceito, a publicação passa a aparecer associada ao seu perfil no TikTok.
  - [`Client.UploadVideo`](#clientuploadvideo): Envia um arquivo de vídeo já hospedado no Composio para o TikTok. Com Publish falso ou omitido, o vídeo cai na caixa de entrada do app como rascunho; com Publish verdadeiro, publica direto conforme PrivacyLevel.
  - [`Client.UploadVideoStream`](#clientuploadvideostream): Transmite um vídeo de um io.Reader para o armazenamento do Composio sem carregar o arquivo inteiro na memória e envia ao TikTok. Por padrão (Publish=false) cai na caixa de entrada como rascunho; com Publish=true valida a privacidade em QueryCreatorInfo e publica direto.
  - [`Client.UploadVideos`](#clientuploadvideos): Envia vários arquivos de vídeo em paralelo ao TikTok em uma única execução em lote, como rascunhos na caixa de entrada ou em publicação direta quando Publish for verdadeiro.
  - [`Client.Version`](#clientversion): Devolve a versão do toolkit do TikTok atualmente fixada nesta instância do cliente.
  - [`Client.WaitPublishStatus`](#clientwaitpublishstatus): Acompanha uma publicação em FetchPublishStatus com espera exponencial até ficar pronta, chegar à caixa de entrada do app, falhar ou atingir o limite de tempo.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do TikTok no Composio enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do TikTok.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada (DefaultVersion) do toolkit do TikTok usada nas execuções do Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Constrói um cliente tipado do TikTok apoiado em um cliente base *composio.Client já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente base do Composio e o cliente do TikTok lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_TIKTOK_* do ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado que executa as 22 ferramentas do TikTok no Composio e oferece 5 atalhos de alto nível (UploadVideoStream, PublishPhotos, WaitPublishStatus, RecentVideosSummary e LeaveCollab). É seguro para uso concorrente.

### Client.AddDataRequest

Abre uma solicitação oficial de exportação de dados da conta TikTok nas categorias e no formato escolhidos. O arquivo não fica pronto na hora: acompanhe com CheckDataRequest e baixe com DownloadUserData.

**Quando usar:** Para cumprir pedidos de portabilidade de dados ou arquivar o histórico da conta de forma estruturada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddDataRequest(ctx context.Context, in AddDataRequestParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Não | Campos de resposta solicitados; atualmente apenas "request_id" é aceito. |
| `in.DataFormat` | `string` | Sim | Formato obrigatório dos arquivos dentro do pacote exportado, como "json" ou "text". |
| `in.CategorySelectionList` | `[]string` | Sim | Lista obrigatória com as categorias de dados que entrarão no arquivo exportado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador request_id do pedido criado em ToolResult.Data, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.AddDataRequest(ctx, tiktok.AddDataRequestParams{
	DataFormat:            "json",
	CategorySelectionList: []string{"all_data"},
	Fields:                "request_id",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CancelDataRequest

Cancela definitivamente uma solicitação de exportação de dados que ainda está sendo preparada pelo TikTok.

**Quando usar:** Quando um pedido de exportação foi aberto com categorias erradas ou deixou de ser necessário antes da conclusão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CancelDataRequest(ctx context.Context, in CancelDataRequestParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.RequestID` | `string` | Sim | Identificador decimal exato obrigatório retornado por AddDataRequest. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação do cancelamento do pedido no payload bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.CancelDataRequest(ctx, tiktok.CancelDataRequestParams{
	RequestID: "7300000000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CancelURLPull

Interrompe uma importação de vídeo ou foto iniciada a partir de um link que ainda está em andamento no TikTok.

**Quando usar:** Para abortar uma publicação iniciada com link incorreto antes que o TikTok finalize o download do arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CancelURLPull(ctx context.Context, in CancelURLPullParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PublishID` | `string` | Sim | Identificador obrigatório publish_id devolvido ao iniciar a importação via PULL_FROM_URL. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da interrupção do envio em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.CancelURLPull(ctx, tiktok.CancelURLPullParams{
	PublishID: "v_pub_url~v2-1.7300000000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CheckCollabEligibility

Verifica se a conta conectada do TikTok cumpre os requisitos para criar ou participar de publicações em colaboração.

**Quando usar:** Antes de exibir opções de colab na interface ou tentar convidar outro criador para um post conjunto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CheckCollabEligibility(ctx context.Context, in CheckCollabEligibilityParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `CheckCollabEligibilityParams` | Sim | Estrutura sem campos exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Indicador de elegibilidade da conta em JSON bruto, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
var params tiktok.CheckCollabEligibilityParams
res, _, err := client.CheckCollabEligibility(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CheckCollabUsername

Consulta se um determinado @usuário do TikTok está elegível para receber um convite de colaboração.

**Quando usar:** Ao validar o parceiro ou influenciador escolhido antes de montar uma publicação em conjunto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CheckCollabUsername(ctx context.Context, in CheckCollabUsernameParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.CreatorUsername` | `string` | Sim | Nome de usuário obrigatório no TikTok sem o símbolo @ (não use o nome de exibição). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Status de elegibilidade do criador consultado em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.CheckCollabUsername(ctx, tiktok.CheckCollabUsernameParams{
	CreatorUsername: "parceiro_exemplo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CheckDataRequest

Consulta a situação atual de um pedido de exportação de dados (como pendente, pronto para download ou expirado).

**Quando usar:** Entre AddDataRequest e DownloadUserData para saber quando o arquivo exportado já pode ser baixado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CheckDataRequest(ctx context.Context, in CheckDataRequestParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `string` | Sim | Lista obrigatória separada por vírgulas dos campos desejados, como "request_id,status,data_format". |
| `in.RequestID` | `string` | Sim | Identificador inteiro obrigatório (como string decimal) obtido em AddDataRequest. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados e status do pedido de exportação em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.CheckDataRequest(ctx, tiktok.CheckDataRequestParams{
	RequestID: "7300000000000000001",
	Fields:    "request_id,status,data_format,collect_time",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DownloadUserData

Baixa o arquivo consolidado de uma solicitação de exportação de dados que já foi concluída pelo TikTok.

**Quando usar:** Assim que CheckDataRequest confirmar que o pacote de dados está pronto para coleta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadUserData(ctx context.Context, in DownloadUserDataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.RequestID` | `string` | Sim | Identificador obrigatório do pedido retornado por AddDataRequest. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Conteúdo ou referência de download dos dados exportados no payload bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.DownloadUserData(ctx, tiktok.DownloadUserDataParams{
	RequestID: "7300000000000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.FetchPublishStatus

Consulta uma vez o estado atual de processamento de uma publicação enviada ao TikTok (em andamento, na caixa de entrada, publicada ou com falha).

**Quando usar:** Para fazer uma checagem pontual de status sem esperar em laço; para aguardar até o fim com espera exponencial, prefira WaitPublishStatus.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchPublishStatus(ctx context.Context, in FetchPublishStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PublishID` | `string` | Sim | Identificador obrigatório publish_id (até 64 caracteres) retornado no envio ou na publicação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Status bruto do trabalho de publicação e eventual motivo de falha em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.FetchPublishStatus(ctx, tiktok.FetchPublishStatusParams{
	PublishID: "v_pub_file~v2-1.7300000000000000001",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetCollabInvitationStatus

Verifica o status do convite de colaboração vinculado a um vídeo específico do TikTok.

**Quando usar:** Para acompanhar se o parceiro convidado já aceitou, recusou ou ainda não respondeu à colab.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetCollabInvitationStatus(ctx context.Context, in GetCollabInvitationStatusParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ItemID` | `string` | Sim | Identificador decimal positivo obrigatório do vídeo no TikTok. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Situação atual do convite de colaboração em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.GetCollabInvitationStatus(ctx, tiktok.GetCollabInvitationStatusParams{
	ItemID: "7300000000000000010",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetOEmbed

Obtém o código HTML incorporável (oEmbed), título, autor e miniatura de um vídeo ou perfil público do TikTok.

**Quando usar:** Para embutir um vídeo do TikTok no site, blog ou loja virtual sem montar o iframe na mão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetOEmbed(ctx context.Context, in GetOEmbedParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.URL` | `string` | Sim | Endereço público obrigatório de um vídeo ou perfil do TikTok. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto oEmbed com HTML, dimensões e miniatura em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.GetOEmbed(ctx, tiktok.GetOEmbedParams{
	URL: "https://www.tiktok.com/@exemplo/video/7300000000000000010",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetUserStats

Consulta os dados e contadores públicos do perfil conectado no TikTok, como seguidores, seguindo, curtidas acumuladas e total de vídeos.

**Quando usar:** Para exibir o resumo da conta no painel ou acompanhar o crescimento de seguidores e curtidas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetUserStats(ctx context.Context, in GetUserStatsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Fields` | `[]string` | Não | Lista opcional de campos desejados, como follower_count, following_count, likes_count e video_count. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Perfil e métricas da conta em ToolResult.Data, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.GetUserStats(ctx, tiktok.GetUserStatsParams{
	Fields: []string{"display_name", "follower_count", "likes_count", "video_count"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.LeaveCollab

Retira definitivamente a conta de uma colaboração já aceita, exigindo ConfirmLeave igual a true para evitar saída acidental.

**Quando usar:** Prefira este atalho a LeaveCollaboration sempre que precisar encerrar a participação em um post conjunto com trava de confirmação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LeaveCollab(ctx context.Context, in LeaveCollabInput) (LeaveCollabResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ItemID` | `string` | Sim | Identificador decimal positivo obrigatório da publicação em colaboração. |
| `in.ConfirmLeave` | `bool` | Não | Deve ser explicitamente verdadeiro para confirmar a saída definitiva da colaboração. |

**Retorno:** `(LeaveCollabResult, error)`. LeaveCollabResult com ItemID, LogID e Raw, além de erro se faltar confirmação ou a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ItemID` | `string` | Identificador do post em colaboração do qual a conta saiu. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrConfirmationRequired`: ConfirmLeave não foi definido como true; a saída da colaboração foi bloqueada antes de chamar o TikTok.
- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, err := client.LeaveCollab(ctx, tiktok.LeaveCollabInput{
	ItemID:       "7300000000000000010",
	ConfirmLeave: true,
})
if err != nil {
	return err
}
fmt.Println(res.ItemID, res.LogID)
```

### Client.LeaveCollaboration

Remove a conta autenticada de uma publicação em colaboração já aceita. A saída é definitiva para aquele convite e o vídeo deixa de aparecer associado ao seu perfil.

**Quando usar:** Quando você quer chamar diretamente TIKTOK_LEAVE_COLLABORATION sem a trava extra de confirmação de LeaveCollab.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LeaveCollaboration(ctx context.Context, in LeaveCollaborationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ItemID` | `string` | Sim | Identificador decimal positivo obrigatório da publicação em colaboração. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da saída da colaboração no payload bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.LeaveCollaboration(ctx, tiktok.LeaveCollaborationParams{
	ItemID: "7300000000000000010",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListCollabInvitations

Lista todos os convites de colaboração recebidos pela conta conectada que aguardam ou já receberam resposta.

**Quando usar:** Para mostrar na caixa de pendências quais parceiros convidaram a marca para assinar um vídeo juntos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCollabInvitations(ctx context.Context, in ListCollabInvitationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `ListCollabInvitationsParams` | Sim | Estrutura sem campos exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de convites de colaboração com seus ItemIDs em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
var params tiktok.ListCollabInvitationsParams
res, _, err := client.ListCollabInvitations(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListCollabPosts

Lista as publicações em colaboração às quais a conta conectada está vinculada.

**Quando usar:** Para auditar ou exibir os vídeos publicados em parceria com outros criadores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCollabPosts(ctx context.Context, in ListCollabPostsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `ListCollabPostsParams` | Sim | Estrutura sem campos exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Coleção JSON com as publicações em colaboração da conta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
var params tiktok.ListCollabPostsParams
res, _, err := client.ListCollabPosts(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListVideos

Pagina os vídeos públicos publicados na conta autenticada do TikTok, devolvendo até 20 itens por página.

**Quando usar:** Para percorrer o catálogo de vídeos da conta manualmente; se também precisar das métricas completas em lote, prefira RecentVideosSummary.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListVideos(ctx context.Context, in ListVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Cursor` | `*int64` | Não | Cursor de paginação (timestamp Unix UTC em milissegundos) retornado na página anterior. |
| `in.MaxCount` | `*int64` | Não | Quantidade máxima de vídeos trazidos nesta página (até 20). |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com vídeos, indicador has_more e cursor para a página seguinte, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.ListVideos(ctx, tiktok.ListVideosParams{
	MaxCount: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PublishPhoto

Envia de 1 a 35 URLs públicas de fotos ao TikTok. Com PostMode igual a MEDIA_UPLOAD, as fotos vão como rascunho para a caixa de entrada do app; com DIRECT_POST, vão direto para o perfil conforme PrivacyLevel.

**Quando usar:** Para chamar diretamente TIKTOK_POST_PHOTO; para validação automática de URLs, limites de texto e privacidade permitida, prefira PublishPhotos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishPhoto(ctx context.Context, in PublishPhotoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Title` | `string` | Não | Título curto da publicação de fotos (até 90 unidades UTF-16). |
| `in.PostMode` | `string` | Não | Escolha "MEDIA_UPLOAD" para enviar à caixa de entrada como rascunho ou "DIRECT_POST" para publicar direto no perfil. |
| `in.Description` | `string` | Não | Legenda ou descrição da galeria de fotos (até 4.000 unidades UTF-16). |
| `in.PhotoImages` | `[]string` | Sim | Lista obrigatória de 1 a 35 URLs HTTPS públicas (JPG, JPEG ou WEBP). |
| `in.PrivacyLevel` | `string` | Não | Quem pode ver a publicação em DIRECT_POST (como PUBLIC_TO_EVERYONE ou SELF_ONLY). |
| `in.AutoAddMusic` | `*bool` | Não | Adiciona música recomendada automaticamente; válido apenas em DIRECT_POST. |
| `in.DisableComment` | `*bool` | Não | Desativa comentários na publicação de fotos; válido apenas em DIRECT_POST. |
| `in.PhotoCoverIndex` | `int64` | Sim | Índice baseado em zero (de 0 até o último item) indicando qual foto vira a capa. |
| `in.BrandContentToggle` | `*bool` | Não | Sinaliza parceria paga promovendo outra marca; válido apenas em DIRECT_POST. |
| `in.BrandOrganicToggle` | `*bool` | Não | Sinaliza divulgação do próprio negócio do criador; válido apenas em DIRECT_POST. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador publish_id em ToolResult.Data para acompanhar em FetchPublishStatus ou WaitPublishStatus, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.PublishPhoto(ctx, tiktok.PublishPhotoParams{
	PostMode:        tiktok.PhotoModeMediaUpload,
	Title:           "Novidades da semana",
	Description:     "Confira os três modelos que chegaram hoje na loja.",
	PhotoImages:     []string{"https://cdn.example.com/foto-1.jpg", "https://cdn.example.com/foto-2.jpg"},
	PhotoCoverIndex: 0,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.PublishPhotos

Valida de 1 a 35 URLs HTTPS de fotos, confere a privacidade permitida em QueryCreatorInfo quando em DIRECT_POST e envia a publicação de fotos ao TikTok (por padrão como rascunho na caixa de entrada via MEDIA_UPLOAD).

**Quando usar:** Como caminho principal para enviar carrosséis de fotos ao TikTok com validação prévia antes da chamada remota.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishPhotos(ctx context.Context, in PublishPhotosInput) (PublishPhotosResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PhotoURLs` | `[]string` | Sim | Lista obrigatória de 1 a 35 links HTTPS públicos de um domínio verificado no TikTok. |
| `in.CoverIndex` | `int64` | Não | Índice baseado em zero em PhotoURLs escolhendo a imagem de capa. |
| `in.Mode` | `string` | Não | Modo de envio: "MEDIA_UPLOAD" (padrão, rascunho na caixa de entrada) ou "DIRECT_POST" (publicação imediata). |
| `in.PrivacyLevel` | `string` | Sim | Obrigatório em DIRECT_POST e proibido em MEDIA_UPLOAD; validado contra QueryCreatorInfo. |
| `in.Title` | `string` | Não | Título opcional da publicação (até 90 unidades UTF-16). |
| `in.Description` | `string` | Não | Descrição opcional da publicação (até 4.000 unidades UTF-16), enviada sem alterar espaços. |
| `in.AutoAddMusic` | `*bool` | Não | Adiciona trilha sugerida automaticamente (somente em DIRECT_POST). |
| `in.DisableComment` | `*bool` | Não | Bloqueia comentários quando verdadeiro (somente em DIRECT_POST). |
| `in.BrandContentToggle` | `*bool` | Não | Marca a publicação como conteúdo pago de terceiros (somente em DIRECT_POST). |
| `in.BrandOrganicToggle` | `*bool` | Não | Marca a publicação como promoção do negócio próprio (somente em DIRECT_POST). |

**Retorno:** `(PublishPhotosResult, error)`. PublishPhotosResult com PublishID (para usar em WaitPublishStatus), Mode, logs e payloads brutos, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PublishID` | `string` | Identificador do trabalho de publicação usado em WaitPublishStatus ou FetchPublishStatus. |
| `Mode` | `string` | Modo efetivamente enviado ao TikTok (MEDIA_UPLOAD ou DIRECT_POST). |
| `LogID` | `string` | Identificador do log da chamada de publicação no Composio. |
| `LogIDs` | `[]string` | Todos os logs gerados pelo atalho, incluindo a checagem de QueryCreatorInfo quando em DIRECT_POST. |
| `Raw` | `json.RawMessage` | Payload JSON bruto retornado por PublishPhoto. |
| `Raws` | `[]json.RawMessage` | Lista com os payloads brutos de todas as chamadas executadas. |

**Erros para tratar:**

- `ErrInvalidPhotoURL`: Alguma imagem não usa HTTPS público válido ou contém caracteres inválidos.
- `ErrPrivacyLevelNotAllowed`: A conta não tem permissão para publicar no nível de privacidade pedido em DIRECT_POST.
- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, err := client.PublishPhotos(ctx, tiktok.PublishPhotosInput{
	Mode:        tiktok.PhotoModeMediaUpload,
	Title:       "Vitrine de outono",
	Description: "Peças novas separadas para a loja esta semana.",
	PhotoURLs:   []string{"https://cdn.example.com/foto-1.jpg", "https://cdn.example.com/foto-2.jpg"},
	CoverIndex:  0,
})
if err != nil {
	return err
}
fmt.Println(res.PublishID)
```

### Client.PublishVideo

Inicia a publicação direta de um vídeo no TikTok a partir de uma URL pública, respeitando quem pode assistir conforme PrivacyLevel. Acompanhe o processamento pelo identificador devolvido em WaitPublishStatus.

**Quando usar:** Quando o vídeo já está hospedado em uma URL pública acessível pelo TikTok e você quer publicá-lo diretamente no perfil.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PublishVideo(ctx context.Context, in PublishVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Caption` | `string` | Não | Legenda exibida no vídeo publicado. |
| `in.IsAigc` | `*bool` | Não | Adiciona o rótulo de conteúdo gerado por inteligência artificial. |
| `in.VideoURL` | `string` | Sim | URL pública obrigatória do vídeo que o TikTok vai baixar e publicar. |
| `in.DisableDuet` | `*bool` | Não | Impede que outros usuários façam Dueto com o vídeo. |
| `in.PrivacyLevel` | `string` | Sim | Nível de privacidade obrigatório que define quem pode assistir ao vídeo. |
| `in.DisableStitch` | `*bool` | Não | Impede que outros usuários façam Costurar (Stitch) com o vídeo. |
| `in.DisableComment` | `*bool` | Não | Impede comentários no vídeo quando verdadeiro. |
| `in.BrandContentToggle` | `*bool` | Não | Sinaliza parceria paga promovendo produto ou serviço de terceiros. |
| `in.BrandOrganicToggle` | `*bool` | Não | Sinaliza divulgação orgânica do próprio negócio da conta. |
| `in.VideoCoverTimestampMs` | `*int64` | Não | Instante em milissegundos escolhido para gerar a miniatura de capa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador publish_id retornado pelo TikTok em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.PublishVideo(ctx, tiktok.PublishVideoParams{
	VideoURL:     "https://cdn.example.com/lancamento.mp4",
	Caption:      "Mostrando os bastidores do novo pedido saindo da loja.",
	PrivacyLevel: tiktok.PrivacySelfOnly,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.QueryCreatorInfo

Consulta as configurações da conta do criador no TikTok, incluindo quais níveis de privacidade estão liberados e se comentários, Dueto ou Costurar podem ser usados.

**Quando usar:** Antes de montar a tela de publicação para oferecer apenas os níveis de privacidade aceitos pela conta (apps não auditados só liberam SELF_ONLY).

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryCreatorInfo(ctx context.Context, in QueryCreatorInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `QueryCreatorInfoParams` | Sim | Estrutura sem campos exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Opções de privacidade e limites do criador em ToolResult.Data, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
var params tiktok.QueryCreatorInfoParams
res, _, err := client.QueryCreatorInfo(ctx, params)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.QueryVideos

Busca título, descrição, link, duração e contadores (visualizações, curtidas, comentários e compartilhamentos) de 1 a 20 vídeos pelos seus IDs.

**Quando usar:** Para atualizar as métricas de vídeos específicos que você já conhece; para listar e enriquecer em lote automaticamente, prefira RecentVideosSummary.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryVideos(ctx context.Context, in QueryVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.VideoIDs` | `[]string` | Sim | Lista obrigatória de 1 a 20 IDs de vídeos do TikTok. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista JSON com os detalhes e métricas de cada vídeo encontrado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.QueryVideos(ctx, tiktok.QueryVideosParams{
	VideoIDs: []string{"7300000000000000010", "7300000000000000011"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RecentVideosSummary

Lista os vídeos públicos recentes da conta (ou usa uma lista fixa de VideoIDs) e busca automaticamente suas métricas detalhadas em lotes de até 20 vídeos.

**Quando usar:** Para montar relatórios de desempenho do perfil sem lidar manualmente com paginação de ListVideos nem fatiamento de 20 em 20 em QueryVideos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RecentVideosSummary(ctx context.Context, in RecentVideosInput) (RecentVideosResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.VideoIDs` | `[]string` | Não | Lista opcional de IDs específicos para consultar direto, sem chamar ListVideos. |
| `in.Cursor` | `*int64` | Não | Cursor inicial opcional para continuar uma listagem paginada. |
| `in.PageSize` | `int64` | Não | Quantidade de vídeos pedidos por página em ListVideos (de 1 a 20). |
| `in.MaxPages` | `int` | Não | Limite máximo de páginas lidas em ListVideos (padrão 1). |
| `in.MaxVideos` | `int` | Não | Teto máximo de vídeos inspecionados antes de interromper a paginação. |

**Retorno:** `(RecentVideosResult, error)`. RecentVideosResult com vídeos normalizados, IDs ausentes, cursor de continuação e logs, mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Videos` | `[]VideoSummary` | Lista normalizada de vídeos com título, link, duração e contadores. |
| `MissingIDs` | `[]string` | IDs pedidos que não foram retornados por QueryVideos. |
| `NextCursor` | `*int64` | Cursor para continuar a listagem; fica nulo quando MaxVideos cortou uma página ao meio. |
| `HasMore` | `*bool` | Último indicador has_more devolvido por ListVideos. |
| `Truncated` | `bool` | Verdadeiro quando MaxPages ou MaxVideos interrompeu a coleta antes do fim. |
| `PagesFetched` | `int` | Número de páginas lidas de ListVideos. |
| `LogIDs` | `[]string` | Logs do Composio de todas as chamadas de listagem e consulta de métricas. |
| `Raws` | `[]json.RawMessage` | Payloads JSON brutos de todas as chamadas feitas pelo atalho. |

**Erros para tratar:**

- `ErrRepeatedCursor`: O TikTok devolveu o mesmo cursor de página duas vezes seguidas; o atalho para e devolve o que já coletou.
- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, err := client.RecentVideosSummary(ctx, tiktok.RecentVideosInput{
	PageSize: 10,
	MaxPages: 2,
})
if err != nil {
	return err
}
fmt.Println(len(res.Videos), res.Truncated)
```

### Client.RespondToCollabInvitation

Aceita (0) ou recusa (1) um convite de colaboração recebido pela conta. Se aceito, a publicação passa a aparecer associada ao seu perfil no TikTok.

**Quando usar:** Depois de revisar um convite listado em ListCollabInvitations para aprovar ou recusar a parceria.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RespondToCollabInvitation(ctx context.Context, in RespondToCollabInvitationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ItemID` | `string` | Sim | Identificador decimal positivo obrigatório da publicação presente no convite. |
| `in.InvitationDecision` | `int64` | Sim | Escolha explícita do criador: 0 para aceitar ou 1 para recusar o convite. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da resposta ao convite em JSON bruto, resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, _, err := client.RespondToCollabInvitation(ctx, tiktok.RespondToCollabInvitationParams{
	ItemID:             "7300000000000000010",
	InvitationDecision: 0,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadVideo

Envia um arquivo de vídeo já hospedado no Composio para o TikTok. Com Publish falso ou omitido, o vídeo cai na caixa de entrada do app como rascunho; com Publish verdadeiro, publica direto conforme PrivacyLevel.

**Quando usar:** Quando você já subiu o arquivo para o armazenamento do Composio; para enviar direto de um io.Reader sem carregar tudo na memória, prefira UploadVideoStream.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadVideo(ctx context.Context, in UploadVideoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Caption` | `string` | Não | Legenda exibida no vídeo quando Publish for verdadeiro. |
| `in.IsAigc` | `*bool` | Não | Sinaliza o vídeo como conteúdo gerado por inteligência artificial. |
| `in.Publish` | `*bool` | Não | Quando verdadeiro, publica direto no perfil; quando falso ou omitido, envia para a caixa de entrada como rascunho. |
| `in.DisableDuet` | `*bool` | Não | Bloqueia Duetos no vídeo publicado. |
| `in.PrivacyLevel` | `string` | Não | Nível de privacidade aplicado quando Publish for verdadeiro. |
| `in.DisableStitch` | `*bool` | Não | Bloqueia Costurar (Stitch) no vídeo publicado. |
| `in.FileToUpload` | `json.RawMessage` | Sim | Referência JSON obrigatória do arquivo de vídeo enviado ao Composio. |
| `in.DisableComment` | `*bool` | Não | Desativa comentários no vídeo publicado. |
| `in.ChunkSizeBytes` | `*int64` | Não | Tamanho opcional de cada parte em uploads fracionados. |
| `in.BrandContentToggle` | `*bool` | Não | Marca parceria paga de terceiros (usado com Publish verdadeiro). |
| `in.BrandOrganicToggle` | `*bool` | Não | Marca promoção do negócio próprio (usado com Publish verdadeiro). |
| `in.VideoCoverTimestampMs` | `*int64` | Não | Tempo em milissegundos no vídeo usado como capa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador publish_id em ToolResult.Data para acompanhamento, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
publicar := false
res, _, err := client.UploadVideo(ctx, tiktok.UploadVideoParams{
	FileToUpload: json.RawMessage(`{"name":"video.mp4","mimetype":"video/mp4","s3key":"uploads/video.mp4"}`),
	Publish:      &publicar,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UploadVideoStream

Transmite um vídeo de um io.Reader para o armazenamento do Composio sem carregar o arquivo inteiro na memória e envia ao TikTok. Por padrão (Publish=false) cai na caixa de entrada como rascunho; com Publish=true valida a privacidade em QueryCreatorInfo e publica direto.

**Quando usar:** Como caminho principal para subir arquivos de vídeo locais ou gerados em disco para o TikTok com validação prévia.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadVideoStream(ctx context.Context, in UploadVideoStreamInput) (UploadVideoStreamResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.FileName` | `string` | Sim | Nome obrigatório do arquivo de vídeo enviado ao armazenamento do Composio. |
| `in.MIMEType` | `string` | Sim | Tipo MIME obrigatório do vídeo, como "video/mp4". |
| `in.Body` | `io.Reader` | Sim | Leitor obrigatório com os bytes do vídeo transmitidos sem carregar o arquivo inteiro na memória. |
| `in.ContentLength` | `*int64` | Não | Tamanho exato opcional em bytes; se divergir do stream real, falha antes do upload. |
| `in.MD5` | `string` | Não | Hash MD5 hexadecimal opcional do arquivo; calculado automaticamente se omitido. |
| `in.Publish` | `bool` | Não | Quando falso (padrão), envia o vídeo para a caixa de entrada como rascunho; quando verdadeiro, publica direto no perfil. |
| `in.PrivacyLevel` | `string` | Sim | Obrigatório com Publish verdadeiro e rejeitado com Publish falso; conferido em QueryCreatorInfo. |
| `in.Caption` | `string` | Não | Legenda opcional (até 2.200 unidades UTF-16), aceita somente com Publish verdadeiro. |
| `in.IsAIGC` | `*bool` | Não | Sinaliza conteúdo gerado por inteligência artificial (somente com Publish verdadeiro). |
| `in.DisableDuet` | `*bool` | Não | Bloqueia Duetos (somente com Publish verdadeiro). |
| `in.DisableStitch` | `*bool` | Não | Bloqueia Costurar (somente com Publish verdadeiro). |
| `in.DisableComment` | `*bool` | Não | Desativa comentários (somente com Publish verdadeiro). |
| `in.BrandContentToggle` | `*bool` | Não | Marca parceria paga de terceiros (aceito apenas com Publish verdadeiro). |
| `in.BrandOrganicToggle` | `*bool` | Não | Marca divulgação do próprio negócio (aceito apenas com Publish verdadeiro). |
| `in.VideoCoverTimestampMS` | `*int64` | Não | Instante em milissegundos do quadro de capa (somente com Publish verdadeiro). |
| `in.ChunkSizeBytes` | `*int64` | Não | Tamanho opcional de cada bloco de upload entre 5 MB e 64 MB. |

**Retorno:** `(UploadVideoStreamResult, error)`. UploadVideoStreamResult com PublishID (para WaitPublishStatus), S3Key, Published e logs, além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PublishID` | `string` | Identificador retornado pelo TikTok para acompanhar em WaitPublishStatus. |
| `Published` | `bool` | Verdadeiro se foi pedida publicação direta; falso se o vídeo foi enviado como rascunho para a caixa de entrada. |
| `S3Key` | `string` | Chave de armazenamento atribuída ao arquivo no Composio. |
| `LogID` | `string` | Identificador do log da chamada de upload no Composio. |
| `LogIDs` | `[]string` | Todos os logs do Composio gerados pelo atalho (incluindo QueryCreatorInfo). |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido por UploadVideo. |
| `Raws` | `[]json.RawMessage` | Payloads JSON de todas as chamadas executadas. |

**Erros para tratar:**

- `ErrPrivacyLevelNotAllowed`: O nível de privacidade pedido com Publish=true não é permitido para a conta conectada.
- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
res, err := client.UploadVideoStream(ctx, tiktok.UploadVideoStreamInput{
	FileName: "bastidores.mp4",
	MIMEType: "video/mp4",
	Body:     strings.NewReader("bytes-ficticios-de-video"),
	Publish:  false,
})
if err != nil {
	return err
}
fmt.Println(res.PublishID, res.Published)
```

### Client.UploadVideos

Envia vários arquivos de vídeo em paralelo ao TikTok em uma única execução em lote, como rascunhos na caixa de entrada ou em publicação direta quando Publish for verdadeiro.

**Quando usar:** Ao subir uma bateria de vídeos prontos de uma só vez aproveitando envio concorrente controlado por MaxWorkers.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadVideos(ctx context.Context, in UploadVideosParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Caption` | `string` | Não | Legenda aplicada quando Publish for verdadeiro. |
| `in.IsAigc` | `*bool` | Não | Adiciona rótulo de conteúdo gerado por IA. |
| `in.Publish` | `*bool` | Não | Quando verdadeiro, publica cada vídeo após o envio; caso contrário, envia como rascunho à caixa de entrada. |
| `in.MaxWorkers` | `*int64` | Não | Número máximo de uploads executados simultaneamente. |
| `in.DisableDuet` | `*bool` | Não | Bloqueia Duetos nos vídeos publicados. |
| `in.PrivacyLevel` | `string` | Não | Nível de privacidade aplicado quando Publish for verdadeiro. |
| `in.DisableStitch` | `*bool` | Não | Bloqueia Costurar nos vídeos publicados. |
| `in.DisableComment` | `*bool` | Não | Desativa comentários nos vídeos publicados. |
| `in.FilesToUpload` | `[]json.RawMessage` | Sim | Lista obrigatória com pelo menos um arquivo de vídeo para envio paralelo. |
| `in.ChunkSizeBytes` | `*int64` | Não | Tamanho opcional de cada parte nos uploads fracionados. |
| `in.BrandContentToggle` | `*bool` | Não | Sinaliza parceria paga nos vídeos publicados. |
| `in.BrandOrganicToggle` | `*bool` | Não | Sinaliza divulgação do negócio próprio nos vídeos publicados. |
| `in.VideoCoverTimestampMs` | `*int64` | Não | Tempo em milissegundos usado para gerar a capa dos vídeos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado por arquivo enviado com os publish_ids gerados em JSON bruto, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio para depuração. |
| `Data` | `json.RawMessage` | JSON bruto devolvido pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
publicar := false
workers := int64(2)
res, _, err := client.UploadVideos(ctx, tiktok.UploadVideosParams{
	FilesToUpload: []json.RawMessage{
		json.RawMessage(`{"name":"clipe-1.mp4","mimetype":"video/mp4","s3key":"uploads/clipe-1.mp4"}`),
		json.RawMessage(`{"name":"clipe-2.mp4","mimetype":"video/mp4","s3key":"uploads/clipe-2.mp4"}`),
	},
	Publish:    &publicar,
	MaxWorkers: &workers,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Devolve a versão do toolkit do TikTok atualmente fixada nesta instância do cliente.

**Quando usar:** Para registrar em logs ou diagnósticos qual revisão do toolkit está ativa nas chamadas.

**Rota da API:** Leitura local do campo guardado no cliente Go, sem requisição de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com a versão configurada do toolkit (padrão DefaultVersion).

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
fmt.Println(client.Version())
```

### Client.WaitPublishStatus

Acompanha uma publicação em FetchPublishStatus com espera exponencial até ficar pronta, chegar à caixa de entrada do app, falhar ou atingir o limite de tempo.

**Quando usar:** Logo após UploadVideoStream, PublishPhotos ou PublishVideo para saber com segurança o desfecho do processamento no TikTok.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WaitPublishStatus(ctx context.Context, in WaitPublishStatusInput) (PublishStatusResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PublishID` | `string` | Sim | Identificador obrigatório retornado por UploadVideoStream, PublishPhotos ou PublishVideo. |
| `in.Timeout` | `time.Duration` | Não | Tempo total máximo de espera antes de retornar ErrPublishPending (padrão 2 minutos). |
| `in.InitialInterval` | `time.Duration` | Não | Primeira pausa entre verificações (padrão 5 segundos, dobrando até 20 segundos). |
| `in.MaxAttempts` | `int` | Não | Limite máximo de consultas a FetchPublishStatus (0 aguarda até Timeout ou cancelamento). |

**Retorno:** `(PublishStatusResult, error)`. PublishStatusResult com State normalizado, RawStatus, PublicPostIDs, FailReason e logs, mais erro em falha ou timeout.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PublishID` | `string` | Identificador publish_id acompanhado. |
| `State` | `string` | Estado normalizado: "ready", "in_inbox", "processing" ou "failed". |
| `RawStatus` | `string` | Status exato devolvido pelo TikTok (como PUBLISH_COMPLETE ou SEND_TO_USER_INBOX). |
| `FailReason` | `string` | Motivo informado pelo TikTok quando State for "failed". |
| `PublicPostIDs` | `[]string` | Identificadores decimais exatos dos posts publicados quando a publicação fica pública. |
| `UploadedBytes` | `*int64` | Quantidade de bytes recebidos pelo TikTok, quando informada. |
| `Attempts` | `int` | Total de consultas feitas a FetchPublishStatus até o encerramento. |
| `LogID` | `string` | Identificador do log da última consulta de status no Composio. |
| `LogIDs` | `[]string` | Logs de todas as consultas de status executadas durante a espera. |
| `Raw` | `json.RawMessage` | Payload JSON da última consulta de status. |
| `Raws` | `[]json.RawMessage` | Payloads JSON de todas as tentativas de consulta. |

**Erros para tratar:**

- `ErrPublishFailed`: O TikTok encerrou o trabalho com FAILED; confira FailReason no resultado.
- `ErrPublishPending`: O processamento ainda estava em andamento quando Timeout, MaxAttempts ou o contexto encerrou.
- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
st, err := client.WaitPublishStatus(ctx, tiktok.WaitPublishStatusInput{
	PublishID:   "v_pub_file~v2-1.7300000000000000001",
	Timeout:     2 * time.Minute,
	MaxAttempts: 10,
})
if err != nil {
	return err
}
fmt.Println(st.State, st.PublicPostIDs)
```

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do TikTok no Composio enviado em todas as chamadas do cliente.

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
c, err := tiktok.NewClientFromEnv(tiktok.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão do usuário final no Composio enviado em cada execução do toolkit do TikTok.

**Quando usar:** Em aplicações multiusuário onde o Composio resolve a conta conectada a partir do identificador do usuário.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final registrado no Composio. |

**Retorno:** `Option`. Option que grava o usuário final padrão no cliente.

**Exemplo:**

```go
c, err := tiktok.NewClientFromEnv(tiktok.WithUserID("criador_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada (DefaultVersion) do toolkit do TikTok usada nas execuções do Composio.

**Quando usar:** Para fixar ou validar uma revisão diferente do toolkit do TikTok sem alterar o padrão do pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Texto não vazio com a versão do toolkit do TikTok. |

**Retorno:** `Option`. Option que substitui a versão do toolkit no cliente.

**Exemplo:**

```go
c, err := tiktok.NewClientFromEnv(tiktok.WithVersion("20261228_00"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Constrói um cliente tipado do TikTok apoiado em um cliente base *composio.Client já inicializado.

**Quando usar:** Quando sua aplicação reaproveita o mesmo *composio.Client entre vários SDKs ou aplica transporte HTTP próprio.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base *composio.Client já autenticado; não pode ser nulo. |
| `opts` | `...Option` | Não | Opções opcionais como WithConnectedAccountID, WithUserID e WithVersion. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para uso concorrente, ou erro se base ou alguma opção for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := tiktok.NewClient(
	base,
	tiktok.WithConnectedAccountID("ca_exemplo_01"),
	tiktok.WithUserID("criador_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa o cliente base do Composio e o cliente do TikTok lendo COMPOSIO_API_KEY e as variáveis COMPOSIO_TIKTOK_* do ambiente.

**Quando usar:** Na subida rápida de servidores, workers e CLIs que recebem credenciais e conta conectada pelo ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais que sobrescrevem os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para Client configurado, ou erro caso faltem credenciais obrigatórias ou alguma opção falhe.

**Erros para tratar:**

- `ErrProviderAPI`: A API do TikTok recusou a operação (por exemplo, escopo ausente, nível de privacidade bloqueado em aplicativo não auditado, cota excedida ou identificador inexistente). Extraia *ProviderError com errors.As para ler Code, Status, Message e LogID.
- `composio.ErrToolExecution`: O Composio bloqueou a execução antes de chamar o TikTok por conta conectada ausente, autenticação incompleta ou parâmetro obrigatório vazio. Inspecione ToolExecutionError.Message e LogID.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial passada ao cliente base.
- `composio.ErrRateLimited`: O limite de requisições do Composio ou do TikTok foi atingido (HTTP 429). Aguarde antes de repetir consultas.
- `composio.ErrServer`: O Composio retornou falha interna temporária (HTTP 5xx). Consultas podem ser repetidas com espera gradual; em uploads, publicações ou respostas de colaboração, confira a conta antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no TikTok se o envio ou a publicação já foi registrado antes de reenviar.

**Exemplo:**

```go
c, err := tiktok.NewClientFromEnv(tiktok.WithVersion(tiktok.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultPublishInitialInterval` | `-` | Espera inicial padrão de 5 segundos antes da segunda consulta em WaitPublishStatus. |
| `DefaultPublishTimeout` | `-` | Tempo máximo padrão de 2 minutos aguardando processamento em WaitPublishStatus. |
| `DefaultVersion` | `"20261228_00"` | Versão fixada do toolkit do TikTok no Composio ("20261228_00") usada por NewClient quando WithVersion não é informada. |
| `MaxCaptionUTF16` | `2200` | Limite máximo de 2.200 unidades UTF-16 aceito na legenda de vídeos enviados ao TikTok. |
| `MaxChunkSizeBytes` | `64_000_000` | Tamanho máximo de 64.000.000 bytes (64 MB) permitido por parte em uploads fracionados de vídeo. |
| `MaxListVideosPageSize` | `20` | Quantidade máxima de 20 vídeos por página aceita em ListVideos. |
| `MaxPhotoDescriptionUTF16` | `4000` | Limite máximo de 4.000 unidades UTF-16 na descrição de publicações de fotos. |
| `MaxPhotoImages` | `35` | Limite máximo de 35 URLs de fotos aceitas em uma única publicação de fotos no TikTok. |
| `MaxPhotoTitleUTF16` | `90` | Limite máximo de 90 unidades UTF-16 no título de uma publicação de fotos. |
| `MaxPublishPollInterval` | `-` | Teto de 20 segundos para o intervalo exponencial entre verificações em WaitPublishStatus. |
| `MaxQueryVideoIDs` | `20` | Limite máximo de 20 identificadores de vídeo por consulta em QueryVideos. |
| `MinChunkSizeBytes` | `5_000_000` | Tamanho mínimo de 5.000.000 bytes (5 MB) permitido por parte em uploads fracionados de vídeo. |
| `MinPhotoImages` | `1` | Quantidade mínima de 1 URL de imagem exigida em publicações de fotos. |
| `PhotoModeDirectPost` | `"DIRECT_POST"` | Modo "DIRECT_POST" que publica as fotos diretamente no perfil do criador. |
| `PhotoModeMediaUpload` | `"MEDIA_UPLOAD"` | Modo "MEDIA_UPLOAD" que envia as fotos como rascunho na caixa de entrada do aplicativo TikTok. |
| `PrivacyFollowerOfCreator` | `"FOLLOWER_OF_CREATOR"` | Nível "FOLLOWER_OF_CREATOR" que restringe a visualização da publicação apenas aos seguidores da conta. |
| `PrivacyMutualFollowFriends` | `"MUTUAL_FOLLOW_FRIENDS"` | Nível "MUTUAL_FOLLOW_FRIENDS" que limita a visualização a amigos que se seguem mutuamente. |
| `PrivacyPublicToEveryone` | `"PUBLIC_TO_EVERYONE"` | Nível "PUBLIC_TO_EVERYONE" que torna a publicação visível para qualquer pessoa no TikTok. |
| `PrivacySelfOnly` | `"SELF_ONLY"` | Nível "SELF_ONLY" que mantém a publicação visível somente para o dono da conta. |
| `PublishStateFailed` | `"failed"` | Estado normalizado "failed" devolvido por WaitPublishStatus quando o TikTok relata falha definitiva. |
| `PublishStateInInbox` | `"in_inbox"` | Estado normalizado "in_inbox" indicando que o vídeo ou foto chegou como rascunho na caixa de entrada do app TikTok. |
| `PublishStateProcessing` | `"processing"` | Estado normalizado "processing" indicando que o TikTok ainda está baixando, processando ou moderando o conteúdo. |
| `PublishStateReady` | `"ready"` | Estado normalizado "ready" indicando que a publicação terminou e está concluída (PUBLISH_COMPLETE). |
| `SlugAddDataRequest` | `"TIKTOK_ADD_DATA_REQUEST"` | Identificador TIKTOK_ADD_DATA_REQUEST da ferramenta que solicita uma exportação de dados da conta. |
| `SlugCancelDataRequest` | `"TIKTOK_CANCEL_DATA_REQUEST"` | Identificador TIKTOK_CANCEL_DATA_REQUEST da ferramenta que cancela um pedido de exportação de dados em andamento. |
| `SlugCancelURLPull` | `"TIKTOK_CANCEL_URL_PULL"` | Identificador TIKTOK_CANCEL_URL_PULL da ferramenta que interrompe a importação de vídeo ou foto via URL. |
| `SlugCheckCollabEligibility` | `"TIKTOK_CHECK_COLLAB_ELIGIBILITY"` | Identificador TIKTOK_CHECK_COLLAB_ELIGIBILITY da ferramenta que verifica se a conta pode participar de colaborações. |
| `SlugCheckCollabUsername` | `"TIKTOK_CHECK_COLLAB_USERNAME"` | Identificador TIKTOK_CHECK_COLLAB_USERNAME da ferramenta que verifica se outro @usuário pode ser convidado para colaboração. |
| `SlugCheckDataRequest` | `"TIKTOK_CHECK_DATA_REQUEST"` | Identificador TIKTOK_CHECK_DATA_REQUEST da ferramenta que acompanha o andamento de um pedido de exportação de dados. |
| `SlugDownloadUserData` | `"TIKTOK_DOWNLOAD_USER_DATA"` | Identificador TIKTOK_DOWNLOAD_USER_DATA da ferramenta que baixa o arquivo pronto de uma exportação de dados. |
| `SlugFetchPublishStatus` | `"TIKTOK_FETCH_PUBLISH_STATUS"` | Identificador TIKTOK_FETCH_PUBLISH_STATUS da ferramenta que consulta o estado de processamento de um publish_id. |
| `SlugGetCollabInvitationStatus` | `"TIKTOK_GET_COLLAB_INVITATION_STATUS"` | Identificador TIKTOK_GET_COLLAB_INVITATION_STATUS da ferramenta que consulta o status do convite de colaboração de um vídeo. |
| `SlugGetOEmbed` | `"TIKTOK_GET_OEMBED"` | Identificador TIKTOK_GET_OEMBED da ferramenta que gera o código HTML incorporável (oEmbed) de um vídeo ou perfil público. |
| `SlugGetUserStats` | `"TIKTOK_GET_USER_STATS"` | Identificador TIKTOK_GET_USER_STATS da ferramenta que retorna dados e contadores do perfil autenticado (seguidores, curtidas, vídeos). |
| `SlugLeaveCollaboration` | `"TIKTOK_LEAVE_COLLABORATION"` | Identificador TIKTOK_LEAVE_COLLABORATION da ferramenta que retira definitivamente a conta de uma colaboração aceita. |
| `SlugListCollabInvitations` | `"TIKTOK_LIST_COLLAB_INVITATIONS"` | Identificador TIKTOK_LIST_COLLAB_INVITATIONS da ferramenta que lista convites de colaboração recebidos pela conta. |
| `SlugListCollabPosts` | `"TIKTOK_LIST_COLLAB_POSTS"` | Identificador TIKTOK_LIST_COLLAB_POSTS da ferramenta que lista publicações em colaboração vinculadas à conta. |
| `SlugListVideos` | `"TIKTOK_LIST_VIDEOS"` | Identificador TIKTOK_LIST_VIDEOS da ferramenta que pagina os vídeos públicos do perfil autenticado. |
| `SlugPublishPhoto` | `"TIKTOK_POST_PHOTO"` | Identificador TIKTOK_POST_PHOTO da ferramenta que envia de 1 a 35 fotos por URL como rascunho ou publicação direta. |
| `SlugPublishVideo` | `"TIKTOK_PUBLISH_VIDEO"` | Identificador TIKTOK_PUBLISH_VIDEO da ferramenta que inicia a publicação de um vídeo a partir de uma URL pública. |
| `SlugQueryCreatorInfo` | `"TIKTOK_QUERY_CREATOR_INFO"` | Identificador TIKTOK_QUERY_CREATOR_INFO da ferramenta que consulta as regras e níveis de privacidade permitidos para a conta. |
| `SlugQueryVideos` | `"TIKTOK_QUERY_VIDEOS"` | Identificador TIKTOK_QUERY_VIDEOS da ferramenta que busca metadados e métricas detalhadas de até 20 vídeos por ID. |
| `SlugRespondToCollabInvitation` | `"TIKTOK_RESPOND_TO_COLLAB_INVITATION"` | Identificador TIKTOK_RESPOND_TO_COLLAB_INVITATION da ferramenta que aceita ou recusa um convite de colaboração. |
| `SlugUploadVideo` | `"TIKTOK_UPLOAD_VIDEO"` | Identificador TIKTOK_UPLOAD_VIDEO da ferramenta que envia um arquivo de vídeo ao TikTok como rascunho ou post direto. |
| `SlugUploadVideos` | `"TIKTOK_UPLOAD_VIDEOS"` | Identificador TIKTOK_UPLOAD_VIDEOS da ferramenta que envia vários arquivos de vídeo em paralelo ao TikTok. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrConfirmationRequired` | LeaveCollab foi chamado sem ConfirmLeave igual a true. Como sair de uma colaboração é definitivo, confirme explicitamente antes de executar. |
| `ErrInvalidPhotoMode` | O modo informado em PublishPhotos não é vazio, MEDIA_UPLOAD nem DIRECT_POST. Escolha um dos dois modos aceitos pelo TikTok. |
| `ErrInvalidPhotoURL` | Uma das URLs enviadas em PublishPhotos está vazia, malformada, fora de HTTPS ou contém caracteres de controle. Corrija os links antes de enviar. |
| `ErrInvalidPrivacyLevel` | O nível de privacidade informado não corresponde a nenhum dos quatro valores aceitos pela API do TikTok. |
| `ErrMissingResultField` | A ferramenta concluiu sem devolver um identificador essencial (como publish_id ou id do vídeo). Confira a conta no TikTok antes de repetir a escrita. |
| `ErrPrivacyLevelNotAllowed` | O nível de privacidade pedido não está habilitado para esta conta segundo QueryCreatorInfo (apps não auditados permitem apenas SELF_ONLY). |
| `ErrProviderAPI` | A API do TikTok recusou a operação por permissão, privacidade, cota ou recurso inválido. Extraia *ProviderError com errors.As para ler Code, Status e Message. |
| `ErrPublishFailed` | O TikTok relatou status FAILED ao processar a publicação. Leia FailReason no resultado retornado para corrigir o arquivo ou os metadados. |
| `ErrPublishPending` | O tempo limite, o máximo de tentativas ou o contexto encerrou antes de o TikTok concluir o processamento. Guarde o publish_id para consultar depois. |
| `ErrRepeatedCursor` | ListVideos repetiu o mesmo cursor de paginação em páginas seguidas. RecentVideosSummary interrompeu o laço preservando os vídeos já lidos. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu sem erro, mas em um formato JSON inesperado para o atalho. Inspecione Raw e LogID no resultado retornado. |

