# Referência de métodos do Google Planilhas (Composio) SDK para Go

SDK da Promovaweb para você integrar o Google Planilhas pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.AddSheet`](#clientaddsheet): Adiciona uma nova aba em uma planilha existente do Google Planilhas.
  - [`Client.AggregateColumnData`](#clientaggregatecolumndata): Calcula uma agregação matemática (como soma, média ou contagem) sobre uma coluna filtrada de uma aba.
  - [`Client.AppendDimension`](#clientappenddimension): Acrescenta linhas ou colunas vazias ao final de uma aba existente.
  - [`Client.AppendRows`](#clientappendrows): Anexa uma ou mais linhas ao final de uma tabela usando o atalho de alto nível com valores literais por padrão; sobrescreve células abaixo da tabela se InsertDataOverwrite for escolhido.
  - [`Client.AppendValues`](#clientappendvalues): Anexa uma matriz JSON de valores ao final de uma tabela A1; pode sobrescrever células existentes abaixo da tabela se InsertDataOption for OVERWRITE.
  - [`Client.AutoResizeDimensions`](#clientautoresizedimensions): Ajusta automaticamente a largura das colunas ou a altura das linhas para caber o conteúdo exibido.
  - [`Client.BatchClearValues`](#clientbatchclearvalues): Limpa os valores de vários intervalos A1 ou R1C1 em uma única chamada, mantendo a formatação das células.
  - [`Client.BatchClearValuesByDataFilter`](#clientbatchclearvaluesbydatafilter): Limpa os valores de todos os intervalos que corresponderem aos filtros de dados informados, mantendo a formatação.
  - [`Client.BatchGet`](#clientbatchget): Lê os valores de vários intervalos A1 diferentes em uma única requisição.
  - [`Client.BatchGetValuesByDataFilter`](#clientbatchgetvaluesbydatafilter): Lê valores de múltiplos intervalos selecionados por filtros de dados (como a1Range, gridRange ou developerMetadataLookup).
  - [`Client.BatchUpdate`](#clientbatchupdate): Sobrescreve células a partir de uma célula inicial usando a ferramenta legada de atualização em lote (marcada como obsoleta no Composio).
  - [`Client.BatchUpdateValuesByDataFilter`](#clientbatchupdatevaluesbydatafilter): Sobrescreve valores em múltiplos intervalos localizados por filtros de dados em uma única chamada.
  - [`Client.ClearBasicFilter`](#clientclearbasicfilter): Remove o filtro básico ativo de uma aba sem apagar os dados das células.
  - [`Client.ClearValues`](#clientclearvalues): Limpa os valores de um intervalo A1, preservando cores, bordas e demais formatações das células.
  - [`Client.CopySheetTo`](#clientcopysheetto): Copia uma aba inteira (valores e formatação) para outra planilha do Google Planilhas.
  - [`Client.Create`](#clientcreate): Cria uma nova planilha e, se cabeçalhos ou linhas iniciais forem informados, grava os dados a partir de A1 na primeira aba retornada pela API.
  - [`Client.CreateChart`](#clientcreatechart): Cria um novo gráfico em uma aba a partir de um intervalo A1 de dados ou de uma especificação ChartSpec.
  - [`Client.CreateColumn`](#clientcreatecolumn): Insere uma nova coluna em uma aba específica da planilha.
  - [`Client.CreateRow`](#clientcreaterow): Insere uma nova linha vazia em uma posição específica de uma aba.
  - [`Client.CreateSpreadsheet`](#clientcreatespreadsheet): Cria uma nova planilha vazia no Google Planilhas, opcionalmente dentro de uma pasta do Google Drive.
  - [`Client.DeleteChart`](#clientdeletechart): Remove um gráfico existente da planilha pelo seu identificador numérico.
  - [`Client.DeleteDimension`](#clientdeletedimension): Remove um intervalo de linhas ou colunas de uma aba, deslocando as células restantes.
  - [`Client.DeleteSheet`](#clientdeletesheet): Remove uma aba inteira da planilha, incluindo seus dados, fórmulas e gráficos na versão atual.
  - [`Client.ExecuteSQL`](#clientexecutesql): Executa uma instrução SQL completa (leitura ou escrita, podendo alterar ou apagar linhas) na planilha usando a ferramenta legada (marcada como obsoleta no Composio).
  - [`Client.ExportDriveFile`](#clientexportdrivefile): Exporta uma planilha nativa do Google Drive para formatos como XLSX, PDF, ODS, CSV, TSV ou HTML compactado.
  - [`Client.ExportSheetAsPDF`](#clientexportsheetaspdf): Exporta uma aba específica em PDF com controle de orientação, margens, linhas de grade e ajuste à largura.
  - [`Client.FindReplace`](#clientfindreplace): Localiza e substitui ocorrências de texto ou expressão regular em uma aba, intervalo ou planilha inteira, sobrescrevendo o conteúdo das células encontradas.
  - [`Client.FindWorksheetByTitle`](#clientfindworksheetbytitle): Procura uma aba pelo título exato usando a ferramenta legada (marcada como obsoleta no Composio).
  - [`Client.FormatCell`](#clientformatcell): Aplica formatação de texto, cores, bordas, alinhamento, quebra de linha e formato numérico a um intervalo de células.
  - [`Client.GetBatchValues`](#clientgetbatchvalues): Lê valores de múltiplos intervalos A1 ou R1C1 usando a ferramenta legada (marcada como obsoleta no Composio).
  - [`Client.GetConditionalFormatRules`](#clientgetconditionalformatrules): Consulta as regras de formatação condicional configuradas na planilha ou em uma aba específica.
  - [`Client.GetDataValidationRules`](#clientgetdatavalidationrules): Lê as regras de validação de dados (como listas suspensas e restrições numéricas) configuradas na planilha.
  - [`Client.GetDriveFileMetadata`](#clientgetdrivefilemetadata): Consulta metadados de um arquivo no Google Drive, como nome, tipo MIME, data de modificação e permissões.
  - [`Client.GetSheetNames`](#clientgetsheetnames): Lista os nomes das abas presentes em uma planilha, com opção de ignorar abas ocultas.
  - [`Client.GetSpreadsheetByDataFilter`](#clientgetspreadsheetbydatafilter): Recupera metadados e dados opcionais de uma planilha filtrados por critérios DataFilter.
  - [`Client.GetSpreadsheetInfo`](#clientgetspreadsheetinfo): Obtém metadados gerais da planilha, lista de abas com seus sheetIds e, opcionalmente, os dados de grade.
  - [`Client.GetTableSchema`](#clientgettableschema): Infere nomes e tipos de colunas de uma tabela na planilha usando a ferramenta legada (marcada como obsoleta no Composio).
  - [`Client.GetValues`](#clientgetvalues): Lê os valores de um intervalo A1 ou R1C1 diretamente, com suporte a renderização configurável e paginação por faixa de linhas.
  - [`Client.InsertDimension`](#clientinsertdimension): Insere um bloco de linhas ou colunas em uma posição escolhida da aba, usando a especificação nativa em JSON.
  - [`Client.ListCharts`](#clientlistcharts): Lista os gráficos existentes em uma planilha, com filtros opcionais por aba ou identificador do gráfico.
  - [`Client.ListDriveChanges`](#clientlistdrivechanges): Lista alterações incrementais de arquivos no Google Drive a partir de um token de página.
  - [`Client.ListTables`](#clientlisttables): Detecta blocos tabulares estruturados dentro da planilha usando a ferramenta legada (marcada como obsoleta no Composio).
  - [`Client.LookupRow`](#clientlookuprow): Procura a linha em que alguma célula corresponde exatamente ao texto informado.
  - [`Client.MoveChart`](#clientmovechart): Reposiciona ou redimensiona um gráfico existente, podendo movê-lo para outra célula âncora, outra aba ou uma nova aba.
  - [`Client.MoveSpreadsheetToFolder`](#clientmovespreadsheettofolder): Move uma planilha existente para outra pasta do Google Drive.
  - [`Client.MutateConditionalFormatRules`](#clientmutateconditionalformatrules): Adiciona, substitui, reordena ou exclui regras de formatação condicional em uma aba.
  - [`Client.QueryTable`](#clientquerytable): Executa uma consulta SQL SELECT somente leitura sobre os dados de uma planilha.
  - [`Client.ReadRows`](#clientreadrows): Lê um intervalo A1 pelo atalho de alto nível e devolve cada linha a partir da segunda mapeada pelo nome da coluna na primeira linha.
  - [`Client.SearchDeveloperMetadata`](#clientsearchdevelopermetadata): Busca metadados de desenvolvedor gravados em células, linhas, colunas, abas ou na própria planilha.
  - [`Client.SearchSpreadsheets`](#clientsearchspreadsheets): Pesquisa planilhas no Google Drive por nome, conteúdo, datas, estrela ou compartilhamento.
  - [`Client.SetBasicFilter`](#clientsetbasicfilter): Ativa ou substitui o filtro básico de uma aba com os critérios e ordenação informados.
  - [`Client.SetDataValidationRule`](#clientsetdatavalidationrule): Aplica ou remove uma regra de validação de dados (como lista suspensa, faixa numérica ou fórmula) em um intervalo de células.
  - [`Client.SheetFromJSON`](#clientsheetfromjson): Cria uma nova planilha populada a partir de uma lista de objetos JSON usando a ferramenta legada (marcada como obsoleta no Composio).
  - [`Client.SortRange`](#clientsortrange): Ordena as linhas de um intervalo de acordo com uma ou mais especificações de coluna e direção.
  - [`Client.UpdateChart`](#clientupdatechart): Substitui a especificação completa de um gráfico existente pelo novo ChartSpec informado.
  - [`Client.UpdateDimensionProperties`](#clientupdatedimensionproperties): Altera a largura de colunas, a altura de linhas ou oculta e exibe um intervalo de dimensões em uma aba.
  - [`Client.UpdateRange`](#clientupdaterange): Sobrescreve os valores de uma célula ou intervalo A1 específico pelo atalho de alto nível com ValueInputRaw por padrão.
  - [`Client.UpdateSheetProperties`](#clientupdatesheetproperties): Atualiza propriedades de uma aba, como título, cor da guia, linhas congeladas, posição ou estado oculto.
  - [`Client.UpdateSpreadsheetProperties`](#clientupdatespreadsheetproperties): Atualiza propriedades globais da planilha, como título do arquivo, localidade, fuso horário e regra de recálculo.
  - [`Client.UpdateValues`](#clientupdatevalues): Sobrescreve os valores de um intervalo A1 específico com matriz JSON, podendo expandir a grade automaticamente.
  - [`Client.UpdateValuesBatch`](#clientupdatevaluesbatch): Sobrescreve valores em vários intervalos A1 diferentes em uma única requisição.
  - [`Client.UpsertRows`](#clientupsertrows): Atualiza linhas existentes (sobrescrevendo seus valores) quando a coluna chave coincide e insere novas linhas para chaves inéditas.
  - [`Client.Version`](#clientversion): Retorna a versão do toolkit do Google Planilhas atualmente fixada no cliente.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do Google Planilhas no Composio enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Define o identificador padrão do usuário final no Composio enviado em todas as execuções de ferramentas do cliente.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada (DefaultVersion) do toolkit do Google Planilhas no Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Cria um cliente do Google Planilhas reutilizando uma instância *composio.Client já existente e aplicando opções opcionais.
  - [`NewClientFromEnv`](#newclientfromenv): Cria o cliente base do Composio e o cliente do Google Planilhas lendo automaticamente as variáveis de ambiente configuradas.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado para executar ações do Google Planilhas por meio de um *composio.Client, com versão fixada do toolkit, atalhos de leitura e escrita e separação entre erros do Google e da plataforma Composio. Seguro para uso concorrente.

### Client.AddSheet

Adiciona uma nova aba em uma planilha existente do Google Planilhas.

**Quando usar:** Quando você precisa abrir uma aba separada para um novo mês, departamento ou importação sem criar outro arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddSheet(ctx context.Context, in AddSheetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Title` | `string` | Não | Nome exibido na guia da nova aba. |
| `in.Properties` | `json.RawMessage` | Não | Objeto JSON opcional com propriedades avançadas da grade, como cor da guia, posição, dimensões e visibilidade. |
| `in.ForceUnique` | `*bool` | Não | Quando verdadeiro, acrescenta sufixo numérico automático (_2, _3) se já existir uma aba com o mesmo nome. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha onde a nova aba será criada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado da execução com o JSON da nova aba criada (incluindo o identificador numérico sheetId), a resposta HTTP do Composio e um possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
forceUnique := true
res, _, err := client.AddSheet(ctx, sheets.AddSheetParams{
	SpreadsheetID: "planilha_exemplo_01",
	Title:         "Vendas 2027",
	ForceUnique:   &forceUnique,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.AggregateColumnData

Calcula uma agregação matemática (como soma, média ou contagem) sobre uma coluna filtrada de uma aba.

**Quando usar:** Quando você quer obter totais ou percentuais de uma coluna filtrando por categoria ou status sem baixar a planilha inteira.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AggregateColumnData(ctx context.Context, in AggregateColumnDataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Operation` | `string` | Sim | Operação matemática desejada sobre a coluna alvo (como soma, média, contagem, mínimo, máximo ou percentual). |
| `in.SheetName` | `string` | Sim | Nome exato da aba que contém os dados. |
| `in.SearchValue` | `string` | Não | Valor exato procurado na coluna de filtro. |
| `in.SearchColumn` | `string` | Não | Coluna examinada para selecionar quais linhas entram no cálculo. |
| `in.TargetColumn` | `string` | Sim | Coluna cujos valores serão agregados. |
| `in.CaseSensitive` | `*bool` | Não | Define se a comparação do texto filtrado diferencia maiúsculas de minúsculas. |
| `in.HasHeaderRow` | `*bool` | Não | Indica se a primeira linha da aba contém os títulos das colunas. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |
| `in.PercentageTotal` | `*float64` | Não | Valor total de referência usado quando a operação escolhida calcula percentual. |
| `in.AdditionalFilters` | `[]json.RawMessage` | Não | Lista de condições extras no formato coluna e valor aplicadas com lógica E junto ao filtro principal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado com o valor agregado calculado pela ferramenta em ToolResult.Data, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
hasHeader := true
res, _, err := client.AggregateColumnData(ctx, sheets.AggregateColumnDataParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetName:     "Pedidos",
	TargetColumn:  "Valor",
	Operation:     "SUM",
	SearchColumn:  "Status",
	SearchValue:   "Pago",
	HasHeaderRow:  &hasHeader,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.AppendDimension

Acrescenta linhas ou colunas vazias ao final de uma aba existente.

**Quando usar:** Quando a grade da aba chegou ao limite atual e você precisa ampliar a capacidade antes de gravar novos blocos de dados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendDimension(ctx context.Context, in AppendDimensionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Length` | `int64` | Sim | Quantidade de linhas ou colunas a acrescentar ao final da grade. |
| `in.SheetID` | `int64` | Sim | Identificador numérico (sheetId) da aba que receberá as novas linhas ou colunas. |
| `in.Dimension` | `string` | Sim | Eixo a expandir na aba: ROWS para linhas ou COLUMNS para colunas. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha a alterar. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Lista de intervalos A1 que limitam quais partes da planilha aparecem no retorno. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui os dados das células na planilha devolvida no retorno. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, inclui o recurso atualizado da planilha no retorno. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Confirmação da expansão da aba (e dados da planilha se solicitados) em ToolResult, acompanhada da resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.AppendDimension(ctx, sheets.AppendDimensionParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetID:       0,
	Dimension:     "ROWS",
	Length:        100,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AppendRows

Anexa uma ou mais linhas ao final de uma tabela usando o atalho de alto nível com valores literais por padrão; sobrescreve células abaixo da tabela se InsertDataOverwrite for escolhido.

**Quando usar:** Quando você quer enviar novas entradas em Go ([][]any) para o fim de uma lista de leads ou pedidos sem montar JSON manual nem correr risco de injeção de fórmulas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendRows(ctx context.Context, req AppendRowsRequest) (AppendRowsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `req.SpreadsheetID` | `string` | Não | Identificador da planilha de destino. |
| `req.Range` | `string` | Não | Intervalo A1 qualificado com a aba que localiza a tabela de destino (por exemplo, 'Vendas'!A:D). |
| `req.Rows` | `[][]any` | Não | Matriz bidimensional com as linhas a anexar; nil pula a célula e string vazia grava texto vazio. |
| `req.ValueInputOption` | `string` | Não | Define se os valores entram literais (ValueInputRaw, padrão seguro) ou interpretados como fórmulas e datas (ValueInputUserEntered). |
| `req.InsertDataOption` | `string` | Não | Controla se novas linhas são inseridas (InsertDataInsertRows) ou se células abaixo da tabela são sobrescritas (InsertDataOverwrite). Padrão: InsertDataInsertRows. |

**Retorno:** `(AppendRowsResult, error)`. AppendRowsResult contendo intervalo atualizado, contagem de linhas, colunas e células gravadas, além de LogID, Raw e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SpreadsheetID` | `string` | Identificador da planilha atualizada. |
| `TableRange` | `string` | Intervalo A1 da tabela na qual as novas linhas foram anexadas. |
| `UpdatedRange` | `string` | Intervalo A1 exato ocupado pelas células recém-anexadas. |
| `UpdatedRows` | `int` | Quantidade de linhas adicionadas pela operação. |
| `UpdatedColumns` | `int` | Quantidade de colunas preenchidas nas linhas anexadas. |
| `UpdatedCells` | `int` | Total de células efetivamente gravadas na anexação. |
| `LogID` | `string` | Identificador do log de execução no Composio para rastreamento e depuração. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta, preservado inclusive em caso de erro. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, err := client.AppendRows(ctx, sheets.AppendRowsRequest{
	SpreadsheetID: "planilha_exemplo_01",
	Range:         "'Leads'!A:C",
	Rows: [][]any{
		{"Ana Souza", "ana@example.com", "Qualificado"},
	},
})
if err != nil {
	return err
}
fmt.Println(res.UpdatedRange, res.UpdatedRows)
```

### Client.AppendValues

Anexa uma matriz JSON de valores ao final de uma tabela A1; pode sobrescrever células existentes abaixo da tabela se InsertDataOption for OVERWRITE.

**Quando usar:** Quando você precisa controlar opções avançadas da resposta do Google Planilhas (como renderização dos valores devolvidos) ao anexar dados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AppendValues(ctx context.Context, in AppendValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Range` | `string` | Sim | Intervalo em notação A1 usado para localizar a tabela lógica de destino. |
| `in.Values` | `[]json.RawMessage` | Sim | Lista de linhas ou colunas em JSON representando a matriz bidimensional a anexar. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha onde os valores serão anexados. |
| `in.MajorDimension` | `string` | Não | Indica se cada item da matriz representa uma linha (ROWS) ou uma coluna (COLUMNS). |
| `in.InsertDataOption` | `string` | Não | Define se a API insere novas linhas (INSERT_ROWS) ou sobrescreve células existentes abaixo da tabela (OVERWRITE). |
| `in.ValueInputOption` | `string` | Sim | Modo de interpretação dos valores enviados: RAW ou USER_ENTERED. |
| `in.IncludeValuesInResponse` | `*bool` | Não | Quando verdadeiro, devolve no retorno os valores efetivamente anexados. |
| `in.ResponseValueRenderOption` | `string` | Não | Modo de renderização dos valores quando incluídos na resposta. |
| `in.ResponseDateTimeRenderOption` | `string` | Não | Formato desejado para datas, horários e durações nos valores devolvidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados de atualização da anexação (e valores anexados se solicitado), a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.AppendValues(ctx, sheets.AppendValuesParams{
	SpreadsheetID:    "planilha_exemplo_01",
	Range:            "'Leads'!A:C",
	ValueInputOption: sheets.ValueInputRaw,
	InsertDataOption: sheets.InsertDataInsertRows,
	Values: []json.RawMessage{
		json.RawMessage(`["Ana Souza","ana@example.com","Ativo"]`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### Client.AutoResizeDimensions

Ajusta automaticamente a largura das colunas ou a altura das linhas para caber o conteúdo exibido.

**Quando usar:** Depois de preencher um relatório automatizado e evitar que textos longos fiquem cortados na visualização da aba.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AutoResizeDimensions(ctx context.Context, in AutoResizeDimensionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `*int64` | Não | Identificador numérico da aba a redimensionar, opcional quando o nome é informado. |
| `in.Dimension` | `string` | Sim | Eixo a ajustar automaticamente: ROWS ou COLUMNS. |
| `in.EndIndex` | `int64` | Sim | Índice final exclusivo (base zero) do intervalo de linhas ou colunas. |
| `in.SheetName` | `string` | Não | Nome da aba a redimensionar, opcional quando o identificador numérico é informado. |
| `in.StartIndex` | `int64` | Sim | Índice inicial inclusivo (base zero) do intervalo a redimensionar. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha que contém a aba. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando o redimensionamento das dimensões selecionadas, junto à resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.AutoResizeDimensions(ctx, sheets.AutoResizeDimensionsParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetName:     "Resumo",
	Dimension:     "COLUMNS",
	StartIndex:    0,
	EndIndex:      6,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BatchClearValues

Limpa os valores de vários intervalos A1 ou R1C1 em uma única chamada, mantendo a formatação das células.

**Quando usar:** Ao zerar múltiplas áreas de um modelo de fechamento mensal antes de iniciar um novo ciclo, sabendo que a limpeza não pode ser desfeita via API.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchClearValues(ctx context.Context, in BatchClearValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Ranges` | `[]json.RawMessage` | Sim | Lista de intervalos em notação A1 ou R1C1 (codificados como strings JSON) cujos valores serão apagados. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha a limpar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult listando os intervalos efetivamente limpos, acompanhado da resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.BatchClearValues(ctx, sheets.BatchClearValuesParams{
	SpreadsheetID: "planilha_exemplo_01",
	Ranges: []json.RawMessage{
		json.RawMessage(`"'Vendas'!A2:D50"`),
		json.RawMessage(`"'Custos'!A2:C30"`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.BatchClearValuesByDataFilter

Limpa os valores de todos os intervalos que corresponderem aos filtros de dados informados, mantendo a formatação.

**Quando usar:** Quando você identifica as áreas a limpar por filtros de grade ou metadados de desenvolvedor em vez de escrever endereços A1 fixos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchClearValuesByDataFilter(ctx context.Context, in BatchClearValuesByDataFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.DataFilters` | `[]json.RawMessage` | Sim | Lista de objetos DataFilter em JSON que definem quais intervalos terão os valores apagados. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha cujos intervalos serão limpos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os intervalos limpos a partir dos filtros enviados, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.BatchClearValuesByDataFilter(ctx, sheets.BatchClearValuesByDataFilterParams{
	SpreadsheetID: "planilha_exemplo_01",
	DataFilters: []json.RawMessage{
		json.RawMessage(`{"a1Range":"'Rascunho'!A2:D20"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.BatchGet

Lê os valores de vários intervalos A1 diferentes em uma única requisição.

**Quando usar:** Para buscar dados espalhados por abas distintas (como resumo, metas e despesas) economizando chamadas de rede.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchGet(ctx context.Context, in BatchGetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Ranges` | `[]json.RawMessage` | Não | Lista de intervalos em notação A1 que serão lidos. |
| `in.MajorDimension` | `string` | Não | Orientação da matriz devolvida: ROWS para linhas ou COLUMNS para colunas. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |
| `in.ValueRenderOption` | `string` | Não | Modo de apresentação dos valores lidos: FORMATTED_VALUE, UNFORMATTED_VALUE ou FORMULA. |
| `in.DateTimeRenderOption` | `string` | Não | Formato de retorno para datas, horas e durações. |
| `in.EmptyStringsFiltered` | `*bool` | Não | Indica se strings vazias devem ser removidas do resultado devolvido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o conjunto de blocos de valores correspondentes a cada intervalo pedido, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.BatchGet(ctx, sheets.BatchGetParams{
	SpreadsheetID:     "planilha_exemplo_01",
	ValueRenderOption: sheets.ValueRenderFormatted,
	Ranges: []json.RawMessage{
		json.RawMessage(`"'Resumo'!A1:C10"`),
		json.RawMessage(`"'Metas'!A1:B10"`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.BatchGetValuesByDataFilter

Lê valores de múltiplos intervalos selecionados por filtros de dados (como a1Range, gridRange ou developerMetadataLookup).

**Quando usar:** Quando a origem dos dados depende de coordenadas numéricas de grade ou metadados de desenvolvedor associados às células.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchGetValuesByDataFilter(ctx context.Context, in BatchGetValuesByDataFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.DataFilters` | `[]json.RawMessage` | Sim | Lista de objetos DataFilter em JSON indicando os intervalos ou metadados a ler. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha de origem. |
| `in.MajorDimension` | `string` | Não | Organização das matrizes retornadas: ROWS ou COLUMNS. |
| `in.ValueRenderOption` | `string` | Não | Forma como os valores aparecem na resposta: formatados, puros ou como fórmula. |
| `in.DateTimeRenderOption` | `string` | Não | Formato usado para serializar datas, horários e durações no retorno. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo os intervalos casados e seus respectivos valores, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.BatchGetValuesByDataFilter(ctx, sheets.BatchGetValuesByDataFilterParams{
	SpreadsheetID:     "planilha_exemplo_01",
	ValueRenderOption: sheets.ValueRenderUnformatted,
	DataFilters: []json.RawMessage{
		json.RawMessage(`{"a1Range":"'Vendas'!A1:D10"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.BatchUpdate

Sobrescreve células a partir de uma célula inicial usando a ferramenta legada de atualização em lote (marcada como obsoleta no Composio).

**Quando usar:** Apenas para manter integrações antigas que dependem da ferramenta legada; para código novo, prefira UpdateValues, UpdateValuesBatch ou UpdateRange.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchUpdate(ctx context.Context, in BatchUpdateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Values` | `[]json.RawMessage` | Sim | Matriz bidimensional em JSON na qual cada elemento interno representa uma linha de células. |
| `in.SheetName` | `string` | Sim | Nome exato da aba que receberá os valores. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha a atualizar. |
| `in.ValueInputOption` | `string` | Não | Define se o Google Planilhas grava o texto literal (RAW) ou interpreta fórmulas (USER_ENTERED). |
| `in.FirstCellLocation` | `string` | Não | Célula inicial em notação A1 sem prefixo de aba (por exemplo, A1 ou B2). |
| `in.IncludeValuesInResponse` | `*bool` | Não | Quando verdadeiro, devolve os valores gravados na resposta da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os detalhes da atualização gravada a partir da célula inicial, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.BatchUpdate(ctx, sheets.BatchUpdateParams{
	SpreadsheetID:     "planilha_exemplo_01",
	SheetName:         "Vendas",
	FirstCellLocation: "A2",
	ValueInputOption:  sheets.ValueInputRaw,
	Values: []json.RawMessage{
		json.RawMessage(`["Pedido 101","150.00"]`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BatchUpdateValuesByDataFilter

Sobrescreve valores em múltiplos intervalos localizados por filtros de dados em uma única chamada.

**Quando usar:** Quando você precisa atualizar vários blocos identificados por filtros de grade ou metadados de desenvolvedor sem montar intervalos A1 manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchUpdateValuesByDataFilter(ctx context.Context, in BatchUpdateValuesByDataFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Data` | `[]json.RawMessage` | Sim | Lista de objetos JSON associando cada DataFilter à matriz de novos valores. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha de destino. |
| `in.ValueInputOption` | `string` | Sim | Define se os dados enviados entram como texto literal (RAW) ou interpretados (USER_ENTERED). |
| `in.IncludeValuesInResponse` | `*bool` | Não | Quando verdadeiro, inclui na resposta os valores das células atualizadas. |
| `in.ResponseValueRenderOption` | `string` | Não | Modo de renderização dos valores incluídos na resposta. |
| `in.ResponseDateTimeRenderOption` | `string` | Não | Formato desejado para datas e horários nos valores devolvidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult informando o total de células e linhas modificadas por filtro, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.BatchUpdateValuesByDataFilter(ctx, sheets.BatchUpdateValuesByDataFilterParams{
	SpreadsheetID:    "planilha_exemplo_01",
	ValueInputOption: sheets.ValueInputRaw,
	Data: []json.RawMessage{
		json.RawMessage(`{"dataFilter":{"a1Range":"'Resumo'!B2"},"values":[["Concluído"]]}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ClearBasicFilter

Remove o filtro básico ativo de uma aba sem apagar os dados das células.

**Quando usar:** Antes de reordenar ou reprocessar uma aba que estava filtrada por outro usuário e precisa voltar a exibir todas as linhas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ClearBasicFilter(ctx context.Context, in ClearBasicFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `int64` | Sim | Identificador numérico da aba cujo filtro básico será removido. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para restringir os dados incluídos na resposta. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui dados das células no recurso devolvido. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, retorna o recurso atualizado da planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a remoção do filtro básico da aba, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.ClearBasicFilter(ctx, sheets.ClearBasicFilterParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetID:       0,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ClearValues

Limpa os valores de um intervalo A1, preservando cores, bordas e demais formatações das células.

**Quando usar:** Quando você quer esvaziar uma faixa de dados temporários antes de gravar uma nova carga, sabendo que a remoção não pode ser desfeita.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ClearValues(ctx context.Context, in ClearValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Range` | `string` | Sim | Intervalo em notação A1 cujos valores serão removidos (por exemplo, 'Vendas'!A2:E50). |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha que contém o intervalo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o intervalo efetivamente limpo na planilha, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.ClearValues(ctx, sheets.ClearValuesParams{
	SpreadsheetID: "planilha_exemplo_01",
	Range:         "'Importacao'!A2:F500",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CopySheetTo

Copia uma aba inteira (valores e formatação) para outra planilha do Google Planilhas.

**Quando usar:** Para duplicar um modelo de aba de uma planilha base para o arquivo de um cliente ou projeto novo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CopySheetTo(ctx context.Context, in CopySheetToParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `int64` | Sim | Identificador numérico da aba de origem a ser copiada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha onde a aba original está. |
| `in.DestinationSpreadsheetID` | `string` | Sim | Identificador da planilha que receberá a cópia da aba. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as propriedades da nova aba gerada na planilha de destino, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.CopySheetTo(ctx, sheets.CopySheetToParams{
	SpreadsheetID:            "planilha_modelo_01",
	SheetID:                  0,
	DestinationSpreadsheetID: "planilha_cliente_02",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Create

Cria uma nova planilha e, se cabeçalhos ou linhas iniciais forem informados, grava os dados a partir de A1 na primeira aba retornada pela API.

**Quando usar:** Quando você quer gerar um relatório ou exportação nova já pronta com cabeçalhos e linhas sem depender do nome fixo da primeira aba.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) Create(ctx context.Context, req CreateRequest) (CreateResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `req.Title` | `string` | Não | Nome dado à nova planilha no Google Drive. |
| `req.FolderID` | `string` | Não | Identificador da pasta do Google Drive onde a planilha será criada; tem prioridade sobre FolderName. |
| `req.FolderName` | `string` | Não | Nome da pasta do Google Drive usada quando FolderID não for informado. |
| `req.Headers` | `[]string` | Não | Lista opcional de títulos gravados na primeira linha da aba inicial. |
| `req.Rows` | `[][]any` | Não | Linhas de dados iniciais gravadas logo abaixo dos cabeçalhos. |
| `req.ValueInputOption` | `string` | Não | Modo de interpretação dos dados iniciais; usa ValueInputRaw por padrão. |

**Retorno:** `(CreateResult, error)`. CreateResult com SpreadsheetID, SpreadsheetURL, Title, SheetName, UpdatedRange, LogID e Raw (parcialmente preenchido se a escrita inicial falhar), mais erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SpreadsheetID` | `string` | Identificador único da planilha recém-criada. |
| `SpreadsheetURL` | `string` | Endereço web da nova planilha, quando informado na resposta. |
| `Title` | `string` | Título final confirmado pela API para a planilha criada. |
| `SheetName` | `string` | Nome real da primeira aba devolvido pelo Google Planilhas na criação. |
| `UpdatedRange` | `string` | Intervalo A1 efetivamente preenchido quando cabeçalhos ou linhas iniciais foram enviados. |
| `LogID` | `string` | Identificador do log de execução no Composio referente à criação da planilha. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela chamada de criação. |

**Erros para tratar:**

- `ErrCreateResultUncertain`: A chamada de criação terminou sem retornar o spreadsheet_id. Consulte o Google Drive antes de repetir para não gerar planilhas duplicadas.
- `ErrInitialDataNotWritten`: A planilha foi criada (CreateResult.SpreadsheetID está preenchido), mas a gravação de Headers ou Rows falhou ou faltou o nome da primeira aba. Grave os dados com UpdateRange usando o SpreadsheetID retornado.
- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, err := client.Create(ctx, sheets.CreateRequest{
	Title:   "Fechamento Janeiro",
	Headers: []string{"Cliente", "Email", "Valor"},
	Rows: [][]any{
		{"Ana Souza", "ana@example.com", 490.0},
	},
})
if err != nil {
	return err
}
fmt.Println(res.SpreadsheetID, res.UpdatedRange)
```

### Client.CreateChart

Cria um novo gráfico em uma aba a partir de um intervalo A1 de dados ou de uma especificação ChartSpec.

**Quando usar:** Para adicionar visualizações automáticas de barras, linhas ou pizza logo após gerar uma tabela de indicadores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateChart(ctx context.Context, in CreateChartParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Title` | `string` | Não | Título opcional exibido no topo do gráfico. |
| `in.SheetID` | `int64` | Sim | Identificador numérico da aba onde o gráfico será posicionado. |
| `in.Subtitle` | `string` | Não | Subtítulo opcional exibido abaixo do título do gráfico. |
| `in.ChartSpec` | `json.RawMessage` | Não | Especificação completa ChartSpec em JSON para controle avançado do gráfico. |
| `in.ChartType` | `string` | Sim | Tipo de gráfico a criar (por exemplo, BAR, LINE, COLUMN ou PIE). |
| `in.DataRange` | `string` | Sim | Intervalo contíguo em notação A1 com os dados que alimentam o gráfico. |
| `in.XAxisTitle` | `string` | Não | Rótulo opcional para o eixo horizontal. |
| `in.YAxisTitle` | `string` | Não | Rótulo opcional para o eixo vertical. |
| `in.BackgroundRed` | `*float64` | Não | Componente vermelho da cor de fundo do gráfico, entre 0.0 e 1.0. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha que receberá o gráfico. |
| `in.BackgroundBlue` | `*float64` | Não | Componente azul da cor de fundo do gráfico, entre 0.0 e 1.0. |
| `in.LegendPosition` | `string` | Não | Posição da legenda no gráfico (por exemplo, BOTTOM_LEGEND ou RIGHT_LEGEND). |
| `in.BackgroundGreen` | `*float64` | Não | Componente verde da cor de fundo do gráfico, entre 0.0 e 1.0. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados e o identificador numérico do gráfico criado, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.CreateChart(ctx, sheets.CreateChartParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetID:       0,
	ChartType:     "COLUMN",
	DataRange:     "'Resumo'!A1:B12",
	Title:         "Receita por mês",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.CreateColumn

Insere uma nova coluna em uma aba específica da planilha.

**Quando usar:** Quando uma tabela existente precisa ganhar uma nova coluna de status ou observação em uma posição definida.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateColumn(ctx context.Context, in CreateColumnParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `*int64` | Não | Identificador numérico da aba que receberá a coluna. |
| `in.SheetName` | `string` | Não | Nome da aba onde a coluna será criada, alternativa ao identificador numérico. |
| `in.InsertIndex` | `*int64` | Não | Posição base zero onde a nova coluna será inserida. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha alvo. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 que limitam os dados retornados na resposta. |
| `in.InheritFromBefore` | `*bool` | Não | Quando verdadeiro, copia a formatação e a largura da coluna imediatamente à esquerda. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui os dados de grade no recurso devolvido. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, devolve a planilha atualizada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a inserção da coluna (com dados da planilha se solicitados), a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
idx := int64(3)
res, _, err := client.CreateColumn(ctx, sheets.CreateColumnParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetName:     "Clientes",
	InsertIndex:   &idx,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateRow

Insere uma nova linha vazia em uma posição específica de uma aba.

**Quando usar:** Para abrir espaço no topo ou no meio de uma tabela deslocando as linhas seguintes para baixo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateRow(ctx context.Context, in CreateRowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `*int64` | Não | Identificador numérico da aba onde a linha será inserida. |
| `in.SheetName` | `string` | Não | Nome da aba de destino, alternativa ao identificador numérico. |
| `in.InsertIndex` | `*int64` | Não | Índice base zero no qual a nova linha será inserida. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Lista de intervalos A1 para restringir os dados incluídos na resposta. |
| `in.InheritFromBefore` | `*bool` | Não | Quando verdadeiro, herda o estilo da linha imediatamente acima do ponto de inserção. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui os dados de células no recurso devolvido. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, inclui o recurso completo da planilha na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a inserção da linha na aba, acompanhado da resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
idx := int64(1)
res, _, err := client.CreateRow(ctx, sheets.CreateRowParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetName:     "Clientes",
	InsertIndex:   &idx,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateSpreadsheet

Cria uma nova planilha vazia no Google Planilhas, opcionalmente dentro de uma pasta do Google Drive.

**Quando usar:** Quando você precisa apenas gerar o arquivo vazio e configurar abas ou dados em etapas separadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateSpreadsheet(ctx context.Context, in CreateSpreadsheetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Title` | `string` | Não | Título da nova planilha. |
| `in.FolderID` | `string` | Não | Identificador da pasta do Google Drive que receberá o arquivo. |
| `in.FolderName` | `string` | Não | Nome da pasta do Google Drive onde salvar a planilha quando FolderID não é passado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o JSON da nova planilha (incluindo spreadsheetId, URL e abas iniciais), a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.CreateSpreadsheet(ctx, sheets.CreateSpreadsheetParams{
	Title:      "Relatório Operacional",
	FolderName: "Relatorios",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.DeleteChart

Remove um gráfico existente da planilha pelo seu identificador numérico.

**Quando usar:** Ao remover um gráfico obsoleto de um painel automatizado antes de recriá-lo com outro intervalo ou formato.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteChart(ctx context.Context, in DeleteChartParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.ChartID` | `int64` | Sim | Identificador numérico único do gráfico (objectId ou chartId) a remover. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha onde o gráfico está. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a remoção permanente do gráfico, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.DeleteChart(ctx, sheets.DeleteChartParams{
	SpreadsheetID: "planilha_exemplo_01",
	ChartID:       123456789,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteDimension

Remove um intervalo de linhas ou colunas de uma aba, deslocando as células restantes.

**Quando usar:** Para remover linhas expiradas ou colunas desnecessárias de uma aba quando limpar apenas os valores não basta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteDimension(ctx context.Context, in DeleteDimensionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `*int64` | Não | Identificador numérico da aba afetada. |
| `in.Dimension` | `string` | Não | Eixo a excluir: ROWS para linhas ou COLUMNS para colunas. |
| `in.EndIndex` | `*int64` | Não | Índice final exclusivo (base zero) das linhas ou colunas a apagar. |
| `in.SheetName` | `string` | Não | Nome da aba onde as linhas ou colunas serão excluídas. |
| `in.StartIndex` | `*int64` | Não | Índice inicial inclusivo (base zero) das linhas ou colunas a apagar. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 que limitam quais trechos da planilha aparecem na resposta. |
| `in.DeleteDimensionRequest` | `json.RawMessage` | Não | Objeto JSON completo com a especificação nativa de exclusão de dimensão, quando usado diretamente. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui os dados da grade na planilha retornada. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, devolve a planilha atualizada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a exclusão das linhas ou colunas especificadas, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
startIdx := int64(1)
endIdx := int64(5)
res, _, err := client.DeleteDimension(ctx, sheets.DeleteDimensionParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetName:     "Arquivo",
	Dimension:     "ROWS",
	StartIndex:    &startIdx,
	EndIndex:      &endIdx,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteSheet

Remove uma aba inteira da planilha, incluindo seus dados, fórmulas e gráficos na versão atual.

**Quando usar:** Ao descartar uma aba temporária de importação ou um rascunho encerrado que não deve permanecer no arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteSheet(ctx context.Context, in DeleteSheetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `int64` | Sim | Identificador numérico da aba que será excluída permanentemente. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha que contém a aba. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para limitar o conteúdo devolvido na resposta. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui dados das células na resposta. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, devolve o recurso atualizado da planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a remoção permanente da aba, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.DeleteSheet(ctx, sheets.DeleteSheetParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetID:       987654,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ExecuteSQL

Executa uma instrução SQL completa (leitura ou escrita, podendo alterar ou apagar linhas) na planilha usando a ferramenta legada (marcada como obsoleta no Composio).

**Quando usar:** Apenas em fluxos legados que já usam comandos SQL de escrita; para consultas novas somente leitura, prefira QueryTable.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExecuteSQL(ctx context.Context, in ExecuteSQLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SQL` | `string` | Sim | Instrução SQL completa a executar sobre as abas da planilha. |
| `in.DryRun` | `*bool` | Não | Quando verdadeiro, simula comandos de escrita sem gravar alterações na planilha. |
| `in.DeleteMethod` | `string` | Não | Define como comandos DELETE agem: clear limpa os valores preservando as linhas, enquanto remove_rows apaga as linhas e desloca os dados para cima. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha alvo da instrução. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as linhas retornadas ou o resumo das alterações aplicadas pela instrução SQL, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
dryRun := true
res, _, err := client.ExecuteSQL(ctx, sheets.ExecuteSQLParams{
	SpreadsheetID: "planilha_exemplo_01",
	SQL:           "SELECT * FROM Vendas WHERE Status = 'Pago'",
	DryRun:        &dryRun,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ExportDriveFile

Exporta uma planilha nativa do Google Drive para formatos como XLSX, PDF, ODS, CSV, TSV ou HTML compactado.

**Quando usar:** Quando você precisa entregar a planilha inteira em Excel ou CSV para envio por e-mail, backup ou integração externa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExportDriveFile(ctx context.Context, in ExportDriveFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.FileID` | `string` | Sim | Identificador opaco do arquivo no Google Drive (não o título nem a URL). |
| `in.MIMEType` | `string` | Sim | Tipo MIME de destino aceito pelo Drive, como XLSX, ODS, PDF, HTML compactado, CSV ou TSV. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult trazendo a referência ou conteúdo do arquivo exportado no MIME solicitado, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.ExportDriveFile(ctx, sheets.ExportDriveFileParams{
	FileID:   "planilha_exemplo_01",
	MIMEType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ExportSheetAsPDF

Exporta uma aba específica em PDF com controle de orientação, margens, linhas de grade e ajuste à largura.

**Quando usar:** Para gerar um relatório pronto para impressão ou envio a clientes a partir de uma única aba da planilha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExportSheetAsPDF(ctx context.Context, in ExportSheetAsPDFParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Portrait` | `*bool` | Não | Quando verdadeiro, gera o PDF em modo retrato; quando falso, em modo paisagem. |
| `in.SheetID` | `int64` | Sim | Identificador numérico (gid) da aba a exportar. |
| `in.TopMargin` | `*float64` | Não | Margem superior da página PDF. |
| `in.LeftMargin` | `*float64` | Não | Margem esquerda da página PDF. |
| `in.FitToWidth` | `*bool` | Não | Quando verdadeiro, ajusta o conteúdo para caber na largura de uma página. |
| `in.PrintTitles` | `*bool` | Não | Define se o título da planilha é impresso no PDF. |
| `in.RightMargin` | `*float64` | Não | Margem direita da página PDF. |
| `in.BottomMargin` | `*float64` | Não | Margem inferior da página PDF. |
| `in.EndRowIndex` | `*int64` | Não | Índice final da linha incluída na área de impressão. |
| `in.ShowGridlines` | `*bool` | Não | Define se as linhas de grade aparecem no documento gerado. |
| `in.SpreadsheetID` | `string` | Sim | Identificador ou URL completa da planilha no Google Planilhas. |
| `in.ShowSheetName` | `*bool` | Não | Define se o nome da aba aparece impresso no PDF. |
| `in.StartRowIndex` | `*int64` | Não | Índice inicial da linha incluída na área de impressão. |
| `in.EndColumnIndex` | `*int64` | Não | Índice final da coluna incluída na área de impressão. |
| `in.RepeatFrozenRows` | `*bool` | Não | Quando verdadeiro, repete as linhas congeladas no topo de cada página. |
| `in.StartColumnIndex` | `*int64` | Não | Índice inicial da coluna incluída na área de impressão. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o PDF gerado (ou metadados de download retornados pela ferramenta), a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
portrait := false
fitWidth := true
res, _, err := client.ExportSheetAsPDF(ctx, sheets.ExportSheetAsPDFParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetID:       0,
	Portrait:      &portrait,
	FitToWidth:    &fitWidth,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FindReplace

Localiza e substitui ocorrências de texto ou expressão regular em uma aba, intervalo ou planilha inteira, sobrescrevendo o conteúdo das células encontradas.

**Quando usar:** Para padronizar nomes, corrigir códigos em massa ou atualizar referências repetidas sem ler e regravar linha por linha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindReplace(ctx context.Context, in FindReplaceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Find` | `string` | Sim | Texto ou expressão regular procurada nas células. |
| `in.Range` | `string` | Não | Intervalo em notação A1 que restringe onde a substituição ocorre. |
| `in.Replace` | `string` | Sim | Novo texto que substituirá cada ocorrência encontrada. |
| `in.SheetID` | `*int64` | Não | Identificador numérico da aba inteira onde buscar. |
| `in.AllSheets` | `*bool` | Não | Quando verdadeiro, aplica a busca e substituição em todas as abas da planilha. |
| `in.MatchCase` | `*bool` | Não | Quando verdadeiro, exige correspondência exata entre maiúsculas e minúsculas. |
| `in.SheetName` | `string` | Não | Nome da aba onde aplicar a busca e substituição. |
| `in.EndRowIndex` | `*int64` | Não | Índice final exclusivo (base zero) da linha quando a busca usa coordenadas de grade. |
| `in.RangeSheetID` | `*int64` | Não | Identificador numérico da aba usado junto às coordenadas de grade. |
| `in.SearchByRegex` | `*bool` | Não | Quando verdadeiro, interpreta o texto procurado como expressão regular. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha a alterar. |
| `in.StartRowIndex` | `*int64` | Não | Índice inicial inclusivo (base zero) da linha para busca por grade. |
| `in.EndColumnIndex` | `*int64` | Não | Índice final exclusivo (base zero) da coluna quando a busca usa coordenadas de grade. |
| `in.IncludeFormulas` | `*bool` | Não | Quando verdadeiro, procura e substitui também dentro de fórmulas. |
| `in.MatchEntireCell` | `*bool` | Não | Quando verdadeiro, substitui apenas células cujo conteúdo inteiro bate com o termo procurado. |
| `in.StartColumnIndex` | `*int64` | Não | Índice inicial inclusivo (base zero) da coluna para busca por grade. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a contagem de ocorrências, células e abas alteradas, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
allSheets := true
res, _, err := client.FindReplace(ctx, sheets.FindReplaceParams{
	SpreadsheetID: "planilha_exemplo_01",
	Find:          "Pendente",
	Replace:       "Em análise",
	AllSheets:     &allSheets,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FindWorksheetByTitle

Procura uma aba pelo título exato usando a ferramenta legada (marcada como obsoleta no Composio).

**Quando usar:** Em integrações antigas que ainda dependem dessa ação; para novos fluxos, prefira GetSheetNames ou GetSpreadsheetInfo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindWorksheetByTitle(ctx context.Context, in FindWorksheetByTitleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha inspecionada. |
| `in.WorksheetTitle` | `string` | Sim | Título exato da aba procurada, diferenciando maiúsculas e minúsculas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados da aba localizada pelo título, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.FindWorksheetByTitle(ctx, sheets.FindWorksheetByTitleParams{
	SpreadsheetID:  "planilha_exemplo_01",
	WorksheetTitle: "Vendas",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.FormatCell

Aplica formatação de texto, cores, bordas, alinhamento, quebra de linha e formato numérico a um intervalo de células.

**Quando usar:** Para destacar cabeçalhos em negrito, colorir status ou aplicar máscara de moeda em colunas financeiras após gravar valores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FormatCell(ctx context.Context, in FormatCellParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Red` | `*float64` | Não | Componente vermelho da cor de fundo entre 0.0 e 1.0. |
| `in.Blue` | `*float64` | Não | Componente azul da cor de fundo entre 0.0 e 1.0. |
| `in.Bold` | `*bool` | Não | Ativa ou remove negrito no texto da célula. |
| `in.Green` | `*float64` | Não | Componente verde da cor de fundo entre 0.0 e 1.0. |
| `in.Range` | `string` | Não | Intervalo em notação A1 recomendado para selecionar as células a formatar. |
| `in.Italic` | `*bool` | Não | Ativa ou remove itálico no texto. |
| `in.FontSize` | `*int64` | Não | Tamanho da fonte em pontos. |
| `in.TextLink` | `string` | Não | Endereço de hiperlink aplicado ao texto da célula. |
| `in.Underline` | `*bool` | Não | Ativa ou remove sublinhado no texto. |
| `in.SheetName` | `string` | Não | Nome da aba onde estão as células formatadas. |
| `in.TextColor` | `string` | Não | Cor do texto em hexadecimal de seis dígitos. |
| `in.FontFamily` | `string` | Não | Família tipográfica aplicada ao texto (por exemplo, Inter ou Arial). |
| `in.PaddingTop` | `*int64` | Não | Espaçamento interno superior da célula em pixels. |
| `in.BorderColor` | `string` | Não | Cor da borda em hexadecimal de seis dígitos. |
| `in.BorderStyle` | `string` | Não | Estilo de traço da borda aceito pelo Google Planilhas (como SOLID, DASHED ou DOTTED). |
| `in.PaddingLeft` | `*int64` | Não | Espaçamento interno esquerdo da célula em pixels. |
| `in.WorksheetID` | `*int64` | Não | Identificador numérico da aba, alternativa ao nome. |
| `in.EndRowIndex` | `*int64` | Não | Índice final exclusivo (base zero) da linha ao formatar por coordenadas. |
| `in.PaddingRight` | `*int64` | Não | Espaçamento interno direito da célula em pixels. |
| `in.Strikethrough` | `*bool` | Não | Ativa ou remove texto tachado. |
| `in.WrapStrategy` | `string` | Não | Regra de quebra de linha dentro da célula (OVERFLOW_CELL, CLIP ou WRAP). |
| `in.PaddingBottom` | `*int64` | Não | Espaçamento interno inferior da célula em pixels. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha a formatar. |
| `in.TextDirection` | `string` | Não | Direção de leitura do texto na célula (LEFT_TO_RIGHT ou RIGHT_TO_LEFT). |
| `in.StartRowIndex` | `*int64` | Não | Índice inicial inclusivo (base zero) da linha ao formatar por coordenadas. |
| `in.BackgroundAlpha` | `*float64` | Não | Opacidade da cor de fundo entre 0.0 (transparente) e 1.0 (opaco). |
| `in.BackgroundColor` | `string` | Não | Cor de fundo da célula em hexadecimal de seis dígitos. |
| `in.EndColumnIndex` | `*int64` | Não | Índice final exclusivo (base zero) da coluna ao formatar por coordenadas. |
| `in.NumberFormatType` | `string` | Não | Categoria de formato numérico exibido ao usuário (NUMBER, CURRENCY, DATE, PERCENT e similares). |
| `in.StartColumnIndex` | `*int64` | Não | Índice inicial inclusivo (base zero) da coluna ao formatar por coordenadas. |
| `in.VerticalAlignment` | `string` | Não | Alinhamento vertical do conteúdo na célula (TOP, MIDDLE ou BOTTOM). |
| `in.TextRotationAngle` | `*int64` | Não | Ângulo de rotação do texto entre -90 e 90 graus. |
| `in.HorizontalAlignment` | `string` | Não | Alinhamento horizontal do conteúdo (LEFT, CENTER ou RIGHT). |
| `in.NumberFormatPattern` | `string` | Não | Máscara opcional de formatação numérica ou de data (por exemplo, #,##0.00). |
| `in.HyperlinkDisplayType` | `string` | Não | Define se links aparecem vinculados ao texto ou em texto simples. |
| `in.TextRotationVertical` | `*bool` | Não | Quando verdadeiro, orienta o texto na vertical de cima para baixo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a formatação aplicada às células selecionadas, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
bold := true
res, _, err := client.FormatCell(ctx, sheets.FormatCellParams{
	SpreadsheetID:   "planilha_exemplo_01",
	SheetName:       "Vendas",
	Range:           "A1:D1",
	Bold:            &bold,
	BackgroundColor: "1F2937",
	TextColor:       "FFFFFF",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetBatchValues

Lê valores de múltiplos intervalos A1 ou R1C1 usando a ferramenta legada (marcada como obsoleta no Composio).

**Quando usar:** Para compatibilidade com código antigo; em implementações novas, prefira BatchGet.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetBatchValues(ctx context.Context, in GetBatchValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Ranges` | `[]json.RawMessage` | Sim | Lista de intervalos em notação A1 ou R1C1 a consultar. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |
| `in.MajorDimension` | `string` | Não | Organização das matrizes devolvidas: ROWS ou COLUMNS. |
| `in.ValueRenderOption` | `string` | Não | Modo de renderização dos valores devolvidos. |
| `in.DateTimeRenderOption` | `string` | Não | Modo de representação de datas, horas e durações na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as matrizes de valores de cada intervalo pedido, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.GetBatchValues(ctx, sheets.GetBatchValuesParams{
	SpreadsheetID: "planilha_exemplo_01",
	Ranges: []json.RawMessage{
		json.RawMessage(`"'Vendas'!A1:C20"`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetConditionalFormatRules

Consulta as regras de formatação condicional configuradas na planilha ou em uma aba específica.

**Quando usar:** Antes de alterar ou remover uma regra existente, para descobrir o índice exato e a definição atual de cada regra.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetConditionalFormatRules(ctx context.Context, in GetConditionalFormatRulesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `*int64` | Não | Filtra as regras apenas para a aba com este identificador numérico. |
| `in.SheetTitle` | `string` | Não | Filtra as regras apenas para a aba com este nome exato. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha inspecionada. |
| `in.ExcludeTablesInBandedRanges` | `*bool` | Não | Quando verdadeiro, omite tabelas dentro de intervalos com cores alternadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista de regras de formatação condicional encontradas, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.GetConditionalFormatRules(ctx, sheets.GetConditionalFormatRulesParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetTitle:    "Vendas",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetDataValidationRules

Lê as regras de validação de dados (como listas suspensas e restrições numéricas) configuradas na planilha.

**Quando usar:** Para auditar quais valores permitidos estão ativos em uma coluna antes de importar dados ou alterar a validação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDataValidationRules(ctx context.Context, in GetDataValidationRulesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Ranges` | `[]json.RawMessage` | Não | Lista opcional de intervalos A1 para restringir a varredura. |
| `in.SheetID` | `*int64` | Não | Identificador numérico opcional para filtrar por uma aba. |
| `in.SheetTitle` | `string` | Não | Nome opcional para filtrar por uma aba específica. |
| `in.IncludeEmpty` | `*bool` | Não | Quando verdadeiro, inclui na saída células sem validação configurada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as regras de validação encontradas nos intervalos ou abas filtradas, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.GetDataValidationRules(ctx, sheets.GetDataValidationRulesParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetTitle:    "Pedidos",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetDriveFileMetadata

Consulta metadados de um arquivo no Google Drive, como nome, tipo MIME, data de modificação e permissões.

**Quando usar:** Para verificar quando uma planilha foi modificada pela última vez ou conferir seu proprietário antes de iniciar uma sincronização.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDriveFileMetadata(ctx context.Context, in GetDriveFileMetadataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Fields` | `string` | Não | Máscara de campos do Google Drive para resposta parcial (por exemplo, id,name,mimeType,modifiedTime). |
| `in.FileID` | `string` | Sim | Identificador opaco do arquivo no Google Drive. |
| `in.IncludeLabels` | `string` | Não | Identificadores de rótulos do Drive separados por vírgula a incluir em labelInfo. |
| `in.SupportsAllDrives` | `*bool` | Não | Indica que o chamador trabalha tanto com Meu Drive quanto com drives compartilhados. |
| `in.IncludePermissionsForView` | `string` | Não | Informe published para incluir permissões da visualização publicada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o objeto JSON de metadados do arquivo no Google Drive, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.GetDriveFileMetadata(ctx, sheets.GetDriveFileMetadataParams{
	FileID: "planilha_exemplo_01",
	Fields: "id,name,mimeType,modifiedTime",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetSheetNames

Lista os nomes das abas presentes em uma planilha, com opção de ignorar abas ocultas.

**Quando usar:** Para descobrir o nome real da primeira aba ou listar todas as guias visíveis antes de montar intervalos A1.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSheetNames(ctx context.Context, in GetSheetNamesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.ExcludeHidden` | `*bool` | Não | Quando verdadeiro, oculta da listagem as abas marcadas como escondidas. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo a lista de nomes das abas da planilha, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
excludeHidden := true
res, _, err := client.GetSheetNames(ctx, sheets.GetSheetNamesParams{
	SpreadsheetID: "planilha_exemplo_01",
	ExcludeHidden: &excludeHidden,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetSpreadsheetByDataFilter

Recupera metadados e dados opcionais de uma planilha filtrados por critérios DataFilter.

**Quando usar:** Quando você quer obter propriedades e células apenas dos trechos que casam com filtros de grade ou metadados de desenvolvedor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSpreadsheetByDataFilter(ctx context.Context, in GetSpreadsheetByDataFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.DataFilters` | `[]json.RawMessage` | Não | Lista de filtros DataFilter em JSON para selecionar intervalos ou metadados. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |
| `in.IncludeGridData` | `*bool` | Não | Quando verdadeiro, retorna também o conteúdo das células selecionadas. |
| `in.ExcludeTablesInBandedRanges` | `*bool` | Não | Quando verdadeiro, exclui tabelas presentes em intervalos alternados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o recorte do recurso da planilha selecionado pelos filtros, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
includeGrid := true
res, _, err := client.GetSpreadsheetByDataFilter(ctx, sheets.GetSpreadsheetByDataFilterParams{
	SpreadsheetID:   "planilha_exemplo_01",
	IncludeGridData: &includeGrid,
	DataFilters: []json.RawMessage{
		json.RawMessage(`{"a1Range":"'Resumo'!A1:D10"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetSpreadsheetInfo

Obtém metadados gerais da planilha, lista de abas com seus sheetIds e, opcionalmente, os dados de grade.

**Quando usar:** Para descobrir o sheetId numérico de uma aba, conferir fuso horário e localidade ou inspecionar a estrutura completa do arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSpreadsheetInfo(ctx context.Context, in GetSpreadsheetInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Fields` | `string` | Não | Máscara opcional de campos no formato do Google para limitar o tamanho da resposta. |
| `in.Ranges` | `[]json.RawMessage` | Não | Lista opcional de intervalos A1 para restringir os dados de grade retornados. |
| `in.SpreadsheetID` | `string` | Não | Identificador ou URL completa da planilha. |
| `in.IncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui valores e formatação das células; ignorado se Fields for preenchido. |
| `in.ExcludeTablesInBandedRanges` | `*bool` | Não | Quando verdadeiro, omite tabelas dentro de intervalos com faixas alternadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados da planilha e de suas abas (conforme máscara Fields ou IncludeGridData), a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.GetSpreadsheetInfo(ctx, sheets.GetSpreadsheetInfoParams{
	SpreadsheetID: "planilha_exemplo_01",
	Fields:        "properties.title,sheets.properties(sheetId,title)",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetTableSchema

Infere nomes e tipos de colunas de uma tabela na planilha usando a ferramenta legada (marcada como obsoleta no Composio).

**Quando usar:** Em fluxos legados que combinam detecção automática de tabelas com inspeção de esquema antes de rodar consultas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetTableSchema(ctx context.Context, in GetTableSchemaParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetName` | `string` | Não | Nome da aba usado para desambiguar tabelas com o mesmo nome em abas diferentes. |
| `in.TableName` | `string` | Sim | Nome da tabela devolvido por ListTables ou título visível da aba. |
| `in.SampleSize` | `*int64` | Não | Quantidade de linhas amostradas para inferir os tipos das colunas. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as colunas detectadas e seus tipos inferidos a partir da amostra, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
sample := int64(25)
res, _, err := client.GetTableSchema(ctx, sheets.GetTableSchemaParams{
	SpreadsheetID: "planilha_exemplo_01",
	TableName:     "Vendas",
	SampleSize:    &sample,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.GetValues

Lê os valores de um intervalo A1 ou R1C1 diretamente, com suporte a renderização configurável e paginação por faixa de linhas.

**Quando usar:** Quando você precisa do payload bruto da API, quer ler fórmulas ou deseja paginar intervalos muito grandes com StartRow, EndRow e NextPageToken.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetValues(ctx context.Context, in GetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Range` | `string` | Sim | Intervalo em notação A1 ou R1C1 a ser lido. |
| `in.EndRow` | `*int64` | Não | Número da linha final inclusiva (base um) para leitura fatiada. |
| `in.StartRow` | `*int64` | Não | Número da linha inicial inclusiva (base um) para leitura fatiada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |
| `in.MajorDimension` | `string` | Não | Organização das listas devolvidas: ROWS ou COLUMNS. |
| `in.NextPageToken` | `string` | Não | Token de continuação devolvido por uma leitura anterior com limite de tamanho. |
| `in.MaxResponseBytes` | `*int64` | Não | Tamanho máximo em bytes para o resultado serializado da chamada. |
| `in.ValueRenderOption` | `string` | Não | Modo de exibição dos valores: FORMATTED_VALUE, UNFORMATTED_VALUE ou FORMULA. |
| `in.DateTimeRenderOption` | `string` | Não | Define como datas, horas e durações são serializadas na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o objeto ValueRange (intervalo resolvido, dimensão e matriz de valores), a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.GetValues(ctx, sheets.GetValuesParams{
	SpreadsheetID:     "planilha_exemplo_01",
	Range:             "'Vendas'!A1:E50",
	ValueRenderOption: sheets.ValueRenderFormatted,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.InsertDimension

Insere um bloco de linhas ou colunas em uma posição escolhida da aba, usando a especificação nativa em JSON.

**Quando usar:** Quando você precisa inserir múltiplas linhas ou colunas de uma só vez controlando herança de estilo em uma única chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertDimension(ctx context.Context, in InsertDimensionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para limitar o conteúdo devolvido na resposta. |
| `in.InsertDimension` | `json.RawMessage` | Sim | Objeto JSON com a definição do eixo, índices de inserção e herança de formatação. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui os dados de grade na planilha retornada. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, inclui o recurso atualizado da planilha na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a inserção do bloco de dimensões, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.InsertDimension(ctx, sheets.InsertDimensionParams{
	SpreadsheetID:   "planilha_exemplo_01",
	InsertDimension: json.RawMessage(`{"range":{"sheetId":0,"dimension":"ROWS","startIndex":1,"endIndex":4},"inheritFromBefore":true}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListCharts

Lista os gráficos existentes em uma planilha, com filtros opcionais por aba ou identificador do gráfico.

**Quando usar:** Para descobrir o ChartID e a especificação atual de um gráfico antes de movê-lo, atualizá-lo ou excluí-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCharts(ctx context.Context, in ListChartsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.ChartID` | `*int64` | Não | Filtra a busca para devolver apenas o gráfico com este identificador numérico. |
| `in.SheetID` | `*int64` | Não | Restringe a listagem aos gráficos de uma única aba pelo seu identificador numérico. |
| `in.IncludeSpec` | `*bool` | Não | Quando verdadeiro, retorna a especificação completa ChartSpec de cada gráfico. |
| `in.SpreadsheetID` | `string` | Sim | Identificador ou URL completa da planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista de gráficos encontrados (e seus ChartSpec quando IncludeSpec for verdadeiro), a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
includeSpec := true
res, _, err := client.ListCharts(ctx, sheets.ListChartsParams{
	SpreadsheetID: "planilha_exemplo_01",
	IncludeSpec:   &includeSpec,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListDriveChanges

Lista alterações incrementais de arquivos no Google Drive a partir de um token de página.

**Quando usar:** Para sincronizar planilhas modificadas recentemente sem precisar varrer todo o Google Drive a cada ciclo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListDriveChanges(ctx context.Context, in ListDriveChangesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Spaces` | `string` | Não | Espaços do Drive consultados, separados por vírgula (por exemplo, drive). |
| `in.DriveID` | `string` | Não | Identificador do drive compartilhado cujo histórico de alterações será lido. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de alterações devolvidas por página. |
| `in.PageToken` | `string` | Não | Token de página obtido da chamada anterior ou do ponto inicial de leitura do Drive. |
| `in.IncludeLabels` | `string` | Não | Lista de IDs de rótulos separados por vírgula a incluir nos arquivos alterados. |
| `in.IncludeRemoved` | `*bool` | Não | Quando verdadeiro, inclui registros de exclusão ou perda de acesso. |
| `in.SupportsAllDrives` | `*bool` | Não | Declara suporte a itens do Meu Drive e de drives compartilhados. |
| `in.RestrictToMyDrive` | `*bool` | Não | Quando verdadeiro, restringe o feed apenas à hierarquia do Meu Drive. |
| `in.IncludeCorpusRemovals` | `*bool` | Não | Quando verdadeiro, inclui arquivos removidos do escopo atual mesmo que continuem acessíveis. |
| `in.IncludePermissionsForView` | `string` | Não | Informe published para incluir permissões da visualização publicada. |
| `in.IncludeItemsFromAllDrives` | `*bool` | Não | Quando verdadeiro, inclui alterações tanto do Meu Drive quanto de drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as mudanças da página atual e o próximo token de continuação, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
pageSize := int64(50)
res, _, err := client.ListDriveChanges(ctx, sheets.ListDriveChangesParams{
	PageToken: "1",
	PageSize:  &pageSize,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ListTables

Detecta blocos tabulares estruturados dentro da planilha usando a ferramenta legada (marcada como obsoleta no Composio).

**Quando usar:** Em automações antigas que precisam localizar tabelas soltas em abas antes de chamar GetTableSchema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTables(ctx context.Context, in ListTablesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.MinRows` | `*int64` | Não | Número mínimo de linhas de dados exigido para reconhecer uma tabela. |
| `in.MinColumns` | `*int64` | Não | Número mínimo de colunas exigido para reconhecer um bloco como tabela. |
| `in.MinConfidence` | `*float64` | Não | Pontuação mínima de confiança entre 0.0 e 1.0 para aceitar a detecção. |
| `in.SpreadsheetID` | `string` | Sim | Identificador real da planilha analisada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as tabelas identificadas e seus respectivos intervalos e pontuações, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
minRows := int64(2)
res, _, err := client.ListTables(ctx, sheets.ListTablesParams{
	SpreadsheetID: "planilha_exemplo_01",
	MinRows:       &minRows,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.LookupRow

Procura a linha em que alguma célula corresponde exatamente ao texto informado.

**Quando usar:** Para encontrar rapidamente o cadastro de um cliente pelo e-mail ou código de pedido sem carregar toda a aba em memória.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) LookupRow(ctx context.Context, in LookupRowParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Query` | `string` | Sim | Texto exato procurado no conteúdo inteiro de uma célula da linha. |
| `in.Range` | `string` | Não | Intervalo A1 opcional para limitar onde a busca acontece. |
| `in.CaseSensitive` | `*bool` | Não | Quando verdadeiro, exige correspondência exata de maiúsculas e minúsculas. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha pesquisada. |
| `in.ValueRenderOption` | `string` | Não | Modo de renderização das células da linha devolvida. |
| `in.NormalizeWhitespace` | `*bool` | Não | Quando verdadeiro, remove espaços extras no início e no fim das células antes de comparar. |
| `in.DateTimeRenderOption` | `string` | Não | Formato de retorno de datas e horas na linha encontrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a linha localizada e seus valores renderizados, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.LookupRow(ctx, sheets.LookupRowParams{
	SpreadsheetID: "planilha_exemplo_01",
	Range:         "'Clientes'!A:E",
	Query:         "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.MoveChart

Reposiciona ou redimensiona um gráfico existente, podendo movê-lo para outra célula âncora, outra aba ou uma nova aba.

**Quando usar:** Para organizar um painel sem sobrepor tabelas após adicionar novas colunas ou mover o gráfico para uma aba dedicada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveChart(ctx context.Context, in MoveChartParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.ChartID` | `int64` | Sim | Identificador numérico do gráfico a reposicionar. |
| `in.NewSheet` | `*bool` | Não | Quando verdadeiro, move o gráfico para uma nova aba dedicada. |
| `in.WidthPixels` | `*int64` | Não | Nova largura do gráfico em pixels. |
| `in.HeightPixels` | `*int64` | Não | Nova altura do gráfico em pixels. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha que contém o gráfico. |
| `in.AnchorSheetID` | `*int64` | Não | Identificador numérico da aba usada como âncora para posicionamento em sobreposição. |
| `in.OffsetXPixels` | `*int64` | Não | Deslocamento horizontal em pixels a partir da célula âncora. |
| `in.OffsetYPixels` | `*int64` | Não | Deslocamento vertical em pixels a partir da célula âncora. |
| `in.TargetSheetID` | `*int64` | Não | Identificador numérico de uma aba existente de destino para o gráfico. |
| `in.AnchorRowIndex` | `*int64` | Não | Índice base zero da linha onde o gráfico será ancorado em sobreposição. |
| `in.AnchorColumnIndex` | `*int64` | Não | Índice base zero da coluna onde o gráfico será ancorado em sobreposição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a nova posição ou dimensão do gráfico, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
sheetID := int64(0)
row := int64(1)
col := int64(6)
res, _, err := client.MoveChart(ctx, sheets.MoveChartParams{
	SpreadsheetID:     "planilha_exemplo_01",
	ChartID:           123456789,
	AnchorSheetID:     &sheetID,
	AnchorRowIndex:    &row,
	AnchorColumnIndex: &col,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MoveSpreadsheetToFolder

Move uma planilha existente para outra pasta do Google Drive.

**Quando usar:** Para arquivar uma planilha concluída ou transferi-la da raiz do Drive para a pasta de um cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveSpreadsheetToFolder(ctx context.Context, in MoveSpreadsheetToFolderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha que será movida. |
| `in.DestinationFolderID` | `string` | Sim | Identificador da pasta de destino que passará a conter a planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a pasta de destino atualizada no Drive, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.MoveSpreadsheetToFolder(ctx, sheets.MoveSpreadsheetToFolderParams{
	SpreadsheetID:       "planilha_exemplo_01",
	DestinationFolderID: "pasta_exemplo_02",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.MutateConditionalFormatRules

Adiciona, substitui, reordena ou exclui regras de formatação condicional em uma aba.

**Quando usar:** Para destacar automaticamente valores negativos, prazos vencidos ou metas atingidas em uma planilha gerada pelo sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MutateConditionalFormatRules(ctx context.Context, in MutateConditionalFormatRulesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Rule` | `json.RawMessage` | Não | Definição JSON da regra de formatação condicional usada em ADD ou UPDATE. |
| `in.Index` | `*int64` | Não | Posição base zero da regra alvo na lista da aba. |
| `in.SheetID` | `int64` | Sim | Identificador numérico da aba que terá a regra modificada. |
| `in.NewIndex` | `*int64` | Não | Nova posição base zero usada quando a operação é MOVE. |
| `in.Operation` | `string` | Sim | Ação desejada sobre as regras: ADD, UPDATE, DELETE ou MOVE. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a alteração na lista de regras condicionais da aba, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
idx := int64(0)
res, _, err := client.MutateConditionalFormatRules(ctx, sheets.MutateConditionalFormatRulesParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetID:       0,
	Operation:     "DELETE",
	Index:         &idx,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.QueryTable

Executa uma consulta SQL SELECT somente leitura sobre os dados de uma planilha.

**Quando usar:** Para filtrar, agrupar ou ordenar linhas com sintaxe SQL diretamente na planilha sem baixar todas as células para filtrar em Go.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) QueryTable(ctx context.Context, in QueryTableParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SQL` | `string` | Sim | Consulta SQL SELECT a executar sobre as abas da planilha. |
| `in.SpreadsheetID` | `string` | Sim | Identificador de uma planilha nativa do Google Planilhas. |
| `in.IncludeFormulas` | `*bool` | Não | Quando verdadeiro, devolve o texto das fórmulas em vez dos valores calculados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as linhas resultantes da consulta SQL SELECT, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.QueryTable(ctx, sheets.QueryTableParams{
	SpreadsheetID: "planilha_exemplo_01",
	SQL:           "SELECT Cliente, Valor FROM Vendas WHERE Valor > 100",
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.ReadRows

Lê um intervalo A1 pelo atalho de alto nível e devolve cada linha a partir da segunda mapeada pelo nome da coluna na primeira linha.

**Quando usar:** Para consumir planilhas tabulares em Go acessando colunas pelo nome do cabeçalho sem lidar manualmente com índices ou conversão de números grandes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReadRows(ctx context.Context, req ReadRowsRequest) (ReadRowsResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `req.SpreadsheetID` | `string` | Não | Identificador da planilha consultada. |
| `req.Range` | `string` | Não | Intervalo em notação A1 a ler (por exemplo, 'Vendas'!A1:E100). |
| `req.ValueRenderOption` | `string` | Não | Modo de renderização das células; assume ValueRenderFormatted quando omitido. |

**Retorno:** `(ReadRowsResult, error)`. ReadRowsResult com Headers normalizados, Rows em mapa por cabeçalho, matriz Values, Range, LogID e Raw, mais eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Range` | `string` | Intervalo A1 efetivamente resolvido pelo Google Planilhas. |
| `Headers` | `[]string` | Nomes únicos das colunas extraídos da primeira linha; colunas vazias viram col_N e repetidas recebem sufixo numérico. |
| `Rows` | `[]map[string]string` | Lista de mapas a partir da segunda linha, associando cada nome de cabeçalho ao texto exato da célula. |
| `Values` | `[][]any` | Matriz bidimensional decodificada preservando números como json.Number para evitar perda de precisão. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta, útil para diagnóstico mesmo quando ocorre erro. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A ferramenta devolveu um payload que não corresponde a um objeto de valores do Google Planilhas. Inspecione ReadRowsResult.LogID e ReadRowsResult.Raw antes de reprocessar.
- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, err := client.ReadRows(ctx, sheets.ReadRowsRequest{
	SpreadsheetID: "planilha_exemplo_01",
	Range:         "'Vendas'!A1:E50",
})
if err != nil {
	return err
}
fmt.Println(res.Headers, len(res.Rows))
```

### Client.SearchDeveloperMetadata

Busca metadados de desenvolvedor gravados em células, linhas, colunas, abas ou na própria planilha.

**Quando usar:** Quando sua integração marca linhas ou abas com chaves internas e precisa reencontrá-las mesmo após renomeações ou movimentações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchDeveloperMetadata(ctx context.Context, in SearchDeveloperMetadataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.DataFilters` | `[]json.RawMessage` | Sim | Lista de filtros DataFilter em JSON descrevendo quais metadados recuperar. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as entradas de DeveloperMetadata compatíveis com os filtros enviados, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.SearchDeveloperMetadata(ctx, sheets.SearchDeveloperMetadataParams{
	SpreadsheetID: "planilha_exemplo_01",
	DataFilters: []json.RawMessage{
		json.RawMessage(`{"developerMetadataLookup":{"metadataKey":"origem_erp"}}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SearchSpreadsheets

Pesquisa planilhas no Google Drive por nome, conteúdo, datas, estrela ou compartilhamento.

**Quando usar:** Quando o usuário informa apenas parte do nome da planilha e seu sistema precisa descobrir o SpreadsheetID correspondente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchSpreadsheets(ctx context.Context, in SearchSpreadsheetsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Query` | `string` | Não | Termo ou expressão de busca aplicada às planilhas. |
| `in.OrderBy` | `string` | Não | Critério de ordenação dos resultados, podendo combinar campos separados por vírgula. |
| `in.PageToken` | `string` | Não | Token para buscar a próxima página de resultados. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de planilhas retornadas na página. |
| `in.SearchType` | `string` | Não | Modo de pesquisa: name busca no início do nome do arquivo e content pesquisa no texto completo. |
| `in.StarredOnly` | `*bool` | Não | Quando verdadeiro, retorna somente planilhas marcadas com estrela. |
| `in.CreatedAfter` | `string` | Não | Retorna apenas planilhas criadas após esta data. |
| `in.ModifiedAfter` | `string` | Não | Retorna apenas planilhas modificadas após esta data. |
| `in.SharedWithMe` | `*bool` | Não | Quando verdadeiro, limita a busca a planilhas compartilhadas com o usuário conectado. |
| `in.IncludeTrashed` | `*bool` | Não | Quando verdadeiro, inclui planilhas que estão na lixeira. |
| `in.IncludeSharedDrives` | `*bool` | Não | Quando verdadeiro, inclui planilhas armazenadas em drives compartilhados acessíveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a página de planilhas encontradas (IDs, nomes e metadados) e token para próxima página, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
maxResults := int64(20)
res, _, err := client.SearchSpreadsheets(ctx, sheets.SearchSpreadsheetsParams{
	Query:      "Vendas 2027",
	SearchType: "name",
	MaxResults: &maxResults,
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SetBasicFilter

Ativa ou substitui o filtro básico de uma aba com os critérios e ordenação informados.

**Quando usar:** Para deixar uma planilha entregue ao time já filtrada por período, responsável ou status ativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetBasicFilter(ctx context.Context, in SetBasicFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Filter` | `json.RawMessage` | Sim | Objeto JSON BasicFilter definindo intervalo, critérios e ordenação do filtro. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para restringir os dados incluídos na resposta. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui dados das células no recurso devolvido. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, inclui o recurso atualizado da planilha na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a aplicação do filtro básico na aba, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.SetBasicFilter(ctx, sheets.SetBasicFilterParams{
	SpreadsheetID: "planilha_exemplo_01",
	Filter:        json.RawMessage(`{"range":{"sheetId":0,"startRowIndex":0,"endRowIndex":100,"startColumnIndex":0,"endColumnIndex":5}}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SetDataValidationRule

Aplica ou remove uma regra de validação de dados (como lista suspensa, faixa numérica ou fórmula) em um intervalo de células.

**Quando usar:** Para restringir o preenchimento humano em colunas de status ou categoria e evitar erros de digitação na planilha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SetDataValidationRule(ctx context.Context, in SetDataValidationRuleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Mode` | `string` | Sim | Modo da operação: SET aplica a regra e CLEAR remove qualquer validação existente no intervalo. |
| `in.Strict` | `*bool` | Não | Quando verdadeiro, bloqueia entradas inválidas; quando falso, exibe apenas um aviso. |
| `in.Values` | `[]json.RawMessage` | Não | Lista JSON de opções fixas permitidas em listas suspensas. |
| `in.Formula` | `string` | Não | Fórmula personalizada usada quando a validação depende de uma expressão. |
| `in.SheetID` | `int64` | Sim | Identificador numérico da aba alvo. |
| `in.EndRowIndex` | `int64` | Sim | Índice final exclusivo (base zero) da linha do intervalo validado. |
| `in.InputMessage` | `string` | Não | Mensagem de orientação exibida quando a pessoa seleciona a célula. |
| `in.ShowCustomUi` | `*bool` | Não | Quando verdadeiro, exibe lista suspensa na célula para escolhas pré-definidas. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.SourceRangeA1` | `string` | Não | Intervalo A1 de origem quando os valores permitidos vêm de outra parte da planilha. |
| `in.StartRowIndex` | `int64` | Sim | Índice inicial inclusivo (base zero) da linha do intervalo validado. |
| `in.ValidationType` | `string` | Não | Tipo de validação aplicada ao intervalo (por exemplo, ONE_OF_LIST ou NUMBER_GREATER). |
| `in.ConditionValues` | `[]json.RawMessage` | Não | Lista JSON de valores exigidos por validações condicionais, como limites numéricos. |
| `in.EndColumnIndex` | `int64` | Sim | Índice final exclusivo (base zero) da coluna do intervalo validado. |
| `in.StartColumnIndex` | `int64` | Sim | Índice inicial inclusivo (base zero) da coluna do intervalo validado. |
| `in.FilteredRowsIncluded` | `*bool` | Não | Define se a validação alcança também linhas ocultas por filtros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a aplicação ou limpeza da validação no intervalo, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
strict := true
res, _, err := client.SetDataValidationRule(ctx, sheets.SetDataValidationRuleParams{
	SpreadsheetID:    "planilha_exemplo_01",
	SheetID:          0,
	Mode:             "SET",
	ValidationType:   "ONE_OF_LIST",
	StartRowIndex:    1,
	EndRowIndex:      100,
	StartColumnIndex: 2,
	EndColumnIndex:   3,
	Strict:           &strict,
	Values: []json.RawMessage{
		json.RawMessage(`"Aberto"`),
		json.RawMessage(`"Fechado"`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SheetFromJSON

Cria uma nova planilha populada a partir de uma lista de objetos JSON usando a ferramenta legada (marcada como obsoleta no Composio).

**Quando usar:** Apenas para manter integrações antigas; para novos fluxos, prefira Create informando Headers e Rows.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SheetFromJSON(ctx context.Context, in SheetFromJSONParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Title` | `string` | Sim | Título da nova planilha no Google Drive. |
| `in.SheetJSON` | `[]json.RawMessage` | Sim | Lista de objetos JSON em que cada elemento vira uma linha da planilha. |
| `in.SheetName` | `string` | Sim | Nome atribuído à primeira aba da planilha criada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados da planilha criada a partir dos objetos JSON, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.SheetFromJSON(ctx, sheets.SheetFromJSONParams{
	Title:     "Clientes Exportados",
	SheetName: "Clientes",
	SheetJSON: []json.RawMessage{
		json.RawMessage(`{"Nome":"Ana Souza","Email":"ana@example.com"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.SortRange

Ordena as linhas de um intervalo de acordo com uma ou mais especificações de coluna e direção.

**Quando usar:** Depois de anexar ou atualizar lançamentos que precisam aparecer ordenados por data, valor ou nome na aba.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SortRange(ctx context.Context, in SortRangeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Range` | `json.RawMessage` | Sim | Objeto JSON GridRange especificando a aba e os limites do intervalo a ordenar. |
| `in.SortSpecs` | `[]json.RawMessage` | Sim | Lista JSON de especificações indicando a coluna e a direção (crescente ou decrescente) de cada nível de ordenação. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para limitar os dados retornados na resposta. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui dados das células no recurso devolvido. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, devolve a planilha atualizada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a ordenação do intervalo especificado, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.SortRange(ctx, sheets.SortRangeParams{
	SpreadsheetID: "planilha_exemplo_01",
	Range:         json.RawMessage(`{"sheetId":0,"startRowIndex":1,"endRowIndex":50,"startColumnIndex":0,"endColumnIndex":4}`),
	SortSpecs: []json.RawMessage{
		json.RawMessage(`{"dimensionIndex":2,"sortOrder":"DESCENDING"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateChart

Substitui a especificação completa de um gráfico existente pelo novo ChartSpec informado.

**Quando usar:** Para mudar o título, a série de dados ou o tipo de um gráfico já publicado sem precisar removê-lo e criar outro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateChart(ctx context.Context, in UpdateChartParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.ChartID` | `int64` | Sim | Identificador numérico do gráfico que será alterado. |
| `in.ChartSpec` | `json.RawMessage` | Sim | Objeto JSON completo ChartSpec que substitui a configuração atual do gráfico. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha onde o gráfico está. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a atualização da especificação do gráfico, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.UpdateChart(ctx, sheets.UpdateChartParams{
	SpreadsheetID: "planilha_exemplo_01",
	ChartID:       123456789,
	ChartSpec:     json.RawMessage(`{"title":"Receita atualizada"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateDimensionProperties

Altera a largura de colunas, a altura de linhas ou oculta e exibe um intervalo de dimensões em uma aba.

**Quando usar:** Para ocultar colunas auxiliares de cálculo ou fixar uma largura padrão em colunas de relatórios.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDimensionProperties(ctx context.Context, in UpdateDimensionPropertiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SheetID` | `*int64` | Não | Identificador numérico da aba modificada. |
| `in.Dimension` | `string` | Sim | Eixo modificado: ROWS para linhas ou COLUMNS para colunas. |
| `in.EndIndex` | `int64` | Sim | Índice final exclusivo (base zero) das linhas ou colunas alteradas. |
| `in.PixelSize` | `*int64` | Não | Nova altura (para linhas) ou largura (para colunas) em pixels. |
| `in.SheetName` | `string` | Não | Nome da aba modificada, alternativa ao identificador numérico. |
| `in.StartIndex` | `int64` | Sim | Índice inicial inclusivo (base zero) do intervalo de linhas ou colunas. |
| `in.HiddenByUser` | `*bool` | Não | Quando verdadeiro, oculta as linhas ou colunas; quando falso, volta a exibi-las. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para restringir os dados incluídos na resposta. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui os dados de células na resposta. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, devolve o recurso atualizado da planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando as novas propriedades das linhas ou colunas alteradas, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
hidden := true
res, _, err := client.UpdateDimensionProperties(ctx, sheets.UpdateDimensionPropertiesParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetName:     "Vendas",
	Dimension:     "COLUMNS",
	StartIndex:    5,
	EndIndex:      6,
	HiddenByUser:  &hidden,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateRange

Sobrescreve os valores de uma célula ou intervalo A1 específico pelo atalho de alto nível com ValueInputRaw por padrão.

**Quando usar:** Para atualizar células pontuais ou uma faixa conhecida enviando [][]any diretamente em Go, mantendo células nil intactas e limpando apenas strings vazias.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateRange(ctx context.Context, req UpdateRangeRequest) (UpdateRangeResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `req.SpreadsheetID` | `string` | Não | Identificador da planilha alvo. |
| `req.Range` | `string` | Não | Célula ou intervalo A1 a atualizar (por exemplo, 'Vendas'!B2:C3). |
| `req.Values` | `[][]any` | Não | Matriz bidimensional com os novos valores; nil mantém o valor anterior da célula e string vazia limpa o conteúdo. |
| `req.ValueInputOption` | `string` | Não | Define se os valores entram literais (ValueInputRaw, padrão) ou interpretados como fórmulas (ValueInputUserEntered). |

**Retorno:** `(UpdateRangeResult, error)`. UpdateRangeResult com o intervalo sobrescrito, contagem de linhas, colunas e células alteradas, LogID, Raw e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `SpreadsheetID` | `string` | Identificador da planilha atualizada. |
| `UpdatedRange` | `string` | Intervalo A1 exato que recebeu os novos valores. |
| `UpdatedRows` | `int` | Quantidade de linhas alteradas pela gravação. |
| `UpdatedColumns` | `int` | Quantidade de colunas alcançadas pela gravação. |
| `UpdatedCells` | `int` | Total de células modificadas na operação. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta, preservado também em falhas. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, err := client.UpdateRange(ctx, sheets.UpdateRangeRequest{
	SpreadsheetID: "planilha_exemplo_01",
	Range:         "'Vendas'!B2:C2",
	Values: [][]any{
		{"Aprovado", 1250.0},
	},
})
if err != nil {
	return err
}
fmt.Println(res.UpdatedRange, res.UpdatedCells)
```

### Client.UpdateSheetProperties

Atualiza propriedades de uma aba, como título, cor da guia, linhas congeladas, posição ou estado oculto.

**Quando usar:** Para renomear uma aba recém-criada, congelar a linha de cabeçalho ou arquivar uma aba ocultando-a da visão principal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateSheetProperties(ctx context.Context, in UpdateSheetPropertiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para limitar o conteúdo devolvido na resposta. |
| `in.UpdateSheetProperties` | `json.RawMessage` | Sim | Objeto JSON contendo as propriedades da aba e a máscara de campos a atualizar. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui dados das células na resposta. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, devolve a planilha atualizada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando as propriedades atualizadas da aba, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.UpdateSheetProperties(ctx, sheets.UpdateSheetPropertiesParams{
	SpreadsheetID:         "planilha_exemplo_01",
	UpdateSheetProperties: json.RawMessage(`{"properties":{"sheetId":0,"title":"Resumo Geral"},"fields":"title"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateSpreadsheetProperties

Atualiza propriedades globais da planilha, como título do arquivo, localidade, fuso horário e regra de recálculo.

**Quando usar:** Ao renomear a planilha ou padronizar o fuso horário e a localidade para pt_BR logo após a criação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateSpreadsheetProperties(ctx context.Context, in UpdateSpreadsheetPropertiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Fields` | `string` | Sim | Máscara de campos separados por vírgula indicando quais propriedades serão alteradas (por exemplo, title,timeZone). |
| `in.Properties` | `json.RawMessage` | Sim | Objeto JSON com os novos valores das propriedades globais da planilha. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.ResponseRanges` | `[]json.RawMessage` | Não | Intervalos A1 para limitar os dados devolvidos na resposta. |
| `in.ResponseIncludeGridData` | `*bool` | Não | Quando verdadeiro, inclui os valores das células na resposta. |
| `in.IncludeSpreadsheetInResponse` | `*bool` | Não | Quando verdadeiro, inclui a planilha atualizada na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando as novas propriedades globais da planilha, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.UpdateSpreadsheetProperties(ctx, sheets.UpdateSpreadsheetPropertiesParams{
	SpreadsheetID: "planilha_exemplo_01",
	Fields:        "title,locale",
	Properties:    json.RawMessage(`{"title":"Financeiro 2027","locale":"pt_BR"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateValues

Sobrescreve os valores de um intervalo A1 específico com matriz JSON, podendo expandir a grade automaticamente.

**Quando usar:** Quando você precisa gravar em um intervalo A1 controlando expansão automática da aba ou recebendo os valores gravados de volta na resposta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateValues(ctx context.Context, in UpdateValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Range` | `string` | Sim | Intervalo em notação A1 que terá seus valores sobrescritos. |
| `in.Values` | `[]json.RawMessage` | Sim | Matriz bidimensional em JSON com os novos valores das células. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha alvo. |
| `in.MajorDimension` | `string` | Não | Indica se a matriz enviada está organizada por linhas (ROWS) ou colunas (COLUMNS). |
| `in.AutoExpandSheet` | `*bool` | Não | Quando verdadeiro, amplia automaticamente linhas ou colunas se o intervalo ultrapassar os limites atuais da aba. |
| `in.ValueInputOption` | `string` | Sim | Define se os valores entram literais (RAW) ou interpretados como fórmulas e datas (USER_ENTERED). |
| `in.IncludeValuesInResponse` | `*bool` | Não | Quando verdadeiro, devolve na resposta os valores gravados. |
| `in.ResponseValueRenderOption` | `string` | Não | Modo de exibição dos valores retornados na resposta. |
| `in.ResponseDatetimeRenderOption` | `string` | Não | Formato de datas, horas e durações nos valores devolvidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a confirmação de células e intervalo atualizados (e os valores gravados se solicitado), a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.UpdateValues(ctx, sheets.UpdateValuesParams{
	SpreadsheetID:    "planilha_exemplo_01",
	Range:            "'Vendas'!A2:B2",
	ValueInputOption: sheets.ValueInputRaw,
	Values: []json.RawMessage{
		json.RawMessage(`["Ana Souza","Confirmado"]`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpdateValuesBatch

Sobrescreve valores em vários intervalos A1 diferentes em uma única requisição.

**Quando usar:** Para atualizar células espalhadas em abas ou colunas distintas de uma só vez, reduzindo a quantidade de chamadas à API.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateValuesBatch(ctx context.Context, in UpdateValuesBatchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Data` | `[]json.RawMessage` | Sim | Lista JSON de blocos ValueRange, cada um com seu intervalo A1 e matriz de valores. |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha atualizada. |
| `in.ValueInputOption` | `string` | Sim | Modo de interpretação dos dados enviados: RAW ou USER_ENTERED. |
| `in.IncludeValuesInResponse` | `*bool` | Não | Quando verdadeiro, devolve na resposta os valores efetivamente gravados. |
| `in.ResponseValueRenderOption` | `string` | Não | Modo de renderização dos valores incluídos na resposta. |
| `in.ResponseDateTimeRenderOption` | `string` | Não | Formato de retorno de datas e horas nas células devolvidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o resumo de atualizações por intervalo e totais gravados, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.UpdateValuesBatch(ctx, sheets.UpdateValuesBatchParams{
	SpreadsheetID:    "planilha_exemplo_01",
	ValueInputOption: sheets.ValueInputRaw,
	Data: []json.RawMessage{
		json.RawMessage(`{"range":"'Resumo'!B2","values":[["120"]]}`),
		json.RawMessage(`{"range":"'Resumo'!B3","values":[["95"]]}`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.UpsertRows

Atualiza linhas existentes (sobrescrevendo seus valores) quando a coluna chave coincide e insere novas linhas para chaves inéditas.

**Quando usar:** Em sincronizações periódicas de clientes, pedidos ou produtos que precisam ser idempotentes por e-mail ou código único.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpsertRows(ctx context.Context, in UpsertRowsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a operação, impor prazo máximo e propagar rastreamento na chamada. |
| `in.Rows` | `[]json.RawMessage` | Sim | Matriz bidimensional em JSON com as linhas a atualizar ou inserir. |
| `in.Headers` | `[]json.RawMessage` | Não | Lista JSON com os nomes das colunas correspondentes às linhas enviadas. |
| `in.KeyColumn` | `string` | Não | Nome do cabeçalho da coluna usada como chave única para encontrar linhas já existentes. |
| `in.SheetName` | `string` | Sim | Nome da aba onde a tabela está localizada. |
| `in.StrictMode` | `*bool` | Não | Define como tratar linhas com número de colunas diferente do cabeçalho. |
| `in.TableStart` | `string` | Não | Célula inicial onde começa o cabeçalho da tabela (por exemplo, A1). |
| `in.SpreadsheetID` | `string` | Sim | Identificador da planilha. |
| `in.KeyColumnIndex` | `string` | Não | Índice base zero da coluna chave, alternativa ao nome do cabeçalho. |
| `in.NormalizationMessage` | `string` | Não | Campo interno opcional para registrar mensagens de normalização da entrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult informando quantas linhas foram atualizadas e quantas foram inseridas, a resposta HTTP do Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs do Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto retornado pela ferramenta, que pode ser decodificado com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos junto à execução. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
res, _, err := client.UpsertRows(ctx, sheets.UpsertRowsParams{
	SpreadsheetID: "planilha_exemplo_01",
	SheetName:     "Clientes",
	KeyColumn:     "Email",
	Headers: []json.RawMessage{
		json.RawMessage(`"Email"`),
		json.RawMessage(`"Nome"`),
	},
	Rows: []json.RawMessage{
		json.RawMessage(`["ana@example.com","Ana Souza"]`),
	},
})
if err != nil {
	return err
}
fmt.Println(string(res.Data))
```

### Client.Version

Retorna a versão do toolkit do Google Planilhas atualmente fixada no cliente.

**Quando usar:** Para registrar em logs, métricas ou diagnósticos qual versão do toolkit está sendo enviada ao Composio.

**Rota da API:** Lê apenas o campo interno version armazenado em memória no cliente, sem realizar chamadas de rede ou executar ferramentas no Composio.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. String com o identificador da versão do toolkit em uso pelo cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
fmt.Println(client.Version())
```

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do Google Planilhas no Composio enviado em todas as chamadas do cliente.

**Quando usar:** Quando você quer fixar uma conta conectada específica (ca_...) na construção do cliente em vez de depender de variável de ambiente.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio da conta conectada no Composio (por exemplo, ca_exemplo_01). |

**Retorno:** `Option`. Função Option pronta para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := sheets.NewClient(cc,
	sheets.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Define o identificador padrão do usuário final no Composio enviado em todas as execuções de ferramentas do cliente.

**Quando usar:** Em aplicações multiusuário em que cada cliente do sistema possui sua própria conexão do Google Planilhas associada a um user_id.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final registrado no Composio. |

**Retorno:** `Option`. Função Option pronta para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := sheets.NewClient(cc,
	sheets.WithUserID("usuario_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada (DefaultVersion) do toolkit do Google Planilhas no Composio.

**Quando usar:** Quando você precisa testar ou fixar explicitamente outra versão do toolkit publicada no Composio.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | String não vazia com a versão do toolkit do Google Planilhas desejada. |

**Retorno:** `Option`. Função Option pronta para ser passada a NewClient ou NewClientFromEnv.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := sheets.NewClient(cc,
	sheets.WithVersion("20261224_00"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Cria um cliente do Google Planilhas reutilizando uma instância *composio.Client já existente e aplicando opções opcionais.

**Quando usar:** Quando sua aplicação compartilha o mesmo *composio.Client entre vários toolkits (como Gmail, Agenda e Planilhas).

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base *composio.Client já configurado com a chave de API do Composio. |
| `opts` | `...Option` | Não | Lista opcional de funções Option (como WithConnectedAccountID, WithUserID e WithVersion) para personalizar o cliente. |

**Retorno:** `(*Client, error)`. Ponteiro para *Client pronto para uso concorrente e eventual erro de validação.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := sheets.NewClient(cc,
	sheets.WithConnectedAccountID("ca_exemplo_01"),
	sheets.WithVersion(sheets.DefaultVersion),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Cria o cliente base do Composio e o cliente do Google Planilhas lendo automaticamente as variáveis de ambiente configuradas.

**Quando usar:** Para inicializar a integração rapidamente em serviços, CLIs ou tarefas agendadas configuradas via variáveis de ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções explícitas opcionais que têm precedência sobre as variáveis de ambiente do Google Planilhas. |

**Retorno:** `(*Client, error)`. Ponteiro para *Client configurado a partir do ambiente e eventual erro caso falte credencial ou opção válida.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Planilhas rejeitou a operação (por exemplo, permissão negada, planilha inexistente, argumento inválido ou cota excedida). Extraia *ProviderError com errors.As para inspecionar o código, o status HTTP e o LogID antes de ajustar os dados ou tentar novamente.
- `composio.ErrToolExecution`: A plataforma Composio não conseguiu concluir a ferramenta (por exemplo, conta conectada ausente, parâmetro obrigatório faltando ou configuração de autenticação inválida). Verifique a mensagem e o LogID em *composio.ToolExecutionError e corrija a conta conectada ou os parâmetros enviados.
- `composio.ErrWriteResponseUnreadable`: A requisição de escrita foi enviada, mas a resposta HTTP não pôde ser lida com segurança. Não repita a chamada automaticamente; confira primeiro na planilha se a alteração já foi gravada.
- `composio.ErrRateLimited`: O limite de requisições foi atingido no Composio ou no Google Planilhas. Aguarde o intervalo informado pela resposta antes de repetir leituras.
- `composio.ErrUnauthorized`: A chave de API do Composio está ausente, expirada ou inválida. Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base.

**Exemplo:**

```go
c, err := sheets.NewClientFromEnv(
	sheets.WithConnectedAccountID("ca_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261224_00"` | Versão padrão fixada do toolkit do Google Planilhas no Composio (20261224_00), usada por NewClient quando WithVersion não é informada. |
| `InsertDataInsertRows` | `"INSERT_ROWS"` | Valor INSERT_ROWS para inserir novas linhas ao anexar dados, sem sobrescrever células existentes abaixo da tabela. |
| `InsertDataOverwrite` | `"OVERWRITE"` | Valor OVERWRITE para sobrescrever células existentes abaixo da tabela detectada ao anexar dados. |
| `SlugAddSheet` | `"GOOGLESHEETS_ADD_SHEET"` | Identificador da ferramenta GOOGLESHEETS_ADD_SHEET no Composio, usada para adicionar uma nova aba a uma planilha existente. |
| `SlugAggregateColumnData` | `"GOOGLESHEETS_AGGREGATE_COLUMN_DATA"` | Identificador da ferramenta GOOGLESHEETS_AGGREGATE_COLUMN_DATA no Composio, usada para calcular agregações em uma coluna com filtros opcionais. |
| `SlugAppendDimension` | `"GOOGLESHEETS_APPEND_DIMENSION"` | Identificador da ferramenta GOOGLESHEETS_APPEND_DIMENSION no Composio, usada para acrescentar linhas ou colunas vazias ao final de uma aba. |
| `SlugAppendValues` | `"GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND"` | Identificador da ferramenta GOOGLESHEETS_SPREADSHEETS_VALUES_APPEND no Composio, usada para anexar valores ao fim de uma tabela. |
| `SlugAutoResizeDimensions` | `"GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS"` | Identificador da ferramenta GOOGLESHEETS_AUTO_RESIZE_DIMENSIONS no Composio, usada para ajustar automaticamente largura de colunas ou altura de linhas. |
| `SlugBatchClearValues` | `"GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR"` | Identificador da ferramenta GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_CLEAR no Composio, usada para limpar valores de vários intervalos de uma só vez. |
| `SlugBatchClearValuesByDataFilter` | `"GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER"` | Identificador da ferramenta GOOGLESHEETS_BATCH_CLEAR_VALUES_BY_DATA_FILTER no Composio, usada para limpar valores selecionados por filtros de dados. |
| `SlugBatchGet` | `"GOOGLESHEETS_BATCH_GET"` | Identificador da ferramenta GOOGLESHEETS_BATCH_GET no Composio, usada para ler vários intervalos A1 em uma única chamada. |
| `SlugBatchGetValuesByDataFilter` | `"GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER"` | Identificador da ferramenta GOOGLESHEETS_SPREADSHEETS_VALUES_BATCH_GET_BY_DATA_FILTER no Composio, usada para ler valores de múltiplos intervalos por filtros de dados. |
| `SlugBatchUpdate` | `"GOOGLESHEETS_BATCH_UPDATE"` | Identificador da ferramenta legada GOOGLESHEETS_BATCH_UPDATE no Composio, mantida para compatibilidade na atualização de valores a partir de uma célula inicial. |
| `SlugBatchUpdateValuesByDataFilter` | `"GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER"` | Identificador da ferramenta GOOGLESHEETS_BATCH_UPDATE_VALUES_BY_DATA_FILTER no Composio, usada para atualizar vários intervalos identificados por filtros de dados. |
| `SlugClearBasicFilter` | `"GOOGLESHEETS_CLEAR_BASIC_FILTER"` | Identificador da ferramenta GOOGLESHEETS_CLEAR_BASIC_FILTER no Composio, usada para remover o filtro básico ativo de uma aba. |
| `SlugClearValues` | `"GOOGLESHEETS_CLEAR_VALUES"` | Identificador da ferramenta GOOGLESHEETS_CLEAR_VALUES no Composio, usada para apagar os valores de um intervalo A1 preservando a formatação. |
| `SlugCopySheetTo` | `"GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO"` | Identificador da ferramenta GOOGLESHEETS_SPREADSHEETS_SHEETS_COPY_TO no Composio, usada para copiar uma aba para outra planilha. |
| `SlugCreateChart` | `"GOOGLESHEETS_CREATE_CHART"` | Identificador da ferramenta GOOGLESHEETS_CREATE_CHART no Composio, usada para criar um gráfico em uma aba. |
| `SlugCreateColumn` | `"GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN"` | Identificador da ferramenta GOOGLESHEETS_CREATE_SPREADSHEET_COLUMN no Composio, usada para inserir uma nova coluna em uma aba. |
| `SlugCreateRow` | `"GOOGLESHEETS_CREATE_SPREADSHEET_ROW"` | Identificador da ferramenta GOOGLESHEETS_CREATE_SPREADSHEET_ROW no Composio, usada para inserir uma nova linha em uma aba. |
| `SlugCreateSpreadsheet` | `"GOOGLESHEETS_CREATE_GOOGLE_SHEET1"` | Identificador da ferramenta GOOGLESHEETS_CREATE_GOOGLE_SHEET1 no Composio, usada para criar uma planilha nova no Google Planilhas. |
| `SlugDeleteChart` | `"GOOGLESHEETS_DELETE_CHART"` | Identificador da ferramenta GOOGLESHEETS_DELETE_CHART no Composio, usada para remover permanentemente um gráfico da planilha. |
| `SlugDeleteDimension` | `"GOOGLESHEETS_DELETE_DIMENSION"` | Identificador da ferramenta GOOGLESHEETS_DELETE_DIMENSION no Composio, usada para excluir permanentemente linhas ou colunas de uma aba. |
| `SlugDeleteSheet` | `"GOOGLESHEETS_DELETE_SHEET"` | Identificador da ferramenta GOOGLESHEETS_DELETE_SHEET no Composio, usada para excluir permanentemente uma aba da planilha. |
| `SlugExecuteSQL` | `"GOOGLESHEETS_EXECUTE_SQL"` | Identificador da ferramenta legada GOOGLESHEETS_EXECUTE_SQL no Composio, usada para rodar consultas e comandos SQL diretamente sobre uma planilha. |
| `SlugExportDriveFile` | `"GOOGLESHEETS_EXPORT_DRIVE_FILE"` | Identificador da ferramenta GOOGLESHEETS_EXPORT_DRIVE_FILE no Composio, usada para exportar uma planilha nativa do Google Drive para XLSX, PDF, CSV e outros formatos. |
| `SlugExportSheetAsPDF` | `"GOOGLESHEETS_EXPORT_SHEET_AS_PDF"` | Identificador da ferramenta GOOGLESHEETS_EXPORT_SHEET_AS_PDF no Composio, usada para exportar uma aba específica em PDF com opções de impressão. |
| `SlugFindReplace` | `"GOOGLESHEETS_FIND_REPLACE"` | Identificador da ferramenta GOOGLESHEETS_FIND_REPLACE no Composio, usada para localizar e substituir textos ou padrões na planilha. |
| `SlugFindWorksheetByTitle` | `"GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE"` | Identificador da ferramenta legada GOOGLESHEETS_FIND_WORKSHEET_BY_TITLE no Composio, usada para localizar uma aba pelo título exato. |
| `SlugFormatCell` | `"GOOGLESHEETS_FORMAT_CELL"` | Identificador da ferramenta GOOGLESHEETS_FORMAT_CELL no Composio, usada para aplicar estilo, cores, bordas, alinhamento e formato numérico a células. |
| `SlugGetBatchValues` | `"GOOGLESHEETS_GET_BATCH_VALUES"` | Identificador da ferramenta legada GOOGLESHEETS_GET_BATCH_VALUES no Composio, usada para ler vários intervalos em lote. |
| `SlugGetConditionalFormatRules` | `"GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES"` | Identificador da ferramenta GOOGLESHEETS_GET_CONDITIONAL_FORMAT_RULES no Composio, usada para consultar as regras de formatação condicional de uma planilha. |
| `SlugGetDataValidationRules` | `"GOOGLESHEETS_GET_DATA_VALIDATION_RULES"` | Identificador da ferramenta GOOGLESHEETS_GET_DATA_VALIDATION_RULES no Composio, usada para consultar as regras de validação de dados configuradas. |
| `SlugGetDriveFileMetadata` | `"GOOGLESHEETS_GET_DRIVE_FILE_METADATA"` | Identificador da ferramenta GOOGLESHEETS_GET_DRIVE_FILE_METADATA no Composio, usada para ler metadados de um arquivo no Google Drive. |
| `SlugGetSheetNames` | `"GOOGLESHEETS_GET_SHEET_NAMES"` | Identificador da ferramenta GOOGLESHEETS_GET_SHEET_NAMES no Composio, usada para listar os nomes das abas de uma planilha. |
| `SlugGetSpreadsheetByDataFilter` | `"GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER"` | Identificador da ferramenta GOOGLESHEETS_GET_SPREADSHEET_BY_DATA_FILTER no Composio, usada para buscar partes de uma planilha filtradas por critérios de dados. |
| `SlugGetSpreadsheetInfo` | `"GOOGLESHEETS_GET_SPREADSHEET_INFO"` | Identificador da ferramenta GOOGLESHEETS_GET_SPREADSHEET_INFO no Composio, usada para obter metadados gerais, abas e grade opcional de uma planilha. |
| `SlugGetTableSchema` | `"GOOGLESHEETS_GET_TABLE_SCHEMA"` | Identificador da ferramenta legada GOOGLESHEETS_GET_TABLE_SCHEMA no Composio, usada para inferir o esquema de colunas de uma tabela na planilha. |
| `SlugGetValues` | `"GOOGLESHEETS_VALUES_GET"` | Identificador da ferramenta GOOGLESHEETS_VALUES_GET no Composio, usada para ler os valores de um intervalo A1 ou R1C1. |
| `SlugInsertDimension` | `"GOOGLESHEETS_INSERT_DIMENSION"` | Identificador da ferramenta GOOGLESHEETS_INSERT_DIMENSION no Composio, usada para inserir linhas ou colunas em uma posição específica da aba. |
| `SlugListCharts` | `"GOOGLESHEETS_LIST_CHARTS"` | Identificador da ferramenta GOOGLESHEETS_LIST_CHARTS no Composio, usada para listar os gráficos presentes na planilha ou em uma aba. |
| `SlugListDriveChanges` | `"GOOGLESHEETS_LIST_DRIVE_CHANGES"` | Identificador da ferramenta GOOGLESHEETS_LIST_DRIVE_CHANGES no Composio, usada para acompanhar alterações incrementais de arquivos no Google Drive. |
| `SlugListTables` | `"GOOGLESHEETS_LIST_TABLES"` | Identificador da ferramenta legada GOOGLESHEETS_LIST_TABLES no Composio, usada para detectar tabelas estruturadas dentro de uma planilha. |
| `SlugLookupRow` | `"GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW"` | Identificador da ferramenta GOOGLESHEETS_LOOKUP_SPREADSHEET_ROW no Composio, usada para localizar a linha cujo conteúdo de célula corresponde exatamente a um texto. |
| `SlugMoveChart` | `"GOOGLESHEETS_MOVE_CHART"` | Identificador da ferramenta GOOGLESHEETS_MOVE_CHART no Composio, usada para reposicionar ou redimensionar um gráfico existente. |
| `SlugMoveSpreadsheetToFolder` | `"GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER"` | Identificador da ferramenta GOOGLESHEETS_MOVE_SPREADSHEET_TO_FOLDER no Composio, usada para mover uma planilha para outra pasta do Google Drive. |
| `SlugMutateConditionalFormatRules` | `"GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES"` | Identificador da ferramenta GOOGLESHEETS_MUTATE_CONDITIONAL_FORMAT_RULES no Composio, usada para adicionar, alterar, mover ou excluir regras de formatação condicional. |
| `SlugQueryTable` | `"GOOGLESHEETS_QUERY_TABLE"` | Identificador da ferramenta GOOGLESHEETS_QUERY_TABLE no Composio, usada para executar consultas SQL SELECT em uma planilha. |
| `SlugSearchDeveloperMetadata` | `"GOOGLESHEETS_SEARCH_DEVELOPER_METADATA"` | Identificador da ferramenta GOOGLESHEETS_SEARCH_DEVELOPER_METADATA no Composio, usada para buscar metadados de desenvolvedor associados a elementos da planilha. |
| `SlugSearchSpreadsheets` | `"GOOGLESHEETS_SEARCH_SPREADSHEETS"` | Identificador da ferramenta GOOGLESHEETS_SEARCH_SPREADSHEETS no Composio, usada para pesquisar planilhas no Google Drive. |
| `SlugSetBasicFilter` | `"GOOGLESHEETS_SET_BASIC_FILTER"` | Identificador da ferramenta GOOGLESHEETS_SET_BASIC_FILTER no Composio, usada para configurar um filtro básico em uma aba. |
| `SlugSetDataValidationRule` | `"GOOGLESHEETS_SET_DATA_VALIDATION_RULE"` | Identificador da ferramenta GOOGLESHEETS_SET_DATA_VALIDATION_RULE no Composio, usada para definir ou remover regras de validação de dados em um intervalo. |
| `SlugSheetFromJSON` | `"GOOGLESHEETS_SHEET_FROM_JSON"` | Identificador da ferramenta legada GOOGLESHEETS_SHEET_FROM_JSON no Composio, usada para criar uma planilha nova a partir de uma lista de objetos JSON. |
| `SlugSortRange` | `"GOOGLESHEETS_SORT_RANGE"` | Identificador da ferramenta GOOGLESHEETS_SORT_RANGE no Composio, usada para ordenar os dados de um intervalo por uma ou mais colunas. |
| `SlugUpdateChart` | `"GOOGLESHEETS_UPDATE_CHART"` | Identificador da ferramenta GOOGLESHEETS_UPDATE_CHART no Composio, usada para substituir a especificação de um gráfico existente. |
| `SlugUpdateDimensionProperties` | `"GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES"` | Identificador da ferramenta GOOGLESHEETS_UPDATE_DIMENSION_PROPERTIES no Composio, usada para ocultar, exibir ou redimensionar linhas e colunas. |
| `SlugUpdateSheetProperties` | `"GOOGLESHEETS_UPDATE_SHEET_PROPERTIES"` | Identificador da ferramenta GOOGLESHEETS_UPDATE_SHEET_PROPERTIES no Composio, usada para alterar propriedades de uma aba, como nome, cor ou estado oculto. |
| `SlugUpdateSpreadsheetProperties` | `"GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES"` | Identificador da ferramenta GOOGLESHEETS_UPDATE_SPREADSHEET_PROPERTIES no Composio, usada para atualizar título, localidade, fuso horário e recálculo da planilha. |
| `SlugUpdateValues` | `"GOOGLESHEETS_VALUES_UPDATE"` | Identificador da ferramenta GOOGLESHEETS_VALUES_UPDATE no Composio, usada para gravar valores em um intervalo A1 específico. |
| `SlugUpdateValuesBatch` | `"GOOGLESHEETS_UPDATE_VALUES_BATCH"` | Identificador da ferramenta GOOGLESHEETS_UPDATE_VALUES_BATCH no Composio, usada para gravar valores em vários intervalos em uma única chamada. |
| `SlugUpsertRows` | `"GOOGLESHEETS_UPSERT_ROWS"` | Identificador da ferramenta GOOGLESHEETS_UPSERT_ROWS no Composio, usada para atualizar linhas existentes ou inserir novas com base em uma coluna chave. |
| `ValueInputRaw` | `"RAW"` | Valor RAW para gravar os textos exatamente como enviados, sem interpretar fórmulas. Padrão seguro adotado pelos atalhos de escrita. |
| `ValueInputUserEntered` | `"USER_ENTERED"` | Valor USER_ENTERED para interpretar fórmulas, datas e números como se fossem digitados na interface do Google Planilhas. Use apenas com dados confiáveis. |
| `ValueRenderFormatted` | `"FORMATTED_VALUE"` | Valor FORMATTED_VALUE para devolver os valores formatados exatamente como aparecem na tela do Google Planilhas. |
| `ValueRenderFormula` | `"FORMULA"` | Valor FORMULA para devolver o texto original das fórmulas em vez do resultado calculado. |
| `ValueRenderUnformatted` | `"UNFORMATTED_VALUE"` | Valor UNFORMATTED_VALUE para devolver números, booleanos e textos puros sem formatação visual. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrCreateResultUncertain` | A ferramenta de criação concluiu sem devolver o spreadsheet_id da nova planilha. Antes de tentar criar outra, verifique no Google Drive se a planilha já foi gerada para evitar duplicidade, consultando LogID e Raw no CreateResult. |
| `ErrInitialDataNotWritten` | A planilha foi criada (SpreadsheetID já está preenchido em CreateResult), mas não foi possível gravar o cabeçalho ou as linhas iniciais. Use o SpreadsheetID retornado para gravar os dados manualmente com UpdateRange sem recriar o arquivo. |
| `ErrProviderAPI` | A falha ocorreu na própria API do Google Planilhas, e não na plataforma Composio. Use errors.As para extrair *ProviderError, ler o status HTTP, o código do Google e o LogID e decidir se deve corrigir a chamada ou aguardar nova tentativa. |
| `ErrUnrecognizedResponse` | O retorno da ferramenta não seguiu nenhum formato conhecido de valores do Google Planilhas. Inspecione LogID e Raw no resultado devolvido para identificar o formato retornado antes de reprocessar. |

