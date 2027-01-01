# Referência de métodos do Google Docs (Composio) SDK para Go

SDK da Promovaweb para você integrar o Google Docs pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.AppendText`](#clientappendtext): Acrescenta texto ao final do documento ou segmento informado sem remover espaços nem adicionar quebras de linha por conta própria.
  - [`Client.CopyDocument`](#clientcopydocument): Duplica um documento existente do Google Docs criando um novo arquivo independente no Google Drive.
  - [`Client.CreateAndPopulateTable`](#clientcreateandpopulatetable): Insere uma nova tabela no documento e grava o conteúdo de todas as células de uma só vez, alterando o corpo ou segmento escolhido.
  - [`Client.CreateBlankDocument`](#clientcreateblankdocument): Cria um documento em branco usando a ferramenta descontinuada do Composio; prefira CreateDocument em integrações novas.
  - [`Client.CreateDocument`](#clientcreatedocument): Cria um novo documento no Google Docs com o título definido e, opcionalmente, grava um texto inicial no corpo.
  - [`Client.CreateDocumentMarkdown`](#clientcreatedocumentmarkdown): Gera um documento do Google Docs convertendo texto em Markdown (títulos, listas, links e imagens referenciadas) pela ferramenta direta.
  - [`Client.CreateDriveFile`](#clientcreatedrivefile): Cria um arquivo, pasta ou atalho diretamente no Google Drive com metadados, pasta pai e propriedades personalizadas.
  - [`Client.CreateFooter`](#clientcreatefooter): Adiciona um novo rodapé ao documento ou a uma seção específica dele.
  - [`Client.CreateFootnote`](#clientcreatefootnote): Insere uma referência de nota de rodapé no índice indicado ou no final do corpo do documento.
  - [`Client.CreateFromMarkdown`](#clientcreatefrommarkdown): Cria um novo documento no Google Docs a partir de Markdown enviado literalmente e já devolve identificador, título e link prontos para uso.
  - [`Client.CreateHeader`](#clientcreateheader): Cria um cabeçalho no documento ou em uma seção específica, podendo já gravar um texto inicial nele.
  - [`Client.CreateNamedRange`](#clientcreatenamedrange): Registra um intervalo nomeado cobrindo os índices escolhidos no texto para facilitar referências futuras.
  - [`Client.CreateParagraphBullets`](#clientcreateparagraphbullets): Formata os parágrafos dentro do intervalo informado como lista com marcadores ou numeração.
  - [`Client.CreateTab`](#clientcreatetab): Adiciona uma nova aba ao documento do Google Docs com as propriedades informadas.
  - [`Client.DeleteContentRange`](#clientdeletecontentrange): Apaga todo o texto, imagem ou elemento localizado entre os índices informados na versão atual do documento.
  - [`Client.DeleteFooter`](#clientdeletefooter): Remove um rodapé específico da versão atual do documento, junto com o texto contido nele.
  - [`Client.DeleteHeader`](#clientdeleteheader): Remove um cabeçalho específico da versão atual do documento, junto com todo o seu conteúdo.
  - [`Client.DeleteNamedRange`](#clientdeletenamedrange): Apaga a marcação de um intervalo nomeado no documento, mantendo intacto o texto dentro dele.
  - [`Client.DeleteParagraphBullets`](#clientdeleteparagraphbullets): Retira os marcadores ou numeração dos parágrafos do intervalo selecionado, convertendo a lista de volta em texto comum.
  - [`Client.DeleteTab`](#clientdeletetab): Remove uma aba inteira e o conteúdo salvo dentro dela na versão atual do documento.
  - [`Client.DeleteTableColumn`](#clientdeletetablecolumn): Remove uma ou mais colunas de uma tabela no documento, descartando o conteúdo dessas células na versão atual.
  - [`Client.DeleteTableRow`](#clientdeletetablerow): Remove a linha da tabela apontada pela célula de referência, apagando o conteúdo dessa linha na versão atual.
  - [`Client.ExportDocumentPDF`](#clientexportdocumentpdf): Solicita diretamente ao Composio a exportação de um documento do Google Docs em formato PDF.
  - [`Client.ExportPDF`](#clientexportpdf): Exporta um documento do Google Docs em PDF e normaliza a resposta em bytes decodificados, caminho de arquivo ou link assinado, sem baixar links externos.
  - [`Client.ExportPDFTo`](#clientexportpdfto): Exporta um documento em PDF e grava os bytes diretamente no destino informado, validando limite de tamanho, timeout de inatividade e integridade do download.
  - [`Client.FillTemplate`](#clientfilltemplate): Copia opcionalmente um documento modelo e substitui em massa todos os marcadores informados em ordem determinística, validando conflitos antes de criar a cópia.
  - [`Client.GetDocument`](#clientgetdocument): Busca a árvore estrutural completa de um documento do Google Docs, incluindo parágrafos, tabelas, índices e, opcionalmente, todas as abas.
  - [`Client.GetDocumentEndIndex`](#clientgetdocumentendindex): Consulta o índice final de um documento, aba ou segmento para saber exatamente onde inserir novos blocos no encerramento.
  - [`Client.GetDocumentPlaintext`](#clientgetdocumentplaintext): Extrai o texto simples do documento diretamente pela ferramenta do Composio, permitindo personalizar delimitadores de tabela e seções incluídas.
  - [`Client.GetDriveFileMetadata`](#clientgetdrivefilemetadata): Consulta os metadados de um arquivo no Google Drive, como nome, proprietários, datas de modificação e rótulos.
  - [`Client.GetSpreadsheetValues`](#clientgetspreadsheetvalues): Lê os valores de um intervalo de células de uma planilha do Google Sheets vinculada ao fluxo documental.
  - [`Client.InsertImageInTableCell`](#clientinsertimageintablecell): Insere uma imagem a partir de uma URI pública dentro de uma célula específica de uma tabela no documento.
  - [`Client.InsertInlineImage`](#clientinsertinlineimage): Insere uma imagem alinhada ao texto na posição indicada do documento usando uma URI pública.
  - [`Client.InsertPageBreak`](#clientinsertpagebreak): Adiciona uma quebra de página no ponto especificado do documento, iniciando o conteúdo seguinte em nova folha.
  - [`Client.InsertTable`](#clientinserttable): Cria uma tabela vazia com o número de linhas e colunas definido na posição indicada do documento.
  - [`Client.InsertTableColumn`](#clientinserttablecolumn): Adiciona uma ou mais colunas novas em uma tabela existente no documento.
  - [`Client.InsertTableRow`](#clientinserttablerow): Adiciona uma ou mais linhas novas em uma tabela existente no documento.
  - [`Client.InsertText`](#clientinserttext): Insere texto em um índice exato do documento, cabeçalho, rodapé ou ao final do corpo principal.
  - [`Client.InsertTextInTableCell`](#clientinserttextintablecell): Escreve texto dentro de uma célula localizada pelo índice inicial da tabela, linha e coluna.
  - [`Client.ListDrivePermissions`](#clientlistdrivepermissions): Lista todas as permissões de compartilhamento associadas a um arquivo ou drive compartilhado no Google Drive.
  - [`Client.ListSpreadsheetCharts`](#clientlistspreadsheetcharts): Lista os gráficos cadastrados em uma planilha do Google Sheets para posterior referência ou incorporação.
  - [`Client.ReadText`](#clientreadtext): Lê o texto simples de um documento preservando integralmente espaços e quebras de linha, com opção de incluir cabeçalhos, rodapés, tabelas e abas.
  - [`Client.ReplaceAllText`](#clientreplacealltext): Substitui em massa todas as ocorrências de um trecho (ou expressão regular) pelo novo texto em todo o documento ou nas abas indicadas.
  - [`Client.ReplaceImage`](#clientreplaceimage): Troca uma imagem já inserida no documento por outra imagem acessível por URI, preservando a posição original.
  - [`Client.SearchDocuments`](#clientsearchdocuments): Pesquisa documentos do Google Docs no Google Drive com filtros por texto, datas, compartilhamento, estrelas e paginação.
  - [`Client.UnmergeTableCells`](#clientunmergetablecells): Desfaz a mesclagem das células no intervalo especificado de uma tabela, restaurando as divisões individuais.
  - [`Client.UpdateDocument`](#clientupdatedocument): Executa uma sequência de edições estruturadas em lote no documento em uma única chamada ao Google Docs.
  - [`Client.UpdateDocumentBatch`](#clientupdatedocumentbatch): Aplica atualizações em lote com controle opcional de revisão usando a ação descontinuada do Composio; prefira UpdateDocument.
  - [`Client.UpdateDocumentMarkdown`](#clientupdatedocumentmarkdown): Sobrescreve integralmente todo o conteúdo da aba alvo (ou da primeira aba) substituindo o texto anterior pelo Markdown renderizado.
  - [`Client.UpdateDocumentSectionMarkdown`](#clientupdatedocumentsectionmarkdown): Substitui ou insere uma faixa específica do documento com Markdown formatado entre os índices informados, sobrescrevendo o conteúdo naquela faixa.
  - [`Client.UpdateDocumentStyle`](#clientupdatedocumentstyle): Altera propriedades globais de página do documento ou aba, como margens, orientação, tamanho da folha e cor de fundo.
  - [`Client.UpdateTabProperties`](#clientupdatetabproperties): Atualiza metadados de uma aba existente no documento, como título, emoji de ícone, índice ou aba pai.
  - [`Client.UpdateTableRowStyle`](#clientupdatetablerowstyle): Modifica o estilo de linhas específicas de uma tabela, como altura mínima, repetição de cabeçalho e quebra entre páginas.
  - [`Client.UploadDriveFile`](#clientuploaddrivefile): Envia um arquivo de até 5 MiB ao Google Drive por upload multipart, gravando nome, descrição e pasta de destino.
  - [`Client.Version`](#clientversion): Devolve a versão fixada do toolkit Google Docs que está ativa na instância do cliente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Configura o identificador padrão da conta conectada do Google Docs enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Define o identificador padrão de usuário final enviado ao Composio em cada chamada de ferramenta.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do toolkit Google Docs enviada nas execuções pelo Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Cria um cliente do Google Docs reutilizando um cliente base do Composio já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente base do Composio e o cliente do Google Docs lendo automaticamente as variáveis de ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado para executar as 48 ferramentas do Google Docs no Composio e os 6 atalhos de alto nível (criar a partir de Markdown, preencher modelo, anexar texto, ler texto simples, exportar PDF e gravar PDF em fluxo). É seguro para uso concorrente.

### Client.AppendText

Acrescenta texto ao final do documento ou segmento informado sem remover espaços nem adicionar quebras de linha por conta própria.

**Quando usar:** Para registrar novas entradas em um diário de bordo, ata contínua ou histórico operacional ao final do arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendText(ctx context.Context, in AppendTextInput) (AppendTextResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Não | Identificador obrigatório do documento do Google Docs que receberá o texto. |
| `in.Text` | `string` | Não | Texto obrigatório a anexar exatamente como informado, sem remover espaços nem incluir quebra de linha automática. |
| `in.TabID` | `string` | Não | Identificador opcional da aba de destino em documentos com múltiplas abas. |
| `in.SegmentID` | `string` | Não | Identificador opcional de cabeçalho, rodapé ou nota; deixe vazio para escrever no corpo principal. |

**Retorno:** `(AppendTextResult, *composio.Response, error)`. O identificador do documento atualizado, o LogID da execução e o JSON bruto devolvido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DocumentID` | `string` | Identificador do documento atualizado. |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela ferramenta. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O texto pode já ter sido anexado ao documento sem confirmação legível. Leia o final do arquivo antes de reenviar para evitar duplicação.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.AppendText(ctx, docs.AppendTextInput{
	DocumentID: "doc_exemplo_01",
	Text:       "\nRegistro de acompanhamento concluído em 12/01.",
})
if err != nil {
	return err
}
fmt.Println(res.DocumentID, res.LogID)
```

### Client.CopyDocument

Duplica um documento existente do Google Docs criando um novo arquivo independente no Google Drive.

**Quando usar:** Ao gerar uma proposta comercial ou contrato individual a partir de um modelo padrão mantido pela equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CopyDocument(ctx context.Context, in CopyDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Title` | `string` | Não | Título opcional para o novo arquivo copiado no Google Drive. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento de origem a duplicar. |
| `in.IncludeSharedDrives` | `*bool` | Não | Quando verdadeiro, permite localizar e copiar documentos armazenados em drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados da cópia recém-criada em JSON bruto, identificador de log e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A cópia pode ter sido criada no Drive mesmo sem resposta legível. Pesquise os documentos recentes antes de duplicar novamente.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
compartilhados := true
res, _, err := client.CopyDocument(ctx, docs.CopyDocumentParams{
	DocumentID:          "doc_modelo_01",
	Title:               "Proposta Comercial - Cliente Exemplo",
	IncludeSharedDrives: &compartilhados,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateAndPopulateTable

Insere uma nova tabela no documento e grava o conteúdo de todas as células de uma só vez, alterando o corpo ou segmento escolhido.

**Quando usar:** Ao montar quadros de preços, cronogramas ou comparativos técnicos sem precisar preencher célula por célula.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateAndPopulateTable(ctx context.Context, in CreateAndPopulateTableParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Rows` | `int64` | Sim | Quantidade de linhas da tabela criada. |
| `in.Index` | `*int64` | Não | Posição inicial baseada em zero (em unidades UTF-16) onde a tabela será colocada. |
| `in.TabID` | `string` | Não | Identificador opcional da aba que receberá a tabela. |
| `in.Columns` | `int64` | Sim | Quantidade de colunas da tabela criada. |
| `in.CellData` | `[][]any` | Sim | Matriz bidimensional obrigatória (linhas e colunas) com o texto de cada célula. |
| `in.SegmentID` | `string` | Não | Identificador opcional do cabeçalho, rodapé ou nota de destino. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento onde a tabela será inserida. |
| `in.InsertAtEndOfSegment` | `*bool` | Não | Quando verdadeiro, adiciona a tabela ao final do corpo ou do segmento indicado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da criação e preenchimento da tabela em JSON bruto junto aos cabeçalhos HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
noFinal := true
res, _, err := client.CreateAndPopulateTable(ctx, docs.CreateAndPopulateTableParams{
	DocumentID:           "doc_exemplo_01",
	Rows:                 2,
	Columns:              2,
	InsertAtEndOfSegment: &noFinal,
	CellData: [][]any{
		{"Etapa", "Responsável"},
		{"Implantação", "Ana Souza"},
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateBlankDocument

Cria um documento em branco usando a ferramenta descontinuada do Composio; prefira CreateDocument em integrações novas.

**Quando usar:** Somente para manter compatibilidade com fluxos legados que dependem explicitamente da ação antiga de criação vazia.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateBlankDocument(ctx context.Context, in CreateBlankDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Title` | `string` | Sim | Título obrigatório do novo documento em branco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Dados iniciais do documento vazio gerado pela ação antiga e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateBlankDocument(ctx, docs.CreateBlankDocumentParams{
	Title: "Rascunho Temporário",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateDocument

Cria um novo documento no Google Docs com o título definido e, opcionalmente, grava um texto inicial no corpo.

**Quando usar:** Ao abrir uma nova ata de reunião, briefing ou memorando diretamente a partir do seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateDocument(ctx context.Context, in CreateDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Text` | `string` | Não | Conteúdo textual inicial opcional gravado logo na abertura do documento. |
| `in.Title` | `string` | Sim | Título obrigatório do documento, usado também como nome do arquivo no Google Drive. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador e metadados do documento criado em JSON, acompanhados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateDocument(ctx, docs.CreateDocumentParams{
	Title: "Ata da Reunião Semanal",
	Text:  "Pauta inicial: revisão de entregas e próximos passos.",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateDocumentMarkdown

Gera um documento do Google Docs convertendo texto em Markdown (títulos, listas, links e imagens referenciadas) pela ferramenta direta.

**Quando usar:** Quando você quer acesso direto ao payload bruto da ferramenta de criação por Markdown sem a extração de metadados do atalho.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateDocumentMarkdown(ctx context.Context, in CreateDocumentMarkdownParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Title` | `string` | Sim | Título obrigatório do novo documento criado no Drive. |
| `in.ImageAssets` | `[]json.RawMessage` | Não | Lista opcional de descritores JSON de imagens enviadas que podem ser referenciadas pelo Markdown. |
| `in.MarkdownText` | `string` | Não | Conteúdo inicial em Markdown que será convertido em formatação do Google Docs. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorno bruto da conversão de Markdown para Google Docs e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateDocumentMarkdown(ctx, docs.CreateDocumentMarkdownParams{
	Title:        "Guia de Integração",
	MarkdownText: "# Guia\n\n- Configurar credenciais\n- Validar conexão",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateDriveFile

Cria um arquivo, pasta ou atalho diretamente no Google Drive com metadados, pasta pai e propriedades personalizadas.

**Quando usar:** Ao organizar pastas de clientes no Drive antes de mover ou gerar documentos dentro delas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateDriveFile(ctx context.Context, in CreateDriveFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Name` | `string` | Não | Nome do arquivo ou pasta no Google Drive. |
| `in.Fields` | `string` | Não | Seletor de campos parciais do Google Drive para reduzir o tamanho da resposta. |
| `in.Starred` | `*bool` | Não | Marca o novo item com estrela no Drive quando verdadeiro. |
| `in.MIMEType` | `string` | Não | Tipo MIME do item criado, como "application/vnd.google-apps.folder" para pastas. |
| `in.Properties` | `json.RawMessage` | Não | Objeto JSON com propriedades personalizadas públicas legíveis por outros aplicativos. |
| `in.Description` | `string` | Não | Descrição curta armazenada nos metadados do arquivo. |
| `in.AppProperties` | `json.RawMessage` | Não | Objeto JSON com propriedades personalizadas privadas visíveis apenas à aplicação. |
| `in.ParentFolderID` | `string` | Não | Identificador da pasta pai onde o item será criado. |
| `in.ShortcutTargetID` | `string` | Não | Identificador do item de destino quando o arquivo criado for um atalho. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita a criação tanto em Meu Drive quanto em drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Propriedades do item criado no Drive (como ID e tipo MIME) em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
todosDrives := true
res, _, err := client.CreateDriveFile(ctx, docs.CreateDriveFileParams{
	Name:              "Contratos 2027",
	MIMEType:          "application/vnd.google-apps.folder",
	Description:       "Pasta de contratos gerados automaticamente.",
	SupportsAllDrives: &todosDrives,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateFooter

Adiciona um novo rodapé ao documento ou a uma seção específica dele.

**Quando usar:** Ao padronizar documentos corporativos com rodapé para numeração, aviso legal ou dados da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFooter(ctx context.Context, in CreateFooterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Type` | `string` | Sim | Tipo obrigatório do rodapé no Google Docs, como "DEFAULT". |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que receberá o rodapé. |
| `in.SectionBreakLocation` | `json.RawMessage` | Não | Objeto JSON indicando a quebra de seção imediatamente anterior à seção que usará este rodapé. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do rodapé adicionado em JSON bruto, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateFooter(ctx, docs.CreateFooterParams{
	DocumentID: "doc_exemplo_01",
	Type:       "DEFAULT",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateFootnote

Insere uma referência de nota de rodapé no índice indicado ou no final do corpo do documento.

**Quando usar:** Ao acrescentar citações, fontes técnicas ou observações jurídicas ligadas a um trecho do texto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFootnote(ctx context.Context, in CreateFootnoteParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Location` | `json.RawMessage` | Não | Objeto JSON com o índice exato onde a referência da nota será inserida. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento onde a nota será adicionada. |
| `in.EndOfSegmentLocation` | `json.RawMessage` | Não | Objeto JSON que posiciona a nota no final do corpo do documento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador da nota de rodapé inserida em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateFootnote(ctx, docs.CreateFootnoteParams{
	DocumentID:           "doc_exemplo_01",
	EndOfSegmentLocation: json.RawMessage(`{}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateFromMarkdown

Cria um novo documento no Google Docs a partir de Markdown enviado literalmente e já devolve identificador, título e link prontos para uso.

**Quando usar:** No fluxo principal de transformar relatórios, especificações ou artigos em Markdown em documentos editáveis do Google Docs.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFromMarkdown(ctx context.Context, in CreateFromMarkdownInput) (CreateFromMarkdownResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Title` | `string` | Não | Título obrigatório do novo documento no Google Docs. |
| `in.Markdown` | `string` | Não | Conteúdo obrigatório em Markdown enviado literalmente, sem aparar espaços. |
| `in.ImageAssets` | `[]json.RawMessage` | Não | Lista opcional de descritores JSON de imagens referenciadas no conteúdo Markdown. |

**Retorno:** `(CreateFromMarkdownResult, *composio.Response, error)`. Um resultado tipado contendo DocumentID, título, URL de edição, LogID e o payload JSON original.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DocumentID` | `string` | Identificador único do documento criado no Google Docs. |
| `Title` | `string` | Título retornado pelo serviço ou o título solicitado quando omitido na resposta. |
| `URL` | `string` | Endereço web de edição do documento no Google Docs. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrCreateResultUncertain`: A chamada terminou sem erro, mas sem identificador do documento. Confira o Google Drive antes de tentar criar novamente.
- `ErrUnrecognizedResponse`: O retorno não veio como objeto JSON reconhecível. Analise o campo Raw no resultado.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateFromMarkdown(ctx, docs.CreateFromMarkdownInput{
	Title:    "Relatório Mensal",
	Markdown: "# Resumo\n\nEntregas concluídas dentro do prazo previsto.",
})
if err != nil {
	return err
}
fmt.Println(res.DocumentID, res.URL)
```

### Client.CreateHeader

Cria um cabeçalho no documento ou em uma seção específica, podendo já gravar um texto inicial nele.

**Quando usar:** Para incluir identificação do cliente, título do relatório ou classificação interna no topo das páginas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateHeader(ctx context.Context, in CreateHeaderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Text` | `string` | Não | Texto opcional inserido no cabeçalho logo após sua criação. |
| `in.Type` | `string` | Não | Tipo do cabeçalho no Google Docs, como "DEFAULT". |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que receberá o cabeçalho. |
| `in.SectionBreakLocation` | `json.RawMessage` | Não | Objeto JSON da quebra de seção que inicia a seção vinculada ao cabeçalho. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do cabeçalho criado em JSON, LogID da execução e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateHeader(ctx, docs.CreateHeaderParams{
	DocumentID: "doc_exemplo_01",
	Type:       "DEFAULT",
	Text:       "Documento Interno - Exemplo",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateNamedRange

Registra um intervalo nomeado cobrindo os índices escolhidos no texto para facilitar referências futuras.

**Quando usar:** Ao marcar blocos específicos de um contrato ou relatório que o sistema precisará localizar e atualizar depois.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateNamedRange(ctx context.Context, in CreateNamedRangeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Name` | `string` | Sim | Nome obrigatório atribuído ao intervalo demarcado. |
| `in.TabID` | `string` | Não | Identificador opcional da aba que contém o trecho; quando omitido, vale a primeira aba. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento onde o intervalo será registrado. |
| `in.RangeEndIndex` | `int64` | Sim | Índice final exclusivo baseado em zero onde o intervalo termina. |
| `in.RangeSegmentID` | `string` | Não | Identificador opcional do cabeçalho, rodapé ou nota; deixe vazio para o corpo do texto. |
| `in.RangeStartIndex` | `int64` | Sim | Índice inicial baseado em zero onde o intervalo começa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Identificador do intervalo nomeado registrado no documento em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateNamedRange(ctx, docs.CreateNamedRangeParams{
	DocumentID:      "doc_exemplo_01",
	Name:            "clausula_pagamento",
	RangeStartIndex: 1,
	RangeEndIndex:   45,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateParagraphBullets

Formata os parágrafos dentro do intervalo informado como lista com marcadores ou numeração.

**Quando usar:** Depois de inserir itens de pauta ou requisitos em texto corrido e precisar transformá-los em lista estruturada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateParagraphBullets(ctx context.Context, in CreateParagraphBulletsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabID` | `string` | Não | Identificador opcional da aba aplicada ao intervalo de marcadores. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a formatar. |
| `in.CreateParagraphBullets` | `json.RawMessage` | Sim | Objeto JSON obrigatório com o intervalo e o estilo de marcador desejado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da aplicação dos marcadores de parágrafo, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateParagraphBullets(ctx, docs.CreateParagraphBulletsParams{
	DocumentID: "doc_exemplo_01",
	CreateParagraphBullets: json.RawMessage(`{"range":{"startIndex":1,"endIndex":60},"bulletPreset":"BULLET_DISC_CIRCLE_SQUARE"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateTab

Adiciona uma nova aba ao documento do Google Docs com as propriedades informadas.

**Quando usar:** Para separar anexos, sprints ou departamentos em abas independentes dentro de um único documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateTab(ctx context.Context, in CreateTabParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento onde a aba será criada. |
| `in.TabProperties` | `json.RawMessage` | Não | Objeto JSON opcional com título, posição, aba pai ou ícone da nova aba. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Propriedades e identificador da aba criada em JSON bruto e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.CreateTab(ctx, docs.CreateTabParams{
	DocumentID:    "doc_exemplo_01",
	TabProperties: json.RawMessage(`{"title":"Anexo Técnico"}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeleteContentRange

Apaga todo o texto, imagem ou elemento localizado entre os índices informados na versão atual do documento.

**Quando usar:** Ao limpar um parágrafo obsoleto, remover um bloco de rascunho ou recortar uma seção inteira antes de reescrever.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteContentRange(ctx context.Context, in DeleteContentRangeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Range` | `json.RawMessage` | Sim | Objeto JSON obrigatório definindo início, fim e segmento do trecho a excluir. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento onde ocorrerá a remoção. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção do intervalo de conteúdo, identificador de log e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O trecho pode já ter sido removido sem confirmação legível. Leia o documento antes de repetir para não apagar índices deslocados.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteContentRange(ctx, docs.DeleteContentRangeParams{
	DocumentID: "doc_exemplo_01",
	Range:      json.RawMessage(`{"startIndex":10,"endIndex":40}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteFooter

Remove um rodapé específico da versão atual do documento, junto com o texto contido nele.

**Quando usar:** Ao retirar rodapés antigos de um modelo antes de aplicar uma nova identidade visual.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteFooter(ctx context.Context, in DeleteFooterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabID` | `string` | Não | Identificador opcional da aba onde o rodapé está localizado. |
| `in.FooterID` | `string` | Sim | Identificador obrigatório do rodapé que será removido. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém o rodapé. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de exclusão do rodapé com LogID da execução e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteFooter(ctx, docs.DeleteFooterParams{
	DocumentID: "doc_exemplo_01",
	FooterID:   "kix.rodape01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteHeader

Remove um cabeçalho específico da versão atual do documento, junto com todo o seu conteúdo.

**Quando usar:** Para limpar cabeçalhos herdados de uma cópia antes de gerar a versão final para outro cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteHeader(ctx context.Context, in DeleteHeaderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabID` | `string` | Não | Identificador opcional da aba onde o cabeçalho está localizado. |
| `in.HeaderID` | `string` | Sim | Identificador obrigatório do cabeçalho que será removido. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém o cabeçalho. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de remoção do cabeçalho com LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteHeader(ctx, docs.DeleteHeaderParams{
	DocumentID: "doc_exemplo_01",
	HeaderID:   "kix.cabecalho01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteNamedRange

Apaga a marcação de um intervalo nomeado no documento, mantendo intacto o texto dentro dele.

**Quando usar:** Depois de concluir a automação sobre um bloco demarcado e querer limpar metadados que não serão mais usados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteNamedRange(ctx context.Context, in DeleteNamedRangeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém o intervalo. |
| `in.DeleteNamedRange` | `json.RawMessage` | Sim | Objeto JSON obrigatório identificando o intervalo nomeado pelo nome ou pelo identificador. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da retirada da marcação do intervalo nomeado e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteNamedRange(ctx, docs.DeleteNamedRangeParams{
	DocumentID:       "doc_exemplo_01",
	DeleteNamedRange: json.RawMessage(`{"name":"clausula_pagamento"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteParagraphBullets

Retira os marcadores ou numeração dos parágrafos do intervalo selecionado, convertendo a lista de volta em texto comum.

**Quando usar:** Ao corrigir formatação importada ou transformar tópicos em parágrafos corridos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteParagraphBullets(ctx context.Context, in DeleteParagraphBulletsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Range` | `json.RawMessage` | Sim | Objeto JSON obrigatório delimitando os parágrafos dos quais os marcadores sairão. |
| `in.TabID` | `string` | Não | Identificador opcional da aba onde está o intervalo. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a atualizar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção dos marcadores de lista e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteParagraphBullets(ctx, docs.DeleteParagraphBulletsParams{
	DocumentID: "doc_exemplo_01",
	Range:      json.RawMessage(`{"startIndex":1,"endIndex":60}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteTab

Remove uma aba inteira e o conteúdo salvo dentro dela na versão atual do documento.

**Quando usar:** Ao descartar uma aba de rascunho ou consolidar informações de abas antigas em uma única seção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteTab(ctx context.Context, in DeleteTabParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabID` | `string` | Sim | Identificador obrigatório da aba a remover. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a aba. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação de exclusão definitiva da aba, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A aba pode já ter sido removida do documento. Consulte o documento antes de repetir a exclusão.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteTab(ctx, docs.DeleteTabParams{
	DocumentID: "doc_exemplo_01",
	TabID:      "t.01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteTableColumn

Remove uma ou mais colunas de uma tabela no documento, descartando o conteúdo dessas células na versão atual.

**Quando usar:** Ao simplificar um quadro financeiro ou remover colunas internas antes de enviar o documento ao cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteTableColumn(ctx context.Context, in DeleteTableColumnParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Requests` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON descrevendo cada coluna a remover. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da remoção das colunas da tabela em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
req := json.RawMessage(`{"deleteTableColumn":{"tableCellLocation":{"tableStartLocation":{"index":5},"rowIndex":0,"columnIndex":2}}}`)
res, _, err := client.DeleteTableColumn(ctx, docs.DeleteTableColumnParams{
	DocumentID: "doc_exemplo_01",
	Requests:   []json.RawMessage{req},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteTableRow

Remove a linha da tabela apontada pela célula de referência, apagando o conteúdo dessa linha na versão atual.

**Quando usar:** Ao retirar um item cancelado de uma tabela de orçamento ou cronograma.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteTableRow(ctx context.Context, in DeleteTableRowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |
| `in.TableCellLocation` | `json.RawMessage` | Sim | Objeto JSON obrigatório apontando uma célula da linha que será excluída. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da exclusão da linha da tabela, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.DeleteTableRow(ctx, docs.DeleteTableRowParams{
	DocumentID:        "doc_exemplo_01",
	TableCellLocation: json.RawMessage(`{"tableStartLocation":{"index":5},"rowIndex":1,"columnIndex":0}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ExportDocumentPDF

Solicita diretamente ao Composio a exportação de um documento do Google Docs em formato PDF.

**Quando usar:** Quando você deseja inspecionar o payload bruto da ferramenta de exportação sem decodificação automática.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExportDocumentPDF(ctx context.Context, in ExportDocumentPDFParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.FileID` | `string` | Sim | Identificador obrigatório do documento do Google Docs a exportar. |
| `in.Filename` | `string` | Não | Nome de arquivo sugerido para o PDF gerado, como "proposta.pdf". |

**Retorno:** `(ToolResult, *composio.Response, error)`. Payload da exportação contendo bytes em base64, caminho ou link assinado e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.ExportDocumentPDF(ctx, docs.ExportDocumentPDFParams{
	FileID:   "doc_exemplo_01",
	Filename: "proposta.pdf",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ExportPDF

Exporta um documento do Google Docs em PDF e normaliza a resposta em bytes decodificados, caminho de arquivo ou link assinado, sem baixar links externos.

**Quando usar:** Quando você precisa obter os metadados da exportação ou os bytes embutidos e decidir depois como baixar o arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExportPDF(ctx context.Context, in ExportPDFInput) (ExportPDFResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Não | Identificador obrigatório do documento do Google Docs a exportar. |
| `in.Filename` | `string` | Não | Nome sugerido para o PDF exportado, como "contrato-cliente.pdf". |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade de rede durante o download do link assinado; usa 30 segundos quando omitido. |
| `in.MaxBytes` | `int64` | Não | Tamanho máximo permitido em bytes ao gravar o PDF em fluxo; usa 10 MiB quando omitido. |

**Retorno:** `(ExportPDFResult, *composio.Response, error)`. Um resultado tipado com Data, FilePath, DownloadURL, FileName, Size, LogID e Raw.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DocumentID` | `string` | Identificador do documento exportado. |
| `FileName` | `string` | Nome do arquivo PDF reportado pelo serviço ou solicitado na chamada. |
| `MIMEType` | `string` | Tipo de mídia informado para o arquivo exportado, normalmente "application/pdf". |
| `Data` | `[]byte` | Conteúdo binário do PDF quando a ferramenta devolve o arquivo embutido em base64. |
| `FilePath` | `string` | Caminho local ou temporário devolvido pelo Composio quando o PDF vem como referência em disco. |
| `DownloadURL` | `string` | Link assinado temporário para download do PDF; omitido da representação em texto por segurança. |
| `Size` | `int64` | Tamanho do PDF em bytes quando reportado ou calculado a partir do conteúdo decodificado. |
| `BytesWritten` | `int64` | Quantidade de bytes gravados no destino durante a exportação em fluxo. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original retornado pela ferramenta. |

**Erros para tratar:**

- `ErrExportContentMissing`: A ferramenta não retornou conteúdo em base64 nem referência para baixar o PDF. Inspecione Raw no resultado.
- `ErrUnrecognizedResponse`: O retorno não estava em formato JSON reconhecível.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.ExportPDF(ctx, docs.ExportPDFInput{
	DocumentID: "doc_exemplo_01",
	Filename:   "relatorio.pdf",
})
if err != nil {
	return err
}
fmt.Println(res.FileName, res.Size)
```

### Client.ExportPDFTo

Exporta um documento em PDF e grava os bytes diretamente no destino informado, validando limite de tamanho, timeout de inatividade e integridade do download.

**Quando usar:** Para salvar o PDF em disco, enviar para armazenamento em nuvem ou encaminhar direto na resposta HTTP sem carregar tudo manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExportPDFTo(ctx context.Context, in ExportPDFInput, w io.Writer) (ExportPDFResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Não | Identificador obrigatório do documento do Google Docs a exportar. |
| `in.Filename` | `string` | Não | Nome sugerido para o PDF exportado, como "contrato-cliente.pdf". |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade de rede durante o download do link assinado; usa 30 segundos quando omitido. |
| `in.MaxBytes` | `int64` | Não | Tamanho máximo permitido em bytes ao gravar o PDF em fluxo; usa 10 MiB quando omitido. |
| `w` | `io.Writer` | Sim | Destino de escrita (io.Writer) que receberá os bytes do PDF exportado; não pode ser nulo. |

**Retorno:** `(ExportPDFResult, *composio.Response, error)`. Os metadados do PDF exportado com BytesWritten preenchido, junto à resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DocumentID` | `string` | Identificador do documento exportado. |
| `FileName` | `string` | Nome do arquivo PDF reportado pelo serviço ou solicitado na chamada. |
| `MIMEType` | `string` | Tipo de mídia informado para o arquivo exportado, normalmente "application/pdf". |
| `Data` | `[]byte` | Conteúdo binário do PDF quando a ferramenta devolve o arquivo embutido em base64. |
| `FilePath` | `string` | Caminho local ou temporário devolvido pelo Composio quando o PDF vem como referência em disco. |
| `DownloadURL` | `string` | Link assinado temporário para download do PDF; omitido da representação em texto por segurança. |
| `Size` | `int64` | Tamanho do PDF em bytes quando reportado ou calculado a partir do conteúdo decodificado. |
| `BytesWritten` | `int64` | Quantidade de bytes gravados no destino durante a exportação em fluxo. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original retornado pela ferramenta. |

**Erros para tratar:**

- `ErrPDFTooLarge`: O PDF excedeu o limite máximo configurado (padrão 10 MiB). Ajuste MaxBytes se necessário.
- `ErrIncompleteDownload`: A conexão encerrou antes de entregar todos os bytes esperados do PDF. Tente novamente.
- `ErrExportContentMissing`: A resposta da ferramenta não trouxe bytes nem link assinado para download.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
var buf bytes.Buffer
res, _, err := client.ExportPDFTo(ctx, docs.ExportPDFInput{
	DocumentID: "doc_exemplo_01",
	Filename:   "contrato.pdf",
}, &buf)
if err != nil {
	return err
}
fmt.Println(res.BytesWritten, buf.Len())
```

### Client.FillTemplate

Copia opcionalmente um documento modelo e substitui em massa todos os marcadores informados em ordem determinística, validando conflitos antes de criar a cópia.

**Quando usar:** Para gerar contratos, propostas ou certificados personalizados trocando variáveis como nome do cliente, data e valor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FillTemplate(ctx context.Context, in FillTemplateInput) (FillTemplateResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TemplateID` | `string` | Não | Identificador do documento modelo a copiar antes de trocar os marcadores; não combine com DocumentID. |
| `in.DocumentID` | `string` | Não | Identificador de um documento existente para alterar diretamente; não combine com TemplateID. |
| `in.Title` | `string` | Não | Título opcional aplicado à cópia criada a partir do modelo. |
| `in.IncludeSharedDrives` | `*bool` | Não | Permite copiar modelos armazenados em drives compartilhados quando verdadeiro. |
| `in.Values` | `map[string]string` | Não | Mapa obrigatório ligando cada marcador ao texto substituto, enviado sem aparar espaços. |
| `in.MatchCase` | `*bool` | Não | Exige correspondência exata de maiúsculas e minúsculas ao buscar marcadores. |
| `in.RawKeys` | `bool` | Não | Desativa o envolvimento automático das chaves com chaves duplas, usando os textos exatos informados. |
| `in.TabIDs` | `[]string` | Não | Lista opcional de identificadores de abas onde as substituições serão aplicadas. |

**Retorno:** `(FillTemplateResult, *composio.Response, error)`. Um relatório tipado com o identificador e URL do documento, mapa de substituições, marcadores não encontrados, não verificados e pendentes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DocumentID` | `string` | Identificador do documento copiado ou atualizado. |
| `Title` | `string` | Título do documento resultante quando informado na resposta. |
| `URL` | `string` | Endereço web do documento preenchido no Google Docs. |
| `Replaced` | `map[string]int` | Mapa com a quantidade de ocorrências substituídas para cada marcador confirmado. |
| `Unmatched` | `[]string` | Lista ordenada de marcadores verificados que tiveram zero ocorrências no documento. |
| `Unverified` | `[]string` | Lista ordenada de marcadores concluídos cuja resposta não informou a contagem de trocas. |
| `Remaining` | `[]string` | Marcadores que não chegaram a ser processados quando houve erro no meio do fluxo, permitindo retomar sem duplicar a cópia. |
| `LogID` | `string` | Identificador do log da última chamada executada no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original da última chamada executada. |

**Erros para tratar:**

- `ErrConflictingPlaceholderValue`: Um valor contém outro marcador da mesma chamada. Ajuste os valores antes de tentar de novo; nenhuma cópia foi criada.
- `ErrCopyResultUncertain`: A cópia do modelo concluiu sem retornar DocumentID. Confira o Google Drive antes de repetir.
- `ErrPlaceholdersUnmatched`: Alguns marcadores não foram encontrados no documento. Confira Unmatched no resultado.
- `ErrReplacementsUnverified`: Algumas substituições não devolveram contagem de ocorrências. Confira Unverified e revise o documento.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.FillTemplate(ctx, docs.FillTemplateInput{
	TemplateID: "doc_modelo_01",
	Title:      "Contrato - Ana Souza",
	Values: map[string]string{
		"cliente": "Ana Souza",
		"email":   "ana@example.com",
	},
})
if err != nil {
	return err
}
fmt.Println(res.DocumentID, res.URL, res.Replaced)
```

### Client.GetDocument

Busca a árvore estrutural completa de um documento do Google Docs, incluindo parágrafos, tabelas, índices e, opcionalmente, todas as abas.

**Quando usar:** Antes de edições por índice quando você precisa descobrir onde começa uma tabela, seção ou cabeçalho.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador obrigatório do documento nativo do Google Docs. |
| `in.IncludeTabsContent` | `*bool` | Não | Quando verdadeiro, inclui na resposta o conteúdo estruturado de todas as abas do documento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Estrutura completa do documento (elementos, estilos e abas) em JSON bruto e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
comAbas := true
res, _, err := client.GetDocument(ctx, docs.GetDocumentParams{
	ID:                 "doc_exemplo_01",
	IncludeTabsContent: &comAbas,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetDocumentEndIndex

Consulta o índice final de um documento, aba ou segmento para saber exatamente onde inserir novos blocos no encerramento.

**Quando usar:** Antes de chamar ações posicionais que exigem um índice numérico válido para escrever ao final do conteúdo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDocumentEndIndex(ctx context.Context, in GetDocumentEndIndexParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabID` | `string` | Não | Identificador opcional da aba cujo índice final será calculado. |
| `in.SegmentID` | `string` | Não | Identificador opcional do cabeçalho, rodapé ou nota consultada. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Índice numérico final do documento ou segmento em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetDocumentEndIndex(ctx, docs.GetDocumentEndIndexParams{
	DocumentID: "doc_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetDocumentPlaintext

Extrai o texto simples do documento diretamente pela ferramenta do Composio, permitindo personalizar delimitadores de tabela e seções incluídas.

**Quando usar:** Quando você precisa controlar delimitadores de linhas e colunas de tabelas ou ler o envelope JSON bruto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDocumentPlaintext(ctx context.Context, in GetDocumentPlaintextParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabIDs` | `[]string` | Não | Lista opcional de abas específicas a incluir quando a leitura multiaba está ativa. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a ler. |
| `in.IncludeTables` | `*bool` | Não | Inclui o texto das células de tabelas na saída quando verdadeiro. |
| `in.IncludeFooters` | `*bool` | Não | Inclui o texto dos rodapés na saída quando verdadeiro. |
| `in.IncludeHeaders` | `*bool` | Não | Inclui o texto dos cabeçalhos na saída quando verdadeiro. |
| `in.IncludeFootnotes` | `*bool` | Não | Inclui o conteúdo das notas de rodapé na saída quando verdadeiro. |
| `in.TableRowDelimiter` | `string` | Não | Separador usado entre linhas de tabela; usa quebra de linha por padrão. |
| `in.IncludeTabsContent` | `*bool` | Não | Quando verdadeiro, extrai o texto de todas as abas do documento. |
| `in.TableCellDelimiter` | `string` | Não | Separador usado entre células da mesma linha de tabela; usa tabulação por padrão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Conteúdo em texto simples extraído conforme os delimitadores escolhidos e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
comTabelas := true
res, _, err := client.GetDocumentPlaintext(ctx, docs.GetDocumentPlaintextParams{
	DocumentID:         "doc_exemplo_01",
	IncludeTables:      &comTabelas,
	TableCellDelimiter: " | ",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetDriveFileMetadata

Consulta os metadados de um arquivo no Google Drive, como nome, proprietários, datas de modificação e rótulos.

**Quando usar:** Para auditar quem alterou um documento por último, conferir a pasta pai ou checar se o arquivo está ativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDriveFileMetadata(ctx context.Context, in GetDriveFileMetadataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Fields` | `string` | Não | Seletor de campos parciais do Google Drive para escolher quais propriedades retornar. |
| `in.FileID` | `string` | Sim | Identificador obrigatório do arquivo no Google Drive. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas de identificadores de rótulos corporativos a incluir. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita a consulta para arquivos em Meu Drive e drives compartilhados. |
| `in.IncludePermissionsForView` | `string` | Não | Solicita permissões adicionais vinculadas à visualização publicada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados solicitados do arquivo no Google Drive em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
todosDrives := true
res, _, err := client.GetDriveFileMetadata(ctx, docs.GetDriveFileMetadataParams{
	FileID:            "doc_exemplo_01",
	Fields:            "id,name,modifiedTime,webViewLink",
	SupportsAllDrives: &todosDrives,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetSpreadsheetValues

Lê os valores de um intervalo de células de uma planilha do Google Sheets vinculada ao fluxo documental.

**Quando usar:** Para buscar números, metas ou tabelas em uma planilha antes de preencher um relatório no Google Docs.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSpreadsheetValues(ctx context.Context, in GetSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Range` | `string` | Sim | Intervalo obrigatório em notação A1 ou R1C1, como "Resumo!A1:D20". |
| `in.SpreadsheetID` | `string` | Sim | Identificador obrigatório da planilha extraído da URL do Google Sheets. |
| `in.MajorDimension` | `string` | Não | Define se a lista externa representa linhas ("ROWS") ou colunas ("COLUMNS"). |
| `in.ValueRenderOption` | `string` | Não | Controla se os valores chegam formatados, brutos ou como fórmulas. |
| `in.DateTimeRenderOption` | `string` | Não | Define como datas, horas e durações vêm formatadas quando os valores não são formatados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Matriz de valores lidos da planilha em JSON bruto e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.GetSpreadsheetValues(ctx, docs.GetSpreadsheetValuesParams{
	SpreadsheetID:  "sheet_exemplo_01",
	Range:          "Resumo!A1:C10",
	MajorDimension: "ROWS",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InsertImageInTableCell

Insere uma imagem a partir de uma URI pública dentro de uma célula específica de uma tabela no documento.

**Quando usar:** Ao montar catálogos de produtos, relatórios fotográficos ou quadros visuais organizados em tabela.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertImageInTableCell(ctx context.Context, in InsertImageInTableCellParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.URI` | `string` | Sim | Endereço público acessível da imagem que será inserida. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |
| `in.ObjectSize` | `json.RawMessage` | Não | Objeto JSON opcional definindo largura e altura da imagem inserida. |
| `in.CellContentIndex` | `*int64` | Não | Deslocamento baseado em zero dentro do conteúdo da célula onde a imagem entrará. |
| `in.TableCellLocation` | `json.RawMessage` | Sim | Objeto JSON obrigatório identificando a tabela, a linha e a coluna da célula de destino. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da inserção da imagem na célula informada, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.InsertImageInTableCell(ctx, docs.InsertImageInTableCellParams{
	DocumentID:        "doc_exemplo_01",
	URI:               "https://cdn.example.com/imagens/logo.png",
	TableCellLocation: json.RawMessage(`{"tableStartLocation":{"index":5},"rowIndex":0,"columnIndex":0}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertInlineImage

Insere uma imagem alinhada ao texto na posição indicada do documento usando uma URI pública.

**Quando usar:** Para incluir gráficos, assinaturas digitalizadas ou capturas de tela diretamente no corpo de um relatório.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertInlineImage(ctx context.Context, in InsertInlineImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.URI` | `string` | Sim | Endereço público acessível da imagem a incorporar. |
| `in.Location` | `json.RawMessage` | Sim | Objeto JSON obrigatório com o índice e o segmento onde a imagem será inserida. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que receberá a imagem. |
| `in.ObjectSize` | `json.RawMessage` | Não | Objeto JSON opcional especificando as dimensões desejadas para a imagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da inclusão da imagem inline no corpo do texto e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.InsertInlineImage(ctx, docs.InsertInlineImageParams{
	DocumentID: "doc_exemplo_01",
	URI:        "https://cdn.example.com/imagens/grafico.png",
	Location:   json.RawMessage(`{"index":1}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertPageBreak

Adiciona uma quebra de página no ponto especificado do documento, iniciando o conteúdo seguinte em nova folha.

**Quando usar:** Ao separar capa, sumário executivo e anexos técnicos para melhorar a leitura na exportação em PDF.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertPageBreak(ctx context.Context, in InsertPageBreakParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a atualizar. |
| `in.InsertPageBreak` | `string` | Sim | Definição obrigatória em texto JSON da posição onde a quebra de página entrará. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da quebra de página gravada no documento, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.InsertPageBreak(ctx, docs.InsertPageBreakParams{
	DocumentID:      "doc_exemplo_01",
	InsertPageBreak: `{"location":{"index":120}}`,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertTable

Cria uma tabela vazia com o número de linhas e colunas definido na posição indicada do documento.

**Quando usar:** Quando você quer reservar a estrutura de uma tabela primeiro e preencher ou estilizar cada célula em etapas seguintes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertTable(ctx context.Context, in InsertTableParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Rows` | `int64` | Sim | Número de linhas da tabela a criar. |
| `in.Index` | `*int64` | Não | Índice baseado em zero em unidades UTF-16 onde a tabela será inserida. |
| `in.TabID` | `string` | Não | Identificador opcional da aba onde a tabela será adicionada. |
| `in.Columns` | `int64` | Sim | Número de colunas da tabela a criar. |
| `in.SegmentID` | `string` | Não | Identificador opcional do cabeçalho, rodapé ou nota de destino. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento de destino. |
| `in.InsertAtEndOfSegment` | `*bool` | Não | Insere a tabela no fim do corpo ou do segmento indicado quando verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da criação da tabela vazia na posição escolhida e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
noFinal := true
res, _, err := client.InsertTable(ctx, docs.InsertTableParams{
	DocumentID:           "doc_exemplo_01",
	Rows:                 3,
	Columns:              4,
	InsertAtEndOfSegment: &noFinal,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertTableColumn

Adiciona uma ou mais colunas novas em uma tabela existente no documento.

**Quando usar:** Ao expandir uma tabela de acompanhamento para incluir novos meses, métricas ou colunas de status.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertTableColumn(ctx context.Context, in InsertTableColumnParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Requests` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON especificando cada inserção de coluna. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da adição das novas colunas na tabela e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
req := json.RawMessage(`{"insertTableColumn":{"tableCellLocation":{"tableStartLocation":{"index":5},"rowIndex":0,"columnIndex":1},"insertRight":true}}`)
res, _, err := client.InsertTableColumn(ctx, docs.InsertTableColumnParams{
	DocumentID: "doc_exemplo_01",
	Requests:   []json.RawMessage{req},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertTableRow

Adiciona uma ou mais linhas novas em uma tabela existente no documento.

**Quando usar:** Ao registrar um novo lançamento, tarefa ou participante em uma tabela já montada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertTableRow(ctx context.Context, in InsertTableRowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Requests` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON descrevendo cada inserção de linha. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da adição das novas linhas na tabela e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
req := json.RawMessage(`{"insertTableRow":{"tableCellLocation":{"tableStartLocation":{"index":5},"rowIndex":1,"columnIndex":0},"insertBelow":true}}`)
res, _, err := client.InsertTableRow(ctx, docs.InsertTableRowParams{
	DocumentID: "doc_exemplo_01",
	Requests:   []json.RawMessage{req},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertText

Insere texto em um índice exato do documento, cabeçalho, rodapé ou ao final do corpo principal.

**Quando usar:** Quando você precisa gravar um trecho em uma posição numérica específica ou preencher texto dentro de um cabeçalho ou rodapé.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertText(ctx context.Context, in InsertTextParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabID` | `string` | Não | Identificador opcional da aba que receberá o texto. |
| `in.SegmentID` | `string` | Não | Identificador opcional do cabeçalho, rodapé ou nota onde o texto entrará. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento de destino. |
| `in.AppendToEnd` | `*bool` | Não | Quando verdadeiro, adiciona o texto ao final do corpo do documento sem precisar de índice. |
| `in.TextToInsert` | `string` | Sim | Conteúdo textual obrigatório a inserir no documento. |
| `in.InsertionIndex` | `*int64` | Não | Índice baseado em zero em unidades UTF-16 onde o texto será inserido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da gravação do texto na posição indicada, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
indice := int64(1)
res, _, err := client.InsertText(ctx, docs.InsertTextParams{
	DocumentID:     "doc_exemplo_01",
	TextToInsert:   "Resumo Executivo\n",
	InsertionIndex: &indice,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertTextInTableCell

Escreve texto dentro de uma célula localizada pelo índice inicial da tabela, linha e coluna.

**Quando usar:** Para atualizar um valor pontual ou preencher células individuais depois de criar uma tabela vazia.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertTextInTableCell(ctx context.Context, in InsertTextInTableCellParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Text` | `string` | Sim | Texto obrigatório a gravar dentro da célula. |
| `in.TabID` | `string` | Não | Identificador opcional da aba onde a tabela está localizada. |
| `in.RowIndex` | `int64` | Sim | Índice baseado em zero da linha da célula alvo. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |
| `in.ColumnIndex` | `int64` | Sim | Índice baseado em zero da coluna da célula alvo. |
| `in.TableStartIndex` | `int64` | Sim | Índice inicial baseado em zero (em unidades UTF-16) onde a tabela começa no documento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da escrita do texto na célula da tabela e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.InsertTextInTableCell(ctx, docs.InsertTextInTableCellParams{
	DocumentID:      "doc_exemplo_01",
	TableStartIndex: 5,
	RowIndex:        1,
	ColumnIndex:     0,
	Text:            "Concluído",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListDrivePermissions

Lista todas as permissões de compartilhamento associadas a um arquivo ou drive compartilhado no Google Drive.

**Quando usar:** Em auditorias de segurança ou antes de compartilhar um documento sensível para conferir quem já tem acesso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListDrivePermissions(ctx context.Context, in ListDrivePermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Fields` | `string` | Não | Seletor de campos parciais do Google Drive para limitar os dados de cada permissão. |
| `in.FileID` | `string` | Sim | Identificador obrigatório do arquivo ou drive compartilhado. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de permissões retornadas por página, entre 1 e 100. |
| `in.PageToken` | `string` | Não | Token de paginação obtido na consulta anterior para buscar a próxima página. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita a listagem em Meu Drive e em drives compartilhados. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Usa privilégios administrativos do Google Workspace para consultar um drive compartilhado. |
| `in.IncludePermissionsForView` | `string` | Não | Inclui permissões relativas à visualização publicada quando informado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Página de permissões de acesso do item no Drive (com eventual cursor) e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListDrivePermissions(ctx, docs.ListDrivePermissionsParams{
	FileID:   "doc_exemplo_01",
	PageSize: &limite,
	Fields:   "permissions(id,emailAddress,role,type)",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListSpreadsheetCharts

Lista os gráficos cadastrados em uma planilha do Google Sheets para posterior referência ou incorporação.

**Quando usar:** Para descobrir os identificadores dos gráficos disponíveis em uma planilha antes de montá-los em relatórios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSpreadsheetCharts(ctx context.Context, in ListSpreadsheetChartsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.SpreadsheetID` | `string` | Sim | Identificador obrigatório da planilha de onde os gráficos serão listados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista de gráficos encontrados na planilha em JSON bruto e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.ListSpreadsheetCharts(ctx, docs.ListSpreadsheetChartsParams{
	SpreadsheetID: "sheet_exemplo_01",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ReadText

Lê o texto simples de um documento preservando integralmente espaços e quebras de linha, com opção de incluir cabeçalhos, rodapés, tabelas e abas.

**Quando usar:** Para indexar conteúdo em busca interna, alimentar resumos automáticos ou conferir o texto final antes da entrega.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReadText(ctx context.Context, in ReadTextInput) (ReadTextResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Não | Identificador obrigatório do documento a consultar. |
| `in.IncludeHeaders` | `*bool` | Não | Inclui cabeçalhos no texto extraído quando verdadeiro. |
| `in.IncludeFooters` | `*bool` | Não | Inclui rodapés no texto extraído quando verdadeiro. |
| `in.IncludeFootnotes` | `*bool` | Não | Inclui notas de rodapé no texto extraído quando verdadeiro. |
| `in.IncludeTables` | `*bool` | Não | Inclui conteúdo de tabelas no texto extraído quando verdadeiro. |
| `in.IncludeTabsContent` | `*bool` | Não | Extrai texto de todas as abas do documento quando verdadeiro. |
| `in.TabIDs` | `[]string` | Não | Filtra abas específicas quando a leitura de múltiplas abas está ativa. |

**Retorno:** `(ReadTextResult, *composio.Response, error)`. Um resultado tipado contendo título, texto extraído, DocumentID, LogID e o JSON original.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DocumentID` | `string` | Identificador do documento lido. |
| `Title` | `string` | Título do documento quando presente na resposta da ferramenta. |
| `Text` | `string` | Texto simples completo preservado exatamente como retornado, sem aparar espaços. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrDocumentTextMissing`: A resposta da ferramenta não trouxe campo reconhecível de texto simples. Confira Raw no resultado.
- `ErrUnrecognizedResponse`: O retorno não veio como objeto JSON esperado.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
comTabelas := true
res, _, err := client.ReadText(ctx, docs.ReadTextInput{
	DocumentID:    "doc_exemplo_01",
	IncludeTables: &comTabelas,
})
if err != nil {
	return err
}
fmt.Println(res.Title, len(res.Text))
```

### Client.ReplaceAllText

Substitui em massa todas as ocorrências de um trecho (ou expressão regular) pelo novo texto em todo o documento ou nas abas indicadas.

**Quando usar:** Para corrigir o nome de um produto, atualizar uma data ou trocar um marcador único em todo o arquivo de uma vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplaceAllText(ctx context.Context, in ReplaceAllTextParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabIDs` | `[]string` | Não | Lista opcional de abas restritas; quando omitida, a troca vale em todas as abas. |
| `in.FindText` | `string` | Sim | Texto ou padrão obrigatório a procurar no documento. |
| `in.MatchCase` | `*bool` | Não | Exige diferenciação entre maiúsculas e minúsculas quando verdadeiro. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a modificar. |
| `in.ReplaceText` | `string` | Sim | Texto obrigatório que substituirá cada ocorrência encontrada. |
| `in.SearchByRegex` | `*bool` | Não | Interpreta o texto de busca como expressão regular quando verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Contagem de ocorrências substituídas em JSON bruto e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: As substituições podem ter sido aplicadas sem resposta legível. Leia o documento antes de repetir.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
sensivel := true
res, _, err := client.ReplaceAllText(ctx, docs.ReplaceAllTextParams{
	DocumentID:  "doc_exemplo_01",
	FindText:    "{{empresa}}",
	ReplaceText: "Empresa Exemplo Ltda",
	MatchCase:   &sensivel,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ReplaceImage

Troca uma imagem já inserida no documento por outra imagem acessível por URI, preservando a posição original.

**Quando usar:** Ao atualizar logotipos, assinaturas ou gráficos de um relatório recorrente sem refazer o layout da página.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplaceImage(ctx context.Context, in ReplaceImageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a imagem. |
| `in.ReplaceImage` | `json.RawMessage` | Sim | Objeto JSON obrigatório com o identificador do objeto de imagem e a nova URI. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da substituição da imagem existente no documento e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.ReplaceImage(ctx, docs.ReplaceImageParams{
	DocumentID:   "doc_exemplo_01",
	ReplaceImage: json.RawMessage(`{"imageObjectId":"kix.img01","uri":"https://cdn.example.com/imagens/logo-novo.png"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SearchDocuments

Pesquisa documentos do Google Docs no Google Drive com filtros por texto, datas, compartilhamento, estrelas e paginação.

**Quando usar:** Para localizar modelos de contrato, listar arquivos modificados recentemente ou montar um seletor de documentos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchDocuments(ctx context.Context, in SearchDocumentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Query` | `string` | Não | Expressão de busca para filtrar documentos por nome ou conteúdo. |
| `in.OrderBy` | `string` | Não | Campo e direção de ordenação dos resultados da busca. |
| `in.PageToken` | `string` | Não | Cursor retornado pela página anterior para continuar a pesquisa. |
| `in.MaxResults` | `*int64` | Não | Limite de documentos retornados por página, entre 1 e 100. |
| `in.StarredOnly` | `*bool` | Não | Retorna apenas documentos marcados com estrela quando verdadeiro. |
| `in.CreatedAfter` | `string` | Não | Retorna somente documentos criados após a data informada. |
| `in.ModifiedAfter` | `string` | Não | Retorna somente documentos modificados após a data informada. |
| `in.SharedWithMe` | `*bool` | Não | Restringe a pesquisa a documentos compartilhados com a conta conectada. |
| `in.IncludeTrashed` | `*bool` | Não | Inclui documentos enviados para a lixeira quando verdadeiro. |
| `in.ResponseDetail` | `string` | Não | Nível de detalhamento dos campos devolvidos para cada documento. |
| `in.IncludeSharedDrives` | `*bool` | Não | Inclui resultados armazenados em drives compartilhados acessíveis pela conta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Lista paginada de documentos encontrados na pesquisa em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
maximo := int64(20)
compartilhados := true
res, _, err := client.SearchDocuments(ctx, docs.SearchDocumentsParams{
	Query:               "Proposta Comercial",
	MaxResults:          &maximo,
	IncludeSharedDrives: &compartilhados,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UnmergeTableCells

Desfaz a mesclagem das células no intervalo especificado de uma tabela, restaurando as divisões individuais.

**Quando usar:** Ao ajustar tabelas importadas ou reformular quadros cujas células mescladas impedem a inserção regular de dados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnmergeTableCells(ctx context.Context, in UnmergeTableCellsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |
| `in.TableRange` | `json.RawMessage` | Sim | Objeto JSON obrigatório descrevendo a célula inicial e a extensão de linhas e colunas a desmesclar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da separação das células antes mescladas e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UnmergeTableCells(ctx, docs.UnmergeTableCellsParams{
	DocumentID: "doc_exemplo_01",
	TableRange: json.RawMessage(`{"tableCellLocation":{"tableStartLocation":{"index":5},"rowIndex":0,"columnIndex":0},"rowSpan":1,"columnSpan":2}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateDocument

Executa uma sequência de edições estruturadas em lote no documento em uma única chamada ao Google Docs.

**Quando usar:** Quando você precisa combinar várias mudanças (como inserir texto, aplicar negrito e ajustar parágrafos) de forma atômica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDocument(ctx context.Context, in UpdateDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.EditDocs` | `[]json.RawMessage` | Sim | Lista obrigatória de objetos JSON representando cada instrução de edição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a editar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Respostas de cada operação aplicada no lote em JSON bruto e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
edicao := json.RawMessage(`{"insertText":{"location":{"index":1},"text":"Atualização em lote\n"}}`)
res, _, err := client.UpdateDocument(ctx, docs.UpdateDocumentParams{
	DocumentID: "doc_exemplo_01",
	EditDocs:   []json.RawMessage{edicao},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateDocumentBatch

Aplica atualizações em lote com controle opcional de revisão usando a ação descontinuada do Composio; prefira UpdateDocument.

**Quando usar:** Apenas em integrações existentes que já utilizam a ação antiga ou precisam enviar o bloco explícito de controle de revisão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDocumentBatch(ctx context.Context, in UpdateDocumentBatchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Requests` | `[]json.RawMessage` | Sim | Lista obrigatória de operações JSON do Google Docs a aplicar em sequência. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a modificar. |
| `in.WriteControl` | `json.RawMessage` | Não | Objeto JSON opcional com a revisão esperada para evitar sobrescrita concorrente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Respostas do lote devolvidas pela ação antiga em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
req := json.RawMessage(`{"insertText":{"location":{"index":1},"text":"Revisão\n"}}`)
res, _, err := client.UpdateDocumentBatch(ctx, docs.UpdateDocumentBatchParams{
	DocumentID: "doc_exemplo_01",
	Requests:   []json.RawMessage{req},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateDocumentMarkdown

Sobrescreve integralmente todo o conteúdo da aba alvo (ou da primeira aba) substituindo o texto anterior pelo Markdown renderizado.

**Quando usar:** Quando a fonte de verdade do documento vive em Markdown no seu sistema e cada sincronização republica o arquivo inteiro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDocumentMarkdown(ctx context.Context, in UpdateDocumentMarkdownParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.ID` | `string` | Sim | Identificador obrigatório do documento do Google Docs a sobrescrever. |
| `in.TabID` | `string` | Não | Identificador opcional da aba a substituir; quando omitido, substitui a primeira aba. |
| `in.Markdown` | `string` | Sim | Conteúdo obrigatório em Markdown que substituirá integralmente o texto atual. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da reescrita integral da aba com o novo Markdown e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O documento pode já ter sido sobrescrito sem retorno legível. Consulte o conteúdo atual antes de reenviar.
- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateDocumentMarkdown(ctx, docs.UpdateDocumentMarkdownParams{
	ID:       "doc_exemplo_01",
	Markdown: "# Política Atualizada\n\nVersão vigente a partir de janeiro.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateDocumentSectionMarkdown

Substitui ou insere uma faixa específica do documento com Markdown formatado entre os índices informados, sobrescrevendo o conteúdo naquela faixa.

**Quando usar:** Ao atualizar apenas um capítulo ou bloco específico de um relatório longo sem mexer no restante do documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDocumentSectionMarkdown(ctx context.Context, in UpdateDocumentSectionMarkdownParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.TabID` | `string` | Não | Identificador opcional da aba que contém a seção. |
| `in.EndIndex` | `*int64` | Não | Índice final exclusivo (baseado em 1) do trecho a substituir; deve ser maior ou igual ao início. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento a atualizar. |
| `in.StartIndex` | `*int64` | Não | Índice inicial (baseado em 1, em unidades UTF-16) onde a inserção ou substituição começa. |
| `in.MarkdownText` | `string` | Sim | Conteúdo obrigatório em Markdown a renderizar na seção indicada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da atualização da faixa de Markdown no documento e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
inicio := int64(25)
fim := int64(80)
res, _, err := client.UpdateDocumentSectionMarkdown(ctx, docs.UpdateDocumentSectionMarkdownParams{
	DocumentID:   "doc_exemplo_01",
	StartIndex:   &inicio,
	EndIndex:     &fim,
	MarkdownText: "## Indicadores\n\n- SLA: 99,9%",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateDocumentStyle

Altera propriedades globais de página do documento ou aba, como margens, orientação, tamanho da folha e cor de fundo.

**Quando usar:** Para padronizar documentos em formato A4 com margens corporativas antes de exportar em PDF.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDocumentStyle(ctx context.Context, in UpdateDocumentStyleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas dos nomes de campos a atualizar, como "marginTop,pageSize". |
| `in.TabID` | `string` | Não | Identificador opcional da aba que receberá o novo estilo. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento cujo estilo será alterado. |
| `in.DocumentStyle` | `json.RawMessage` | Sim | Objeto JSON obrigatório contendo as novas definições de estilo do documento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação das novas configurações de página aplicadas ao documento e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateDocumentStyle(ctx, docs.UpdateDocumentStyleParams{
	DocumentID:    "doc_exemplo_01",
	Fields:        "marginTop,marginBottom",
	DocumentStyle: json.RawMessage(`{"marginTop":{"magnitude":36,"unit":"PT"},"marginBottom":{"magnitude":36,"unit":"PT"}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateTabProperties

Atualiza metadados de uma aba existente no documento, como título, emoji de ícone, índice ou aba pai.

**Quando usar:** Ao renomear abas de um documento multiaba ou reorganizar a ordem das seções conforme o projeto evolui.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateTabProperties(ctx context.Context, in UpdateTabPropertiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.Fields` | `string` | Não | Lista separada por vírgulas das propriedades a alterar, como "title,iconEmoji". |
| `in.TabID` | `string` | Sim | Identificador obrigatório da aba a atualizar. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a aba. |
| `in.TabProperties` | `json.RawMessage` | Sim | Objeto JSON obrigatório com os novos valores de propriedades da aba. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação das novas propriedades gravadas na aba, LogID e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateTabProperties(ctx, docs.UpdateTabPropertiesParams{
	DocumentID:    "doc_exemplo_01",
	TabID:         "t.0",
	Fields:        "title",
	TabProperties: json.RawMessage(`{"tabId":"t.0","title":"Visão Geral"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateTableRowStyle

Modifica o estilo de linhas específicas de uma tabela, como altura mínima, repetição de cabeçalho e quebra entre páginas.

**Quando usar:** Para fixar a primeira linha de uma tabela longa como cabeçalho repetido em todas as páginas impressas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateTableRowStyle(ctx context.Context, in UpdateTableRowStyleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.DocumentID` | `string` | Sim | Identificador obrigatório do documento que contém a tabela. |
| `in.UpdateTableRowStyle` | `json.RawMessage` | Sim | Objeto JSON obrigatório especificando a tabela, os índices de linha e o estilo desejado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação do novo estilo aplicado às linhas da tabela e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UpdateTableRowStyle(ctx, docs.UpdateTableRowStyleParams{
	DocumentID:          "doc_exemplo_01",
	UpdateTableRowStyle: json.RawMessage(`{"tableStartLocation":{"index":5},"rowIndices":[0],"tableRowStyle":{"tableHeader":true},"fields":"tableHeader"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadDriveFile

Envia um arquivo de até 5 MiB ao Google Drive por upload multipart, gravando nome, descrição e pasta de destino.

**Quando usar:** Para subir anexos, imagens ou documentos de apoio ao Drive que depois serão vinculados ou compartilhados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadDriveFile(ctx context.Context, in UploadDriveFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da chamada usado para cancelamento e tempo limite da requisição. |
| `in.File` | `json.RawMessage` | Sim | Objeto JSON obrigatório com o conteúdo do arquivo a enviar (limite de 5 MiB). |
| `in.Name` | `string` | Não | Nome opcional no Drive; assume o nome original do arquivo quando omitido. |
| `in.Fields` | `string` | Não | Seletor de campos parciais do Google Drive para o objeto retornado. |
| `in.MIMEType` | `string` | Não | Tipo MIME opcional do arquivo; usa o tipo do arquivo enviado ou "application/octet-stream". |
| `in.Description` | `string` | Não | Descrição opcional gravada nos metadados do arquivo enviado. |
| `in.ParentFolderID` | `string` | Não | Identificador opcional da pasta de destino no Google Drive. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita o envio para pastas tanto em Meu Drive quanto em drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Metadados do arquivo enviado ao Google Drive (incluindo identificador) em JSON e resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único do log de execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON devolvido pela ferramenta, pronto para decodificar com Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão retornados junto à execução quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
res, _, err := client.UploadDriveFile(ctx, docs.UploadDriveFileParams{
	Name:        "anexo-resumo.txt",
	MIMEType:    "text/plain",
	Description: "Resumo exportado pelo sistema.",
	File:        json.RawMessage(`{"name":"anexo-resumo.txt","mimetype":"text/plain","s3key":"uploads/anexo-resumo.txt"}`),
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Devolve a versão fixada do toolkit Google Docs que está ativa na instância do cliente.

**Quando usar:** Para registrar em logs de auditoria ou telas de diagnóstico qual versão do toolkit o cliente está enviando ao Composio.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. A string da versão ativa configurada no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
versao := client.Version()
fmt.Println(versao)
```

## Opções de configuração

### WithConnectedAccountID

Configura o identificador padrão da conta conectada do Google Docs enviado em todas as chamadas do cliente.

**Quando usar:** Quando o cliente opera sempre na mesma conta conectada do Composio e você quer definir esse vínculo uma única vez.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada no Composio, como "ca_exemplo_01". |

**Retorno:** `Option`. Uma opção aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := docs.WithConnectedAccountID("ca_exemplo_01")
c, err := docs.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Define o identificador padrão de usuário final enviado ao Composio em cada chamada de ferramenta.

**Quando usar:** Quando o Composio resolve a conta conectada pelo identificador do usuário final em vez de uma conta fixa.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do usuário final no Composio, como "usr_exemplo_01". |

**Retorno:** `Option`. Uma opção aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := docs.WithUserID("usr_exemplo_01")
c, err := docs.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada do toolkit Google Docs enviada nas execuções pelo Composio.

**Quando usar:** Para fixar ou validar uma revisão específica do toolkit sem alterar o código do pacote.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Versão do toolkit Google Docs no Composio, como "20261214_00". |

**Retorno:** `Option`. Uma opção aplicável em NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
opt := docs.WithVersion(docs.DefaultVersion)
c, err := docs.NewClient(cc, opt)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Cria um cliente do Google Docs reutilizando um cliente base do Composio já inicializado.

**Quando usar:** Quando sua aplicação compartilha a mesma conexão do Composio entre vários toolkits ou usa cliente HTTP customizado.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base do Composio já configurado; não pode ser nulo. |
| `opts` | `...Option` | Não | Opções funcionais para definir conta conectada, usuário ou versão do toolkit. |

**Retorno:** `(*Client, error)`. O cliente do Google Docs pronto para uso ou erro de validação.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := docs.NewClient(cc,
	docs.WithConnectedAccountID("ca_exemplo_01"),
	docs.WithUserID("usr_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Inicializa o cliente base do Composio e o cliente do Google Docs lendo automaticamente as variáveis de ambiente.

**Quando usar:** Na inicialização de APIs, workers ou utilitários de linha de comando configurados via ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas que têm prioridade sobre os valores lidos das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. O cliente configurado do Google Docs ou erro se faltar variável obrigatória.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Docs ou do Google Drive rejeitou a operação por falta de permissão, documento inexistente, índice inválido ou cota atingida. Inspecione *ProviderError para ler código e status retornados pelo Google antes de decidir se vale repetir.
- `composio.ErrUnauthorized`: A chave da API do Composio ou a conta conectada do Google Docs não foi aceita. Revise COMPOSIO_API_KEY, o identificador da conta conectada e se a autorização OAuth continua ativa.
- `composio.ErrRateLimited`: O Composio ou o Google limitou temporariamente o volume de chamadas. Aguarde o intervalo informado antes de repetir operações de leitura.
- `composio.ErrWriteResponseUnreadable`: Uma alteração ou exclusão pode ter sido gravada no Google Docs, mas a resposta se perdeu ou veio ilegível. Consulte o documento antes de repetir a chamada para evitar conteúdo duplicado.
- `context.DeadlineExceeded`: O prazo configurado no contexto terminou antes da conclusão da chamada. Aumente o tempo limite ou confira a conectividade de rede.

**Exemplo:**

```go
c, err := docs.NewClientFromEnv(
	docs.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultDownloadIdleTimeout` | `-` | Tempo padrão de inatividade de rede (30 segundos) aplicado ao baixar um PDF por link assinado. |
| `DefaultVersion` | `"20261214_00"` | Versão fixa do toolkit Google Docs no Composio usada por padrão quando nenhuma outra versão é informada. |
| `MaxPDFExportBytes` | `-` | Limite padrão de 10 MiB aplicado pelo Google Drive e pelo SDK na exportação de documentos em PDF. |
| `SlugCopyDocument` | `"GOOGLEDOCS_COPY_DOCUMENT"` | Identificador da ferramenta do Composio que duplica um documento existente do Google Docs. |
| `SlugCreateAndPopulateTable` | `"GOOGLEDOCS_CREATE_AND_POPULATE_TABLE"` | Identificador da ferramenta do Composio que cria uma tabela e preenche suas células em uma única chamada. |
| `SlugCreateBlankDocument` | `"GOOGLEDOCS_CREATE_DOCUMENT2"` | Identificador da ferramenta descontinuada do Composio para criar um documento em branco. |
| `SlugCreateDocument` | `"GOOGLEDOCS_CREATE_DOCUMENT"` | Identificador da ferramenta do Composio que cria um novo documento no Google Docs com título e texto opcional. |
| `SlugCreateDocumentMarkdown` | `"GOOGLEDOCS_CREATE_DOCUMENT_MARKDOWN"` | Identificador da ferramenta do Composio que gera um novo documento formatado a partir de Markdown. |
| `SlugCreateDriveFile` | `"GOOGLEDOCS_CREATE_DRIVE_FILE"` | Identificador da ferramenta do Composio que cria um arquivo ou pasta no Google Drive. |
| `SlugCreateFooter` | `"GOOGLEDOCS_CREATE_FOOTER"` | Identificador da ferramenta do Composio que adiciona um rodapé ao documento. |
| `SlugCreateFootnote` | `"GOOGLEDOCS_CREATE_FOOTNOTE"` | Identificador da ferramenta do Composio que insere uma nota de rodapé no documento. |
| `SlugCreateHeader` | `"GOOGLEDOCS_CREATE_HEADER"` | Identificador da ferramenta do Composio que adiciona um cabeçalho ao documento. |
| `SlugCreateNamedRange` | `"GOOGLEDOCS_CREATE_NAMED_RANGE"` | Identificador da ferramenta do Composio que cria um intervalo nomeado no texto do documento. |
| `SlugCreateParagraphBullets` | `"GOOGLEDOCS_CREATE_PARAGRAPH_BULLETS"` | Identificador da ferramenta do Composio que transforma parágrafos em lista com marcadores. |
| `SlugCreateTab` | `"GOOGLEDOCS_CREATE_TAB"` | Identificador da ferramenta do Composio que adiciona uma nova aba a um documento. |
| `SlugDeleteContentRange` | `"GOOGLEDOCS_DELETE_CONTENT_RANGE"` | Identificador da ferramenta do Composio que remove o conteúdo entre dois índices do documento. |
| `SlugDeleteFooter` | `"GOOGLEDOCS_DELETE_FOOTER"` | Identificador da ferramenta do Composio que remove um rodapé do documento. |
| `SlugDeleteHeader` | `"GOOGLEDOCS_DELETE_HEADER"` | Identificador da ferramenta do Composio que remove um cabeçalho do documento. |
| `SlugDeleteNamedRange` | `"GOOGLEDOCS_DELETE_NAMED_RANGE"` | Identificador da ferramenta do Composio que apaga a marcação de um intervalo nomeado. |
| `SlugDeleteParagraphBullets` | `"GOOGLEDOCS_DELETE_PARAGRAPH_BULLETS"` | Identificador da ferramenta do Composio que retira marcadores de lista dos parágrafos selecionados. |
| `SlugDeleteTab` | `"GOOGLEDOCS_DELETE_TAB"` | Identificador da ferramenta do Composio que exclui uma aba de um documento. |
| `SlugDeleteTableColumn` | `"GOOGLEDOCS_DELETE_TABLE_COLUMN"` | Identificador da ferramenta do Composio que remove colunas de uma tabela no documento. |
| `SlugDeleteTableRow` | `"GOOGLEDOCS_DELETE_TABLE_ROW"` | Identificador da ferramenta do Composio que remove uma linha específica de uma tabela. |
| `SlugExportDocumentPDF` | `"GOOGLEDOCS_EXPORT_DOCUMENT_AS_PDF"` | Identificador da ferramenta do Composio que exporta um documento do Google Docs em formato PDF. |
| `SlugGetDocument` | `"GOOGLEDOCS_GET_DOCUMENT_BY_ID"` | Identificador da ferramenta do Composio que busca a estrutura completa de um documento pelo identificador. |
| `SlugGetDocumentEndIndex` | `"GOOGLEDOCS_GET_DOCUMENT_END_INDEX"` | Identificador da ferramenta do Composio que informa o índice final de um documento, aba ou segmento. |
| `SlugGetDocumentPlaintext` | `"GOOGLEDOCS_GET_DOCUMENT_PLAINTEXT"` | Identificador da ferramenta do Composio que extrai o conteúdo do documento em texto simples. |
| `SlugGetDriveFileMetadata` | `"GOOGLEDOCS_GET_DOCS_DRIVE_FILE_METADATA"` | Identificador da ferramenta do Composio que consulta os metadados de um arquivo no Google Drive. |
| `SlugGetSpreadsheetValues` | `"GOOGLEDOCS_GET_DOCS_SPREADSHEET_VALUES"` | Identificador da ferramenta do Composio que lê valores de células em uma planilha do Google Sheets. |
| `SlugInsertImageInTableCell` | `"GOOGLEDOCS_INSERT_IMAGE_IN_TABLE_CELL"` | Identificador da ferramenta do Composio que insere uma imagem dentro de uma célula de tabela. |
| `SlugInsertInlineImage` | `"GOOGLEDOCS_INSERT_INLINE_IMAGE"` | Identificador da ferramenta do Composio que insere uma imagem alinhada no corpo do documento. |
| `SlugInsertPageBreak` | `"GOOGLEDOCS_INSERT_PAGE_BREAK"` | Identificador da ferramenta do Composio que adiciona uma quebra de página no documento. |
| `SlugInsertTable` | `"GOOGLEDOCS_INSERT_TABLE_ACTION"` | Identificador da ferramenta do Composio que insere uma tabela vazia no documento. |
| `SlugInsertTableColumn` | `"GOOGLEDOCS_INSERT_TABLE_COLUMN"` | Identificador da ferramenta do Composio que adiciona colunas em uma tabela existente. |
| `SlugInsertTableRow` | `"GOOGLEDOCS_INSERT_TABLE_ROW"` | Identificador da ferramenta do Composio que adiciona linhas em uma tabela existente. |
| `SlugInsertText` | `"GOOGLEDOCS_INSERT_TEXT_ACTION"` | Identificador da ferramenta do Composio que insere texto em uma posição ou ao final do documento. |
| `SlugInsertTextInTableCell` | `"GOOGLEDOCS_INSERT_TEXT_IN_TABLE_CELL"` | Identificador da ferramenta do Composio que grava texto em uma célula específica de uma tabela. |
| `SlugListDrivePermissions` | `"GOOGLEDOCS_LIST_DRIVE_ITEM_PERMISSIONS"` | Identificador da ferramenta do Composio que lista as permissões de compartilhamento de um item no Drive. |
| `SlugListSpreadsheetCharts` | `"GOOGLEDOCS_LIST_SPREADSHEET_CHARTS"` | Identificador da ferramenta do Composio que lista os gráficos disponíveis em uma planilha do Google Sheets. |
| `SlugReplaceAllText` | `"GOOGLEDOCS_REPLACE_ALL_TEXT"` | Identificador da ferramenta do Composio que substitui todas as ocorrências de um trecho no documento. |
| `SlugReplaceImage` | `"GOOGLEDOCS_REPLACE_IMAGE"` | Identificador da ferramenta do Composio que troca uma imagem já inserida no documento por outra. |
| `SlugSearchDocuments` | `"GOOGLEDOCS_SEARCH_DOCUMENTS"` | Identificador da ferramenta do Composio que pesquisa documentos do Google Docs no Google Drive. |
| `SlugUnmergeTableCells` | `"GOOGLEDOCS_UNMERGE_TABLE_CELLS"` | Identificador da ferramenta do Composio que desfaz a mesclagem de células em uma tabela. |
| `SlugUpdateDocument` | `"GOOGLEDOCS_UPDATE_EXISTING_DOCUMENT"` | Identificador da ferramenta do Composio que aplica uma sequência de edições em lote no documento. |
| `SlugUpdateDocumentBatch` | `"GOOGLEDOCS_UPDATE_DOCUMENT_BATCH"` | Identificador da ferramenta descontinuada do Composio para atualizações em lote. |
| `SlugUpdateDocumentMarkdown` | `"GOOGLEDOCS_UPDATE_DOCUMENT_MARKDOWN"` | Identificador da ferramenta do Composio que substitui todo o conteúdo do documento por Markdown renderizado. |
| `SlugUpdateDocumentSectionMarkdown` | `"GOOGLEDOCS_UPDATE_DOCUMENT_SECTION_MARKDOWN"` | Identificador da ferramenta do Composio que substitui ou insere uma seção do documento usando Markdown. |
| `SlugUpdateDocumentStyle` | `"GOOGLEDOCS_UPDATE_DOCUMENT_STYLE"` | Identificador da ferramenta do Composio que altera margens, tamanho de página e outros estilos do documento. |
| `SlugUpdateTabProperties` | `"GOOGLEDOCS_UPDATE_TAB_PROPERTIES"` | Identificador da ferramenta do Composio que altera título, posição ou ícone de uma aba. |
| `SlugUpdateTableRowStyle` | `"GOOGLEDOCS_UPDATE_TABLE_ROW_STYLE"` | Identificador da ferramenta do Composio que ajusta altura mínima e estilo de linhas de tabela. |
| `SlugUploadDriveFile` | `"GOOGLEDOCS_UPLOAD_DRIVE_FILE"` | Identificador da ferramenta do Composio que envia um arquivo para o Google Drive. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrConflictingPlaceholderValue` | Um valor de substituição informado no preenchimento de modelo contém outro marcador da mesma chamada, o que faria uma troca sobrescrever a outra. Nenhuma cópia foi criada; ajuste os valores ou separe as chaves conflitantes antes de tentar novamente. |
| `ErrCopyResultUncertain` | A cópia do modelo terminou sem erro, mas o retorno não trouxe o identificador do novo documento. Confira no Google Drive se a cópia foi criada antes de repetir a chamada para evitar arquivos duplicados. |
| `ErrCreateResultUncertain` | A criação do documento a partir de Markdown concluiu sem devolver o identificador do arquivo gerado. Verifique no Google Docs se o documento apareceu antes de reenviar a operação. |
| `ErrDocumentTextMissing` | A resposta da leitura de texto simples veio sem nenhum campo reconhecível de conteúdo textual. Inspecione o JSON bruto e o identificador do log no resultado para verificar o formato devolvido pela ferramenta. |
| `ErrExportContentMissing` | A exportação em PDF não retornou bytes em base64, caminho de arquivo nem link de download. Verifique o retorno bruto e o log no Composio para confirmar se o arquivo pode ser exportado. |
| `ErrIncompleteDownload` | A transmissão do PDF pelo link assinado foi encerrada antes de entregar todos os bytes declarados no cabeçalho de tamanho. Repita a exportação e verifique a estabilidade da rede. |
| `ErrPDFTooLarge` | O PDF exportado ultrapassou o tamanho máximo configurado para gravação. Aumente o limite na entrada quando aceitável ou reduza o tamanho do documento antes de exportar. |
| `ErrPlaceholdersUnmatched` | Um ou mais marcadores esperados não foram encontrados nenhuma vez no documento preenchido. Confira a lista de não encontrados no resultado e ajuste a grafia dos marcadores no modelo. |
| `ErrProviderAPI` | A execução falhou na própria API do Google Docs ou do Google Drive, e não na plataforma do Composio. Converta o erro para *ProviderError para inspecionar o código, o status HTTP e a mensagem devolvidos pelo Google. |
| `ErrReplacementsUnverified` | Uma ou mais substituições terminaram sem informar quantas ocorrências mudaram na resposta. Inspecione a lista de não verificados e abra o documento para confirmar se todos os marcadores foram trocados. |
| `ErrUnrecognizedResponse` | A ferramenta respondeu sem erro, mas o JSON devolvido estava vazio, inválido ou em estrutura inesperada. Consulte o conteúdo bruto e o identificador de log no resultado para diagnosticar a mudança. |

