# Attachments (ClickUp SDK para Go)

Envia, consulta, baixa e remove arquivos anexados a tarefas do ClickUp.

### Attachments.All

Percorre automaticamente todos os anexos de um recurso na API v3, avançando página por página pelos cursores até o final.

**Quando usar:** Use quando quiser iterar sobre todos os arquivos anexados a uma entidade sem controlar manualmente o cursor de paginação.

**Rota da API:** Iterador de paginação que chama internamente Attachments.List seguindo cada cursor retornado pela API v3 até esgotar os resultados.

```go
func (s *AttachmentsService) All(ctx context.Context, workspaceID, entityType, entityID string, opts *AttachmentsListOptions) iter.Seq2[Attachment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso alvo no espaço de trabalho, como tarefa ou mensagem. |
| `entityID` | `string` | Sim | Identificador único do recurso dono dos anexos. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de anexos. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de anexos retornados por página. |

**Retorno:** `iter.Seq2[Attachment, error]`. Um iterador sequencial que entrega cada anexo encontrado e interrompe com erro se alguma página falhar.

**Erros para tratar:**

- `ErrUnauthorized`: As credenciais não foram aceitas ao buscar uma das páginas. Verifique o token configurado.
- `ErrForbidden`: A conta não tem permissão para listar anexos neste recurso.
- `ErrNotFound`: O recurso informado não foi encontrado no espaço de trabalho.
- `ErrRateLimited`: O limite de chamadas foi atingido durante a paginação. Aguarde e retome a leitura.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for att, err := range client.Attachments.All(ctx, "90123456", "task", "86a1b2c3d", nil) {
	if err != nil {
		return err
	}
	fmt.Println(att.ID, att.Title)
}
```

### Attachments.Create

Envia um arquivo por fluxo contínuo para anexá-lo a um recurso na API v3, com suporte a miniatura opcional e limite de até 1 GiB.

**Quando usar:** Use para subir documentos, imagens ou relatórios diretamente em uma entidade da API v3 sem carregar o arquivo inteiro na memória.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments`

```go
func (s *AttachmentsService) Create(ctx context.Context, workspaceID string, entityType string, entityID string, in AttachmentsCreateInput) (Attachment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso alvo no espaço de trabalho, como tarefa ou mensagem. |
| `entityID` | `string` | Sim | Identificador único do recurso que receberá o anexo. |
| `in.Filename` | `string` | Não | Nome do arquivo principal, sem caracteres de controle. |
| `in.ContentType` | `string` | Não | Tipo de mídia MIME opcional do arquivo principal. |
| `in.Reader` | `io.Reader` | Não | Fluxo de leitura com o conteúdo binário do arquivo principal (até 1 GiB). |
| `in.ThumbnailFilename` | `string` | Não | Nome opcional do arquivo de miniatura. |
| `in.ThumbnailContentType` | `string` | Não | Tipo de mídia MIME opcional da imagem de miniatura. |
| `in.ThumbnailReader` | `io.Reader` | Não | Fluxo de leitura opcional com a imagem de miniatura. |
| `in.DisplayFilename` | `string` | Não | Nome de exibição opcional que substitui o nome armazenado no formulário de envio. |

**Retorno:** `(Attachment, *Response, error)`. Os dados do anexo criado, como identificador, título, extensão, data de envio e URLs de miniatura, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do anexo. |
| `Version` | `StringID` | Versão do anexo em formato textual. |
| `Date` | `EpochMillis` | Momento do envio do arquivo em milissegundos desde a época Unix. |
| `Title` | `string` | Título de exibição ou nome do arquivo anexado. |
| `Extension` | `string` | Extensão do arquivo sem o ponto inicial. |
| `ThumbnailSmall` | `string` | Endereço da miniatura pequena do anexo. |
| `ThumbnailMedium` | `string` | Endereço da miniatura média do anexo. |
| `ThumbnailLarge` | `string` | Endereço da miniatura grande do anexo. |
| `URL` | `string` | Endereço principal de acesso ao arquivo. |
| `URLWQuery` | `string` | Endereço assinado do anexo com parâmetros de consulta. |
| `URLWHost` | `string` | Endereço do anexo incluindo explicitamente o host. |
| `IsFolder` | `*bool` | Indica se o anexo representa uma pasta em vez de um arquivo simples. |
| `Mimetype` | `string` | Tipo de mídia MIME do arquivo no formato retornado pela API v2. |
| `MimeType` | `string` | Tipo de mídia MIME do arquivo no formato retornado pela API v3. |
| `UserID` | `StringID` | Identificador do usuário que enviou o anexo na API v3. |
| `DateCreated` | `EpochMillis` | Momento de criação do anexo em milissegundos desde a época Unix na API v3. |
| `DateUpdated` | `EpochMillis` | Momento da última atualização do anexo em milissegundos desde a época Unix na API v3. |
| `Hidden` | `bool` | Indica se o anexo está oculto. |
| `ParentID` | `StringID` | Identificador da entidade pai do anexo. |
| `Size` | `FlexInt` | Tamanho do arquivo em bytes. |
| `TotalComments` | `FlexInt` | Quantidade total de comentários registrados sobre este anexo. |
| `ResolvedComments` | `FlexInt` | Quantidade de comentários resolvidos sobre este anexo. |
| `User` | `*User` | Dados do usuário que enviou o anexo. |
| `Deleted` | `bool` | Indica se o anexo foi excluído. |
| `Orientation` | `string` | Orientação da imagem, quando aplicável. |
| `Type` | `FlexInt` | Código numérico do tipo de anexo. |
| `Source` | `FlexInt` | Código numérico que identifica a origem do anexo. |
| `EmailData` | `*AttachmentEmailData` | Metadados de e-mail quando o anexo se originou de uma mensagem eletrônica. |
| `WorkspaceID` | `StringID` | Identificador do workspace ao qual o anexo pertence na API v3. |
| `ParentCommentType` | `FlexInt` | Código do tipo de comentário pai na API v3. |
| `ParentEntityType` | `string` | Tipo da entidade pai à qual o anexo pertence na API v3. |
| `Signed` | `*bool` | Indica se o endereço de acesso ao anexo está assinado na API v3. |

**Erros para tratar:**

- `ErrBadRequest`: O nome do arquivo, o tipo de mídia ou o conteúdo enviado é inválido. Confira os metadados do arquivo antes de reenviar.
- `ErrForbidden`: A conta não tem permissão para adicionar anexos neste recurso.
- `ErrNotFound`: O recurso de destino não foi localizado no espaço de trabalho.
- `ErrWriteResponseUnreadable`: O arquivo foi aceito pelo servidor, mas a resposta não pôde ser lida. Liste os anexos antes de enviar outra cópia.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
att, _, err := client.Attachments.Create(ctx, "90123456", "task", "86a1b2c3d", clickup.AttachmentsCreateInput{
	Filename:    "resumo.txt",
	ContentType: "text/plain",
	Reader:      strings.NewReader("Resumo semanal do projeto."),
})
if err != nil {
	return err
}
fmt.Println(att.ID, att.Title)
```

### Attachments.CreateTaskAttachment

Envia um arquivo por fluxo contínuo para anexá-lo diretamente a uma tarefa usando a rota v2 do ClickUp, com suporte opcional a identificadores personalizados.

**Quando usar:** Use para anexar comprovantes, relatórios ou imagens a uma tarefa específica quando você já tem o identificador da tarefa ou seu código personalizado.

**Rota da API:** `POST /v2/task/{task_id}/attachment`

```go
func (s *AttachmentsService) CreateTaskAttachment(ctx context.Context, taskID string, in AttachmentsCreateTaskAttachmentInput, opts *AttachmentsCreateTaskAttachmentOptions) (Attachment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `taskID` | `string` | Sim | Identificador da tarefa que receberá o arquivo anexado. |
| `in.Filename` | `string` | Não | Nome do arquivo enviado, sem caracteres de controle. |
| `in.ContentType` | `string` | Não | Tipo de mídia MIME opcional do arquivo. |
| `in.Reader` | `io.Reader` | Não | Fluxo de leitura com o conteúdo binário do arquivo (até 1 GiB). |
| `opts.CustomTaskIDs` | `bool` | Não | Indica que o identificador informado na requisição deve ser tratado como identificador personalizado de tarefa. |
| `opts.TeamID` | `string` | Não | Identificador do espaço de trabalho obrigatório sempre que o uso de identificadores personalizados estiver ativado. |

**Retorno:** `(Attachment, *Response, error)`. Os dados do anexo gravado na tarefa, incluindo identificador, título, data e endereços de visualização, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do anexo. |
| `Version` | `StringID` | Versão do anexo em formato textual. |
| `Date` | `EpochMillis` | Momento do envio do arquivo em milissegundos desde a época Unix. |
| `Title` | `string` | Título de exibição ou nome do arquivo anexado. |
| `Extension` | `string` | Extensão do arquivo sem o ponto inicial. |
| `ThumbnailSmall` | `string` | Endereço da miniatura pequena do anexo. |
| `ThumbnailMedium` | `string` | Endereço da miniatura média do anexo. |
| `ThumbnailLarge` | `string` | Endereço da miniatura grande do anexo. |
| `URL` | `string` | Endereço principal de acesso ao arquivo. |
| `URLWQuery` | `string` | Endereço assinado do anexo com parâmetros de consulta. |
| `URLWHost` | `string` | Endereço do anexo incluindo explicitamente o host. |
| `IsFolder` | `*bool` | Indica se o anexo representa uma pasta em vez de um arquivo simples. |
| `Mimetype` | `string` | Tipo de mídia MIME do arquivo no formato retornado pela API v2. |
| `MimeType` | `string` | Tipo de mídia MIME do arquivo no formato retornado pela API v3. |
| `UserID` | `StringID` | Identificador do usuário que enviou o anexo na API v3. |
| `DateCreated` | `EpochMillis` | Momento de criação do anexo em milissegundos desde a época Unix na API v3. |
| `DateUpdated` | `EpochMillis` | Momento da última atualização do anexo em milissegundos desde a época Unix na API v3. |
| `Hidden` | `bool` | Indica se o anexo está oculto. |
| `ParentID` | `StringID` | Identificador da entidade pai do anexo. |
| `Size` | `FlexInt` | Tamanho do arquivo em bytes. |
| `TotalComments` | `FlexInt` | Quantidade total de comentários registrados sobre este anexo. |
| `ResolvedComments` | `FlexInt` | Quantidade de comentários resolvidos sobre este anexo. |
| `User` | `*User` | Dados do usuário que enviou o anexo. |
| `Deleted` | `bool` | Indica se o anexo foi excluído. |
| `Orientation` | `string` | Orientação da imagem, quando aplicável. |
| `Type` | `FlexInt` | Código numérico do tipo de anexo. |
| `Source` | `FlexInt` | Código numérico que identifica a origem do anexo. |
| `EmailData` | `*AttachmentEmailData` | Metadados de e-mail quando o anexo se originou de uma mensagem eletrônica. |
| `WorkspaceID` | `StringID` | Identificador do workspace ao qual o anexo pertence na API v3. |
| `ParentCommentType` | `FlexInt` | Código do tipo de comentário pai na API v3. |
| `ParentEntityType` | `string` | Tipo da entidade pai à qual o anexo pertence na API v3. |
| `Signed` | `*bool` | Indica se o endereço de acesso ao anexo está assinado na API v3. |

**Erros para tratar:**

- `ErrTeamIDRequired`: O uso de identificadores personalizados foi ativado sem informar o identificador do espaço de trabalho. Preencha o espaço de trabalho nas opções.
- `ErrBadRequest`: O nome do arquivo ou o tipo de mídia enviado não foi aceito. Revise os dados do envio.
- `ErrNotFound`: A tarefa informada não foi encontrada ou está inacessível para esta conta.
- `ErrWriteResponseUnreadable`: O servidor aceitou o envio, mas não foi possível ler a resposta. Confira os anexos da tarefa antes de reenviar.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
att, _, err := client.Attachments.CreateTaskAttachment(ctx, "86a1b2c3d", clickup.AttachmentsCreateTaskAttachmentInput{
	Filename:    "relatorio.txt",
	ContentType: "text/plain",
	Reader:      strings.NewReader("Indicadores do mês."),
}, nil)
if err != nil {
	return err
}
fmt.Println(att.ID, att.Title)
```

### Attachments.Delete

Remove permanentemente um anexo do espaço de trabalho na API v3. A exclusão não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use para apagar em definitivo um arquivo enviado por engano ou que não deve mais permanecer armazenado no ClickUp.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/attachments/{attachment_id}`

```go
func (s *AttachmentsService) Delete(ctx context.Context, workspaceID string, attachmentID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `attachmentID` | `string` | Sim | Identificador único do anexo que será removido em definitivo. |

**Retorno:** `(*Response, error)`. Os metadados HTTP confirmando que o anexo foi excluído permanentemente.

**Erros para tratar:**

- `ErrUnauthorized`: Falha de autenticação. Confirme se o token configurado continua válido.
- `ErrForbidden`: A conta não tem permissão para excluir este anexo.
- `ErrNotFound`: O anexo informado não foi encontrado ou já havia sido excluído.
- `ErrWriteResponseUnreadable`: O servidor aceitou a exclusão, mas a resposta não pôde ser lida. Consulte os anexos do recurso para confirmar a remoção.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.

**Exemplo:**

```go
resp, err := client.Attachments.Delete(ctx, "90123456", "att_01928374")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Attachments.List

Lista uma página de anexos vinculados a um recurso na API v3, com controle opcional de tamanho de página e cursor.

**Quando usar:** Use quando quiser buscar anexos sob demanda, página por página, controlando o limite de itens por chamada.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments`

```go
func (s *AttachmentsService) List(ctx context.Context, workspaceID string, entityType string, entityID string, opts *AttachmentsListOptions) (AttachmentsListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `entityType` | `string` | Sim | Tipo do recurso alvo no espaço de trabalho, como tarefa ou mensagem. |
| `entityID` | `string` | Sim | Identificador único do recurso cujos anexos serão listados. |
| `opts.Cursor` | `string` | Não | Marcador opaco para buscar a próxima página de anexos. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de anexos retornados por página. |

**Retorno:** `(AttachmentsListResponse, *Response, error)`. Uma página com os anexos do recurso e o cursor para solicitar a página seguinte, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `NextCursor` | `string` | Marcador para solicitar a página seguinte, ou vazio quando não houver mais anexos. |
| `Data` | `[]Attachment` | Lista de anexos retornados na página atual. |

**Erros para tratar:**

- `ErrUnauthorized`: A API recusou as credenciais. Confira o token configurado.
- `ErrForbidden`: Sem permissão para visualizar os anexos deste recurso.
- `ErrNotFound`: O recurso informado não foi localizado no espaço de trabalho.
- `ErrRateLimited`: Limite de chamadas atingido. Espere antes de pedir a próxima página.
- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(25)
res, _, err := client.Attachments.List(ctx, "90123456", "task", "86a1b2c3d", &clickup.AttachmentsListOptions{Limit: &limit})
if err != nil {
	return err
}
fmt.Println(len(res.Data), res.NextCursor)
```

