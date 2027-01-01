# Roles (n8n SDK para Go)

Criação e gestão de papéis customizados e regras de mapeamento automático de SSO/LDAP para papéis (Enterprise).

### Roles.Create

Cria um novo papel customizado com conjunto específico de escopos de permissão (Enterprise).

**Quando usar:** Use quando os papéis padrão do n8n não atendem à separação de funções da sua equipe.

**Rota da API:** `POST /roles` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) Create(ctx context.Context, in Role, opts ...CallOption) (*Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Slug` | `string` | Não | Identificador slug único do papel. |
| `in.DisplayName` | `string` | Sim | Nome legível exibido na interface. |
| `in.Description.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.Description.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.Description.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.RoleType` | `string` | Não | Tipo do papel ("global" ou "project"). |
| `in.Scopes` | `[]string` | Sim | Lista de escopos de permissão concedidos. |
| `in.SystemRole` | `bool` | Não | Indica se é um papel nativo do sistema. |
| `in.Licensed` | `bool` | Não | Indica se o papel está liberado pela licença ativa. |
| `in.UsedByUsers` | `int` | Não | Quantidade de usuários com este papel quando withUsageCount é ligado. |
| `in.UsedByProjects` | `int` | Não | Quantidade de projetos usando este papel quando withUsageCount é ligado. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Role, *Response, error)`. Devolve o Role criado com slug gerado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Slug` | `string` | Identificador slug único do papel. |
| `DisplayName` | `string` | Nome legível exibido na interface. |
| `Description` | `Nullable[string]` | Descrição opcional anulável do papel. |
| `RoleType` | `string` | Tipo do papel ("global" ou "project"). |
| `Scopes` | `[]string` | Lista de escopos de permissão concedidos. |
| `SystemRole` | `bool` | Indica se é um papel nativo do sistema. |
| `Licensed` | `bool` | Indica se o papel está liberado pela licença ativa. |
| `UsedByUsers` | `int` | Quantidade de usuários com este papel quando withUsageCount é ligado. |
| `UsedByProjects` | `int` | Quantidade de projetos usando este papel quando withUsageCount é ligado. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
role, _, err := client.Roles.Create(ctx, n8n.Role{
	DisplayName: "Auditor Somente Leitura",
	RoleType:    "project",
	Scopes:      []string{"workflow:read", "execution:read"},
})
if err != nil {
	return err
}
fmt.Println(role.Slug)
```

### Roles.CreateMappingRule

Cria uma regra que atribui automaticamente um papel com base em atributos de SSO ou LDAP (Enterprise).

**Quando usar:** Use para provisionar permissões automáticas de usuários vindos do provedor de identidade.

**Rota da API:** `POST /role-mapping-rules` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) CreateMappingRule(ctx context.Context, in RoleMappingRule, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único da regra. |
| `in.Type` | `string` | Sim | Escopo da regra ("instance" ou "project"). |
| `in.Role` | `string` | Sim | Slug do papel atribuído quando a expressão casa. |
| `in.Expression` | `string` | Sim | Expressão avaliada sobre os atributos (claims) do usuário. |
| `in.Order` | `int` | Não | Índice de prioridade na avaliação. |
| `in.ProjectIDs` | `[]string` | Não | Projetos alvo quando Type é "project". |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*RoleMappingRule, *Response, error)`. Devolve a RoleMappingRule criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da regra. |
| `Type` | `string` | Escopo da regra ("instance" ou "project"). |
| `Role` | `string` | Slug do papel atribuído quando a expressão casa. |
| `Expression` | `string` | Expressão avaliada sobre os atributos (claims) do usuário. |
| `Order` | `int` | Índice de prioridade na avaliação. |
| `ProjectIDs` | `[]string` | Projetos alvo quando Type é "project". |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
rule, _, err := client.Roles.CreateMappingRule(ctx, n8n.RoleMappingRule{
	Type:       "instance",
	Role:       "global:member",
	Expression: "groups.includes('operacoes')",
})
if err != nil {
	return err
}
fmt.Println(rule.ID)
```

### Roles.Delete

Exclui permanentemente um papel customizado pelo slug, podendo reatribuir usuários afetados para reassignRoleSlug (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover um papel customizado obsoleto migrando seus usuários com segurança.

**Rota da API:** `DELETE /roles/{roleSlug}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) Delete(ctx context.Context, roleSlug, reassignRoleSlug string, opts ...CallOption) (*Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `roleSlug` | `string` | Sim | Slug do papel customizado a excluir. |
| `reassignRoleSlug` | `string` | Sim | Slug opcional do papel substituto para os usuários afetados. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Role, *Response, error)`. Devolve o resumo do Role excluído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Slug` | `string` | Identificador slug único do papel. |
| `DisplayName` | `string` | Nome legível exibido na interface. |
| `Description` | `Nullable[string]` | Descrição opcional anulável do papel. |
| `RoleType` | `string` | Tipo do papel ("global" ou "project"). |
| `Scopes` | `[]string` | Lista de escopos de permissão concedidos. |
| `SystemRole` | `bool` | Indica se é um papel nativo do sistema. |
| `Licensed` | `bool` | Indica se o papel está liberado pela licença ativa. |
| `UsedByUsers` | `int` | Quantidade de usuários com este papel quando withUsageCount é ligado. |
| `UsedByProjects` | `int` | Quantidade de projetos usando este papel quando withUsageCount é ligado. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
role, _, err := client.Roles.Delete(ctx, "project:auditor", "project:viewer")
if err != nil {
	return err
}
fmt.Println(role.Slug)
```

### Roles.DeleteMappingRule

Exclui permanentemente uma regra de mapeamento de papel pelo ID (Enterprise). Nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover uma regra de SSO/LDAP que não deve mais atribuir acessos.

**Rota da API:** `DELETE /role-mapping-rules/{ruleID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) DeleteMappingRule(ctx context.Context, ruleID string, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ruleID` | `string` | Sim | Identificador da regra a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*RoleMappingRule, *Response, error)`. Devolve a RoleMappingRule excluída.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da regra. |
| `Type` | `string` | Escopo da regra ("instance" ou "project"). |
| `Role` | `string` | Slug do papel atribuído quando a expressão casa. |
| `Expression` | `string` | Expressão avaliada sobre os atributos (claims) do usuário. |
| `Order` | `int` | Índice de prioridade na avaliação. |
| `ProjectIDs` | `[]string` | Projetos alvo quando Type é "project". |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
rule, _, err := client.Roles.DeleteMappingRule(ctx, "rule_exemplo_001")
if err != nil {
	return err
}
fmt.Println(rule.ID)
```

### Roles.Get

Consulta detalhes e escopos de um papel pelo slug, com contagem opcional de uso (Enterprise).

**Quando usar:** Use para verificar quais permissões um papel concede e quantos usuários o utilizam.

**Rota da API:** `GET /roles/{roleSlug}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) Get(ctx context.Context, roleSlug string, withUsageCount *bool) (*Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `roleSlug` | `string` | Sim | Slug do papel consultado. |
| `withUsageCount` | `*bool` | Não | Quando ligado, inclui quantos usuários e projetos usam este papel. |

**Retorno:** `(*Role, *Response, error)`. Devolve o Role encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Slug` | `string` | Identificador slug único do papel. |
| `DisplayName` | `string` | Nome legível exibido na interface. |
| `Description` | `Nullable[string]` | Descrição opcional anulável do papel. |
| `RoleType` | `string` | Tipo do papel ("global" ou "project"). |
| `Scopes` | `[]string` | Lista de escopos de permissão concedidos. |
| `SystemRole` | `bool` | Indica se é um papel nativo do sistema. |
| `Licensed` | `bool` | Indica se o papel está liberado pela licença ativa. |
| `UsedByUsers` | `int` | Quantidade de usuários com este papel quando withUsageCount é ligado. |
| `UsedByProjects` | `int` | Quantidade de projetos usando este papel quando withUsageCount é ligado. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
usage := true
role, _, err := client.Roles.Get(ctx, "project:admin", &usage)
if err != nil {
	return err
}
fmt.Println(role.DisplayName, role.UsedByUsers)
```

### Roles.List

Lista todos os papéis globais e de projeto disponíveis na instância (Enterprise).

**Quando usar:** Use para montar seletores de papel ou auditar permissões.

**Rota da API:** `GET /roles` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) List(ctx context.Context, withUsageCount *bool) (*RolesListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `withUsageCount` | `*bool` | Não | Quando ligado, inclui contagem de usuários e projetos por papel. |

**Retorno:** `(*RolesListResponse, *Response, error)`. Devolve RolesListResponse separado em papéis globais e de projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Global` | `[]Role` | Lista de papéis em nível de instância. |
| `Project` | `[]Role` | Lista de papéis em nível de projeto. |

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
usage := true
res, _, err := client.Roles.List(ctx, &usage)
if err != nil {
	return err
}
fmt.Println(len(res.Global), len(res.Project))
```

### Roles.ListMappingRules

Lista uma página de regras de mapeamento de papel de SSO/LDAP (Enterprise).

**Quando usar:** Use para conferir a ordem de avaliação e as expressões cadastradas.

**Rota da API:** `GET /role-mapping-rules` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) ListMappingRules(ctx context.Context, opts RoleMappingRuleListOptions) (Page[RoleMappingRule], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Type` | `string` | Não | Filtra regras por "instance" ou "project". |

**Retorno:** `(Page[RoleMappingRule], *Response, error)`. Devolve Page[RoleMappingRule] com as regras e NextCursor.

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
page, _, err := client.Roles.ListMappingRules(ctx, n8n.RoleMappingRuleListOptions{Type: "instance"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Roles.MoveMappingRule

Reordena uma regra de mapeamento de papel para uma nova posição de prioridade (Enterprise).

**Quando usar:** Use para garantir que regras mais específicas sejam avaliadas antes das genéricas.

**Rota da API:** `POST /role-mapping-rules/{ruleID}/move` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) MoveMappingRule(ctx context.Context, ruleID string, in RoleMappingRuleMoveRequest, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ruleID` | `string` | Sim | Identificador da regra a mover. |
| `in.TargetIndex` | `int` | Sim | Índice alvo baseado em zero na ordem de avaliação. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*RoleMappingRule, *Response, error)`. Devolve a RoleMappingRule com o novo Order.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da regra. |
| `Type` | `string` | Escopo da regra ("instance" ou "project"). |
| `Role` | `string` | Slug do papel atribuído quando a expressão casa. |
| `Expression` | `string` | Expressão avaliada sobre os atributos (claims) do usuário. |
| `Order` | `int` | Índice de prioridade na avaliação. |
| `ProjectIDs` | `[]string` | Projetos alvo quando Type é "project". |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
rule, _, err := client.Roles.MoveMappingRule(ctx, "rule_exemplo_001", n8n.RoleMappingRuleMoveRequest{TargetIndex: 0})
if err != nil {
	return err
}
fmt.Println(rule.Order)
```

### Roles.Update

Atualiza nome, descrição ou escopos de um papel customizado (Enterprise).

**Quando usar:** Use para ajustar as permissões de um papel customizado existente.

**Rota da API:** `PUT /roles/{roleSlug}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) Update(ctx context.Context, roleSlug string, in RoleUpdate, opts ...CallOption) (*Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `roleSlug` | `string` | Sim | Slug do papel customizado. |
| `in.DisplayName` | `string` | Não | Novo nome de exibição do papel. |
| `in.Description.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.Description.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.Description.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.Scopes` | `[]string` | Não | Substitui a lista de escopos de permissão. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Role, *Response, error)`. Devolve o Role atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Slug` | `string` | Identificador slug único do papel. |
| `DisplayName` | `string` | Nome legível exibido na interface. |
| `Description` | `Nullable[string]` | Descrição opcional anulável do papel. |
| `RoleType` | `string` | Tipo do papel ("global" ou "project"). |
| `Scopes` | `[]string` | Lista de escopos de permissão concedidos. |
| `SystemRole` | `bool` | Indica se é um papel nativo do sistema. |
| `Licensed` | `bool` | Indica se o papel está liberado pela licença ativa. |
| `UsedByUsers` | `int` | Quantidade de usuários com este papel quando withUsageCount é ligado. |
| `UsedByProjects` | `int` | Quantidade de projetos usando este papel quando withUsageCount é ligado. |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
role, _, err := client.Roles.Update(ctx, "project:auditor", n8n.RoleUpdate{
	DisplayName: "Auditor Técnico",
	Scopes:      []string{"workflow:read", "execution:read"},
})
if err != nil {
	return err
}
fmt.Println(role.DisplayName)
```

### Roles.UpdateMappingRule

Atualiza o papel atribuído, a expressão ou os projetos alvo de uma regra de mapeamento (Enterprise).

**Quando usar:** Use para corrigir uma expressão de claim ou trocar o papel atribuído por uma regra.

**Rota da API:** `PATCH /role-mapping-rules/{ruleID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *RolesService) UpdateMappingRule(ctx context.Context, ruleID string, in RoleMappingRuleUpdate, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ruleID` | `string` | Sim | Identificador da regra a atualizar. |
| `in.Role` | `string` | Não | Novo slug de papel atribuído. |
| `in.Expression` | `string` | Não | Nova expressão de correspondência. |
| `in.ProjectIDs` | `[]string` | Não | Nova lista de projetos alvo. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*RoleMappingRule, *Response, error)`. Devolve a RoleMappingRule atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da regra. |
| `Type` | `string` | Escopo da regra ("instance" ou "project"). |
| `Role` | `string` | Slug do papel atribuído quando a expressão casa. |
| `Expression` | `string` | Expressão avaliada sobre os atributos (claims) do usuário. |
| `Order` | `int` | Índice de prioridade na avaliação. |
| `ProjectIDs` | `[]string` | Projetos alvo quando Type é "project". |
| `CreatedAt` | `*time.Time` | Data e hora de criação. |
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
rule, _, err := client.Roles.UpdateMappingRule(ctx, "rule_exemplo_001", n8n.RoleMappingRuleUpdate{
	Role:       "global:admin",
	Expression: "groups.includes('plataforma')",
})
if err != nil {
	return err
}
fmt.Println(rule.Role)
```

