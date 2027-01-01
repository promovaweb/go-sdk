# Organizations (Supabase SDK para Go)

Gestão de organizações, membros, entitlements de plano e reivindicação de projetos.

### Organizations.ClaimProjectByOrganization

Conclui a transferência de um projeto para a organização informada usando o código de reivindicação.

**Quando usar:** Execute após validar os detalhes em GetOrganizationProjectClaim.

**Rota da API:** `POST /v1/organizations/{slug}/project-claim/{token}`

```go
func (s *OrganizationsService) ClaimProjectByOrganization(ctx context.Context, slug string, token string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug único da organização destino. |
| `token` | `string` | Sim | Token de reivindicação gerado pelo projeto origem. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a transferência.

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
if _, err := mgmt.Organizations.ClaimProjectByOrganization(ctx, "minha-org", "tok_claim_exemplo"); err != nil {
	return err
}
```

### Organizations.CreateOrganization

Cria uma nova organização na conta Supabase.

**Quando usar:** Provisione uma organização separada para um cliente, unidade de negócio ou ambiente.

**Rota da API:** `POST /v1/organizations`

```go
func (s *OrganizationsService) CreateOrganization(ctx context.Context, body CreateOrganizationV1) (*OrganizationResponseV1, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `body.Name` | `string` | Sim | Nome exibido em create organization. |

**Retorno:** `(*OrganizationResponseV1, *Response, error)`. OrganizationResponseV1 com ID, Slug e Name.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único no contexto de organization response. |
| `Name` | `string` | Nome exibido em organization response. |
| `Slug` | `string` | Identificador textual curto (slug) em organization response. |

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
org, _, err := mgmt.Organizations.CreateOrganization(ctx, supabase.CreateOrganizationV1{Name: "Equipe Produto"})
if err != nil {
	return err
}
fmt.Println(org.ID, org.Slug)
```

### Organizations.GetOrganization

Consulta nome, plano de assinatura e dados principais de uma organização pelo slug.

**Quando usar:** Verifique o plano contratado (free, pro, team, enterprise) da organização.

**Rota da API:** `GET /v1/organizations/{slug}`

```go
func (s *OrganizationsService) GetOrganization(ctx context.Context, slug string) (*OrganizationSlugResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug único da organização. |

**Retorno:** `(*OrganizationSlugResponse, *Response, error)`. OrganizationSlugResponse com plano e metadados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AllowedReleaseChannels` | `[]string` | Campo de configuração ou resposta referente a allowed release channels em organization slug. |
| `ID` | `string` | Identificador único no contexto de organization slug. |
| `Name` | `string` | Nome exibido em organization slug. |
| `OptInTags` | `[]json.RawMessage` | Campo de configuração ou resposta referente a opt in tags em organization slug. |
| `Plan` | `string` | Campo de configuração ou resposta referente a plan em organization slug. |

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
org, _, err := mgmt.Organizations.GetOrganization(ctx, "minha-org")
if err != nil {
	return err
}
fmt.Println(org.Name, org.Plan)
```

### Organizations.GetOrganizationEntitlements

Lista os direitos e limites liberados pelo plano da organização.

**Quando usar:** Confira antes de tentar ativar recursos pagos como branching, PITR ou domínios personalizados.

**Rota da API:** `GET /v1/organizations/{slug}/entitlements`

```go
func (s *OrganizationsService) GetOrganizationEntitlements(ctx context.Context, slug string) (*ListEntitlementsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug único da organização. |

**Retorno:** `(*ListEntitlementsResponse, *Response, error)`. ListEntitlementsResponse com cada recurso e limite.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Entitlements` | `[]ListEntitlementsResponseEntitlementsItem` | Campo de configuração ou resposta referente a entitlements em list entitlements. |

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
res, _, err := mgmt.Organizations.GetOrganizationEntitlements(ctx, "minha-org")
if err != nil {
	return err
}
fmt.Println(len(res.Entitlements))
```

### Organizations.GetOrganizationProjectClaim

Inspeciona a prévia (avisos, erros e impacto de plano) antes de reivindicar um projeto para a organização.

**Quando usar:** Valide se a organização atende às condições antes de chamar ClaimProjectByOrganization.

**Rota da API:** `GET /v1/organizations/{slug}/project-claim/{token}`

```go
func (s *OrganizationsService) GetOrganizationProjectClaim(ctx context.Context, slug string, token string) (*OrganizationProjectClaimResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug da organização destino. |
| `token` | `string` | Sim | Token de reivindicação do projeto. |

**Retorno:** `(*OrganizationProjectClaimResponse, *Response, error)`. OrganizationProjectClaimResponse com Preview e Project.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em organization project claim. |
| `CreatedBy` | `string` | Campo de configuração ou resposta referente a created by em organization project claim. |
| `ExpiresAt` | `string` | Instante de expiração em organization project claim. |
| `Preview` | `OrganizationProjectClaimResponsePreview` | Campo de configuração ou resposta referente a preview em organization project claim. |
| `Project` | `OrganizationProjectClaimResponseProject` | Campo de configuração ou resposta referente a project em organization project claim. |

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
claim, _, err := mgmt.Organizations.GetOrganizationProjectClaim(ctx, "minha-org", "tok_claim_exemplo")
if err != nil {
	return err
}
fmt.Println(claim.Preview.Valid, claim.Project.Ref)
```

### Organizations.ListOrganizationMembers

Lista os membros da organização, seus papéis e se possuem MFA ativado.

**Quando usar:** Audite acessos da equipe e conformidade de autenticação multifator.

**Rota da API:** `GET /v1/organizations/{slug}/members`

```go
func (s *OrganizationsService) ListOrganizationMembers(ctx context.Context, slug string) ([]OrganizationMemberResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `slug` | `string` | Sim | Slug da organização. |

**Retorno:** `([]OrganizationMemberResponse, *Response, error)`. Slice de OrganizationMemberResponse.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AvatarURL` | `string` | Campo de configuração ou resposta referente a avatar URL em organization member. |
| `Email` | `string` | Endereço de e-mail utilizado em organization member. |
| `MFAEnabled` | `bool` | Campo de configuração ou resposta referente a MFA enabled em organization member. |
| `RoleName` | `string` | Campo de configuração ou resposta referente a role name em organization member. |
| `UserID` | `string` | Identificador único do usuário. |
| `UserName` | `string` | Campo de configuração ou resposta referente a user name em organization member. |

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
members, _, err := mgmt.Organizations.ListOrganizationMembers(ctx, "minha-org")
if err != nil {
	return err
}
fmt.Println(len(members))
```

### Organizations.ListOrganizations

Lista todas as organizações acessíveis pela conta autenticada.

**Quando usar:** Descubra o slug da organização antes de criar projetos ou consultar membros.

**Rota da API:** `GET /v1/organizations`

```go
func (s *OrganizationsService) ListOrganizations(ctx context.Context) ([]OrganizationResponseV1, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `([]OrganizationResponseV1, *Response, error)`. Slice de OrganizationResponseV1.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único no contexto de organization response. |
| `Name` | `string` | Nome exibido em organization response. |
| `Slug` | `string` | Identificador textual curto (slug) em organization response. |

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
orgs, _, err := mgmt.Organizations.ListOrganizations(ctx)
if err != nil {
	return err
}
fmt.Println(len(orgs))
```

