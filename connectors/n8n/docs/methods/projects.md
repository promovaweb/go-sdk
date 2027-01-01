# Projects (n8n SDK para Go)

Gestão de projetos pessoais e de equipe, membros, papéis internos e organização em pastas.

### Projects.AddUsers

Adiciona um ou mais usuários a um projeto com seus respectivos papéis.

**Quando usar:** Use ao integrar novos membros a um projeto de equipe.

**Rota da API:** `POST /projects/{projectID}/users` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) AddUsers(ctx context.Context, projectID string, in ProjectAddUsersRequest, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `in.Relations.UserID` | `string` | Sim | Identificador do usuário. |
| `in.Relations.Role` | `string` | Sim | Slug do papel de projeto atribuído. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Projects.AddUsers(ctx, "proj_exemplo_001", n8n.ProjectAddUsersRequest{
	Relations: []n8n.ProjectUserRelation{{UserID: "usr_exemplo_001", Role: "project:editor"}},
}); err != nil {
	return err
}
```

### Projects.All

Percorre automaticamente todas as páginas de projetos da instância.

**Quando usar:** Use para listar todos os projetos pessoais e de equipe sem controlar paginação.

**Rota da API:** Iterador de paginação que chama repetidamente GET /projects até esgotar os cursores.

```go
func (s *ProjectsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Project, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `iter.Seq2[Project, error]`. Devolve um iterador Go (iter.Seq2) que entrega um Project por vez.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for proj, err := range client.Projects.All(ctx, n8n.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(proj.ID, proj.Name)
}
```

### Projects.ChangeUserRole

Altera o papel de um usuário dentro de um projeto específico.

**Quando usar:** Use para promover ou reduzir permissões de um membro do projeto.

**Rota da API:** `PATCH /projects/{projectID}/users/{userID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) ChangeUserRole(ctx context.Context, projectID, userID string, in ProjectUserRoleRequest, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `userID` | `string` | Sim | Identificador do usuário membro. |
| `in.Role` | `string` | Sim | Novo slug de papel do usuário no projeto. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Projects.ChangeUserRole(ctx, "proj_exemplo_001", "usr_exemplo_001", n8n.ProjectUserRoleRequest{
	Role: "project:admin",
}); err != nil {
	return err
}
```

### Projects.Create

Cria um novo projeto na instância n8n (projetos de equipe exigem licença Enterprise).

**Quando usar:** Use para separar workflows e credenciais por cliente ou departamento.

**Rota da API:** `POST /projects` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) Create(ctx context.Context, in Project, opts ...CallOption) (*Project, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único do projeto. |
| `in.Name` | `string` | Sim | Nome de exibição do projeto. |
| `in.Type` | `string` | Não | Tipo do projeto ("personal" ou "team"). |
| `in.Description` | `string` | Não | Descrição opcional do projeto. |
| `in.CreatorID` | `string` | Não | Identificador do usuário criador. |
| `in.Icon.Type` | `string` | Sim | Tipo do ícone ("emoji" ou "icon"). |
| `in.Icon.Value` | `string` | Sim | Caractere emoji ou nome do ícone. |
| `in.Icon.Color` | `string` | Não | Cor opcional do ícone. |
| `in.CustomTelemetryTags.Key` | `string` | Sim | Nome da chave da tag de telemetria. |
| `in.CustomTelemetryTags.Value` | `string` | Sim | Valor associado à chave. |
| `in.Role` | `string` | Não | Papel do chamador no projeto, quando devolvido na criação. |
| `in.Scopes` | `[]string` | Não | Escopos de permissão do chamador no projeto. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação do projeto. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Project, *Response, error)`. Devolve o Project recém-criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do projeto. |
| `Name` | `string` | Nome de exibição do projeto. |
| `Type` | `string` | Tipo do projeto ("personal" ou "team"). |
| `Description` | `string` | Descrição opcional do projeto. |
| `CreatorID` | `string` | Identificador do usuário criador. |
| `Icon` | `*ProjectIconDetail` | Ícone ou emoji configurado para o projeto. |
| `CustomTelemetryTags` | `[]TelemetryTag` | Tags chave-valor de telemetria do projeto. |
| `Role` | `string` | Papel do chamador no projeto, quando devolvido na criação. |
| `Scopes` | `[]string` | Escopos de permissão do chamador no projeto. |
| `CreatedAt` | `*time.Time` | Data e hora de criação do projeto. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
proj, _, err := client.Projects.Create(ctx, n8n.Project{
	Name:        "Operações Financeiras",
	Description: "Automações de faturamento e conciliação.",
})
if err != nil {
	return err
}
fmt.Println(proj.ID)
```

### Projects.CreateFolder

Cria uma nova pasta dentro de um projeto para organizar workflows.

**Quando usar:** Use para estruturar hierarquias de pastas em projetos com muitos workflows.

**Rota da API:** `POST /projects/{projectID}/folders` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) CreateFolder(ctx context.Context, projectID string, in FolderUpsert, opts ...CallOption) (*Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `in.Name` | `string` | Não | Nome de exibição da pasta. |
| `in.ParentFolderID` | `string` | Não | Identificador opcional da pasta pai. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Folder, *Response, error)`. Devolve a Folder criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da pasta. |
| `Name` | `string` | Nome de exibição da pasta. |
| `ParentFolderID` | `string` | Identificador da pasta pai, se aninhada. |
| `ParentFolder` | `*FolderParentRef` | Resumo da pasta pai em listagens. |
| `HomeProject` | `*FolderHomeProject` | Resumo do projeto dono em listagens. |
| `Path` | `[]string` | Caminho de segmentos desde a raiz do projeto. |
| `Tags` | `[]Tag` | Tags presentes nos workflows da pasta. |
| `SubFolderCount` | `int` | Quantidade de subpastas diretas na listagem. |
| `WorkflowCount` | `int` | Quantidade de workflows na listagem. |
| `TotalSubFolders` | `int` | Total de subpastas devolvido em GetFolder. |
| `TotalWorkflows` | `int` | Total de workflows devolvido em GetFolder. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da pasta. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
folder, _, err := client.Projects.CreateFolder(ctx, "proj_exemplo_001", n8n.FolderUpsert{
	Name: "Cobranças",
})
if err != nil {
	return err
}
fmt.Println(folder.ID)
```

### Projects.Delete

Exclui permanentemente um projeto. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após transferir ou remover os recursos do projeto.

**Rota da API:** `DELETE /projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) Delete(ctx context.Context, projectID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Projects.Delete(ctx, "proj_exemplo_001"); err != nil {
	return err
}
```

### Projects.DeleteFolder

Exclui permanentemente uma pasta de um projeto, podendo mover o conteúdo para outra pasta via transferToFolderID. Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para reorganizar pastas removendo diretórios vazios ou transferindo seus workflows.

**Rota da API:** `DELETE /projects/{projectID}/folders/{folderID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) DeleteFolder(ctx context.Context, projectID, folderID, transferToFolderID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `folderID` | `string` | Sim | Identificador da pasta a excluir. |
| `transferToFolderID` | `string` | Sim | Identificador opcional da pasta destino para preservar o conteúdo. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Projects.DeleteFolder(ctx, "proj_exemplo_001", "fld_exemplo_001", "fld_exemplo_002"); err != nil {
	return err
}
```

### Projects.GetFolder

Consulta os metadados e contagens totais de subpastas e workflows de uma pasta.

**Quando usar:** Use para conferir o caminho completo e o volume de itens de uma pasta.

**Rota da API:** `GET /projects/{projectID}/folders/{folderID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) GetFolder(ctx context.Context, projectID, folderID string) (*Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `folderID` | `string` | Sim | Identificador da pasta consultada. |

**Retorno:** `(*Folder, *Response, error)`. Devolve a Folder encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da pasta. |
| `Name` | `string` | Nome de exibição da pasta. |
| `ParentFolderID` | `string` | Identificador da pasta pai, se aninhada. |
| `ParentFolder` | `*FolderParentRef` | Resumo da pasta pai em listagens. |
| `HomeProject` | `*FolderHomeProject` | Resumo do projeto dono em listagens. |
| `Path` | `[]string` | Caminho de segmentos desde a raiz do projeto. |
| `Tags` | `[]Tag` | Tags presentes nos workflows da pasta. |
| `SubFolderCount` | `int` | Quantidade de subpastas diretas na listagem. |
| `WorkflowCount` | `int` | Quantidade de workflows na listagem. |
| `TotalSubFolders` | `int` | Total de subpastas devolvido em GetFolder. |
| `TotalWorkflows` | `int` | Total de workflows devolvido em GetFolder. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da pasta. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
folder, _, err := client.Projects.GetFolder(ctx, "proj_exemplo_001", "fld_exemplo_001")
if err != nil {
	return err
}
fmt.Println(folder.Name, folder.TotalWorkflows)
```

### Projects.List

Lista uma página de projetos da instância.

**Quando usar:** Use em listagens paginadas de projetos.

**Rota da API:** `GET /projects` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) List(ctx context.Context, opts ListOptions) (Page[Project], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[Project], *Response, error)`. Devolve Page[Project] com os projetos e NextCursor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]T` | Lista de recursos devolvidos nesta página. |
| `NextCursor` | `string` | Marcador para pedir a próxima página, ou vazio ao final. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.Projects.List(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Projects.ListFolders

Lista pastas de um projeto com filtros, ordenação e paginação por deslocamento (Skip/Take).

**Quando usar:** Use para navegar pela árvore de pastas de um projeto.

**Rota da API:** `GET /projects/{projectID}/folders` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) ListFolders(ctx context.Context, projectID string, opts FolderListOptions) (*FolderList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `opts.Filter` | `string` | Não | Expressão de filtro JSON opcional. |
| `opts.Select` | `string` | Não | Expressão opcional de seleção de campos. |
| `opts.SortBy` | `string` | Não | Campo e sentido de ordenação (por exemplo, "name:asc"). |
| `opts.Skip` | `int` | Não | Quantidade de registros pulados no início. |
| `opts.Take` | `int` | Não | Quantidade máxima de pastas devolvidas. |

**Retorno:** `(*FolderList, *Response, error)`. Devolve FolderList com as pastas encontradas e contagem total.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]Folder` | Lista de pastas encontradas. |
| `Count` | `int` | Quantidade total de pastas compatíveis. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
list, _, err := client.Projects.ListFolders(ctx, "proj_exemplo_001", n8n.FolderListOptions{Take: 20, SortBy: "name:asc"})
if err != nil {
	return err
}
fmt.Println(list.Count)
```

### Projects.ListUsers

Lista uma página dos usuários que pertencem a um projeto.

**Quando usar:** Use para auditar quem tem acesso a um projeto.

**Rota da API:** `GET /projects/{projectID}/users` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) ListUsers(ctx context.Context, projectID string, opts ListOptions) (Page[User], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[User], *Response, error)`. Devolve Page[User] com os membros do projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]T` | Lista de recursos devolvidos nesta página. |
| `NextCursor` | `string` | Marcador para pedir a próxima página, ou vazio ao final. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.Projects.ListUsers(ctx, "proj_exemplo_001", n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Projects.RemoveUser

Remove um usuário de um projeto revogando o acesso dele aos recursos do projeto. Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use quando um membro deixa a equipe ou muda de área.

**Rota da API:** `DELETE /projects/{projectID}/users/{userID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) RemoveUser(ctx context.Context, projectID, userID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `userID` | `string` | Sim | Identificador do usuário a remover. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Projects.RemoveUser(ctx, "proj_exemplo_001", "usr_exemplo_001"); err != nil {
	return err
}
```

### Projects.Update

Atualiza nome, descrição, ícone ou tags de telemetria de um projeto existente.

**Quando usar:** Use para renomear ou ajustar metadados de um projeto.

**Rota da API:** `PUT /projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) Update(ctx context.Context, projectID string, in Project, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto a atualizar. |
| `in.ID` | `string` | Não | Identificador único do projeto. |
| `in.Name` | `string` | Sim | Nome de exibição do projeto. |
| `in.Type` | `string` | Não | Tipo do projeto ("personal" ou "team"). |
| `in.Description` | `string` | Não | Descrição opcional do projeto. |
| `in.CreatorID` | `string` | Não | Identificador do usuário criador. |
| `in.Icon.Type` | `string` | Sim | Tipo do ícone ("emoji" ou "icon"). |
| `in.Icon.Value` | `string` | Sim | Caractere emoji ou nome do ícone. |
| `in.Icon.Color` | `string` | Não | Cor opcional do ícone. |
| `in.CustomTelemetryTags.Key` | `string` | Sim | Nome da chave da tag de telemetria. |
| `in.CustomTelemetryTags.Value` | `string` | Sim | Valor associado à chave. |
| `in.Role` | `string` | Não | Papel do chamador no projeto, quando devolvido na criação. |
| `in.Scopes` | `[]string` | Não | Escopos de permissão do chamador no projeto. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação do projeto. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Projects.Update(ctx, "proj_exemplo_001", n8n.Project{
	Name:        "Operações Financeiras v2",
	Description: "Fluxos revisados de cobrança.",
}); err != nil {
	return err
}
```

### Projects.UpdateFolder

Renomeia uma pasta ou a move para outra pasta pai dentro do projeto.

**Quando usar:** Use para reorganizar a estrutura de pastas de um projeto.

**Rota da API:** `PATCH /projects/{projectID}/folders/{folderID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *ProjectsService) UpdateFolder(ctx context.Context, projectID, folderID string, in FolderUpsert, opts ...CallOption) (*Folder, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `folderID` | `string` | Sim | Identificador da pasta a atualizar. |
| `in.Name` | `string` | Não | Nome de exibição da pasta. |
| `in.ParentFolderID` | `string` | Não | Identificador opcional da pasta pai. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Folder, *Response, error)`. Devolve a Folder atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da pasta. |
| `Name` | `string` | Nome de exibição da pasta. |
| `ParentFolderID` | `string` | Identificador da pasta pai, se aninhada. |
| `ParentFolder` | `*FolderParentRef` | Resumo da pasta pai em listagens. |
| `HomeProject` | `*FolderHomeProject` | Resumo do projeto dono em listagens. |
| `Path` | `[]string` | Caminho de segmentos desde a raiz do projeto. |
| `Tags` | `[]Tag` | Tags presentes nos workflows da pasta. |
| `SubFolderCount` | `int` | Quantidade de subpastas diretas na listagem. |
| `WorkflowCount` | `int` | Quantidade de workflows na listagem. |
| `TotalSubFolders` | `int` | Total de subpastas devolvido em GetFolder. |
| `TotalWorkflows` | `int` | Total de workflows devolvido em GetFolder. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da pasta. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
folder, _, err := client.Projects.UpdateFolder(ctx, "proj_exemplo_001", "fld_exemplo_001", n8n.FolderUpsert{
	Name: "Faturamento",
})
if err != nil {
	return err
}
fmt.Println(folder.Name)
```

