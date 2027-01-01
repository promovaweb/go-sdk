# Docs (ClickUp SDK para Go)

Cria, busca, lista e edita documentos (ClickUp Docs) e suas páginas na API v3.

### Docs.All

Percorre todos os documentos do espaço de trabalho que atendem aos filtros informados, avançando automaticamente pelas páginas de cursor.

**Quando usar:** Use quando precisar listar ou indexar todos os documentos do espaço de trabalho sem controlar manualmente o cursor da próxima página.

**Rota da API:** Iterador auxiliar em memória que encadeia chamadas paginadas à busca de documentos seguindo o cursor devolvido pela API v3.

```go
func (s *DocsService) All(ctx context.Context, workspaceID string, opts *DocsSearchOptions) iter.Seq2[Doc, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.ID` | `string` | Não | Filtra a busca por um identificador específico de documento. |
| `opts.Creator` | `*float64` | Não | Filtra documentos pelo identificador do usuário criador. |
| `opts.Deleted` | `*bool` | Não | Filtra documentos conforme estejam excluídos ou não. |
| `opts.Archived` | `*bool` | Não | Filtra documentos conforme estejam arquivados ou ativos. |
| `opts.ParentID` | `string` | Não | Filtra documentos pertencentes a um objeto pai específico. |
| `opts.ParentType` | `string` | Não | Filtra documentos pelo tipo de objeto pai na hierarquia. |
| `opts.PageID` | `string` | Não | Filtra documentos que contenham uma página específica. |
| `opts.Limit` | `*float64` | Não | Quantidade máxima de documentos retornados por página. |
| `opts.Cursor` | `string` | Não | Marcador de posição usado para buscar a página atual de resultados. |
| `opts.NextCursor` | `string` | Não | Marcador de continuação para avançar na paginação dos resultados. |
| `opts.CreatedBefore` | `*float64` | Não | Limita os resultados a documentos criados antes do instante informado. |
| `opts.CreatedAfter` | `*float64` | Não | Limita os resultados a documentos criados após o instante informado. |

**Retorno:** `iter.Seq2[Doc, error]`. Uma sequência que entrega cada documento encontrado e interrompe com erro se alguma página falhar.

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for doc, err := range client.Docs.All(ctx, "9010001", nil) {
	if err != nil {
		return err
	}
	fmt.Println(doc.ID, doc.Name)
}
```

### Docs.Create

Cria um novo documento no espaço de trabalho, podendo vinculá-lo a um item pai, definir visibilidade e já incluir uma primeira página em branco.

**Quando usar:** Use para gerar documentação automática, atas de reunião ou wikis diretamente dentro do ClickUp.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/docs`

```go
func (s *DocsService) Create(ctx context.Context, workspaceID string, req DocsCreateRequest) (Doc, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Name` | `*string` | Não | Título do novo documento. |
| `req.Parent.ID` | `StringID` | Não | Identificador do objeto pai, no formato correspondente ao seu tipo. |
| `req.Parent.Type` | `string` | Não | Categoria do objeto pai, como tarefa, espaço, pasta, lista ou visão geral do espaço de trabalho. |
| `req.CreatePage` | `*bool` | Não | Define se uma primeira página em branco deve ser criada automaticamente junto com o documento. |
| `req.ShareWithTeam` | `*bool` | Não | Indica se todos os membros do espaço de trabalho devem receber acesso ao novo documento. |
| `req.Type` | `*string` | Não | Modalidade do documento, como padrão, wiki ou ata de reunião. |
| `req.SidebarView` | `*bool` | Não | Define se o documento fica fixado na barra lateral sob o elemento pai. |
| `req.Visibility` | `*string` | Não | Nível de visibilidade do documento, como público, privado, pessoal ou oculto. |

**Retorno:** `(Doc, *Response, error)`. O documento recém-criado com identificador, título, tipo e visibilidade, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do documento. |
| `DateCreated` | `EpochMillis` | Instante de criação do documento, em milissegundos. |
| `DateUpdated` | `EpochMillis` | Instante da última atualização do documento, em milissegundos. |
| `Name` | `string` | Título do documento. |
| `Type` | `FlexInt` | Código numérico que classifica o tipo do documento. |
| `Parent` | `*DocParent` | Localização do elemento pai onde o documento está inserido na hierarquia. |
| `Public` | `bool` | Indica se o documento está compartilhado publicamente. |
| `WorkspaceID` | `StringID` | Identificador do espaço de trabalho que abriga o documento. |
| `Creator` | `FlexInt` | Identificador numérico do usuário que criou o documento. |
| `Avatar` | `*DocAvatar` | Ícone ou emoji configurado como avatar do documento. |
| `Deleted` | `bool` | Indica se o documento foi excluído. |
| `DateDeleted` | `EpochMillis` | Instante em que o documento foi excluído, em milissegundos. |
| `DeletedBy` | `*FlexInt` | Identificador do usuário que excluiu o documento. |
| `Archived` | `bool` | Indica se o documento está arquivado. |
| `ArchivedBy` | `*FlexInt` | Identificador do usuário que arquivou o documento. |
| `DateArchived` | `EpochMillis` | Instante em que o documento foi arquivado, em milissegundos. |
| `PageDefaults` | `*PagePresentation` | Configurações padrão de apresentação aplicadas às páginas do documento. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
nome := "Manual de integração"
criarPagina := true
doc, _, err := client.Docs.Create(ctx, "9010001", clickup.DocsCreateRequest{
	Name:       &nome,
	CreatePage: &criarPagina,
})
if err != nil {
	return err
}
fmt.Println(doc.ID, doc.Name)
```

### Docs.CreatePage

Cria uma nova página dentro de um documento existente, na raiz ou aninhada sob outra página, com conteúdo em Markdown ou texto simples.

**Quando usar:** Use para adicionar novos capítulos, registros periódicos ou seções filhas a um documento já criado.

**Rota da API:** `POST /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages`

```go
func (s *DocsService) CreatePage(ctx context.Context, workspaceID string, docID string, req DocsCreatePageRequest) (Page, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `docID` | `string` | Sim | Identificador do documento que receberá a nova página. |
| `req.ParentPageID` | `*StringID` | Não | Identificador da página pai quando a nova página for aninhada; omitido para páginas na raiz. |
| `req.Name` | `*string` | Não | Título da nova página. |
| `req.SubTitle` | `*string` | Não | Subtítulo exibido logo abaixo do título da página. |
| `req.Content` | `*string` | Não | Conteúdo textual inicial da nova página. |
| `req.ContentFormat` | `*string` | Não | Formato do conteúdo enviado, podendo ser Markdown ou texto simples. |

**Retorno:** `(Page, *Response, error)`. A página recém-criada com identificador, título e conteúdo, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da página. |
| `DocID` | `StringID` | Identificador do documento pai ao qual a página pertence. |
| `ParentPageID` | `StringID` | Identificador da página pai quando esta página for aninhada. |
| `WorkspaceID` | `StringID` | Identificador do espaço de trabalho onde a página reside. |
| `Name` | `string` | Título da página. |
| `Pages` | `[]Page` | Subpáginas aninhadas sob esta página. |
| `SubTitle` | `string` | Subtítulo exibido abaixo do título da página. |
| `DateCreated` | `EpochMillis` | Instante de criação da página, em milissegundos. |
| `DateUpdated` | `EpochMillis` | Instante da última atualização geral da página, em milissegundos. |
| `Content` | `string` | Corpo textual da página em Markdown ou HTML. |
| `Avatar` | `*DocAvatar` | Ícone ou emoji exibido como avatar da página. |
| `CreatorID` | `FlexInt` | Identificador numérico do usuário criador da página. |
| `Deleted` | `bool` | Indica se a página foi excluída. |
| `DeletedBy` | `*FlexInt` | Identificador do usuário que excluiu a página. |
| `DateDeleted` | `EpochMillis` | Instante em que a página foi excluída, em milissegundos. |
| `DateEdited` | `EpochMillis` | Instante da última edição do conteúdo, em milissegundos. |
| `EditedBy` | `*FlexInt` | Identificador do usuário que realizou a edição mais recente. |
| `Archived` | `bool` | Indica se a página está arquivada. |
| `ArchivedBy` | `*FlexInt` | Identificador do usuário que arquivou a página. |
| `DateArchived` | `EpochMillis` | Instante em que a página foi arquivada, em milissegundos. |
| `Authors` | `[]FlexInt` | Identificadores dos usuários listados como autores da página. |
| `Contributors` | `[]FlexInt` | Identificadores dos usuários que contribuíram para a página. |
| `Followers` | `[]FlexInt` | Identificadores dos usuários que acompanham a página. |
| `GroupFollowers` | `[]StringID` | Identificadores dos grupos de usuários que acompanham a página. |
| `Cover` | `*PageCover` | Configuração da imagem ou cor de capa da página. |
| `Protected` | `bool` | Indica se a página está protegida contra alterações. |
| `ProtectedBy` | `*FlexInt` | Identificador do usuário que ativou a proteção da página. |
| `ProtectedNote` | `string` | Justificativa opcional exibida para explicar a proteção da página. |
| `PresentationDetails` | `*PagePresentation` | Configurações de tipografia e layout aplicadas à página. |
| `OrderIndex` | `OrderIndex` | Posição de ordenação da página na exibição. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
nome := "Guia rápido"
conteudo := "# Primeiros passos\nConfigure a chave de acesso."
formato := "text/md"
page, _, err := client.Docs.CreatePage(ctx, "9010001", "doc_01", clickup.DocsCreatePageRequest{
	Name:          &nome,
	Content:       &conteudo,
	ContentFormat: &formato,
})
if err != nil {
	return err
}
fmt.Println(page.ID, page.Name)
```

### Docs.DeletePage

Exclui permanentemente uma página de um documento. A exclusão não pode ser desfeita e não é repetida automaticamente em caso de falha de rede.

**Quando usar:** Use quando uma página obsoleta ou duplicada precisar ser removida em definitivo do documento.

**Rota da API:** `DELETE /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}`

```go
func (s *DocsService) DeletePage(ctx context.Context, workspaceID string, docID string, pageID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `docID` | `string` | Sim | Identificador do documento ao qual a página pertence. |
| `pageID` | `string` | Sim | Identificador da página que será apagada. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a exclusão permanente da página.

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Docs.DeletePage(ctx, "9010001", "doc_01", "page_09")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Docs.Get

Consulta os metadados de um documento específico do espaço de trabalho.

**Quando usar:** Use para verificar título, visibilidade, criador e datas de atualização de um documento antes de listar ou editar suas páginas.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}`

```go
func (s *DocsService) Get(ctx context.Context, workspaceID string, docID string) (Doc, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `docID` | `string` | Sim | Identificador do documento a consultar. |

**Retorno:** `(Doc, *Response, error)`. Os dados do documento solicitado, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único do documento. |
| `DateCreated` | `EpochMillis` | Instante de criação do documento, em milissegundos. |
| `DateUpdated` | `EpochMillis` | Instante da última atualização do documento, em milissegundos. |
| `Name` | `string` | Título do documento. |
| `Type` | `FlexInt` | Código numérico que classifica o tipo do documento. |
| `Parent` | `*DocParent` | Localização do elemento pai onde o documento está inserido na hierarquia. |
| `Public` | `bool` | Indica se o documento está compartilhado publicamente. |
| `WorkspaceID` | `StringID` | Identificador do espaço de trabalho que abriga o documento. |
| `Creator` | `FlexInt` | Identificador numérico do usuário que criou o documento. |
| `Avatar` | `*DocAvatar` | Ícone ou emoji configurado como avatar do documento. |
| `Deleted` | `bool` | Indica se o documento foi excluído. |
| `DateDeleted` | `EpochMillis` | Instante em que o documento foi excluído, em milissegundos. |
| `DeletedBy` | `*FlexInt` | Identificador do usuário que excluiu o documento. |
| `Archived` | `bool` | Indica se o documento está arquivado. |
| `ArchivedBy` | `*FlexInt` | Identificador do usuário que arquivou o documento. |
| `DateArchived` | `EpochMillis` | Instante em que o documento foi arquivado, em milissegundos. |
| `PageDefaults` | `*PagePresentation` | Configurações padrão de apresentação aplicadas às páginas do documento. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
doc, _, err := client.Docs.Get(ctx, "9010001", "doc_01")
if err != nil {
	return err
}
fmt.Println(doc.ID, doc.Name)
```

### Docs.GetPage

Obtém os detalhes e o conteúdo completo de uma página específica de um documento.

**Quando usar:** Use quando precisar ler o texto de uma página em Markdown ou texto simples para exibição, backup ou sincronização.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}`

```go
func (s *DocsService) GetPage(ctx context.Context, workspaceID string, docID string, pageID string, opts *DocsGetPageOptions) (Page, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `docID` | `string` | Sim | Identificador do documento que contém a página. |
| `pageID` | `string` | Sim | Identificador da página que será lida. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo retornado da página. |

**Retorno:** `(Page, *Response, error)`. A página solicitada com título, subtítulo, hierarquia e conteúdo, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da página. |
| `DocID` | `StringID` | Identificador do documento pai ao qual a página pertence. |
| `ParentPageID` | `StringID` | Identificador da página pai quando esta página for aninhada. |
| `WorkspaceID` | `StringID` | Identificador do espaço de trabalho onde a página reside. |
| `Name` | `string` | Título da página. |
| `Pages` | `[]Page` | Subpáginas aninhadas sob esta página. |
| `SubTitle` | `string` | Subtítulo exibido abaixo do título da página. |
| `DateCreated` | `EpochMillis` | Instante de criação da página, em milissegundos. |
| `DateUpdated` | `EpochMillis` | Instante da última atualização geral da página, em milissegundos. |
| `Content` | `string` | Corpo textual da página em Markdown ou HTML. |
| `Avatar` | `*DocAvatar` | Ícone ou emoji exibido como avatar da página. |
| `CreatorID` | `FlexInt` | Identificador numérico do usuário criador da página. |
| `Deleted` | `bool` | Indica se a página foi excluída. |
| `DeletedBy` | `*FlexInt` | Identificador do usuário que excluiu a página. |
| `DateDeleted` | `EpochMillis` | Instante em que a página foi excluída, em milissegundos. |
| `DateEdited` | `EpochMillis` | Instante da última edição do conteúdo, em milissegundos. |
| `EditedBy` | `*FlexInt` | Identificador do usuário que realizou a edição mais recente. |
| `Archived` | `bool` | Indica se a página está arquivada. |
| `ArchivedBy` | `*FlexInt` | Identificador do usuário que arquivou a página. |
| `DateArchived` | `EpochMillis` | Instante em que a página foi arquivada, em milissegundos. |
| `Authors` | `[]FlexInt` | Identificadores dos usuários listados como autores da página. |
| `Contributors` | `[]FlexInt` | Identificadores dos usuários que contribuíram para a página. |
| `Followers` | `[]FlexInt` | Identificadores dos usuários que acompanham a página. |
| `GroupFollowers` | `[]StringID` | Identificadores dos grupos de usuários que acompanham a página. |
| `Cover` | `*PageCover` | Configuração da imagem ou cor de capa da página. |
| `Protected` | `bool` | Indica se a página está protegida contra alterações. |
| `ProtectedBy` | `*FlexInt` | Identificador do usuário que ativou a proteção da página. |
| `ProtectedNote` | `string` | Justificativa opcional exibida para explicar a proteção da página. |
| `PresentationDetails` | `*PagePresentation` | Configurações de tipografia e layout aplicadas à página. |
| `OrderIndex` | `OrderIndex` | Posição de ordenação da página na exibição. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.Docs.GetPage(ctx, "9010001", "doc_01", "page_09", nil)
if err != nil {
	return err
}
fmt.Println(page.ID, page.Name)
```

### Docs.ListPages

Lista as páginas de um documento incluindo o conteúdo de cada uma, com controle opcional de profundidade e formato do texto.

**Quando usar:** Use quando precisar baixar de uma só vez a estrutura e o texto completo das páginas de um documento.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages`

```go
func (s *DocsService) ListPages(ctx context.Context, workspaceID string, docID string, opts *DocsListPagesOptions) ([]Page, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `docID` | `string` | Sim | Identificador do documento cujas páginas serão retornadas. |
| `opts.MaxPageDepth` | `*int64` | Não | Profundidade máxima de subpáginas incluídas na listagem. |
| `opts.ContentFormat` | `string` | Não | Formato desejado para o conteúdo retornado das páginas. |

**Retorno:** `([]Page, *Response, error)`. A lista de páginas do documento com seus conteúdos e subpáginas aninhadas, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da página. |
| `DocID` | `StringID` | Identificador do documento pai ao qual a página pertence. |
| `ParentPageID` | `StringID` | Identificador da página pai quando esta página for aninhada. |
| `WorkspaceID` | `StringID` | Identificador do espaço de trabalho onde a página reside. |
| `Name` | `string` | Título da página. |
| `Pages` | `[]Page` | Subpáginas aninhadas sob esta página. |
| `SubTitle` | `string` | Subtítulo exibido abaixo do título da página. |
| `DateCreated` | `EpochMillis` | Instante de criação da página, em milissegundos. |
| `DateUpdated` | `EpochMillis` | Instante da última atualização geral da página, em milissegundos. |
| `Content` | `string` | Corpo textual da página em Markdown ou HTML. |
| `Avatar` | `*DocAvatar` | Ícone ou emoji exibido como avatar da página. |
| `CreatorID` | `FlexInt` | Identificador numérico do usuário criador da página. |
| `Deleted` | `bool` | Indica se a página foi excluída. |
| `DeletedBy` | `*FlexInt` | Identificador do usuário que excluiu a página. |
| `DateDeleted` | `EpochMillis` | Instante em que a página foi excluída, em milissegundos. |
| `DateEdited` | `EpochMillis` | Instante da última edição do conteúdo, em milissegundos. |
| `EditedBy` | `*FlexInt` | Identificador do usuário que realizou a edição mais recente. |
| `Archived` | `bool` | Indica se a página está arquivada. |
| `ArchivedBy` | `*FlexInt` | Identificador do usuário que arquivou a página. |
| `DateArchived` | `EpochMillis` | Instante em que a página foi arquivada, em milissegundos. |
| `Authors` | `[]FlexInt` | Identificadores dos usuários listados como autores da página. |
| `Contributors` | `[]FlexInt` | Identificadores dos usuários que contribuíram para a página. |
| `Followers` | `[]FlexInt` | Identificadores dos usuários que acompanham a página. |
| `GroupFollowers` | `[]StringID` | Identificadores dos grupos de usuários que acompanham a página. |
| `Cover` | `*PageCover` | Configuração da imagem ou cor de capa da página. |
| `Protected` | `bool` | Indica se a página está protegida contra alterações. |
| `ProtectedBy` | `*FlexInt` | Identificador do usuário que ativou a proteção da página. |
| `ProtectedNote` | `string` | Justificativa opcional exibida para explicar a proteção da página. |
| `PresentationDetails` | `*PagePresentation` | Configurações de tipografia e layout aplicadas à página. |
| `OrderIndex` | `OrderIndex` | Posição de ordenação da página na exibição. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pages, _, err := client.Docs.ListPages(ctx, "9010001", "doc_01", nil)
if err != nil {
	return err
}
fmt.Println(len(pages))
```

### Docs.PageListing

Lista apenas a árvore resumida de páginas de um documento, sem trazer o corpo de texto completo de cada página.

**Quando usar:** Use para montar um sumário ou localizar o identificador de uma página específica gastando menos banda do que na listagem completa.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/page_listing`

```go
func (s *DocsService) PageListing(ctx context.Context, workspaceID string, docID string, opts *DocsPageListingOptions) ([]PageListingItem, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `docID` | `string` | Sim | Identificador do documento cuja estrutura de páginas será consultada. |
| `opts.MaxPageDepth` | `*int64` | Não | Profundidade máxima de subpáginas percorrida na árvore. |
| `opts.TargetPageID` | `string` | Não | Identificador da página inicial usada como raiz da listagem parcial. |

**Retorno:** `([]PageListingItem, *Response, error)`. A árvore resumida das páginas do documento com identificador, nome e hierarquia, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador único da página. |
| `DocID` | `StringID` | Identificador do documento pai. |
| `ParentPageID` | `StringID` | Identificador da página pai, quando aninhada. |
| `WorkspaceID` | `StringID` | Identificador do espaço de trabalho ao qual a página pertence. |
| `Name` | `string` | Título da página. |
| `Pages` | `[]PageListingItem` | Subpáginas filhas aninhadas neste nó. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
items, _, err := client.Docs.PageListing(ctx, "9010001", "doc_01", nil)
if err != nil {
	return err
}
fmt.Println(len(items))
```

### Docs.Search

Busca uma página de documentos no espaço de trabalho aplicando filtros opcionais por criador, pai, datas ou estado de arquivamento.

**Quando usar:** Use quando quiser consultar documentos sob demanda com controle manual da paginação ou aplicar filtros específicos de busca.

**Rota da API:** `GET /api/v3/workspaces/{workspace_id}/docs`

```go
func (s *DocsService) Search(ctx context.Context, workspaceID string, opts *DocsSearchOptions) (DocsSearchResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `opts.ID` | `string` | Não | Filtra a busca por um identificador específico de documento. |
| `opts.Creator` | `*float64` | Não | Filtra documentos pelo identificador do usuário criador. |
| `opts.Deleted` | `*bool` | Não | Filtra documentos conforme estejam excluídos ou não. |
| `opts.Archived` | `*bool` | Não | Filtra documentos conforme estejam arquivados ou ativos. |
| `opts.ParentID` | `string` | Não | Filtra documentos pertencentes a um objeto pai específico. |
| `opts.ParentType` | `string` | Não | Filtra documentos pelo tipo de objeto pai na hierarquia. |
| `opts.PageID` | `string` | Não | Filtra documentos que contenham uma página específica. |
| `opts.Limit` | `*float64` | Não | Quantidade máxima de documentos retornados por página. |
| `opts.Cursor` | `string` | Não | Marcador de posição usado para buscar a página atual de resultados. |
| `opts.NextCursor` | `string` | Não | Marcador de continuação para avançar na paginação dos resultados. |
| `opts.CreatedBefore` | `*float64` | Não | Limita os resultados a documentos criados antes do instante informado. |
| `opts.CreatedAfter` | `*float64` | Não | Limita os resultados a documentos criados após o instante informado. |

**Retorno:** `(DocsSearchResponse, *Response, error)`. A página de documentos encontrados junto com o marcador para a próxima página, além dos dados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Docs` | `[]Doc` | Documentos que atendem aos filtros informados. |
| `NextCursor` | `string` | Marcador para solicitar a próxima página de resultados, vazio quando não houver mais itens. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Docs.Search(ctx, "9010001", nil)
if err != nil {
	return err
}
fmt.Println(len(res.Docs), res.NextCursor)
```

### Docs.UpdatePage

Edita título, subtítulo, conteúdo, posição, arquivamento ou página pai de uma página existente, permitindo substituir ou acrescentar texto.

**Quando usar:** Use para manter documentação atualizada automaticamente, reorganizar a árvore de páginas ou acrescentar notas no início ou no fim do texto.

**Rota da API:** `PUT /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}`

```go
func (s *DocsService) UpdatePage(ctx context.Context, workspaceID string, docID string, pageID string, req DocsUpdatePageRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `docID` | `string` | Sim | Identificador do documento que contém a página. |
| `pageID` | `string` | Sim | Identificador da página que será atualizada. |
| `req.Name` | `*string` | Não | Novo título da página, respeitando o limite de 1024 caracteres. |
| `req.SubTitle` | `*string` | Não | Novo subtítulo exibido sob o título, respeitando o limite de 1024 caracteres. |
| `req.Content` | `*string` | Não | Texto atualizado aplicado ao corpo da página. |
| `req.Archived` | `*bool` | Não | Define se a página fica arquivada ou é restaurada ao estado ativo. |
| `req.ParentPageID` | `*StringID` | Não | Identificador da página pai de destino dentro do mesmo documento, ou nulo para mover à raiz. |
| `req.Position` | `*float64` | Não | Nova posição da página entre suas irmãs, iniciando em zero. |
| `req.ContentEditMode` | `*string` | Não | Estratégia de atualização do conteúdo, permitindo substituir tudo, acrescentar ao final ou inserir no início. |
| `req.ContentFormat` | `*string` | Não | Formato do conteúdo enviado, como Markdown ou texto simples. |

**Retorno:** `(*Response, error)`. Os dados da resposta HTTP confirmando a atualização da página.

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
nome := "Guia rápido atualizado"
conteudo := "# Primeiros passos\nRevise o token antes de iniciar."
modo := "replace"
resp, err := client.Docs.UpdatePage(ctx, "9010001", "doc_01", "page_09", clickup.DocsUpdatePageRequest{
	Name:            &nome,
	Content:         &conteudo,
	ContentEditMode: &modo,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

