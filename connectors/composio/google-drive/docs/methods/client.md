# Client (Google Drive (Composio) SDK para Go)

Cliente tipado que executa as 105 ferramentas do toolkit do Google Drive na Composio e oferece 6 atalhos de alto nível para upload em fluxo, download, busca, criação de pasta e compartilhamento protegido, seguro para uso concorrente.

### Client.AddFileSharingPreference

Configura compartilhamento de um arquivo pela rota legada, podendo liberar leitura ou edição para usuários, grupos, domínio, link público ou transferir a propriedade (prefira Share ou CreatePermission em integrações novas).

**Quando usar:** Mantido apenas para compatibilidade com fluxos antigos que já chamavam a ação legada de preferência de compartilhamento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddFileSharingPreference(ctx context.Context, in AddFileSharingPreferenceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Role` | `string` | Sim | Nível de acesso atribuído, como reader, commenter, writer, organizer, fileOrganizer ou owner. |
| `in.Type` | `string` | Sim | Tipo de destinatário da permissão: user, group, domain ou anyone. |
| `in.Domain` | `string` | Não | Domínio Google Workspace que receberá a permissão, como example.com. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.EmailAddress` | `string` | Não | Endereço de e-mail da pessoa ou grupo que receberá acesso ao arquivo. |
| `in.TransferOwnership` | `*bool` | Não | Quando verdadeiro, transfere a propriedade definitiva do arquivo ao destinatário indicado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados da permissão aplicada, resposta HTTP da Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.AddFileSharingPreference(ctx, drive.AddFileSharingPreferenceParams{
	FileID:       "1ArquivoExemplo01",
	Type:         "user",
	Role:         "reader",
	EmailAddress: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddParent

Vincula um arquivo a uma pasta pai pela camada da API v2 do Google Drive.

**Quando usar:** Necessário ao manter integrações legadas baseadas em referências de pasta pai da API v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddParent(ctx context.Context, in AddParentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador da pasta pai à qual o arquivo será vinculado. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.SupportsTeamDrives` | `*bool` | Não | Parâmetro descontinuado substituído por SupportsAllDrives. |
| `in.EnforceSingleParent` | `*bool` | Não | Parâmetro legado que restringia o arquivo a uma única pasta pai. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a referência da pasta pai vinculada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.AddParent(ctx, drive.AddParentParams{
	FileID: "1ArquivoExemplo01",
	ID:     "1PastaDestino01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.AddProperty

Grava uma nova propriedade personalizada de chave e valor em um arquivo usando a API v2.

**Quando usar:** Útil quando um sistema corporativo etiqueta arquivos com códigos internos de contrato ou centro de custo em integrações v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) AddProperty(ctx context.Context, in AddPropertyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.Visibility` | `string` | Não | Define se a propriedade personalizada é pública (PUBLIC) ou privada ao aplicativo (PRIVATE). |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.PropertyKey` | `string` | Sim | Nome da chave da propriedade personalizada vinculada ao arquivo. |
| `in.PropertyValue` | `string` | Sim | Valor textual atribuído à propriedade personalizada. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a propriedade gravada no arquivo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.AddProperty(ctx, drive.AddPropertyParams{
	FileID:        "1ArquivoExemplo01",
	PropertyKey:   "contrato",
	PropertyValue: "CTR-2027-01",
	Visibility:    "PRIVATE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BatchGetSpreadsheetValues

Lê os valores de vários intervalos de uma planilha Google Sheets em uma única chamada.

**Quando usar:** Economiza requisições quando um painel financeiro coleta totais de diferentes abas da mesma planilha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchGetSpreadsheetValues(ctx context.Context, in BatchGetSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Ranges` | `[]string` | Sim | Lista de intervalos da planilha em notação A1 ou R1C1 a consultar na ordem informada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |
| `in.MajorDimension` | `string` | Não | Orientação dos dados da planilha: ROWS para linhas ou COLUMNS para colunas. |
| `in.ValueRenderOption` | `string` | Não | Define se os valores lidos vêm formatados, sem formatação ou como fórmulas. |
| `in.DateTimeRenderOption` | `string` | Não | Forma de retorno de datas, horas e durações quando não formatadas como texto. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo os blocos de valores na ordem dos intervalos pedidos, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.BatchGetSpreadsheetValues(ctx, drive.BatchGetSpreadsheetValuesParams{
	SpreadsheetID: "1PlanilhaExemplo01",
	Ranges:        []string{"Resumo!A1:B10", "Custos!A1:C5"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BatchUpdateSpreadsheetValues

Grava valores em múltiplos intervalos de uma planilha Google Sheets de uma só vez.

**Quando usar:** Agiliza rotinas de fechamento diário que preenchem várias abas ou blocos separados da mesma planilha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchUpdateSpreadsheetValues(ctx context.Context, in BatchUpdateSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Data` | `[]json.RawMessage` | Sim | Lista de objetos JSON com os intervalos e valores a atualizar em lote na planilha. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |
| `in.ValueInputOption` | `string` | Sim | Define se o Google Sheets grava o texto literal (RAW) ou interpreta fórmulas e datas (USER_ENTERED). |
| `in.IncludeValuesInResponse` | `*bool` | Não | Retorna os valores efetivamente gravados pela planilha dentro do resultado da atualização. |
| `in.ResponseValueRenderOption` | `string` | Não | Modo de renderização dos valores devolvidos após a gravação na planilha. |
| `in.ResponseDateTimeRenderOption` | `string` | Não | Formato das datas devolvidas quando os valores gravados são incluídos na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a contagem de células atualizadas e valores opcionais retornados, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.BatchUpdateSpreadsheetValues(ctx, drive.BatchUpdateSpreadsheetValuesParams{
	SpreadsheetID:    "1PlanilhaExemplo01",
	ValueInputOption: "USER_ENTERED",
	Data: []json.RawMessage{
		json.RawMessage(`{"range":"Resumo!A2:B2","values":[["Janeiro",1500]]}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ClearSpreadsheetValues

Limpa os valores das células no intervalo informado de uma planilha, preservando a formatação visual.

**Quando usar:** Acione antes de recarregar uma tabela de relatório completa para garantir que nenhuma linha antiga sobre no rodapé.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ClearSpreadsheetValues(ctx context.Context, in ClearSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Range` | `string` | Sim | Intervalo em notação A1 ou R1C1 cujas células serão esvaziadas permanentemente. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando o intervalo limpo na planilha, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.ClearSpreadsheetValues(ctx, drive.ClearSpreadsheetValuesParams{
	SpreadsheetID: "1PlanilhaExemplo01",
	Range:         "Importacao!A2:F500",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CopyFile

Duplica um arquivo no Google Drive informando opcionalmente um novo título pela ferramenta legada (em novos projetos prefira CopyFileAdvanced).

**Quando usar:** Serve para manter compatibilidade com scripts antigos que apenas clonam um modelo de documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CopyFile(ctx context.Context, in CopyFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.NewTitle` | `string` | Não | Título desejado para a nova cópia criada pela ferramenta legada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados básicos da cópia criada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CopyFile(ctx, drive.CopyFileParams{
	FileID:   "1ModeloExemplo01",
	NewTitle: "Proposta Cliente Alpha",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CopyFileAdvanced

Cria uma cópia de um arquivo com controle completo de nome, pasta de destino, descrição, propriedades, favorito e restrições de cópia.

**Quando usar:** Ideal ao gerar contratos ou apresentações a partir de um template já salvando direto na pasta do cliente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CopyFileAdvanced(ctx context.Context, in CopyFileAdvancedParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Name` | `string` | Não | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Parents` | `[]string` | Não | Lista com os identificadores das pastas de destino para o arquivo. |
| `in.Starred` | `*bool` | Não | Marca ou desmarca o arquivo como favorito na conta. |
| `in.Trashed` | `*bool` | Não | Indica se o arquivo deve ser marcado como enviado à lixeira. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.Properties` | `json.RawMessage` | Não | Pares chave e valor personalizados visíveis a todos os aplicativos conectados ao arquivo. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.CreatedTime` | `string` | Não | Data e hora de criação atribuída ao arquivo no formato RFC 3339. |
| `in.Description` | `string` | Não | Resumo descritivo curto associado ao arquivo no Google Drive. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.OcrLanguage` | `string` | Não | Código de idioma ISO 639-1 que orienta o reconhecimento de texto em imagens e PDFs. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.ModifiedTime` | `string` | Não | Timestamp de modificação atribuído ao arquivo copiado em RFC 3339. |
| `in.AppProperties` | `json.RawMessage` | Não | Objeto JSON de pares chave e valor privados, visíveis apenas ao aplicativo que os gravou. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.FolderColorRGB` | `string` | Não | Cor da pasta ou atalho de pasta em código hexadecimal RGB. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.WritersCanShare` | `*bool` | Não | Permite que pessoas com permissão de edição alterem compartilhamentos e permissões do arquivo. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.SupportsTeamDrives` | `*bool` | Não | Parâmetro descontinuado substituído por SupportsAllDrives. |
| `in.EnforceSingleParent` | `*bool` | Não | Parâmetro legado que restringia o arquivo a uma única pasta pai. |
| `in.KeepRevisionForever` | `*bool` | Não | Marca a nova revisão principal para ser mantida permanentemente. |
| `in.IgnoreDefaultVisibility` | `*bool` | Não | Ignora a visibilidade padrão configurada para o domínio ao criar ou copiar o item. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |
| `in.CopyRequiresWriterPermission` | `*bool` | Não | Restringe cópia, impressão e download apenas a quem tem permissão de edição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o novo arquivo gerado e seus metadados, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CopyFileAdvanced(ctx, drive.CopyFileAdvancedParams{
	FileID:      "1ModeloExemplo01",
	Name:        "Contrato 2027 - Alpha",
	Parents:     []string{"1PastaCliente01"},
	Description: "Copia gerada automaticamente",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateComment

Publica um novo comentário em um arquivo do Google Drive, com suporte a trecho citado e âncora no documento.

**Quando usar:** Ajuda times jurídicos ou revisores automáticos a apontar pendências diretamente sobre um documento no Drive.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateComment(ctx context.Context, in CreateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Anchor` | `string` | Não | Texto JSON que descreve a região exata do documento onde o comentário fica ancorado. |
| `in.Content` | `string` | Sim | Texto simples do novo comentário publicado no arquivo. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.QuotedFileContentValue` | `string` | Não | Trecho de conteúdo citado como contexto visual do comentário. |
| `in.QuotedFileContentMIMEType` | `string` | Não | Tipo MIME do trecho citado junto ao comentário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador e os detalhes do comentário publicado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateComment(ctx, drive.CreateCommentParams{
	FileID:  "1DocExemplo01",
	Content: "Revisar clausula de prazo antes do envio.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateDrive

Cria um novo Drive compartilhado na conta Google Workspace com nome, cor ou tema opcionais.

**Quando usar:** Indicado no provisionamento automático de espaços de equipe ao abrir um novo departamento ou cliente grande.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateDrive(ctx context.Context, in CreateDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.Hidden` | `*bool` | Não | Controla se o Drive compartilhado fica oculto na visualização padrão. |
| `in.ThemeID` | `string` | Não | Identificador do tema visual aplicado ao Drive compartilhado. |
| `in.ColorRGB` | `string` | Não | Cor do tema do Drive compartilhado em formato hexadecimal RGB. |
| `in.RequestID` | `string` | Não | Identificador único gerado pelo cliente para tornar a criação do Drive compartilhado idempotente. |
| `in.BackgroundImageFile` | `json.RawMessage` | Não | Objeto JSON com imagem e coordenadas de recorte usadas no plano de fundo do Drive compartilhado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do Drive compartilhado criado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateDrive(ctx, drive.CreateDriveParams{
	Name:      "Operacoes 2027",
	RequestID: "req-drive-2027-01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateFile

Cria um arquivo ou pasta no Google Drive definindo nome, tipo MIME, pastas pai, descrição e arquivo opcional enviado via Composio.

**Quando usar:** Recurso flexível para criar documentos nativos vazios (como Google Docs ou Sheets) ou registrar arquivos enviados pela API de arquivos da Composio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFile(ctx context.Context, in CreateFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Não | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Parents` | `[]string` | Não | Lista com os identificadores das pastas de destino para o arquivo. |
| `in.Starred` | `*bool` | Não | Marca ou desmarca o arquivo como favorito na conta. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.Description` | `string` | Não | Resumo descritivo curto associado ao arquivo no Google Drive. |
| `in.FileToUpload` | `json.RawMessage` | Não | Objeto JSON com a referência do arquivo já enviado ao armazenamento da Composio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados do arquivo ou pasta recém-criada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateFile(ctx, drive.CreateFileParams{
	Name:     "Ata de Reuniao",
	MIMEType: "application/vnd.google-apps.document",
	Parents:  []string{"1PastaEquipe01"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateFileFromText

Gera um novo arquivo no Google Drive gravando diretamente o conteúdo textual fornecido.

**Quando usar:** Rápido para salvar logs, resumos em Markdown, CSVs simples ou notas geradas por automações sem precisar de upload binário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFileFromText(ctx context.Context, in CreateFileFromTextParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileName` | `string` | Sim | Nome atribuído ao arquivo criado ou baixado. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.ParentID` | `string` | Não | Identificador opcional da pasta onde o arquivo de texto será criado. |
| `in.TextContent` | `string` | Sim | Conteúdo textual gravado diretamente no arquivo recém-criado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador e metadados do arquivo criado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateFileFromText(ctx, drive.CreateFileFromTextParams{
	FileName:    "resumo-diario.txt",
	TextContent: "Fechamento concluido sem pendencias.",
	MIMEType:    "text/plain",
	ParentID:    "1PastaLogs01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateFolder

Cria uma nova pasta no Google Drive na raiz ou dentro da pasta pai indicada.

**Quando usar:** Direto ao ponto quando você precisa do retorno bruto da ferramenta de criação de pasta sem a camada extra de MakeFolder.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFolder(ctx context.Context, in CreateFolderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.ParentID` | `string` | Não | Identificador opcional da pasta mãe onde a nova pasta ficará. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados da pasta criada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateFolder(ctx, drive.CreateFolderParams{
	Name:     "Notas Fiscais 2027",
	ParentID: "1PastaFinanceiro01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePermission

Adiciona uma permissão de acesso em um arquivo ou Drive compartilhado, podendo notificar por e-mail, liberar acesso público com type anyone ou transferir a propriedade do item sem travas extras.

**Quando usar:** Utilize quando precisar de opções avançadas como data de expiração, acesso de administrador de domínio ou controle fino que o atalho Share não expõe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePermission(ctx context.Context, in CreatePermissionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Role` | `string` | Sim | Nível de acesso atribuído, como reader, commenter, writer, organizer, fileOrganizer ou owner. |
| `in.Type` | `string` | Sim | Tipo de destinatário que receberá acesso: user, group, domain ou anyone. |
| `in.Domain` | `string` | Não | Domínio Google Workspace que receberá a permissão, como example.com. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.EmailAddress` | `string` | Não | Endereço de e-mail da pessoa ou grupo que receberá acesso ao arquivo. |
| `in.EmailMessage` | `string` | Não | Mensagem personalizada em texto puro incluída no e-mail de notificação do compartilhamento. |
| `in.ExpirationTime` | `string` | Não | Momento em RFC 3339 em que a permissão criada expira automaticamente. |
| `in.TransferOwnership` | `*bool` | Não | Quando verdadeiro, transfere a propriedade definitiva do arquivo ao destinatário indicado. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.AllowFileDiscovery` | `*bool` | Não | Indica se o item pode aparecer em pesquisas de domínio ou públicas quando compartilhado. |
| `in.MoveToNewOwnersRoot` | `*bool` | Não | Move o item para a raiz do novo proprietário quando fora de Drive compartilhado. |
| `in.SendNotificationEmail` | `*bool` | Não | Controla o envio de e-mail de aviso pelo Google Drive ao compartilhar com pessoas ou grupos. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador e os atributos da permissão criada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
notificar := false
res, _, err := client.CreatePermission(ctx, drive.CreatePermissionParams{
	FileID:                "1ArquivoExemplo01",
	Type:                  "user",
	Role:                  "writer",
	EmailAddress:          "ana@example.com",
	SendNotificationEmail: &notificar,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreatePermissionsBatch

Aplica várias regras de compartilhamento em lote, podendo conceder acesso a múltiplos usuários, grupos, domínios ou links públicos de uma só vez.

**Quando usar:** Prático ao liberar uma pasta de projeto inteira para todos os integrantes de uma equipe recém-formada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreatePermissionsBatch(ctx context.Context, in CreatePermissionsBatchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Permissions` | `[]json.RawMessage` | Sim | Lista de objetos JSON com cada permissão a aplicar em lote. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o resultado consolidado das permissões processadas, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreatePermissionsBatch(ctx, drive.CreatePermissionsBatchParams{
	Permissions: []json.RawMessage{
		json.RawMessage(`{"file_id":"1PastaProjeto01","type":"user","role":"reader","email_address":"ana@example.com"}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateReply

Adiciona uma resposta a um comentário existente em um arquivo, podendo também resolver ou reabrir a discussão.

**Quando usar:** Útil para registrar no próprio documento que um ajuste pedido por um revisor já foi concluído.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateReply(ctx context.Context, in CreateReplyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Action` | `string` | Não | Ação aplicada pela resposta sobre o comentário pai, como resolve ou reopen. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Content` | `string` | Sim | Texto simples da resposta enviada ao comentário. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados da resposta registrada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateReply(ctx, drive.CreateReplyParams{
	FileID:    "1DocExemplo01",
	CommentID: "AAABBBCCC01",
	Content:   "Ajuste aplicado conforme solicitado.",
	Action:    "resolve",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateShortcut

Cria um atalho no Google Drive apontando para outro arquivo ou pasta sem duplicar o conteúdo original.

**Quando usar:** Ajuda a organizar o mesmo documento em pastas de equipes diferentes mantendo uma única fonte editável.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateShortcut(ctx context.Context, in CreateShortcutParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.TargetID` | `string` | Sim | Identificador do arquivo ou pasta real para onde o atalho aponta. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.KeepRevisionForever` | `*bool` | Não | Marca a nova revisão principal para ser mantida permanentemente. |
| `in.IgnoreDefaultVisibility` | `*bool` | Não | Ignora a visibilidade padrão configurada para o domínio ao criar ou copiar o item. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do atalho criado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateShortcut(ctx, drive.CreateShortcutParams{
	Name:     "Atalho Politica Comercial",
	TargetID: "1DocPolitica01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateTeamDrive

Cria um Team Drive pela ação descontinuada da API antiga (substituída por CreateDrive).

**Quando usar:** Reserve exclusivamente para manter integrações históricas que ainda referenciam o modelo antigo de Team Drive.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateTeamDrive(ctx context.Context, in CreateTeamDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.ThemeID` | `string` | Não | Identificador do tema visual aplicado ao Drive compartilhado. |
| `in.ColorRGB` | `string` | Não | Cor do tema do Drive compartilhado em formato hexadecimal RGB. |
| `in.RequestID` | `string` | Não | Identificador único gerado pelo cliente para tornar a criação do Drive compartilhado idempotente. |
| `in.BackgroundImageFile` | `json.RawMessage` | Não | Objeto JSON com imagem e coordenadas de recorte usadas no plano de fundo do Drive compartilhado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o objeto do Team Drive criado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.CreateTeamDrive(ctx, drive.CreateTeamDriveParams{
	Name:      "Equipe Legada",
	RequestID: "req-team-2027-01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteChild

Remove a associação de um arquivo filho de dentro de uma pasta usando a API v2, sem apagar o arquivo do Drive se ele tiver outro vínculo.

**Quando usar:** Aplicável em rotinas de reorganização herdadas da API v2 que manipulam listas de filhos por pasta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteChild(ctx context.Context, in DeleteChildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.ChildID` | `string` | Sim | Identificador do arquivo ou pasta filha vinculada à pasta informada. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.FolderID` | `string` | Sim | Identificador único da pasta no Google Drive. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.EnforceSingleParent` | `*bool` | Não | Parâmetro legado que restringia o arquivo a uma única pasta pai. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a desvinculação do item filho, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteChild(ctx, drive.DeleteChildParams{
	FolderID: "1PastaOrigem01",
	ChildID:  "1ArquivoExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteComment

Exclui permanentemente um comentário de um arquivo sem possibilidade de recuperação pela lixeira.

**Quando usar:** Acione ao remover anotações temporárias ou dados sensíveis registrados por engano em um documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteComment(ctx context.Context, in DeleteCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a remoção definitiva do comentário, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteComment(ctx, drive.DeleteCommentParams{
	FileID:    "1DocExemplo01",
	CommentID: "AAABBBCCC01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteDrive

Remove definitivamente um Drive compartilhado; quando AllowItemDeletion é verdadeiro, apaga também os itens internos sem recuperação.

**Quando usar:** Executado no encerramento formal de projetos ou áreas após o arquivamento completo dos documentos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteDrive(ctx context.Context, in DeleteDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.DriveID` | `string` | Sim | Identificador do Drive compartilhado alvo da operação. |
| `in.AllowItemDeletion` | `*bool` | Não | Permite apagar o Drive compartilhado mesmo que ainda contenha itens internos. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a exclusão do Drive compartilhado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteDrive(ctx, drive.DeleteDriveParams{
	DriveID: "0ADriveExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteFile

Apaga um arquivo de forma permanente e irreversível, pulando a lixeira, pela ação legada (prefira DeleteFileOrFolder ou TrashFile quando quiser reversibilidade).

**Quando usar:** Mantido para sistemas antigos que já utilizavam esta rota de exclusão definitiva de arquivos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteFile(ctx context.Context, in DeleteFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.EnforceSingleParent` | `*bool` | Não | Parâmetro legado que restringia o arquivo a uma única pasta pai. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a exclusão definitiva do arquivo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteFile(ctx, drive.DeleteFileParams{
	FileID: "1ArquivoTemporario01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteFileOrFolder

Exclui permanentemente um arquivo ou uma pasta inteira do Google Drive sem enviá-los para a lixeira.

**Quando usar:** Use em políticas de expurgo definitivo após prazo de retenção; para remoção reversível, prefira TrashFile.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteFileOrFolder(ctx context.Context, in DeleteFileOrFolderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando que o arquivo ou pasta foi apagado permanentemente, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
suportaDrives := true
res, _, err := client.DeleteFileOrFolder(ctx, drive.DeleteFileOrFolderParams{
	FileID:            "1PastaTemporaria01",
	SupportsAllDrives: &suportaDrives,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteParent

Retira uma pasta pai da lista de pastas associadas a um arquivo através da API v2.

**Quando usar:** Empregado em fluxos antigos da API v2 para desvincular um arquivo de uma pasta anterior após movê-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteParent(ctx context.Context, in DeleteParentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.ParentID` | `string` | Sim | Identificador da pasta pai que será desvinculada do arquivo. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.EnforceSingleParent` | `*bool` | Não | Parâmetro legado que restringia o arquivo a uma única pasta pai. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a remoção da referência de pasta pai, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteParent(ctx, drive.DeleteParentParams{
	FileID:   "1ArquivoExemplo01",
	ParentID: "1PastaAntiga01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeletePermission

Revoga imediatamente uma permissão de acesso específica de um arquivo, pasta ou Drive compartilhado.

**Quando usar:** Essencial no desligamento de colaboradores ou ao encerrar o acesso de um fornecedor externo a uma pasta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeletePermission(ctx context.Context, in DeletePermissionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PermissionID` | `string` | Sim | Identificador único da permissão de acesso no arquivo. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando que a permissão foi revogada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeletePermission(ctx, drive.DeletePermissionParams{
	FileID:       "1ArquivoExemplo01",
	PermissionID: "01234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteProperty

Remove uma propriedade personalizada de chave e valor de um arquivo via API v2.

**Quando usar:** Útil para limpar etiquetas técnicas obsoletas gravadas em arquivos por integrações da API v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteProperty(ctx context.Context, in DeletePropertyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.Visibility` | `string` | Não | Define se a propriedade personalizada é pública (PUBLIC) ou privada ao aplicativo (PRIVATE). |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.PropertyKey` | `string` | Sim | Nome da chave da propriedade personalizada vinculada ao arquivo. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a exclusão da propriedade, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteProperty(ctx, drive.DeletePropertyParams{
	FileID:      "1ArquivoExemplo01",
	PropertyKey: "lote_importacao",
	Visibility:  "PRIVATE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteReply

Apaga definitivamente uma resposta vinculada a um comentário de arquivo, sem opção de desfazer.

**Quando usar:** Serve para eliminar respostas duplicadas ou publicadas por engano em revisões de documentos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteReply(ctx context.Context, in DeleteReplyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.ReplyID` | `string` | Sim | Identificador único da resposta dentro do comentário. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a remoção definitiva da resposta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteReply(ctx, drive.DeleteReplyParams{
	FileID:    "1DocExemplo01",
	CommentID: "AAABBBCCC01",
	ReplyID:   "AAABBBDDD01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteRevision

Remove permanentemente uma revisão histórica específica de um arquivo binário, sem possibilidade de restauração.

**Quando usar:** Aplicado em rotinas de conformidade ou limpeza de versões antigas e pesadas de arquivos binários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteRevision(ctx context.Context, in DeleteRevisionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.RevisionID` | `string` | Sim | Identificador único da revisão histórica do arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando que a revisão foi apagada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteRevision(ctx, drive.DeleteRevisionParams{
	FileID:     "1BinarioExemplo01",
	RevisionID: "42",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteTeamDrive

Exclui permanentemente um Team Drive usando a ferramenta descontinuada (substituída por DeleteDrive).

**Quando usar:** Usado apenas na manutenção de automações antigas construídas antes da migração para Drives compartilhados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteTeamDrive(ctx context.Context, in DeleteTeamDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.TeamDriveID` | `string` | Sim | Identificador do Team Drive legado alvo da operação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a exclusão do Team Drive, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DeleteTeamDrive(ctx, drive.DeleteTeamDriveParams{
	TeamDriveID: "0ATeamDriveExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.Download

Obtém o conteúdo em bytes ou a URL assinada de download de um arquivo do Google Drive, exportando automaticamente quando ExportMIMEType é preenchido.

**Quando usar:** Escolha quando quiser inspecionar metadados, ler pequenos arquivos em memória ou decidir depois como baixar a URL assinada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) Download(ctx context.Context, req DownloadRequest) (DownloadResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `req.FileID` | `string` | Sim | Identificador obrigatório do arquivo no Google Drive a ser baixado ou exportado. |
| `req.ExportMIMEType` | `string` | Não | Formato MIME desejado ao exportar documentos nativos do Google Docs, Sheets ou Slides (como application/pdf); quando vazio, baixa o arquivo original. |
| `req.IdleTimeout` | `time.Duration` | Não | Tempo máximo sem tráfego de rede durante DownloadTo antes de cancelar; quando omitido ou menor que zero, usa DefaultDownloadIdleTimeout. |

**Retorno:** `(DownloadResult, error)`. DownloadResult com nome, tipo MIME, bytes inline ou URL assinada e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileID` | `string` | Identificador do arquivo no Google Drive que foi solicitado. |
| `Name` | `string` | Nome do arquivo informado pela resposta da ferramenta quando disponível. |
| `MIMEType` | `string` | Tipo MIME efetivo do arquivo baixado ou do formato exportado. |
| `DownloadURL` | `string` | Endereço temporário assinado gerado pela Composio para transferência em fluxo, ocultado em String e em mensagens de erro. |
| `Content` | `[]byte` | Bytes brutos do arquivo quando a ferramenta devolve o conteúdo diretamente na resposta. |
| `BytesWritten` | `int64` | Quantidade total de bytes gravados no destino por DownloadTo. |
| `LogID` | `string` | Identificador do registro de execução na Composio para depuração e suporte. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela ferramenta na Composio. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A resposta chegou sem conteúdo inline e sem endereço de download em nenhum formato esperado.
- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, err := client.Download(ctx, drive.DownloadRequest{
	FileID:         "1DocExemplo01",
	ExportMIMEType: "application/pdf",
})
if err != nil {
	return err
}
fmt.Println(res.String())
```

### Client.DownloadFile

Solicita à Composio o download de um arquivo do Google Drive, devolvendo conteúdo inline ou link assinado em JSON bruto.

**Quando usar:** Escolha quando desejar manipular diretamente a resposta bruta da ferramenta em vez de usar os atalhos Download ou DownloadTo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadFile(ctx context.Context, in DownloadFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a referência de download ou o conteúdo retornado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DownloadFile(ctx, drive.DownloadFileParams{
	FileID: "1ArquivoExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadFileOperation

Inicia uma operação assíncrona de download de um arquivo ou de uma revisão específica no Google Drive.

**Quando usar:** Adequado para arquivos grandes ou exportações que o Google Drive processa por operação de longa duração.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadFileOperation(ctx context.Context, in DownloadFileOperationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.RevisionID` | `string` | Não | Identificador único da revisão histórica do arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o estado e os detalhes da operação de download, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DownloadFileOperation(ctx, drive.DownloadFileOperationParams{
	FileID:   "1VideoExemplo01",
	MIMEType: "video/mp4",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadFileRevision

Baixa o conteúdo de uma revisão histórica específica de um arquivo armazenado no Google Drive.

**Quando usar:** Indispensável em auditorias ou comparações entre a versão publicada hoje e uma versão anterior do mesmo documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadFileRevision(ctx context.Context, in DownloadFileRevisionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.FileName` | `string` | Não | Nome atribuído ao arquivo criado ou baixado. |
| `in.RevisionID` | `string` | Sim | Identificador único da revisão histórica do arquivo. |
| `in.AcknowledgeAbuse` | `*bool` | Não | Confirmação explícita exigida pelo Google para baixar arquivo marcado como potencial abuso ou malware. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a referência ou os dados da revisão baixada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DownloadFileRevision(ctx, drive.DownloadFileRevisionParams{
	FileID:     "1ArquivoExemplo01",
	RevisionID: "12",
	FileName:   "contrato-v12.pdf",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadFileV2

Recupera o conteúdo de um arquivo pela rota legada de download (prefira Download, DownloadTo ou DownloadFile).

**Quando usar:** Mantido apenas para compatibilidade com integrações existentes que já dependiam da resposta v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadFileV2(ctx context.Context, in DownloadFileV2Params) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o payload de download no formato legado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.DownloadFileV2(ctx, drive.DownloadFileV2Params{
	FileID: "1ArquivoExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadTo

Baixa ou exporta um arquivo do Google Drive e grava os bytes diretamente no escritor de destino, validando integridade de tamanho e tempo de inatividade sem vazar URLs assinadas.

**Quando usar:** Recomendado para salvar arquivos grandes em disco ou encaminhar o conteúdo direto para uma resposta HTTP sem acumular bytes em memória.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadTo(ctx context.Context, req DownloadRequest, w io.Writer) (DownloadResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `req.FileID` | `string` | Sim | Identificador obrigatório do arquivo no Google Drive a ser baixado ou exportado. |
| `req.ExportMIMEType` | `string` | Não | Formato MIME desejado ao exportar documentos nativos do Google Docs, Sheets ou Slides (como application/pdf); quando vazio, baixa o arquivo original. |
| `req.IdleTimeout` | `time.Duration` | Não | Tempo máximo sem tráfego de rede durante DownloadTo antes de cancelar; quando omitido ou menor que zero, usa DefaultDownloadIdleTimeout. |
| `w` | `io.Writer` | Sim | Escritor io.Writer onde os bytes baixados serão gravados sequencialmente. |

**Retorno:** `(DownloadResult, error)`. DownloadResult com total de bytes gravados e metadados do arquivo, mais eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileID` | `string` | Identificador do arquivo no Google Drive que foi solicitado. |
| `Name` | `string` | Nome do arquivo informado pela resposta da ferramenta quando disponível. |
| `MIMEType` | `string` | Tipo MIME efetivo do arquivo baixado ou do formato exportado. |
| `DownloadURL` | `string` | Endereço temporário assinado gerado pela Composio para transferência em fluxo, ocultado em String e em mensagens de erro. |
| `Content` | `[]byte` | Bytes brutos do arquivo quando a ferramenta devolve o conteúdo diretamente na resposta. |
| `BytesWritten` | `int64` | Quantidade total de bytes gravados no destino por DownloadTo. |
| `LogID` | `string` | Identificador do registro de execução na Composio para depuração e suporte. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela ferramenta na Composio. |

**Erros para tratar:**

- `ErrIncompleteDownload`: A conexão terminou antes de entregar todos os bytes anunciados no cabeçalho Content-Length.
- `ErrUnrecognizedResponse`: A resposta inicial da ferramenta não trouxe conteúdo nem URL assinada utilizável.
- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
var destino bytes.Buffer
res, err := client.DownloadTo(ctx, drive.DownloadRequest{
	FileID: "1ArquivoExemplo01",
}, &destino)
if err != nil {
	return err
}
fmt.Println(res.BytesWritten, destino.Len())
```

### Client.EditFile

Sobrescreve o conteúdo textual de um arquivo já existente no Google Drive mantendo o mesmo identificador.

**Quando usar:** Prático para atualizar relatórios de texto, arquivos CSV ou notas de status gerados periodicamente sem criar cópias.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EditFile(ctx context.Context, in EditFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Content` | `string` | Sim | Novo conteúdo textual que sobrescreverá o arquivo existente. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados atualizados do arquivo editado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.EditFile(ctx, drive.EditFileParams{
	FileID:   "1ArquivoTexto01",
	Content:  "Status atualizado: operacao normal.",
	MIMEType: "text/plain",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.EmptyTrash

Esvazia a lixeira de forma permanente e irreversível, apagando todos os arquivos descartados da conta ou do Drive compartilhado indicado.

**Quando usar:** Execute apenas em rotinas controladas de liberação de espaço de armazenamento após validar que nada na lixeira precisa ser recuperado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) EmptyTrash(ctx context.Context, in EmptyTrashParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.DriveID` | `string` | Não | Identificador do Drive compartilhado alvo da operação. |
| `in.EnforceSingleParent` | `*bool` | Não | Parâmetro legado que restringia o arquivo a uma única pasta pai. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando que a lixeira foi esvaziada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.EmptyTrash(ctx, drive.EmptyTrashParams{
	DriveID: "0ADriveExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ExportWorkspaceFile

Converte e exporta um documento nativo do Google Docs, Sheets ou Slides para o formato MIME escolhido, como PDF, DOCX ou CSV.

**Quando usar:** Usado ao gerar faturas em PDF a partir de Google Docs ou extrair planilhas do Google Sheets em CSV para importação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ExportWorkspaceFile(ctx context.Context, in ExportWorkspaceFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.MIMEType` | `string` | Sim | Tipo MIME do arquivo ou do formato de exportação desejado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o arquivo exportado ou URL assinada de download, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.ExportWorkspaceFile(ctx, drive.ExportWorkspaceFileParams{
	FileID:   "1DocExemplo01",
	MIMEType: "application/pdf",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.FindFile

Executa pesquisas avançadas de arquivos e pastas usando a sintaxe de consulta do Google Drive, ordenação e suporte a Drives compartilhados.

**Quando usar:** Prefira quando quiser controlar todos os parâmetros originais de busca e ler campos personalizados que Search não decodifica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindFile(ctx context.Context, in FindFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Q` | `string` | Não | Expressão de filtro na sintaxe de consulta do Google Drive. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Spaces` | `string` | Não | Lista separada por vírgulas dos espaços pesquisados, como drive e appDataFolder. |
| `in.Corpora` | `string` | Não | Conjunto de coleções incluído na consulta, como user, drive, domain ou allDrives. |
| `in.DriveID` | `string` | Não | Identificador do Drive compartilhado alvo da operação. |
| `in.OrderBy` | `string` | Não | Chaves de ordenação separadas por vírgula, como modifiedTime desc ou name. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.FolderID` | `string` | Não | Identificador único da pasta no Google Drive. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.PagetokenDropped` | `*bool` | Não | Sinalização interna indicando que um token de página inválido foi ignorado. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.OriginalEmailQuery` | `string` | Não | Consulta original contendo e-mail antes da transformação interna. |
| `in.EditorsFieldRemoved` | `*bool` | Não | Sinalização interna indicando que o campo de editores foi removido da consulta original. |
| `in.EmailQueryTransformed` | `*bool` | Não | Sinalização interna indicando que uma consulta por e-mail foi adaptada automaticamente. |
| `in.OrderbySizeTransformed` | `*bool` | Não | Sinalização interna indicando ajuste automático na ordenação por tamanho. |
| `in.OriginalBareTextQuery` | `string` | Não | Texto original da pesquisa livre antes da normalização pela ferramenta. |
| `in.IncludeItemsFromAllDrives` | `*bool` | Não | Inclui arquivos e pastas de Drives compartilhados além do Meu Drive. |
| `in.EmailaddressFieldRemoved` | `*bool` | Não | Sinalização interna indicando que o campo de endereço de e-mail foi retirado da consulta. |
| `in.OriginalInvalidPagetoken` | `string` | Não | Token de página inválido recebido originalmente e descartado na chamada. |
| `in.BareTextQueryTransformed` | `*bool` | Não | Sinalização interna que indica se uma busca em texto livre foi convertida em filtro do Drive. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo a lista paginada de arquivos em JSON bruto e próximo token, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(25)
res, _, err := client.FindFile(ctx, drive.FindFileParams{
	Q:        "name contains 'Contrato' and trashed = false",
	PageSize: &limite,
	OrderBy:  "modifiedTime desc",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.FindFolder

Localiza pastas no Google Drive filtrando por nome exato, trecho do nome, pasta pai, favoritos ou data de modificação.

**Quando usar:** Facilita encontrar a pasta de um cliente antes de gravar novos documentos sem precisar montar manualmente a sintaxe de consulta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FindFolder(ctx context.Context, in FindFolderParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Starred` | `*bool` | Não | Marca ou desmarca o arquivo como favorito na conta. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.NameExact` | `string` | Não | Nome exato da pasta que se deseja localizar. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.NameContains` | `string` | Não | Trecho que precisa estar presente no nome da pasta buscada. |
| `in.ModifiedAfter` | `string` | Não | Filtra pastas modificadas depois da data e hora informadas em RFC 3339. |
| `in.ParentFolderID` | `string` | Não | Identificador da pasta superior onde a busca ou o upload deve ocorrer. |
| `in.NameNotContains` | `string` | Não | Trecho que não pode constar no nome das pastas retornadas. |
| `in.FullTextContains` | `string` | Não | Trecho de texto que deve aparecer no nome ou na descrição da pasta procurada. |
| `in.FullTextNotContains` | `string` | Não | Trecho de texto que exclui pastas quando encontrado no nome ou descrição. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as pastas encontradas e cursor de paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.FindFolder(ctx, drive.FindFolderParams{
	NameContains:   "Financeiro",
	ParentFolderID: "1PastaRaiz01",
	PageSize:       &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GenerateIDs

Reserva antecipadamente uma quantidade de identificadores válidos do Google Drive para uso em criações futuras.

**Quando usar:** Útil em sistemas offline ou de sincronização idempotente que precisam gravar o ID do arquivo localmente antes do upload.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GenerateIDs(ctx context.Context, in GenerateIDsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Type` | `string` | Não | Tipo de recurso para o qual os IDs serão gerados, como files ou shortcuts. |
| `in.Count` | `*int64` | Não | Quantidade de identificadores pré-gerados solicitada na chamada. |
| `in.Space` | `string` | Não | Espaço do Google Drive onde os identificadores gerados poderão ser usados, como drive ou appDataFolder. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista de identificadores gerados e o espaço associado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
qtd := int64(5)
res, _, err := client.GenerateIDs(ctx, drive.GenerateIDsParams{
	Count: &qtd,
	Space: "drive",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetAbout

Consulta dados da conta conectada, cota total e usada de armazenamento, limites de upload e formatos de importação e exportação aceitos.

**Quando usar:** Consulte antes de iniciar grandes backups para verificar se há espaço livre suficiente na conta Google Drive.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAbout(ctx context.Context, in GetAboutParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o resumo da conta e limites de armazenamento, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetAbout(ctx, drive.GetAboutParams{
	Fields: "user,storageQuota",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetApp

Obtém metadados de um aplicativo de terceiros instalado ou integrado ao Google Drive pelo identificador.

**Quando usar:** Auxilia em auditorias de integrações conectadas à conta Google Drive de uma empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetApp(ctx context.Context, in GetAppParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.AppID` | `string` | Sim | Identificador do aplicativo registrado no Google Drive. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com nome, tipos suportados e dados do aplicativo consultado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetApp(ctx, drive.GetAppParams{
	AppID: "123456789012",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetChange

Busca uma única alteração histórica pelo ID usando a rota descontinuada da API v2 (prefira ListChanges com token de página).

**Quando usar:** Mantido somente para compatibilidade com sincronizadores legados construídos sobre a API v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChange(ctx context.Context, in GetChangeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.DriveID` | `string` | Não | Identificador do Drive compartilhado alvo da operação. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.ChangeID` | `string` | Sim | Identificador numérico da alteração específica a consultar na API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.TeamDriveID` | `string` | Não | Identificador do Team Drive legado alvo da operação. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.SupportsTeamDrives` | `*bool` | Não | Parâmetro descontinuado substituído por SupportsAllDrives. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os detalhes da alteração localizada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetChange(ctx, drive.GetChangeParams{
	ChangeID: "10542",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetChangesStartPageToken

Retorna o token de página inicial que marca o ponto de partida para acompanhar mudanças futuras na conta ou em um Drive compartilhado.

**Quando usar:** Chame uma única vez ao configurar um sincronizador incremental ou antes de abrir um canal com WatchChanges.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChangesStartPageToken(ctx context.Context, in GetChangesStartPageTokenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.DriveID` | `string` | Não | Identificador do Drive compartilhado alvo da operação. |
| `in.TeamDriveID` | `string` | Não | Identificador do Team Drive legado alvo da operação. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.SupportsTeamDrives` | `*bool` | Não | Parâmetro descontinuado substituído por SupportsAllDrives. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o startPageToken inicial, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
suportaDrives := true
res, _, err := client.GetChangesStartPageToken(ctx, drive.GetChangesStartPageTokenParams{
	SupportsAllDrives: &suportaDrives,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetChild

Confirma pela API v2 se um determinado arquivo ou subpasta está vinculado como filho de uma pasta específica.

**Quando usar:** Serve para checagens pontuais de hierarquia em integrações legadas que ainda operam sobre referências v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetChild(ctx context.Context, in GetChildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.ChildID` | `string` | Sim | Identificador do arquivo ou pasta filha vinculada à pasta informada. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.FolderID` | `string` | Sim | Identificador único da pasta no Google Drive. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a referência do item filho caso o vínculo exista, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetChild(ctx, drive.GetChildParams{
	FolderID: "1PastaExemplo01",
	ChildID:  "1ArquivoExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetComment

Recupera o texto, autor, estado e respostas de um comentário específico em um arquivo.

**Quando usar:** Chame ao abrir os detalhes de uma discussão identificada previamente em ListComments.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetComment(ctx context.Context, in GetCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |
| `in.IncludeDeleted` | `*bool` | Não | Inclui comentários ou respostas já apagados no retorno da consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o objeto completo do comentário, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
incluirApagados := false
res, _, err := client.GetComment(ctx, drive.GetCommentParams{
	FileID:         "1DocExemplo01",
	CommentID:      "AAABBBCCC01",
	IncludeDeleted: &incluirApagados,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetDocument

Lê a estrutura completa, parágrafos, tabelas e abas opcionais de um documento nativo do Google Docs.

**Quando usar:** Ideal para extrair texto estruturado, revisar cláusulas ou alimentar bases de conhecimento diretamente de um Google Docs.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDocument(ctx context.Context, in GetDocumentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.DocumentID` | `string` | Sim | Identificador único do documento nativo do Google Docs. |
| `in.IncludeTabsContent` | `*bool` | Não | Quando verdadeiro, devolve o conteúdo estruturado de todas as abas do documento. |
| `in.SuggestionsViewMode` | `string` | Não | Define como sugestões de edição aparecem no documento retornado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o JSON estruturado do documento Google Docs, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
incluirAbas := true
res, _, err := client.GetDocument(ctx, drive.GetDocumentParams{
	DocumentID:         "1DocExemplo01",
	IncludeTabsContent: &incluirAbas,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetDrive

Consulta nome, aparência, restrições e capacidades de um Drive compartilhado específico.

**Quando usar:** Verifique antes de atualizar políticas ou conferir se membros externos podem acessar um Drive compartilhado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDrive(ctx context.Context, in GetDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.DriveID` | `string` | Sim | Identificador do Drive compartilhado alvo da operação. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados completos do Drive compartilhado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetDrive(ctx, drive.GetDriveParams{
	DriveID: "0ADriveExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetFileMetadata

Obtém os metadados completos de um arquivo ou pasta, como nome, tamanho, proprietários, pastas pai, links e rótulos.

**Quando usar:** Consulte após receber um webhook ou antes de baixar um arquivo para checar tipo MIME, data de alteração e tamanho.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetFileMetadata(ctx context.Context, in GetFileMetadataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados solicitados do arquivo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
suportaDrives := true
res, _, err := client.GetFileMetadata(ctx, drive.GetFileMetadataParams{
	FileID:            "1ArquivoExemplo01",
	Fields:            "id,name,mimeType,size,modifiedTime",
	SupportsAllDrives: &suportaDrives,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetFileProperty

Lê o valor de uma propriedade personalizada específica gravada em um arquivo via API v2.

**Quando usar:** Útil para recuperar um identificador externo (como número de pedido) armazenado diretamente nos metadados v2 do arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetFileProperty(ctx context.Context, in GetFilePropertyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Visibility` | `string` | Não | Define se a propriedade personalizada é pública (PUBLIC) ou privada ao aplicativo (PRIVATE). |
| `in.PropertyKey` | `string` | Sim | Nome da chave da propriedade personalizada vinculada ao arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a chave, valor e visibilidade da propriedade, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetFileProperty(ctx, drive.GetFilePropertyParams{
	FileID:      "1ArquivoExemplo01",
	PropertyKey: "contrato",
	Visibility:  "PRIVATE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetFileV2

Busca metadados de um arquivo no formato antigo da API v2 (ação descontinuada; prefira GetFileMetadata).

**Quando usar:** Restrito a clientes legados que ainda esperam nomes de campos exclusivos da API v2 do Google Drive.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetFileV2(ctx context.Context, in GetFileV2Params) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.Projection` | `string` | Não | Parâmetro legado da API v2 que escolhia o conjunto de campos retornado. |
| `in.RevisionID` | `string` | Não | Identificador único da revisão histórica do arquivo. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.AcknowledgeAbuse` | `*bool` | Não | Confirmação explícita exigida pelo Google para baixar arquivo marcado como potencial abuso ou malware. |
| `in.UpdateViewedDate` | `*bool` | Não | Parâmetro legado que atualizava a data de última visualização pelo usuário. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.SupportsTeamDrives` | `*bool` | Não | Parâmetro descontinuado substituído por SupportsAllDrives. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o objeto do arquivo no formato da API v2, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetFileV2(ctx, drive.GetFileV2Params{
	FileID: "1ArquivoExemplo01",
	Fields: "id,title,mimeType",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetForm

Carrega o título, descrição, perguntas e configurações de um formulário do Google Forms.

**Quando usar:** Ajuda a mapear os IDs de cada pergunta antes de interpretar as respostas devolvidas por ListFormResponses.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetForm(ctx context.Context, in GetFormParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FormID` | `string` | Sim | Identificador único do formulário do Google Forms. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a definição estruturada do Google Forms, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetForm(ctx, drive.GetFormParams{
	FormID: "1FormExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetParent

Verifica pela API v2 a referência entre um arquivo e uma pasta pai específica.

**Quando usar:** Empregado em auditorias de sistemas legados baseados na estrutura de pais da API v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetParent(ctx context.Context, in GetParentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.ParentID` | `string` | Sim | Identificador da pasta pai cuja referência será consultada. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados da referência da pasta pai, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetParent(ctx, drive.GetParentParams{
	FileID:   "1ArquivoExemplo01",
	ParentID: "1PastaExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPermission

Inspeciona os detalhes de uma permissão de acesso individual, incluindo papel, destinatário, expiração e herança.

**Quando usar:** Consulte antes de alterar ou revogar um acesso para confirmar se a permissão é direta ou herdada de uma pasta superior.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPermission(ctx context.Context, in GetPermissionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PermissionID` | `string` | Sim | Identificador único da permissão de acesso no arquivo. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados completos da permissão consultada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetPermission(ctx, drive.GetPermissionParams{
	FileID:       "1ArquivoExemplo01",
	PermissionID: "01234567890123456789",
	Fields:       "id,type,role,emailAddress,expirationTime",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPermissionIDForEmail

Converte um endereço de e-mail no identificador numérico de permissão usado pelo Google Drive.

**Quando usar:** Útil para cruzar e-mails do seu cadastro de usuários com as permissões retornadas em auditorias de acesso.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPermissionIDForEmail(ctx context.Context, in GetPermissionIDForEmailParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Email` | `string` | Sim | Endereço de e-mail usado para localizar o identificador de permissão correspondente. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador de permissão correspondente ao e-mail, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetPermissionIDForEmail(ctx, drive.GetPermissionIDForEmailParams{
	Email: "ana@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPresentation

Obtém os slides, layouts, textos e metadados de uma apresentação do Google Slides.

**Quando usar:** Permite inspecionar textos de slides ou descobrir os identificadores de página antes de gerar miniaturas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPresentation(ctx context.Context, in GetPresentationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.PresentationID` | `string` | Sim | Identificador único da apresentação do Google Slides extraído da URL. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo a estrutura completa da apresentação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetPresentation(ctx, drive.GetPresentationParams{
	PresentationID: "1SlidesExemplo01",
	Fields:         "presentationId,title,slides.objectId",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPresentationPageThumbnail

Gera a URL da imagem miniatura de um slide específico de uma apresentação do Google Slides no tamanho escolhido.

**Quando usar:** Ótimo para exibir pré-visualizações de apresentações comerciais dentro de um portal interno ou CRM.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPresentationPageThumbnail(ctx context.Context, in GetPresentationPageThumbnailParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.PageObjectID` | `string` | Sim | Identificador do objeto de slide, layout ou página de notas na apresentação. |
| `in.ThumbnailSize` | `string` | Não | Largura máxima da miniatura do slide preservando proporção, como SMALL, MEDIUM ou LARGE. |
| `in.PresentationID` | `string` | Sim | Identificador único da apresentação do Google Slides extraído da URL. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a URL temporária e dimensões da miniatura gerada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetPresentationPageThumbnail(ctx, drive.GetPresentationPageThumbnailParams{
	PresentationID: "1SlidesExemplo01",
	PageObjectID:   "p_slide_01",
	ThumbnailSize:  "MEDIUM",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetReply

Busca o texto, autor e datas de uma resposta individual pertencente a um comentário de arquivo.

**Quando usar:** Utilizado ao exibir uma resposta específica referenciada por ID em notificações ou histórico de revisão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetReply(ctx context.Context, in GetReplyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.ReplyID` | `string` | Sim | Identificador único da resposta dentro do comentário. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |
| `in.IncludeDeleted` | `*bool` | Não | Inclui comentários ou respostas já apagados no retorno da consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados completos da resposta encontrada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetReply(ctx, drive.GetReplyParams{
	FileID:    "1DocExemplo01",
	CommentID: "AAABBBCCC01",
	ReplyID:   "AAABBBDDD01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetRevision

Consulta os metadados de uma revisão específica de um arquivo, incluindo autor da alteração, tamanho e retenção.

**Quando usar:** Apoia verificações de histórico para saber quem alterou um documento importante e se a revisão está protegida contra exclusão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetRevision(ctx context.Context, in GetRevisionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.RevisionID` | `string` | Sim | Identificador único da revisão histórica do arquivo. |
| `in.AcknowledgeAbuse` | `*bool` | Não | Confirmação explícita exigida pelo Google para baixar arquivo marcado como potencial abuso ou malware. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os atributos da revisão solicitada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetRevision(ctx, drive.GetRevisionParams{
	FileID:     "1ArquivoExemplo01",
	RevisionID: "12",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetSpreadsheet

Recupera propriedades, lista de abas, intervalos nomeados e opcionalmente a grade de células de uma planilha Google Sheets.

**Quando usar:** Consulte antes de ler ou gravar valores para descobrir os nomes reais das abas e o formato da planilha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSpreadsheet(ctx context.Context, in GetSpreadsheetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Ranges` | `[]string` | Não | Lista de intervalos da planilha em notação A1 ou R1C1 a consultar na ordem informada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |
| `in.IncludeGridData` | `*bool` | Não | Retorna também os valores e metadados das células dentro dos intervalos pedidos. |
| `in.ExcludeTablesInBandedRanges` | `*bool` | Não | Exclui dados de tabelas embutidas em faixas alternadas da resposta da planilha. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo os metadados e a grade opcional da planilha, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
incluirGrade := false
res, _, err := client.GetSpreadsheet(ctx, drive.GetSpreadsheetParams{
	SpreadsheetID:   "1PlanilhaExemplo01",
	IncludeGridData: &incluirGrade,
	Fields:          "spreadsheetId,properties.title,sheets.properties",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetSpreadsheetValues

Lê os valores das células de um único intervalo em uma planilha Google Sheets.

**Quando usar:** Simples e direto para ler uma tabela de preços, metas ou lista de pedidos de uma aba específica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSpreadsheetValues(ctx context.Context, in GetSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Range` | `string` | Sim | Intervalo único em notação A1 ou R1C1 que será lido na planilha. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |
| `in.MajorDimension` | `string` | Não | Orientação dos dados da planilha: ROWS para linhas ou COLUMNS para colunas. |
| `in.ValueRenderOption` | `string` | Não | Define se os valores lidos vêm formatados, sem formatação ou como fórmulas. |
| `in.DateTimeRenderOption` | `string` | Não | Forma de retorno de datas, horas e durações quando não formatadas como texto. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a matriz de valores do intervalo consultado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetSpreadsheetValues(ctx, drive.GetSpreadsheetValuesParams{
	SpreadsheetID: "1PlanilhaExemplo01",
	Range:         "Pedidos!A1:E50",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetTeamDrive

Consulta dados de um Team Drive pela rota descontinuada (substituída por GetDrive).

**Quando usar:** Mantido exclusivamente para integrações legadas que ainda dependem da nomenclatura antiga de Team Drive.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetTeamDrive(ctx context.Context, in GetTeamDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.TeamDriveID` | `string` | Sim | Identificador do Team Drive legado alvo da operação. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do Team Drive, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.GetTeamDrive(ctx, drive.GetTeamDriveParams{
	TeamDriveID: "0ATeamDriveExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.HideDrive

Oculta um Drive compartilhado da listagem padrão do usuário sem remover arquivos nem revogar permissões.

**Quando usar:** Ajuda a reduzir ruído visual arquivando Drives compartilhados de projetos encerrados que ainda precisam permanecer consultáveis.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) HideDrive(ctx context.Context, in HideDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.DriveID` | `string` | Sim | Identificador do Drive compartilhado alvo da operação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o estado atualizado do Drive compartilhado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.HideDrive(ctx, drive.HideDriveParams{
	DriveID: "0ADriveExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertChild

Adiciona um arquivo existente como item filho dentro de uma pasta através da API v2.

**Quando usar:** Usado em automações legadas que organizam arquivos por pasta usando a interface v2 de filhos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertChild(ctx context.Context, in InsertChildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador do arquivo que será adicionado como filho da pasta. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.FolderID` | `string` | Sim | Identificador único da pasta no Google Drive. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.SupportsTeamDrives` | `*bool` | Não | Parâmetro descontinuado substituído por SupportsAllDrives. |
| `in.EnforceSingleParent` | `*bool` | Não | Parâmetro legado que restringia o arquivo a uma única pasta pai. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a referência do filho inserido na pasta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.InsertChild(ctx, drive.InsertChildParams{
	FolderID: "1PastaDestino01",
	ID:       "1ArquivoExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListAccessProposals

Lista pedidos pendentes de pessoas solicitando acesso a um arquivo no Google Drive.

**Quando usar:** Permite montar filas internas de aprovação de acesso integradas ao suporte ou ao Slack da empresa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListAccessProposals(ctx context.Context, in ListAccessProposalsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a página de solicitações de acesso pendentes, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListAccessProposals(ctx, drive.ListAccessProposalsParams{
	FileID:   "1ArquivoExemplo01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListApprovals

Lista os fluxos formais de aprovação de documentos vinculados a um arquivo no Google Workspace.

**Quando usar:** Útil para acompanhar se um contrato ou política interna já recebeu todas as aprovações exigidas antes da publicação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListApprovals(ctx context.Context, in ListApprovalsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as aprovações associadas ao arquivo e cursor de paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListApprovals(ctx, drive.ListApprovalsParams{
	FileID:   "1DocContrato01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListChanges

Pagina todas as criações, edições, movimentações e exclusões ocorridas no Google Drive a partir de um token de página.

**Quando usar:** Base para manter um índice local ou sistema de backup sempre sincronizado sem reescanear toda a conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChanges(ctx context.Context, in ListChangesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Spaces` | `string` | Não | Lista separada por vírgulas dos espaços pesquisados, como drive e appDataFolder. |
| `in.DriveID` | `string` | Não | Identificador do Drive compartilhado alvo da operação. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.IncludeRemoved` | `*bool` | Não | Inclui eventos de itens removidos ou que perderam acesso no histórico de alterações. |
| `in.RestrictToMyDrive` | `*bool` | Não | Limita o acompanhamento de mudanças apenas à hierarquia do Meu Drive. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.IncludeCorpusRemovals` | `*bool` | Não | Inclui na listagem de mudanças os arquivos que saíram do escopo mas ainda existem. |
| `in.IncludeItemsFromAllDrives` | `*bool` | Não | Inclui arquivos e pastas de Drives compartilhados além do Meu Drive. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista de mudanças, próximo token ou novo startPageToken, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(100)
res, _, err := client.ListChanges(ctx, drive.ListChangesParams{
	PageToken: "10500",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListChildrenV2

Lista os itens contidos em uma pasta específica usando a camada da API v2, com filtro opcional e ordenação.

**Quando usar:** Aplicável em sistemas legados que percorrem árvores de pastas pelo endpoint de filhos da API v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListChildrenV2(ctx context.Context, in ListChildrenV2Params) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Q` | `string` | Não | Expressão de filtro na sintaxe de consulta do Google Drive. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.OrderBy` | `string` | Não | Chaves de ordenação separadas por vírgula, como modifiedTime desc ou name. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.FolderID` | `string` | Sim | Identificador único da pasta no Google Drive. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de itens retornados em uma única página da resposta. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as referências dos filhos encontrados e token de continuação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListChildrenV2(ctx, drive.ListChildrenV2Params{
	FolderID:   "1PastaExemplo01",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListComments

Pagina os comentários publicados em um arquivo, permitindo filtrar por data de modificação ou incluir excluídos.

**Quando usar:** Ajuda a coletar feedback pendente de revisão em documentos colaborativos para gerar tarefas automáticas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListComments(ctx context.Context, in ListCommentsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.IncludeDeleted` | `*bool` | Não | Inclui comentários ou respostas já apagados no retorno da consulta. |
| `in.StartModifiedTime` | `string` | Não | Retorna apenas comentários modificados a partir desta data em RFC 3339. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os comentários do arquivo e próximo token de página, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListComments(ctx, drive.ListCommentsParams{
	FileID:   "1DocExemplo01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListFileLabels

Retorna os rótulos corporativos do Google Workspace atualmente aplicados a um arquivo e seus campos preenchidos.

**Quando usar:** Indispensável em verificações de classificação de sigilo (como Público, Interno ou Confidencial) antes de compartilhar um documento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListFileLabels(ctx context.Context, in ListFileLabelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de itens retornados em uma única página da resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os rótulos atribuídos ao arquivo e cursor de paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.ListFileLabels(ctx, drive.ListFileLabelsParams{
	FileID:     "1DocPolitica01",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListFileProperties

Lista todas as propriedades personalizadas de chave e valor gravadas em um arquivo pela API v2.

**Quando usar:** Útil para inspecionar metadados técnicos gravados por múltiplos aplicativos integrados via API v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListFileProperties(ctx context.Context, in ListFilePropertiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a coleção de propriedades personalizadas do arquivo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.ListFileProperties(ctx, drive.ListFilePropertiesParams{
	FileID: "1ArquivoExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListFiles

Lista arquivos e pastas pela ferramenta legada do toolkit (substituída por FindFile e pelo atalho Search).

**Quando usar:** Conservado apenas para evitar quebras em integrações existentes que ainda invocam a listagem antiga.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListFiles(ctx context.Context, in ListFilesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Q` | `string` | Não | Expressão de filtro na sintaxe de consulta do Google Drive. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Spaces` | `string` | Não | Lista separada por vírgulas dos espaços pesquisados, como drive e appDataFolder. |
| `in.Corpora` | `string` | Não | Conjunto de coleções incluído na consulta, como user, drive, domain ou allDrives. |
| `in.DriveID` | `string` | Não | Identificador do Drive compartilhado alvo da operação. |
| `in.OrderBy` | `string` | Não | Chaves de ordenação separadas por vírgula, como modifiedTime desc ou name. |
| `in.FolderID` | `string` | Não | Identificador único da pasta no Google Drive. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.IncludeItemsFromAllDrives` | `*bool` | Não | Inclui arquivos e pastas de Drives compartilhados além do Meu Drive. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a página de arquivos no formato da ferramenta legada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListFiles(ctx, drive.ListFilesParams{
	Q:        "trashed = false",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListFormResponses

Recupera as respostas enviadas a um Google Forms, com filtro opcional por data de submissão e paginação.

**Quando usar:** Automatiza a coleta de cadastros, pesquisas de satisfação ou inscrições recebidas por formulários Google.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListFormResponses(ctx context.Context, in ListFormResponsesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Filter` | `string` | Não | Expressão para filtrar respostas do formulário por data de envio. |
| `in.FormID` | `string` | Sim | Identificador único do formulário do Google Forms. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as respostas registradas e token da próxima página, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListFormResponses(ctx, drive.ListFormResponsesParams{
	FormID:   "1FormExemplo01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListLabelDefinitions

Lista o catálogo de definições de rótulos corporativos disponíveis no domínio Google Workspace.

**Quando usar:** Consulte para descobrir os IDs de rótulos e campos aceitos antes de classificar arquivos com ModifyFileLabels.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListLabelDefinitions(ctx context.Context, in ListLabelDefinitionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Customer` | `string` | Não | Identificador do cliente Google Workspace no formato customers/ID para filtrar rótulos. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.MinimumRole` | `string` | Não | Papel mínimo exigido do usuário atual sobre as definições de rótulos listadas. |
| `in.LanguageCode` | `string` | Não | Código de idioma BCP-47 usado para devolver nomes localizados dos campos de rótulo. |
| `in.PublishedOnly` | `*bool` | Não | Limita a listagem apenas às revisões de rótulos atualmente publicadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as definições de rótulos e paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
apenasPublicados := true
res, _, err := client.ListLabelDefinitions(ctx, drive.ListLabelDefinitionsParams{
	PublishedOnly: &apenasPublicados,
	LanguageCode:  "pt-BR",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListPermissions

Lista todas as pessoas, grupos, domínios e links públicos que possuem acesso a um arquivo, pasta ou Drive compartilhado.

**Quando usar:** Fundamental em revisões periódicas de segurança para detectar documentos internos expostos com link público.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListPermissions(ctx context.Context, in ListPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista paginada de permissões do item, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
suportaDrives := true
res, _, err := client.ListPermissions(ctx, drive.ListPermissionsParams{
	FileID:            "1ArquivoExemplo01",
	SupportsAllDrives: &suportaDrives,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListReplies

Pagina todas as respostas associadas a um comentário específico de um arquivo.

**Quando usar:** Necessário quando um comentário tem longa troca de mensagens e você quer exibir o fio completo no seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListReplies(ctx context.Context, in ListRepliesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.IncludeDeleted` | `*bool` | Não | Inclui comentários ou respostas já apagados no retorno da consulta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as respostas do comentário e cursor da próxima página, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListReplies(ctx, drive.ListRepliesParams{
	FileID:    "1DocExemplo01",
	CommentID: "AAABBBCCC01",
	PageSize:  &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListRevisions

Retorna o histórico de revisões salvas de um arquivo no Google Drive com paginação.

**Quando usar:** Permite escolher uma revisão anterior para auditoria, restauração ou download via DownloadFileRevision.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListRevisions(ctx context.Context, in ListRevisionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista de revisões do arquivo e próximo token, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListRevisions(ctx, drive.ListRevisionsParams{
	FileID:   "1ArquivoExemplo01",
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListSharedDrives

Enumera os Drives compartilhados aos quais a conta conectada ou o administrador de domínio tem acesso.

**Quando usar:** Bom ponto de partida para oferecer um seletor de Drives compartilhados na interface do seu produto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSharedDrives(ctx context.Context, in ListSharedDrivesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Q` | `string` | Não | Expressão de filtro na sintaxe de consulta do Google Drive. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os Drives compartilhados encontrados e token de página, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListSharedDrives(ctx, drive.ListSharedDrivesParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListTeamDrives

Lista Team Drives pela ferramenta descontinuada (substituída por ListSharedDrives).

**Quando usar:** Restrito a integrações antigas que ainda não migraram para ListSharedDrives.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListTeamDrives(ctx context.Context, in ListTeamDrivesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Q` | `string` | Não | Expressão de filtro na sintaxe de consulta do Google Drive. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo os Team Drives paginados, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListTeamDrives(ctx, drive.ListTeamDrivesParams{
	PageSize: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MakeFolder

Cria uma nova pasta no Google Drive e devolve o identificador, nome e link de visualização já extraídos da resposta.

**Quando usar:** Prático ao estruturar diretórios por cliente, projeto ou competência mensal antes de enviar arquivos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MakeFolder(ctx context.Context, req MakeFolderRequest) (MakeFolderResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `req.Name` | `string` | Sim | Nome obrigatório da nova pasta a ser criada. |
| `req.ParentID` | `string` | Não | Identificador opcional da pasta mãe onde a nova pasta ficará; se vazio, cria na raiz do Meu Drive. |

**Retorno:** `(MakeFolderResult, error)`. MakeFolderResult com o identificador da pasta criada, pais e link web, além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FolderID` | `string` | Identificador gerado pelo Google Drive para a pasta recém-criada. |
| `Name` | `string` | Nome final da pasta retornado pelo Google Drive. |
| `WebViewLink` | `string` | Link de acesso direto à pasta no Google Drive pelo navegador. |
| `Parents` | `[]string` | Identificadores das pastas superiores associadas à nova pasta. |
| `LogID` | `string` | Identificador do registro de execução na Composio. |
| `Raw` | `json.RawMessage` | JSON bruto devolvido pela ferramenta de criação de pasta. |

**Erros para tratar:**

- `ErrMissingResultField`: A criação respondeu sucesso sem informar o identificador da pasta; verifique se ela já existe no Drive antes de tentar novamente.
- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, err := client.MakeFolder(ctx, drive.MakeFolderRequest{
	Name:     "Propostas 2027",
	ParentID: "1PastaRaizExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.FolderID, res.WebViewLink)
```

### Client.ModifyFileLabels

Adiciona, atualiza ou remove rótulos corporativos e seus campos estruturados em um arquivo do Google Drive.

**Quando usar:** Automatiza a classificação de documentos assim que entram em pastas jurídicas, financeiras ou de RH.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ModifyFileLabels(ctx context.Context, in ModifyFileLabelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Kind` | `string` | Não | Identificador fixo do tipo de requisição de rótulos, drive#modifyLabelsRequest. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.LabelModifications` | `[]json.RawMessage` | Sim | Lista de objetos JSON descrevendo os rótulos e campos a aplicar ou remover do arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o conjunto de rótulos modificados no arquivo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.ModifyFileLabels(ctx, drive.ModifyFileLabelsParams{
	FileID: "1DocPolitica01",
	LabelModifications: []json.RawMessage{
		json.RawMessage(`{"labelId":"lbl_sigilo_01","fieldModifications":[]}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MoveFile

Transfere um arquivo de uma pasta para outra adicionando a pasta de destino e removendo as pastas anteriores.

**Quando usar:** Usado em esteiras de aprovação para mover um documento de Em Revisão para Aprovados mantendo o mesmo ID e histórico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveFile(ctx context.Context, in MoveFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.AddParents` | `string` | Não | Identificador da pasta de destino ou lista separada por vírgulas de pastas pai a adicionar. |
| `in.OcrLanguage` | `string` | Não | Código de idioma ISO 639-1 que orienta o reconhecimento de texto em imagens e PDFs. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.RemoveParents` | `string` | Não | Lista separada por vírgulas com os IDs das pastas atuais a desvincular do arquivo. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.KeepRevisionForever` | `*bool` | Não | Marca a nova revisão principal para ser mantida permanentemente. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |
| `in.UseContentAsIndexableText` | `*bool` | Não | Indexa o conteúdo enviado para que o arquivo possa ser encontrado em buscas textuais. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do arquivo na nova pasta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
suportaDrives := true
res, _, err := client.MoveFile(ctx, drive.MoveFileParams{
	FileID:            "1ArquivoExemplo01",
	AddParents:        "1PastaAprovados01",
	RemoveParents:     "1PastaRevisao01",
	SupportsAllDrives: &suportaDrives,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ParseFile

Extrai ou exporta o conteúdo de um arquivo pela rota legada (descontinuada; prefira Download, DownloadTo ou ExportWorkspaceFile).

**Quando usar:** Mantido apenas para compatibilidade com pipelines antigos que dependiam da extração legada da ferramenta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ParseFile(ctx context.Context, in ParseFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o conteúdo extraído ou exportado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.ParseFile(ctx, drive.ParseFileParams{
	FileID:   "1DocExemplo01",
	MIMEType: "text/plain",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PatchPermission

Altera parcialmente uma permissão existente, ajustando papel, prazo de expiração ou transferindo a propriedade do arquivo para outro usuário.

**Quando usar:** Conveniente para promover um leitor para editor, estender a validade de um acesso temporário ou trocar o dono de um arquivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchPermission(ctx context.Context, in PatchPermissionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Role` | `string` | Não | Nível de acesso atribuído, como reader, commenter, writer, organizer, fileOrganizer ou owner. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.WithLink` | `*bool` | Sim | Indica na atualização v2 se o acesso exige possuir o link direto do arquivo. |
| `in.PermissionID` | `string` | Sim | Identificador único da permissão de acesso no arquivo. |
| `in.ExpirationDate` | `string` | Não | Data e hora limite em RFC 3339 após a qual a permissão deixa de valer. |
| `in.AdditionalRoles` | `[]string` | Não | Papéis adicionais concedidos ao destinatário além do papel principal. |
| `in.RemoveExpiration` | `*bool` | Não | Remove a data de expiração de uma permissão para torná-la sem prazo final. |
| `in.TransferOwnership` | `*bool` | Não | Quando verdadeiro, transfere a propriedade definitiva do arquivo ao destinatário indicado. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a permissão atualizada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.PatchPermission(ctx, drive.PatchPermissionParams{
	FileID:       "1ArquivoExemplo01",
	PermissionID: "01234567890123456789",
	Role:         "writer",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PatchProperty

Atualiza parcialmente o valor ou a visibilidade de uma propriedade personalizada de arquivo na API v2.

**Quando usar:** Serve para alterar o estado de um marcador interno (como pendente para processado) em fluxos baseados na API v2.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchProperty(ctx context.Context, in PatchPropertyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Value` | `string` | Não | Novo valor atribuído à propriedade personalizada do arquivo. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.Visibility` | `string` | Não | Define se a propriedade personalizada é pública (PUBLIC) ou privada ao aplicativo (PRIVATE). |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.PropertyKey` | `string` | Sim | Nome da chave da propriedade personalizada vinculada ao arquivo. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a propriedade personalizada já modificada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.PatchProperty(ctx, drive.PatchPropertyParams{
	FileID:      "1ArquivoExemplo01",
	PropertyKey: "status_sync",
	Value:       "concluido",
	Visibility:  "PRIVATE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ReadSpreadsheetValues

Lê valores de um ou mais intervalos de uma planilha Google Sheets com controle de orientação e renderização.

**Quando usar:** Alternativa prática para coletar dados formatados ou brutos de várias faixas de uma planilha em uma só chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReadSpreadsheetValues(ctx context.Context, in ReadSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Ranges` | `[]string` | Sim | Lista de intervalos da planilha em notação A1 ou R1C1 a consultar na ordem informada. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |
| `in.MajorDimension` | `string` | Não | Orientação dos dados da planilha: ROWS para linhas ou COLUMNS para colunas. |
| `in.ValueRenderOption` | `string` | Não | Define se os valores lidos vêm formatados, sem formatação ou como fórmulas. |
| `in.DateTimeRenderOption` | `string` | Não | Forma de retorno de datas, horas e durações quando não formatadas como texto. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo os valores lidos de cada intervalo informado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.ReadSpreadsheetValues(ctx, drive.ReadSpreadsheetValuesParams{
	SpreadsheetID: "1PlanilhaExemplo01",
	Ranges:        []string{"Clientes!A1:D30"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ResumableUpload

Envia arquivos ao Google Drive usando sessão retomável em blocos a partir de uma referência já gravada na Composio.

**Quando usar:** Acione diretamente quando quiser ajustar tamanho de bloco ou metadados avançados; no uso comum, UploadStream já seleciona este modo acima de 5 MiB.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ResumableUpload(ctx context.Context, in ResumableUploadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Não | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Metadata` | `json.RawMessage` | Não | Objeto JSON com metadados extras do arquivo, como nome e pasta pai, no envio retomável. |
| `in.ChunkSize` | `*int64` | Não | Tamanho de cada bloco enviado no upload retomável, em bytes múltiplos de 256 KiB. |
| `in.QueryParams` | `json.RawMessage` | Não | Objeto JSON com parâmetros de consulta adicionais enviados no upload retomável. |
| `in.FileToUpload` | `json.RawMessage` | Sim | Objeto JSON com a referência do arquivo já enviado ao armazenamento da Composio. |
| `in.FolderToUploadTo` | `string` | Não | Identificador opcional da pasta onde o arquivo enviado será armazenado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do arquivo enviado em modo retomável, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.ResumableUpload(ctx, drive.ResumableUploadParams{
	FileToUpload:     json.RawMessage(`{"name":"backup.zip","mimetype":"application/zip","s3key":"tmp/backup.zip"}`),
	FolderToUploadTo: "1PastaBackup01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.Search

Pesquisa arquivos e pastas no Google Drive e devolve os itens já decodificados com cursor de paginação.

**Quando usar:** Use em listagens de documentos, buscas por nome ou sincronizações paginadas sem precisar decodificar o JSON bruto manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) Search(ctx context.Context, req SearchRequest) (SearchResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `req.Query` | `string` | Não | Expressão de consulta do Google Drive ou texto livre para filtrar os arquivos. |
| `req.FolderID` | `string` | Não | Identificador de uma pasta quando a pesquisa deve olhar apenas dentro dela. |
| `req.PageSize` | `int64` | Não | Quantidade máxima de itens devolvidos em cada página de resposta. |
| `req.PageToken` | `string` | Não | Cursor retornado na consulta anterior para buscar a página seguinte. |
| `req.OrderBy` | `string` | Não | Critérios de ordenação separados por vírgula, como modifiedTime desc. |
| `req.Corpora` | `string` | Não | Escopo de busca no Drive, como user, drive, domain ou allDrives. |
| `req.DriveID` | `string` | Não | Identificador de um Drive compartilhado específico para restringir a pesquisa. |
| `req.IncludeSharedDrives` | `*bool` | Não | Quando verdadeiro, inclui itens de Drives compartilhados nos resultados. |

**Retorno:** `(SearchResult, error)`. SearchResult com a fatia de arquivos encontrados, token da próxima página e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Files` | `[]FileItem` | Lista de arquivos e pastas reconhecidos nesta página de resultados. |
| `NextPageToken` | `string` | Token para solicitar a próxima página; vem vazio quando não há mais resultados. |
| `LogID` | `string` | Identificador do registro de execução na Composio. |
| `Raw` | `json.RawMessage` | JSON original devolvido pela busca antes da conversão para FileItem. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: O retorno da busca não trouxe um objeto JSON válido ou apresentou a lista de arquivos em formato inesperado.
- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, err := client.Search(ctx, drive.SearchRequest{
	Query:    "mimeType = 'application/pdf' and trashed = false",
	PageSize: 20,
	OrderBy:  "modifiedTime desc",
})
if err != nil {
	return err
}
fmt.Println(len(res.Files), res.NextPageToken)
```

### Client.Share

Concede permissão de acesso a um arquivo ou pasta, exigindo confirmação explícita antes de liberar acesso público por link ou transferir a propriedade do item.

**Quando usar:** Empregue em automações de onboarding ou entrega de relatórios para liberar leitura ou edição com proteção contra exposição pública acidental.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) Share(ctx context.Context, req ShareRequest) (ShareResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `req.FileID` | `string` | Sim | Identificador obrigatório do arquivo, pasta ou Drive compartilhado que receberá a permissão. |
| `req.Type` | `string` | Sim | Tipo de destinatário da permissão: user, group, domain ou anyone. |
| `req.Role` | `string` | Sim | Papel concedido: reader, commenter, writer, organizer, fileOrganizer ou owner. |
| `req.EmailAddress` | `string` | Sim | Endereço de e-mail da pessoa ou grupo, obrigatório quando Type for user ou group. |
| `req.Domain` | `string` | Sim | Domínio Google Workspace destinatário, obrigatório quando Type for domain. |
| `req.AllowPublic` | `bool` | Não | Confirmação explícita obrigatória para liberar acesso público quando Type for anyone. |
| `req.AllowOwnershipTransfer` | `bool` | Não | Confirmação explícita obrigatória para permitir a transferência de propriedade quando Role for owner. |
| `req.SendNotificationEmail` | `*bool` | Não | Define se o Google Drive deve disparar um e-mail avisando o destinatário sobre o compartilhamento. |
| `req.EmailMessage` | `string` | Não | Mensagem personalizada em texto puro enviada no e-mail de notificação, preservada exatamente como fornecida. |
| `req.SupportsAllDrives` | `*bool` | Não | Habilita o compartilhamento em itens localizados em Drives compartilhados quando verdadeiro. |

**Retorno:** `(ShareResult, error)`. ShareResult com identificador da permissão criada, tipo e papel aplicados, além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PermissionID` | `string` | Identificador único da permissão criada no Google Drive. |
| `Type` | `string` | Tipo de destinatário registrado na permissão. |
| `Role` | `string` | Papel efetivamente atribuído ao destinatário. |
| `LogID` | `string` | Identificador do registro de execução na Composio. |
| `Raw` | `json.RawMessage` | JSON original devolvido pela ferramenta de criação de permissão. |

**Erros para tratar:**

- `ErrPublicShareRequiresOptIn`: Retornado quando Type é anyone e AllowPublic não foi definido como true.
- `ErrOwnershipTransferRequiresOptIn`: Retornado quando Role é owner e AllowOwnershipTransfer não foi definido como true.
- `ErrMissingResultField`: A permissão foi processada sem devolver o identificador; consulte a lista de permissões do arquivo antes de repetir.
- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
notificar := true
res, err := client.Share(ctx, drive.ShareRequest{
	FileID:                "1ArquivoExemplo01",
	Type:                  "user",
	Role:                  "reader",
	EmailAddress:          "ana@example.com",
	SendNotificationEmail: &notificar,
})
if err != nil {
	return err
}
fmt.Println(res.PermissionID, res.Role)
```

### Client.StopWatchChannel

Encerra um canal ativo de notificações push do Google Drive para interromper o envio de webhooks.

**Quando usar:** Chame ao desligar um serviço, rotacionar endereços de webhook ou cancelar o monitoramento de um arquivo específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) StopWatchChannel(ctx context.Context, in StopWatchChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador único do canal de notificações que será encerrado. |
| `in.Kind` | `string` | Não | Tipo de recurso do canal na API do Google Drive, normalmente api#channel. |
| `in.Token` | `string` | Não | Texto arbitrário reenviado pelo Google no cabeçalho de cada webhook para validar a origem. |
| `in.Params` | `json.RawMessage` | Não | Objeto JSON com parâmetros extras de comportamento do canal de notificações. |
| `in.Address` | `string` | Não | Endereço HTTPS do webhook que receberá as notificações do canal. |
| `in.Payload` | `*bool` | Não | Indica se o canal de notificações deve incluir payload adicional nas entregas. |
| `in.Expiration` | `string` | Não | Data e hora de expiração do canal de notificações em milissegundos desde a época Unix. |
| `in.ResourceID` | `string` | Sim | Identificador opaco do recurso monitorado devolvido quando o canal foi criado. |
| `in.ChannelType` | `string` | Não | Mecanismo de entrega do canal de notificações, normalmente web_hook. |
| `in.ResourceURI` | `string` | Não | URI com versão do recurso observado pelo canal de notificações. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando o encerramento do canal de notificações, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.StopWatchChannel(ctx, drive.StopWatchChannelParams{
	ID:         "canal-drive-2027-01",
	ResourceID: "o3hgv1538sdjfh",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.TrashFile

Move um arquivo ou pasta para a lixeira de maneira reversível, permitindo restauração posterior com UntrashFile.

**Quando usar:** Preferível à exclusão permanente em rotinas automáticas de limpeza para evitar perda definitiva por engano.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) TrashFile(ctx context.Context, in TrashFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o estado atualizado do item na lixeira, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
suportaDrives := true
res, _, err := client.TrashFile(ctx, drive.TrashFileParams{
	FileID:            "1ArquivoAntigo01",
	SupportsAllDrives: &suportaDrives,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UnhideDrive

Torna novamente visível na lista padrão um Drive compartilhado que havia sido ocultado com HideDrive.

**Quando usar:** Útil ao reativar um projeto pausado ou devolver à tela principal um Drive compartilhado ocultado anteriormente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UnhideDrive(ctx context.Context, in UnhideDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.DriveID` | `string` | Sim | Identificador do Drive compartilhado alvo da operação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do Drive compartilhado reexibido, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UnhideDrive(ctx, drive.UnhideDriveParams{
	DriveID: "0ADriveExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UntrashFile

Retira um arquivo ou pasta da lixeira e devolve o item ao estado ativo no Google Drive.

**Quando usar:** Recupera documentos descartados acidentalmente antes que a lixeira seja esvaziada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UntrashFile(ctx context.Context, in UntrashFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do arquivo restaurado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
suportaDrives := true
res, _, err := client.UntrashFile(ctx, drive.UntrashFileParams{
	FileID:            "1ArquivoAntigo01",
	SupportsAllDrives: &suportaDrives,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateComment

Substitui o texto de um comentário existente em um arquivo do Google Drive.

**Quando usar:** Usado para corrigir informações ou complementar uma anotação publicada anteriormente sem criar outro comentário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateComment(ctx context.Context, in UpdateCommentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Content` | `string` | Não | Novo texto simples que substituirá o conteúdo atual do comentário. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Resolved` | `*bool` | Não | Campo somente leitura que indica se o comentário está resolvido. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o comentário já editado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdateComment(ctx, drive.UpdateCommentParams{
	FileID:    "1DocExemplo01",
	CommentID: "AAABBBCCC01",
	Content:   "Clausula revisada e aprovada pelo juridico.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateDrive

Altera nome, cor, tema, visibilidade ou restrições de segurança de um Drive compartilhado existente.

**Quando usar:** Aplique ao renomear um espaço de equipe ou endurecer regras como bloqueio de cópia e restrição a membros do domínio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDrive(ctx context.Context, in UpdateDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Não | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.Hidden` | `*bool` | Não | Controla se o Drive compartilhado fica oculto na visualização padrão. |
| `in.DriveID` | `string` | Sim | Identificador do Drive compartilhado alvo da operação. |
| `in.ThemeID` | `string` | Não | Identificador do tema visual aplicado ao Drive compartilhado. |
| `in.ColorRGB` | `string` | Não | Cor do tema do Drive compartilhado em formato hexadecimal RGB. |
| `in.Restrictions` | `json.RawMessage` | Não | Objeto JSON com políticas de restrição do Drive compartilhado, como bloqueio de cópia ou membros externos. |
| `in.BackgroundImageFile` | `json.RawMessage` | Não | Objeto JSON com imagem e coordenadas de recorte usadas no plano de fundo do Drive compartilhado. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados atualizados do Drive compartilhado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdateDrive(ctx, drive.UpdateDriveParams{
	DriveID: "0ADriveExemplo01",
	Name:    "Operacoes Brasil 2027",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateFileMetadataPatch

Aplica atualização parcial nos metadados de um arquivo usando a API v2, incluindo título, descrição, propriedades e texto indexável.

**Quando usar:** Indicado para integrações que ainda dependem de recursos específicos da camada v2, como propriedades inline ou texto indexável.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateFileMetadataPatch(ctx context.Context, in UpdateFileMetadataPatchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Ocr` | `*bool` | Não | Solicita reconhecimento óptico de texto ao importar imagens ou PDFs. |
| `in.Title` | `string` | Não | Título do arquivo gravado na camada v2 de metadados. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Labels` | `json.RawMessage` | Não | Objeto JSON com o conjunto de sinalizadores de estado do arquivo na API v2. |
| `in.Pinned` | `*bool` | Não | Fixa a revisão atual para evitar exclusão automática na API v2. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.AddParents` | `string` | Não | Identificador da pasta de destino ou lista separada por vírgulas de pastas pai a adicionar. |
| `in.Properties` | `[]json.RawMessage` | Não | Pares chave e valor personalizados visíveis a todos os aplicativos conectados ao arquivo. |
| `in.Description` | `string` | Não | Resumo descritivo curto associado ao arquivo no Google Drive. |
| `in.NewRevision` | `*bool` | Não | Define se o envio de novo conteúdo deve abrir uma revisão separada do arquivo. |
| `in.OcrLanguage` | `string` | Não | Código de idioma ISO 639-1 que orienta o reconhecimento de texto em imagens e PDFs. |
| `in.ModifiedDate` | `string` | Não | Data e hora da última modificação gravada no arquivo em RFC 3339. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.IndexableText` | `json.RawMessage` | Não | Objeto JSON com texto extra indexável para melhorar buscas de conteúdo do arquivo. |
| `in.RemoveParents` | `string` | Não | Lista separada por vírgulas com os IDs das pastas atuais a desvincular do arquivo. |
| `in.SetModifiedDate` | `*bool` | Não | Aplica explicitamente a data de modificação informada na requisição da API v2. |
| `in.WritersCanShare` | `*bool` | Não | Permite que pessoas com permissão de edição alterem compartilhamentos e permissões do arquivo. |
| `in.UpdateViewedDate` | `*bool` | Não | Parâmetro legado que atualizava a data de última visualização pelo usuário. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.TimedTextLanguage` | `string` | Não | Idioma da faixa de legenda ou texto sincronizado do arquivo. |
| `in.TimedTextTrackName` | `string` | Não | Nome identificador da faixa de legenda ou texto sincronizado. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |
| `in.UseContentAsIndexableText` | `*bool` | Não | Indexa o conteúdo enviado para que o arquivo possa ser encontrado em buscas textuais. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados atualizados na estrutura da API v2, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdateFileMetadataPatch(ctx, drive.UpdateFileMetadataPatchParams{
	FileID:      "1ArquivoExemplo01",
	Title:       "Relatorio Consolidado 2027",
	Description: "Versao revisada pela controladoria",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateFileProperty

Substitui integralmente uma propriedade personalizada de um arquivo usando a API v2.

**Quando usar:** Relevante quando a integração v2 precisa sobrescrever valor e visibilidade de uma propriedade existente em uma única chamada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateFileProperty(ctx context.Context, in UpdateFilePropertyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Alt` | `string` | Não | Formato alternativo desejado para a resposta da API v2, como json. |
| `in.Key` | `string` | Não | Chave de API opcional aceita pelos parâmetros padrão da API v2. |
| `in.Xgafv` | `string` | Não | Versão do formato de erro da API Google, normalmente 1 ou 2. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Callback` | `string` | Não | Nome da função de retorno JSONP aceita pela camada legada da API v2. |
| `in.QuotaUser` | `string` | Não | Identificador opaco usado pelo Google para contabilizar cota por usuário em servidores. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.Visibility` | `string` | Não | Define se a propriedade personalizada é pública (PUBLIC) ou privada ao aplicativo (PRIVATE). |
| `in.OAuthToken` | `string` | Não | Token OAuth 2.0 legado aceito em chamadas da API v2. |
| `in.PrettyPrint` | `*bool` | Não | Formata o JSON retornado pela API v2 com indentação legível. |
| `in.PropertyKey` | `string` | Sim | Nome da chave da propriedade personalizada vinculada ao arquivo. |
| `in.AccessToken` | `string` | Não | Token de acesso OAuth 2.0 repassado diretamente à API v2 quando aplicável. |
| `in.PropertyValue` | `string` | Não | Valor textual atribuído à propriedade personalizada. |
| `in.UploadProtocol` | `string` | Não | Protocolo de envio de mídia aceito pela API v2, como raw ou multipart. |
| `in.PropertyVisibility` | `string` | Não | Escopo de visibilidade da propriedade na atualização, como PUBLIC ou PRIVATE. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a propriedade personalizada substituída, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdateFileProperty(ctx, drive.UpdateFilePropertyParams{
	FileID:        "1ArquivoExemplo01",
	PropertyKey:   "contrato",
	PropertyValue: "CTR-2027-02",
	Visibility:    "PRIVATE",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateFilePut

Atualiza metadados principais de um arquivo, como nome, descrição, favorito, pastas pai e bloqueio de cópia por leitores.

**Quando usar:** Recurso principal para renomear arquivos, marcar favoritos ou restringir download e cópia sem reenviar o conteúdo binário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateFilePut(ctx context.Context, in UpdateFilePutParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Não | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Starred` | `*bool` | Não | Marca ou desmarca o arquivo como favorito na conta. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.AddParents` | `string` | Não | Identificador da pasta de destino ou lista separada por vírgulas de pastas pai a adicionar. |
| `in.Description` | `string` | Não | Resumo descritivo curto associado ao arquivo no Google Drive. |
| `in.OcrLanguage` | `string` | Não | Código de idioma ISO 639-1 que orienta o reconhecimento de texto em imagens e PDFs. |
| `in.RemoveParents` | `string` | Não | Lista separada por vírgulas com os IDs das pastas atuais a desvincular do arquivo. |
| `in.WritersCanShare` | `*bool` | Não | Permite que pessoas com permissão de edição alterem compartilhamentos e permissões do arquivo. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.KeepRevisionForever` | `*bool` | Não | Marca a nova revisão principal para ser mantida permanentemente. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |
| `in.ViewersCanCopyContent` | `*bool` | Não | Controla se leitores podem copiar, imprimir ou baixar o arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados atualizados do arquivo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
favorito := true
res, _, err := client.UpdateFilePut(ctx, drive.UpdateFilePutParams{
	FileID:      "1ArquivoExemplo01",
	Name:        "Proposta Final.pdf",
	Description: "Documento aprovado para envio",
	Starred:     &favorito,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateFileRevisionMetadata

Ajusta as configurações de publicação externa e retenção permanente de uma revisão específica de arquivo.

**Quando usar:** Útil para fixar uma revisão legal que não pode expirar automaticamente ou controlar se o documento fica publicado na web.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateFileRevisionMetadata(ctx context.Context, in UpdateFileRevisionMetadataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Published` | `*bool` | Não | Indica se a revisão está publicada para visualização externa. |
| `in.KeepForever` | `*bool` | Não | Impede que esta revisão seja descartada automaticamente pelo Google Drive. |
| `in.PublishAuto` | `*bool` | Não | Republica automaticamente cada nova revisão futura do arquivo. |
| `in.RevisionID` | `string` | Sim | Identificador único da revisão histórica do arquivo. |
| `in.PublishedOutsideDomain` | `*bool` | Não | Permite que a revisão publicada seja acessada fora do domínio da organização. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados atualizados da revisão, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
manterSempre := true
res, _, err := client.UpdateFileRevisionMetadata(ctx, drive.UpdateFileRevisionMetadataParams{
	FileID:      "1ArquivoExemplo01",
	RevisionID:  "12",
	KeepForever: &manterSempre,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePermission

Atualiza os campos de uma permissão existente no arquivo, podendo alterar o papel, remover expiração ou transferir a propriedade para o destinatário.

**Quando usar:** Use quando precisar enviar o objeto completo da permissão atualizada ou concluir uma transferência formal de propriedade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePermission(ctx context.Context, in UpdatePermissionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Permission` | `json.RawMessage` | Sim | Objeto JSON com os campos atualizados da permissão, como papel ou expiração. |
| `in.PermissionID` | `string` | Sim | Identificador único da permissão de acesso no arquivo. |
| `in.RemoveExpiration` | `*bool` | Não | Remove a data de expiração de uma permissão para torná-la sem prazo final. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.TransferOwnership` | `*bool` | Não | Quando verdadeiro, transfere a propriedade definitiva do arquivo ao destinatário indicado. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |
| `in.EnforceExpansiveAccess` | `*bool` | Não | Aplica regras de acesso ampliado ao atualizar permissões na organização. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo a permissão modificada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdatePermission(ctx, drive.UpdatePermissionParams{
	FileID:       "1ArquivoExemplo01",
	PermissionID: "01234567890123456789",
	Permission:   json.RawMessage(`{"role":"commenter"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateReply

Edita o texto de uma resposta já publicada em um comentário de arquivo.

**Quando usar:** Permite corrigir erros de digitação ou atualizar um parecer dentro do histórico do comentário sem apagar a resposta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateReply(ctx context.Context, in UpdateReplyParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Fields` | `string` | Não | Seletor de campos desejados para receber uma resposta parcial mais leve da API. |
| `in.Content` | `string` | Sim | Novo texto simples que substituirá o conteúdo atual da resposta. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.ReplyID` | `string` | Sim | Identificador único da resposta dentro do comentário. |
| `in.CommentID` | `string` | Sim | Identificador único do comentário no arquivo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a resposta atualizada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdateReply(ctx, drive.UpdateReplyParams{
	FileID:    "1DocExemplo01",
	CommentID: "AAABBBCCC01",
	ReplyID:   "AAABBBDDD01",
	Content:   "Ajuste concluido e conferido.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateSpreadsheetValues

Grava novos valores em um intervalo específico de uma planilha Google Sheets sobrescrevendo o conteúdo anterior das células.

**Quando usar:** Empregado para atualizar indicadores de um dashboard ou sincronizar resultados de vendas em uma aba fixa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateSpreadsheetValues(ctx context.Context, in UpdateSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Range` | `string` | Sim | Intervalo em notação A1 ou R1C1 onde os novos valores serão gravados. |
| `in.Values` | `[]json.RawMessage` | Sim | Matriz de valores em JSON a gravar nas células conforme a orientação escolhida. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |
| `in.MajorDimension` | `string` | Não | Orientação dos dados da planilha: ROWS para linhas ou COLUMNS para colunas. |
| `in.ValueInputOption` | `string` | Sim | Define se o Google Sheets grava o texto literal (RAW) ou interpreta fórmulas e datas (USER_ENTERED). |
| `in.IncludeValuesInResponse` | `*bool` | Não | Retorna os valores efetivamente gravados pela planilha dentro do resultado da atualização. |
| `in.ResponseValueRenderOption` | `string` | Não | Modo de renderização dos valores devolvidos após a gravação na planilha. |
| `in.ResponseDateTimeRenderOption` | `string` | Não | Formato das datas devolvidas quando os valores gravados são incluídos na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o total de linhas e colunas atualizadas na planilha, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdateSpreadsheetValues(ctx, drive.UpdateSpreadsheetValuesParams{
	SpreadsheetID:    "1PlanilhaExemplo01",
	Range:            "Resumo!A2:B2",
	ValueInputOption: "USER_ENTERED",
	Values: []json.RawMessage{
		json.RawMessage(`["Fevereiro",2100]`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateTeamDrive

Atualiza nome, aparência ou restrições de um Team Drive pela ferramenta descontinuada (substituída por UpdateDrive).

**Quando usar:** Conservado apenas para compatibilidade com scripts legados que operam sobre Team Drives antigos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateTeamDrive(ctx context.Context, in UpdateTeamDriveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Não | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.ThemeID` | `string` | Não | Identificador do tema visual aplicado ao Drive compartilhado. |
| `in.ColorRGB` | `string` | Não | Cor do tema do Drive compartilhado em formato hexadecimal RGB. |
| `in.TeamDriveID` | `string` | Sim | Identificador do Team Drive legado alvo da operação. |
| `in.Restrictions` | `json.RawMessage` | Não | Objeto JSON com políticas de restrição do Drive compartilhado, como bloqueio de cópia ou membros externos. |
| `in.BackgroundImageFile` | `json.RawMessage` | Não | Objeto JSON com imagem e coordenadas de recorte usadas no plano de fundo do Drive compartilhado. |
| `in.UseDomainAdminAccess` | `*bool` | Não | Executa a requisição com privilégios de administrador de domínio do Google Workspace. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados atualizados do Team Drive, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UpdateTeamDrive(ctx, drive.UpdateTeamDriveParams{
	TeamDriveID: "0ATeamDriveExemplo01",
	Name:        "Equipe Legada Atualizada",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadFile

Envia um arquivo de até 5 MiB para o Google Drive a partir de uma referência já carregada no armazenamento da Composio.

**Quando usar:** Indicado quando você já executou o pré-upload na Composio manualmente; para enviar de um io.Reader diretamente, prefira UploadStream.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadFile(ctx context.Context, in UploadFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileToUpload` | `json.RawMessage` | Sim | Objeto JSON com a referência do arquivo já enviado ao armazenamento da Composio. |
| `in.FolderToUploadTo` | `string` | Não | Identificador opcional da pasta onde o arquivo enviado será armazenado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do arquivo criado no Google Drive, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UploadFile(ctx, drive.UploadFileParams{
	FileToUpload:     json.RawMessage(`{"name":"nota.pdf","mimetype":"application/pdf","s3key":"tmp/nota.pdf"}`),
	FolderToUploadTo: "1PastaNotas01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadFromURL

Baixa um arquivo diretamente de uma URL HTTPS externa e o grava no Google Drive sem passar os bytes pelo seu servidor.

**Quando usar:** Excelente para arquivar boletos, relatórios ou mídias hospedadas em outro serviço diretamente em uma pasta do Drive.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadFromURL(ctx context.Context, in UploadFromURLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Name` | `string` | Sim | Nome exibido do arquivo, pasta, atalho ou Drive compartilhado. |
| `in.MIMEType` | `string` | Não | Tipo MIME do arquivo ou do formato de exportação desejado. |
| `in.SourceURL` | `string` | Sim | Endereço HTTPS do arquivo remoto que será baixado e enviado para o Google Drive. |
| `in.VerifySsl` | `*bool` | Não | Controla a validação do certificado TLS ao baixar o arquivo da URL remota. |
| `in.SourceHeaders` | `json.RawMessage` | Não | Objeto JSON com cabeçalhos HTTP extras usados ao baixar o arquivo da URL de origem. |
| `in.ParentFolderID` | `string` | Não | Identificador da pasta superior onde a busca ou o upload deve ocorrer. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador e metadados do arquivo importado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UploadFromURL(ctx, drive.UploadFromURLParams{
	Name:           "fatura-janeiro.pdf",
	SourceURL:      "https://example.com/arquivos/fatura-janeiro.pdf",
	MIMEType:       "application/pdf",
	ParentFolderID: "1PastaFaturas01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UploadStream

Transfere os bytes de um leitor em fluxo para o armazenamento temporário da Composio e cria o arquivo no Google Drive, trocando para envio retomável acima de 5 MiB.

**Quando usar:** Adote ao enviar contratos, planilhas ou mídias grandes vindas de disco ou HTTP sem carregar todo o arquivo na memória RAM.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadStream(ctx context.Context, req UploadStreamRequest) (UploadStreamResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `req.Name` | `string` | Sim | Nome desejado para o arquivo no Google Drive (obrigatório). |
| `req.MIMEType` | `string` | Sim | Tipo MIME obrigatório do arquivo, como application/pdf ou image/png. |
| `req.Body` | `io.Reader` | Sim | Leitor de fluxo obrigatório que fornece os bytes do arquivo a enviar. |
| `req.ContentLength` | `int64` | Não | Tamanho opcional em bytes do fluxo; se informado positivo e divergir do tamanho real, o envio é abortado antes da transferência. |
| `req.MD5` | `string` | Não | Resumo MD5 hexadecimal opcional do conteúdo; se omitido em leitores não reposicionáveis, o SDK calcula gravando temporariamente em disco. |
| `req.FolderID` | `string` | Não | Identificador opcional da pasta de destino no Google Drive. |
| `req.Resumable` | `bool` | Não | Força o uso do protocolo de upload retomável mesmo para arquivos menores que 5 MiB. |

**Retorno:** `(UploadStreamResult, error)`. UploadStreamResult com identificador do arquivo, link web e chave temporária, além de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileID` | `string` | Identificador do novo arquivo criado no Google Drive. |
| `Name` | `string` | Nome do arquivo confirmado pelo Google Drive. |
| `MIMEType` | `string` | Tipo MIME confirmado pelo Google Drive ou o valor informado na requisição. |
| `WebViewLink` | `string` | Endereço para visualizar o arquivo recém-enviado no navegador. |
| `S3Key` | `string` | Chave temporária atribuída ao arquivo no armazenamento intermediário da Composio. |
| `LogID` | `string` | Identificador do registro de execução na Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela ferramenta de upload. |

**Erros para tratar:**

- `ErrMissingResultField`: O upload terminou, mas a resposta omitiu a chave temporária, a URL de envio ou o ID do arquivo criado; confira no Drive antes de reenviar.
- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
conteudo := strings.NewReader("Relatorio financeiro de janeiro")
res, err := client.UploadStream(ctx, drive.UploadStreamRequest{
	Name:     "relatorio-jan.txt",
	MIMEType: "text/plain",
	Body:     conteudo,
	FolderID: "1FolderExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.FileID, res.WebViewLink)
```

### Client.UploadUpdateFile

Substitui o conteúdo binário de um arquivo já existente no Google Drive preservando o mesmo ID, links compartilhados e histórico de revisões.

**Quando usar:** Ideal para publicar novas versões de manuais ou planilhas sem quebrar os links já enviados aos clientes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UploadUpdateFile(ctx context.Context, in UploadUpdateFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.AddParents` | `string` | Não | Identificador da pasta de destino ou lista separada por vírgulas de pastas pai a adicionar. |
| `in.UploadType` | `string` | Não | Modo de upload de mídia usado na requisição, como media, multipart ou resumable. |
| `in.OcrLanguage` | `string` | Não | Código de idioma ISO 639-1 que orienta o reconhecimento de texto em imagens e PDFs. |
| `in.RemoveParents` | `string` | Não | Lista separada por vírgulas com os IDs das pastas atuais a desvincular do arquivo. |
| `in.FileToUpload` | `json.RawMessage` | Sim | Objeto JSON com a referência do arquivo já enviado ao armazenamento da Composio. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.KeepRevisionForever` | `*bool` | Não | Marca a nova revisão principal para ser mantida permanentemente. |
| `in.UseContentAsIndexableText` | `*bool` | Não | Indexa o conteúdo enviado para que o arquivo possa ser encontrado em buscas textuais. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os metadados do arquivo após a atualização de conteúdo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.UploadUpdateFile(ctx, drive.UploadUpdateFileParams{
	FileID:       "1ManualExemplo01",
	FileToUpload: json.RawMessage(`{"name":"manual-v2.pdf","mimetype":"application/pdf","s3key":"tmp/manual-v2.pdf"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.Version

Informa qual versão do toolkit do Google Drive está ativa no cliente atual.

**Quando usar:** Útil para registrar em logs de inicialização ou diagnósticos qual revisão do toolkit está sendo enviada à Composio.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. Texto com o identificador da versão fixada no cliente.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
fmt.Println(client.Version())
```

### Client.WatchChanges

Abre um canal de notificações push para avisar seu webhook sempre que houver alterações na conta ou em um Drive compartilhado.

**Quando usar:** Substitui consultas periódicas (polling) em integrações que precisam reagir rapidamente a novos arquivos enviados pela equipe.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WatchChanges(ctx context.Context, in WatchChangesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador único escolhido por você para o novo canal de notificações de mudanças. |
| `in.Type` | `string` | Sim | Tipo de canal de entrega das notificações, geralmente web_hook. |
| `in.Token` | `string` | Não | Texto arbitrário reenviado pelo Google no cabeçalho de cada webhook para validar a origem. |
| `in.Params` | `json.RawMessage` | Não | Objeto JSON com parâmetros extras de comportamento do canal de notificações. |
| `in.Spaces` | `string` | Não | Lista separada por vírgulas dos espaços pesquisados, como drive e appDataFolder. |
| `in.Address` | `string` | Sim | Endereço HTTPS do webhook que receberá as notificações do canal. |
| `in.DriveID` | `string` | Não | Identificador do Drive compartilhado alvo da operação. |
| `in.PageSize` | `*int64` | Não | Limite de registros devolvidos por página na consulta. |
| `in.Expiration` | `*int64` | Não | Data e hora de expiração do canal de notificações em milissegundos desde a época Unix. |
| `in.PageToken` | `string` | Não | Cursor de continuação devolvido pela página anterior da listagem. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.IncludeRemoved` | `*bool` | Não | Inclui eventos de itens removidos ou que perderam acesso no histórico de alterações. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.RestrictToMyDrive` | `*bool` | Não | Limita o acompanhamento de mudanças apenas à hierarquia do Meu Drive. |
| `in.IncludeCorpusRemovals` | `*bool` | Não | Inclui na listagem de mudanças os arquivos que saíram do escopo mas ainda existem. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |
| `in.IncludeItemsFromAllDrives` | `*bool` | Não | Inclui arquivos e pastas de Drives compartilhados além do Meu Drive. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o resourceId e a data de expiração do canal criado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.WatchChanges(ctx, drive.WatchChangesParams{
	ID:        "canal-mudancas-01",
	Type:      "web_hook",
	Address:   "https://example.com/webhooks/drive",
	PageToken: "10500",
	Token:     "segredo-webhook-01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.WatchFile

Registra um canal de notificações push para enviar eventos ao seu webhook sempre que um arquivo específico for modificado.

**Quando usar:** Útil quando uma automação precisa disparar reprocessamento assim que uma planilha mestre ou tabela de configuração muda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WatchFile(ctx context.Context, in WatchFileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador único escolhido por você para o novo canal de notificações do arquivo. |
| `in.Type` | `string` | Sim | Tipo de canal de entrega das notificações do arquivo, geralmente web_hook. |
| `in.Token` | `string` | Não | Texto arbitrário reenviado pelo Google no cabeçalho de cada webhook para validar a origem. |
| `in.FileID` | `string` | Sim | Identificador único do arquivo ou pasta no Google Drive. |
| `in.Params` | `json.RawMessage` | Não | Objeto JSON com parâmetros extras de comportamento do canal de notificações. |
| `in.Address` | `string` | Sim | Endereço HTTPS do webhook que receberá as notificações do canal. |
| `in.Payload` | `*bool` | Não | Indica se o canal de notificações deve incluir payload adicional nas entregas. |
| `in.Expiration` | `*int64` | Não | Data e hora de expiração do canal de notificações em milissegundos desde a época Unix. |
| `in.IncludeLabels` | `string` | Não | Lista separada por vírgulas com os IDs de rótulos a trazer na resposta. |
| `in.AcknowledgeAbuse` | `*bool` | Não | Confirmação explícita exigida pelo Google para baixar arquivo marcado como potencial abuso ou malware. |
| `in.SupportsAllDrives` | `*bool` | Não | Habilita suporte simultâneo ao Meu Drive e a Drives compartilhados. |
| `in.SupportsTeamDrives` | `*bool` | Não | Parâmetro descontinuado substituído por SupportsAllDrives. |
| `in.IncludePermissionsForView` | `string` | Não | Visão adicional de permissões a incluir na resposta, como published. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador do canal e o resourceId para cancelamento futuro, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.WatchFile(ctx, drive.WatchFileParams{
	FileID:  "1PlanilhaMestre01",
	ID:      "canal-arquivo-01",
	Type:    "web_hook",
	Address: "https://example.com/webhooks/drive-arquivo",
	Token:   "segredo-webhook-02",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.WriteSpreadsheetValues

Escreve uma matriz de valores em um intervalo específico de uma planilha Google Sheets conforme a orientação escolhida.

**Quando usar:** Usado em rotinas de exportação que preenchem tabelas de acompanhamento ou lançamentos financeiros em lote.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WriteSpreadsheetValues(ctx context.Context, in WriteSpreadsheetValuesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla o cancelamento e o prazo limite da chamada. |
| `in.Range` | `string` | Sim | Intervalo em notação A1 ou R1C1 que receberá os dados enviados. |
| `in.Values` | `[]json.RawMessage` | Sim | Matriz de valores em JSON a gravar nas células conforme a orientação escolhida. |
| `in.SpreadsheetID` | `string` | Sim | Identificador único da planilha do Google Sheets obtido na URL. |
| `in.MajorDimension` | `string` | Não | Orientação dos dados da planilha: ROWS para linhas ou COLUMNS para colunas. |
| `in.ValueInputOption` | `string` | Sim | Define se o Google Sheets grava o texto literal (RAW) ou interpreta fórmulas e datas (USER_ENTERED). |
| `in.IncludeValuesInResponse` | `*bool` | Não | Retorna os valores efetivamente gravados pela planilha dentro do resultado da atualização. |
| `in.ResponseValueRenderOption` | `string` | Não | Modo de renderização dos valores devolvidos após a gravação na planilha. |
| `in.ResponseDateTimeRenderOption` | `string` | Não | Formato das datas devolvidas quando os valores gravados são incluídos na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a confirmação do intervalo gravado e total de células preenchidas, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do log de execução na plataforma Composio. |
| `Data` | `json.RawMessage` | Dados JSON brutos retornados pela ferramenta executada, decodificáveis com o método Decode. |
| `SessionInfo` | `json.RawMessage` | Metadados opcionais de sessão devolvidos pela Composio junto com a resposta. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Google Drive recusou a operação (como permissão insuficiente 403, arquivo não encontrado 404 ou cota excedida 429). Use errors.As com *ProviderError para inspecionar Status, Code, Message e LogID e definir o tratamento adequado.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Google Drive, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Verifique ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou incorreta (HTTP 401). Revise COMPOSIO_API_KEY ou a credencial configurada no cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o tempo indicado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio devolveu erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em criações, compartilhamentos, edições ou exclusões, confira o estado no Google Drive antes de tentar de novo.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Confira no Google Drive se a alteração já ocorreu antes de reenviar para evitar arquivos ou permissões duplicadas.

**Exemplo:**

```go
res, _, err := client.WriteSpreadsheetValues(ctx, drive.WriteSpreadsheetValuesParams{
	SpreadsheetID:    "1PlanilhaExemplo01",
	Range:            "Lancamentos!A2:C2",
	ValueInputOption: "USER_ENTERED",
	Values: []json.RawMessage{
		json.RawMessage(`["2027-01-15","Assinatura",490]`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

