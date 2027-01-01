# Database (Supabase SDK para Go)

Consultas SQL, migrações, backups físicos e PITR, configuração do Postgres/Supavisor, acesso JIT, réplicas de leitura, SSL e snippets.

### Database.AcceptInviteExternalJITAccess

Aceita um convite de acesso temporário JIT (Just-In-Time) ao banco de dados para um usuário externo.

**Quando usar:** Conclua o vínculo de acesso temporário usando o token recebido no convite.

**Rota da API:** `POST /v1/projects/{ref}/database/jit/invite/accept`

```go
func (s *DatabaseService) AcceptInviteExternalJITAccess(ctx context.Context, ref string, body AcceptInviteExternalUserJITAccessBody) (*JITAccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Email` | `string` | Sim | Endereço de e-mail utilizado em accept invite external user jitaccess. |
| `body.Token` | `Secret` | Sim | Token sensível protegido em Secret. |

**Retorno:** `(*JITAccessResponse, *Response, error)`. JITAccessResponse com os papéis ativados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `UserID` | `string` | Identificador único do usuário. |
| `UserRoles` | `[]JITAccessResponseUserRolesItem` | Papéis Postgres concedidos ao usuário no acesso JIT. |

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
res, _, err := mgmt.Database.AcceptInviteExternalJITAccess(ctx, "proj_ref_exemplo", supabase.AcceptInviteExternalUserJITAccessBody{
	Email: "auditor@example.com",
	Token: supabase.NewSecret("tok_convite_exemplo"),
})
if err != nil {
	return err
}
fmt.Println(len(res.UserRoles))
```

### Database.ApplyMigration

Executa e registra uma nova migração SQL no histórico do banco de dados do projeto.

**Quando usar:** Aplique alterações de esquema controladas por versão via CI/CD.

**Rota da API:** `POST /v1/projects/{ref}/database/migrations`

```go
func (s *DatabaseService) ApplyMigration(ctx context.Context, ref string, body CreateMigrationBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Name` | `*string` | Não | Nome exibido em create migration. |
| `body.Query` | `string` | Sim | Instrução SQL enviada ao banco de dados. |
| `body.Rollback` | `*string` | Não | Campo de configuração ou resposta referente a rollback em create migration. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a aplicação da migração.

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
name := "create_orders"
if _, err := mgmt.Database.ApplyMigration(ctx, "proj_ref_exemplo", supabase.CreateMigrationBody{
	Name:  &name,
	Query: "create table if not exists public.orders (id bigint primary key);",
}); err != nil {
	return err
}
```

### Database.AuthorizeJITAccess

Autoriza uma sessão temporária JIT vinculando o usuário autenticado a um papel do Postgres.

**Quando usar:** Solicite credenciais efêmeras de banco para manutenção ou auditoria sem manter senhas fixas.

**Rota da API:** `POST /v1/projects/{ref}/database/jit`

```go
func (s *DatabaseService) AuthorizeJITAccess(ctx context.Context, ref string, body AuthorizeJITAccessBody) (*JITAuthorizeAccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Rhost` | `json.RawMessage` | Sim | Campo de configuração ou resposta referente a rhost em authorize jitaccess. |
| `body.Role` | `string` | Sim | Nome do papel Postgres ou função na organização. |

**Retorno:** `(*JITAuthorizeAccessResponse, *Response, error)`. JITAuthorizeAccessResponse confirmando o papel autorizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Act` | `string` | Campo de configuração ou resposta referente a act em jitauthorize access. |
| `UserID` | `string` | Identificador único do usuário. |
| `UserRole` | `JITAuthorizeAccessResponseUserRole` | Campo de configuração ou resposta referente a user role em jitauthorize access. |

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
res, _, err := mgmt.Database.AuthorizeJITAccess(ctx, "proj_ref_exemplo", supabase.AuthorizeJITAccessBody{
	Rhost: json.RawMessage(`"198.51.100.10"`),
	Role:  "postgres",
})
if err != nil {
	return err
}
fmt.Println(res.UserRole.Role)
```

### Database.CreateLoginRole

Cria um papel temporário de acesso ao Postgres com senha efêmera para uso da CLI.

**Quando usar:** Gere acesso de curta duração (somente leitura ou completo) para automações ou inspeções.

**Rota da API:** `POST /v1/projects/{ref}/cli/login-role`

```go
func (s *DatabaseService) CreateLoginRole(ctx context.Context, ref string, body CreateRoleBody) (*CreateRoleResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.ReadOnly` | `bool` | Sim | Campo de configuração ou resposta referente a read only em create role. |

**Retorno:** `(*CreateRoleResponse, *Response, error)`. CreateRoleResponse contendo o papel criado e a senha em Secret.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Password` | `Secret` | Senha protegida em Secret. |
| `Role` | `string` | Nome do papel Postgres ou função na organização. |
| `TTLSeconds` | `int64` | Campo de configuração ou resposta referente a ttl seconds em create role. |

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
res, _, err := mgmt.Database.CreateLoginRole(ctx, "proj_ref_exemplo", supabase.CreateRoleBody{ReadOnly: true})
if err != nil {
	return err
}
fmt.Println(res.Role, res.TTLSeconds)
```

### Database.CreateRestorePoint

Cria um ponto nomeado de restauração no banco Postgres do projeto.

**Quando usar:** Marque um ponto seguro antes de rodar migrações complexas ou cargas em massa.

**Rota da API:** `POST /v1/projects/{ref}/database/backups/restore-point`

```go
func (s *DatabaseService) CreateRestorePoint(ctx context.Context, ref string, body RestorePointPostBody) (*RestorePointResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Name` | `string` | Sim | Nome exibido em restore point post. |

**Retorno:** `(*RestorePointResponse, *Response, error)`. RestorePointResponse com nome e status do ponto criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CompletedOn` | `string` | Campo de configuração ou resposta referente a completed on em restore point. |
| `Name` | `string` | Nome exibido em restore point. |
| `Status` | `string` | Estado operacional atual em restore point. |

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
res, _, err := mgmt.Database.CreateRestorePoint(ctx, "proj_ref_exemplo", supabase.RestorePointPostBody{Name: "antes-migracao-v2"})
if err != nil {
	return err
}
fmt.Println(res.Name, res.Status)
```

### Database.DeleteInviteExternalJITAccess

Cancela um convite pendente de acesso JIT para usuário externo.

**Quando usar:** Revogue um convite de banco antes que seja aceito.

**Rota da API:** `DELETE /v1/projects/{ref}/database/jit/invite/{invite_id}`

```go
func (s *DatabaseService) DeleteInviteExternalJITAccess(ctx context.Context, ref string, inviteID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `inviteID` | `string` | Sim | Identificador do convite JIT. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a remoção do convite.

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
if _, err := mgmt.Database.DeleteInviteExternalJITAccess(ctx, "proj_ref_exemplo", "inv_exemplo_001"); err != nil {
	return err
}
```

### Database.DeleteJITAccess

Remove o mapeamento de acesso JIT de um usuário específico no projeto.

**Quando usar:** Encerre a permissão de banco de um operador ou consultor.

**Rota da API:** `DELETE /v1/projects/{ref}/database/jit/{user_id}`

```go
func (s *DatabaseService) DeleteJITAccess(ctx context.Context, ref string, userID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `userID` | `string` | Sim | Identificador do usuário cujo acesso JIT será revogado. |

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
if _, err := mgmt.Database.DeleteJITAccess(ctx, "proj_ref_exemplo", "user_exemplo_001"); err != nil {
	return err
}
```

### Database.DeleteLoginRoles

Exclui todos os papéis temporários de acesso CLI existentes no banco do projeto.

**Quando usar:** Limpe credenciais efêmeras criadas por CreateLoginRole ao concluir a manutenção.

**Rota da API:** `DELETE /v1/projects/{ref}/cli/login-role`

```go
func (s *DatabaseService) DeleteLoginRoles(ctx context.Context, ref string) (*DeleteRolesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*DeleteRolesResponse, *Response, error)`. DeleteRolesResponse confirmando a limpeza.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em delete roles. |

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
res, _, err := mgmt.Database.DeleteLoginRoles(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
_ = res
```

### Database.DisableReadonlyModeTemporarily

Desativa temporariamente por 15 minutos o modo somente leitura ativado por limite de disco.

**Quando usar:** Libere espaço apagando dados ou tabelas quando o banco entrar em proteção read-only.

**Rota da API:** `POST /v1/projects/{ref}/readonly/temporary-disable`

```go
func (s *DatabaseService) DisableReadonlyModeTemporarily(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a liberação temporária de escrita.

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
if _, err := mgmt.Database.DisableReadonlyModeTemporarily(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Database.EnableDatabaseWebhook

Habilita a extensão e infraestrutura de Database Webhooks (pg_net) no projeto.

**Quando usar:** Ative gatilhos HTTP disparados por alterações em tabelas Postgres.

**Rota da API:** `POST /v1/projects/{ref}/database/webhooks/enable`

```go
func (s *DatabaseService) EnableDatabaseWebhook(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a ativação.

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
if _, err := mgmt.Database.EnableDatabaseWebhook(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### Database.GenerateTypescriptTypes

Gera definições TypeScript a partir do esquema atual do banco Postgres.

**Quando usar:** Automatize a atualização de tipos TypeScript do frontend após rodar migrações.

**Rota da API:** `GET /v1/projects/{ref}/types/typescript`

```go
func (s *DatabaseService) GenerateTypescriptTypes(ctx context.Context, ref string, params *DatabaseGenerateTypescriptTypesParams) (*TypescriptResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.IncludedSchemas` | `string` | Não | Lista de schemas Postgres separados por vírgula incluídos na operação. |

**Retorno:** `(*TypescriptResponse, *Response, error)`. TypescriptResponse contendo o código TypeScript gerado em Types.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Types` | `string` | Campo de configuração ou resposta referente a types em typescript. |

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
res, _, err := mgmt.Database.GenerateTypescriptTypes(ctx, "proj_ref_exemplo", &supabase.DatabaseGenerateTypescriptTypesParams{IncludedSchemas: "public"})
if err != nil {
	return err
}
fmt.Println(len(res.Types))
```

### Database.GetBackupSchedule

Consulta o horário diário UTC configurado para backups automáticos do projeto.

**Quando usar:** Verifique a janela atual de backup antes de agendar rotinas pesadas.

**Rota da API:** `GET /v1/projects/{ref}/database/backups/schedule`

```go
func (s *DatabaseService) GetBackupSchedule(ctx context.Context, ref string) (*BackupScheduleResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*BackupScheduleResponse, *Response, error)`. BackupScheduleResponse com a programação vigente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ScheduleFor` | `string` | Horário diário UTC (HH:MM:SS) dos backups automáticos. |
| `UpdatedAt` | `string` | Data e hora da última atualização em backup schedule. |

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
res, _, err := mgmt.Database.GetBackupSchedule(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.ScheduleFor)
```

### Database.GetDatabaseMetadata

Lista os bancos e schemas existentes na instância Postgres do projeto.

**Quando usar:** Inspecione rapidamente quais schemas estão disponíveis antes de gerar tipos ou OpenAPI.

**Rota da API:** `GET /v1/projects/{ref}/database/context`

```go
func (s *DatabaseService) GetDatabaseMetadata(ctx context.Context, ref string) (*GetProjectDBMetadataResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*GetProjectDBMetadataResponse, *Response, error)`. GetProjectDBMetadataResponse com bancos e seus schemas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Databases` | `[]GetProjectDBMetadataResponseDatabasesItem` | Campo de configuração ou resposta referente a databases em get project dbmetadata. |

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
meta, _, err := mgmt.Database.GetDatabaseMetadata(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(meta.Databases))
```

### Database.GetDatabaseOpenapi

Obtém a especificação OpenAPI gerada pelo PostgREST para o schema informado.

**Quando usar:** Integre ferramentas de documentação ou geradores de cliente com o contrato REST do banco.

**Rota da API:** `GET /v1/projects/{ref}/database/openapi`

```go
func (s *DatabaseService) GetDatabaseOpenapi(ctx context.Context, ref string, params *DatabaseGetDatabaseOpenapiParams) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Schema` | `string` | Não | Nome do schema Postgres consultado. |

**Retorno:** `(json.RawMessage, *Response, error)`. Documento OpenAPI em json.RawMessage.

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
spec, _, err := mgmt.Database.GetDatabaseOpenapi(ctx, "proj_ref_exemplo", &supabase.DatabaseGetDatabaseOpenapiParams{Schema: "public"})
if err != nil {
	return err
}
fmt.Println(len(spec))
```

### Database.GetJITAccess

Consulta os mapeamentos de papéis JIT atribuídos ao usuário autenticado.

**Quando usar:** Verifique quais papéis Postgres podem ser assumidos via AuthorizeJITAccess.

**Rota da API:** `GET /v1/projects/{ref}/database/jit`

```go
func (s *DatabaseService) GetJITAccess(ctx context.Context, ref string) (*JITAccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*JITAccessResponse, *Response, error)`. JITAccessResponse com os papéis do usuário.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `UserID` | `string` | Identificador único do usuário. |
| `UserRoles` | `[]JITAccessResponseUserRolesItem` | Papéis Postgres concedidos ao usuário no acesso JIT. |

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
res, _, err := mgmt.Database.GetJITAccess(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.UserRoles))
```

### Database.GetJITAccessConfig

Verifica se o recurso de acesso temporário JIT está habilitado no projeto.

**Quando usar:** Confirme o estado do JIT antes de criar mapeamentos ou convites externos.

**Rota da API:** `GET /v1/projects/{ref}/jit-access`

```go
func (s *DatabaseService) GetJITAccessConfig(ctx context.Context, ref string) (*JitAccessConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*JitAccessConfigResponse, *Response, error)`. JitAccessConfigResponse indicando o estado atual.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `State` | `string` | Valor de estado em jit access config. |
| `AppliedSuccessfully` | `*bool` | Campo de configuração ou resposta referente a applied successfully em jit access config. |
| `UnavailableReason` | `string` | Campo de configuração ou resposta referente a unavailable reason em jit access config. |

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
cfg, _, err := mgmt.Database.GetJITAccessConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.State, cfg.AppliedSuccessfully)
```

### Database.GetMigration

Consulta os comandos SQL, rollback e autor de uma migração específica no histórico.

**Quando usar:** Revise o conteúdo exato de uma versão já aplicada no banco.

**Rota da API:** `GET /v1/projects/{ref}/database/migrations/{version}`

```go
func (s *DatabaseService) GetMigration(ctx context.Context, ref string, version string) (*GetMigrationResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `version` | `string` | Sim | Versão da migração (ex.: "20260101000000"). |

**Retorno:** `(*GetMigrationResponse, *Response, error)`. GetMigrationResponse com Statements e Rollback.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedBy` | `string` | Campo de configuração ou resposta referente a created by em get migration. |
| `IdempotencyKey` | `string` | Campo de configuração ou resposta referente a idempotency key em get migration. |
| `Name` | `string` | Nome exibido em get migration. |
| `Rollback` | `[]string` | Campo de configuração ou resposta referente a rollback em get migration. |
| `Statements` | `[]string` | Campo de configuração ou resposta referente a statements em get migration. |
| `Version` | `string` | Identificador de versão em get migration. |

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
mig, _, err := mgmt.Database.GetMigration(ctx, "proj_ref_exemplo", "20260101000000")
if err != nil {
	return err
}
fmt.Println(mig.Name, len(mig.Statements))
```

### Database.GetPoolerConfig

Consulta a configuração do gerenciador de conexões Supavisor (host, porta, modo e connection string em Secret).

**Quando usar:** Obtenha os parâmetros de conexão em transaction ou session mode para suas aplicações.

**Rota da API:** `GET /v1/projects/{ref}/config/database/pooler`

```go
func (s *DatabaseService) GetPoolerConfig(ctx context.Context, ref string) ([]SupavisorConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `([]SupavisorConfigResponse, *Response, error)`. Slice de SupavisorConfigResponse para cada pool configurado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectionString` | `string` | Campo de configuração ou resposta referente a connection string em supavisor config. |
| `ConnectionString2` | `Secret` | Campo de configuração ou resposta referente a connection string2 em supavisor config. |
| `DatabaseType` | `string` | Campo de configuração ou resposta referente a database type em supavisor config. |
| `DBHost` | `string` | Campo de configuração ou resposta referente a do banco host em supavisor config. |
| `DBName` | `string` | Campo de configuração ou resposta referente a do banco name em supavisor config. |
| `DBPort` | `int64` | Campo de configuração ou resposta referente a do banco port em supavisor config. |
| `DBUser` | `string` | Campo de configuração ou resposta referente a do banco user em supavisor config. |
| `DefaultPoolSize` | `int64` | Tamanho padrão de conexões no pooler Supavisor. |
| `Identifier` | `string` | Campo de configuração ou resposta referente a identifier em supavisor config. |
| `IsUsingScramAuth` | `bool` | Campo de configuração ou resposta referente a is using scram auth em supavisor config. |
| `MaxClientConn` | `int64` | Número máximo de conexões de clientes aceitas pelo pooler. |
| `PoolMode` | `string` | Modo de operação do pooler ("transaction" ou "session"). |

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
pools, _, err := mgmt.Database.GetPoolerConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(pools))
```

### Database.GetPostgresConfig

Lê os parâmetros ajustáveis do servidor Postgres (memória, conexões, autovacuum e timeouts).

**Quando usar:** Audite a configuração atual do Postgres antes de aplicar tuning.

**Rota da API:** `GET /v1/projects/{ref}/config/database/postgres`

```go
func (s *DatabaseService) GetPostgresConfig(ctx context.Context, ref string) (*PostgresConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*PostgresConfigResponse, *Response, error)`. PostgresConfigResponse com os parâmetros vigentes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AutovacuumMaxWorkers` | `int64` | Campo de configuração ou resposta referente a autovacuum max workers em postgres config. |
| `AutovacuumWorkMem` | `string` | Campo de configuração ou resposta referente a autovacuum work mem em postgres config. |
| `CheckpointTimeout` | `string` | Campo de configuração ou resposta referente a checkpoint timeout em postgres config. |
| `CronLogStatement` | `bool` | Campo de configuração ou resposta referente a cron log statement em postgres config. |
| `EffectiveCacheSize` | `string` | Campo de configuração ou resposta referente a effective cache size em postgres config. |
| `HotStandbyFeedback` | `bool` | Campo de configuração ou resposta referente a hot standby feedback em postgres config. |
| `LogAutovacuumMinDuration` | `string` | Campo de configuração ou resposta referente a log autovacuum min duration em postgres config. |
| `LogCheckpoints` | `bool` | Campo de configuração ou resposta referente a log checkpoints em postgres config. |
| `LogConnections` | `bool` | Campo de configuração ou resposta referente a log connections em postgres config. |
| `LogDisconnections` | `bool` | Campo de configuração ou resposta referente a log disconnections em postgres config. |
| `LogDuration` | `bool` | Campo de configuração ou resposta referente a log duration em postgres config. |
| `LogLockWaits` | `bool` | Campo de configuração ou resposta referente a log lock waits em postgres config. |
| `LogRecoveryConflictWaits` | `bool` | Campo de configuração ou resposta referente a log recovery conflict waits em postgres config. |
| `LogReplicationCommands` | `bool` | Campo de configuração ou resposta referente a log replication commands em postgres config. |
| `LogStartupProgressInterval` | `string` | Campo de configuração ou resposta referente a log startup progress interval em postgres config. |
| `LogTempFiles` | `string` | Campo de configuração ou resposta referente a log temp files em postgres config. |
| `LogicalDecodingWorkMem` | `string` | Campo de configuração ou resposta referente a logical decoding work mem em postgres config. |
| `MaintenanceWorkMem` | `string` | Campo de configuração ou resposta referente a maintenance work mem em postgres config. |
| `MaxConnections` | `int64` | Campo de configuração ou resposta referente a max connections em postgres config. |
| `MaxLocksPerTransaction` | `int64` | Campo de configuração ou resposta referente a max locks per transaction em postgres config. |
| `MaxLogicalReplicationWorkers` | `int64` | Campo de configuração ou resposta referente a max logical replication workers em postgres config. |
| `MaxParallelMaintenanceWorkers` | `int64` | Campo de configuração ou resposta referente a max parallel maintenance workers em postgres config. |
| `MaxParallelWorkers` | `int64` | Campo de configuração ou resposta referente a max parallel workers em postgres config. |
| `MaxParallelWorkersPerGather` | `int64` | Campo de configuração ou resposta referente a max parallel workers per gather em postgres config. |
| `MaxReplicationSlots` | `int64` | Campo de configuração ou resposta referente a max replication slots em postgres config. |
| `MaxSlotWalKeepSize` | `string` | Campo de configuração ou resposta referente a max slot wal keep size em postgres config. |
| `MaxStandbyArchiveDelay` | `string` | Campo de configuração ou resposta referente a max standby archive delay em postgres config. |
| `MaxStandbyStreamingDelay` | `string` | Campo de configuração ou resposta referente a max standby streaming delay em postgres config. |
| `MaxSyncWorkersPerSubscription` | `int64` | Campo de configuração ou resposta referente a max sync workers per subscription em postgres config. |
| `MaxWalSenders` | `int64` | Campo de configuração ou resposta referente a max wal senders em postgres config. |
| `MaxWalSize` | `string` | Campo de configuração ou resposta referente a max wal size em postgres config. |
| `MaxWorkerProcesses` | `int64` | Campo de configuração ou resposta referente a max worker processes em postgres config. |
| `PGNetBatchSize` | `int64` | Campo de configuração ou resposta referente a pg net batch size em postgres config. |
| `PGStatStatementsMax` | `int64` | Campo de configuração ou resposta referente a pg stat statements max em postgres config. |
| `SessionReplicationRole` | `string` | Campo de configuração ou resposta referente a session replication role em postgres config. |
| `SharedBuffers` | `string` | Campo de configuração ou resposta referente a shared buffers em postgres config. |
| `StatementTimeout` | `string` | Campo de configuração ou resposta referente a statement timeout em postgres config. |
| `TrackActivityQuerySize` | `string` | Campo de configuração ou resposta referente a track activity query size em postgres config. |
| `TrackCommitTimestamp` | `bool` | Campo de configuração ou resposta referente a track commit timestamp em postgres config. |
| `WalKeepSize` | `string` | Campo de configuração ou resposta referente a wal keep size em postgres config. |
| `WalSenderTimeout` | `string` | Campo de configuração ou resposta referente a wal sender timeout em postgres config. |
| `WorkMem` | `string` | Campo de configuração ou resposta referente a work mem em postgres config. |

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
cfg, _, err := mgmt.Database.GetPostgresConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.MaxConnections)
```

### Database.GetProjectPgbouncerConfig

Consulta a configuração legada de PgBouncer do projeto.

**Quando usar:** Use em projetos que ainda utilizam PgBouncer; projetos novos usam Database.GetPoolerConfig.

**Rota da API:** `GET /v1/projects/{ref}/config/database/pgbouncer`

```go
func (s *DatabaseService) GetProjectPgbouncerConfig(ctx context.Context, ref string) (*PgbouncerConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*PgbouncerConfigResponse, *Response, error)`. PgbouncerConfigResponse com modo de pool e limites.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ConnectionString` | `Secret` | Campo de configuração ou resposta referente a connection string em pgbouncer config. |
| `DefaultPoolSize` | `int64` | Tamanho padrão de conexões no pooler Supavisor. |
| `IgnoreStartupParameters` | `string` | Campo de configuração ou resposta referente a ignore startup parameters em pgbouncer config. |
| `MaxClientConn` | `int64` | Número máximo de conexões de clientes aceitas pelo pooler. |
| `PoolMode` | `string` | Modo de operação do pooler ("transaction" ou "session"). |
| `QueryWaitTimeout` | `int64` | Campo de configuração ou resposta referente a query wait timeout em pgbouncer config. |
| `ReservePoolSize` | `int64` | Campo de configuração ou resposta referente a reserve pool size em pgbouncer config. |
| `ServerIdleTimeout` | `int64` | Campo de configuração ou resposta referente a server idle timeout em pgbouncer config. |
| `ServerLifetime` | `int64` | Campo de configuração ou resposta referente a server lifetime em pgbouncer config. |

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
cfg, _, err := mgmt.Database.GetProjectPgbouncerConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.PoolMode)
```

### Database.GetReadonlyModeStatus

Verifica se o banco está em modo somente leitura e se há override temporário ativo.

**Quando usar:** Monitore saúde de disco e bloqueios automáticos de escrita.

**Rota da API:** `GET /v1/projects/{ref}/readonly`

```go
func (s *DatabaseService) GetReadonlyModeStatus(ctx context.Context, ref string) (*ReadOnlyStatusResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ReadOnlyStatusResponse, *Response, error)`. ReadOnlyStatusResponse com Enabled e OverrideEnabled.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Indica se o recurso está habilitado em read only status. |
| `OverrideActiveUntil` | `string` | Campo de configuração ou resposta referente a override active until em read only status. |
| `OverrideEnabled` | `bool` | Campo de configuração ou resposta referente a override enabled em read only status. |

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
st, _, err := mgmt.Database.GetReadonlyModeStatus(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(st.Enabled, st.OverrideEnabled)
```

### Database.GetRestorePoint

Consulta o estado de um ponto de restauração nomeado do banco.

**Quando usar:** Confirme se o restore point criado está concluído antes de prosseguir com mudanças arriscadas.

**Rota da API:** `GET /v1/projects/{ref}/database/backups/restore-point`

```go
func (s *DatabaseService) GetRestorePoint(ctx context.Context, ref string, params *DatabaseGetRestorePointParams) (*RestorePointResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Name` | `string` | Não | Nome exibido em database get restore point. |

**Retorno:** `(*RestorePointResponse, *Response, error)`. RestorePointResponse com status e timestamp.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CompletedOn` | `string` | Campo de configuração ou resposta referente a completed on em restore point. |
| `Name` | `string` | Nome exibido em restore point. |
| `Status` | `string` | Estado operacional atual em restore point. |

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
rp, _, err := mgmt.Database.GetRestorePoint(ctx, "proj_ref_exemplo", &supabase.DatabaseGetRestorePointParams{Name: "antes-migracao-v2"})
if err != nil {
	return err
}
fmt.Println(rp.Status)
```

### Database.GetSSLEnforcementConfig

Consulta se o banco exige conexões criptografadas via SSL.

**Quando usar:** Audite conformidade de segurança das conexões Postgres do projeto.

**Rota da API:** `GET /v1/projects/{ref}/ssl-enforcement`

```go
func (s *DatabaseService) GetSSLEnforcementConfig(ctx context.Context, ref string) (*SSLEnforcementResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*SSLEnforcementResponse, *Response, error)`. SSLEnforcementResponse indicando CurrentConfig.Database e AppliedSuccessfully.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AppliedSuccessfully` | `bool` | Campo de configuração ou resposta referente a applied successfully em sslenforcement. |
| `CurrentConfig` | `SSLEnforcementResponseCurrentConfig` | Campo de configuração ou resposta referente a current config em sslenforcement. |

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
ssl, _, err := mgmt.Database.GetSSLEnforcementConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(ssl.CurrentConfig.Database)
```

### Database.GetSnippet

Busca o conteúdo SQL e metadados de um trecho salvo pelo usuário autenticado.

**Quando usar:** Recupere consultas SQL salvas no SQL Editor do Supabase.

**Rota da API:** `GET /v1/snippets/{id}`

```go
func (s *DatabaseService) GetSnippet(ctx context.Context, iD string) (*SnippetResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `iD` | `string` | Sim | Identificador do snippet SQL. |

**Retorno:** `(*SnippetResponse, *Response, error)`. SnippetResponse contendo Content.SQL e metadados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Content` | `SnippetResponseContent` | Campo de configuração ou resposta referente a content em snippet. |
| `Description` | `string` | Texto explicativo associado a snippet. |
| `Favorite` | `bool` | Campo de configuração ou resposta referente a favorite em snippet. |
| `ID` | `string` | Identificador único no contexto de snippet. |
| `InsertedAt` | `string` | Instante de inserção inicial em snippet. |
| `Name` | `string` | Nome exibido em snippet. |
| `Owner` | `SnippetResponseOwner` | Campo de configuração ou resposta referente a owner em snippet. |
| `Project` | `SnippetResponseProject` | Campo de configuração ou resposta referente a project em snippet. |
| `Type` | `string` | Tipo ou categoria classificada em snippet. |
| `UpdatedAt` | `string` | Data e hora da última atualização em snippet. |
| `UpdatedBy` | `SnippetResponseUpdatedBy` | Campo de configuração ou resposta referente a updated by em snippet. |
| `Visibility` | `string` | Campo de configuração ou resposta referente a visibility em snippet. |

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
sn, _, err := mgmt.Database.GetSnippet(ctx, "snip_exemplo_001")
if err != nil {
	return err
}
fmt.Println(sn.Name, len(sn.Content.SQL))
```

### Database.InviteExternalJITAccess

Convida um usuário externo (por e-mail) para receber acesso temporário JIT ao banco com papéis e CIDRs definidos.

**Quando usar:** Conceda acesso auditável e com expiração a consultores externos sem criar conta permanente.

**Rota da API:** `POST /v1/projects/{ref}/database/jit/invite`

```go
func (s *DatabaseService) InviteExternalJITAccess(ctx context.Context, ref string, body InviteExternalUserJITAccessBody) (*InviteExternalUserJITResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Email` | `string` | Sim | Endereço de e-mail utilizado em invite external user jitaccess. |
| `body.Roles.AllowedNetworks.AllowedCIDRS.CIDR` | `string` | Sim | Faixa de rede IPv4 ou IPv6 no formato endereço/prefixo. |
| `body.Roles.AllowedNetworks.AllowedCIDRSV6.CIDR` | `string` | Sim | Faixa de rede IPv4 ou IPv6 no formato endereço/prefixo. |
| `body.Roles.BranchesOnly` | `*bool` | Não | Campo de configuração ou resposta referente a branches only em invite external user jitaccess body roles. |
| `body.Roles.ExpiresAt` | `*float64` | Não | Instante de expiração em invite external user jitaccess body roles. |
| `body.Roles.Role` | `string` | Sim | Nome do papel Postgres ou função na organização. |

**Retorno:** `(*InviteExternalUserJITResponse, *Response, error)`. InviteExternalUserJITResponse com InviteID e papéis configurados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Email` | `string` | Endereço de e-mail utilizado em invite external user jit. |
| `InviteID` | `string` | Campo de configuração ou resposta referente a invite identificador em invite external user jit. |
| `UserRoles` | `[]InviteExternalUserJITResponseUserRolesItem` | Papéis Postgres concedidos ao usuário no acesso JIT. |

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
res, _, err := mgmt.Database.InviteExternalJITAccess(ctx, "proj_ref_exemplo", supabase.InviteExternalUserJITAccessBody{
	Email: "consultor@example.com",
	Roles: []supabase.InviteExternalUserJITAccessBodyRolesItem{{Role: "postgres"}},
})
if err != nil {
	return err
}
fmt.Println(res.InviteID)
```

### Database.ListBackups

Lista as cópias de segurança físicas disponíveis e informa se PITR está habilitado e qual a janela de recuperação.

**Quando usar:** Verifique pontos de backup existentes antes de restaurar ou auditar retenção.

**Rota da API:** `GET /v1/projects/{ref}/database/backups`

```go
func (s *DatabaseService) ListBackups(ctx context.Context, ref string) (*BackupsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*BackupsResponse, *Response, error)`. BackupsResponse com Backups, PITREnabled e PhysicalBackupData.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Backups` | `[]BackupsResponseBackupsItem` | Campo de configuração ou resposta referente a backups em backups. |
| `PhysicalBackupData` | `BackupsResponsePhysicalBackupData` | Campo de configuração ou resposta referente a physical backup data em backups. |
| `PITREnabled` | `bool` | Campo de configuração ou resposta referente a PITR enabled em backups. |
| `Region` | `string` | Código da região de nuvem em backups. |
| `WalgEnabled` | `bool` | Campo de configuração ou resposta referente a walg enabled em backups. |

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
res, _, err := mgmt.Database.ListBackups(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(res.PITREnabled, len(res.Backups))
```

### Database.ListJITAccess

Lista todos os usuários e convites com mapeamento de acesso JIT no projeto.

**Quando usar:** Audite quem possui permissão temporária ativa ou pendente no banco.

**Rota da API:** `GET /v1/projects/{ref}/database/jit/list`

```go
func (s *DatabaseService) ListJITAccess(ctx context.Context, ref string) (*JITListAccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*JITListAccessResponse, *Response, error)`. JITListAccessResponse contendo os itens mapeados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]JITListAccessResponseItemsItem` | Campo de configuração ou resposta referente a items em jitlist access. |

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
res, _, err := mgmt.Database.ListJITAccess(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Database.ListMigrationHistory

Lista todas as versões de migração já registradas na tabela de histórico do banco.

**Quando usar:** Compare o histórico aplicado em produção com os arquivos locais de migração.

**Rota da API:** `GET /v1/projects/{ref}/database/migrations`

```go
func (s *DatabaseService) ListMigrationHistory(ctx context.Context, ref string) ([]Migration, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `([]Migration, *Response, error)`. Slice de Migration com versão e nome.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome exibido em migration. |
| `Version` | `string` | Identificador de versão em migration. |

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
migs, _, err := mgmt.Database.ListMigrationHistory(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(migs))
```

### Database.ListSnippets

Lista os trechos SQL salvos pelo usuário autenticado com paginação por cursor.

**Quando usar:** Busque consultas salvas de um projeto específico no SQL Editor.

**Rota da API:** `GET /v1/snippets`

```go
func (s *DatabaseService) ListSnippets(ctx context.Context, params *DatabaseListSnippetsParams) (*SnippetList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `params.ProjectRef` | `string` | Não | Referência única (project ref) do projeto consultado. |
| `params.Cursor` | `string` | Não | Cursor opaco para avançar para a próxima página. |
| `params.Limit` | `string` | Não | Quantidade máxima de itens retornados por página. |
| `params.SortBy` | `string` | Não | Campo usado para ordenar a listagem. |
| `params.SortOrder` | `string` | Não | Direção da ordenação ("asc" ou "desc"). |

**Retorno:** `(*SnippetList, *Response, error)`. SnippetList com Data e Cursor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Cursor` | `string` | Cursor opaco para avançar para a próxima página. |
| `Data` | `[]SnippetListDataItem` | Campo de configuração ou resposta referente a data em snippet. |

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
res, _, err := mgmt.Database.ListSnippets(ctx, &supabase.DatabaseListSnippetsParams{ProjectRef: "proj_ref_exemplo", Limit: "20"})
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Database.PatchMigration

Atualiza nome ou script de rollback de uma entrada já existente no histórico de migrações.

**Quando usar:** Corrija metadados ou instruções de reversão de uma migração registrada.

**Rota da API:** `PATCH /v1/projects/{ref}/database/migrations/{version}`

```go
func (s *DatabaseService) PatchMigration(ctx context.Context, ref string, version string, body PatchMigrationBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `version` | `string` | Sim | Versão da migração a editar. |
| `body.Name` | `*string` | Não | Nome exibido em patch migration. |
| `body.Rollback` | `*string` | Não | Campo de configuração ou resposta referente a rollback em patch migration. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a atualização.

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
n := "create_orders_v1"
if _, err := mgmt.Database.PatchMigration(ctx, "proj_ref_exemplo", "20260101000000", supabase.PatchMigrationBody{Name: &n}); err != nil {
	return err
}
```

### Database.PatchPostgresConfig

Atualiza parcialmente parâmetros do servidor Postgres (como work_mem, statement_timeout ou max_connections).

**Quando usar:** Faça ajustes pontuais de performance sem reenviar toda a configuração do Postgres.

**Rota da API:** `PATCH /v1/projects/{ref}/config/database/postgres`

```go
func (s *DatabaseService) PatchPostgresConfig(ctx context.Context, ref string, body UpdatePostgresConfigBody) (*PostgresConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.AutovacuumMaxWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a autovacuum max workers em update postgres config. |
| `body.AutovacuumWorkMem` | `*string` | Não | Campo de configuração ou resposta referente a autovacuum work mem em update postgres config. |
| `body.CheckpointTimeout` | `*string` | Não | Campo de configuração ou resposta referente a checkpoint timeout em update postgres config. |
| `body.CronLogStatement` | `*bool` | Não | Campo de configuração ou resposta referente a cron log statement em update postgres config. |
| `body.EffectiveCacheSize` | `*string` | Não | Campo de configuração ou resposta referente a effective cache size em update postgres config. |
| `body.HotStandbyFeedback` | `*bool` | Não | Campo de configuração ou resposta referente a hot standby feedback em update postgres config. |
| `body.LogAutovacuumMinDuration` | `*string` | Não | Campo de configuração ou resposta referente a log autovacuum min duration em update postgres config. |
| `body.LogCheckpoints` | `*bool` | Não | Campo de configuração ou resposta referente a log checkpoints em update postgres config. |
| `body.LogConnections` | `*bool` | Não | Campo de configuração ou resposta referente a log connections em update postgres config. |
| `body.LogDisconnections` | `*bool` | Não | Campo de configuração ou resposta referente a log disconnections em update postgres config. |
| `body.LogDuration` | `*bool` | Não | Campo de configuração ou resposta referente a log duration em update postgres config. |
| `body.LogLockWaits` | `*bool` | Não | Campo de configuração ou resposta referente a log lock waits em update postgres config. |
| `body.LogRecoveryConflictWaits` | `*bool` | Não | Campo de configuração ou resposta referente a log recovery conflict waits em update postgres config. |
| `body.LogReplicationCommands` | `*bool` | Não | Campo de configuração ou resposta referente a log replication commands em update postgres config. |
| `body.LogStartupProgressInterval` | `*string` | Não | Campo de configuração ou resposta referente a log startup progress interval em update postgres config. |
| `body.LogTempFiles` | `*string` | Não | Campo de configuração ou resposta referente a log temp files em update postgres config. |
| `body.LogicalDecodingWorkMem` | `*string` | Não | Campo de configuração ou resposta referente a logical decoding work mem em update postgres config. |
| `body.MaintenanceWorkMem` | `*string` | Não | Campo de configuração ou resposta referente a maintenance work mem em update postgres config. |
| `body.MaxConnections` | `*int64` | Não | Campo de configuração ou resposta referente a max connections em update postgres config. |
| `body.MaxLocksPerTransaction` | `*int64` | Não | Campo de configuração ou resposta referente a max locks per transaction em update postgres config. |
| `body.MaxLogicalReplicationWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a max logical replication workers em update postgres config. |
| `body.MaxParallelMaintenanceWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a max parallel maintenance workers em update postgres config. |
| `body.MaxParallelWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a max parallel workers em update postgres config. |
| `body.MaxParallelWorkersPerGather` | `*int64` | Não | Campo de configuração ou resposta referente a max parallel workers per gather em update postgres config. |
| `body.MaxReplicationSlots` | `*int64` | Não | Campo de configuração ou resposta referente a max replication slots em update postgres config. |
| `body.MaxSlotWalKeepSize` | `*string` | Não | Campo de configuração ou resposta referente a max slot wal keep size em update postgres config. |
| `body.MaxStandbyArchiveDelay` | `*string` | Não | Campo de configuração ou resposta referente a max standby archive delay em update postgres config. |
| `body.MaxStandbyStreamingDelay` | `*string` | Não | Campo de configuração ou resposta referente a max standby streaming delay em update postgres config. |
| `body.MaxSyncWorkersPerSubscription` | `*int64` | Não | Campo de configuração ou resposta referente a max sync workers per subscription em update postgres config. |
| `body.MaxWalSenders` | `*int64` | Não | Campo de configuração ou resposta referente a max wal senders em update postgres config. |
| `body.MaxWalSize` | `*string` | Não | Campo de configuração ou resposta referente a max wal size em update postgres config. |
| `body.MaxWorkerProcesses` | `*int64` | Não | Campo de configuração ou resposta referente a max worker processes em update postgres config. |
| `body.PGNetBatchSize` | `*int64` | Não | Campo de configuração ou resposta referente a pg net batch size em update postgres config. |
| `body.PGStatStatementsMax` | `*int64` | Não | Campo de configuração ou resposta referente a pg stat statements max em update postgres config. |
| `body.RestartDatabase` | `*bool` | Não | Campo de configuração ou resposta referente a restart database em update postgres config. |
| `body.SessionReplicationRole` | `*string` | Não | Campo de configuração ou resposta referente a session replication role em update postgres config. |
| `body.SharedBuffers` | `*string` | Não | Campo de configuração ou resposta referente a shared buffers em update postgres config. |
| `body.StatementTimeout` | `*string` | Não | Campo de configuração ou resposta referente a statement timeout em update postgres config. |
| `body.TrackActivityQuerySize` | `*string` | Não | Campo de configuração ou resposta referente a track activity query size em update postgres config. |
| `body.TrackCommitTimestamp` | `*bool` | Não | Campo de configuração ou resposta referente a track commit timestamp em update postgres config. |
| `body.WalKeepSize` | `*string` | Não | Campo de configuração ou resposta referente a wal keep size em update postgres config. |
| `body.WalSenderTimeout` | `*string` | Não | Campo de configuração ou resposta referente a wal sender timeout em update postgres config. |
| `body.WorkMem` | `*string` | Não | Campo de configuração ou resposta referente a work mem em update postgres config. |

**Retorno:** `(*PostgresConfigResponse, *Response, error)`. PostgresConfigResponse com os valores atualizados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AutovacuumMaxWorkers` | `int64` | Campo de configuração ou resposta referente a autovacuum max workers em postgres config. |
| `AutovacuumWorkMem` | `string` | Campo de configuração ou resposta referente a autovacuum work mem em postgres config. |
| `CheckpointTimeout` | `string` | Campo de configuração ou resposta referente a checkpoint timeout em postgres config. |
| `CronLogStatement` | `bool` | Campo de configuração ou resposta referente a cron log statement em postgres config. |
| `EffectiveCacheSize` | `string` | Campo de configuração ou resposta referente a effective cache size em postgres config. |
| `HotStandbyFeedback` | `bool` | Campo de configuração ou resposta referente a hot standby feedback em postgres config. |
| `LogAutovacuumMinDuration` | `string` | Campo de configuração ou resposta referente a log autovacuum min duration em postgres config. |
| `LogCheckpoints` | `bool` | Campo de configuração ou resposta referente a log checkpoints em postgres config. |
| `LogConnections` | `bool` | Campo de configuração ou resposta referente a log connections em postgres config. |
| `LogDisconnections` | `bool` | Campo de configuração ou resposta referente a log disconnections em postgres config. |
| `LogDuration` | `bool` | Campo de configuração ou resposta referente a log duration em postgres config. |
| `LogLockWaits` | `bool` | Campo de configuração ou resposta referente a log lock waits em postgres config. |
| `LogRecoveryConflictWaits` | `bool` | Campo de configuração ou resposta referente a log recovery conflict waits em postgres config. |
| `LogReplicationCommands` | `bool` | Campo de configuração ou resposta referente a log replication commands em postgres config. |
| `LogStartupProgressInterval` | `string` | Campo de configuração ou resposta referente a log startup progress interval em postgres config. |
| `LogTempFiles` | `string` | Campo de configuração ou resposta referente a log temp files em postgres config. |
| `LogicalDecodingWorkMem` | `string` | Campo de configuração ou resposta referente a logical decoding work mem em postgres config. |
| `MaintenanceWorkMem` | `string` | Campo de configuração ou resposta referente a maintenance work mem em postgres config. |
| `MaxConnections` | `int64` | Campo de configuração ou resposta referente a max connections em postgres config. |
| `MaxLocksPerTransaction` | `int64` | Campo de configuração ou resposta referente a max locks per transaction em postgres config. |
| `MaxLogicalReplicationWorkers` | `int64` | Campo de configuração ou resposta referente a max logical replication workers em postgres config. |
| `MaxParallelMaintenanceWorkers` | `int64` | Campo de configuração ou resposta referente a max parallel maintenance workers em postgres config. |
| `MaxParallelWorkers` | `int64` | Campo de configuração ou resposta referente a max parallel workers em postgres config. |
| `MaxParallelWorkersPerGather` | `int64` | Campo de configuração ou resposta referente a max parallel workers per gather em postgres config. |
| `MaxReplicationSlots` | `int64` | Campo de configuração ou resposta referente a max replication slots em postgres config. |
| `MaxSlotWalKeepSize` | `string` | Campo de configuração ou resposta referente a max slot wal keep size em postgres config. |
| `MaxStandbyArchiveDelay` | `string` | Campo de configuração ou resposta referente a max standby archive delay em postgres config. |
| `MaxStandbyStreamingDelay` | `string` | Campo de configuração ou resposta referente a max standby streaming delay em postgres config. |
| `MaxSyncWorkersPerSubscription` | `int64` | Campo de configuração ou resposta referente a max sync workers per subscription em postgres config. |
| `MaxWalSenders` | `int64` | Campo de configuração ou resposta referente a max wal senders em postgres config. |
| `MaxWalSize` | `string` | Campo de configuração ou resposta referente a max wal size em postgres config. |
| `MaxWorkerProcesses` | `int64` | Campo de configuração ou resposta referente a max worker processes em postgres config. |
| `PGNetBatchSize` | `int64` | Campo de configuração ou resposta referente a pg net batch size em postgres config. |
| `PGStatStatementsMax` | `int64` | Campo de configuração ou resposta referente a pg stat statements max em postgres config. |
| `SessionReplicationRole` | `string` | Campo de configuração ou resposta referente a session replication role em postgres config. |
| `SharedBuffers` | `string` | Campo de configuração ou resposta referente a shared buffers em postgres config. |
| `StatementTimeout` | `string` | Campo de configuração ou resposta referente a statement timeout em postgres config. |
| `TrackActivityQuerySize` | `string` | Campo de configuração ou resposta referente a track activity query size em postgres config. |
| `TrackCommitTimestamp` | `bool` | Campo de configuração ou resposta referente a track commit timestamp em postgres config. |
| `WalKeepSize` | `string` | Campo de configuração ou resposta referente a wal keep size em postgres config. |
| `WalSenderTimeout` | `string` | Campo de configuração ou resposta referente a wal sender timeout em postgres config. |
| `WorkMem` | `string` | Campo de configuração ou resposta referente a work mem em postgres config. |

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
workers := int64(4)
cfg, _, err := mgmt.Database.PatchPostgresConfig(ctx, "proj_ref_exemplo", supabase.UpdatePostgresConfigBody{AutovacuumMaxWorkers: &workers})
if err != nil {
	return err
}
fmt.Println(cfg.AutovacuumMaxWorkers)
```

### Database.Query

Executa SQL arbitrário no banco do projeto (com redação automática do comando e parâmetros em logs e erros), sem repetição automática.

**Quando usar:** Execute DDL ou DML administrativo quando precisar alterar dados ou esquema; para consultas puras prefira Database.QueryReadOnly.

**Rota da API:** `POST /v1/projects/{ref}/database/query`

```go
func (s *DatabaseService) Query(ctx context.Context, ref string, body RunQueryBody) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.DisableStatementTimeout` | `*bool` | Não | Campo de configuração ou resposta referente a disable statement timeout em run query. |
| `body.Parameters` | `[]json.RawMessage` | Não | Campo de configuração ou resposta referente a parameters em run query. |
| `body.Query` | `string` | Sim | Instrução SQL enviada ao banco de dados. |
| `body.ReadOnly` | `*bool` | Não | Campo de configuração ou resposta referente a read only em run query. |

**Retorno:** `(json.RawMessage, *Response, error)`. Linhas retornadas em json.RawMessage.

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
raw, _, err := mgmt.Database.Query(ctx, "proj_ref_exemplo", supabase.RunQueryBody{Query: "select now();"})
if err != nil {
	return err
}
fmt.Println(len(raw))
```

### Database.QueryReadOnly

Executa uma consulta SQL como usuário de leitura restrita, protegendo o comando e parâmetros contra vazamento em logs e erros.

**Quando usar:** Prefira sempre que precisar apenas ler dados ou inspecionar o banco sem risco de escrita acidental.

**Rota da API:** `POST /v1/projects/{ref}/database/query/read-only`

```go
func (s *DatabaseService) QueryReadOnly(ctx context.Context, ref string, body ReadOnlyQueryBody) (json.RawMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.DisableStatementTimeout` | `*bool` | Não | Campo de configuração ou resposta referente a disable statement timeout em read only query. |
| `body.Parameters` | `[]json.RawMessage` | Não | Campo de configuração ou resposta referente a parameters em read only query. |
| `body.Query` | `string` | Sim | Instrução SQL enviada ao banco de dados. |

**Retorno:** `(json.RawMessage, *Response, error)`. Resultado da consulta em json.RawMessage.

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
raw, _, err := mgmt.Database.QueryReadOnly(ctx, "proj_ref_exemplo", supabase.ReadOnlyQueryBody{Query: "select count(*) from public.orders;"})
if err != nil {
	return err
}
fmt.Println(len(raw))
```

### Database.RemoveReadReplica

Desativa e exclui uma réplica de leitura existente do projeto.

**Quando usar:** Desative uma réplica regional que não é mais necessária.

**Rota da API:** `POST /v1/projects/{ref}/read-replicas/remove`

```go
func (s *DatabaseService) RemoveReadReplica(ctx context.Context, ref string, body RemoveReadReplicaBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.DatabaseIdentifier` | `string` | Sim | Campo de configuração ou resposta referente a database identifier em remove read replica. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a remoção da réplica.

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
if _, err := mgmt.Database.RemoveReadReplica(ctx, "proj_ref_exemplo", supabase.RemoveReadReplicaBody{DatabaseIdentifier: "proj_ref_exemplo-rr-1"}); err != nil {
	return err
}
```

### Database.RestoreBackup

Restaura uma cópia de segurança física sobrescrevendo o estado atual do banco de dados, sem repetição automática.

**Quando usar:** Execute somente em recuperação de desastres após confirmar o ID exato do backup em ListBackups.

**Rota da API:** `POST /v1/projects/{ref}/database/backups/restore`

```go
func (s *DatabaseService) RestoreBackup(ctx context.Context, ref string, body RestoreBackupBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.ID` | `int64` | Sim | Identificador único no contexto de restore backup. |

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
if _, err := mgmt.Database.RestoreBackup(ctx, "proj_ref_exemplo", supabase.RestoreBackupBody{ID: 12345}); err != nil {
	return err
}
```

### Database.RestorePITR

Inicia recuperação pontual no tempo para um timestamp Unix exato, substituindo o estado atual do banco em chamada única.

**Quando usar:** Recupere o banco para um segundo exato anterior a um incidente grave de dados.

**Rota da API:** `POST /v1/projects/{ref}/database/backups/restore-pitr`

```go
func (s *DatabaseService) RestorePITR(ctx context.Context, ref string, body RestorePITRBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.RecoveryTimeTargetUnix` | `int64` | Sim | Campo de configuração ou resposta referente a recovery time target unix em restore pitr. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o início do PITR.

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
if _, err := mgmt.Database.RestorePITR(ctx, "proj_ref_exemplo", supabase.RestorePITRBody{RecoveryTimeTargetUnix: 1700000000}); err != nil {
	return err
}
```

### Database.RollbackMigrations

Reverte migrações a partir da versão informada em gte e remove suas entradas da tabela de histórico.

**Quando usar:** Desfaça migrações recentes que falharam em homologação ou produção.

**Rota da API:** `DELETE /v1/projects/{ref}/database/migrations`

```go
func (s *DatabaseService) RollbackMigrations(ctx context.Context, ref string, params *DatabaseRollbackMigrationsParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `params.Gte` | `string` | Não | Versão mínima (maior ou igual) a partir da qual as migrações serão revertidas. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o rollback.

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
if _, err := mgmt.Database.RollbackMigrations(ctx, "proj_ref_exemplo", &supabase.DatabaseRollbackMigrationsParams{Gte: "20260101000000"}); err != nil {
	return err
}
```

### Database.SetupReadReplica

Provisiona uma nova réplica de leitura na região escolhida.

**Quando usar:** Escale leituras e reduza latência em regiões distantes do banco primário.

**Rota da API:** `POST /v1/projects/{ref}/read-replicas/setup`

```go
func (s *DatabaseService) SetupReadReplica(ctx context.Context, ref string, body SetUpReadReplicaBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.ReadReplicaRegion` | `string` | Sim | Campo de configuração ou resposta referente a read replica region em set up read replica. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o provisionamento da réplica.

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
if _, err := mgmt.Database.SetupReadReplica(ctx, "proj_ref_exemplo", supabase.SetUpReadReplicaBody{ReadReplicaRegion: "sa-east-1"}); err != nil {
	return err
}
```

### Database.Undo

Inicia a reversão do banco de dados para um restore point nomeado anteriormente.

**Quando usar:** Volte rapidamente ao estado marcado por CreateRestorePoint após um problema em migração.

**Rota da API:** `POST /v1/projects/{ref}/database/backups/undo`

```go
func (s *DatabaseService) Undo(ctx context.Context, ref string, body UndoBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Name` | `string` | Sim | Nome exibido em undo. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o início do undo.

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
if _, err := mgmt.Database.Undo(ctx, "proj_ref_exemplo", supabase.UndoBody{Name: "antes-migracao-v2"}); err != nil {
	return err
}
```

### Database.UpdateBackupSchedule

Altera o horário diário UTC em que os backups automáticos são executados.

**Quando usar:** Desloque o backup para horários de menor tráfego da aplicação.

**Rota da API:** `PATCH /v1/projects/{ref}/database/backups/schedule`

```go
func (s *DatabaseService) UpdateBackupSchedule(ctx context.Context, ref string, body UpdateBackupScheduleBody) (*BackupScheduleResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.ScheduleFor` | `string` | Sim | Horário diário UTC (HH:MM:SS) dos backups automáticos. |

**Retorno:** `(*BackupScheduleResponse, *Response, error)`. BackupScheduleResponse com o novo horário.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ScheduleFor` | `string` | Horário diário UTC (HH:MM:SS) dos backups automáticos. |
| `UpdatedAt` | `string` | Data e hora da última atualização em backup schedule. |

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
res, _, err := mgmt.Database.UpdateBackupSchedule(ctx, "proj_ref_exemplo", supabase.UpdateBackupScheduleBody{ScheduleFor: "03:00:00"})
if err != nil {
	return err
}
fmt.Println(res.ScheduleFor)
```

### Database.UpdateDatabasePassword

Altera a senha principal do banco Postgres do projeto (recebida em Secret).

**Quando usar:** Rotacione a senha do banco e atualize imediatamente todas as aplicações conectadas.

**Rota da API:** `PATCH /v1/projects/{ref}/database/password`

```go
func (s *DatabaseService) UpdateDatabasePassword(ctx context.Context, ref string, body UpdatePasswordBody) (*UpdatePasswordResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Password` | `Secret` | Sim | Senha protegida em Secret. |

**Retorno:** `(*UpdatePasswordResponse, *Response, error)`. UpdatePasswordResponse confirmando a alteração.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem descritiva retornada em update password. |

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
res, _, err := mgmt.Database.UpdateDatabasePassword(ctx, "proj_ref_exemplo", supabase.UpdatePasswordBody{Password: supabase.NewSecret("NovaSenhaForte123!")})
if err != nil {
	return err
}
_ = res
```

### Database.UpdateJITAccess

Atualiza os papéis e restrições de rede de um mapeamento JIT de usuário.

**Quando usar:** Estenda expiração ou ajuste CIDRs liberados para um usuário com acesso JIT.

**Rota da API:** `PUT /v1/projects/{ref}/database/jit`

```go
func (s *DatabaseService) UpdateJITAccess(ctx context.Context, ref string, body UpdateJITAccessBody) (*JITAccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Roles.AllowedNetworks.AllowedCIDRS.CIDR` | `string` | Sim | Faixa de rede IPv4 ou IPv6 no formato endereço/prefixo. |
| `body.Roles.AllowedNetworks.AllowedCIDRSV6.CIDR` | `string` | Sim | Faixa de rede IPv4 ou IPv6 no formato endereço/prefixo. |
| `body.Roles.BranchesOnly` | `*bool` | Não | Campo de configuração ou resposta referente a branches only em update jitaccess body roles. |
| `body.Roles.ExpiresAt` | `*float64` | Não | Instante de expiração em update jitaccess body roles. |
| `body.Roles.Role` | `string` | Sim | Nome do papel Postgres ou função na organização. |
| `body.UserID` | `string` | Sim | Identificador único do usuário. |

**Retorno:** `(*JITAccessResponse, *Response, error)`. JITAccessResponse com o mapeamento atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `UserID` | `string` | Identificador único do usuário. |
| `UserRoles` | `[]JITAccessResponseUserRolesItem` | Papéis Postgres concedidos ao usuário no acesso JIT. |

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
res, _, err := mgmt.Database.UpdateJITAccess(ctx, "proj_ref_exemplo", supabase.UpdateJITAccessBody{
	UserID: "user_exemplo_001",
	Roles:  []supabase.UpdateJITAccessBodyRolesItem{{Role: "postgres"}},
})
if err != nil {
	return err
}
fmt.Println(len(res.UserRoles))
```

### Database.UpdateJITAccessConfig

Ativa ou desativa o recurso de acesso temporário JIT no projeto.

**Quando usar:** Habilite o JIT antes de conceder acessos efêmeros ao Postgres.

**Rota da API:** `PUT /v1/projects/{ref}/jit-access`

```go
func (s *DatabaseService) UpdateJITAccessConfig(ctx context.Context, ref string, body JITAccessRequestRequest) (*JitAccessConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.State` | `string` | Sim | Valor de estado em jitaccess request. |

**Retorno:** `(*JitAccessConfigResponse, *Response, error)`. JitAccessConfigResponse refletindo o novo estado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `State` | `string` | Valor de estado em jit access config. |
| `AppliedSuccessfully` | `*bool` | Campo de configuração ou resposta referente a applied successfully em jit access config. |
| `UnavailableReason` | `string` | Campo de configuração ou resposta referente a unavailable reason em jit access config. |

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
cfg, _, err := mgmt.Database.UpdateJITAccessConfig(ctx, "proj_ref_exemplo", supabase.JITAccessRequestRequest{State: "enabled"})
if err != nil {
	return err
}
fmt.Println(cfg.State, cfg.AppliedSuccessfully)
```

### Database.UpdatePoolerConfig

Altera o tamanho de pool ou modo (transaction/session) do gerenciador de conexões Supavisor.

**Quando usar:** Ajuste capacidade de conexões simultâneas conforme a carga da aplicação.

**Rota da API:** `PATCH /v1/projects/{ref}/config/database/pooler`

```go
func (s *DatabaseService) UpdatePoolerConfig(ctx context.Context, ref string, body UpdateSupavisorConfigBody) (*UpdateSupavisorConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.DefaultPoolSize` | `*int64` | Não | Tamanho padrão de conexões no pooler Supavisor. |
| `body.PoolMode` | `*string` | Não | Modo de operação do pooler ("transaction" ou "session"). |

**Retorno:** `(*UpdateSupavisorConfigResponse, *Response, error)`. UpdateSupavisorConfigResponse com a configuração salva.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultPoolSize` | `int64` | Tamanho padrão de conexões no pooler Supavisor. |
| `PoolMode` | `string` | Modo de operação do pooler ("transaction" ou "session"). |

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
size := int64(25)
res, _, err := mgmt.Database.UpdatePoolerConfig(ctx, "proj_ref_exemplo", supabase.UpdateSupavisorConfigBody{DefaultPoolSize: &size})
if err != nil {
	return err
}
fmt.Println(res.DefaultPoolSize)
```

### Database.UpdatePostgresConfig

Substitui via PUT parâmetros de configuração do servidor Postgres.

**Quando usar:** Use quando quiser aplicar um conjunto consolidado de parâmetros Postgres.

**Rota da API:** `PUT /v1/projects/{ref}/config/database/postgres`

```go
func (s *DatabaseService) UpdatePostgresConfig(ctx context.Context, ref string, body UpdatePostgresConfigBody) (*PostgresConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.AutovacuumMaxWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a autovacuum max workers em update postgres config. |
| `body.AutovacuumWorkMem` | `*string` | Não | Campo de configuração ou resposta referente a autovacuum work mem em update postgres config. |
| `body.CheckpointTimeout` | `*string` | Não | Campo de configuração ou resposta referente a checkpoint timeout em update postgres config. |
| `body.CronLogStatement` | `*bool` | Não | Campo de configuração ou resposta referente a cron log statement em update postgres config. |
| `body.EffectiveCacheSize` | `*string` | Não | Campo de configuração ou resposta referente a effective cache size em update postgres config. |
| `body.HotStandbyFeedback` | `*bool` | Não | Campo de configuração ou resposta referente a hot standby feedback em update postgres config. |
| `body.LogAutovacuumMinDuration` | `*string` | Não | Campo de configuração ou resposta referente a log autovacuum min duration em update postgres config. |
| `body.LogCheckpoints` | `*bool` | Não | Campo de configuração ou resposta referente a log checkpoints em update postgres config. |
| `body.LogConnections` | `*bool` | Não | Campo de configuração ou resposta referente a log connections em update postgres config. |
| `body.LogDisconnections` | `*bool` | Não | Campo de configuração ou resposta referente a log disconnections em update postgres config. |
| `body.LogDuration` | `*bool` | Não | Campo de configuração ou resposta referente a log duration em update postgres config. |
| `body.LogLockWaits` | `*bool` | Não | Campo de configuração ou resposta referente a log lock waits em update postgres config. |
| `body.LogRecoveryConflictWaits` | `*bool` | Não | Campo de configuração ou resposta referente a log recovery conflict waits em update postgres config. |
| `body.LogReplicationCommands` | `*bool` | Não | Campo de configuração ou resposta referente a log replication commands em update postgres config. |
| `body.LogStartupProgressInterval` | `*string` | Não | Campo de configuração ou resposta referente a log startup progress interval em update postgres config. |
| `body.LogTempFiles` | `*string` | Não | Campo de configuração ou resposta referente a log temp files em update postgres config. |
| `body.LogicalDecodingWorkMem` | `*string` | Não | Campo de configuração ou resposta referente a logical decoding work mem em update postgres config. |
| `body.MaintenanceWorkMem` | `*string` | Não | Campo de configuração ou resposta referente a maintenance work mem em update postgres config. |
| `body.MaxConnections` | `*int64` | Não | Campo de configuração ou resposta referente a max connections em update postgres config. |
| `body.MaxLocksPerTransaction` | `*int64` | Não | Campo de configuração ou resposta referente a max locks per transaction em update postgres config. |
| `body.MaxLogicalReplicationWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a max logical replication workers em update postgres config. |
| `body.MaxParallelMaintenanceWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a max parallel maintenance workers em update postgres config. |
| `body.MaxParallelWorkers` | `*int64` | Não | Campo de configuração ou resposta referente a max parallel workers em update postgres config. |
| `body.MaxParallelWorkersPerGather` | `*int64` | Não | Campo de configuração ou resposta referente a max parallel workers per gather em update postgres config. |
| `body.MaxReplicationSlots` | `*int64` | Não | Campo de configuração ou resposta referente a max replication slots em update postgres config. |
| `body.MaxSlotWalKeepSize` | `*string` | Não | Campo de configuração ou resposta referente a max slot wal keep size em update postgres config. |
| `body.MaxStandbyArchiveDelay` | `*string` | Não | Campo de configuração ou resposta referente a max standby archive delay em update postgres config. |
| `body.MaxStandbyStreamingDelay` | `*string` | Não | Campo de configuração ou resposta referente a max standby streaming delay em update postgres config. |
| `body.MaxSyncWorkersPerSubscription` | `*int64` | Não | Campo de configuração ou resposta referente a max sync workers per subscription em update postgres config. |
| `body.MaxWalSenders` | `*int64` | Não | Campo de configuração ou resposta referente a max wal senders em update postgres config. |
| `body.MaxWalSize` | `*string` | Não | Campo de configuração ou resposta referente a max wal size em update postgres config. |
| `body.MaxWorkerProcesses` | `*int64` | Não | Campo de configuração ou resposta referente a max worker processes em update postgres config. |
| `body.PGNetBatchSize` | `*int64` | Não | Campo de configuração ou resposta referente a pg net batch size em update postgres config. |
| `body.PGStatStatementsMax` | `*int64` | Não | Campo de configuração ou resposta referente a pg stat statements max em update postgres config. |
| `body.RestartDatabase` | `*bool` | Não | Campo de configuração ou resposta referente a restart database em update postgres config. |
| `body.SessionReplicationRole` | `*string` | Não | Campo de configuração ou resposta referente a session replication role em update postgres config. |
| `body.SharedBuffers` | `*string` | Não | Campo de configuração ou resposta referente a shared buffers em update postgres config. |
| `body.StatementTimeout` | `*string` | Não | Campo de configuração ou resposta referente a statement timeout em update postgres config. |
| `body.TrackActivityQuerySize` | `*string` | Não | Campo de configuração ou resposta referente a track activity query size em update postgres config. |
| `body.TrackCommitTimestamp` | `*bool` | Não | Campo de configuração ou resposta referente a track commit timestamp em update postgres config. |
| `body.WalKeepSize` | `*string` | Não | Campo de configuração ou resposta referente a wal keep size em update postgres config. |
| `body.WalSenderTimeout` | `*string` | Não | Campo de configuração ou resposta referente a wal sender timeout em update postgres config. |
| `body.WorkMem` | `*string` | Não | Campo de configuração ou resposta referente a work mem em update postgres config. |

**Retorno:** `(*PostgresConfigResponse, *Response, error)`. PostgresConfigResponse resultante.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AutovacuumMaxWorkers` | `int64` | Campo de configuração ou resposta referente a autovacuum max workers em postgres config. |
| `AutovacuumWorkMem` | `string` | Campo de configuração ou resposta referente a autovacuum work mem em postgres config. |
| `CheckpointTimeout` | `string` | Campo de configuração ou resposta referente a checkpoint timeout em postgres config. |
| `CronLogStatement` | `bool` | Campo de configuração ou resposta referente a cron log statement em postgres config. |
| `EffectiveCacheSize` | `string` | Campo de configuração ou resposta referente a effective cache size em postgres config. |
| `HotStandbyFeedback` | `bool` | Campo de configuração ou resposta referente a hot standby feedback em postgres config. |
| `LogAutovacuumMinDuration` | `string` | Campo de configuração ou resposta referente a log autovacuum min duration em postgres config. |
| `LogCheckpoints` | `bool` | Campo de configuração ou resposta referente a log checkpoints em postgres config. |
| `LogConnections` | `bool` | Campo de configuração ou resposta referente a log connections em postgres config. |
| `LogDisconnections` | `bool` | Campo de configuração ou resposta referente a log disconnections em postgres config. |
| `LogDuration` | `bool` | Campo de configuração ou resposta referente a log duration em postgres config. |
| `LogLockWaits` | `bool` | Campo de configuração ou resposta referente a log lock waits em postgres config. |
| `LogRecoveryConflictWaits` | `bool` | Campo de configuração ou resposta referente a log recovery conflict waits em postgres config. |
| `LogReplicationCommands` | `bool` | Campo de configuração ou resposta referente a log replication commands em postgres config. |
| `LogStartupProgressInterval` | `string` | Campo de configuração ou resposta referente a log startup progress interval em postgres config. |
| `LogTempFiles` | `string` | Campo de configuração ou resposta referente a log temp files em postgres config. |
| `LogicalDecodingWorkMem` | `string` | Campo de configuração ou resposta referente a logical decoding work mem em postgres config. |
| `MaintenanceWorkMem` | `string` | Campo de configuração ou resposta referente a maintenance work mem em postgres config. |
| `MaxConnections` | `int64` | Campo de configuração ou resposta referente a max connections em postgres config. |
| `MaxLocksPerTransaction` | `int64` | Campo de configuração ou resposta referente a max locks per transaction em postgres config. |
| `MaxLogicalReplicationWorkers` | `int64` | Campo de configuração ou resposta referente a max logical replication workers em postgres config. |
| `MaxParallelMaintenanceWorkers` | `int64` | Campo de configuração ou resposta referente a max parallel maintenance workers em postgres config. |
| `MaxParallelWorkers` | `int64` | Campo de configuração ou resposta referente a max parallel workers em postgres config. |
| `MaxParallelWorkersPerGather` | `int64` | Campo de configuração ou resposta referente a max parallel workers per gather em postgres config. |
| `MaxReplicationSlots` | `int64` | Campo de configuração ou resposta referente a max replication slots em postgres config. |
| `MaxSlotWalKeepSize` | `string` | Campo de configuração ou resposta referente a max slot wal keep size em postgres config. |
| `MaxStandbyArchiveDelay` | `string` | Campo de configuração ou resposta referente a max standby archive delay em postgres config. |
| `MaxStandbyStreamingDelay` | `string` | Campo de configuração ou resposta referente a max standby streaming delay em postgres config. |
| `MaxSyncWorkersPerSubscription` | `int64` | Campo de configuração ou resposta referente a max sync workers per subscription em postgres config. |
| `MaxWalSenders` | `int64` | Campo de configuração ou resposta referente a max wal senders em postgres config. |
| `MaxWalSize` | `string` | Campo de configuração ou resposta referente a max wal size em postgres config. |
| `MaxWorkerProcesses` | `int64` | Campo de configuração ou resposta referente a max worker processes em postgres config. |
| `PGNetBatchSize` | `int64` | Campo de configuração ou resposta referente a pg net batch size em postgres config. |
| `PGStatStatementsMax` | `int64` | Campo de configuração ou resposta referente a pg stat statements max em postgres config. |
| `SessionReplicationRole` | `string` | Campo de configuração ou resposta referente a session replication role em postgres config. |
| `SharedBuffers` | `string` | Campo de configuração ou resposta referente a shared buffers em postgres config. |
| `StatementTimeout` | `string` | Campo de configuração ou resposta referente a statement timeout em postgres config. |
| `TrackActivityQuerySize` | `string` | Campo de configuração ou resposta referente a track activity query size em postgres config. |
| `TrackCommitTimestamp` | `bool` | Campo de configuração ou resposta referente a track commit timestamp em postgres config. |
| `WalKeepSize` | `string` | Campo de configuração ou resposta referente a wal keep size em postgres config. |
| `WalSenderTimeout` | `string` | Campo de configuração ou resposta referente a wal sender timeout em postgres config. |
| `WorkMem` | `string` | Campo de configuração ou resposta referente a work mem em postgres config. |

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
workers := int64(4)
cfg, _, err := mgmt.Database.UpdatePostgresConfig(ctx, "proj_ref_exemplo", supabase.UpdatePostgresConfigBody{AutovacuumMaxWorkers: &workers})
if err != nil {
	return err
}
fmt.Println(cfg.AutovacuumMaxWorkers)
```

### Database.UpdateSSLEnforcementConfig

Ativa ou desativa a obrigatoriedade de SSL nas conexões ao banco de dados.

**Quando usar:** Exija TLS em todas as conexões de produção para impedir tráfego em texto claro.

**Rota da API:** `PUT /v1/projects/{ref}/ssl-enforcement`

```go
func (s *DatabaseService) UpdateSSLEnforcementConfig(ctx context.Context, ref string, body SSLEnforcementRequest) (*SSLEnforcementResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.RequestedConfig.Database` | `bool` | Não | Campo de configuração ou resposta referente a database em sslenforcement request requested. |

**Retorno:** `(*SSLEnforcementResponse, *Response, error)`. SSLEnforcementResponse confirmando a aplicação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AppliedSuccessfully` | `bool` | Campo de configuração ou resposta referente a applied successfully em sslenforcement. |
| `CurrentConfig` | `SSLEnforcementResponseCurrentConfig` | Campo de configuração ou resposta referente a current config em sslenforcement. |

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
ssl, _, err := mgmt.Database.UpdateSSLEnforcementConfig(ctx, "proj_ref_exemplo", supabase.SSLEnforcementRequest{
	RequestedConfig: supabase.SSLEnforcementRequestRequestedConfig{Database: true},
})
if err != nil {
	return err
}
fmt.Println(ssl.AppliedSuccessfully)
```

### Database.UpsertMigration

Registra ou atualiza uma entrada na tabela de histórico de migrações sem executar o SQL.

**Quando usar:** Repare o histórico de migrações após aplicar mudanças manualmente no banco.

**Rota da API:** `PUT /v1/projects/{ref}/database/migrations`

```go
func (s *DatabaseService) UpsertMigration(ctx context.Context, ref string, body UpsertMigrationBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.Name` | `*string` | Não | Nome exibido em upsert migration. |
| `body.Query` | `string` | Sim | Instrução SQL enviada ao banco de dados. |
| `body.Rollback` | `*string` | Não | Campo de configuração ou resposta referente a rollback em upsert migration. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o upsert no histórico.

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
name := "baseline_schema"
if _, err := mgmt.Database.UpsertMigration(ctx, "proj_ref_exemplo", supabase.UpsertMigrationBody{
	Name:  &name,
	Query: "select 1;",
}); err != nil {
	return err
}
```

