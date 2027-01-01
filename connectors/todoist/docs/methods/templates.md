# Templates (Todoist SDK para Go)

Exporta projetos como modelos reutilizáveis e importa modelos em projetos existentes.

### Templates.Categories

Lista as categorias disponíveis na galeria de modelos do Todoist.

**Quando usar:** Ajuda a montar menus de descoberta ou filtros de catálogo por tipo de modelo e idioma antes de listar os modelos de cada categoria.

**Rota da API:** `GET /api/v1/templates/categories`

```go
func (s *TemplatesService) Categories(ctx context.Context, opts TemplateCategoriesOptions) (TemplateCategoriesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.TemplateType` | `string` | Não | Filtra as categorias por tipo de modelo: setup, project ou all. |
| `opts.Locale` | `string` | Não | Idioma desejado para os textos das categorias. |

**Retorno:** `(TemplateCategoriesResponse, *Response, error)`. A lista de categorias da galeria com metadados de cada uma, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Categories` | `[]TemplateCategory` | Lista de categorias retornadas pela galeria de modelos. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
result, resp, err := client.Templates.Categories(ctx, todoist.TemplateCategoriesOptions{
	TemplateType: "project",
	Locale:       "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(len(result.Categories), resp.StatusCode)
```

### Templates.CreateProjectFromFile

Cria um projeto novo importando a estrutura a partir de um arquivo CSV de modelo.

**Quando usar:** Recomendado para provisionar projetos completos de clientes ou equipes a partir de uma planilha CSV enviada em formato multipart. Se a requisição falhar, valide se o projeto foi criado antes de enviar outra vez.

**Rota da API:** `POST /api/v1/templates/create_project_from_file`

```go
func (s *TemplatesService) CreateProjectFromFile(ctx context.Context, params ProjectImportCSVParams) (ProjectImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório do novo projeto criado com os dados do CSV. |
| `params.WorkspaceID` | `string` | Não | Workspace opcional onde o projeto importado será criado. |
| `params.File.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `params.File.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `params.File.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |

**Retorno:** `(ProjectImportResult, *Response, error)`. O resultado da importação com o identificador do projeto criado e os itens importados, além dos metadados da resposta HTTP e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectID` | `string` | Código do novo projeto criado, preenchido quando a importação gera um projeto do zero. |
| `Status` | `string` | Resultado textual da importação, geralmente "ok". |
| `TemplateType` | `string` | Categoria do modelo processado, normalmente "project". |
| `Projects` | `[]Project` | Projetos criados ou atualizados pela operação. |
| `Sections` | `[]Section` | Seções criadas a partir do arquivo ou modelo. |
| `Tasks` | `[]Task` | Tarefas geradas durante a importação. |
| `Comments` | `[]Comment` | Comentários de tarefas trazidos na importação. |
| `ProjectNotes` | `[]Comment` | Comentários vinculados diretamente ao projeto importado. |
| `Reminders` | `[]Reminder` | Lembretes importados junto com as tarefas. |
| `DiscardedFields` | `[]DiscardedField` | Campos ignorados durante a importação por limitações do plano da conta. |
| `ProjectViewOptionsDefaults` | `[]ImportedProjectViewOptionsDefault` | Preferências padrão de visualização aplicadas aos projetos importados. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
csvContent := "TYPE,CONTENT,DESCRIPTION,PRIORITY,INDENT,AUTHOR,RESPONSIBLE,DATE,DATE_LANG,TIMEZONE\ntask,Preparar pauta semanal,,1,1,,,amanhã,pt,\n"
imported, resp, err := client.Templates.CreateProjectFromFile(ctx, todoist.ProjectImportCSVParams{
	Name: "Planejamento de Conteúdo",
	File: todoist.FileUpload{
		FileName:    "planejamento-conteudo.csv",
		ContentType: "text/csv",
		Reader:      strings.NewReader(csvContent),
	},
})
if err != nil {
	return err
}
fmt.Println(imported.ProjectID, imported.Status, resp.StatusCode)
```

### Templates.CreateUserTemplate

Salva um projeto existente como modelo próprio na conta do usuário.

**Quando usar:** Permite transformar um projeto já validado em um padrão reutilizável para futuras demandas ou para compartilhar com o espaço de trabalho. A operação cria um novo registro e não é reenviada automaticamente.

**Rota da API:** `POST /api/v1/templates/user`

```go
func (s *TemplatesService) CreateUserTemplate(ctx context.Context, params UserTemplateCreate) (Template, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório exibido na galeria de modelos. |
| `params.Description` | `string` | Sim | Texto obrigatório que explica o propósito do modelo. |
| `params.Color` | `FlexString` | Sim | Cor obrigatória do modelo, informada por nome ou código numérico. |
| `params.ProjectID` | `string` | Sim | Projeto de origem obrigatório usado como base do modelo. |
| `params.TemplateType` | `string` | Não | Tipo do modelo, assumindo "project" quando deixado em branco. |
| `params.ForWorkspace` | `*bool` | Não | Compartilha o modelo com todo o workspace quando verdadeiro. |
| `params.Content.Projects.Description` | `string` | Não | Texto explicativo sobre o objetivo ou uso do projeto. |
| `params.Content.Projects.Icon` | `string` | Não | Nome opcional do ícone exibido junto ao projeto. |
| `params.Content.Projects.ViewStyle` | `ProjectViewStyle` | Não | Modo padrão de exibição do projeto, podendo ser list, board, calendar ou table. |
| `params.Content.Sections.ID` | `string` | Sim | Identificador local usado pelas tarefas do modelo para apontar para esta seção. |
| `params.Content.Sections.Name` | `string` | Sim | Título exibido no cabeçalho da seção. |
| `params.Content.Sections.Description` | `string` | Não | Texto opcional que explica o propósito da seção. |
| `params.Content.Items.ID` | `string` | Sim | Identificador local usado para referenciar esta tarefa dentro do próprio modelo. |
| `params.Content.Items.Content` | `string` | Não | Título principal exibido na tarefa. |
| `params.Content.Items.Description` | `string` | Não | Texto descritivo complementar com instruções ou detalhes da tarefa. |
| `params.Content.Items.Priority` | `Priority` | Não | Nível de prioridade na escala invertida do Todoist, de 4 (mais alta) até 1 (normal). |
| `params.Content.Items.Labels` | `[]string` | Não | Nomes das etiquetas aplicadas à tarefa. |
| `params.Content.Items.ParentID` | `string` | Não | Identificador local de outra tarefa do modelo quando este item é uma subtarefa. |
| `params.Content.Items.SectionID` | `string` | Não | Identificador local da seção do modelo à qual a tarefa pertence. |
| `params.Content.Items.AssignedByUID` | `string` | Não | Identificador do usuário que atribuiu a tarefa no modelo. |
| `params.Content.Items.ResponsibleUID` | `string` | Não | Identificador do colaborador definido como responsável pela tarefa. |
| `params.Content.Items.Due.Date` | `string` | Não | Data ou data e hora estruturada para o vencimento da tarefa no modelo. |
| `params.Content.Items.Due.String` | `string` | Não | Expressão em linguagem natural que descreve quando a tarefa vence. |
| `params.Content.Items.Due.Lang` | `string` | Não | Código de idioma de duas letras aplicado ao texto de vencimento. |
| `params.Content.Items.Due.Time` | `string` | Não | Horário opcional associado a vencimentos informados em formato bruto. |
| `params.Content.Items.Due.Timezone` | `string` | Não | Nome do fuso horário no padrão IANA quando o vencimento é fixo. |
| `params.Content.Items.Due.DateType` | `string` | Não | Tipo de interpretação da data, como floating_date, floating_datetime ou fixed_datetime. |
| `params.Content.Items.Due.IsRecurring` | `bool` | Não | Indica se o vencimento da tarefa se repete automaticamente após a conclusão. |
| `params.Content.Items.Deadline.Date` | `string` | Não | Data estruturada do prazo final no formato AAAA-MM-DD. |
| `params.Content.Items.Deadline.String` | `string` | Não | Texto em linguagem natural que descreve o prazo em modelos com data bruta. |
| `params.Content.Items.Deadline.Lang` | `string` | Não | Código de idioma de duas letras usado para interpretar o prazo. |
| `params.Content.Items.Duration.Amount` | `int` | Sim | Valor numérico positivo que mede a duração estimada. |
| `params.Content.Items.Duration.Unit` | `DurationUnit` | Sim | Unidade de medida aplicada ao valor, podendo ser minute ou day. |
| `params.Content.Notes.ItemID` | `string` | Sim | Identificador local da tarefa do modelo à qual este comentário pertence. |
| `params.Content.Notes.Content` | `string` | Não | Texto do comentário salvo no modelo. |
| `params.Content.Notes.FileAttachment.FileName` | `string` | Sim | Nome do arquivo registrado no anexo do modelo. |
| `params.Content.Notes.FileAttachment.FileSize` | `*int64` | Não | Tamanho do arquivo anexado em bytes. |
| `params.Content.Notes.FileAttachment.FileType` | `string` | Não | Tipo MIME do conteúdo anexado. |
| `params.Content.Notes.FileAttachment.FileURL` | `string` | Não | Endereço de acesso ao arquivo do anexo. |
| `params.Content.Notes.FileAttachment.Image` | `string` | Não | URL da imagem de prévia associada ao anexo. |
| `params.Content.Notes.FileAttachment.UploadState` | `string` | Não | Estado textual do upload registrado para o arquivo. |
| `params.Content.Notes.PostedAt` | `string` | Não | Data e hora de criação registradas para o comentário. |
| `params.Content.Notes.PostedUID` | `string` | Não | Identificador do usuário autor do comentário. |
| `params.Content.ProjectNotes.Content` | `string` | Não | Texto do comentário associado ao projeto no modelo. |
| `params.Content.ProjectNotes.FileAttachment.FileName` | `string` | Sim | Nome do arquivo registrado no anexo do modelo. |
| `params.Content.ProjectNotes.FileAttachment.FileSize` | `*int64` | Não | Tamanho do arquivo anexado em bytes. |
| `params.Content.ProjectNotes.FileAttachment.FileType` | `string` | Não | Tipo MIME do conteúdo anexado. |
| `params.Content.ProjectNotes.FileAttachment.FileURL` | `string` | Não | Endereço de acesso ao arquivo do anexo. |
| `params.Content.ProjectNotes.FileAttachment.Image` | `string` | Não | URL da imagem de prévia associada ao anexo. |
| `params.Content.ProjectNotes.FileAttachment.UploadState` | `string` | Não | Estado textual do upload registrado para o arquivo. |
| `params.Content.ProjectNotes.PostedAt` | `string` | Não | Data e hora de registro do comentário. |
| `params.Content.ProjectNotes.PostedUID` | `string` | Não | Identificador do usuário que escreveu o comentário. |
| `params.Content.ProjectViewOptionsDefaults.CalendarSettings.Color` | `string` | Não | Modo de coloração do calendário no modelo, aceitando PRIORITY, LABEL ou PROJECT. |
| `params.Content.ProjectViewOptionsDefaults.CalendarSettings.Layout` | `string` | Não | Escala de exibição do calendário no modelo, definida como WEEK ou MONTH. |
| `params.Content.ProjectViewOptionsDefaults.CalendarSettings.VisibleDayCount` | `*int` | Não | Número de dias visíveis por vez na grade do calendário (1, 3 ou 7). |

**Retorno:** `(Template, *Response, error)`. O modelo recém-criado com seu identificador e propriedades, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do modelo no Todoist. |
| `Name` | `string` | Título exibido para o modelo. |
| `ShortDescription` | `string` | Resumo curto apresentado em listagens e cartões. |
| `LongDescription` | `string` | Descrição completa do funcionamento e estrutura do modelo. |
| `Instructions` | `string` | Orientações opcionais de uso fornecidas pelo criador. |
| `TemplateType` | `string` | Tipo estrutural do modelo, podendo ser project ou setup. |
| `TemplateSource` | `string` | Origem do modelo, podendo ser todoist ou user. |
| `TemplateColor` | `string` | Identificador de cor associado ao modelo, se definido. |
| `BackgroundColor` | `string` | Cor de fundo usada na exibição do modelo no tema claro. |
| `BackgroundColorDark` | `string` | Cor de fundo usada na exibição do modelo no tema escuro. |
| `CoverImage` | `string` | URL da imagem de capa exibida na página do modelo. |
| `PreviewImage` | `string` | URL da imagem de pré-visualização da estrutura do modelo. |
| `ThumbnailImage` | `string` | URL da miniatura exibida no tema claro. |
| `ThumbnailImageDark` | `string` | URL da miniatura exibida no tema escuro. |
| `VideoURL` | `string` | Endereço opcional de um vídeo que apresenta o modelo. |
| `VideoPreviewImageURL` | `string` | URL da imagem de prévia do vídeo explicativo. |
| `VideoThumbnailImage` | `string` | URL da miniatura do vídeo do modelo. |
| `ImportURL` | `string` | Link direto para importar o modelo, quando disponível. |
| `CategoryIDs` | `[]string` | Códigos das categorias às quais o modelo pertence. |
| `MoreResources` | `[]ContentfulLink` | Links complementares relacionados ao tema do modelo. |
| `Creator` | `TemplatePerson` | Dados da pessoa autora do modelo. |
| `LastEditedBy` | `*TemplatePerson` | Dados da última pessoa que editou o modelo, quando houver. |
| `LastEditedAt` | `string` | Data e hora da última edição no padrão RFC 3339. |
| `SEO` | `*ContentfulSEO` | Metadados opcionais de indexação e compartilhamento do modelo. |
| `ViewType` | `ProjectViewStyle` | Estilo de visualização padrão do projeto, como list, board, calendar ou table. |
| `WorkspaceID` | `string` | Código do workspace proprietário do modelo, quando aplicável. |
| `CanEdit` | `bool` | Informa se o usuário autenticado tem permissão para editar o modelo. |
| `SharedWithWorkspaceMembers` | `bool` | Mostra se os membros do workspace podem visualizar e usar o modelo. |
| `FilterCount` | `*int` | Quantidade de filtros incluídos em um modelo do tipo setup. |
| `LabelCount` | `*int` | Quantidade de etiquetas incluídas em um modelo do tipo setup. |
| `ProjectCount` | `*int` | Quantidade de projetos incluídos em um modelo do tipo setup. |
| `Status` | `string` | Texto de confirmação, como ok, retornado ao atualizar um modelo do usuário. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
forWorkspace := false
tpl, resp, err := client.Templates.CreateUserTemplate(ctx, todoist.UserTemplateCreate{
	Name:         "Onboarding de Novo Cliente",
	Description:  "Lista de etapas iniciais para configurar a conta e o atendimento.",
	Color:        todoist.FlexString("blue"),
	ProjectID:    "2203306141",
	TemplateType: "project",
	ForWorkspace: &forWorkspace,
})
if err != nil {
	return err
}
fmt.Println(tpl.ID, tpl.Name, resp.StatusCode)
```

### Templates.DeleteUserTemplate

Apaga permanentemente um modelo criado pelo usuário.

**Quando usar:** Utilize apenas quando tiver certeza de que o modelo pessoal não será mais usado, pois a exclusão remove o registro de forma definitiva e não faz retentativa automática.

**Rota da API:** `DELETE /api/v1/templates/user/{template_id}`

```go
func (s *TemplatesService) DeleteUserTemplate(ctx context.Context, templateID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `string` | Sim | Identificador do modelo pertencente ao usuário que será excluído. |

**Retorno:** `(*Response, error)`. Os metadados da resposta HTTP e o erro, se a remoção não for concluída.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Templates.DeleteUserTemplate(ctx, "tpl_9f8e7d6c5b4a")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Templates.ExportFile

Baixa em fluxo contínuo o arquivo CSV de modelo gerado a partir de um projeto.

**Quando usar:** Prefira esta chamada quando quiser ler ou gravar o CSV diretamente em disco ou memória com controle de limite de bytes e encerramento explícito do fluxo após a leitura.

**Rota da API:** `GET /api/v1/templates/file`

```go
func (s *TemplatesService) ExportFile(ctx context.Context, opts TemplateFileOptions) (*DownloadStream, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.MaxBytes` | `int64` | Não | Teto máximo de bytes aceitos na leitura do fluxo; zero remove o limite fixo mantendo apenas timeout de inatividade e cancelamento do contexto. |
| `opts.ProjectID` | `string` | Sim | Código obrigatório do projeto que será exportado. |
| `opts.UseRelativeDates` | `*bool` | Não | Exporta datas de vencimento relativas em vez de datas fixas quando verdadeiro. |

**Retorno:** `(*DownloadStream, *Response, error)`. O fluxo de leitura do arquivo CSV que deve ser fechado após o uso, os metadados da resposta HTTP e o erro.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
relativeDates := true
stream, resp, err := client.Templates.ExportFile(ctx, todoist.TemplateFileOptions{
	ProjectID:        "2203306141",
	UseRelativeDates: &relativeDates,
	DownloadOptions:  todoist.DownloadOptions{MaxBytes: 5 << 20},
})
if err != nil {
	return err
}
defer stream.Close()

data, err := io.ReadAll(stream)
if err != nil {
	return err
}
fmt.Println(len(data), resp.StatusCode)
```

### Templates.ExportURL

Gera um endereço temporário para baixar o modelo exportado de um projeto.

**Quando usar:** Prático quando outro serviço ou o próprio usuário final fará o download do arquivo pelo link, evitando trafegar o conteúdo pelo seu servidor.

**Rota da API:** `GET /api/v1/templates/url`

```go
func (s *TemplatesService) ExportURL(ctx context.Context, opts TemplateFileOptions) (FileURLResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.MaxBytes` | `int64` | Não | Teto máximo de bytes aceitos na leitura do fluxo; zero remove o limite fixo mantendo apenas timeout de inatividade e cancelamento do contexto. |
| `opts.ProjectID` | `string` | Sim | Código obrigatório do projeto que será exportado. |
| `opts.UseRelativeDates` | `*bool` | Não | Exporta datas de vencimento relativas em vez de datas fixas quando verdadeiro. |

**Retorno:** `(FileURLResponse, *Response, error)`. O nome do arquivo e o link de download do modelo exportado, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileName` | `string` | Nome atribuído ao arquivo do modelo exportado. |
| `FileURL` | `string` | Link direto para baixar o arquivo gerado. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
relativeDates := true
exported, resp, err := client.Templates.ExportURL(ctx, todoist.TemplateFileOptions{
	ProjectID:        "2203306141",
	UseRelativeDates: &relativeDates,
})
if err != nil {
	return err
}
fmt.Println(exported.FileName, exported.FileURL, resp.StatusCode)
```

### Templates.GenerateDescription

Gera automaticamente uma sugestão de descrição para um projeto ou modelo.

**Quando usar:** Facilita preencher o texto explicativo de um modelo novo com base no conteúdo de um projeto ou modelo existente, no idioma desejado. O pedido não é repetido sozinho se falhar.

**Rota da API:** `POST /api/v1/templates/generate_description`

```go
func (s *TemplatesService) GenerateDescription(ctx context.Context, params TemplateGenerateDescriptionRequest) (GenerateDescriptionResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.ProjectID` | `string` | Não | Código do projeto usado como fonte, quando a geração parte de um projeto. |
| `params.TemplateID` | `string` | Não | Código do modelo usado como fonte, quando a geração parte de um modelo existente. |
| `params.Locale` | `string` | Não | Idioma desejado para o texto gerado. |

**Retorno:** `(GenerateDescriptionResponse, *Response, error)`. O texto de descrição gerado, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Description` | `string` | Texto descritivo sugerido para o modelo. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
generated, resp, err := client.Templates.GenerateDescription(ctx, todoist.TemplateGenerateDescriptionRequest{
	ProjectID: "2203306141",
	Locale:    "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(generated.Description, resp.StatusCode)
```

### Templates.Get

Busca os detalhes de um modelo público ou pessoal pelo identificador.

**Quando usar:** Necessário para exibir ficha completa, instruções, autor, imagens e recursos relacionados de um modelo antes de aplicá-lo.

**Rota da API:** `GET /api/v1/templates/{template_id}`

```go
func (s *TemplatesService) Get(ctx context.Context, templateID string, opts ...TemplateGetOptions) (Template, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `string` | Sim | Identificador do modelo público ou do usuário a ser consultado. |
| `opts.Locale` | `string` | Não | Idioma preferido para os textos retornados do modelo. |

**Retorno:** `(Template, *Response, error)`. Os dados completos do modelo solicitado, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do modelo no Todoist. |
| `Name` | `string` | Título exibido para o modelo. |
| `ShortDescription` | `string` | Resumo curto apresentado em listagens e cartões. |
| `LongDescription` | `string` | Descrição completa do funcionamento e estrutura do modelo. |
| `Instructions` | `string` | Orientações opcionais de uso fornecidas pelo criador. |
| `TemplateType` | `string` | Tipo estrutural do modelo, podendo ser project ou setup. |
| `TemplateSource` | `string` | Origem do modelo, podendo ser todoist ou user. |
| `TemplateColor` | `string` | Identificador de cor associado ao modelo, se definido. |
| `BackgroundColor` | `string` | Cor de fundo usada na exibição do modelo no tema claro. |
| `BackgroundColorDark` | `string` | Cor de fundo usada na exibição do modelo no tema escuro. |
| `CoverImage` | `string` | URL da imagem de capa exibida na página do modelo. |
| `PreviewImage` | `string` | URL da imagem de pré-visualização da estrutura do modelo. |
| `ThumbnailImage` | `string` | URL da miniatura exibida no tema claro. |
| `ThumbnailImageDark` | `string` | URL da miniatura exibida no tema escuro. |
| `VideoURL` | `string` | Endereço opcional de um vídeo que apresenta o modelo. |
| `VideoPreviewImageURL` | `string` | URL da imagem de prévia do vídeo explicativo. |
| `VideoThumbnailImage` | `string` | URL da miniatura do vídeo do modelo. |
| `ImportURL` | `string` | Link direto para importar o modelo, quando disponível. |
| `CategoryIDs` | `[]string` | Códigos das categorias às quais o modelo pertence. |
| `MoreResources` | `[]ContentfulLink` | Links complementares relacionados ao tema do modelo. |
| `Creator` | `TemplatePerson` | Dados da pessoa autora do modelo. |
| `LastEditedBy` | `*TemplatePerson` | Dados da última pessoa que editou o modelo, quando houver. |
| `LastEditedAt` | `string` | Data e hora da última edição no padrão RFC 3339. |
| `SEO` | `*ContentfulSEO` | Metadados opcionais de indexação e compartilhamento do modelo. |
| `ViewType` | `ProjectViewStyle` | Estilo de visualização padrão do projeto, como list, board, calendar ou table. |
| `WorkspaceID` | `string` | Código do workspace proprietário do modelo, quando aplicável. |
| `CanEdit` | `bool` | Informa se o usuário autenticado tem permissão para editar o modelo. |
| `SharedWithWorkspaceMembers` | `bool` | Mostra se os membros do workspace podem visualizar e usar o modelo. |
| `FilterCount` | `*int` | Quantidade de filtros incluídos em um modelo do tipo setup. |
| `LabelCount` | `*int` | Quantidade de etiquetas incluídas em um modelo do tipo setup. |
| `ProjectCount` | `*int` | Quantidade de projetos incluídos em um modelo do tipo setup. |
| `Status` | `string` | Texto de confirmação, como ok, retornado ao atualizar um modelo do usuário. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
tpl, resp, err := client.Templates.Get(ctx, "tpl_9f8e7d6c5b4a", todoist.TemplateGetOptions{
	Locale: "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(tpl.Name, tpl.ShortDescription, resp.StatusCode)
```

### Templates.ImportIntoProjectFromFile

Importa tarefas e seções de um arquivo CSV de modelo para dentro de um projeto já existente.

**Quando usar:** Escolha quando quiser acrescentar um bloco padronizado de atividades em um projeto em andamento sem criar outro projeto separado. Confira o projeto destino antes de reenviar em caso de erro de rede.

**Rota da API:** `POST /api/v1/templates/import_into_project_from_file`

```go
func (s *TemplatesService) ImportIntoProjectFromFile(ctx context.Context, params TemplateImportIntoProjectFileParams) (ProjectImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.ProjectID` | `string` | Sim | Código obrigatório do projeto que receberá os itens importados. |
| `params.File.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `params.File.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `params.File.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |

**Retorno:** `(ProjectImportResult, *Response, error)`. O resumo da importação com as seções, tarefas e comentários criados, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectID` | `string` | Código do novo projeto criado, preenchido quando a importação gera um projeto do zero. |
| `Status` | `string` | Resultado textual da importação, geralmente "ok". |
| `TemplateType` | `string` | Categoria do modelo processado, normalmente "project". |
| `Projects` | `[]Project` | Projetos criados ou atualizados pela operação. |
| `Sections` | `[]Section` | Seções criadas a partir do arquivo ou modelo. |
| `Tasks` | `[]Task` | Tarefas geradas durante a importação. |
| `Comments` | `[]Comment` | Comentários de tarefas trazidos na importação. |
| `ProjectNotes` | `[]Comment` | Comentários vinculados diretamente ao projeto importado. |
| `Reminders` | `[]Reminder` | Lembretes importados junto com as tarefas. |
| `DiscardedFields` | `[]DiscardedField` | Campos ignorados durante a importação por limitações do plano da conta. |
| `ProjectViewOptionsDefaults` | `[]ImportedProjectViewOptionsDefault` | Preferências padrão de visualização aplicadas aos projetos importados. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
csvContent := "TYPE,CONTENT,DESCRIPTION,PRIORITY,INDENT,AUTHOR,RESPONSIBLE,DATE,DATE_LANG,TIMEZONE\ntask,Conferir checklist de publicação,,2,1,,,hoje,pt,\n"
imported, resp, err := client.Templates.ImportIntoProjectFromFile(ctx, todoist.TemplateImportIntoProjectFileParams{
	ProjectID: "2203306141",
	File: todoist.FileUpload{
		FileName:    "checklist-publicacao.csv",
		ContentType: "text/csv",
		Reader:      strings.NewReader(csvContent),
	},
})
if err != nil {
	return err
}
fmt.Println(len(imported.Tasks), imported.Status, resp.StatusCode)
```

### Templates.ImportIntoProjectFromTemplateID

Importa o conteúdo de um modelo existente, pelo identificador, para dentro de um projeto.

**Quando usar:** Funciona bem para aplicar rapidamente checklists já salvos na galeria ou na conta do usuário em um projeto ativo. Como grava novos itens no projeto, não há retentativa automática.

**Rota da API:** `POST /api/v1/templates/import_into_project_from_template_id`

```go
func (s *TemplatesService) ImportIntoProjectFromTemplateID(ctx context.Context, params TemplateImportIntoProjectRequest) (ProjectImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.ProjectID` | `string` | Sim | Código obrigatório do projeto de destino. |
| `params.TemplateID` | `string` | Sim | Código obrigatório do modelo de origem. |
| `params.Locale` | `string` | Não | Idioma opcional usado ao resolver os conteúdos do modelo. |

**Retorno:** `(ProjectImportResult, *Response, error)`. O resultado da importação contendo os objetos adicionados ao projeto, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectID` | `string` | Código do novo projeto criado, preenchido quando a importação gera um projeto do zero. |
| `Status` | `string` | Resultado textual da importação, geralmente "ok". |
| `TemplateType` | `string` | Categoria do modelo processado, normalmente "project". |
| `Projects` | `[]Project` | Projetos criados ou atualizados pela operação. |
| `Sections` | `[]Section` | Seções criadas a partir do arquivo ou modelo. |
| `Tasks` | `[]Task` | Tarefas geradas durante a importação. |
| `Comments` | `[]Comment` | Comentários de tarefas trazidos na importação. |
| `ProjectNotes` | `[]Comment` | Comentários vinculados diretamente ao projeto importado. |
| `Reminders` | `[]Reminder` | Lembretes importados junto com as tarefas. |
| `DiscardedFields` | `[]DiscardedField` | Campos ignorados durante a importação por limitações do plano da conta. |
| `ProjectViewOptionsDefaults` | `[]ImportedProjectViewOptionsDefault` | Preferências padrão de visualização aplicadas aos projetos importados. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
imported, resp, err := client.Templates.ImportIntoProjectFromTemplateID(ctx, todoist.TemplateImportIntoProjectRequest{
	ProjectID:  "2203306141",
	TemplateID: "tpl_9f8e7d6c5b4a",
	Locale:     "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(len(imported.Tasks), imported.Status, resp.StatusCode)
```

### Templates.ImportUserTemplate

Cria um modelo pessoal enviando a estrutura de seções e tarefas diretamente em JSON.

**Quando usar:** Indicado quando o sistema monta o modelo programaticamente a partir de dados internos, sem precisar gerar um arquivo CSV intermediário. O envio não tenta de novo sozinho em falhas.

**Rota da API:** `POST /api/v1/templates/user/import`

```go
func (s *TemplatesService) ImportUserTemplate(ctx context.Context, params UserTemplateImportRequest) (Template, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório do modelo importado. |
| `params.Description` | `string` | Não | Resumo opcional explicando como usar o modelo. |
| `params.Color` | `FlexString` | Não | Cor do modelo, informada por nome ou identificador numérico. |
| `params.TemplateType` | `string` | Não | Tipo do modelo, assumindo "project" quando omitido. |
| `params.UploadedFileName` | `string` | Não | Nome de um arquivo de modelo previamente enviado ao Todoist. |
| `params.Content.Projects.Description` | `string` | Não | Texto explicativo sobre o objetivo ou uso do projeto. |
| `params.Content.Projects.Icon` | `string` | Não | Nome opcional do ícone exibido junto ao projeto. |
| `params.Content.Projects.ViewStyle` | `ProjectViewStyle` | Não | Modo padrão de exibição do projeto, podendo ser list, board, calendar ou table. |
| `params.Content.Sections.ID` | `string` | Sim | Identificador local usado pelas tarefas do modelo para apontar para esta seção. |
| `params.Content.Sections.Name` | `string` | Sim | Título exibido no cabeçalho da seção. |
| `params.Content.Sections.Description` | `string` | Não | Texto opcional que explica o propósito da seção. |
| `params.Content.Items.ID` | `string` | Sim | Identificador local usado para referenciar esta tarefa dentro do próprio modelo. |
| `params.Content.Items.Content` | `string` | Não | Título principal exibido na tarefa. |
| `params.Content.Items.Description` | `string` | Não | Texto descritivo complementar com instruções ou detalhes da tarefa. |
| `params.Content.Items.Priority` | `Priority` | Não | Nível de prioridade na escala invertida do Todoist, de 4 (mais alta) até 1 (normal). |
| `params.Content.Items.Labels` | `[]string` | Não | Nomes das etiquetas aplicadas à tarefa. |
| `params.Content.Items.ParentID` | `string` | Não | Identificador local de outra tarefa do modelo quando este item é uma subtarefa. |
| `params.Content.Items.SectionID` | `string` | Não | Identificador local da seção do modelo à qual a tarefa pertence. |
| `params.Content.Items.AssignedByUID` | `string` | Não | Identificador do usuário que atribuiu a tarefa no modelo. |
| `params.Content.Items.ResponsibleUID` | `string` | Não | Identificador do colaborador definido como responsável pela tarefa. |
| `params.Content.Items.Due.Date` | `string` | Não | Data ou data e hora estruturada para o vencimento da tarefa no modelo. |
| `params.Content.Items.Due.String` | `string` | Não | Expressão em linguagem natural que descreve quando a tarefa vence. |
| `params.Content.Items.Due.Lang` | `string` | Não | Código de idioma de duas letras aplicado ao texto de vencimento. |
| `params.Content.Items.Due.Time` | `string` | Não | Horário opcional associado a vencimentos informados em formato bruto. |
| `params.Content.Items.Due.Timezone` | `string` | Não | Nome do fuso horário no padrão IANA quando o vencimento é fixo. |
| `params.Content.Items.Due.DateType` | `string` | Não | Tipo de interpretação da data, como floating_date, floating_datetime ou fixed_datetime. |
| `params.Content.Items.Due.IsRecurring` | `bool` | Não | Indica se o vencimento da tarefa se repete automaticamente após a conclusão. |
| `params.Content.Items.Deadline.Date` | `string` | Não | Data estruturada do prazo final no formato AAAA-MM-DD. |
| `params.Content.Items.Deadline.String` | `string` | Não | Texto em linguagem natural que descreve o prazo em modelos com data bruta. |
| `params.Content.Items.Deadline.Lang` | `string` | Não | Código de idioma de duas letras usado para interpretar o prazo. |
| `params.Content.Items.Duration.Amount` | `int` | Sim | Valor numérico positivo que mede a duração estimada. |
| `params.Content.Items.Duration.Unit` | `DurationUnit` | Sim | Unidade de medida aplicada ao valor, podendo ser minute ou day. |
| `params.Content.Notes.ItemID` | `string` | Sim | Identificador local da tarefa do modelo à qual este comentário pertence. |
| `params.Content.Notes.Content` | `string` | Não | Texto do comentário salvo no modelo. |
| `params.Content.Notes.FileAttachment.FileName` | `string` | Sim | Nome do arquivo registrado no anexo do modelo. |
| `params.Content.Notes.FileAttachment.FileSize` | `*int64` | Não | Tamanho do arquivo anexado em bytes. |
| `params.Content.Notes.FileAttachment.FileType` | `string` | Não | Tipo MIME do conteúdo anexado. |
| `params.Content.Notes.FileAttachment.FileURL` | `string` | Não | Endereço de acesso ao arquivo do anexo. |
| `params.Content.Notes.FileAttachment.Image` | `string` | Não | URL da imagem de prévia associada ao anexo. |
| `params.Content.Notes.FileAttachment.UploadState` | `string` | Não | Estado textual do upload registrado para o arquivo. |
| `params.Content.Notes.PostedAt` | `string` | Não | Data e hora de criação registradas para o comentário. |
| `params.Content.Notes.PostedUID` | `string` | Não | Identificador do usuário autor do comentário. |
| `params.Content.ProjectNotes.Content` | `string` | Não | Texto do comentário associado ao projeto no modelo. |
| `params.Content.ProjectNotes.FileAttachment.FileName` | `string` | Sim | Nome do arquivo registrado no anexo do modelo. |
| `params.Content.ProjectNotes.FileAttachment.FileSize` | `*int64` | Não | Tamanho do arquivo anexado em bytes. |
| `params.Content.ProjectNotes.FileAttachment.FileType` | `string` | Não | Tipo MIME do conteúdo anexado. |
| `params.Content.ProjectNotes.FileAttachment.FileURL` | `string` | Não | Endereço de acesso ao arquivo do anexo. |
| `params.Content.ProjectNotes.FileAttachment.Image` | `string` | Não | URL da imagem de prévia associada ao anexo. |
| `params.Content.ProjectNotes.FileAttachment.UploadState` | `string` | Não | Estado textual do upload registrado para o arquivo. |
| `params.Content.ProjectNotes.PostedAt` | `string` | Não | Data e hora de registro do comentário. |
| `params.Content.ProjectNotes.PostedUID` | `string` | Não | Identificador do usuário que escreveu o comentário. |
| `params.Content.ProjectViewOptionsDefaults.CalendarSettings.Color` | `string` | Não | Modo de coloração do calendário no modelo, aceitando PRIORITY, LABEL ou PROJECT. |
| `params.Content.ProjectViewOptionsDefaults.CalendarSettings.Layout` | `string` | Não | Escala de exibição do calendário no modelo, definida como WEEK ou MONTH. |
| `params.Content.ProjectViewOptionsDefaults.CalendarSettings.VisibleDayCount` | `*int` | Não | Número de dias visíveis por vez na grade do calendário (1, 3 ou 7). |

**Retorno:** `(Template, *Response, error)`. O modelo pessoal salvo na conta, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do modelo no Todoist. |
| `Name` | `string` | Título exibido para o modelo. |
| `ShortDescription` | `string` | Resumo curto apresentado em listagens e cartões. |
| `LongDescription` | `string` | Descrição completa do funcionamento e estrutura do modelo. |
| `Instructions` | `string` | Orientações opcionais de uso fornecidas pelo criador. |
| `TemplateType` | `string` | Tipo estrutural do modelo, podendo ser project ou setup. |
| `TemplateSource` | `string` | Origem do modelo, podendo ser todoist ou user. |
| `TemplateColor` | `string` | Identificador de cor associado ao modelo, se definido. |
| `BackgroundColor` | `string` | Cor de fundo usada na exibição do modelo no tema claro. |
| `BackgroundColorDark` | `string` | Cor de fundo usada na exibição do modelo no tema escuro. |
| `CoverImage` | `string` | URL da imagem de capa exibida na página do modelo. |
| `PreviewImage` | `string` | URL da imagem de pré-visualização da estrutura do modelo. |
| `ThumbnailImage` | `string` | URL da miniatura exibida no tema claro. |
| `ThumbnailImageDark` | `string` | URL da miniatura exibida no tema escuro. |
| `VideoURL` | `string` | Endereço opcional de um vídeo que apresenta o modelo. |
| `VideoPreviewImageURL` | `string` | URL da imagem de prévia do vídeo explicativo. |
| `VideoThumbnailImage` | `string` | URL da miniatura do vídeo do modelo. |
| `ImportURL` | `string` | Link direto para importar o modelo, quando disponível. |
| `CategoryIDs` | `[]string` | Códigos das categorias às quais o modelo pertence. |
| `MoreResources` | `[]ContentfulLink` | Links complementares relacionados ao tema do modelo. |
| `Creator` | `TemplatePerson` | Dados da pessoa autora do modelo. |
| `LastEditedBy` | `*TemplatePerson` | Dados da última pessoa que editou o modelo, quando houver. |
| `LastEditedAt` | `string` | Data e hora da última edição no padrão RFC 3339. |
| `SEO` | `*ContentfulSEO` | Metadados opcionais de indexação e compartilhamento do modelo. |
| `ViewType` | `ProjectViewStyle` | Estilo de visualização padrão do projeto, como list, board, calendar ou table. |
| `WorkspaceID` | `string` | Código do workspace proprietário do modelo, quando aplicável. |
| `CanEdit` | `bool` | Informa se o usuário autenticado tem permissão para editar o modelo. |
| `SharedWithWorkspaceMembers` | `bool` | Mostra se os membros do workspace podem visualizar e usar o modelo. |
| `FilterCount` | `*int` | Quantidade de filtros incluídos em um modelo do tipo setup. |
| `LabelCount` | `*int` | Quantidade de etiquetas incluídas em um modelo do tipo setup. |
| `ProjectCount` | `*int` | Quantidade de projetos incluídos em um modelo do tipo setup. |
| `Status` | `string` | Texto de confirmação, como ok, retornado ao atualizar um modelo do usuário. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
tpl, resp, err := client.Templates.ImportUserTemplate(ctx, todoist.UserTemplateImportRequest{
	Name:         "Rotina de Fechamento Mensal",
	Description:  "Tarefas recorrentes de conciliação e emissão de notas.",
	Color:        todoist.FlexString("teal"),
	TemplateType: "project",
	Content: &todoist.TemplateContent{
		Sections: []todoist.ContentSection{
			{ID: "sec-1", Name: "Conferência"},
		},
		Items: []todoist.ContentItem{
			{ID: "item-1", Content: "Conciliar extrato bancário", SectionID: "sec-1", Priority: todoist.Priority2},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(tpl.ID, tpl.Name, resp.StatusCode)
```

### Templates.ImportUserTemplateFile

Importa um arquivo CSV para cadastrar um novo modelo pessoal na conta.

**Quando usar:** Útil ao migrar modelos já mantidos em planilhas CSV para a biblioteca de modelos do usuário, enviando arquivo e metadados em uma única chamada multipart sem retentativa automática.

**Rota da API:** `POST /api/v1/templates/user/import`

```go
func (s *TemplatesService) ImportUserTemplateFile(ctx context.Context, params UserTemplateImportFileParams) (Template, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório atribuído ao modelo importado. |
| `params.Description` | `string` | Sim | Descrição obrigatória do modelo a ser criado. |
| `params.Color` | `FlexString` | Sim | Cor obrigatória do modelo importado, por nome ou identificador numérico. |
| `params.TemplateType` | `string` | Não | Tipo do modelo, assumindo "project" se estiver vazio. |
| `params.UploadedFileName` | `string` | Não | Referência opcional a um nome de arquivo já enviado anteriormente. |
| `params.File.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `params.File.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `params.File.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |

**Retorno:** `(Template, *Response, error)`. O modelo pessoal criado a partir do arquivo CSV, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do modelo no Todoist. |
| `Name` | `string` | Título exibido para o modelo. |
| `ShortDescription` | `string` | Resumo curto apresentado em listagens e cartões. |
| `LongDescription` | `string` | Descrição completa do funcionamento e estrutura do modelo. |
| `Instructions` | `string` | Orientações opcionais de uso fornecidas pelo criador. |
| `TemplateType` | `string` | Tipo estrutural do modelo, podendo ser project ou setup. |
| `TemplateSource` | `string` | Origem do modelo, podendo ser todoist ou user. |
| `TemplateColor` | `string` | Identificador de cor associado ao modelo, se definido. |
| `BackgroundColor` | `string` | Cor de fundo usada na exibição do modelo no tema claro. |
| `BackgroundColorDark` | `string` | Cor de fundo usada na exibição do modelo no tema escuro. |
| `CoverImage` | `string` | URL da imagem de capa exibida na página do modelo. |
| `PreviewImage` | `string` | URL da imagem de pré-visualização da estrutura do modelo. |
| `ThumbnailImage` | `string` | URL da miniatura exibida no tema claro. |
| `ThumbnailImageDark` | `string` | URL da miniatura exibida no tema escuro. |
| `VideoURL` | `string` | Endereço opcional de um vídeo que apresenta o modelo. |
| `VideoPreviewImageURL` | `string` | URL da imagem de prévia do vídeo explicativo. |
| `VideoThumbnailImage` | `string` | URL da miniatura do vídeo do modelo. |
| `ImportURL` | `string` | Link direto para importar o modelo, quando disponível. |
| `CategoryIDs` | `[]string` | Códigos das categorias às quais o modelo pertence. |
| `MoreResources` | `[]ContentfulLink` | Links complementares relacionados ao tema do modelo. |
| `Creator` | `TemplatePerson` | Dados da pessoa autora do modelo. |
| `LastEditedBy` | `*TemplatePerson` | Dados da última pessoa que editou o modelo, quando houver. |
| `LastEditedAt` | `string` | Data e hora da última edição no padrão RFC 3339. |
| `SEO` | `*ContentfulSEO` | Metadados opcionais de indexação e compartilhamento do modelo. |
| `ViewType` | `ProjectViewStyle` | Estilo de visualização padrão do projeto, como list, board, calendar ou table. |
| `WorkspaceID` | `string` | Código do workspace proprietário do modelo, quando aplicável. |
| `CanEdit` | `bool` | Informa se o usuário autenticado tem permissão para editar o modelo. |
| `SharedWithWorkspaceMembers` | `bool` | Mostra se os membros do workspace podem visualizar e usar o modelo. |
| `FilterCount` | `*int` | Quantidade de filtros incluídos em um modelo do tipo setup. |
| `LabelCount` | `*int` | Quantidade de etiquetas incluídas em um modelo do tipo setup. |
| `ProjectCount` | `*int` | Quantidade de projetos incluídos em um modelo do tipo setup. |
| `Status` | `string` | Texto de confirmação, como ok, retornado ao atualizar um modelo do usuário. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
csvContent := "TYPE,CONTENT,DESCRIPTION,PRIORITY,INDENT,AUTHOR,RESPONSIBLE,DATE,DATE_LANG,TIMEZONE\ntask,Revisar entregas da semana,,2,1,,,sexta,pt,\n"
tpl, resp, err := client.Templates.ImportUserTemplateFile(ctx, todoist.UserTemplateImportFileParams{
	Name:         "Revisão Semanal da Equipe",
	Description:  "Modelo importado de planilha CSV para reuniões de sexta.",
	Color:        todoist.FlexString("berry_red"),
	TemplateType: "project",
	File: todoist.FileUpload{
		FileName:    "revisao-semanal.csv",
		ContentType: "text/csv",
		Reader:      strings.NewReader(csvContent),
	},
})
if err != nil {
	return err
}
fmt.Println(tpl.ID, tpl.Name, resp.StatusCode)
```

### Templates.List

Lista uma página de modelos disponíveis conforme filtros de tipo, origem, categoria ou busca.

**Quando usar:** Use para navegar pela galeria oficial, pelos modelos pessoais ou pelos modelos do espaço de trabalho com suporte a busca textual e paginação por cursor.

**Rota da API:** `GET /api/v1/templates`

```go
func (s *TemplatesService) List(ctx context.Context, opts TemplateListOptions) (Page[Template], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.TemplateType` | `string` | Não | Filtra pelo tipo de modelo: setup, project ou all. |
| `opts.TemplateSource` | `string` | Não | Filtra pela origem do modelo: todoist, user, workspace ou all. |
| `opts.Locale` | `string` | Não | Idioma desejado para os textos dos modelos. |
| `opts.Query` | `string` | Não | Texto de busca para encontrar modelos por nome ou conteúdo. |
| `opts.CategoryID` | `string` | Não | Filtra os modelos vinculados a uma categoria específica. |
| `opts.IDs` | `[]string` | Não | Lista de códigos de modelos específicos a consultar. |

**Retorno:** `(Page[Template], *Response, error)`. A página de modelos encontrados com o cursor para continuar a listagem, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page, resp, err := client.Templates.List(ctx, todoist.TemplateListOptions{
	ListOptions:    todoist.ListOptions{Limit: 20},
	TemplateType:   "project",
	TemplateSource: "user",
	Locale:         "pt_BR",
})
if err != nil {
	return err
}
fmt.Println(len(page.Results), page.NextCursor, resp.StatusCode)
```

### Templates.PreviewByID

Gera uma prévia da estrutura de um modelo sem criar nada na conta.

**Quando usar:** Ideal para mostrar ao usuário quais projetos, seções, tarefas e lembretes serão criados antes de confirmar o uso de um modelo pelo identificador.

**Rota da API:** `GET /api/v1/templates/{template_id}/preview`

```go
func (s *TemplatesService) PreviewByID(ctx context.Context, templateID string, opts TemplatePreviewOptions) (TemplatePreviewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `string` | Sim | Identificador do modelo que será inspecionado na prévia. |
| `opts.Locale` | `string` | Não | Idioma usado na pré-visualização do conteúdo. |
| `opts.ForWorkspace` | `*bool` | Não | Simula a aplicação do modelo no contexto de um workspace quando verdadeiro. |
| `opts.ResolveDates` | `*bool` | Não | Converte datas relativas em datas concretas durante a prévia quando verdadeiro. |

**Retorno:** `(TemplatePreviewResponse, *Response, error)`. A prévia completa dos projetos, seções, tarefas e demais itens do modelo, os metadados da resposta HTTP e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TemplateType` | `string` | Indica se a prévia corresponde a um modelo project ou setup. |
| `WorkspaceID` | `string` | Código do workspace de destino, quando aplicável. |
| `UploadedFileName` | `string` | Referência do arquivo armazenado devolvida na prévia de modelos do usuário. |
| `Projects` | `[]Project` | Projetos que serão criados com a aplicação do modelo. |
| `Folders` | `[]Folder` | Pastas de workspace previstas em modelos do tipo setup. |
| `Sections` | `[]Section` | Seções que serão criadas nos projetos do modelo. |
| `Items` | `[]Task` | Tarefas que serão geradas a partir do modelo. |
| `Notes` | `[]Comment` | Comentários de tarefas incluídos na prévia. |
| `ProjectNotes` | `[]Comment` | Comentários de projeto incluídos na prévia. |
| `Reminders` | `[]Reminder` | Lembretes previstos na estrutura do modelo. |
| `Labels` | `[]Label` | Etiquetas previstas para criação em modelos do tipo setup. |
| `Filters` | `[]Filter` | Filtros previstos para criação em modelos do tipo setup. |
| `ViewOptions` | `[]UserViewOptions` | Opções de visualização previstas em modelos do tipo setup. |
| `ProjectViewOptionsDefaults` | `[]TemplateProjectViewOptionsDefaultsSnapshot` | Configurações padrão de calendário previstas para modelos de projeto. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resolveDates := true
preview, resp, err := client.Templates.PreviewByID(ctx, "tpl_9f8e7d6c5b4a", todoist.TemplatePreviewOptions{
	Locale:       "pt_BR",
	ResolveDates: &resolveDates,
})
if err != nil {
	return err
}
fmt.Println(len(preview.Sections), len(preview.Items), resp.StatusCode)
```

### Templates.PreviewProject

Simula como um projeto existente ficaria ao ser exportado como modelo.

**Quando usar:** Serve para revisar seções, tarefas, comentários e datas calculadas de um projeto antes de salvá-lo como modelo ou compartilhar o arquivo exportado.

**Rota da API:** `GET /api/v1/templates/preview`

```go
func (s *TemplatesService) PreviewProject(ctx context.Context, projectID string, resolveDates *bool) (TemplatePreviewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador do projeto que será convertido em prévia de modelo. |
| `resolveDates` | `*bool` | Não | Indica se datas relativas devem ser convertidas em datas concretas na prévia; pode ficar nulo para usar o padrão da API. |

**Retorno:** `(TemplatePreviewResponse, *Response, error)`. A prévia estruturada do projeto como modelo, os metadados da resposta HTTP e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TemplateType` | `string` | Indica se a prévia corresponde a um modelo project ou setup. |
| `WorkspaceID` | `string` | Código do workspace de destino, quando aplicável. |
| `UploadedFileName` | `string` | Referência do arquivo armazenado devolvida na prévia de modelos do usuário. |
| `Projects` | `[]Project` | Projetos que serão criados com a aplicação do modelo. |
| `Folders` | `[]Folder` | Pastas de workspace previstas em modelos do tipo setup. |
| `Sections` | `[]Section` | Seções que serão criadas nos projetos do modelo. |
| `Items` | `[]Task` | Tarefas que serão geradas a partir do modelo. |
| `Notes` | `[]Comment` | Comentários de tarefas incluídos na prévia. |
| `ProjectNotes` | `[]Comment` | Comentários de projeto incluídos na prévia. |
| `Reminders` | `[]Reminder` | Lembretes previstos na estrutura do modelo. |
| `Labels` | `[]Label` | Etiquetas previstas para criação em modelos do tipo setup. |
| `Filters` | `[]Filter` | Filtros previstos para criação em modelos do tipo setup. |
| `ViewOptions` | `[]UserViewOptions` | Opções de visualização previstas em modelos do tipo setup. |
| `ProjectViewOptionsDefaults` | `[]TemplateProjectViewOptionsDefaultsSnapshot` | Configurações padrão de calendário previstas para modelos de projeto. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resolveDates := true
preview, resp, err := client.Templates.PreviewProject(ctx, "2203306141", &resolveDates)
if err != nil {
	return err
}
fmt.Println(len(preview.Projects), len(preview.Items), resp.StatusCode)
```

### Templates.PreviewUserTemplateFile

Envia um arquivo CSV de modelo próprio para gerar a prévia dos projetos, seções, tarefas e demais itens antes de criar qualquer registro na conta.

**Quando usar:** Ideal para telas de importação em que a pessoa precisa conferir o que será criado a partir de uma planilha antes de confirmar a operação.

**Rota da API:** `POST /api/v1/templates/user/preview`

```go
func (s *TemplatesService) PreviewUserTemplateFile(ctx context.Context, file FileUpload, resolveDates *bool) (TemplatePreviewResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `file.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `file.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `file.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |
| `resolveDates` | `*bool` | Não | Indica se datas relativas presentes no CSV devem ser convertidas em datas concretas durante a prévia. |

**Retorno:** `(TemplatePreviewResponse, *Response, error)`. Devolve a estrutura prevista do modelo, os metadados da resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TemplateType` | `string` | Indica se a prévia corresponde a um modelo project ou setup. |
| `WorkspaceID` | `string` | Código do workspace de destino, quando aplicável. |
| `UploadedFileName` | `string` | Referência do arquivo armazenado devolvida na prévia de modelos do usuário. |
| `Projects` | `[]Project` | Projetos que serão criados com a aplicação do modelo. |
| `Folders` | `[]Folder` | Pastas de workspace previstas em modelos do tipo setup. |
| `Sections` | `[]Section` | Seções que serão criadas nos projetos do modelo. |
| `Items` | `[]Task` | Tarefas que serão geradas a partir do modelo. |
| `Notes` | `[]Comment` | Comentários de tarefas incluídos na prévia. |
| `ProjectNotes` | `[]Comment` | Comentários de projeto incluídos na prévia. |
| `Reminders` | `[]Reminder` | Lembretes previstos na estrutura do modelo. |
| `Labels` | `[]Label` | Etiquetas previstas para criação em modelos do tipo setup. |
| `Filters` | `[]Filter` | Filtros previstos para criação em modelos do tipo setup. |
| `ViewOptions` | `[]UserViewOptions` | Opções de visualização previstas em modelos do tipo setup. |
| `ProjectViewOptionsDefaults` | `[]TemplateProjectViewOptionsDefaultsSnapshot` | Configurações padrão de calendário previstas para modelos de projeto. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
csvData := strings.NewReader("TYPE,CONTENT\ntask,Revisar pauta da semana\n")
resolve := true
preview, _, err := client.Templates.PreviewUserTemplateFile(ctx, todoist.FileUpload{
	FileName:    "rotina-semanal.csv",
	ContentType: "text/csv",
	Reader:      csvData,
}, &resolve)
if err != nil {
	return err
}
fmt.Println(preview.TemplateType, len(preview.Items))
```

### Templates.UpdateUserTemplate

Altera os dados de um modelo criado pela própria pessoa usuária, como nome, descrição, cor, compartilhamento no espaço de trabalho ou conteúdo estruturado.

**Quando usar:** Serve para manter modelos internos atualizados quando o fluxo de trabalho da equipe muda, sem precisar criar um novo do zero.

**Rota da API:** `PUT /api/v1/templates/user/{template_id}`

```go
func (s *TemplatesService) UpdateUserTemplate(ctx context.Context, templateID string, params UserTemplateUpdate) (Template, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `string` | Sim | Identificador do modelo pertencente à conta que será alterado. |
| `params.Name` | `Optional[string]` | Não | Novo nome de exibição do modelo. |
| `params.Description` | `Optional[string]` | Não | Nova descrição do modelo. |
| `params.Color` | `Optional[FlexString]` | Não | Nova cor aplicada ao modelo. |
| `params.ProjectID` | `Optional[string]` | Não | Novo projeto de origem vinculado ao modelo. |
| `params.WorkspaceID` | `Optional[string]` | Não | Novo workspace associado ao modelo. |
| `params.SharedWithWorkspaceMembers` | `Optional[bool]` | Não | Altera se o modelo fica disponível para os membros do workspace. |
| `params.Content` | `Optional[TemplateContent]` | Não | Nova estrutura de conteúdo salva no modelo. |

**Retorno:** `(Template, *Response, error)`. Devolve o modelo atualizado, os metadados da resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do modelo no Todoist. |
| `Name` | `string` | Título exibido para o modelo. |
| `ShortDescription` | `string` | Resumo curto apresentado em listagens e cartões. |
| `LongDescription` | `string` | Descrição completa do funcionamento e estrutura do modelo. |
| `Instructions` | `string` | Orientações opcionais de uso fornecidas pelo criador. |
| `TemplateType` | `string` | Tipo estrutural do modelo, podendo ser project ou setup. |
| `TemplateSource` | `string` | Origem do modelo, podendo ser todoist ou user. |
| `TemplateColor` | `string` | Identificador de cor associado ao modelo, se definido. |
| `BackgroundColor` | `string` | Cor de fundo usada na exibição do modelo no tema claro. |
| `BackgroundColorDark` | `string` | Cor de fundo usada na exibição do modelo no tema escuro. |
| `CoverImage` | `string` | URL da imagem de capa exibida na página do modelo. |
| `PreviewImage` | `string` | URL da imagem de pré-visualização da estrutura do modelo. |
| `ThumbnailImage` | `string` | URL da miniatura exibida no tema claro. |
| `ThumbnailImageDark` | `string` | URL da miniatura exibida no tema escuro. |
| `VideoURL` | `string` | Endereço opcional de um vídeo que apresenta o modelo. |
| `VideoPreviewImageURL` | `string` | URL da imagem de prévia do vídeo explicativo. |
| `VideoThumbnailImage` | `string` | URL da miniatura do vídeo do modelo. |
| `ImportURL` | `string` | Link direto para importar o modelo, quando disponível. |
| `CategoryIDs` | `[]string` | Códigos das categorias às quais o modelo pertence. |
| `MoreResources` | `[]ContentfulLink` | Links complementares relacionados ao tema do modelo. |
| `Creator` | `TemplatePerson` | Dados da pessoa autora do modelo. |
| `LastEditedBy` | `*TemplatePerson` | Dados da última pessoa que editou o modelo, quando houver. |
| `LastEditedAt` | `string` | Data e hora da última edição no padrão RFC 3339. |
| `SEO` | `*ContentfulSEO` | Metadados opcionais de indexação e compartilhamento do modelo. |
| `ViewType` | `ProjectViewStyle` | Estilo de visualização padrão do projeto, como list, board, calendar ou table. |
| `WorkspaceID` | `string` | Código do workspace proprietário do modelo, quando aplicável. |
| `CanEdit` | `bool` | Informa se o usuário autenticado tem permissão para editar o modelo. |
| `SharedWithWorkspaceMembers` | `bool` | Mostra se os membros do workspace podem visualizar e usar o modelo. |
| `FilterCount` | `*int` | Quantidade de filtros incluídos em um modelo do tipo setup. |
| `LabelCount` | `*int` | Quantidade de etiquetas incluídas em um modelo do tipo setup. |
| `ProjectCount` | `*int` | Quantidade de projetos incluídos em um modelo do tipo setup. |
| `Status` | `string` | Texto de confirmação, como ok, retornado ao atualizar um modelo do usuário. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
updated, _, err := client.Templates.UpdateUserTemplate(ctx, "tmpl_48291", todoist.UserTemplateUpdate{
	Name:        todoist.Some("Onboarding de clientes"),
	Description: todoist.Some("Checklist revisado para novos projetos"),
})
if err != nil {
	return err
}
fmt.Println(updated.ID, updated.Name)
```

### Templates.Use

Instancia projetos, seções, tarefas, etiquetas e filtros na conta a partir de um modelo já cadastrado.

**Quando usar:** Útil ao automatizar a abertura de projetos recorrentes, como campanhas ou implantações de clientes, com toda a estrutura pronta de uma vez.

**Rota da API:** `POST /api/v1/templates/{template_id}/use`

```go
func (s *TemplatesService) Use(ctx context.Context, templateID string, params TemplateUseRequest) (TemplateUseResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `string` | Sim | Identificador do modelo público ou pessoal que servirá de base. |
| `params.Locale` | `string` | Não | Código de idioma opcional para aplicar textos localizados do modelo. |
| `params.WorkspaceID` | `string` | Não | Workspace de equipe onde o novo projeto será criado. |
| `params.FolderID` | `string` | Não | Pasta do workspace onde o projeto gerado deve ser colocado. |

**Retorno:** `(TemplateUseResponse, *Response, error)`. Devolve o resumo dos recursos criados a partir do modelo, os metadados da resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Situação final da operação, normalmente "ok". |
| `TemplateType` | `string` | Categoria do modelo aplicado, podendo ser "project" ou "setup". |
| `ProjectIDs` | `[]TemplateProjectRef` | Referências resumidas aos projetos gerados. |
| `LabelIDs` | `[]string` | Identificadores das etiquetas criadas. |
| `FilterIDs` | `[]string` | Identificadores dos filtros criados a partir do modelo. |
| `Projects` | `[]Project` | Projetos completos criados pelo modelo. |
| `Sections` | `[]Section` | Seções organizacionais criadas dentro dos projetos. |
| `Items` | `[]Task` | Tarefas geradas com base na estrutura do modelo. |
| `Notes` | `[]Comment` | Comentários vinculados às tarefas criadas. |
| `ProjectNotes` | `[]Comment` | Comentários adicionados diretamente aos projetos criados. |
| `Reminders` | `[]Reminder` | Lembretes configurados para as tarefas geradas. |
| `Labels` | `[]Label` | Etiquetas completas registradas a partir do modelo. |
| `Filters` | `[]Filter` | Filtros completos criados durante a aplicação do modelo. |
| `ViewOptions` | `[]UserViewOptions` | Preferências de visualização criadas junto com modelos de configuração. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
created, _, err := client.Templates.Use(ctx, "tmpl_48291", todoist.TemplateUseRequest{
	Locale:      "pt_BR",
	WorkspaceID: "ws_1049",
	FolderID:    "fld_208",
})
if err != nil {
	return err
}
fmt.Println(created.Status, len(created.Projects))
```

