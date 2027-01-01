# Projects (Todoist SDK para Go)

Cria, lista, consulta, arquiva, move, compartilha e remove projetos e colaboradores.

### Projects.All

Itera por todos os projetos ativos que atendem aos filtros informados, percorrendo todas as páginas automaticamente.

**Quando usar:** Para carregar o catálogo completo de projetos da conta ou de um espaço de trabalho sem escrever laços de paginação.

**Rota da API:** O iterador faz múltiplas requisições paginadas à listagem de projetos até consumir todos os cursores devolvidos pela API.

```go
func (s *ProjectsService) All(ctx context.Context, opts ProjectListOptions) iter.Seq2[Project, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.FolderID` | `*int64` | Não | Limita a busca aos projetos de workspace guardados em uma pasta específica. |
| `opts.WorkspaceID` | `*int64` | Não | Restringe a resposta aos projetos pertencentes a um workspace. |

**Retorno:** `iter.Seq2[Project, error]`. Devolve um iterador que produz cada projeto ativo em sequência junto com eventual erro ocorrido durante a leitura.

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
for project, err := range client.Projects.All(ctx, todoist.ProjectListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
}) {
	if err != nil {
		return err
	}
	fmt.Println(project.ID, project.Name)
}
```

### Projects.Archive

Arquiva um projeto existente, retirando-o da lista ativa sem apagar suas tarefas nem o histórico.

**Quando usar:** Ao encerrar uma iniciativa ou entrega concluída que precisa sair do painel principal, mas continuar disponível para consulta futura.

**Rota da API:** `POST /api/v1/projects/{project_id}/archive`

```go
func (s *ProjectsService) Archive(ctx context.Context, projectID string) (Project, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador único do projeto que será arquivado. |

**Retorno:** `(Project, *Response, error)`. Devolve o projeto já marcado como arquivado, a resposta HTTP e um erro caso o identificador seja inválido ou a operação falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do projeto. |
| `Name` | `string` | Nome visível do projeto. |
| `Description` | `string` | Texto descritivo exibido no cabeçalho do projeto. |
| `Color` | `string` | Identificador da cor aplicada ao projeto. |
| `Icon` | `string` | Nome opcional do ícone escolhido para o projeto. |
| `ViewStyle` | `string` | Estilo de visualização ativo: lista ("list"), quadro ("board"), calendário ("calendar") ou tabela ("table"). |
| `ParentID` | `string` | Código do projeto pai, preenchido quando se trata de um subprojeto pessoal. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual o projeto pertence, quando não for pessoal. |
| `FolderID` | `string` | Código da pasta onde o projeto está organizado dentro de um workspace. |
| `ChildOrder` | `int` | Ordem entre projetos irmãos retornada em respostas de sincronização e importação. |
| `DefaultOrder` | `int` | Posição padrão retornada por visualizações de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária que define a posição atual na lista. |
| `DefaultOrderKey` | `string` | Chave padrão de ordenação fracionária do projeto. |
| `PublicKey` | `string` | Chave pública associada ao compartilhamento do projeto. |
| `Role` | `string` | Papel da pessoa autenticada dentro do projeto, quando compartilhado. |
| `CollaboratorRoleDefault` | `string` | Papel concedido automaticamente a colaboradores do workspace. |
| `Status` | `ProjectStatus` | Estágio atual do ciclo de vida de um projeto de workspace. |
| `Access` | `*ProjectAccess` | Configuração de visibilidade e regras de compartilhamento do projeto. |
| `CanAssignTasks` | `bool` | Informa se é permitido atribuir responsáveis às tarefas deste projeto. |
| `CanComment` | `bool` | Informa se participantes podem adicionar comentários no projeto. |
| `InboxProject` | `bool` | Verdadeiro quando este registro corresponde à Caixa de Entrada da conta. |
| `IsArchived` | `bool` | Indica se o projeto foi arquivado. |
| `IsCollapsed` | `bool` | Mostra se os subprojetos aparecem recolhidos na barra lateral. |
| `IsDeleted` | `bool` | Informa se o projeto foi excluído. |
| `IsFavorite` | `bool` | Informa se o projeto está marcado como favorito. |
| `IsFrozen` | `bool` | Verdadeiro quando o projeto está congelado por limite do plano contratado. |
| `IsShared` | `bool` | Informa se o projeto é compartilhado com outras pessoas. |
| `IsInviteOnly` | `*bool` | Indica se a entrada em um projeto de workspace exige convite explícito. |
| `IsLinkSharingEnabled` | `bool` | Mostra se o compartilhamento por link está ativado. |
| `IsPendingDefaultCollaboratorInvites` | `bool` | Informa se ainda há convites pendentes para colaboradores padrão. |
| `IsProjectInsightsEnabled` | `bool` | Indica se o painel de insights está habilitado para o projeto. |
| `CreatorUID` | `string` | Código do usuário que criou o projeto. |
| `CreatedAt` | `string` | Data e hora de criação no formato RFC 3339. |
| `UpdatedAt` | `string` | Data e hora da última alteração em RFC 3339. |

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
project, _, err := client.Projects.Archive(ctx, "2203306141")
if err != nil {
	return err
}
fmt.Println(project.ID, project.IsArchived)
```

### Projects.Create

Cria um novo projeto pessoal ou de espaço de trabalho no Todoist com o nome e as configurações visuais informadas.

**Quando usar:** Sempre que um novo cliente, campanha ou frente de trabalho exigir um espaço dedicado para organizar tarefas e seções.

**Rota da API:** `POST /api/v1/projects`

```go
func (s *ProjectsService) Create(ctx context.Context, params ProjectCreate) (Project, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório do projeto. |
| `params.Description` | `string` | Não | Texto opcional para apresentar o objetivo do projeto. |
| `params.ParentID` | `string` | Não | Código do projeto pai para criar este item como subprojeto. |
| `params.WorkspaceID` | `*int64` | Não | Identificador do workspace onde o projeto será criado. |
| `params.Color` | `FlexString` | Não | Cor opcional do projeto, aceitando nome ou código numérico. |
| `params.Icon` | `string` | Não | Nome opcional de um ícone para acompanhar o título. |
| `params.IsFavorite` | `*bool` | Não | Quando verdadeiro, adiciona o projeto aos favoritos na criação. |
| `params.ViewStyle` | `ProjectViewStyle` | Não | Layout inicial do projeto ("list", "board", "calendar" ou "table"). |
| `params.OrderKey` | `string` | Não | Chave de ordenação fracionária para definir a posição desejada. |
| `params.DefaultOrderKey` | `string` | Não | Chave inicial de ordenação fracionária padrão. |

**Retorno:** `(Project, *Response, error)`. Devolve o projeto criado, os metadados HTTP da resposta e um erro se o nome estiver vazio ou a API rejeitar os dados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do projeto. |
| `Name` | `string` | Nome visível do projeto. |
| `Description` | `string` | Texto descritivo exibido no cabeçalho do projeto. |
| `Color` | `string` | Identificador da cor aplicada ao projeto. |
| `Icon` | `string` | Nome opcional do ícone escolhido para o projeto. |
| `ViewStyle` | `string` | Estilo de visualização ativo: lista ("list"), quadro ("board"), calendário ("calendar") ou tabela ("table"). |
| `ParentID` | `string` | Código do projeto pai, preenchido quando se trata de um subprojeto pessoal. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual o projeto pertence, quando não for pessoal. |
| `FolderID` | `string` | Código da pasta onde o projeto está organizado dentro de um workspace. |
| `ChildOrder` | `int` | Ordem entre projetos irmãos retornada em respostas de sincronização e importação. |
| `DefaultOrder` | `int` | Posição padrão retornada por visualizações de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária que define a posição atual na lista. |
| `DefaultOrderKey` | `string` | Chave padrão de ordenação fracionária do projeto. |
| `PublicKey` | `string` | Chave pública associada ao compartilhamento do projeto. |
| `Role` | `string` | Papel da pessoa autenticada dentro do projeto, quando compartilhado. |
| `CollaboratorRoleDefault` | `string` | Papel concedido automaticamente a colaboradores do workspace. |
| `Status` | `ProjectStatus` | Estágio atual do ciclo de vida de um projeto de workspace. |
| `Access` | `*ProjectAccess` | Configuração de visibilidade e regras de compartilhamento do projeto. |
| `CanAssignTasks` | `bool` | Informa se é permitido atribuir responsáveis às tarefas deste projeto. |
| `CanComment` | `bool` | Informa se participantes podem adicionar comentários no projeto. |
| `InboxProject` | `bool` | Verdadeiro quando este registro corresponde à Caixa de Entrada da conta. |
| `IsArchived` | `bool` | Indica se o projeto foi arquivado. |
| `IsCollapsed` | `bool` | Mostra se os subprojetos aparecem recolhidos na barra lateral. |
| `IsDeleted` | `bool` | Informa se o projeto foi excluído. |
| `IsFavorite` | `bool` | Informa se o projeto está marcado como favorito. |
| `IsFrozen` | `bool` | Verdadeiro quando o projeto está congelado por limite do plano contratado. |
| `IsShared` | `bool` | Informa se o projeto é compartilhado com outras pessoas. |
| `IsInviteOnly` | `*bool` | Indica se a entrada em um projeto de workspace exige convite explícito. |
| `IsLinkSharingEnabled` | `bool` | Mostra se o compartilhamento por link está ativado. |
| `IsPendingDefaultCollaboratorInvites` | `bool` | Informa se ainda há convites pendentes para colaboradores padrão. |
| `IsProjectInsightsEnabled` | `bool` | Indica se o painel de insights está habilitado para o projeto. |
| `CreatorUID` | `string` | Código do usuário que criou o projeto. |
| `CreatedAt` | `string` | Data e hora de criação no formato RFC 3339. |
| `UpdatedAt` | `string` | Data e hora da última alteração em RFC 3339. |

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
fav := true
project, _, err := client.Projects.Create(ctx, todoist.ProjectCreate{
	Name:        "Lançamento trimestral",
	Description: "Entregas de produto e marketing do trimestre",
	Color:       todoist.FlexString("blue"),
	ViewStyle:   todoist.ProjectViewStyleBoard,
	IsFavorite:  &fav,
})
if err != nil {
	return err
}
fmt.Println(project.ID, project.Name)
```

### Projects.CreateFromTemplate

Cria um novo projeto a partir de um modelo pronto do Todoist, aproveitando estrutura de seções e tarefas já definidas.

**Quando usar:** Para padronizar fluxos recorrentes, como integração de clientes ou checklists de lançamento, partindo de um modelo existente.

**Rota da API:** `POST /api/v1/projects/from_template`

```go
func (s *ProjectsService) CreateFromTemplate(ctx context.Context, params ProjectFromTemplateRequest) (ProjectImportCreateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.TemplateID` | `string` | Sim | Identificador obrigatório do modelo de origem. |
| `params.Name` | `string` | Não | Nome personalizado opcional para o projeto resultante. |
| `params.Locale` | `string` | Não | Código de idioma opcional para adaptar textos do modelo, como "en" ou "pt". |
| `params.WorkspaceID` | `string` | Não | Workspace opcional onde o projeto será criado. |
| `params.FolderID` | `string` | Não | Pasta opcional dentro do workspace onde o novo projeto será guardado. |

**Retorno:** `(ProjectImportCreateResult, *Response, error)`. Devolve o resultado com o identificador do novo projeto e o status da criação, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectID` | `string` | Identificador do projeto recém-criado. |
| `Status` | `string` | Situação da importação, normalmente "ok". |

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
res, _, err := client.Projects.CreateFromTemplate(ctx, todoist.ProjectFromTemplateRequest{
	TemplateID: "tpl-onboarding-01",
	Name:       "Integração Cliente Alfa",
	Locale:     "pt",
})
if err != nil {
	return err
}
fmt.Println(res.ProjectID, res.Status)
```

### Projects.Delete

Exclui permanentemente um projeto inteiro junto com todas as suas seções e tarefas vinculadas.

**Quando usar:** Apenas quando um projeto de teste ou obsoleto deve ser removido de forma definitiva da conta, sabendo que seus itens serão perdidos.

**Rota da API:** `DELETE /api/v1/projects/{project_id}`

```go
func (s *ProjectsService) Delete(ctx context.Context, projectID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador único do projeto que será removido definitivamente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP confirmando a exclusão e um erro se o identificador não existir ou a remoção for recusada.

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
resp, err := client.Projects.Delete(ctx, "2203306141")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Projects.Get

Busca os dados completos de um projeto específico pelo seu identificador.

**Quando usar:** Para verificar nome, estilo de visualização, status de arquivamento ou permissões de um projeto antes de atualizá-lo.

**Rota da API:** `GET /api/v1/projects/{project_id}`

```go
func (s *ProjectsService) Get(ctx context.Context, projectID string) (Project, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador único do projeto a ser consultado. |

**Retorno:** `(Project, *Response, error)`. Devolve o projeto localizado, a resposta HTTP e um erro caso o identificador seja inválido ou o projeto não esteja acessível.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do projeto. |
| `Name` | `string` | Nome visível do projeto. |
| `Description` | `string` | Texto descritivo exibido no cabeçalho do projeto. |
| `Color` | `string` | Identificador da cor aplicada ao projeto. |
| `Icon` | `string` | Nome opcional do ícone escolhido para o projeto. |
| `ViewStyle` | `string` | Estilo de visualização ativo: lista ("list"), quadro ("board"), calendário ("calendar") ou tabela ("table"). |
| `ParentID` | `string` | Código do projeto pai, preenchido quando se trata de um subprojeto pessoal. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual o projeto pertence, quando não for pessoal. |
| `FolderID` | `string` | Código da pasta onde o projeto está organizado dentro de um workspace. |
| `ChildOrder` | `int` | Ordem entre projetos irmãos retornada em respostas de sincronização e importação. |
| `DefaultOrder` | `int` | Posição padrão retornada por visualizações de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária que define a posição atual na lista. |
| `DefaultOrderKey` | `string` | Chave padrão de ordenação fracionária do projeto. |
| `PublicKey` | `string` | Chave pública associada ao compartilhamento do projeto. |
| `Role` | `string` | Papel da pessoa autenticada dentro do projeto, quando compartilhado. |
| `CollaboratorRoleDefault` | `string` | Papel concedido automaticamente a colaboradores do workspace. |
| `Status` | `ProjectStatus` | Estágio atual do ciclo de vida de um projeto de workspace. |
| `Access` | `*ProjectAccess` | Configuração de visibilidade e regras de compartilhamento do projeto. |
| `CanAssignTasks` | `bool` | Informa se é permitido atribuir responsáveis às tarefas deste projeto. |
| `CanComment` | `bool` | Informa se participantes podem adicionar comentários no projeto. |
| `InboxProject` | `bool` | Verdadeiro quando este registro corresponde à Caixa de Entrada da conta. |
| `IsArchived` | `bool` | Indica se o projeto foi arquivado. |
| `IsCollapsed` | `bool` | Mostra se os subprojetos aparecem recolhidos na barra lateral. |
| `IsDeleted` | `bool` | Informa se o projeto foi excluído. |
| `IsFavorite` | `bool` | Informa se o projeto está marcado como favorito. |
| `IsFrozen` | `bool` | Verdadeiro quando o projeto está congelado por limite do plano contratado. |
| `IsShared` | `bool` | Informa se o projeto é compartilhado com outras pessoas. |
| `IsInviteOnly` | `*bool` | Indica se a entrada em um projeto de workspace exige convite explícito. |
| `IsLinkSharingEnabled` | `bool` | Mostra se o compartilhamento por link está ativado. |
| `IsPendingDefaultCollaboratorInvites` | `bool` | Informa se ainda há convites pendentes para colaboradores padrão. |
| `IsProjectInsightsEnabled` | `bool` | Indica se o painel de insights está habilitado para o projeto. |
| `CreatorUID` | `string` | Código do usuário que criou o projeto. |
| `CreatedAt` | `string` | Data e hora de criação no formato RFC 3339. |
| `UpdatedAt` | `string` | Data e hora da última alteração em RFC 3339. |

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
project, _, err := client.Projects.Get(ctx, "2203306141")
if err != nil {
	return err
}
fmt.Println(project.ID, project.Name, project.ViewStyle)
```

### Projects.ImportCSV

Cria um novo projeto importando tarefas, seções e estrutura diretamente de um arquivo CSV enviado em fluxo.

**Quando usar:** Na migração de planilhas ou modelos salvos em CSV que precisam virar um novo projeto organizado no Todoist.

**Rota da API:** `POST /api/v1/projects/import`

```go
func (s *ProjectsService) ImportCSV(ctx context.Context, params ProjectImportCSVParams) (ProjectImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.Name` | `string` | Sim | Nome obrigatório do novo projeto criado com os dados do CSV. |
| `params.WorkspaceID` | `string` | Não | Workspace opcional onde o projeto importado será criado. |
| `params.File.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `params.File.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `params.File.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |

**Retorno:** `(ProjectImportResult, *Response, error)`. Devolve o resumo da importação com o projeto criado, seções, tarefas e eventuais campos descartados, além da resposta HTTP e de um erro.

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
csvData := strings.NewReader("TYPE,CONTENT,PRIORITY\ntask,Configurar ambiente inicial,1\n")
res, _, err := client.Projects.ImportCSV(ctx, todoist.ProjectImportCSVParams{
	Name: "Migração de tarefas",
	File: todoist.FileUpload{
		FileName:    "tarefas.csv",
		ContentType: "text/csv",
		Reader:      csvData,
	},
})
if err != nil {
	return err
}
fmt.Println(res.ProjectID, len(res.Tasks), res.Status)
```

### Projects.ImportCSVIntoProject

Importa um arquivo CSV para dentro de um projeto já existente, acrescentando seções, tarefas, comentários e lembretes.

**Quando usar:** Ideal para migrar listas de tarefas de planilhas ou de outras ferramentas para um projeto que já está em uso sem precisar recriá-lo.

**Rota da API:** `POST /api/v1/projects/{project_id}/import`

```go
func (s *ProjectsService) ImportCSVIntoProject(ctx context.Context, projectID string, file FileUpload) (ProjectImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador do projeto que receberá o conteúdo do arquivo CSV. |
| `file.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `file.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `file.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |

**Retorno:** `(ProjectImportResult, *Response, error)`. Resultado da importação com status, itens criados e eventuais campos descartados pelo plano, junto dos metadados HTTP e de um possível erro.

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

- `ErrNotFound`: O projeto informado não foi localizado ou não está acessível para a conta autenticada.
- `ErrBadRequest`: O arquivo CSV enviado tem formato inválido ou faltam colunas obrigatórias.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
conteudo := "TYPE,CONTENT,PRIORITY\ntask,Conferir cronograma de entrega,4\n"
arquivo := todoist.FileUpload{
	FileName:    "tarefas-trimestre.csv",
	ContentType: "text/csv",
	Reader:      strings.NewReader(conteudo),
}
res, _, err := client.Projects.ImportCSVIntoProject(ctx, "6c9r4m2k8p1x", arquivo)
if err != nil {
	return err
}
fmt.Printf("Importação %s: %d tarefas adicionadas\n", res.Status, len(res.Tasks))
```

### Projects.ImportTemplate

Aplica um modelo pronto de projeto a um projeto existente, adicionando a estrutura de seções e tarefas definida no modelo.

**Quando usar:** Útil ao padronizar entregas recorrentes, como campanhas ou implantações, em um projeto que a equipe já utiliza.

**Rota da API:** `POST /api/v1/projects/{project_id}/import_template`

```go
func (s *ProjectsService) ImportTemplate(ctx context.Context, projectID string, params ProjectImportTemplateRequest) (ProjectImportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador do projeto de destino que receberá os itens do modelo. |
| `params.TemplateID` | `string` | Sim | Identificador obrigatório do modelo que será importado. |
| `params.Locale` | `string` | Não | Código de idioma opcional para os textos importados do modelo. |

**Retorno:** `(ProjectImportResult, *Response, error)`. Resumo completo dos objetos importados, campos ignorados por limite do plano, metadados da resposta HTTP e eventual erro.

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

- `ErrNotFound`: O projeto de destino ou o modelo informado não existe.
- `ErrForbidden`: A conta não tem permissão para alterar o projeto escolhido.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Projects.ImportTemplate(ctx, "6c9r4m2k8p1x", todoist.ProjectImportTemplateRequest{
	TemplateID: "tpl_lancamento_trimestral",
	Locale:     "pt",
})
if err != nil {
	return err
}
fmt.Printf("Modelo aplicado (%s): %d seções e %d tarefas\n", res.Status, len(res.Sections), len(res.Tasks))
```

### Projects.Join

Inclui a conta autenticada como participante de um projeto de espaço de trabalho e carrega o estado inicial dele.

**Quando usar:** Recorra a esta operação quando um membro da equipe precisar entrar em um projeto aberto do espaço de trabalho e já obter tarefas, seções e colaboradores na mesma chamada.

**Rota da API:** `POST /api/v1/projects/{project_id}/join`

```go
func (s *ProjectsService) Join(ctx context.Context, projectID string) (ProjectJoinResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador do projeto do espaço de trabalho no qual o usuário vai ingressar. |

**Retorno:** `(ProjectJoinResponse, *Response, error)`. Dados completos do projeto ingressado, incluindo pasta, seções, tarefas, comentários, subprojetos e colaboradores, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Project` | `*Project` | Dados principais do projeto recém-ingressado. |
| `Folder` | `*Folder` | Pasta do workspace que contém o projeto, quando existir. |
| `Sections` | `[]Section` | Seções existentes no projeto. |
| `Tasks` | `[]Task` | Tarefas presentes no projeto. |
| `Comments` | `[]Comment` | Comentários registrados no nível do projeto. |
| `Subprojects` | `[]Project` | Subprojetos vinculados a esse projeto. |
| `Collaborators` | `[]ExposedCollaborator` | Lista de colaboradores com acesso ao projeto. |
| `CollaboratorStates` | `[]CollaboratorState` | Estado de participação de cada colaborador no projeto. |

**Erros para tratar:**

- `ErrForbidden`: O projeto exige convite explícito ou pertence a um espaço de trabalho sem acesso para a conta.
- `ErrNotFound`: Nenhum projeto acessível foi encontrado com o identificador informado.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
entrada, _, err := client.Projects.Join(ctx, "6c9r4m2k8p1x")
if err != nil {
	return err
}
if entrada.Project != nil {
	fmt.Printf("Ingresso concluído em %s (%d tarefas)\n", entrada.Project.Name, len(entrada.Tasks))
}
```

### Projects.List

Lista uma página de projetos ativos da conta, com filtro opcional por espaço de trabalho ou pasta.

**Quando usar:** Prefira esta chamada quando quiser controlar manualmente o tamanho da página e o cursor de paginação, como em telas paginadas ou painéis sob demanda.

**Rota da API:** `GET /api/v1/projects`

```go
func (s *ProjectsService) List(ctx context.Context, opts ProjectListOptions) (Page[Project], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.FolderID` | `*int64` | Não | Limita a busca aos projetos de workspace guardados em uma pasta específica. |
| `opts.WorkspaceID` | `*int64` | Não | Restringe a resposta aos projetos pertencentes a um workspace. |

**Retorno:** `(Page[Project], *Response, error)`. Página com os projetos ativos encontrados e o cursor da próxima página, acompanhada dos metadados HTTP e de possível erro.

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
pagina, _, err := client.Projects.List(ctx, todoist.ProjectListOptions{
	ListOptions: todoist.ListOptions{Limit: 20},
})
if err != nil {
	return err
}
for _, proj := range pagina.Results {
	fmt.Printf("%s: %s\n", proj.ID, proj.Name)
}
if pagina.NextCursor != "" {
	fmt.Println("Próxima página disponível:", pagina.NextCursor)
}
```

### Projects.ListArchived

Retorna uma página de projetos arquivados da conta autenticada.

**Quando usar:** Use ao consultar histórico de iniciativas encerradas ou para oferecer uma tela de restauração de projetos antigos.

**Rota da API:** `GET /api/v1/projects/archived`

```go
func (s *ProjectsService) ListArchived(ctx context.Context, opts ListOptions) (Page[Project], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |

**Retorno:** `(Page[Project], *Response, error)`. Página contendo projetos arquivados e o cursor para continuar a listagem, junto da resposta HTTP e de eventual erro.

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
pagina, _, err := client.Projects.ListArchived(ctx, todoist.ListOptions{
	Limit: 25,
})
if err != nil {
	return err
}
for _, proj := range pagina.Results {
	fmt.Printf("Arquivado: %s (%s)\n", proj.Name, proj.ID)
}
```

### Projects.ListCollaborators

Lista os colaboradores que participam de um projeto compartilhado, em páginas controladas por cursor.

**Quando usar:** Indicado para preencher seletores de responsáveis por tarefas ou auditar quem tem acesso a um projeto compartilhado.

**Rota da API:** `GET /api/v1/projects/{project_id}/collaborators`

```go
func (s *ProjectsService) ListCollaborators(ctx context.Context, projectID string, opts CollaboratorListOptions) (Page[Collaborator], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador do projeto compartilhado cujos colaboradores serão consultados. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.PublicKey` | `string` | Não | Chave opcional de compartilhamento público usada ao acessar projetos abertos. |

**Retorno:** `(Page[Collaborator], *Response, error)`. Página com os colaboradores do projeto e cursor para a próxima página, além da resposta HTTP e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]T` | Itens retornados na página atual. |
| `NextCursor` | `string` | Cursor opaco para solicitar a página seguinte, vazio quando não há mais itens. |

**Erros para tratar:**

- `ErrNotFound`: O projeto não existe ou não está visível para a conta autenticada.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pagina, _, err := client.Projects.ListCollaborators(ctx, "6c9r4m2k8p1x", todoist.CollaboratorListOptions{
	ListOptions: todoist.ListOptions{Limit: 50},
})
if err != nil {
	return err
}
for _, colab := range pagina.Results {
	fmt.Printf("%s <%s>\n", colab.Name, colab.Email)
}
```

### Projects.Permissions

Consulta o mapa de permissões que associa cada papel de projeto e de espaço de trabalho às ações permitidas.

**Quando usar:** Ajuda a exibir ou esconder botões de edição, convite e exclusão na interface antes de o usuário tentar uma ação sem privilégio.

**Rota da API:** `GET /api/v1/projects/permissions`

```go
func (s *ProjectsService) Permissions(ctx context.Context) (ProjectPermissions, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(ProjectPermissions, *Response, error)`. Listas de papéis e respectivas ações permitidas em projetos e espaços de trabalho, com metadados HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProjectCollaboratorActions` | `[]RoleView` | Ações liberadas para cada papel de colaborador dentro de um projeto. |
| `WorkspaceCollaboratorActions` | `[]RoleView` | Ações liberadas para cada papel de colaborador no nível do workspace. |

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
permissoes, _, err := client.Projects.Permissions(ctx)
if err != nil {
	return err
}
for _, papel := range permissoes.ProjectCollaboratorActions {
	fmt.Printf("Papel %s: %d ações permitidas\n", papel.Name, len(papel.Actions))
}
```

### Projects.Search

Busca projetos pelo nome usando um termo obrigatório e paginação por cursor.

**Quando usar:** Empregue em campos de busca rápida ou autocompletar quando a conta mantém dezenas de projetos e listar tudo não compensa.

**Rota da API:** `GET /api/v1/projects/search`

```go
func (s *ProjectsService) Search(ctx context.Context, opts ProjectSearchOptions) (Page[Project], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `int` | Não | Máximo de itens desejados por página, entre 1 e 200; quando zero, usa o padrão de 50. |
| `opts.Cursor` | `string` | Não | Token opaco recebido no campo NextCursor da página anterior para buscar o próximo lote. |
| `opts.Query` | `string` | Sim | Texto obrigatório usado para filtrar os projetos. |

**Retorno:** `(Page[Project], *Response, error)`. Página com os projetos que correspondem ao termo buscado e cursor da próxima página, acompanhada dos metadados HTTP e de possível erro.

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
pagina, _, err := client.Projects.Search(ctx, todoist.ProjectSearchOptions{
	Query:       "Financeiro",
	ListOptions: todoist.ListOptions{Limit: 10},
})
if err != nil {
	return err
}
for _, proj := range pagina.Results {
	fmt.Printf("Encontrado: %s (%s)\n", proj.Name, proj.ID)
}
```

### Projects.Unarchive

Restaura um projeto arquivado para que ele volte a aparecer entre os projetos ativos.

**Quando usar:** Serve para retomar uma iniciativa pausada ou desfazer um arquivamento acidental sem perder tarefas nem comentários.

**Rota da API:** `POST /api/v1/projects/{project_id}/unarchive`

```go
func (s *ProjectsService) Unarchive(ctx context.Context, projectID string) (Project, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador do projeto arquivado que será reativado. |

**Retorno:** `(Project, *Response, error)`. Projeto restaurado com os atributos atualizados, resposta HTTP e possível erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do projeto. |
| `Name` | `string` | Nome visível do projeto. |
| `Description` | `string` | Texto descritivo exibido no cabeçalho do projeto. |
| `Color` | `string` | Identificador da cor aplicada ao projeto. |
| `Icon` | `string` | Nome opcional do ícone escolhido para o projeto. |
| `ViewStyle` | `string` | Estilo de visualização ativo: lista ("list"), quadro ("board"), calendário ("calendar") ou tabela ("table"). |
| `ParentID` | `string` | Código do projeto pai, preenchido quando se trata de um subprojeto pessoal. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual o projeto pertence, quando não for pessoal. |
| `FolderID` | `string` | Código da pasta onde o projeto está organizado dentro de um workspace. |
| `ChildOrder` | `int` | Ordem entre projetos irmãos retornada em respostas de sincronização e importação. |
| `DefaultOrder` | `int` | Posição padrão retornada por visualizações de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária que define a posição atual na lista. |
| `DefaultOrderKey` | `string` | Chave padrão de ordenação fracionária do projeto. |
| `PublicKey` | `string` | Chave pública associada ao compartilhamento do projeto. |
| `Role` | `string` | Papel da pessoa autenticada dentro do projeto, quando compartilhado. |
| `CollaboratorRoleDefault` | `string` | Papel concedido automaticamente a colaboradores do workspace. |
| `Status` | `ProjectStatus` | Estágio atual do ciclo de vida de um projeto de workspace. |
| `Access` | `*ProjectAccess` | Configuração de visibilidade e regras de compartilhamento do projeto. |
| `CanAssignTasks` | `bool` | Informa se é permitido atribuir responsáveis às tarefas deste projeto. |
| `CanComment` | `bool` | Informa se participantes podem adicionar comentários no projeto. |
| `InboxProject` | `bool` | Verdadeiro quando este registro corresponde à Caixa de Entrada da conta. |
| `IsArchived` | `bool` | Indica se o projeto foi arquivado. |
| `IsCollapsed` | `bool` | Mostra se os subprojetos aparecem recolhidos na barra lateral. |
| `IsDeleted` | `bool` | Informa se o projeto foi excluído. |
| `IsFavorite` | `bool` | Informa se o projeto está marcado como favorito. |
| `IsFrozen` | `bool` | Verdadeiro quando o projeto está congelado por limite do plano contratado. |
| `IsShared` | `bool` | Informa se o projeto é compartilhado com outras pessoas. |
| `IsInviteOnly` | `*bool` | Indica se a entrada em um projeto de workspace exige convite explícito. |
| `IsLinkSharingEnabled` | `bool` | Mostra se o compartilhamento por link está ativado. |
| `IsPendingDefaultCollaboratorInvites` | `bool` | Informa se ainda há convites pendentes para colaboradores padrão. |
| `IsProjectInsightsEnabled` | `bool` | Indica se o painel de insights está habilitado para o projeto. |
| `CreatorUID` | `string` | Código do usuário que criou o projeto. |
| `CreatedAt` | `string` | Data e hora de criação no formato RFC 3339. |
| `UpdatedAt` | `string` | Data e hora da última alteração em RFC 3339. |

**Erros para tratar:**

- `ErrNotFound`: O projeto informado não foi encontrado entre os projetos da conta.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
proj, _, err := client.Projects.Unarchive(ctx, "6c9r4m2k8p1x")
if err != nil {
	return err
}
fmt.Printf("Projeto restaurado: %s (arquivado=%v)\n", proj.Name, proj.IsArchived)
```

### Projects.Update

Atualiza seletivamente propriedades de um projeto, como nome, descrição, cor, ícone, favoritos, pasta e estilo de visualização.

**Quando usar:** Aplique quando precisar alterar apenas alguns campos de um projeto existente ou limpar valores opcionais sem sobrescrever o restante.

**Rota da API:** `POST /api/v1/projects/{project_id}`

```go
func (s *ProjectsService) Update(ctx context.Context, projectID string, params ProjectUpdate) (Project, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `projectID` | `string` | Sim | Identificador do projeto que terá os atributos modificados. |
| `params.Name` | `Optional[string]` | Não | Renomeia o projeto. |
| `params.Description` | `Optional[string]` | Não | Substitui ou limpa o texto descritivo do projeto. |
| `params.Color` | `Optional[FlexString]` | Não | Altera a cor exibida para o projeto. |
| `params.Icon` | `Optional[string]` | Não | Troca ou remove o ícone associado ao projeto. |
| `params.FolderID` | `Optional[int64]` | Não | Move um projeto de workspace para outra pasta ou remove da pasta com Null. |
| `params.IsCollapsed` | `Optional[bool]` | Não | Define se os subprojetos ficam recolhidos ou expandidos. |
| `params.IsFavorite` | `Optional[bool]` | Não | Marca ou desmarca o projeto como favorito. |
| `params.ViewStyle` | `Optional[ProjectViewStyle]` | Não | Muda o modo de visualização entre lista, quadro, calendário e tabela. |
| `params.OrderKey` | `Optional[string]` | Não | Altera a chave de ordenação fracionária na lista. |
| `params.DefaultOrderKey` | `Optional[string]` | Não | Atualiza a chave padrão de ordenação fracionária. |

**Retorno:** `(Project, *Response, error)`. Projeto atualizado retornado pela API, metadados da resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador opaco em base32 do projeto. |
| `Name` | `string` | Nome visível do projeto. |
| `Description` | `string` | Texto descritivo exibido no cabeçalho do projeto. |
| `Color` | `string` | Identificador da cor aplicada ao projeto. |
| `Icon` | `string` | Nome opcional do ícone escolhido para o projeto. |
| `ViewStyle` | `string` | Estilo de visualização ativo: lista ("list"), quadro ("board"), calendário ("calendar") ou tabela ("table"). |
| `ParentID` | `string` | Código do projeto pai, preenchido quando se trata de um subprojeto pessoal. |
| `WorkspaceID` | `string` | Identificador do workspace ao qual o projeto pertence, quando não for pessoal. |
| `FolderID` | `string` | Código da pasta onde o projeto está organizado dentro de um workspace. |
| `ChildOrder` | `int` | Ordem entre projetos irmãos retornada em respostas de sincronização e importação. |
| `DefaultOrder` | `int` | Posição padrão retornada por visualizações de sincronização e importação. |
| `OrderKey` | `string` | Chave de ordenação fracionária que define a posição atual na lista. |
| `DefaultOrderKey` | `string` | Chave padrão de ordenação fracionária do projeto. |
| `PublicKey` | `string` | Chave pública associada ao compartilhamento do projeto. |
| `Role` | `string` | Papel da pessoa autenticada dentro do projeto, quando compartilhado. |
| `CollaboratorRoleDefault` | `string` | Papel concedido automaticamente a colaboradores do workspace. |
| `Status` | `ProjectStatus` | Estágio atual do ciclo de vida de um projeto de workspace. |
| `Access` | `*ProjectAccess` | Configuração de visibilidade e regras de compartilhamento do projeto. |
| `CanAssignTasks` | `bool` | Informa se é permitido atribuir responsáveis às tarefas deste projeto. |
| `CanComment` | `bool` | Informa se participantes podem adicionar comentários no projeto. |
| `InboxProject` | `bool` | Verdadeiro quando este registro corresponde à Caixa de Entrada da conta. |
| `IsArchived` | `bool` | Indica se o projeto foi arquivado. |
| `IsCollapsed` | `bool` | Mostra se os subprojetos aparecem recolhidos na barra lateral. |
| `IsDeleted` | `bool` | Informa se o projeto foi excluído. |
| `IsFavorite` | `bool` | Informa se o projeto está marcado como favorito. |
| `IsFrozen` | `bool` | Verdadeiro quando o projeto está congelado por limite do plano contratado. |
| `IsShared` | `bool` | Informa se o projeto é compartilhado com outras pessoas. |
| `IsInviteOnly` | `*bool` | Indica se a entrada em um projeto de workspace exige convite explícito. |
| `IsLinkSharingEnabled` | `bool` | Mostra se o compartilhamento por link está ativado. |
| `IsPendingDefaultCollaboratorInvites` | `bool` | Informa se ainda há convites pendentes para colaboradores padrão. |
| `IsProjectInsightsEnabled` | `bool` | Indica se o painel de insights está habilitado para o projeto. |
| `CreatorUID` | `string` | Código do usuário que criou o projeto. |
| `CreatedAt` | `string` | Data e hora de criação no formato RFC 3339. |
| `UpdatedAt` | `string` | Data e hora da última alteração em RFC 3339. |

**Erros para tratar:**

- `ErrNotFound`: O projeto indicado não foi encontrado ou foi removido.
- `ErrBadRequest`: Algum campo enviado possui valor inválido para o tipo de projeto.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
proj, _, err := client.Projects.Update(ctx, "6c9r4m2k8p1x", todoist.ProjectUpdate{
	Name:       todoist.Some("Operação Comercial"),
	ViewStyle:  todoist.Some(todoist.ProjectViewStyleBoard),
	IsFavorite: todoist.Some(true),
})
if err != nil {
	return err
}
fmt.Printf("Projeto atualizado: %s (%s)\n", proj.Name, proj.ViewStyle)
```

