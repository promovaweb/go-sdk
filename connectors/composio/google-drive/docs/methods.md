# Referência de métodos do Google Drive (Composio) SDK para Go

SDK da Promovaweb para você integrar o Google Drive pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.AddFileSharingPreference`](methods/client.md#clientaddfilesharingpreference): Configura compartilhamento de um arquivo pela rota legada, podendo liberar leitura ou edição para usuários, grupos, domínio, link público ou transferir a propriedade (prefira Share ou CreatePermission em integrações novas).
  - [`Client.AddParent`](methods/client.md#clientaddparent): Vincula um arquivo a uma pasta pai pela camada da API v2 do Google Drive.
  - [`Client.AddProperty`](methods/client.md#clientaddproperty): Grava uma nova propriedade personalizada de chave e valor em um arquivo usando a API v2.
  - [`Client.BatchGetSpreadsheetValues`](methods/client.md#clientbatchgetspreadsheetvalues): Lê os valores de vários intervalos de uma planilha Google Sheets em uma única chamada.
  - [`Client.BatchUpdateSpreadsheetValues`](methods/client.md#clientbatchupdatespreadsheetvalues): Grava valores em múltiplos intervalos de uma planilha Google Sheets de uma só vez.
  - [`Client.ClearSpreadsheetValues`](methods/client.md#clientclearspreadsheetvalues): Limpa os valores das células no intervalo informado de uma planilha, preservando a formatação visual.
  - [`Client.CopyFile`](methods/client.md#clientcopyfile): Duplica um arquivo no Google Drive informando opcionalmente um novo título pela ferramenta legada (em novos projetos prefira CopyFileAdvanced).
  - [`Client.CopyFileAdvanced`](methods/client.md#clientcopyfileadvanced): Cria uma cópia de um arquivo com controle completo de nome, pasta de destino, descrição, propriedades, favorito e restrições de cópia.
  - [`Client.CreateComment`](methods/client.md#clientcreatecomment): Publica um novo comentário em um arquivo do Google Drive, com suporte a trecho citado e âncora no documento.
  - [`Client.CreateDrive`](methods/client.md#clientcreatedrive): Cria um novo Drive compartilhado na conta Google Workspace com nome, cor ou tema opcionais.
  - [`Client.CreateFile`](methods/client.md#clientcreatefile): Cria um arquivo ou pasta no Google Drive definindo nome, tipo MIME, pastas pai, descrição e arquivo opcional enviado via Composio.
  - [`Client.CreateFileFromText`](methods/client.md#clientcreatefilefromtext): Gera um novo arquivo no Google Drive gravando diretamente o conteúdo textual fornecido.
  - [`Client.CreateFolder`](methods/client.md#clientcreatefolder): Cria uma nova pasta no Google Drive na raiz ou dentro da pasta pai indicada.
  - [`Client.CreatePermission`](methods/client.md#clientcreatepermission): Adiciona uma permissão de acesso em um arquivo ou Drive compartilhado, podendo notificar por e-mail, liberar acesso público com type anyone ou transferir a propriedade do item sem travas extras.
  - [`Client.CreatePermissionsBatch`](methods/client.md#clientcreatepermissionsbatch): Aplica várias regras de compartilhamento em lote, podendo conceder acesso a múltiplos usuários, grupos, domínios ou links públicos de uma só vez.
  - [`Client.CreateReply`](methods/client.md#clientcreatereply): Adiciona uma resposta a um comentário existente em um arquivo, podendo também resolver ou reabrir a discussão.
  - [`Client.CreateShortcut`](methods/client.md#clientcreateshortcut): Cria um atalho no Google Drive apontando para outro arquivo ou pasta sem duplicar o conteúdo original.
  - [`Client.CreateTeamDrive`](methods/client.md#clientcreateteamdrive): Cria um Team Drive pela ação descontinuada da API antiga (substituída por CreateDrive).
  - [`Client.DeleteChild`](methods/client.md#clientdeletechild): Remove a associação de um arquivo filho de dentro de uma pasta usando a API v2, sem apagar o arquivo do Drive se ele tiver outro vínculo.
  - [`Client.DeleteComment`](methods/client.md#clientdeletecomment): Exclui permanentemente um comentário de um arquivo sem possibilidade de recuperação pela lixeira.
  - [`Client.DeleteDrive`](methods/client.md#clientdeletedrive): Remove definitivamente um Drive compartilhado; quando AllowItemDeletion é verdadeiro, apaga também os itens internos sem recuperação.
  - [`Client.DeleteFile`](methods/client.md#clientdeletefile): Apaga um arquivo de forma permanente e irreversível, pulando a lixeira, pela ação legada (prefira DeleteFileOrFolder ou TrashFile quando quiser reversibilidade).
  - [`Client.DeleteFileOrFolder`](methods/client.md#clientdeletefileorfolder): Exclui permanentemente um arquivo ou uma pasta inteira do Google Drive sem enviá-los para a lixeira.
  - [`Client.DeleteParent`](methods/client.md#clientdeleteparent): Retira uma pasta pai da lista de pastas associadas a um arquivo através da API v2.
  - [`Client.DeletePermission`](methods/client.md#clientdeletepermission): Revoga imediatamente uma permissão de acesso específica de um arquivo, pasta ou Drive compartilhado.
  - [`Client.DeleteProperty`](methods/client.md#clientdeleteproperty): Remove uma propriedade personalizada de chave e valor de um arquivo via API v2.
  - [`Client.DeleteReply`](methods/client.md#clientdeletereply): Apaga definitivamente uma resposta vinculada a um comentário de arquivo, sem opção de desfazer.
  - [`Client.DeleteRevision`](methods/client.md#clientdeleterevision): Remove permanentemente uma revisão histórica específica de um arquivo binário, sem possibilidade de restauração.
  - [`Client.DeleteTeamDrive`](methods/client.md#clientdeleteteamdrive): Exclui permanentemente um Team Drive usando a ferramenta descontinuada (substituída por DeleteDrive).
  - [`Client.Download`](methods/client.md#clientdownload): Obtém o conteúdo em bytes ou a URL assinada de download de um arquivo do Google Drive, exportando automaticamente quando ExportMIMEType é preenchido.
  - [`Client.DownloadFile`](methods/client.md#clientdownloadfile): Solicita à Composio o download de um arquivo do Google Drive, devolvendo conteúdo inline ou link assinado em JSON bruto.
  - [`Client.DownloadFileOperation`](methods/client.md#clientdownloadfileoperation): Inicia uma operação assíncrona de download de um arquivo ou de uma revisão específica no Google Drive.
  - [`Client.DownloadFileRevision`](methods/client.md#clientdownloadfilerevision): Baixa o conteúdo de uma revisão histórica específica de um arquivo armazenado no Google Drive.
  - [`Client.DownloadFileV2`](methods/client.md#clientdownloadfilev2): Recupera o conteúdo de um arquivo pela rota legada de download (prefira Download, DownloadTo ou DownloadFile).
  - [`Client.DownloadTo`](methods/client.md#clientdownloadto): Baixa ou exporta um arquivo do Google Drive e grava os bytes diretamente no escritor de destino, validando integridade de tamanho e tempo de inatividade sem vazar URLs assinadas.
  - [`Client.EditFile`](methods/client.md#clienteditfile): Sobrescreve o conteúdo textual de um arquivo já existente no Google Drive mantendo o mesmo identificador.
  - [`Client.EmptyTrash`](methods/client.md#clientemptytrash): Esvazia a lixeira de forma permanente e irreversível, apagando todos os arquivos descartados da conta ou do Drive compartilhado indicado.
  - [`Client.ExportWorkspaceFile`](methods/client.md#clientexportworkspacefile): Converte e exporta um documento nativo do Google Docs, Sheets ou Slides para o formato MIME escolhido, como PDF, DOCX ou CSV.
  - [`Client.FindFile`](methods/client.md#clientfindfile): Executa pesquisas avançadas de arquivos e pastas usando a sintaxe de consulta do Google Drive, ordenação e suporte a Drives compartilhados.
  - [`Client.FindFolder`](methods/client.md#clientfindfolder): Localiza pastas no Google Drive filtrando por nome exato, trecho do nome, pasta pai, favoritos ou data de modificação.
  - [`Client.GenerateIDs`](methods/client.md#clientgenerateids): Reserva antecipadamente uma quantidade de identificadores válidos do Google Drive para uso em criações futuras.
  - [`Client.GetAbout`](methods/client.md#clientgetabout): Consulta dados da conta conectada, cota total e usada de armazenamento, limites de upload e formatos de importação e exportação aceitos.
  - [`Client.GetApp`](methods/client.md#clientgetapp): Obtém metadados de um aplicativo de terceiros instalado ou integrado ao Google Drive pelo identificador.
  - [`Client.GetChange`](methods/client.md#clientgetchange): Busca uma única alteração histórica pelo ID usando a rota descontinuada da API v2 (prefira ListChanges com token de página).
  - [`Client.GetChangesStartPageToken`](methods/client.md#clientgetchangesstartpagetoken): Retorna o token de página inicial que marca o ponto de partida para acompanhar mudanças futuras na conta ou em um Drive compartilhado.
  - [`Client.GetChild`](methods/client.md#clientgetchild): Confirma pela API v2 se um determinado arquivo ou subpasta está vinculado como filho de uma pasta específica.
  - [`Client.GetComment`](methods/client.md#clientgetcomment): Recupera o texto, autor, estado e respostas de um comentário específico em um arquivo.
  - [`Client.GetDocument`](methods/client.md#clientgetdocument): Lê a estrutura completa, parágrafos, tabelas e abas opcionais de um documento nativo do Google Docs.
  - [`Client.GetDrive`](methods/client.md#clientgetdrive): Consulta nome, aparência, restrições e capacidades de um Drive compartilhado específico.
  - [`Client.GetFileMetadata`](methods/client.md#clientgetfilemetadata): Obtém os metadados completos de um arquivo ou pasta, como nome, tamanho, proprietários, pastas pai, links e rótulos.
  - [`Client.GetFileProperty`](methods/client.md#clientgetfileproperty): Lê o valor de uma propriedade personalizada específica gravada em um arquivo via API v2.
  - [`Client.GetFileV2`](methods/client.md#clientgetfilev2): Busca metadados de um arquivo no formato antigo da API v2 (ação descontinuada; prefira GetFileMetadata).
  - [`Client.GetForm`](methods/client.md#clientgetform): Carrega o título, descrição, perguntas e configurações de um formulário do Google Forms.
  - [`Client.GetParent`](methods/client.md#clientgetparent): Verifica pela API v2 a referência entre um arquivo e uma pasta pai específica.
  - [`Client.GetPermission`](methods/client.md#clientgetpermission): Inspeciona os detalhes de uma permissão de acesso individual, incluindo papel, destinatário, expiração e herança.
  - [`Client.GetPermissionIDForEmail`](methods/client.md#clientgetpermissionidforemail): Converte um endereço de e-mail no identificador numérico de permissão usado pelo Google Drive.
  - [`Client.GetPresentation`](methods/client.md#clientgetpresentation): Obtém os slides, layouts, textos e metadados de uma apresentação do Google Slides.
  - [`Client.GetPresentationPageThumbnail`](methods/client.md#clientgetpresentationpagethumbnail): Gera a URL da imagem miniatura de um slide específico de uma apresentação do Google Slides no tamanho escolhido.
  - [`Client.GetReply`](methods/client.md#clientgetreply): Busca o texto, autor e datas de uma resposta individual pertencente a um comentário de arquivo.
  - [`Client.GetRevision`](methods/client.md#clientgetrevision): Consulta os metadados de uma revisão específica de um arquivo, incluindo autor da alteração, tamanho e retenção.
  - [`Client.GetSpreadsheet`](methods/client.md#clientgetspreadsheet): Recupera propriedades, lista de abas, intervalos nomeados e opcionalmente a grade de células de uma planilha Google Sheets.
  - [`Client.GetSpreadsheetValues`](methods/client.md#clientgetspreadsheetvalues): Lê os valores das células de um único intervalo em uma planilha Google Sheets.
  - [`Client.GetTeamDrive`](methods/client.md#clientgetteamdrive): Consulta dados de um Team Drive pela rota descontinuada (substituída por GetDrive).
  - [`Client.HideDrive`](methods/client.md#clienthidedrive): Oculta um Drive compartilhado da listagem padrão do usuário sem remover arquivos nem revogar permissões.
  - [`Client.InsertChild`](methods/client.md#clientinsertchild): Adiciona um arquivo existente como item filho dentro de uma pasta através da API v2.
  - [`Client.ListAccessProposals`](methods/client.md#clientlistaccessproposals): Lista pedidos pendentes de pessoas solicitando acesso a um arquivo no Google Drive.
  - [`Client.ListApprovals`](methods/client.md#clientlistapprovals): Lista os fluxos formais de aprovação de documentos vinculados a um arquivo no Google Workspace.
  - [`Client.ListChanges`](methods/client.md#clientlistchanges): Pagina todas as criações, edições, movimentações e exclusões ocorridas no Google Drive a partir de um token de página.
  - [`Client.ListChildrenV2`](methods/client.md#clientlistchildrenv2): Lista os itens contidos em uma pasta específica usando a camada da API v2, com filtro opcional e ordenação.
  - [`Client.ListComments`](methods/client.md#clientlistcomments): Pagina os comentários publicados em um arquivo, permitindo filtrar por data de modificação ou incluir excluídos.
  - [`Client.ListFileLabels`](methods/client.md#clientlistfilelabels): Retorna os rótulos corporativos do Google Workspace atualmente aplicados a um arquivo e seus campos preenchidos.
  - [`Client.ListFileProperties`](methods/client.md#clientlistfileproperties): Lista todas as propriedades personalizadas de chave e valor gravadas em um arquivo pela API v2.
  - [`Client.ListFiles`](methods/client.md#clientlistfiles): Lista arquivos e pastas pela ferramenta legada do toolkit (substituída por FindFile e pelo atalho Search).
  - [`Client.ListFormResponses`](methods/client.md#clientlistformresponses): Recupera as respostas enviadas a um Google Forms, com filtro opcional por data de submissão e paginação.
  - [`Client.ListLabelDefinitions`](methods/client.md#clientlistlabeldefinitions): Lista o catálogo de definições de rótulos corporativos disponíveis no domínio Google Workspace.
  - [`Client.ListPermissions`](methods/client.md#clientlistpermissions): Lista todas as pessoas, grupos, domínios e links públicos que possuem acesso a um arquivo, pasta ou Drive compartilhado.
  - [`Client.ListReplies`](methods/client.md#clientlistreplies): Pagina todas as respostas associadas a um comentário específico de um arquivo.
  - [`Client.ListRevisions`](methods/client.md#clientlistrevisions): Retorna o histórico de revisões salvas de um arquivo no Google Drive com paginação.
  - [`Client.ListSharedDrives`](methods/client.md#clientlistshareddrives): Enumera os Drives compartilhados aos quais a conta conectada ou o administrador de domínio tem acesso.
  - [`Client.ListTeamDrives`](methods/client.md#clientlistteamdrives): Lista Team Drives pela ferramenta descontinuada (substituída por ListSharedDrives).
  - [`Client.MakeFolder`](methods/client.md#clientmakefolder): Cria uma nova pasta no Google Drive e devolve o identificador, nome e link de visualização já extraídos da resposta.
  - [`Client.ModifyFileLabels`](methods/client.md#clientmodifyfilelabels): Adiciona, atualiza ou remove rótulos corporativos e seus campos estruturados em um arquivo do Google Drive.
  - [`Client.MoveFile`](methods/client.md#clientmovefile): Transfere um arquivo de uma pasta para outra adicionando a pasta de destino e removendo as pastas anteriores.
  - [`Client.ParseFile`](methods/client.md#clientparsefile): Extrai ou exporta o conteúdo de um arquivo pela rota legada (descontinuada; prefira Download, DownloadTo ou ExportWorkspaceFile).
  - [`Client.PatchPermission`](methods/client.md#clientpatchpermission): Altera parcialmente uma permissão existente, ajustando papel, prazo de expiração ou transferindo a propriedade do arquivo para outro usuário.
  - [`Client.PatchProperty`](methods/client.md#clientpatchproperty): Atualiza parcialmente o valor ou a visibilidade de uma propriedade personalizada de arquivo na API v2.
  - [`Client.ReadSpreadsheetValues`](methods/client.md#clientreadspreadsheetvalues): Lê valores de um ou mais intervalos de uma planilha Google Sheets com controle de orientação e renderização.
  - [`Client.ResumableUpload`](methods/client.md#clientresumableupload): Envia arquivos ao Google Drive usando sessão retomável em blocos a partir de uma referência já gravada na Composio.
  - [`Client.Search`](methods/client.md#clientsearch): Pesquisa arquivos e pastas no Google Drive e devolve os itens já decodificados com cursor de paginação.
  - [`Client.Share`](methods/client.md#clientshare): Concede permissão de acesso a um arquivo ou pasta, exigindo confirmação explícita antes de liberar acesso público por link ou transferir a propriedade do item.
  - [`Client.StopWatchChannel`](methods/client.md#clientstopwatchchannel): Encerra um canal ativo de notificações push do Google Drive para interromper o envio de webhooks.
  - [`Client.TrashFile`](methods/client.md#clienttrashfile): Move um arquivo ou pasta para a lixeira de maneira reversível, permitindo restauração posterior com UntrashFile.
  - [`Client.UnhideDrive`](methods/client.md#clientunhidedrive): Torna novamente visível na lista padrão um Drive compartilhado que havia sido ocultado com HideDrive.
  - [`Client.UntrashFile`](methods/client.md#clientuntrashfile): Retira um arquivo ou pasta da lixeira e devolve o item ao estado ativo no Google Drive.
  - [`Client.UpdateComment`](methods/client.md#clientupdatecomment): Substitui o texto de um comentário existente em um arquivo do Google Drive.
  - [`Client.UpdateDrive`](methods/client.md#clientupdatedrive): Altera nome, cor, tema, visibilidade ou restrições de segurança de um Drive compartilhado existente.
  - [`Client.UpdateFileMetadataPatch`](methods/client.md#clientupdatefilemetadatapatch): Aplica atualização parcial nos metadados de um arquivo usando a API v2, incluindo título, descrição, propriedades e texto indexável.
  - [`Client.UpdateFileProperty`](methods/client.md#clientupdatefileproperty): Substitui integralmente uma propriedade personalizada de um arquivo usando a API v2.
  - [`Client.UpdateFilePut`](methods/client.md#clientupdatefileput): Atualiza metadados principais de um arquivo, como nome, descrição, favorito, pastas pai e bloqueio de cópia por leitores.
  - [`Client.UpdateFileRevisionMetadata`](methods/client.md#clientupdatefilerevisionmetadata): Ajusta as configurações de publicação externa e retenção permanente de uma revisão específica de arquivo.
  - [`Client.UpdatePermission`](methods/client.md#clientupdatepermission): Atualiza os campos de uma permissão existente no arquivo, podendo alterar o papel, remover expiração ou transferir a propriedade para o destinatário.
  - [`Client.UpdateReply`](methods/client.md#clientupdatereply): Edita o texto de uma resposta já publicada em um comentário de arquivo.
  - [`Client.UpdateSpreadsheetValues`](methods/client.md#clientupdatespreadsheetvalues): Grava novos valores em um intervalo específico de uma planilha Google Sheets sobrescrevendo o conteúdo anterior das células.
  - [`Client.UpdateTeamDrive`](methods/client.md#clientupdateteamdrive): Atualiza nome, aparência ou restrições de um Team Drive pela ferramenta descontinuada (substituída por UpdateDrive).
  - [`Client.UploadFile`](methods/client.md#clientuploadfile): Envia um arquivo de até 5 MiB para o Google Drive a partir de uma referência já carregada no armazenamento da Composio.
  - [`Client.UploadFromURL`](methods/client.md#clientuploadfromurl): Baixa um arquivo diretamente de uma URL HTTPS externa e o grava no Google Drive sem passar os bytes pelo seu servidor.
  - [`Client.UploadStream`](methods/client.md#clientuploadstream): Transfere os bytes de um leitor em fluxo para o armazenamento temporário da Composio e cria o arquivo no Google Drive, trocando para envio retomável acima de 5 MiB.
  - [`Client.UploadUpdateFile`](methods/client.md#clientuploadupdatefile): Substitui o conteúdo binário de um arquivo já existente no Google Drive preservando o mesmo ID, links compartilhados e histórico de revisões.
  - [`Client.Version`](methods/client.md#clientversion): Informa qual versão do toolkit do Google Drive está ativa no cliente atual.
  - [`Client.WatchChanges`](methods/client.md#clientwatchchanges): Abre um canal de notificações push para avisar seu webhook sempre que houver alterações na conta ou em um Drive compartilhado.
  - [`Client.WatchFile`](methods/client.md#clientwatchfile): Registra um canal de notificações push para enviar eventos ao seu webhook sempre que um arquivo específico for modificado.
  - [`Client.WriteSpreadsheetValues`](methods/client.md#clientwritespreadsheetvalues): Escreve uma matriz de valores em um intervalo específico de uma planilha Google Sheets conforme a orientação escolhida.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define a conta conectada padrão do Google Drive na Composio usada em todas as execuções do cliente.
  - [`WithUserID`](#withuserid): Configura o identificador padrão de usuário final enviado à Composio em cada ferramenta executada.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do toolkit do Google Drive usada pelo cliente nas chamadas à Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Monta um cliente do Google Drive usando uma instância já configurada do cliente base da Composio e opções adicionais.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa automaticamente o cliente Composio e o cliente Google Drive lendo credenciais e padrões das variáveis de ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithConnectedAccountID

Define a conta conectada padrão do Google Drive na Composio usada em todas as execuções do cliente.

**Quando usar:** Aplique ao criar o cliente quando todas as operações pertencem a uma mesma conta Google autorizada.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio da conta conectada na Composio, como ca_exemplo_01. |

**Retorno:** `Option`. Opção de configuração aceita por NewClient e NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := drive.NewClient(cc, drive.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão de usuário final enviado à Composio em cada ferramenta executada.

**Quando usar:** Necessário em ambientes multiusuário nos quais a Composio resolve a conta conectada a partir do usuário final.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final registrado na Composio. |

**Retorno:** `Option`. Opção de configuração para passar em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := drive.NewClient(cc, drive.WithUserID("usr_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada do toolkit do Google Drive usada pelo cliente nas chamadas à Composio.

**Quando usar:** Recorra a esta opção ao testar uma versão específica do toolkit ou fixar uma revisão diferente de DefaultVersion.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Código de versão não vazio do toolkit do Google Drive na Composio. |

**Retorno:** `Option`. Opção de configuração aplicável na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := drive.NewClient(cc, drive.WithVersion(drive.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Monta um cliente do Google Drive usando uma instância já configurada do cliente base da Composio e opções adicionais.

**Quando usar:** Prefira este construtor quando sua aplicação já mantém um cliente Composio compartilhado entre vários toolkits.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base da Composio já autenticado que fará as chamadas à API. |
| `opts` | `...Option` | Não | Opções funcionais para definir conta conectada, usuário final ou versão do toolkit. |

**Retorno:** `(*Client, error)`. Ponteiro para o cliente configurado do Google Drive e erro se o cliente base ou alguma opção for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := drive.NewClient(cc,
	drive.WithConnectedAccountID("ca_exemplo_01"),
	drive.WithUserID("usr_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa automaticamente o cliente Composio e o cliente Google Drive lendo credenciais e padrões das variáveis de ambiente.

**Quando usar:** Ideal em serviços, workers e CLIs que recebem COMPOSIO_API_KEY e COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID pelo ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções opcionais que sobrescrevem os valores carregados das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. Cliente pronto para executar ferramentas do Google Drive e erro caso falte configuração obrigatória.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
drv, err := drive.NewClientFromEnv(
	drive.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(drv.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultDownloadIdleTimeout` | `-` | Tempo padrão de 30 segundos sem atividade de rede aplicado por DownloadTo ao conectar, aguardar cabeçalhos e ler bytes de uma URL assinada. |
| `DefaultVersion` | `"20261228_00"` | Versão fixada do toolkit do Google Drive na Composio (20261228_00) usada por NewClient quando WithVersion não é fornecida. |
| `MaxSimpleUploadBytes` | `-` | Limite de 5 MiB para envio simples via UploadFile; acima desse tamanho, UploadStream troca automaticamente para envio retomável. |
| `SlugAddFileSharingPreference` | `"GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE"` | Identificador GOOGLEDRIVE_ADD_FILE_SHARING_PREFERENCE da ferramenta legada que configura preferência de compartilhamento de um arquivo. |
| `SlugAddParent` | `"GOOGLEDRIVE_ADD_PARENT"` | Identificador GOOGLEDRIVE_ADD_PARENT da ferramenta da API v2 que vincula um arquivo a uma pasta pai. |
| `SlugAddProperty` | `"GOOGLEDRIVE_ADD_PROPERTY"` | Identificador GOOGLEDRIVE_ADD_PROPERTY da ferramenta da API v2 que adiciona uma propriedade personalizada a um arquivo. |
| `SlugBatchGetSpreadsheetValues` | `"GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES"` | Identificador GOOGLEDRIVE_BATCH_GET_SPREADSHEET_VALUES da ferramenta que lê vários intervalos de uma planilha Google em uma só chamada. |
| `SlugBatchUpdateSpreadsheetValues` | `"GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES"` | Identificador GOOGLEDRIVE_BATCH_UPDATE_SPREADSHEET_VALUES da ferramenta que atualiza múltiplos intervalos de células de uma planilha em lote. |
| `SlugClearSpreadsheetValues` | `"GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES"` | Identificador GOOGLEDRIVE_CLEAR_SPREADSHEET_VALUES da ferramenta que apaga definitivamente os valores de um intervalo em uma planilha. |
| `SlugCopyFile` | `"GOOGLEDRIVE_COPY_FILE"` | Identificador GOOGLEDRIVE_COPY_FILE da ferramenta legada de cópia simples de arquivo no Google Drive. |
| `SlugCopyFileAdvanced` | `"GOOGLEDRIVE_COPY_FILE_ADVANCED"` | Identificador GOOGLEDRIVE_COPY_FILE_ADVANCED da ferramenta que duplica um arquivo permitindo definir pasta de destino, metadados e rótulos. |
| `SlugCreateComment` | `"GOOGLEDRIVE_CREATE_COMMENT"` | Identificador GOOGLEDRIVE_CREATE_COMMENT da ferramenta que publica um novo comentário em um arquivo. |
| `SlugCreateDrive` | `"GOOGLEDRIVE_CREATE_DRIVE"` | Identificador GOOGLEDRIVE_CREATE_DRIVE da ferramenta que cria um novo Drive compartilhado. |
| `SlugCreateFile` | `"GOOGLEDRIVE_CREATE_FILE"` | Identificador GOOGLEDRIVE_CREATE_FILE da ferramenta que cria um arquivo ou pasta no Google Drive com metadados e conteúdo opcional. |
| `SlugCreateFileFromText` | `"GOOGLEDRIVE_CREATE_FILE_FROM_TEXT"` | Identificador GOOGLEDRIVE_CREATE_FILE_FROM_TEXT da ferramenta que cria um arquivo no Google Drive a partir de texto puro. |
| `SlugCreateFolder` | `"GOOGLEDRIVE_CREATE_FOLDER"` | Identificador GOOGLEDRIVE_CREATE_FOLDER da ferramenta que cria uma nova pasta na raiz ou dentro de outra pasta. |
| `SlugCreatePermission` | `"GOOGLEDRIVE_CREATE_PERMISSION"` | Identificador GOOGLEDRIVE_CREATE_PERMISSION da ferramenta que concede acesso a usuário, grupo, domínio ou qualquer pessoa com o link. |
| `SlugCreatePermissionsBatch` | `"GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH"` | Identificador GOOGLEDRIVE_CREATE_PERMISSIONS_BATCH da ferramenta que aplica várias permissões de acesso em lote. |
| `SlugCreateReply` | `"GOOGLEDRIVE_CREATE_REPLY"` | Identificador GOOGLEDRIVE_CREATE_REPLY da ferramenta que responde a um comentário existente em um arquivo. |
| `SlugCreateShortcut` | `"GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE"` | Identificador GOOGLEDRIVE_CREATE_SHORTCUT_TO_FILE da ferramenta que cria um atalho apontando para outro arquivo ou pasta. |
| `SlugCreateTeamDrive` | `"GOOGLEDRIVE_CREATE_TEAM_DRIVE"` | Identificador GOOGLEDRIVE_CREATE_TEAM_DRIVE da ferramenta descontinuada para criação de Team Drive, substituída por CreateDrive. |
| `SlugDeleteChild` | `"GOOGLEDRIVE_DELETE_CHILD"` | Identificador GOOGLEDRIVE_DELETE_CHILD da ferramenta da API v2 que desvincula um item filho de uma pasta. |
| `SlugDeleteComment` | `"GOOGLEDRIVE_DELETE_COMMENT"` | Identificador GOOGLEDRIVE_DELETE_COMMENT da ferramenta que exclui permanentemente um comentário de um arquivo. |
| `SlugDeleteDrive` | `"GOOGLEDRIVE_DELETE_DRIVE"` | Identificador GOOGLEDRIVE_DELETE_DRIVE da ferramenta que remove permanentemente um Drive compartilhado. |
| `SlugDeleteFile` | `"GOOGLEDRIVE_DELETE_FILE"` | Identificador GOOGLEDRIVE_DELETE_FILE da ferramenta legada que exclui permanentemente um arquivo sem passar pela lixeira. |
| `SlugDeleteFileOrFolder` | `"GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION"` | Identificador GOOGLEDRIVE_GOOGLE_DRIVE_DELETE_FOLDER_OR_FILE_ACTION da ferramenta que apaga definitivamente um arquivo ou pasta. |
| `SlugDeleteParent` | `"GOOGLEDRIVE_DELETE_PARENT"` | Identificador GOOGLEDRIVE_DELETE_PARENT da ferramenta da API v2 que remove o vínculo entre um arquivo e uma pasta pai. |
| `SlugDeletePermission` | `"GOOGLEDRIVE_DELETE_PERMISSION"` | Identificador GOOGLEDRIVE_DELETE_PERMISSION da ferramenta que revoga uma permissão de acesso de um arquivo ou Drive compartilhado. |
| `SlugDeleteProperty` | `"GOOGLEDRIVE_DELETE_PROPERTY"` | Identificador GOOGLEDRIVE_DELETE_PROPERTY da ferramenta da API v2 que remove uma propriedade personalizada de um arquivo. |
| `SlugDeleteReply` | `"GOOGLEDRIVE_DELETE_REPLY"` | Identificador GOOGLEDRIVE_DELETE_REPLY da ferramenta que apaga permanentemente uma resposta de comentário. |
| `SlugDeleteRevision` | `"GOOGLEDRIVE_DELETE_REVISION"` | Identificador GOOGLEDRIVE_DELETE_REVISION da ferramenta que exclui permanentemente uma revisão histórica de arquivo binário. |
| `SlugDeleteTeamDrive` | `"GOOGLEDRIVE_DELETE_TEAM_DRIVE"` | Identificador GOOGLEDRIVE_DELETE_TEAM_DRIVE da ferramenta descontinuada que exclui um Team Drive, substituída por DeleteDrive. |
| `SlugDownloadFile` | `"GOOGLEDRIVE_DOWNLOAD_FILE"` | Identificador GOOGLEDRIVE_DOWNLOAD_FILE da ferramenta principal de download de arquivos armazenados no Google Drive. |
| `SlugDownloadFileOperation` | `"GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION"` | Identificador GOOGLEDRIVE_DOWNLOAD_FILE_OPERATION da ferramenta que inicia uma operação de download de arquivo ou revisão. |
| `SlugDownloadFileRevision` | `"GOOGLEDRIVE_DOWNLOAD_FILE_REVISION"` | Identificador GOOGLEDRIVE_DOWNLOAD_FILE_REVISION da ferramenta que baixa o conteúdo de uma revisão específica de um arquivo. |
| `SlugDownloadFileV2` | `"GOOGLEDRIVE_DOWNLOAD_FILE2"` | Identificador GOOGLEDRIVE_DOWNLOAD_FILE2 da ferramenta legada de download de conteúdo de arquivo. |
| `SlugEditFile` | `"GOOGLEDRIVE_EDIT_FILE"` | Identificador GOOGLEDRIVE_EDIT_FILE da ferramenta que substitui o conteúdo textual de um arquivo existente no Google Drive. |
| `SlugEmptyTrash` | `"GOOGLEDRIVE_EMPTY_TRASH"` | Identificador GOOGLEDRIVE_EMPTY_TRASH da ferramenta que esvazia permanentemente todos os itens na lixeira da conta ou de um Drive compartilhado. |
| `SlugExportWorkspaceFile` | `"GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE"` | Identificador GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE da ferramenta que exporta documentos nativos do Google Workspace para formatos como PDF, DOCX ou CSV. |
| `SlugFindFile` | `"GOOGLEDRIVE_FIND_FILE"` | Identificador GOOGLEDRIVE_FIND_FILE da ferramenta principal de busca e listagem de arquivos e pastas com suporte a consultas do Drive. |
| `SlugFindFolder` | `"GOOGLEDRIVE_FIND_FOLDER"` | Identificador GOOGLEDRIVE_FIND_FOLDER da ferramenta dedicada à localização de pastas por nome, data de modificação ou pasta pai. |
| `SlugGenerateIDs` | `"GOOGLEDRIVE_GENERATE_IDS"` | Identificador GOOGLEDRIVE_GENERATE_IDS da ferramenta que reserva identificadores de arquivos antecipadamente para criações futuras. |
| `SlugGetAbout` | `"GOOGLEDRIVE_GET_ABOUT"` | Identificador GOOGLEDRIVE_GET_ABOUT da ferramenta que consulta informações da conta, cota de armazenamento e formatos suportados. |
| `SlugGetApp` | `"GOOGLEDRIVE_GET_APP"` | Identificador GOOGLEDRIVE_GET_APP da ferramenta que consulta metadados de um aplicativo de terceiros conectado ao Google Drive. |
| `SlugGetChange` | `"GOOGLEDRIVE_GET_CHANGE"` | Identificador GOOGLEDRIVE_GET_CHANGE da ferramenta descontinuada da API v2 que busca uma alteração individual pelo identificador. |
| `SlugGetChangesStartPageToken` | `"GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN"` | Identificador GOOGLEDRIVE_GET_CHANGES_START_PAGE_TOKEN da ferramenta que obtém o token inicial para acompanhar futuras alterações no Drive. |
| `SlugGetChild` | `"GOOGLEDRIVE_GET_CHILD"` | Identificador GOOGLEDRIVE_GET_CHILD da ferramenta da API v2 que verifica a referência de um item filho dentro de uma pasta. |
| `SlugGetComment` | `"GOOGLEDRIVE_GET_COMMENT"` | Identificador GOOGLEDRIVE_GET_COMMENT da ferramenta que recupera os dados completos de um comentário específico. |
| `SlugGetDocument` | `"GOOGLEDRIVE_GET_DOCUMENT"` | Identificador GOOGLEDRIVE_GET_DOCUMENT da ferramenta que lê a estrutura e o conteúdo de um documento nativo do Google Docs. |
| `SlugGetDrive` | `"GOOGLEDRIVE_GET_DRIVE"` | Identificador GOOGLEDRIVE_GET_DRIVE da ferramenta que consulta os metadados e restrições de um Drive compartilhado. |
| `SlugGetFileMetadata` | `"GOOGLEDRIVE_GET_FILE_METADATA"` | Identificador GOOGLEDRIVE_GET_FILE_METADATA da ferramenta que busca metadados detalhados de um arquivo ou pasta pelo ID. |
| `SlugGetFileProperty` | `"GOOGLEDRIVE_GET_FILE_PROPERTY"` | Identificador GOOGLEDRIVE_GET_FILE_PROPERTY da ferramenta da API v2 que lê o valor de uma propriedade personalizada de um arquivo. |
| `SlugGetFileV2` | `"GOOGLEDRIVE_GET_FILE_V2"` | Identificador GOOGLEDRIVE_GET_FILE_V2 da ferramenta descontinuada da API v2 que recupera metadados de um arquivo. |
| `SlugGetForm` | `"GOOGLEDRIVE_GET_FORM"` | Identificador GOOGLEDRIVE_GET_FORM da ferramenta que retorna a estrutura, perguntas e configurações de um Google Forms. |
| `SlugGetParent` | `"GOOGLEDRIVE_GET_PARENT"` | Identificador GOOGLEDRIVE_GET_PARENT da ferramenta da API v2 que consulta a referência de uma pasta pai associada a um arquivo. |
| `SlugGetPermission` | `"GOOGLEDRIVE_GET_PERMISSION"` | Identificador GOOGLEDRIVE_GET_PERMISSION da ferramenta que lê os detalhes de uma permissão específica de um arquivo ou pasta. |
| `SlugGetPermissionIDForEmail` | `"GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL"` | Identificador GOOGLEDRIVE_GET_PERMISSION_ID_FOR_EMAIL da ferramenta que descobre o identificador de permissão correspondente a um e-mail. |
| `SlugGetPresentation` | `"GOOGLEDRIVE_GET_PRESENTATION"` | Identificador GOOGLEDRIVE_GET_PRESENTATION da ferramenta que lê os slides, layouts e metadados de uma apresentação do Google Slides. |
| `SlugGetPresentationPageThumbnail` | `"GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL"` | Identificador GOOGLEDRIVE_GET_PRESENTATION_PAGE_THUMBNAIL da ferramenta que gera a imagem miniatura de um slide específico. |
| `SlugGetReply` | `"GOOGLEDRIVE_GET_REPLY"` | Identificador GOOGLEDRIVE_GET_REPLY da ferramenta que obtém o texto e os metadados de uma resposta de comentário. |
| `SlugGetRevision` | `"GOOGLEDRIVE_GET_REVISION"` | Identificador GOOGLEDRIVE_GET_REVISION da ferramenta que consulta metadados de uma revisão histórica de um arquivo. |
| `SlugGetSpreadsheet` | `"GOOGLEDRIVE_GET_SPREADSHEET"` | Identificador GOOGLEDRIVE_GET_SPREADSHEET da ferramenta que obtém propriedades, abas e grade opcional de uma planilha Google. |
| `SlugGetSpreadsheetValues` | `"GOOGLEDRIVE_GET_SPREADSHEET_VALUES"` | Identificador GOOGLEDRIVE_GET_SPREADSHEET_VALUES da ferramenta que lê os valores de um intervalo único em uma planilha Google. |
| `SlugGetTeamDrive` | `"GOOGLEDRIVE_GET_TEAM_DRIVE"` | Identificador GOOGLEDRIVE_GET_TEAM_DRIVE da ferramenta descontinuada que consulta um Team Drive, substituída por GetDrive. |
| `SlugHideDrive` | `"GOOGLEDRIVE_HIDE_DRIVE"` | Identificador GOOGLEDRIVE_HIDE_DRIVE da ferramenta que oculta um Drive compartilhado da visualização padrão do usuário. |
| `SlugInsertChild` | `"GOOGLEDRIVE_INSERT_CHILD"` | Identificador GOOGLEDRIVE_INSERT_CHILD da ferramenta da API v2 que insere um arquivo como filho de uma pasta. |
| `SlugListAccessProposals` | `"GOOGLEDRIVE_LIST_ACCESS_PROPOSALS"` | Identificador GOOGLEDRIVE_LIST_ACCESS_PROPOSALS da ferramenta que lista pedidos pendentes de acesso a um arquivo. |
| `SlugListApprovals` | `"GOOGLEDRIVE_LIST_APPROVALS"` | Identificador GOOGLEDRIVE_LIST_APPROVALS da ferramenta que lista fluxos de aprovação associados a um arquivo. |
| `SlugListChanges` | `"GOOGLEDRIVE_LIST_CHANGES"` | Identificador GOOGLEDRIVE_LIST_CHANGES da ferramenta que pagina as alterações ocorridas no Drive desde um token de página. |
| `SlugListChildrenV2` | `"GOOGLEDRIVE_LIST_CHILDREN_V2"` | Identificador GOOGLEDRIVE_LIST_CHILDREN_V2 da ferramenta da API v2 que lista os itens filhos contidos em uma pasta. |
| `SlugListComments` | `"GOOGLEDRIVE_LIST_COMMENTS"` | Identificador GOOGLEDRIVE_LIST_COMMENTS da ferramenta que lista os comentários registrados em um arquivo. |
| `SlugListFileLabels` | `"GOOGLEDRIVE_LIST_FILE_LABELS"` | Identificador GOOGLEDRIVE_LIST_FILE_LABELS da ferramenta que consulta os rótulos corporativos aplicados a um arquivo. |
| `SlugListFileProperties` | `"GOOGLEDRIVE_LIST_FILE_PROPERTIES"` | Identificador GOOGLEDRIVE_LIST_FILE_PROPERTIES da ferramenta da API v2 que lista as propriedades personalizadas de um arquivo. |
| `SlugListFiles` | `"GOOGLEDRIVE_LIST_FILES"` | Identificador GOOGLEDRIVE_LIST_FILES da ferramenta legada de listagem de arquivos e pastas, substituída por FindFile. |
| `SlugListFormResponses` | `"GOOGLEDRIVE_LIST_FORM_RESPONSES"` | Identificador GOOGLEDRIVE_LIST_FORM_RESPONSES da ferramenta que recupera as respostas enviadas a um Google Forms. |
| `SlugListLabelDefinitions` | `"GOOGLEDRIVE_LIST_LABEL_DEFINITIONS"` | Identificador GOOGLEDRIVE_LIST_LABEL_DEFINITIONS da ferramenta que lista as definições de rótulos disponíveis na organização. |
| `SlugListPermissions` | `"GOOGLEDRIVE_LIST_PERMISSIONS"` | Identificador GOOGLEDRIVE_LIST_PERMISSIONS da ferramenta que lista quem tem acesso a um arquivo, pasta ou Drive compartilhado. |
| `SlugListReplies` | `"GOOGLEDRIVE_LIST_REPLIES"` | Identificador GOOGLEDRIVE_LIST_REPLIES da ferramenta que lista as respostas vinculadas a um comentário específico. |
| `SlugListRevisions` | `"GOOGLEDRIVE_LIST_REVISIONS"` | Identificador GOOGLEDRIVE_LIST_REVISIONS da ferramenta que lista o histórico de revisões salvas de um arquivo. |
| `SlugListSharedDrives` | `"GOOGLEDRIVE_LIST_SHARED_DRIVES"` | Identificador GOOGLEDRIVE_LIST_SHARED_DRIVES da ferramenta que enumera os Drives compartilhados acessíveis pela conta. |
| `SlugListTeamDrives` | `"GOOGLEDRIVE_LIST_TEAM_DRIVES"` | Identificador GOOGLEDRIVE_LIST_TEAM_DRIVES da ferramenta descontinuada de listagem de Team Drives, substituída por ListSharedDrives. |
| `SlugModifyFileLabels` | `"GOOGLEDRIVE_MODIFY_FILE_LABELS"` | Identificador GOOGLEDRIVE_MODIFY_FILE_LABELS da ferramenta que adiciona, atualiza ou remove rótulos corporativos de um arquivo. |
| `SlugMoveFile` | `"GOOGLEDRIVE_MOVE_FILE"` | Identificador GOOGLEDRIVE_MOVE_FILE da ferramenta que transfere um arquivo de uma pasta para outra. |
| `SlugParseFile` | `"GOOGLEDRIVE_PARSE_FILE"` | Identificador GOOGLEDRIVE_PARSE_FILE da ferramenta legada que exporta ou extrai conteúdo de um arquivo do Google Drive. |
| `SlugPatchPermission` | `"GOOGLEDRIVE_PATCH_PERMISSION"` | Identificador GOOGLEDRIVE_PATCH_PERMISSION da ferramenta que atualiza parcialmente papel, expiração ou propriedade em uma permissão. |
| `SlugPatchProperty` | `"GOOGLEDRIVE_PATCH_PROPERTY"` | Identificador GOOGLEDRIVE_PATCH_PROPERTY da ferramenta da API v2 que atualiza parcialmente uma propriedade personalizada de um arquivo. |
| `SlugReadSpreadsheetValues` | `"GOOGLEDRIVE_READ_SPREADSHEET_VALUES"` | Identificador GOOGLEDRIVE_READ_SPREADSHEET_VALUES da ferramenta que lê valores de um ou mais intervalos de uma planilha Google. |
| `SlugResumableUpload` | `"GOOGLEDRIVE_RESUMABLE_UPLOAD"` | Identificador GOOGLEDRIVE_RESUMABLE_UPLOAD da ferramenta de envio retomável para arquivos maiores ou envio em partes. |
| `SlugStopWatchChannel` | `"GOOGLEDRIVE_STOP_WATCH_CHANNEL"` | Identificador GOOGLEDRIVE_STOP_WATCH_CHANNEL da ferramenta que encerra um canal ativo de notificações push do Google Drive. |
| `SlugTrashFile` | `"GOOGLEDRIVE_TRASH_FILE"` | Identificador GOOGLEDRIVE_TRASH_FILE da ferramenta que envia um arquivo ou pasta para a lixeira de forma reversível. |
| `SlugUnhideDrive` | `"GOOGLEDRIVE_UNHIDE_DRIVE"` | Identificador GOOGLEDRIVE_UNHIDE_DRIVE da ferramenta que volta a exibir um Drive compartilhado oculto na visualização padrão. |
| `SlugUntrashFile` | `"GOOGLEDRIVE_UNTRASH_FILE"` | Identificador GOOGLEDRIVE_UNTRASH_FILE da ferramenta que restaura um arquivo ou pasta que estava na lixeira. |
| `SlugUpdateComment` | `"GOOGLEDRIVE_UPDATE_COMMENT"` | Identificador GOOGLEDRIVE_UPDATE_COMMENT da ferramenta que edita o conteúdo de um comentário existente. |
| `SlugUpdateDrive` | `"GOOGLEDRIVE_UPDATE_DRIVE"` | Identificador GOOGLEDRIVE_UPDATE_DRIVE da ferramenta que altera nome, tema, cor ou restrições de um Drive compartilhado. |
| `SlugUpdateFileMetadataPatch` | `"GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH"` | Identificador GOOGLEDRIVE_UPDATE_FILE_METADATA_PATCH da ferramenta da API v2 que aplica atualização parcial nos metadados de um arquivo. |
| `SlugUpdateFileProperty` | `"GOOGLEDRIVE_UPDATE_FILE_PROPERTY"` | Identificador GOOGLEDRIVE_UPDATE_FILE_PROPERTY da ferramenta da API v2 que substitui uma propriedade personalizada de um arquivo. |
| `SlugUpdateFilePut` | `"GOOGLEDRIVE_UPDATE_FILE_PUT"` | Identificador GOOGLEDRIVE_UPDATE_FILE_PUT da ferramenta que atualiza metadados de um arquivo como nome, descrição, pastas e restrições. |
| `SlugUpdateFileRevisionMetadata` | `"GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA"` | Identificador GOOGLEDRIVE_UPDATE_FILE_REVISION_METADATA da ferramenta que ajusta publicação e retenção permanente de uma revisão. |
| `SlugUpdatePermission` | `"GOOGLEDRIVE_UPDATE_PERMISSION"` | Identificador GOOGLEDRIVE_UPDATE_PERMISSION da ferramenta que atualiza uma permissão existente, podendo inclusive transferir propriedade. |
| `SlugUpdateReply` | `"GOOGLEDRIVE_UPDATE_REPLY"` | Identificador GOOGLEDRIVE_UPDATE_REPLY da ferramenta que altera o texto de uma resposta em um comentário. |
| `SlugUpdateSpreadsheetValues` | `"GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES"` | Identificador GOOGLEDRIVE_UPDATE_SPREADSHEET_VALUES da ferramenta que grava valores em um intervalo específico de uma planilha Google. |
| `SlugUpdateTeamDrive` | `"GOOGLEDRIVE_UPDATE_TEAM_DRIVE"` | Identificador GOOGLEDRIVE_UPDATE_TEAM_DRIVE da ferramenta descontinuada de atualização de Team Drive, substituída por UpdateDrive. |
| `SlugUploadFile` | `"GOOGLEDRIVE_UPLOAD_FILE"` | Identificador GOOGLEDRIVE_UPLOAD_FILE da ferramenta de envio simples de arquivo para o Google Drive (até 5 MiB). |
| `SlugUploadFromURL` | `"GOOGLEDRIVE_UPLOAD_FROM_URL"` | Identificador GOOGLEDRIVE_UPLOAD_FROM_URL da ferramenta que baixa um arquivo diretamente de uma URL HTTPS e o salva no Google Drive. |
| `SlugUploadUpdateFile` | `"GOOGLEDRIVE_UPLOAD_UPDATE_FILE"` | Identificador GOOGLEDRIVE_UPLOAD_UPDATE_FILE da ferramenta que substitui o conteúdo binário de um arquivo já existente mantendo o mesmo ID. |
| `SlugWatchChanges` | `"GOOGLEDRIVE_WATCH_CHANGES"` | Identificador GOOGLEDRIVE_WATCH_CHANGES da ferramenta que cria um canal de webhook para receber avisos de mudanças na conta ou em um Drive compartilhado. |
| `SlugWatchFile` | `"GOOGLEDRIVE_WATCH_FILE"` | Identificador GOOGLEDRIVE_WATCH_FILE da ferramenta que registra um canal de webhook para acompanhar alterações em um arquivo específico. |
| `SlugWriteSpreadsheetValues` | `"GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES"` | Identificador GOOGLEDRIVE_WRITE_SPREADSHEET_VALUES da ferramenta que escreve valores tabulares em um intervalo de uma planilha Google. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrIncompleteDownload` | O fluxo de download terminou com menos bytes do que o tamanho declarado pelo servidor. Descarte o arquivo parcial gravado no destino e tente baixar novamente. |
| `ErrMissingResultField` | A ferramenta terminou com sucesso na Composio, mas omitiu um identificador essencial (como ID do arquivo, pasta, permissão ou chave de upload). Inspecione Raw e LogID e consulte o Google Drive antes de repetir para evitar duplicidades. |
| `ErrOwnershipTransferRequiresOptIn` | O compartilhamento com papel de proprietário foi bloqueado por proteção porque AllowOwnershipTransfer não foi marcado como true. Confirme que deseja transferir a propriedade do arquivo e habilite AllowOwnershipTransfer explicitamente. |
| `ErrProviderAPI` | A chamada falhou por erro originado na API do Google Drive, como cota excedida, falta de permissão ou recurso inexistente. Extraia *ProviderError com errors.As para consultar Status, Code, Message e LogID antes de agir. |
| `ErrPublicShareRequiresOptIn` | O compartilhamento público (tipo anyone) foi recusado por segurança porque AllowPublic estava false. Confirme que o arquivo pode ficar acessível a qualquer pessoa com o link e defina AllowPublic como true. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu com sucesso, mas o JSON recebido não seguiu nenhum formato reconhecido pelo atalho. Analise os campos Raw e LogID retornados no resultado ou use diretamente o método correspondente de baixo nível. |

