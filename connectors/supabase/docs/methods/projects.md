# Projects (Supabase SDK para Go)

Ciclo de vida de projetos, regiões disponíveis, saúde de serviços, disco, upgrades de Postgres, restrições de rede e banimentos.

### Projects.CancelProjectRestoration

Cancela uma restauração de projeto que ainda está em andamento.

**Quando usar:** Interrompa uma restauração iniciada por engano antes que seja concluída.

**Rota da API:** `POST /v1/projects/{ref}/restore/cancel`

```go
func (s *ProjectsService) CancelProjectRestoration(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o cancelamento.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Projects.CancelProjectRestoration(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Projects.CreateProject

Provisiona um novo projeto Supabase (banco Postgres, região, organização e senha em Secret).

**Quando usar:** Automatize a criação de novos projetos por cliente ou ambiente.

**Rota da API:** `POST /v1/projects`

```go
func (s *ProjectsService) CreateProject(ctx context.Context, body CreateProjectBody) (*ProjectResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `body.AuthSiteURL` | `*string` | Não | Campo de configuração ou resposta referente a auth site URL em create project. |
| `body.DataAPIExposedSchemas` | `[]string` | Não | Campo de configuração ou resposta referente a data API exposed schemas em create project. |
| `body.DataAPIRevokeDefaultPrivileges` | `*bool` | Não | Campo de configuração ou resposta referente a data API revoke default privileges em create project. |
| `body.DataAPIUseAPISchema` | `*bool` | Não | Campo de configuração ou resposta referente a data API use API schema em create project. |
| `body.DBPass` | `Secret` | Sim | Senha inicial do banco Postgres protegida em Secret. |
| `body.DBSQL` | `*string` | Não | Campo de configuração ou resposta referente a dbsql em create project. |
| `body.DesiredInstanceSize` | `*string` | Não | Porte de instância de computação desejado. |
| `body.GithubInstallationID` | `*int64` | Não | Campo de configuração ou resposta referente a github installation identificador em create project. |
| `body.GithubRepositoryID` | `*int64` | Não | Campo de configuração ou resposta referente a github repository identificador em create project. |
| `body.HighAvailability` | `*bool` | Não | Campo de configuração ou resposta referente a high availability em create project. |
| `body.KpsEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a kps enabled em create project. |
| `body.Name` | `string` | Sim | Nome exibido em create project. |
| `body.OrganizationID` | `*string` | Não | Campo de configuração ou resposta referente a organization identificador em create project. |
| `body.OrganizationSlug` | `string` | Sim | Slug único da organização no Supabase. |
| `body.Plan` | `*string` | Não | Campo de configuração ou resposta referente a plan em create project. |
| `body.PostgresEngine` | `json.RawMessage` | Não | Campo de configuração ou resposta referente a postgres engine em create project. |
| `body.Region` | `*string` | Não | Código da região de nuvem em create project. |
| `body.RegionSelection.Code` | `*string` | Não | Código retornado ou enviado em create project body region selection. |
| `body.RegionSelection.Type` | `*string` | Não | Tipo ou categoria classificada em create project body region selection. |
| `body.ReleaseChannel` | `json.RawMessage` | Não | Campo de configuração ou resposta referente a release channel em create project. |
| `body.TemplateURL` | `*string` | Não | Campo de configuração ou resposta referente a template URL em create project. |

**Retorno:** `(*ProjectResponse, *Response, error)`. ProjectResponse contendo o ref gerado e o status inicial.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em project. |
| `ID` | `string` | Identificador único no contexto de project. |
| `Name` | `string` | Nome exibido em project. |
| `OrganizationID` | `string` | Campo de configuração ou resposta referente a organization identificador em project. |
| `OrganizationSlug` | `string` | Slug único da organização no Supabase. |
| `Ref` | `string` | Código único (project ref) do projeto Supabase. |
| `Region` | `string` | Código da região de nuvem em project. |
| `Status` | `string` | Estado operacional atual em project. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
reg := "sa-east-1"
proj, _, err := mgmt.Projects.CreateProject(ctx, supabase.CreateProjectBody{
	Name:             "app-producao",
	OrganizationSlug: "minha-org",
	DBPass:           supabase.NewSecret("SenhaBancoForte123!"),
	Region:           &reg,
})
if err != nil {
	return err
}
fmt.Println(proj.ID, proj.Status)
```

### Projects.CreateProjectClaimToken

Gera um código de transferência para mover o projeto para outra organização.

**Quando usar:** Prepare a transferência de propriedade de um projeto para a conta de um cliente.

**Rota da API:** `POST /v1/projects/{ref}/claim-token`

```go
func (s *ProjectsService) CreateProjectClaimToken(ctx context.Context, ref string) (*CreateProjectClaimTokenResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*CreateProjectClaimTokenResponse, *Response, error)`. CreateProjectClaimTokenResponse com o token em Secret e data de expiração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em create project claim token. |
| `CreatedBy` | `string` | Campo de configuração ou resposta referente a created by em create project claim token. |
| `ExpiresAt` | `string` | Instante de expiração em create project claim token. |
| `Token` | `Secret` | Token sensível protegido em Secret. |
| `TokenAlias` | `string` | Campo de configuração ou resposta referente a token alias em create project claim token. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
tok, _, err := mgmt.Projects.CreateProjectClaimToken(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(tok.ExpiresAt)
```

### Projects.DeleteNetworkBans

Remove endereços IPv4 da lista de banimentos automáticos de rede do projeto.

**Quando usar:** Desbloqueie um IP corporativo ou servidor que foi banido após tentativas falhas de login.

**Rota da API:** `DELETE /v1/projects/{ref}/network-bans`

```go
func (s *ProjectsService) DeleteNetworkBans(ctx context.Context, ref string, body RemoveNetworkBanRequest) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Identifier` | `*string` | Não | Campo de configuração ou resposta referente a identifier em remove network ban. |
| `body.Ipv4Addresses` | `[]string` | Sim | Campo de configuração ou resposta referente a ipv4 addresses em remove network ban. |
| `body.RequesterIP` | `*bool` | Não | Campo de configuração ou resposta referente a requester ip em remove network ban. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a remoção dos banimentos.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Projects.DeleteNetworkBans(ctx, "proj_ref_exemplo", supabase.RemoveNetworkBanRequest{
	Ipv4Addresses: []string{"198.51.100.25"},
}); err != nil {
	return err
}
```

### Projects.DeleteProject

Exclui permanentemente um projeto Supabase e todos os seus dados em ação irreversível.

**Quando usar:** Encerre definitivamente um projeto de teste ou desativado somente após confirmar backups.

**Rota da API:** `DELETE /v1/projects/{ref}`

```go
func (s *ProjectsService) DeleteProject(ctx context.Context, ref string) (*ProjectRefResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ProjectRefResponse, *Response, error)`. ProjectRefResponse confirmando o projeto removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único no contexto de project ref. |
| `Name` | `string` | Nome exibido em project ref. |
| `Ref` | `string` | Código único (project ref) do projeto Supabase. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.DeleteProject(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.ID, res.Name)
```

### Projects.DeleteProjectClaimToken

Revoga o token de reivindicação ativo do projeto.

**Quando usar:** Cancele uma transferência de projeto pendente antes que seja aceita.

**Rota da API:** `DELETE /v1/projects/{ref}/claim-token`

```go
func (s *ProjectsService) DeleteProjectClaimToken(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a revogação.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Projects.DeleteProjectClaimToken(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Projects.GetAvailableRegions

Lista as regiões disponíveis e recomendações para criar um novo projeto na organização.

**Quando usar:** Consulte códigos de região válidos antes de chamar Projects.CreateProject.

**Rota da API:** `GET /v1/projects/available-regions`

```go
func (s *ProjectsService) GetAvailableRegions(ctx context.Context, params *ProjectsGetAvailableRegionsParams) (*RegionsInfoV1, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.OrganizationSlug` | `string` | Não | Slug único da organização no Supabase. |
| `params.Continent` | `string` | Não | Código de continente (NA, SA, EU, AF, AS, OC) para recomendação regional. |
| `params.DesiredInstanceSize` | `string` | Não | Porte de instância de computação desejado. |

**Retorno:** `(*RegionsInfoV1, *Response, error)`. RegionsInfoV1 com regiões recomendadas e lista completa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `All` | `RegionsInfoV1All` | Campo de configuração ou resposta referente a all em regions info. |
| `Recommendations` | `RegionsInfoV1Recommendations` | Campo de configuração ou resposta referente a recommendations em regions info. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.GetAvailableRegions(ctx, &supabase.ProjectsGetAvailableRegionsParams{OrganizationSlug: "minha-org", Continent: "SA"})
if err != nil {
	return err
}
fmt.Println(len(res.All.Specific))
```

### Projects.GetDatabaseDisk

Consulta tipo, tamanho em GB, IOPS e throughput do disco do banco de dados.

**Quando usar:** Verifique a capacidade provisionada antes de ajustar disco em ModifyDatabaseDisk.

**Rota da API:** `GET /v1/projects/{ref}/config/disk`

```go
func (s *ProjectsService) GetDatabaseDisk(ctx context.Context, ref string) (*DiskResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*DiskResponse, *Response, error)`. DiskResponse com os atributos do volume.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attributes` | `DiskResponseAttributes` | Campo de configuração ou resposta referente a attributes em disk. |
| `LastModifiedAt` | `string` | Campo de configuração ou resposta referente a last modified at em disk. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
disk, _, err := mgmt.Projects.GetDatabaseDisk(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(disk.Attributes.Type, disk.Attributes.SizeGB)
```

### Projects.GetDiskUtilization

Obtém métricas em bytes de espaço total, usado e livre no disco do banco.

**Quando usar:** Monitore ocupação de disco para agir antes que o banco entre em modo read-only.

**Rota da API:** `GET /v1/projects/{ref}/config/disk/util`

```go
func (s *ProjectsService) GetDiskUtilization(ctx context.Context, ref string) (*DiskUtilMetricsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*DiskUtilMetricsResponse, *Response, error)`. DiskUtilMetricsResponse com FsSizeBytes, FsUsedBytes e FsAvailBytes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Metrics` | `DiskUtilMetricsResponseMetrics` | Campo de configuração ou resposta referente a metrics em disk util metrics. |
| `Timestamp` | `string` | Campo de configuração ou resposta referente a timestamp em disk util metrics. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
util, _, err := mgmt.Projects.GetDiskUtilization(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(util.Metrics.FsUsedBytes, util.Metrics.FsAvailBytes)
```

### Projects.GetNetworkRestrictions

Consulta a lista de CIDRs IPv4/IPv6 autorizados e eventuais mudanças pendentes de revisão.

**Quando usar:** Audite o firewall de acesso direto ao banco Postgres.

**Rota da API:** `GET /v1/projects/{ref}/network-restrictions`

```go
func (s *ProjectsService) GetNetworkRestrictions(ctx context.Context, ref string) (*NetworkRestrictionsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*NetworkRestrictionsResponse, *Response, error)`. NetworkRestrictionsResponse com Config, PendingConfig e Status.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AppliedAt` | `string` | Campo de configuração ou resposta referente a applied at em network restrictions. |
| `Config` | `NetworkRestrictionsResponseConfig` | Campo de configuração ou resposta referente a config em network restrictions. |
| `Entitlement` | `string` | Campo de configuração ou resposta referente a entitlement em network restrictions. |
| `OldConfig` | `*NetworkRestrictionsResponseOldConfig` | Campo de configuração ou resposta referente a old config em network restrictions. |
| `PendingConfig` | `*NetworkRestrictionsResponsePendingConfig` | Campo de configuração ou resposta referente a pending config em network restrictions. |
| `PendingRequestedAt` | `string` | Campo de configuração ou resposta referente a pending requested at em network restrictions. |
| `Status` | `string` | Estado operacional atual em network restrictions. |
| `UpdatedAt` | `string` | Data e hora da última atualização em network restrictions. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
nr, _, err := mgmt.Projects.GetNetworkRestrictions(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(nr.Status, len(nr.Config.DBAllowedCIDRS))
```

### Projects.GetPostgresUpgradeEligibility

Verifica se o projeto está elegível para atualização de versão major do Postgres e quais versões estão disponíveis.

**Quando usar:** Execute antes de iniciar UpgradePostgresVersion para detectar objetos incompatíveis.

**Rota da API:** `GET /v1/projects/{ref}/upgrade/eligibility`

```go
func (s *ProjectsService) GetPostgresUpgradeEligibility(ctx context.Context, ref string) (*ProjectUpgradeEligibilityResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ProjectUpgradeEligibilityResponse, *Response, error)`. ProjectUpgradeEligibilityResponse com Eligible e objetos bloqueantes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CurrentAppVersion` | `string` | Campo de configuração ou resposta referente a current app version em project upgrade eligibility. |
| `CurrentAppVersionReleaseChannel` | `string` | Campo de configuração ou resposta referente a current app version release channel em project upgrade eligibility. |
| `DurationEstimateHours` | `float64` | Campo de configuração ou resposta referente a duration estimate hours em project upgrade eligibility. |
| `Eligible` | `bool` | Campo de configuração ou resposta referente a eligible em project upgrade eligibility. |
| `LatestAppVersion` | `string` | Campo de configuração ou resposta referente a latest app version em project upgrade eligibility. |
| `LegacyAuthCustomRoles` | `[]string` | Campo de configuração ou resposta referente a legacy auth custom roles em project upgrade eligibility. |
| `ObjectsToBeDropped` | `[]string` | Campo de configuração ou resposta referente a objects to be dropped em project upgrade eligibility. |
| `TargetUpgradeVersions` | `[]ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem` | Campo de configuração ou resposta referente a target upgrade versions em project upgrade eligibility. |
| `UnsupportedExtensions` | `[]string` | Campo de configuração ou resposta referente a unsupported extensions em project upgrade eligibility. |
| `UserDefinedObjectsInInternalSchemas` | `[]string` | Campo de configuração ou resposta referente a user defined objects in internal schemas em project upgrade eligibility. |
| `ValidationErrors` | `[]ProjectUpgradeEligibilityResponseValidationErrorsItem` | Campo de configuração ou resposta referente a validation errors em project upgrade eligibility. |
| `Warnings` | `[]ProjectUpgradeEligibilityResponseWarningsItem` | Campo de configuração ou resposta referente a warnings em project upgrade eligibility. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
el, _, err := mgmt.Projects.GetPostgresUpgradeEligibility(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(el.Eligible, el.CurrentAppVersion)
```

### Projects.GetPostgresUpgradeStatus

Consulta o progresso e a situação mais recente de uma atualização de versão do Postgres.

**Quando usar:** Acompanhe um upgrade iniciado por UpgradePostgresVersion usando o tracking_id.

**Rota da API:** `GET /v1/projects/{ref}/upgrade/status`

```go
func (s *ProjectsService) GetPostgresUpgradeStatus(ctx context.Context, ref string, params *ProjectsGetPostgresUpgradeStatusParams) (*DatabaseUpgradeStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.TrackingID` | `string` | Não | Identificador de acompanhamento do upgrade de Postgres. |

**Retorno:** `(*DatabaseUpgradeStatusResponse, *Response, error)`. DatabaseUpgradeStatusResponse com progresso, etapa e eventuais erros.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DatabaseUpgradeStatus` | `*DatabaseUpgradeStatusResponseDatabaseUpgradeStatus` | Campo de configuração ou resposta referente a database upgrade status em database upgrade status. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
st, _, err := mgmt.Projects.GetPostgresUpgradeStatus(ctx, "proj_ref_exemplo", &supabase.ProjectsGetPostgresUpgradeStatusParams{TrackingID: "trk_exemplo_001"})
if err != nil {
	return err
}
fmt.Println(st.DatabaseUpgradeStatus.Status, st.DatabaseUpgradeStatus.Progress)
```

### Projects.GetProject

Busca os metadados completos, status, região e informações de banco de um projeto específico.

**Quando usar:** Verifique se o projeto está ACTIVE_HEALTHY e leia host/versão do Postgres.

**Rota da API:** `GET /v1/projects/{ref}`

```go
func (s *ProjectsService) GetProject(ctx context.Context, ref string) (*ProjectWithDatabaseResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ProjectWithDatabaseResponse, *Response, error)`. ProjectWithDatabaseResponse encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em project with database. |
| `Database` | `ProjectWithDatabaseResponseDatabase` | Campo de configuração ou resposta referente a database em project with database. |
| `ID` | `string` | Identificador único no contexto de project with database. |
| `Name` | `string` | Nome exibido em project with database. |
| `OrganizationID` | `string` | Campo de configuração ou resposta referente a organization identificador em project with database. |
| `OrganizationSlug` | `string` | Slug único da organização no Supabase. |
| `Ref` | `string` | Código único (project ref) do projeto Supabase. |
| `Region` | `string` | Código da região de nuvem em project with database. |
| `Status` | `string` | Estado operacional atual em project with database. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
proj, _, err := mgmt.Projects.GetProject(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(proj.Name, proj.Status)
```

### Projects.GetProjectClaimToken

Consulta detalhes do token de reivindicação atualmente ativo no projeto.

**Quando usar:** Verifique validade e alias do token gerado por CreateProjectClaimToken.

**Rota da API:** `GET /v1/projects/{ref}/claim-token`

```go
func (s *ProjectsService) GetProjectClaimToken(ctx context.Context, ref string) (*ProjectClaimTokenResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ProjectClaimTokenResponse, *Response, error)`. ProjectClaimTokenResponse com alias e expiração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em project claim token. |
| `CreatedBy` | `string` | Campo de configuração ou resposta referente a created by em project claim token. |
| `ExpiresAt` | `string` | Instante de expiração em project claim token. |
| `TokenAlias` | `string` | Campo de configuração ou resposta referente a token alias em project claim token. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
tok, _, err := mgmt.Projects.GetProjectClaimToken(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(tok.TokenAlias, tok.ExpiresAt)
```

### Projects.GetProjectDiskAutoscaleConfig

Consulta as regras de crescimento automático de disco (percentual, incremento mínimo e limite máximo em GB).

**Quando usar:** Confira o teto configurado para o autoscale de armazenamento.

**Rota da API:** `GET /v1/projects/{ref}/config/disk/autoscale`

```go
func (s *ProjectsService) GetProjectDiskAutoscaleConfig(ctx context.Context, ref string) (*DiskAutoscaleConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*DiskAutoscaleConfig, *Response, error)`. DiskAutoscaleConfig com GrowthPercent, MinIncrementGB e MaxSizeGB.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GrowthPercent` | `int64` | Campo de configuração ou resposta referente a growth percent em disk autoscale. |
| `MaxSizeGB` | `int64` | Campo de configuração ou resposta referente a max size gb em disk autoscale. |
| `MinIncrementGB` | `int64` | Campo de configuração ou resposta referente a min increment gb em disk autoscale. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
cfg, _, err := mgmt.Projects.GetProjectDiskAutoscaleConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.MaxSizeGB)
```

### Projects.GetProjectsByOrganization

Lista os projetos pertencentes a uma organização com busca, ordenação, status e paginação.

**Quando usar:** Filtre projetos de uma organização específica sem carregar toda a conta.

**Rota da API:** `GET /v1/organizations/{slug}/projects`

```go
func (s *ProjectsService) GetProjectsByOrganization(ctx context.Context, slug string, params *ProjectsGetProjectsByOrganizationParams) (*OrganizationProjectsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug único da organização. |
| `params.Offset` | `*int64` | Não | Deslocamento inicial de registros para paginação. |
| `params.Limit` | `*int64` | Não | Quantidade máxima de itens retornados por página. |
| `params.Search` | `string` | Não | Texto de busca aplicado aos resultados. |
| `params.Sort` | `string` | Não | Critério de ordenação da listagem. |
| `params.Statuses` | `string` | Não | Lista separada por vírgulas de status de projeto para filtro. |

**Retorno:** `(*OrganizationProjectsResponse, *Response, error)`. OrganizationProjectsResponse com paginação e lista de projetos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pagination` | `OrganizationProjectsResponsePagination` | Campo de configuração ou resposta referente a pagination em organization projects. |
| `Projects` | `[]OrganizationProjectsResponseProjectsItem` | Campo de configuração ou resposta referente a projects em organization projects. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
lim := int64(20)
res, _, err := mgmt.Projects.GetProjectsByOrganization(ctx, "minha-org", &supabase.ProjectsGetProjectsByOrganizationParams{
	Limit:    &lim,
	Statuses: "ACTIVE_HEALTHY",
})
if err != nil {
	return err
}
fmt.Println(len(res.Projects))
```

### Projects.GetServicesHealth

Verifica a saúde dos serviços do projeto (db, auth, rest, realtime, storage, pooler).

**Quando usar:** Use em probes de observabilidade ou após reinicializações e upgrades.

**Rota da API:** `GET /v1/projects/{ref}/health`

```go
func (s *ProjectsService) GetServicesHealth(ctx context.Context, ref string, params *ProjectsGetServicesHealthParams) ([]ServiceHealthResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Services` | `string` | Não | Lista de serviços do projeto a verificar na checagem de saúde. |
| `params.TimeoutMs` | `*int64` | Não | Tempo limite da checagem de saúde em milissegundos. |

**Retorno:** `([]ServiceHealthResponse, *Response, error)`. Slice de ServiceHealthResponse com status de cada componente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Error` | `string` | Detalhe de erro retornado em service health, quando houver. |
| `Healthy` | `bool` | Campo de configuração ou resposta referente a healthy em service health. |
| `Info` | `*ServiceHealthResponseInfo` | Campo de configuração ou resposta referente a info em service health. |
| `Name` | `string` | Nome exibido em service health. |
| `Status` | `string` | Estado operacional atual em service health. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
health, _, err := mgmt.Projects.GetServicesHealth(ctx, "proj_ref_exemplo", &supabase.ProjectsGetServicesHealthParams{Services: "db,auth,rest"})
if err != nil {
	return err
}
fmt.Println(len(health))
```

### Projects.ListAvailableRestoreVersions

Lista as versões de Postgres disponíveis ao restaurar um projeto pausado.

**Quando usar:** Consulte versões válidas antes de chamar Projects.RestoreProject.

**Rota da API:** `GET /v1/projects/{ref}/restore`

```go
func (s *ProjectsService) ListAvailableRestoreVersions(ctx context.Context, ref string) (*GetProjectAvailableRestoreVersionsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*GetProjectAvailableRestoreVersionsResponse, *Response, error)`. GetProjectAvailableRestoreVersionsResponse com AvailableVersions.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AvailableVersions` | `[]GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem` | Campo de configuração ou resposta referente a available versions em get project available restore versions. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.ListAvailableRestoreVersions(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.AvailableVersions))
```

### Projects.ListNetworkBans

Lista os endereços IPv4 atualmente banidos pelo fail2ban do projeto.

**Quando usar:** Diagnostique por que uma aplicação não consegue abrir conexão ao Postgres.

**Rota da API:** `POST /v1/projects/{ref}/network-bans/retrieve`

```go
func (s *ProjectsService) ListNetworkBans(ctx context.Context, ref string) (*NetworkBanResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*NetworkBanResponse, *Response, error)`. NetworkBanResponse com BannedIpv4Addresses.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BannedIpv4Addresses` | `[]string` | Campo de configuração ou resposta referente a banned ipv4 addresses em network ban. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.ListNetworkBans(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.BannedIpv4Addresses))
```

### Projects.ListNetworkBansEnriched

Lista endereços IPv4 banidos junto com a identificação de qual banco ou réplica foi afetado.

**Quando usar:** Use quando o projeto tiver réplicas de leitura e precisar saber onde o IP foi bloqueado.

**Rota da API:** `POST /v1/projects/{ref}/network-bans/retrieve/enriched`

```go
func (s *ProjectsService) ListNetworkBansEnriched(ctx context.Context, ref string) (*NetworkBanResponseEnriched, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*NetworkBanResponseEnriched, *Response, error)`. NetworkBanResponseEnriched com endereço, identificador e tipo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BannedIpv4Addresses` | `[]NetworkBanResponseEnrichedBannedIpv4AddressesItem` | Campo de configuração ou resposta referente a banned ipv4 addresses em network ban response enriched. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.ListNetworkBansEnriched(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.BannedIpv4Addresses))
```

### Projects.ListProjects

Lista todos os projetos Supabase acessíveis pela conta autenticada.

**Quando usar:** Descubra os project refs e regiões de toda a conta.

**Rota da API:** `GET /v1/projects`

```go
func (s *ProjectsService) ListProjects(ctx context.Context) ([]ProjectWithDatabaseResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `([]ProjectWithDatabaseResponse, *Response, error)`. Slice de ProjectWithDatabaseResponse.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em project with database. |
| `Database` | `ProjectWithDatabaseResponseDatabase` | Campo de configuração ou resposta referente a database em project with database. |
| `ID` | `string` | Identificador único no contexto de project with database. |
| `Name` | `string` | Nome exibido em project with database. |
| `OrganizationID` | `string` | Campo de configuração ou resposta referente a organization identificador em project with database. |
| `OrganizationSlug` | `string` | Slug único da organização no Supabase. |
| `Ref` | `string` | Código único (project ref) do projeto Supabase. |
| `Region` | `string` | Código da região de nuvem em project with database. |
| `Status` | `string` | Estado operacional atual em project with database. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
projs, _, err := mgmt.Projects.ListProjects(ctx)
if err != nil {
	return err
}
fmt.Println(len(projs))
```

### Projects.ModifyDatabaseDisk

Altera tipo, tamanho em GB, IOPS ou throughput do disco do banco (pode impactar cobrança).

**Quando usar:** Amplie armazenamento ou desempenho de I/O conforme o crescimento do banco.

**Rota da API:** `POST /v1/projects/{ref}/config/disk`

```go
func (s *ProjectsService) ModifyDatabaseDisk(ctx context.Context, ref string, body DiskRequestBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Attributes.IOPS` | `*int64` | Não | Operações de entrada e saída por segundo (IOPS) do disco. |
| `body.Attributes.SizeGB` | `*int64` | Não | Tamanho provisionado do disco em gigabytes. |
| `body.Attributes.ThroughputMibps` | `*int64` | Não | Taxa de transferência do disco em MiB/s. |
| `body.Attributes.Type` | `*string` | Não | Tipo ou categoria classificada em disk request body attributes. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a solicitação de alteração de disco.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
size := int64(50)
tp := "gp3"
if _, err := mgmt.Projects.ModifyDatabaseDisk(ctx, "proj_ref_exemplo", supabase.DiskRequestBody{
	Attributes: supabase.DiskRequestBodyAttributes{Type: &tp, SizeGB: &size},
}); err != nil {
	return err
}
```

### Projects.PatchNetworkRestrictions

Adiciona ou remove CIDRs específicos das restrições de rede sem substituir a lista inteira.

**Quando usar:** Inclua o IP de um novo servidor ou revogue um IP antigo com segurança.

**Rota da API:** `PATCH /v1/projects/{ref}/network-restrictions`

```go
func (s *ProjectsService) PatchNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsPatchRequest) (*NetworkRestrictionsV2Response, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Add.DBAllowedCIDRS` | `[]string` | Não | Lista de faixas IPv4 CIDR autorizadas a acessar o banco. |
| `body.Add.DBAllowedCIDRSV6` | `[]string` | Não | Lista de faixas IPv6 CIDR autorizadas a acessar o banco. |
| `body.Remove.DBAllowedCIDRS` | `[]string` | Não | Lista de faixas IPv4 CIDR autorizadas a acessar o banco. |
| `body.Remove.DBAllowedCIDRSV6` | `[]string` | Não | Lista de faixas IPv6 CIDR autorizadas a acessar o banco. |

**Retorno:** `(*NetworkRestrictionsV2Response, *Response, error)`. NetworkRestrictionsV2Response atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AppliedAt` | `string` | Campo de configuração ou resposta referente a applied at em network restrictions v2. |
| `Config` | `NetworkRestrictionsV2ResponseConfig` | Campo de configuração ou resposta referente a config em network restrictions v2. |
| `Entitlement` | `string` | Campo de configuração ou resposta referente a entitlement em network restrictions v2. |
| `OldConfig` | `*NetworkRestrictionsV2ResponseOldConfig` | Campo de configuração ou resposta referente a old config em network restrictions v2. |
| `Status` | `string` | Estado operacional atual em network restrictions v2. |
| `UpdatedAt` | `string` | Data e hora da última atualização em network restrictions v2. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.PatchNetworkRestrictions(ctx, "proj_ref_exemplo", supabase.NetworkRestrictionsPatchRequest{
	Add: &supabase.NetworkRestrictionsPatchRequestAdd{DBAllowedCIDRS: []string{"198.51.100.0/24"}},
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Projects.PauseProject

Pausa o projeto desligando banco e APIs até nova restauração. Operação disruptiva sem retry automático.

**Quando usar:** Suspenda projetos inativos para economizar recursos, ciente de que o serviço ficará fora do ar.

**Rota da API:** `POST /v1/projects/{ref}/pause`

```go
func (s *ProjectsService) PauseProject(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o início da pausa.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Projects.PauseProject(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Projects.RestartProject

Reinicia os serviços do projeto (causa breve indisponibilidade nas conexões ativas).

**Quando usar:** Aplique alterações de configuração ou recupere serviços travados.

**Rota da API:** `POST /v1/projects/{ref}/restart`

```go
func (s *ProjectsService) RestartProject(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o reinício.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Projects.RestartProject(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Projects.RestoreProject

Reativa um projeto previamente pausado trazendo banco e serviços de volta ao ar.

**Quando usar:** Retome a operação de um projeto pausado.

**Rota da API:** `POST /v1/projects/{ref}/restore`

```go
func (s *ProjectsService) RestoreProject(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o início da restauração.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Projects.RestoreProject(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Projects.ReviewNetworkRestrictions

Aprova ("apply") ou rejeita ("reject") uma alteração pendente de restrições de rede.

**Quando usar:** Conclua o fluxo de revisão de firewall usando o PendingRequestedAt retornado por GetNetworkRestrictions.

**Rota da API:** `POST /v1/projects/{ref}/network-restrictions/review`

```go
func (s *ProjectsService) ReviewNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsReviewRequest) (*NetworkRestrictionsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Action` | `string` | Sim | Campo de configuração ou resposta referente a action em network restrictions review. |
| `body.RequestedAt` | `string` | Sim | Campo de configuração ou resposta referente a requested at em network restrictions review. |

**Retorno:** `(*NetworkRestrictionsResponse, *Response, error)`. NetworkRestrictionsResponse após a decisão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AppliedAt` | `string` | Campo de configuração ou resposta referente a applied at em network restrictions. |
| `Config` | `NetworkRestrictionsResponseConfig` | Campo de configuração ou resposta referente a config em network restrictions. |
| `Entitlement` | `string` | Campo de configuração ou resposta referente a entitlement em network restrictions. |
| `OldConfig` | `*NetworkRestrictionsResponseOldConfig` | Campo de configuração ou resposta referente a old config em network restrictions. |
| `PendingConfig` | `*NetworkRestrictionsResponsePendingConfig` | Campo de configuração ou resposta referente a pending config em network restrictions. |
| `PendingRequestedAt` | `string` | Campo de configuração ou resposta referente a pending requested at em network restrictions. |
| `Status` | `string` | Estado operacional atual em network restrictions. |
| `UpdatedAt` | `string` | Data e hora da última atualização em network restrictions. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.ReviewNetworkRestrictions(ctx, "proj_ref_exemplo", supabase.NetworkRestrictionsReviewRequest{
	Action:      "apply",
	RequestedAt: "2026-01-01T12:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Projects.UpdateNetworkRestrictions

Substitui a lista completa de CIDRs permitidos para acesso ao banco do projeto.

**Quando usar:** Aplique uma política de firewall completa declarada como código (IaC).

**Rota da API:** `POST /v1/projects/{ref}/network-restrictions/apply`

```go
func (s *ProjectsService) UpdateNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsRequest) (*NetworkRestrictionsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.DBAllowedCIDRS` | `[]string` | Não | Lista de faixas IPv4 CIDR autorizadas a acessar o banco. |
| `body.DBAllowedCIDRSV6` | `[]string` | Não | Lista de faixas IPv6 CIDR autorizadas a acessar o banco. |

**Retorno:** `(*NetworkRestrictionsResponse, *Response, error)`. NetworkRestrictionsResponse com o status da aplicação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AppliedAt` | `string` | Campo de configuração ou resposta referente a applied at em network restrictions. |
| `Config` | `NetworkRestrictionsResponseConfig` | Campo de configuração ou resposta referente a config em network restrictions. |
| `Entitlement` | `string` | Campo de configuração ou resposta referente a entitlement em network restrictions. |
| `OldConfig` | `*NetworkRestrictionsResponseOldConfig` | Campo de configuração ou resposta referente a old config em network restrictions. |
| `PendingConfig` | `*NetworkRestrictionsResponsePendingConfig` | Campo de configuração ou resposta referente a pending config em network restrictions. |
| `PendingRequestedAt` | `string` | Campo de configuração ou resposta referente a pending requested at em network restrictions. |
| `Status` | `string` | Estado operacional atual em network restrictions. |
| `UpdatedAt` | `string` | Data e hora da última atualização em network restrictions. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.UpdateNetworkRestrictions(ctx, "proj_ref_exemplo", supabase.NetworkRestrictionsRequest{
	DBAllowedCIDRS: []string{"198.51.100.0/24"},
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Projects.UpdateProject

Renomeia um projeto existente na conta Supabase.

**Quando usar:** Padronize o nome exibido do projeto no painel.

**Rota da API:** `PATCH /v1/projects/{ref}`

```go
func (s *ProjectsService) UpdateProject(ctx context.Context, ref string, body UpdateProjectBody) (*ProjectRefResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Name` | `string` | Sim | Nome exibido em update project. |

**Retorno:** `(*ProjectRefResponse, *Response, error)`. ProjectRefResponse com o novo nome.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador único no contexto de project ref. |
| `Name` | `string` | Nome exibido em project ref. |
| `Ref` | `string` | Código único (project ref) do projeto Supabase. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.UpdateProject(ctx, "proj_ref_exemplo", supabase.UpdateProjectBody{Name: "app-producao-v2"})
if err != nil {
	return err
}
fmt.Println(res.Name)
```

### Projects.UpgradePostgresVersion

Inicia a atualização da versão do Postgres do projeto (causa indisponibilidade durante a migração).

**Quando usar:** Execute somente após confirmar elegibilidade em GetPostgresUpgradeEligibility e fazer backup.

**Rota da API:** `POST /v1/projects/{ref}/upgrade`

```go
func (s *ProjectsService) UpgradePostgresVersion(ctx context.Context, ref string, body UpgradeDatabaseBody) (*ProjectUpgradeInitiateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.ReleaseChannel` | `*string` | Não | Campo de configuração ou resposta referente a release channel em upgrade database. |
| `body.TargetVersion` | `string` | Sim | Campo de configuração ou resposta referente a target version em upgrade database. |

**Retorno:** `(*ProjectUpgradeInitiateResponse, *Response, error)`. ProjectUpgradeInitiateResponse contendo o TrackingID para acompanhamento.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TrackingID` | `string` | Identificador de acompanhamento do upgrade de Postgres. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
res, _, err := mgmt.Projects.UpgradePostgresVersion(ctx, "proj_ref_exemplo", supabase.UpgradeDatabaseBody{TargetVersion: "17"})
if err != nil {
	return err
}
fmt.Println(res.TrackingID)
```

