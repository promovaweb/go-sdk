# Referência de métodos do Notion (Composio) SDK para Go

SDK da Promovaweb para você integrar o Notion pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.AddMultiplePageContent`](#clientaddmultiplepagecontent): Adiciona vários blocos de conteúdo de uma vez dentro de uma página ou bloco; textos acima de 2.000 unidades UTF-16 podem ser cortados, então prefira AppendContent para texto longo.
  - [`Client.AddPageContent`](#clientaddpagecontent): Insere um único bloco em uma página pela ferramenta legada do Composio; prefira AddMultiplePageContent em código novo.
  - [`Client.AppendBlockChildren`](#clientappendblockchildren): Anexa até 100 blocos brutos no formato nativo da API do Notion como filhos de uma página ou bloco.
  - [`Client.AppendCodeBlocks`](#clientappendcodeblocks): Acrescenta blocos de código, citação ou equação matemática ao final ou após um bloco específico de uma página.
  - [`Client.AppendContent`](#clientappendcontent): Anexa texto longo ou lista de parágrafos em uma página, dividindo automaticamente acima de 2.000 unidades UTF-16 e enviando em lotes de até 100 blocos sem perder caracteres.
  - [`Client.AppendLayoutBlocks`](#clientappendlayoutblocks): Anexa elementos visuais de organização, como divisores, sumários e colunas, dentro de uma página ou bloco.
  - [`Client.AppendMediaBlocks`](#clientappendmediablocks): Adiciona blocos de imagem, vídeo, áudio ou arquivo a uma página ou bloco existente.
  - [`Client.AppendTableBlocks`](#clientappendtableblocks): Insere uma ou mais tabelas estruturadas como filhas de uma página ou bloco no Notion.
  - [`Client.AppendTaskBlocks`](#clientappendtaskblocks): Anexa caixas de tarefa, toggles recolhíveis ou blocos callout em uma página ou bloco.
  - [`Client.AppendTextBlocks`](#clientappendtextblocks): Grava blocos de texto como parágrafos, títulos e listas como filhos de uma página ou bloco.
  - [`Client.ArchivePage`](#clientarchivepage): Move uma página para a lixeira do Notion quando Archive é verdadeiro, ou a restaura para a visualização ativa quando falso.
  - [`Client.CompleteFileUpload`](#clientcompletefileupload): Finaliza um upload multiparte no Notion para tornar o arquivo disponível para anexação em páginas e blocos.
  - [`Client.CreateComment`](#clientcreatecomment): Publica um novo comentário visível no workspace em uma página ou como resposta dentro de uma discussão existente.
  - [`Client.CreateDatabase`](#clientcreatedatabase): Cria um novo banco de dados estruturado como filho de uma página existente, com título e colunas opcionais.
  - [`Client.CreateDatabaseItem`](#clientcreatedatabaseitem): Insere uma nova linha em um banco de dados validando o limite de 2.000 unidades UTF-16 em título e texto rico e fatiando o corpo opcional sem perder caracteres.
  - [`Client.CreateFileUpload`](#clientcreatefileupload): Registra uma nova sessão de upload de arquivo no Notion em modo simples, multiparte ou por URL externa.
  - [`Client.CreateMarkdownPage`](#clientcreatemarkdownpage): Cria uma página nova no Notion com título e corpo opcional em Markdown, retornando os campos principais já interpretados.
  - [`Client.CreatePage`](#clientcreatepage): Cria diretamente uma página no Notion vinculada a uma página ou banco pai, com suporte a Markdown, ícone e capa.
  - [`Client.CreateView`](#clientcreateview): Cria uma visualização personalizada para uma fonte de dados, podendo configurar filtros, ordenação e layout.
  - [`Client.CreateViewQuery`](#clientcreateviewquery): Executa e armazena em cache uma consulta baseada nos filtros e na ordenação de uma visualização do Notion.
  - [`Client.DeleteBlock`](#clientdeleteblock): Arquiva e remove da página ativa um bloco, uma subpágina ou um banco identificado por BlockID.
  - [`Client.DeleteView`](#clientdeleteview): Exclui permanentemente uma visualização do Notion; essa remoção não pode ser desfeita.
  - [`Client.DeleteViewQuery`](#clientdeleteviewquery): Descarta permanentemente uma consulta em cache vinculada a uma visualização do Notion.
  - [`Client.DuplicatePage`](#clientduplicatepage): Cria uma cópia de uma página existente dentro de outra página ou banco pai, com título opcional.
  - [`Client.FetchAllBlockContents`](#clientfetchallblockcontents): Lê todos os blocos filhos de uma página ou bloco, podendo percorrer níveis aninhados de forma recursiva.
  - [`Client.FetchBlockContents`](#clientfetchblockcontents): Lista uma página de filhos diretos de um bloco ou página, com controle explícito de tamanho e cursor.
  - [`Client.FetchBlockMetadata`](#clientfetchblockmetadata): Consulta tipo, datas de edição, estado de arquivamento e indicação de filhos de um único bloco.
  - [`Client.FetchComments`](#clientfetchcomments): Lista os comentários vinculados a uma página ou bloco específico com suporte a paginação.
  - [`Client.FetchData`](#clientfetchdata): Consulta páginas ou bancos de dados do workspace selecionando o tipo de recurso e um termo opcional.
  - [`Client.FetchDatabase`](#clientfetchdatabase): Lê a definição completa de um banco de dados, incluindo título, descrição e todas as colunas com seus tipos.
  - [`Client.FetchRow`](#clientfetchrow): Consulta todos os dados e propriedades de uma linha específica de banco de dados pelo identificador da página.
  - [`Client.GetAboutMe`](#clientgetaboutme): Retorna informações da integração autenticada pela ferramenta legada do Composio; prefira WhoAmI ou GetAboutUser.
  - [`Client.GetAboutUser`](#clientgetaboutuser): Obtém nome, tipo e dados públicos de um usuário específico do workspace pelo identificador.
  - [`Client.GetPageMarkdown`](#clientgetpagemarkdown): Exporta o conteúdo de uma página do Notion em Markdown; páginas muito extensas podem vir truncadas na resposta.
  - [`Client.GetPageProperty`](#clientgetpageproperty): Consulta o valor de uma propriedade específica de uma página, com suporte a paginação para relações, rollups e textos longos.
  - [`Client.GetPlugin`](#clientgetplugin): Lê os metadados e configurações de um plugin específico pelo identificador obtido na listagem.
  - [`Client.GetViewQueryResults`](#clientgetviewqueryresults): Recupera uma página de registros de uma consulta de visualização criada anteriormente com CreateViewQuery.
  - [`Client.InsertRow`](#clientinsertrow): Insere uma linha nova em um banco de dados com propriedades e blocos filhos em JSON; textos acima de 2.000 unidades UTF-16 nos blocos podem ser cortados, então prefira CreateDatabaseItem para texto longo.
  - [`Client.InsertRowFromNL`](#clientinsertrowfromnl): Cria uma nova linha em um banco de dados interpretando uma frase em linguagem natural para preencher as colunas.
  - [`Client.ListDataSourceTemplates`](#clientlistdatasourcetemplates): Lista os modelos cadastrados em uma fonte de dados do Notion com controle de paginação.
  - [`Client.ListFileUploads`](#clientlistfileuploads): Lista os uploads de arquivo registrados na conta conectada, com tamanho de página e cursor opcionais.
  - [`Client.ListPlugins`](#clientlistplugins): Lista os plugins acessíveis na integração conectada do Notion com paginação.
  - [`Client.ListUsers`](#clientlistusers): Lista as pessoas e integrações visíveis no workspace do Notion conectado.
  - [`Client.ListViews`](#clientlistviews): Lista as visualizações disponíveis em um banco de dados ou fonte de dados do Notion.
  - [`Client.MovePage`](#clientmovepage): Transfere uma página existente para outro local do workspace, trocando sua página ou banco pai.
  - [`Client.QueryDataSource`](#clientquerydatasource): Consulta registros diretamente em uma fonte de dados do Notion aplicando filtros, ordenação e seleção de colunas.
  - [`Client.QueryDatabase`](#clientquerydatabase): Consulta linhas de um banco de dados com ordenação e paginação sem filtro composto.
  - [`Client.QueryDatabaseSimple`](#clientquerydatabasesimple): Consulta um banco de dados com filtro opcional de uma propriedade e ordenação usando structs Go, sem montar JSON manualmente.
  - [`Client.QueryDatabaseWithFilter`](#clientquerydatabasewithfilter): Consulta um banco de dados aceitando objetos JSON de filtro composto (and/or) e múltiplos critérios de ordenação.
  - [`Client.ReplacePageContent`](#clientreplacepagecontent): Substitui o corpo inteiro de uma página arquivando blocos antigos e gravando os novos; a troca não é atômica, então ative CreateBackup ou DryRun em páginas importantes.
  - [`Client.RetrieveComment`](#clientretrievecomment): Busca o texto, autor e metadados de um único comentário pelo identificador.
  - [`Client.RetrieveDatabaseProperty`](#clientretrievedatabaseproperty): Consulta a configuração detalhada de uma coluna específica de um banco de dados, como opções de select ou fórmula.
  - [`Client.RetrieveFileUpload`](#clientretrievefileupload): Verifica o status, tamanho e validade de um upload de arquivo registrado no Notion.
  - [`Client.RetrievePage`](#clientretrievepage): Lê propriedades, título, URL, ícone, capa e datas de uma página do Notion pelo identificador.
  - [`Client.RetrieveView`](#clientretrieveview): Carrega filtros, ordenação, tipo e ajustes visuais de uma visualização específica do Notion.
  - [`Client.Search`](#clientsearch): Pesquisa páginas e bancos acessíveis no workspace por título, tipo de objeto e ordenação por última edição, devolvendo structs Go prontas.
  - [`Client.SearchPages`](#clientsearchpages): Executa diretamente a busca do Notion por páginas e bancos devolvendo o payload JSON bruto da ferramenta.
  - [`Client.SendFileUpload`](#clientsendfileupload): Transmite os bytes do arquivo (ou de uma parte específica) para um upload já aberto no Notion.
  - [`Client.UpdateBlock`](#clientupdateblock): Sobrescreve o texto, linguagem de código ou propriedades adicionais de um bloco existente no Notion.
  - [`Client.UpdateComment`](#clientupdatecomment): Edita o conteúdo em Markdown ou texto rico de um comentário publicado anteriormente pela mesma conexão.
  - [`Client.UpdateDatabaseSchema`](#clientupdatedatabaseschema): Altera título, descrição ou definições de colunas de um banco de dados existente no Notion.
  - [`Client.UpdatePage`](#clientupdatepage): Modifica propriedades, ícone, capa ou estado de arquivamento de uma página existente.
  - [`Client.UpdatePageMarkdown`](#clientupdatepagemarkdown): Aplica edições pontuais de busca e troca ou substitui todo o conteúdo de uma página usando Markdown; no modo replace_content o corpo anterior inteiro é sobrescrito.
  - [`Client.UpdateRow`](#clientupdaterow): Atualiza colunas, ícone e capa de uma linha de banco de dados, ou arquiva a linha quando DeleteRow é verdadeiro.
  - [`Client.UpdateView`](#clientupdateview): Atualiza nome, filtros, ordenação, filtros rápidos ou configuração visual de uma visualização existente.
  - [`Client.UpsertRows`](#clientupsertrows): Insere linhas novas ou atualiza registros correspondentes em lote em uma fonte de dados ou banco do Notion.
  - [`Client.Version`](#clientversion): Informa a versão do toolkit Notion atualmente fixada no cliente.
  - [`Client.WhoAmI`](#clientwhoami): Consulta a identidade da integração e os dados do workspace atualmente conectados no Notion.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Configura o identificador padrão da conta conectada do Notion enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Configura o identificador padrão de usuário final encaminhado ao Composio em cada execução de ferramenta.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do toolkit Notion usada pelo cliente nas chamadas ao Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Constrói um cliente do Notion reutilizando um cliente base do Composio já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Cria o cliente base do Composio e o cliente do Notion lendo automaticamente as variáveis de ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado para executar as 62 ferramentas do Notion no Composio e os 5 atalhos de alto nível (criar página em Markdown, anexar texto longo em lotes, consultar banco com filtro simples, inserir item em banco e buscar páginas ou bancos). Seguro para uso concorrente.

### Client.AddMultiplePageContent

Adiciona vários blocos de conteúdo de uma vez dentro de uma página ou bloco; textos acima de 2.000 unidades UTF-16 podem ser cortados, então prefira AppendContent para texto longo.

**Quando usar:** Quando você quer gravar vários blocos simplificados em uma única requisição em uma ata ou página de projeto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddMultiplePageContent(ctx context.Context, in AddMultiplePageContentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | Identificador de um bloco irmão existente após o qual os novos blocos serão posicionados. |
| `in.ContentBlocks` | `[]json.RawMessage` | Sim | Lista de objetos JSON descrevendo cada bloco de conteúdo a gravar, respeitando 2.000 unidades UTF-16 por texto. |
| `in.ParentBlockID` | `string` | Sim | UUID da página ou do bloco pai que receberá os blocos como filhos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado de execução com o JSON dos blocos gravados em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
bloco := json.RawMessage(`{"block_property":"paragraph","content":"Resumo da reunião semanal"}`)
res, _, err := client.AddMultiplePageContent(ctx, notion.AddMultiplePageContentParams{
	ParentBlockID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	ContentBlocks: []json.RawMessage{bloco},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AddPageContent

Insere um único bloco em uma página pela ferramenta legada do Composio; prefira AddMultiplePageContent em código novo.

**Quando usar:** Apenas ao manter rotinas antigas que ainda enviam um bloco simplificado por chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddPageContent(ctx context.Context, in AddPageContentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | Identificador opcional do bloco irmão que precede a posição desejada. |
| `in.ContentBlock` | `json.RawMessage` | Sim | Objeto JSON simplificado ou completo representando o bloco único a adicionar. |
| `in.ParentBlockID` | `string` | Sim | UUID da página ou bloco de destino onde o filho será anexado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Envelope da execução contendo o JSON do bloco criado, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
bloco := json.RawMessage(`{"block_property":"paragraph","content":"Observação registrada"}`)
res, _, err := client.AddPageContent(ctx, notion.AddPageContentParams{
	ParentBlockID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	ContentBlock:  bloco,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendBlockChildren

Anexa até 100 blocos brutos no formato nativo da API do Notion como filhos de uma página ou bloco.

**Quando usar:** Para gravar estruturas avançadas do Notion que exigem controle total sobre o JSON oficial de cada bloco.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendBlockChildren(ctx context.Context, in AppendBlockChildrenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | UUID opcional de um bloco filho existente para inserir o novo lote logo depois dele. |
| `in.BlockID` | `string` | Sim | UUID da página ou do bloco pai que vai hospedar os novos filhos. |
| `in.Children` | `[]json.RawMessage` | Sim | Lista com até 100 objetos JSON de blocos no formato oficial do Notion. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados brutos dos blocos anexados em Data, junto do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
filho := json.RawMessage(`{"object":"block","type":"paragraph","paragraph":{"rich_text":[{"type":"text","text":{"content":"Escopo aprovado"}}]}}`)
res, _, err := client.AppendBlockChildren(ctx, notion.AppendBlockChildrenParams{
	BlockID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Children: []json.RawMessage{filho},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendCodeBlocks

Acrescenta blocos de código, citação ou equação matemática ao final ou após um bloco específico de uma página.

**Quando usar:** Ao publicar trechos de SQL, exemplos de API ou fórmulas em páginas de documentação técnica da equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendCodeBlocks(ctx context.Context, in AppendCodeBlocksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | UUID opcional do bloco irmão que antecede os blocos técnicos inseridos. |
| `in.BlockID` | `string` | Sim | UUID da página ou bloco pai de destino. |
| `in.Children` | `[]json.RawMessage` | Sim | Lista de objetos JSON com os blocos de código, citação ou equação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON retornado pelo Notion com os blocos técnicos inseridos e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
codigo := json.RawMessage(`{"type":"code","code":{"language":"go","rich_text":[{"type":"text","text":{"content":"fmt.Println(42)"}}]}}`)
res, _, err := client.AppendCodeBlocks(ctx, notion.AppendCodeBlocksParams{
	BlockID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Children: []json.RawMessage{codigo},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendContent

Anexa texto longo ou lista de parágrafos em uma página, dividindo automaticamente acima de 2.000 unidades UTF-16 e enviando em lotes de até 100 blocos sem perder caracteres.

**Quando usar:** Para gravar transcrições, relatórios extensos ou resumos gerados automaticamente sem estourar os limites do Notion e podendo retomar se um lote falhar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendContent(ctx context.Context, in AppendContentInput) (AppendContentResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.ParentID` | `string` | Não | UUID obrigatório da página ou bloco que receberá os parágrafos. |
| `in.Text` | `string` | Não | Texto corrido preservado sem cortes e fatiado em parágrafos consecutivos quando excede o limite. |
| `in.Paragraphs` | `[]string` | Não | Lista opcional de parágrafos preservados na íntegra e divididos automaticamente se passarem do limite. |
| `in.After` | `string` | Não | UUID opcional de um bloco filho para posicionar a inserção; ao retomar, passe o último bloco gravado. |
| `in.StartIndex` | `int` | Não | Índice inicial baseado em zero para retomar uma escrita interrompida sem duplicar blocos. |
| `in.MaxChunkUnits` | `int` | Não | Limite personalizado em unidades UTF-16 por bloco, entre 1 e 2.000 (usa 2.000 quando omitido). |

**Retorno:** `(AppendContentResult, *composio.Response, error)`. AppendContentResult tipado com a contagem de blocos gravados, LastBlockID, NextIndex, LogIDs e o JSON do último lote.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ParentID` | `string` | UUID da página ou bloco onde o conteúdo foi anexado. |
| `Chunks` | `int` | Quantidade de blocos de parágrafo efetivamente gravados nesta execução. |
| `NextIndex` | `int` | Próximo índice baseado em zero para retomar em caso de falha parcial; igual ao total quando conclui. |
| `LastBlockID` | `string` | Identificador do último bloco criado no lote bem-sucedido mais recente, útil para encadear inserções. |
| `LogIDs` | `[]string` | Lista dos identificadores de log do Composio gerados em cada lote tentado. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pelo último lote executado. |

**Erros para tratar:**

- `ErrAppendCursorMissing`: O lote anterior não devolveu o identificador do último bloco criado, impedindo continuar a inserção ordenada com After. Confira o progresso em Chunks e NextIndex antes de retomar.
- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.AppendContent(ctx, notion.AppendContentInput{
	ParentID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Paragraphs: []string{
		"Primeiro bloco do relatório mensal.",
		"Segundo bloco com indicadores consolidados.",
	},
})
if err != nil {
	return err
}
fmt.Println(res.Chunks, res.LastBlockID)
```

### Client.AppendLayoutBlocks

Anexa elementos visuais de organização, como divisores, sumários e colunas, dentro de uma página ou bloco.

**Quando usar:** Ao montar seções separadas visualmente em playbooks operacionais ou páginas de onboarding.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendLayoutBlocks(ctx context.Context, in AppendLayoutBlocksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | UUID opcional do bloco existente logo acima do ponto de inserção. |
| `in.BlockID` | `string` | Sim | UUID da página ou bloco pai onde a estrutura será adicionada. |
| `in.Children` | `[]json.RawMessage` | Sim | Lista de objetos JSON definindo os blocos de layout a gravar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o JSON dos blocos estruturais criados e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
divisor := json.RawMessage(`{"type":"divider","divider":{}}`)
res, _, err := client.AppendLayoutBlocks(ctx, notion.AppendLayoutBlocksParams{
	BlockID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Children: []json.RawMessage{divisor},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendMediaBlocks

Adiciona blocos de imagem, vídeo, áudio ou arquivo a uma página ou bloco existente.

**Quando usar:** Para incorporar capturas de tela, gravações de demonstração ou anexos públicos em páginas de suporte.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendMediaBlocks(ctx context.Context, in AppendMediaBlocksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | UUID opcional do bloco irmão anterior à posição dos blocos de mídia. |
| `in.BlockID` | `string` | Sim | UUID da página ou bloco pai que receberá os anexos de mídia. |
| `in.Children` | `[]json.RawMessage` | Sim | Lista de objetos JSON com os blocos de mídia a inserir. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o JSON dos blocos de mídia gravados, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
imagem := json.RawMessage(`{"type":"image","image":{"type":"external","external":{"url":"https://example.com/diagrama.png"}}}`)
res, _, err := client.AppendMediaBlocks(ctx, notion.AppendMediaBlocksParams{
	BlockID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Children: []json.RawMessage{imagem},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendTableBlocks

Insere uma ou mais tabelas estruturadas como filhas de uma página ou bloco no Notion.

**Quando usar:** Para publicar comparativos de planos, matrizes de responsabilidade ou quadros financeiros diretamente na página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendTableBlocks(ctx context.Context, in AppendTableBlocksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | UUID opcional do bloco existente após o qual as tabelas aparecerão. |
| `in.Tables` | `[]json.RawMessage` | Sim | Lista de objetos JSON descrevendo as tabelas e suas linhas. |
| `in.BlockID` | `string` | Sim | UUID da página ou bloco pai que receberá as tabelas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resposta da ferramenta com o JSON das tabelas anexadas, o LogID e o status HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
tabela := json.RawMessage(`{"table_width":2,"has_column_header":true,"rows":[["Etapa","Dono"],["Revisão","Ana"]]}`)
res, _, err := client.AppendTableBlocks(ctx, notion.AppendTableBlocksParams{
	BlockID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Tables:  []json.RawMessage{tabela},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendTaskBlocks

Anexa caixas de tarefa, toggles recolhíveis ou blocos callout em uma página ou bloco.

**Quando usar:** Ao gerar checklists de lançamento, listas de pendências pós-reunião ou avisos destacados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendTaskBlocks(ctx context.Context, in AppendTaskBlocksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | UUID opcional do bloco irmão usado como referência de posição. |
| `in.BlockID` | `string` | Sim | UUID da página ou bloco pai de destino. |
| `in.Children` | `[]json.RawMessage` | Sim | Lista de objetos JSON com os blocos de tarefa, toggle ou callout. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado da execução com o JSON dos blocos interativos criados e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
tarefa := json.RawMessage(`{"type":"to_do","to_do":{"checked":false,"rich_text":[{"type":"text","text":{"content":"Validar backup"}}]}}`)
res, _, err := client.AppendTaskBlocks(ctx, notion.AppendTaskBlocksParams{
	BlockID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Children: []json.RawMessage{tarefa},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendTextBlocks

Grava blocos de texto como parágrafos, títulos e listas como filhos de uma página ou bloco.

**Quando usar:** Quando você monta blocos textuais específicos, como subtítulos e listas com marcadores, além de parágrafos simples.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendTextBlocks(ctx context.Context, in AppendTextBlocksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.After` | `string` | Não | UUID opcional do bloco filho existente após o qual o texto entrará. |
| `in.BlockID` | `string` | Sim | UUID da página ou bloco pai que receberá os blocos textuais. |
| `in.Children` | `[]json.RawMessage` | Sim | Lista de objetos JSON descrevendo os blocos de texto. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload JSON com os blocos textuais adicionados, acompanhado do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
titulo := json.RawMessage(`{"type":"heading_2","heading_2":{"rich_text":[{"type":"text","text":{"content":"Próximos passos"}}]}}`)
res, _, err := client.AppendTextBlocks(ctx, notion.AppendTextBlocksParams{
	BlockID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Children: []json.RawMessage{titulo},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ArchivePage

Move uma página para a lixeira do Notion quando Archive é verdadeiro, ou a restaura para a visualização ativa quando falso.

**Quando usar:** Ao encerrar projetos antigos, limpar rascunhos expirados ou recuperar uma página arquivada por engano.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ArchivePage(ctx context.Context, in ArchivePageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Archive` | `*bool` | Não | Define se a página vai para a lixeira (true) ou volta a ficar ativa (false). |
| `in.PageID` | `string` | Sim | UUID da página que terá o estado de arquivamento alterado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON atualizado da página indicando o estado de arquivamento e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
arquivar := true
res, _, err := client.ArchivePage(ctx, notion.ArchivePageParams{
	PageID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Archive: &arquivar,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CompleteFileUpload

Finaliza um upload multiparte no Notion para tornar o arquivo disponível para anexação em páginas e blocos.

**Quando usar:** Logo após enviar todas as partes de um arquivo grande usando CreateFileUpload e SendFileUpload.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CompleteFileUpload(ctx context.Context, in CompleteFileUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.FileUploadID` | `string` | Sim | Identificador devolvido na criação do upload multiparte. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados finais do upload concluído em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.CompleteFileUpload(ctx, notion.CompleteFileUploadParams{
	FileUploadID: "up_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateComment

Publica um novo comentário visível no workspace em uma página ou como resposta dentro de uma discussão existente.

**Quando usar:** Para registrar aprovações, alertas de automação ou observações de revisão diretamente no documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Comment` | `json.RawMessage` | Sim | Conteúdo do comentário em objeto JSON de texto rico do Notion ou string JSON. |
| `in.DiscussionID` | `string` | Não | Identificador de uma discussão existente para publicar como resposta. |
| `in.ParentPageID` | `string` | Não | UUID da página onde iniciar uma nova discussão de comentários. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON do comentário recém-publicado em Data, mais o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
texto := json.RawMessage(`{"content":"Revisão técnica aprovada por ana@example.com"}`)
res, _, err := client.CreateComment(ctx, notion.CreateCommentParams{
	ParentPageID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Comment:      texto,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateDatabase

Cria um novo banco de dados estruturado como filho de uma página existente, com título e colunas opcionais.

**Quando usar:** Para provisionar automaticamente tabelas de controle, catálogos de clientes ou quadros de tarefas por projeto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateDatabase(ctx context.Context, in CreateDatabaseParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Title` | `string` | Sim | Título visível do novo banco de dados. |
| `in.ParentID` | `string` | Sim | UUID de uma página existente; o Notion não permite criar banco diretamente dentro de outro banco. |
| `in.Properties` | `[]json.RawMessage` | Não | Lista opcional de objetos JSON definindo as colunas iniciais do esquema. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Definição JSON do banco criado em Data, acompanhada do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
colStatus := json.RawMessage(`{"name":"Status","type":"select"}`)
res, _, err := client.CreateDatabase(ctx, notion.CreateDatabaseParams{
	ParentID:   "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Title:      "Entregas do Trimestre",
	Properties: []json.RawMessage{colStatus},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateDatabaseItem

Insere uma nova linha em um banco de dados validando o limite de 2.000 unidades UTF-16 em título e texto rico e fatiando o corpo opcional sem perder caracteres.

**Quando usar:** Para cadastrar leads, chamados ou tarefas em um banco do Notion usando tipos Go em vez de montar JSON manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateDatabaseItem(ctx context.Context, in CreateDatabaseItemInput) (CreateDatabaseItemResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.DatabaseID` | `string` | Não | UUID obrigatório do banco de dados de destino. |
| `in.Properties.Name` | `string` | Não | Nome exato da coluna no banco do Notion, sensível a maiúsculas e minúsculas. |
| `in.Properties.Type` | `string` | Não | Tipo da propriedade no Notion, como "title", "select", "date" ou "checkbox". |
| `in.Properties.Value` | `string` | Não | Valor formatado como texto esperado pelo Notion, preservado sem remoção de espaços. |
| `in.Content` | `string` | Não | Texto simples opcional inserido no corpo da linha e fatiado automaticamente se passar de 2.000 unidades UTF-16. |
| `in.Icon` | `string` | Não | Emoji único opcional exibido como ícone da linha. |
| `in.Cover` | `string` | Não | URL pública opcional de uma imagem para a capa da linha criada. |

**Retorno:** `(CreateDatabaseItemResult, *composio.Response, error)`. CreateDatabaseItemResult tipado com ItemID, URL da linha, LogID e o JSON original.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ItemID` | `string` | UUID da página que representa a linha recém-criada. |
| `URL` | `string` | Endereço web da linha no Notion, quando presente na resposta. |
| `LogID` | `string` | Identificador do registro de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrTextTooLong`: Uma propriedade de título ou texto rico excedeu 2.000 unidades UTF-16. Reduza o texto da coluna antes de chamar de novo.
- `ErrItemCreateUncertain`: A inserção terminou sem retornar o identificador da linha criada. Confira o banco no Notion antes de tentar novamente.
- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.CreateDatabaseItem(ctx, notion.CreateDatabaseItemInput{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	Properties: []notion.PropertyValue{
		{Name: "Nome", Type: "title", Value: "Onboarding Cliente Exemplo"},
		{Name: "Contato", Type: "email", Value: "ana@example.com"},
	},
	Content: "Checklist inicial gerado pela integração.",
})
if err != nil {
	return err
}
fmt.Println(res.ItemID, res.URL)
```

### Client.CreateFileUpload

Registra uma nova sessão de upload de arquivo no Notion em modo simples, multiparte ou por URL externa.

**Quando usar:** Como primeiro passo antes de enviar binários de PDFs, contratos ou imagens para anexar em páginas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFileUpload(ctx context.Context, in CreateFileUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Mode` | `string` | Não | Modo de envio: "single_part" para envio direto ou "multi_part" para envio fatiado. |
| `in.Filename` | `string` | Não | Nome legível do arquivo incluindo a extensão. |
| `in.ContentType` | `string` | Não | Tipo MIME do arquivo, como "application/pdf" ou "image/png". |
| `in.ExternalURL` | `string` | Não | URL HTTPS pública usada quando o arquivo é importado a partir de origem externa. |
| `in.NumberOfParts` | `*int64` | Não | Total de partes previstas, obrigatório quando o envio usa modo multiparte. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON contendo o identificador e os dados do upload criado, além do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.CreateFileUpload(ctx, notion.CreateFileUploadParams{
	Mode:        "single_part",
	Filename:    "proposta-comercial.pdf",
	ContentType: "application/pdf",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateMarkdownPage

Cria uma página nova no Notion com título e corpo opcional em Markdown, retornando os campos principais já interpretados.

**Quando usar:** Para publicar relatórios, atas ou artigos em Markdown diretamente sob uma página ou banco pai sem ler JSON manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateMarkdownPage(ctx context.Context, in CreateMarkdownPageInput) (CreateMarkdownPageResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.ParentID` | `string` | Não | UUID obrigatório da página ou banco pai onde a nova página será criada. |
| `in.Title` | `string` | Não | Título obrigatório da página, enviado exatamente como informado. |
| `in.Markdown` | `string` | Não | Corpo opcional em Markdown compatível com o Notion, enviado sem alterações. |
| `in.Icon` | `string` | Não | Emoji único opcional usado como ícone ao lado do título. |
| `in.Cover` | `string` | Não | URL pública opcional para definir a imagem de capa da página. |

**Retorno:** `(CreateMarkdownPageResult, *composio.Response, error)`. CreateMarkdownPageResult com PageID, Title, URL, LogID e payload bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PageID` | `string` | UUID atribuído pelo Notion à página recém-criada. |
| `Title` | `string` | Título confirmado pelo Notion ou o título solicitado quando omitido na resposta. |
| `URL` | `string` | Endereço web da página criada, quando devolvido pela API. |
| `LogID` | `string` | Identificador da execução gravado no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original retornado pela ferramenta. |

**Erros para tratar:**

- `ErrPageCreateUncertain`: A criação terminou sem devolver o UUID da página. Consulte o workspace com apoio de Raw e LogID antes de reenviar.
- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.CreateMarkdownPage(ctx, notion.CreateMarkdownPageInput{
	ParentID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Title:    "Ata da Sprint 12",
	Markdown: "## Decisões\n\n- Publicar nova documentação\n",
})
if err != nil {
	return err
}
fmt.Println(res.PageID, res.URL)
```

### Client.CreatePage

Cria diretamente uma página no Notion vinculada a uma página ou banco pai, com suporte a Markdown, ícone e capa.

**Quando usar:** Quando você precisa do payload JSON completo retornado pela ferramenta de criação de página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePage(ctx context.Context, in CreatePageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Icon` | `string` | Não | Emoji exibido como ícone da página. |
| `in.Cover` | `string` | Não | URL externa da imagem de capa da página. |
| `in.Title` | `string` | Sim | Título principal da nova página. |
| `in.Markdown` | `string` | Não | Conteúdo inicial da página escrito em Markdown do Notion. |
| `in.ParentID` | `string` | Sim | UUID da página pai ou do banco de dados onde o registro será criado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da página recém-criada em Data, o LogID do Composio e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.CreatePage(ctx, notion.CreatePageParams{
	ParentID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Title:    "Guia de Operação",
	Markdown: "Conteúdo inicial da página.",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateView

Cria uma visualização personalizada para uma fonte de dados, podendo configurar filtros, ordenação e layout.

**Quando usar:** Ao montar automaticamente quadros Kanban, tabelas filtradas ou widgets de painel em um banco novo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateView(ctx context.Context, in CreateViewParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Name` | `string` | Sim | Nome exibido na aba ou no widget da nova visualização. |
| `in.Type` | `string` | Sim | Tipo de visualização a criar, como "table", "board" ou "list". |
| `in.Sorts` | `[]json.RawMessage` | Não | Lista de regras JSON de ordenação aplicadas na visualização. |
| `in.Filter` | `json.RawMessage` | Não | Objeto JSON de filtro no formato de consulta de fonte de dados do Notion. |
| `in.ViewID` | `string` | Não | Identificador de uma visualização de painel existente onde adicionar este widget. |
| `in.Position` | `json.RawMessage` | Não | Objeto JSON que define a ordem da aba na barra de visualizações do banco. |
| `in.Placement` | `json.RawMessage` | Não | Objeto JSON que define o posicionamento como widget em um painel. |
| `in.DatabaseID` | `string` | Não | UUID do banco de dados quando a visualização é criada no topo dele. |
| `in.Configuration` | `json.RawMessage` | Não | Objeto JSON com ajustes visuais e de apresentação da visualização. |
| `in.QuickFilters` | `json.RawMessage` | Não | Objeto JSON com filtros rápidos fixados para o usuário. |
| `in.DataSourceID` | `string` | Sim | Identificador obrigatório da fonte de dados vinculada à visualização. |
| `in.CreateDatabase` | `json.RawMessage` | Não | Objeto JSON opcional para criar um banco vinculado em uma página e anexar a visualização nele. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da visualização criada em Data, junto do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.CreateView(ctx, notion.CreateViewParams{
	Name:         "Pendências Abertas",
	Type:         "table",
	DataSourceID: "33333333-4444-aaaa-bbbb-cccccccccccc",
	DatabaseID:   "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateViewQuery

Executa e armazena em cache uma consulta baseada nos filtros e na ordenação de uma visualização do Notion.

**Quando usar:** Para obter um identificador de consulta paginável que reproduz exatamente o que a equipe vê na aba do banco.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateViewQuery(ctx context.Context, in CreateViewQueryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.ViewID` | `string` | Sim | Identificador obrigatório da visualização a consultar. |
| `in.PageSize` | `*int64` | Não | Quantidade desejada de resultados por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON com o identificador da consulta criada e os primeiros resultados em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.CreateViewQuery(ctx, notion.CreateViewQueryParams{
	ViewID:   "view_exemplo_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeleteBlock

Arquiva e remove da página ativa um bloco, uma subpágina ou um banco identificado por BlockID.

**Quando usar:** Para apagar blocos obsoletos durante uma limpeza automatizada ou retirar seções temporárias de um documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteBlock(ctx context.Context, in DeleteBlockParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.BlockID` | `string` | Sim | UUID do bloco, página ou banco que será removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON confirmando o bloco arquivado em Data, acompanhado do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.DeleteBlock(ctx, notion.DeleteBlockParams{
	BlockID: "44444444-aaaa-bbbb-cccc-dddddddddddd",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeleteView

Exclui permanentemente uma visualização do Notion; essa remoção não pode ser desfeita.

**Quando usar:** Ao remover abas de visualização temporárias ou descartadas após uma reorganização de banco de dados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteView(ctx context.Context, in DeleteViewParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.ViewID` | `string` | Sim | Identificador obrigatório da visualização a apagar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação JSON da exclusão da visualização em Data e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.DeleteView(ctx, notion.DeleteViewParams{
	ViewID: "view_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeleteViewQuery

Descarta permanentemente uma consulta em cache vinculada a uma visualização do Notion.

**Quando usar:** Depois de concluir a leitura de todas as páginas de uma consulta de visualização para liberar o recurso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteViewQuery(ctx context.Context, in DeleteViewQueryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.ViewID` | `string` | Sim | Identificador da visualização à qual a consulta pertence. |
| `in.QueryID` | `string` | Sim | Identificador da consulta em cache a remover. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON confirmando a remoção da consulta em cache e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.DeleteViewQuery(ctx, notion.DeleteViewQueryParams{
	ViewID:  "view_exemplo_01",
	QueryID: "qry_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DuplicatePage

Cria uma cópia de uma página existente dentro de outra página ou banco pai, com título opcional.

**Quando usar:** Para instanciar documentos a partir de um modelo pronto toda vez que um novo cliente ou projeto começa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DuplicatePage(ctx context.Context, in DuplicatePageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Title` | `string` | Não | Título opcional para diferenciar a página duplicada da original. |
| `in.PageID` | `string` | Sim | UUID da página original que será duplicada. |
| `in.ParentID` | `string` | Sim | UUID da página ou banco que vai abrigar a cópia. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON descrevendo a página duplicada em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.DuplicatePage(ctx, notion.DuplicatePageParams{
	PageID:   "11111111-2222-3333-4444-aaaaaaaaaaaa",
	ParentID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	Title:    "Projeto Alfa (Cópia)",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FetchAllBlockContents

Lê todos os blocos filhos de uma página ou bloco, podendo percorrer níveis aninhados de forma recursiva.

**Quando usar:** Para extrair a árvore completa de conteúdo de uma página para indexação, backup ou auditoria.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchAllBlockContents(ctx context.Context, in FetchAllBlockContentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.BlockID` | `string` | Não | UUID da página ou bloco raiz cuja árvore de filhos será lida. |
| `in.PageURL` | `string` | Não | URL de uma página do Notion usada para extrair automaticamente o identificador. |
| `in.MaxDepth` | `*int64` | Não | Profundidade máxima de aninhamento percorrida no modo recursivo. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de blocos pedidos em cada chamada interna. |
| `in.Recursive` | `*bool` | Não | Quando verdadeiro, percorre também os filhos aninhados de cada bloco. |
| `in.MaxBlocks` | `*int64` | Não | Teto opcional de blocos totais retornados quando a leitura recursiva está ativa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista completa dos blocos coletados em Data, junto do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
recursivo := true
profundidade := int64(3)
res, _, err := client.FetchAllBlockContents(ctx, notion.FetchAllBlockContentsParams{
	BlockID:   "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Recursive: &recursivo,
	MaxDepth:  &profundidade,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FetchBlockContents

Lista uma página de filhos diretos de um bloco ou página, com controle explícito de tamanho e cursor.

**Quando usar:** Quando você quer percorrer os blocos de primeiro nível sob demanda sem carregar toda a árvore de uma vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchBlockContents(ctx context.Context, in FetchBlockContentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.BlockID` | `string` | Sim | UUID do bloco ou página pai cujos filhos diretos serão consultados. |
| `in.PageSize` | `*int64` | Não | Limite máximo de blocos filhos retornados nesta página. |
| `in.StartCursor` | `string` | Não | Cursor opaco retornado na resposta anterior para continuar a paginação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com os filhos diretos e o cursor de continuação em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.FetchBlockContents(ctx, notion.FetchBlockContentsParams{
	BlockID:  "11111111-2222-3333-4444-aaaaaaaaaaaa",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FetchBlockMetadata

Consulta tipo, datas de edição, estado de arquivamento e indicação de filhos de um único bloco.

**Quando usar:** Antes de atualizar ou apagar um bloco específico, para confirmar o tipo atual dele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchBlockMetadata(ctx context.Context, in FetchBlockMetadataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.BlockID` | `string` | Sim | UUID do bloco cujos metadados serão lidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON com os metadados do bloco em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.FetchBlockMetadata(ctx, notion.FetchBlockMetadataParams{
	BlockID: "44444444-aaaa-bbbb-cccc-dddddddddddd",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FetchComments

Lista os comentários vinculados a uma página ou bloco específico com suporte a paginação.

**Quando usar:** Para sincronizar discussões de revisão com um sistema de tickets ou gerar histórico de aprovações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchComments(ctx context.Context, in FetchCommentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageID` | `string` | Não | UUID da página alvo para listar comentários do documento. |
| `in.BlockID` | `string` | Não | UUID do bloco alvo quando a consulta é restrita a um trecho específico. |
| `in.PageSize` | `*int64` | Não | Número máximo de comentários devolvidos por chamada. |
| `in.StartCursor` | `string` | Não | Cursor de paginação obtido na consulta anterior. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de comentários em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.FetchComments(ctx, notion.FetchCommentsParams{
	PageID:   "11111111-2222-3333-4444-aaaaaaaaaaaa",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FetchData

Consulta páginas ou bancos de dados do workspace selecionando o tipo de recurso e um termo opcional.

**Quando usar:** Para listar rapidamente bancos ou páginas disponíveis ao configurar um seletor de destino na sua aplicação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchData(ctx context.Context, in FetchDataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Query` | `string` | Não | Termo opcional para filtrar resultados por título ou conteúdo. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de itens por página, entre 1 e 100. |
| `in.FetchType` | `string` | Sim | Tipo de recurso buscado, como "pages" ou "databases". |
| `in.StartCursor` | `string` | Não | Cursor de continuação para ler a página seguinte. |
| `in.OriginalPageSize` | `*int64` | Não | Tamanho de página pedido originalmente antes de eventual limitação automática. |
| `in.PageSizeWasCapped` | `*bool` | Não | Indica se o tamanho de página foi reduzido ao teto aceito pela ferramenta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON com os itens correspondentes ao tipo pedido e cursor de paginação em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.FetchData(ctx, notion.FetchDataParams{
	FetchType: "databases",
	Query:     "Projetos",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FetchDatabase

Lê a definição completa de um banco de dados, incluindo título, descrição e todas as colunas com seus tipos.

**Quando usar:** Antes de montar filtros ou inserir linhas, para descobrir os nomes exatos e tipos das propriedades do banco.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchDatabase(ctx context.Context, in FetchDatabaseParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.DatabaseID` | `string` | Sim | UUID do banco de dados a inspecionar, com ou sem hifens. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Esquema completo do banco de dados em Data, junto ao LogID e à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.FetchDatabase(ctx, notion.FetchDatabaseParams{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FetchRow

Consulta todos os dados e propriedades de uma linha específica de banco de dados pelo identificador da página.

**Quando usar:** Quando você já conhece o UUID da linha e precisa ler seus campos atualizados antes de processá-la.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchRow(ctx context.Context, in FetchRowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageID` | `string` | Sim | UUID da página que representa a linha do banco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON da linha consultada em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.FetchRow(ctx, notion.FetchRowParams{
	PageID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetAboutMe

Retorna informações da integração autenticada pela ferramenta legada do Composio; prefira WhoAmI ou GetAboutUser.

**Quando usar:** Somente ao sustentar fluxos antigos que ainda leem o formato de resposta da ferramenta descontinuada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAboutMe(ctx context.Context, in GetAboutMeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in` | `GetAboutMeParams` | Sim | Struct vazia exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da identidade autenticada devolvido pela ferramenta legada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
var entrada notion.GetAboutMeParams
res, _, err := client.GetAboutMe(ctx, entrada)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetAboutUser

Obtém nome, tipo e dados públicos de um usuário específico do workspace pelo identificador.

**Quando usar:** Para enriquecer notificações ou relatórios exibindo quem criou ou editou uma página no Notion.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAboutUser(ctx context.Context, in GetAboutUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.UserID` | `string` | Sim | Identificador único do usuário no Notion. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Detalhes JSON do usuário consultado em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.GetAboutUser(ctx, notion.GetAboutUserParams{
	UserID: "usr_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageMarkdown

Exporta o conteúdo de uma página do Notion em Markdown; páginas muito extensas podem vir truncadas na resposta.

**Quando usar:** Para alimentar bases de conhecimento, pipelines de documentação ou resumos em texto sem percorrer bloco por bloco.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageMarkdown(ctx context.Context, in GetPageMarkdownParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageID` | `string` | Sim | UUID da página que será exportada em Markdown. |
| `in.IncludeTranscript` | `*bool` | Não | Quando verdadeiro, inclui transcrições de notas de reunião no Markdown devolvido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON contendo o texto Markdown da página e eventuais indicadores de truncamento em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
transcricao := false
res, _, err := client.GetPageMarkdown(ctx, notion.GetPageMarkdownParams{
	PageID:            "11111111-2222-3333-4444-aaaaaaaaaaaa",
	IncludeTranscript: &transcricao,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPageProperty

Consulta o valor de uma propriedade específica de uma página, com suporte a paginação para relações, rollups e textos longos.

**Quando usar:** Quando uma propriedade tem muitos itens e a leitura normal da página devolve apenas parte do valor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPageProperty(ctx context.Context, in GetPagePropertyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageID` | `string` | Sim | UUID da página dona da propriedade. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de itens retornados em propriedades paginadas como relações ou rollups. |
| `in.PropertyID` | `string` | Sim | Identificador interno ou nome exato da propriedade desejada. |
| `in.StartCursor` | `string` | Não | Cursor retornado na página anterior quando a propriedade tem mais itens. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Valor completo ou paginado da propriedade em Data, acompanhado do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.GetPageProperty(ctx, notion.GetPagePropertyParams{
	PageID:     "11111111-2222-3333-4444-aaaaaaaaaaaa",
	PropertyID: "Status",
	PageSize:   &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetPlugin

Lê os metadados e configurações de um plugin específico pelo identificador obtido na listagem.

**Quando usar:** Para inspecionar capacidades ou estado de um plugin habilitado no workspace conectado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPlugin(ctx context.Context, in GetPluginParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PluginID` | `string` | Sim | Identificador do plugin obtido na listagem de plugins. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON com os detalhes do plugin em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.GetPlugin(ctx, notion.GetPluginParams{
	PluginID: "plg_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetViewQueryResults

Recupera uma página de registros de uma consulta de visualização criada anteriormente com CreateViewQuery.

**Quando usar:** Para percorrer todos os itens exibidos em uma visualização do Notion respeitando filtros e ordem da aba.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetViewQueryResults(ctx context.Context, in GetViewQueryResultsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.ViewID` | `string` | Sim | Identificador da visualização consultada. |
| `in.QueryID` | `string` | Sim | Identificador da consulta em cache criada anteriormente. |
| `in.PageSize` | `*int64` | Não | Número máximo de registros retornados nesta chamada. |
| `in.StartCursor` | `string` | Não | Cursor opaco da página anterior para avançar nos resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com os registros da visualização e o cursor seguinte em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.GetViewQueryResults(ctx, notion.GetViewQueryResultsParams{
	ViewID:   "view_exemplo_01",
	QueryID:  "qry_exemplo_01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InsertRow

Insere uma linha nova em um banco de dados com propriedades e blocos filhos em JSON; textos acima de 2.000 unidades UTF-16 nos blocos podem ser cortados, então prefira CreateDatabaseItem para texto longo.

**Quando usar:** Quando você precisa enviar propriedades em JSON bruto ou montar blocos filhos variados já na criação da linha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertRow(ctx context.Context, in InsertRowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Icon` | `string` | Não | Emoji opcional exibido como ícone da linha. |
| `in.Cover` | `string` | Não | URL externa opcional para a imagem de capa. |
| `in.Properties` | `[]json.RawMessage` | Não | Lista opcional de objetos JSON com nome, tipo e valor de cada coluna. |
| `in.DatabaseID` | `string` | Sim | UUID do banco de dados que receberá o novo registro. |
| `in.ChildBlocks` | `[]json.RawMessage` | Não | Lista opcional de objetos JSON representando blocos adicionados ao corpo da linha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da linha recém-inserida no banco em Data, junto ao LogID e à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
prop := json.RawMessage(`{"name":"Nome","type":"title","value":"Contrato 2027"}`)
res, _, err := client.InsertRow(ctx, notion.InsertRowParams{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	Properties: []json.RawMessage{prop},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InsertRowFromNL

Cria uma nova linha em um banco de dados interpretando uma frase em linguagem natural para preencher as colunas.

**Quando usar:** Ao transformar comandos rápidos digitados por operadores ou bots de chat em registros estruturados no banco.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertRowFromNL(ctx context.Context, in InsertRowFromNLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Icon` | `string` | Não | Emoji opcional aplicado como ícone da linha. |
| `in.Cover` | `string` | Não | URL opcional de imagem usada como capa da linha. |
| `in.NlQuery` | `string` | Sim | Frase em linguagem natural descrevendo os valores da nova linha. |
| `in.DatabaseID` | `string` | Sim | UUID do banco de dados onde o registro será inserido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da linha gerada a partir da frase em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.InsertRowFromNL(ctx, notion.InsertRowFromNLParams{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	NlQuery:    "Criar tarefa Revisar contrato com prioridade Alta para ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListDataSourceTemplates

Lista os modelos cadastrados em uma fonte de dados do Notion com controle de paginação.

**Quando usar:** Para oferecer aos usuários a escolha de qual modelo oficial aplicar ao abrir um novo registro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListDataSourceTemplates(ctx context.Context, in ListDataSourceTemplatesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageSize` | `*int64` | Não | Quantidade de modelos retornada por página, entre 1 e 100. |
| `in.StartCursor` | `string` | Não | Cursor para solicitar a próxima página da listagem. |
| `in.DataSourceID` | `string` | Sim | UUID da fonte de dados cujos modelos serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista JSON dos modelos da fonte de dados e cursor de paginação em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListDataSourceTemplates(ctx, notion.ListDataSourceTemplatesParams{
	DataSourceID: "33333333-4444-aaaa-bbbb-cccccccccccc",
	PageSize:     &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListFileUploads

Lista os uploads de arquivo registrados na conta conectada, com tamanho de página e cursor opcionais.

**Quando usar:** Para auditar arquivos enviados recentemente ou localizar um upload pendente de conclusão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListFileUploads(ctx context.Context, in ListFileUploadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de uploads incluídos na resposta. |
| `in.StartCursor` | `string` | Não | Cursor da página anterior para continuar a listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com os registros de upload e cursor seguinte em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListFileUploads(ctx, notion.ListFileUploadsParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListPlugins

Lista os plugins acessíveis na integração conectada do Notion com paginação.

**Quando usar:** Para descobrir os identificadores dos plugins instalados antes de consultar detalhes individuais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPlugins(ctx context.Context, in ListPluginsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageSize` | `*int64` | Não | Limite de plugins retornados por página, entre 1 e 100. |
| `in.StartCursor` | `string` | Não | Cursor opaco devolvido na resposta anterior. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de plugins em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.ListPlugins(ctx, notion.ListPluginsParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListUsers

Lista as pessoas e integrações visíveis no workspace do Notion conectado.

**Quando usar:** Para mapear responsáveis por e-mail ou montar listas de atribuição de tarefas no seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListUsers(ctx context.Context, in ListUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageSize` | `*int64` | Não | Número desejado de usuários por página. |
| `in.StartCursor` | `string` | Não | Cursor da página anterior; omita para iniciar do começo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de usuários do workspace em Data, mais o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListUsers(ctx, notion.ListUsersParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListViews

Lista as visualizações disponíveis em um banco de dados ou fonte de dados do Notion.

**Quando usar:** Para descobrir o ViewID correto antes de consultar, atualizar ou remover uma visualização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListViews(ctx context.Context, in ListViewsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de referências de visualização por resposta. |
| `in.DatabaseID` | `string` | Não | UUID opcional do banco de dados cujas visualizações serão listadas. |
| `in.StartCursor` | `string` | Não | Cursor opaco para buscar a página seguinte. |
| `in.DataSourceID` | `string` | Não | Identificador opcional da fonte de dados para filtrar as visualizações. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista JSON com referências das visualizações encontradas e cursor em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListViews(ctx, notion.ListViewsParams{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	PageSize:   &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.MovePage

Transfere uma página existente para outro local do workspace, trocando sua página ou banco pai.

**Quando usar:** Ao reorganizar documentos concluídos para uma área de arquivo ou mudar uma página entre departamentos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MovePage(ctx context.Context, in MovePageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Parent` | `string` | Sim | Identificador da página ou banco de destino que passará a ser o pai. |
| `in.PageID` | `string` | Sim | UUID da página que mudará de lugar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da página já vinculada ao novo pai em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.MovePage(ctx, notion.MovePageParams{
	PageID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Parent: "66666666-7777-8888-9999-eeeeeeeeeeee",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.QueryDataSource

Consulta registros diretamente em uma fonte de dados do Notion aplicando filtros, ordenação e seleção de colunas.

**Quando usar:** Em bancos com múltiplas fontes de dados ou quando você quer restringir as propriedades retornadas para economizar tráfego.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryDataSource(ctx context.Context, in QueryDataSourceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Sorts` | `[]json.RawMessage` | Não | Lista ordenada de critérios JSON de classificação. |
| `in.Filter` | `json.RawMessage` | Não | Objeto JSON de filtro que restringe os registros devolvidos. |
| `in.PageSize` | `*int64` | Não | Limite de registros retornados por página, entre 1 e 100. |
| `in.StartCursor` | `string` | Não | Cursor retornado na página anterior para paginar resultados. |
| `in.DataSourceID` | `string` | Sim | UUID da fonte de dados consultada, com ou sem hifens. |
| `in.FilterProperties` | `[]string` | Não | Lista de nomes ou identificadores de colunas a incluir em cada registro retornado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com os registros da fonte de dados, cursor e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.QueryDataSource(ctx, notion.QueryDataSourceParams{
	DataSourceID:     "33333333-4444-aaaa-bbbb-cccccccccccc",
	PageSize:         &limite,
	FilterProperties: []string{"Nome", "Status"},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.QueryDatabase

Consulta linhas de um banco de dados com ordenação e paginação sem filtro composto.

**Quando usar:** Para ler todas as linhas de um banco pequeno ou sincronizar periodicamente a tabela inteira.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryDatabase(ctx context.Context, in QueryDatabaseParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Sorts` | `[]json.RawMessage` | Não | Lista de regras JSON para ordenar as linhas. |
| `in.PageSize` | `*int64` | Não | Quantidade de linhas retornadas por requisição. |
| `in.DatabaseID` | `string` | Não | UUID do banco de dados consultado. |
| `in.StartCursor` | `string` | Não | Cursor opaco para buscar a página seguinte. |
| `in.DataSourceID` | `string` | Não | Identificador opcional de fonte de dados quando o banco reúne múltiplas fontes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com as linhas retornadas, indicador de continuação e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.QueryDatabase(ctx, notion.QueryDatabaseParams{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	PageSize:   &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.QueryDatabaseSimple

Consulta um banco de dados com filtro opcional de uma propriedade e ordenação usando structs Go, sem montar JSON manualmente.

**Quando usar:** Para filtrar tarefas por status, dono ou data e receber diretamente a lista tipada de itens com título e URL.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryDatabaseSimple(ctx context.Context, in QueryDatabaseSimpleInput) (QueryDatabaseSimpleResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.DatabaseID` | `string` | Não | UUID obrigatório do banco de dados consultado. |
| `in.Filter.Property` | `string` | Não | Nome exato da propriedade no banco, diferenciando maiúsculas e minúsculas. |
| `in.Filter.PropertyType` | `string` | Não | Chave de tipo da coluna no Notion, como "select", "status", "number" ou "checkbox". |
| `in.Filter.Operator` | `string` | Não | Operador aceito pelo tipo da coluna, como "equals", "contains" ou "greater_than". |
| `in.Filter.Value` | `any` | Não | Valor comparado pelo operador, preservado no tipo original informado. |
| `in.SortProperty` | `string` | Não | Nome da propriedade ou carimbo do sistema ("created_time", "last_edited_time") usado para ordenar. |
| `in.SortDirection` | `string` | Não | Sentido da ordenação: "ascending" ou "descending" (padrão crescente quando há ordenação). |
| `in.PageSize` | `*int64` | Não | Limite opcional de linhas por página, entre 1 e 100. |
| `in.StartCursor` | `string` | Não | Cursor retornado pela página anterior para continuar a leitura. |

**Retorno:** `(QueryDatabaseSimpleResult, *composio.Response, error)`. QueryDatabaseSimpleResult com Items, HasMore, NextCursor, LogID e o payload bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]DatabaseItem` | Lista de linhas já interpretadas com identificador, título, URL e JSON original. |
| `NextCursor` | `string` | Cursor para solicitar a próxima página quando houver mais resultados. |
| `HasMore` | `bool` | Indica se ainda existem mais linhas disponíveis além desta página. |
| `LogID` | `string` | Identificador do log de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A resposta não trouxe a lista de resultados esperada ou continha um item que não é objeto JSON. Inspecione Raw e LogID.
- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.QueryDatabaseSimple(ctx, notion.QueryDatabaseSimpleInput{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	Filter: &notion.DatabaseFilter{
		Property:     "Status",
		PropertyType: "status",
		Operator:     "equals",
		Value:        "Em andamento",
	},
	SortProperty:  "last_edited_time",
	SortDirection: "descending",
	PageSize:      &limite,
})
if err != nil {
	return err
}
fmt.Println(len(res.Items), res.HasMore)
```

### Client.QueryDatabaseWithFilter

Consulta um banco de dados aceitando objetos JSON de filtro composto (and/or) e múltiplos critérios de ordenação.

**Quando usar:** Quando uma regra de negócio combina duas ou mais condições simultâneas que vão além de um filtro simples.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryDatabaseWithFilter(ctx context.Context, in QueryDatabaseWithFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Sorts` | `[]json.RawMessage` | Não | Lista de regras JSON de ordenação em ordem de prioridade. |
| `in.Filter` | `json.RawMessage` | Não | Objeto JSON de filtro seguindo os nomes e tipos reais das colunas do banco. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de linhas por resposta, entre 1 e 100. |
| `in.DatabaseID` | `string` | Sim | UUID do banco de dados consultado. |
| `in.StartCursor` | `string` | Não | Cursor de continuação obtido na resposta anterior. |
| `in.ComposioExecutionMessage` | `string` | Não | Mensagem interna opcional sobre conversões automáticas aplicadas durante a execução. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com as linhas filtradas do banco, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
filtro := json.RawMessage(`{"property":"Status","select":{"equals":"Aprovado"}}`)
limite := int64(30)
res, _, err := client.QueryDatabaseWithFilter(ctx, notion.QueryDatabaseWithFilterParams{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	Filter:     filtro,
	PageSize:   &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ReplacePageContent

Substitui o corpo inteiro de uma página arquivando blocos antigos e gravando os novos; a troca não é atômica, então ative CreateBackup ou DryRun em páginas importantes.

**Quando usar:** Ao regenerar automaticamente painéis de status ou documentação espelhada de outro sistema mantendo uma cópia de segurança.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplacePageContent(ctx context.Context, in ReplacePageContentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.DryRun` | `*bool` | Não | Quando verdadeiro, simula o que seria removido e inserido sem modificar a página. |
| `in.PageID` | `string` | Sim | UUID da página cujo conteúdo será substituído. |
| `in.NewChildren` | `[]json.RawMessage` | Sim | Lista de objetos JSON com os novos blocos que formarão o corpo da página. |
| `in.BackupParent` | `json.RawMessage` | Não | Objeto JSON especificando o local pai da página de cópia de segurança. |
| `in.CreateBackup` | `*bool` | Não | Quando verdadeiro, salva uma cópia da página atual antes de alterar seu conteúdo. |
| `in.BackupTitleSuffix` | `string` | Não | Sufixo acrescentado ao título original ao gerar a página de backup. |
| `in.ArchiveExistingChildren` | `*bool` | Não | Define se os blocos atuais da página serão arquivados antes de gravar os novos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resumo JSON das remoções, inserções e eventual página de backup em Data.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
backup := true
simular := false
bloco := json.RawMessage(`{"object":"block","type":"paragraph","paragraph":{"rich_text":[{"type":"text","text":{"content":"Versão atualizada"}}]}}`)
res, _, err := client.ReplacePageContent(ctx, notion.ReplacePageContentParams{
	PageID:       "11111111-2222-3333-4444-aaaaaaaaaaaa",
	NewChildren:  []json.RawMessage{bloco},
	CreateBackup: &backup,
	DryRun:       &simular,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RetrieveComment

Busca o texto, autor e metadados de um único comentário pelo identificador.

**Quando usar:** Ao receber um ID de comentário via webhook ou log e precisar carregar o conteúdo completo dele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RetrieveComment(ctx context.Context, in RetrieveCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no Notion. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON do comentário consultado em Data, mais o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.RetrieveComment(ctx, notion.RetrieveCommentParams{
	CommentID: "cmt_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RetrieveDatabaseProperty

Consulta a configuração detalhada de uma coluna específica de um banco de dados, como opções de select ou fórmula.

**Quando usar:** Para validar se uma opção de status existe no esquema antes de gravar ou migrar linhas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RetrieveDatabaseProperty(ctx context.Context, in RetrieveDatabasePropertyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.DatabaseID` | `string` | Sim | UUID do banco de dados ao qual a coluna pertence. |
| `in.PropertyID` | `string` | Sim | Identificador interno ou nome da coluna consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Definição JSON da propriedade consultada em Data e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.RetrieveDatabaseProperty(ctx, notion.RetrieveDatabasePropertyParams{
	DatabaseID: "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	PropertyID: "Status",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RetrieveFileUpload

Verifica o status, tamanho e validade de um upload de arquivo registrado no Notion.

**Quando usar:** Para confirmar se um arquivo importado por URL ou enviado em partes já ficou pronto para uso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RetrieveFileUpload(ctx context.Context, in RetrieveFileUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.FileUploadID` | `string` | Sim | UUID do registro de upload de arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON com o estado atual do upload em Data e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.RetrieveFileUpload(ctx, notion.RetrieveFileUploadParams{
	FileUploadID: "up_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RetrievePage

Lê propriedades, título, URL, ícone, capa e datas de uma página do Notion pelo identificador.

**Quando usar:** Para conferir os metadados de uma página específica sem precisar baixar todos os blocos do corpo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RetrievePage(ctx context.Context, in RetrievePageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.PageID` | `string` | Sim | UUID da página consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Objeto JSON completo da página consultada em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.RetrievePage(ctx, notion.RetrievePageParams{
	PageID: "11111111-2222-3333-4444-aaaaaaaaaaaa",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.RetrieveView

Carrega filtros, ordenação, tipo e ajustes visuais de uma visualização específica do Notion.

**Quando usar:** Para auditar ou clonar a configuração de uma visualização existente em outro banco de dados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RetrieveView(ctx context.Context, in RetrieveViewParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.ViewID` | `string` | Sim | Identificador único da visualização consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Definição JSON completa da visualização em Data, junto ao LogID e à resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.RetrieveView(ctx, notion.RetrieveViewParams{
	ViewID: "view_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Search

Pesquisa páginas e bancos acessíveis no workspace por título, tipo de objeto e ordenação por última edição, devolvendo structs Go prontas.

**Quando usar:** Para localizar rapidamente páginas ou bancos por nome em comandos de busca, integrações de chat ou telas de seleção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) Search(ctx context.Context, in SearchInput) (SearchResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Query` | `string` | Não | Texto pesquisado nos títulos de páginas e bancos, preservado sem cortes. |
| `in.ObjectType` | `string` | Não | Restringe a busca a "page" ou "database" quando preenchido. |
| `in.SortDirection` | `string` | Não | Ordena por última edição em ordem "ascending" ou "descending". |
| `in.PageSize` | `*int64` | Não | Limite opcional de resultados por página, entre 1 e 100. |
| `in.StartCursor` | `string` | Não | Cursor opaco da página anterior para paginar resultados. |
| `in.FilterProperties` | `[]string` | Não | Lista opcional de nomes ou identificadores de colunas retornadas em cada página. |

**Retorno:** `(SearchResult, *composio.Response, error)`. SearchResult tipado com Items, HasMore, NextCursor, LogID e o JSON original.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]SearchItem` | Lista de páginas e bancos encontrados já interpretados. |
| `NextCursor` | `string` | Cursor para solicitar a página seguinte quando houver continuação. |
| `HasMore` | `bool` | Indica se há resultados adicionais além desta página. |
| `LogID` | `string` | Identificador de execução registrado pelo Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: O retorno não trouxe uma lista reconhecida de resultados ou continha item inválido. Examine Raw e LogID.
- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.Search(ctx, notion.SearchInput{
	Query:         "Roadmap",
	ObjectType:    "page",
	SortDirection: "descending",
	PageSize:      &limite,
})
if err != nil {
	return err
}
fmt.Println(len(res.Items), res.HasMore)
```

### Client.SearchPages

Executa diretamente a busca do Notion por páginas e bancos devolvendo o payload JSON bruto da ferramenta.

**Quando usar:** Quando você quer inspecionar campos extras de cada resultado bruto que não entram no resumo do atalho Search.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchPages(ctx context.Context, in SearchPagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Query` | `string` | Não | Texto buscado nos títulos do workspace. |
| `in.Direction` | `string` | Não | Sentido da ordenação aplicada ao carimbo de tempo ("ascending" ou "descending"). |
| `in.PageSize` | `*int64` | Não | Quantidade de itens devolvidos na página de resposta. |
| `in.Timestamp` | `string` | Não | Campo temporal usado na ordenação, como "last_edited_time". |
| `in.FilterValue` | `string` | Não | Valor do filtro de tipo, como "page" ou "database". |
| `in.StartCursor` | `string` | Não | Cursor de continuação vindo de uma busca anterior. |
| `in.FilterProperty` | `string` | Não | Campo usado no filtro de tipo, normalmente "object". |
| `in.FilterProperties` | `[]string` | Não | Lista de propriedades específicas a incluir no objeto de cada página retornada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página JSON com os resultados encontrados, cursor de paginação e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
limite := int64(15)
res, _, err := client.SearchPages(ctx, notion.SearchPagesParams{
	Query:          "Onboarding",
	FilterProperty: "object",
	FilterValue:    "page",
	PageSize:       &limite,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SendFileUpload

Transmite os bytes do arquivo (ou de uma parte específica) para um upload já aberto no Notion.

**Quando usar:** Na etapa intermediária de envio de anexos, logo depois de registrar o upload com CreateFileUpload.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendFileUpload(ctx context.Context, in SendFileUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.File` | `json.RawMessage` | Sim | Objeto JSON com metadados do arquivo, como nome e tipo MIME. |
| `in.PartNumber` | `*int64` | Não | Número sequencial da parte enviada, obrigatório no modo multiparte. |
| `in.FileUploadID` | `string` | Sim | Identificador do upload criado anteriormente. |
| `in.FileContentBase64` | `string` | Não | Conteúdo opcional do arquivo codificado em base64. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação JSON do recebimento do arquivo ou parte em Data e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
meta := json.RawMessage(`{"name":"nota.txt","mimetype":"text/plain"}`)
res, _, err := client.SendFileUpload(ctx, notion.SendFileUploadParams{
	FileUploadID:      "up_exemplo_01",
	File:              meta,
	FileContentBase64: "T2zDoSwgTm90aW9uIQ==",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateBlock

Sobrescreve o texto, linguagem de código ou propriedades adicionais de um bloco existente no Notion.

**Quando usar:** Para corrigir um parágrafo específico, marcar uma tarefa como concluída ou atualizar um trecho de código sem recriar a página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateBlock(ctx context.Context, in UpdateBlockParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Content` | `string` | Sim | Novo texto gravado no bloco. |
| `in.BlockID` | `string` | Sim | UUID do bloco que será editado. |
| `in.Language` | `string` | Não | Linguagem de programação aplicada quando o bloco é de código. |
| `in.BlockType` | `string` | Não | Tipo do bloco alvo, como "paragraph", "to_do" ou "code". |
| `in.AdditionalProperties` | `json.RawMessage` | Não | Objeto JSON opcional com propriedades específicas do tipo de bloco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON do bloco atualizado em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.UpdateBlock(ctx, notion.UpdateBlockParams{
	BlockID:   "44444444-aaaa-bbbb-cccc-dddddddddddd",
	BlockType: "paragraph",
	Content:   "Texto revisado após aprovação.",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateComment

Edita o conteúdo em Markdown ou texto rico de um comentário publicado anteriormente pela mesma conexão.

**Quando usar:** Para corrigir um aviso automático ou atualizar o status exibido em um comentário de acompanhamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Markdown` | `string` | Não | Novo conteúdo inline do comentário escrito em Markdown. |
| `in.RichText` | `[]json.RawMessage` | Não | Lista com até 100 objetos JSON de texto rico, menção ou equação. |
| `in.CommentID` | `string` | Sim | Identificador do comentário que será modificado. |
| `in.MarkdownVersion` | `string` | Não | Versão do analisador de Markdown aplicada na edição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON do comentário editado em Data, acompanhado do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.UpdateComment(ctx, notion.UpdateCommentParams{
	CommentID: "cmt_exemplo_01",
	Markdown:  "Status atualizado: entrega validada.",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateDatabaseSchema

Altera título, descrição ou definições de colunas de um banco de dados existente no Notion.

**Quando usar:** Durante evoluções de processo que exigem adicionar novas colunas ou renomear propriedades em bancos já em uso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDatabaseSchema(ctx context.Context, in UpdateDatabaseSchemaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Title` | `string` | Não | Novo título do banco de dados. |
| `in.Properties` | `[]json.RawMessage` | Não | Lista de objetos JSON descrevendo inclusões, renomeações ou ajustes de colunas. |
| `in.DatabaseID` | `string` | Sim | UUID obrigatório do banco de dados a atualizar. |
| `in.Description` | `string` | Não | Nova descrição textual exibida abaixo do título do banco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Esquema atualizado do banco em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.UpdateDatabaseSchema(ctx, notion.UpdateDatabaseSchemaParams{
	DatabaseID:  "22222222-3333-4444-aaaa-bbbbbbbbbbbb",
	Title:       "Projetos 2027",
	Description: "Acompanhamento de entregas por squad.",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdatePage

Modifica propriedades, ícone, capa ou estado de arquivamento de uma página existente.

**Quando usar:** Para atualizar colunas de uma página em banco de dados ou trocar capa e ícone de um documento publicado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePage(ctx context.Context, in UpdatePageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Icon` | `json.RawMessage` | Não | Objeto JSON definindo o novo ícone da página. |
| `in.Cover` | `json.RawMessage` | Não | Objeto JSON definindo a nova imagem de capa da página. |
| `in.PageID` | `string` | Sim | UUID da página a modificar. |
| `in.Archived` | `*bool` | Não | Envia a página para a lixeira quando true ou restaura quando false. |
| `in.Properties` | `json.RawMessage` | Não | Mapa JSON relacionando nomes de colunas aos novos valores da página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da página após a gravação em Data, junto do LogID e da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
props := json.RawMessage(`{"Status":{"status":{"name":"Concluído"}}}`)
res, _, err := client.UpdatePage(ctx, notion.UpdatePageParams{
	PageID:     "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Properties: props,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdatePageMarkdown

Aplica edições pontuais de busca e troca ou substitui todo o conteúdo de uma página usando Markdown; no modo replace_content o corpo anterior inteiro é sobrescrito.

**Quando usar:** Para manter seções de documentação sincronizadas com um repositório Git sem manipular blocos JSON um a um.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePageMarkdown(ctx context.Context, in UpdatePageMarkdownParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Type` | `string` | Sim | Modo de edição: "update_content" para ajustes pontuais ou "replace_content" para reescrita total. |
| `in.PageID` | `string` | Sim | UUID da página que será alterada. |
| `in.UpdateContent` | `json.RawMessage` | Não | Comando JSON de busca e substituição pontual, exigido quando o modo é "update_content". |
| `in.ReplaceContent` | `json.RawMessage` | Não | Comando JSON de substituição total do corpo, exigido quando o modo é "replace_content". |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON confirmando a atualização em Markdown em Data e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
cmd := json.RawMessage(`{"new_str":"## Versão 2.0\n\nConteúdo revisado."}`)
res, _, err := client.UpdatePageMarkdown(ctx, notion.UpdatePageMarkdownParams{
	PageID:         "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Type:           "replace_content",
	ReplaceContent: cmd,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateRow

Atualiza colunas, ícone e capa de uma linha de banco de dados, ou arquiva a linha quando DeleteRow é verdadeiro.

**Quando usar:** Ao refletir mudanças de status de um CRM, ERP ou sistema de chamados diretamente na linha correspondente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateRow(ctx context.Context, in UpdateRowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Icon` | `string` | Não | Emoji opcional para atualizar o ícone da linha. |
| `in.Cover` | `string` | Não | URL externa opcional para trocar a capa da linha. |
| `in.RowID` | `string` | Sim | UUID obrigatório da página que representa a linha. |
| `in.DeleteRow` | `*bool` | Não | Quando verdadeiro, arquiva a página da linha retirando-a da visão ativa. |
| `in.Properties` | `[]json.RawMessage` | Não | Lista de objetos JSON com as colunas a atualizar na linha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON da linha atualizada ou arquivada em Data, o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
prop := json.RawMessage(`{"name":"Prioridade","type":"select","value":"Alta"}`)
res, _, err := client.UpdateRow(ctx, notion.UpdateRowParams{
	RowID:      "11111111-2222-3333-4444-aaaaaaaaaaaa",
	Properties: []json.RawMessage{prop},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateView

Atualiza nome, filtros, ordenação, filtros rápidos ou configuração visual de uma visualização existente.

**Quando usar:** Para ajustar os critérios de exibição de um quadro ou tabela sem apagar e recriar a aba.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateView(ctx context.Context, in UpdateViewParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Name` | `string` | Não | Novo nome exibido na aba da visualização. |
| `in.Sorts` | `[]json.RawMessage` | Não | Lista JSON de regras de ordenação; envie null explícito para limpar a ordenação. |
| `in.Filter` | `json.RawMessage` | Não | Objeto JSON de filtro; envie null explícito para limpar o filtro atual. |
| `in.ViewID` | `string` | Sim | Identificador obrigatório da visualização editada. |
| `in.Configuration` | `json.RawMessage` | Não | Objeto JSON com opções de exibição atualizadas da visualização. |
| `in.QuickFilters` | `json.RawMessage` | Não | Objeto JSON de filtros rápidos; envie null explícito para removê-los. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Definição JSON atualizada da visualização em Data e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
res, _, err := client.UpdateView(ctx, notion.UpdateViewParams{
	ViewID: "view_exemplo_01",
	Name:   "Entregas da Semana",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpsertRows

Insere linhas novas ou atualiza registros correspondentes em lote em uma fonte de dados ou banco do Notion.

**Quando usar:** Em rotinas de sincronização periódica que importam catálogos, pedidos ou métricas sem duplicar registros já existentes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpsertRows(ctx context.Context, in UpsertRowsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in.Items` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON representando cada linha a inserir ou atualizar. |
| `in.Options` | `json.RawMessage` | Não | Objeto JSON opcional com regras de correspondência e comportamento do upsert. |
| `in.DatabaseID` | `string` | Não | UUID legado do banco de dados quando a fonte de dados não é informada. |
| `in.DataSourceID` | `string` | Não | UUID preferencial da fonte de dados de destino. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resumo JSON das linhas inseridas e atualizadas em Data, mais o LogID e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
item := json.RawMessage(`{"properties":{"Código":"SKU-100","Nome":"Plano Anual"}}`)
res, _, err := client.UpsertRows(ctx, notion.UpsertRowsParams{
	DataSourceID: "33333333-4444-aaaa-bbbb-cccccccccccc",
	Items:        []json.RawMessage{item},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Informa a versão do toolkit Notion atualmente fixada no cliente.

**Quando usar:** Para registrar em logs de diagnóstico qual revisão do toolkit está ativa na instância.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. String com o identificador da versão do toolkit configurado no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
versao := client.Version()
fmt.Println(versao)
```

### Client.WhoAmI

Consulta a identidade da integração e os dados do workspace atualmente conectados no Notion.

**Quando usar:** Para validar a conexão logo após autenticar uma conta ou exibir o nome do workspace nas configurações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo máximo da chamada. |
| `in` | `WhoAmIParams` | Sim | Struct vazia exigida pela assinatura do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. JSON com os dados da conta e do workspace autenticados em Data e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio para auditoria e suporte. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta; use Decode para preencher uma struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto com a execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
var entrada notion.WhoAmIParams
res, _, err := client.WhoAmI(ctx, entrada)
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

## Opções de configuração

### WithConnectedAccountID

Configura o identificador padrão da conta conectada do Notion enviado em todas as chamadas do cliente.

**Quando usar:** Quando uma instância do cliente opera sempre sobre a mesma conta conectada no Composio.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada no Composio, como "ca_exemplo_01". |

**Retorno:** `Option`. Option validada para uso em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := notion.WithConnectedAccountID("ca_exemplo_01")
c, err := notion.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Configura o identificador padrão de usuário final encaminhado ao Composio em cada execução de ferramenta.

**Quando usar:** Quando a conta conectada no Composio é selecionada pelo identificador do usuário final em vez de uma conta fixa.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do usuário final no Composio, como "usr_exemplo_01". |

**Retorno:** `Option`. Option validada para uso em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := notion.WithUserID("usr_exemplo_01")
c, err := notion.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada do toolkit Notion usada pelo cliente nas chamadas ao Composio.

**Quando usar:** Ao testar ou fixar explicitamente outra revisão do toolkit sem modificar o código do pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Identificador da versão do toolkit Notion no Composio, como "20261211_00". |

**Retorno:** `Option`. Option validada para uso em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := notion.WithVersion(notion.DefaultVersion)
c, err := notion.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Constrói um cliente do Notion reutilizando um cliente base do Composio já inicializado.

**Quando usar:** Quando a aplicação compartilha um único cliente base do Composio entre vários toolkits ou usa transporte HTTP customizado.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base do Composio já criado; não pode ser nulo. |
| `opts` | `...Option` | Não | Opções funcionais para definir conta conectada, usuário ou versão do toolkit. |

**Retorno:** `(*Client, error)`. Ponteiro para o Client configurado ou erro de validação das opções.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := notion.NewClient(cc,
	notion.WithConnectedAccountID("ca_exemplo_01"),
	notion.WithUserID("usr_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Cria o cliente base do Composio e o cliente do Notion lendo automaticamente as variáveis de ambiente.

**Quando usar:** Na inicialização de APIs, CLIs ou workers configurados por variáveis como COMPOSIO_API_KEY e COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas que prevalecem sobre os valores lidos do ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para o Client pronto para uso ou erro quando falta variável obrigatória.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Notion recusou a operação por falta de permissão, identificador inexistente, validação ou limite de requisições. Use errors.As para *ProviderError e inspecione código e status devolvidos pelo Notion antes de decidir o próximo passo.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Notion foi rejeitada. Confira COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização do workspace segue válida.
- `composio.ErrRateLimited`: O Composio ou o Notion limitou temporariamente o ritmo de chamadas. Aguarde o intervalo informado antes de repetir consultas.
- `composio.ErrWriteResponseUnreadable`: A alteração pode já ter sido gravada no Notion, mas a resposta chegou ilegível ou incompleta. Consulte a página, o bloco ou o banco de dados antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: O prazo do contexto expirou antes de o Composio devolver a resposta. Aumente o timeout do contexto ou verifique a estabilidade da rede.

**Exemplo:**

```go
c, err := notion.NewClientFromEnv(
	notion.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261211_00"` | Versão fixa do toolkit Notion no Composio aplicada por padrão quando nenhuma versão explícita é informada. |
| `MaxBlockTextUnits` | `2000` | Limite máximo de 2.000 unidades de código UTF-16 aceito pelo Notion em cada trecho de texto rico de bloco. |
| `SlugAddMultiplePageContent` | `"NOTION_ADD_MULTIPLE_PAGE_CONTENT"` | Slug da ferramenta do Composio que adiciona vários blocos de conteúdo de uma vez em uma página ou bloco. |
| `SlugAddPageContent` | `"NOTION_ADD_PAGE_CONTENT"` | Slug da ferramenta descontinuada do Composio para inserir um único bloco de conteúdo em uma página. |
| `SlugAppendBlockChildren` | `"NOTION_APPEND_BLOCK_CHILDREN"` | Slug da ferramenta do Composio que anexa blocos brutos da API avançada do Notion como filhos. |
| `SlugAppendCodeBlocks` | `"NOTION_APPEND_CODE_BLOCKS"` | Slug da ferramenta do Composio para anexar blocos de código, citação e equação. |
| `SlugAppendLayoutBlocks` | `"NOTION_APPEND_LAYOUT_BLOCKS"` | Slug da ferramenta do Composio para anexar blocos de estrutura como divisores, sumário e colunas. |
| `SlugAppendMediaBlocks` | `"NOTION_APPEND_MEDIA_BLOCKS"` | Slug da ferramenta do Composio para anexar blocos de mídia como imagem, vídeo, áudio e arquivo. |
| `SlugAppendTableBlocks` | `"NOTION_APPEND_TABLE_BLOCKS"` | Slug da ferramenta do Composio para anexar tabelas estruturadas em páginas ou blocos. |
| `SlugAppendTaskBlocks` | `"NOTION_APPEND_TASK_BLOCKS"` | Slug da ferramenta do Composio para anexar listas de tarefas, toggles e callouts. |
| `SlugAppendTextBlocks` | `"NOTION_APPEND_TEXT_BLOCKS"` | Slug da ferramenta do Composio para anexar parágrafos, títulos e listas de texto. |
| `SlugArchivePage` | `"NOTION_ARCHIVE_NOTION_PAGE"` | Slug da ferramenta do Composio que envia uma página para a lixeira ou a restaura. |
| `SlugCompleteFileUpload` | `"NOTION_COMPLETE_FILE_UPLOAD"` | Slug da ferramenta do Composio que conclui um envio de arquivo em múltiplas partes. |
| `SlugCreateComment` | `"NOTION_CREATE_COMMENT"` | Slug da ferramenta do Composio que publica um comentário em página ou discussão existente. |
| `SlugCreateDatabase` | `"NOTION_CREATE_DATABASE"` | Slug da ferramenta do Composio que cria um banco de dados filho dentro de uma página. |
| `SlugCreateFileUpload` | `"NOTION_CREATE_FILE_UPLOAD"` | Slug da ferramenta do Composio que inicia um registro de upload de arquivo no Notion. |
| `SlugCreatePage` | `"NOTION_CREATE_NOTION_PAGE"` | Slug da ferramenta do Composio que cria uma página nova com título e Markdown opcional. |
| `SlugCreateView` | `"NOTION_CREATE_VIEW"` | Slug da ferramenta do Composio que cria uma visualização configurada para banco ou fonte de dados. |
| `SlugCreateViewQuery` | `"NOTION_CREATE_VIEW_QUERY"` | Slug da ferramenta do Composio que dispara uma consulta em cache sobre uma visualização. |
| `SlugDeleteBlock` | `"NOTION_DELETE_BLOCK"` | Slug da ferramenta do Composio que arquiva e remove um bloco, página ou banco de dados. |
| `SlugDeleteView` | `"NOTION_DELETE_VIEW"` | Slug da ferramenta do Composio que exclui permanentemente uma visualização do Notion. |
| `SlugDeleteViewQuery` | `"NOTION_DELETE_VIEW_QUERY"` | Slug da ferramenta do Composio que remove uma consulta em cache de uma visualização. |
| `SlugDuplicatePage` | `"NOTION_DUPLICATE_PAGE"` | Slug da ferramenta do Composio que duplica uma página existente sob outro destino. |
| `SlugFetchAllBlockContents` | `"NOTION_FETCH_ALL_BLOCK_CONTENTS"` | Slug da ferramenta do Composio que lê todos os blocos filhos de uma página, com opção recursiva. |
| `SlugFetchBlockContents` | `"NOTION_FETCH_BLOCK_CONTENTS"` | Slug da ferramenta do Composio que lista uma página de blocos filhos de um bloco ou página. |
| `SlugFetchBlockMetadata` | `"NOTION_FETCH_BLOCK_METADATA"` | Slug da ferramenta do Composio que consulta os metadados de um bloco específico. |
| `SlugFetchComments` | `"NOTION_FETCH_COMMENTS"` | Slug da ferramenta do Composio que lista comentários associados a uma página ou bloco. |
| `SlugFetchData` | `"NOTION_FETCH_DATA"` | Slug da ferramenta do Composio que consulta páginas ou bancos de dados filtrando pelo tipo de dado. |
| `SlugFetchDatabase` | `"NOTION_FETCH_DATABASE"` | Slug da ferramenta do Composio que lê a estrutura e as propriedades de um banco de dados. |
| `SlugFetchRow` | `"NOTION_FETCH_ROW"` | Slug da ferramenta do Composio que lê uma linha específica de um banco de dados pelo identificador da página. |
| `SlugGetAboutMe` | `"NOTION_GET_ABOUT_ME"` | Slug da ferramenta descontinuada do Composio que retorna os dados do bot ou usuário autenticado. |
| `SlugGetAboutUser` | `"NOTION_GET_ABOUT_USER"` | Slug da ferramenta do Composio que consulta os detalhes de um usuário do workspace pelo identificador. |
| `SlugGetPageMarkdown` | `"NOTION_GET_PAGE_MARKDOWN"` | Slug da ferramenta do Composio que exporta o conteúdo de uma página em Markdown. |
| `SlugGetPageProperty` | `"NOTION_GET_PAGE_PROPERTY_ACTION"` | Slug da ferramenta do Composio que lê o valor completo ou paginado de uma propriedade de página. |
| `SlugGetPlugin` | `"NOTION_GET_PLUGIN"` | Slug da ferramenta do Composio que consulta os detalhes de um plugin instalado pelo identificador. |
| `SlugGetViewQueryResults` | `"NOTION_GET_VIEW_QUERY_RESULTS"` | Slug da ferramenta do Composio que lê os resultados paginados de uma consulta de visualização. |
| `SlugInsertRow` | `"NOTION_INSERT_ROW_DATABASE"` | Slug da ferramenta do Composio que insere uma nova linha em um banco de dados. |
| `SlugInsertRowFromNL` | `"NOTION_INSERT_ROW_FROM_NL"` | Slug da ferramenta do Composio que cria uma linha em banco de dados a partir de texto em linguagem natural. |
| `SlugListDataSourceTemplates` | `"NOTION_LIST_DATA_SOURCE_TEMPLATES"` | Slug da ferramenta do Composio que lista os modelos disponíveis de uma fonte de dados. |
| `SlugListFileUploads` | `"NOTION_LIST_FILE_UPLOADS"` | Slug da ferramenta do Composio que lista os envios de arquivo registrados na conta. |
| `SlugListPlugins` | `"NOTION_LIST_PLUGINS"` | Slug da ferramenta do Composio que lista os plugins disponíveis na integração. |
| `SlugListUsers` | `"NOTION_LIST_USERS"` | Slug da ferramenta do Composio que lista os usuários acessíveis no workspace. |
| `SlugListViews` | `"NOTION_LIST_VIEWS"` | Slug da ferramenta do Composio que lista as visualizações de um banco ou fonte de dados. |
| `SlugMovePage` | `"NOTION_MOVE_PAGE"` | Slug da ferramenta do Composio que move uma página para outra página ou banco pai. |
| `SlugQueryDataSource` | `"NOTION_QUERY_DATA_SOURCE"` | Slug da ferramenta do Composio que consulta registros diretamente em uma fonte de dados. |
| `SlugQueryDatabase` | `"NOTION_QUERY_DATABASE"` | Slug da ferramenta do Composio que consulta linhas de um banco de dados com ordenação e paginação. |
| `SlugQueryDatabaseWithFilter` | `"NOTION_QUERY_DATABASE_WITH_FILTER"` | Slug da ferramenta do Composio que consulta linhas de um banco aplicando filtros compostos. |
| `SlugReplacePageContent` | `"NOTION_REPLACE_PAGE_CONTENT"` | Slug da ferramenta do Composio que substitui os blocos de uma página com opção de backup. |
| `SlugRetrieveComment` | `"NOTION_RETRIEVE_COMMENT"` | Slug da ferramenta do Composio que consulta um comentário específico pelo identificador. |
| `SlugRetrieveDatabaseProperty` | `"NOTION_RETRIEVE_DATABASE_PROPERTY"` | Slug da ferramenta do Composio que consulta a definição de uma propriedade de banco de dados. |
| `SlugRetrieveFileUpload` | `"NOTION_RETRIEVE_FILE_UPLOAD"` | Slug da ferramenta do Composio que consulta o estado atual de um upload de arquivo. |
| `SlugRetrievePage` | `"NOTION_RETRIEVE_PAGE"` | Slug da ferramenta do Composio que busca propriedades e metadados de uma página. |
| `SlugRetrieveView` | `"NOTION_RETRIEVE_VIEW"` | Slug da ferramenta do Composio que consulta a configuração de uma visualização específica. |
| `SlugSearchPages` | `"NOTION_SEARCH_NOTION_PAGE"` | Slug da ferramenta do Composio que pesquisa páginas e bancos de dados acessíveis no workspace. |
| `SlugSendFileUpload` | `"NOTION_SEND_FILE_UPLOAD"` | Slug da ferramenta do Composio que envia o conteúdo binário ou em base64 de um upload de arquivo. |
| `SlugUpdateBlock` | `"NOTION_UPDATE_BLOCK"` | Slug da ferramenta do Composio que altera o conteúdo ou atributos de um bloco existente. |
| `SlugUpdateComment` | `"NOTION_UPDATE_COMMENT"` | Slug da ferramenta do Composio que edita o texto de um comentário criado pela conexão. |
| `SlugUpdateDatabaseSchema` | `"NOTION_UPDATE_SCHEMA_DATABASE"` | Slug da ferramenta do Composio que altera título, descrição ou colunas de um banco de dados. |
| `SlugUpdatePage` | `"NOTION_UPDATE_PAGE"` | Slug da ferramenta do Composio que atualiza propriedades, capa, ícone ou arquivamento de uma página. |
| `SlugUpdatePageMarkdown` | `"NOTION_UPDATE_PAGE_MARKDOWN"` | Slug da ferramenta do Composio que edita ou substitui o conteúdo de uma página usando Markdown. |
| `SlugUpdateRow` | `"NOTION_UPDATE_ROW_DATABASE"` | Slug da ferramenta do Composio que atualiza propriedades ou arquiva uma linha de banco de dados. |
| `SlugUpdateView` | `"NOTION_UPDATE_VIEW"` | Slug da ferramenta do Composio que altera nome, filtros, ordenação ou layout de uma visualização. |
| `SlugUpsertRows` | `"NOTION_UPSERT_ROW_DATABASE"` | Slug da ferramenta do Composio que cria ou atualiza várias linhas em lote no banco ou fonte de dados. |
| `SlugWhoAmI` | `"NOTION_WHO_AM_I"` | Slug da ferramenta do Composio que identifica a conta e o workspace autenticados no Notion. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAppendCursorMissing` | Um lote intermediário de anexação terminou sem devolver o identificador do último bloco criado, impedindo manter a posição correta quando o cursor de inserção é usado. Inspecione o progresso retornado antes de continuar. |
| `ErrItemCreateUncertain` | A criação do item no banco concluiu sem retornar o identificador da linha gerada. Verifique o banco de dados no Notion usando Raw e LogID antes de tentar inserir de novo. |
| `ErrPageCreateUncertain` | A criação da página em Markdown terminou sem devolver o identificador da página. Confira o workspace e o payload bruto antes de reenviar para evitar páginas duplicadas. |
| `ErrProviderAPI` | A falha veio da própria API do Notion, e não da camada do Composio. Faça errors.As para *ProviderError para ler código, status HTTP e mensagem devolvidos pelo provedor. |
| `ErrTextTooLong` | Uma propriedade de título ou texto rico ultrapassou o limite de 2.000 unidades UTF-16 do Notion e não pode ser dividida automaticamente. Encurte o valor da propriedade antes de chamar novamente. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu sem erro, mas o JSON veio vazio, malformado ou sem a lista esperada pelo atalho. Examine Raw e LogID no resultado para diagnosticar a divergência. |

