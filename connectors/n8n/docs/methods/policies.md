# Policies (n8n SDK para Go)

Políticas de governança de tipos de nó e tipos de credencial por instância, projeto, documento reutilizável e anexo (Enterprise).

### Policies.CreateCredentialTypePolicyDocument

Cria um documento reutilizável de política de tipos de credencial (Enterprise).

**Quando usar:** Use para definir listas padronizadas de credenciais permitidas ou bloqueadas na organização.

**Rota da API:** `POST /credential-type-policies/policies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) CreateCredentialTypePolicyDocument(ctx context.Context, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único do documento. |
| `in.Kind` | `string` | Não | Tipo do documento de política. |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.Version` | `int` | Não | Versão de controle de concorrência. |
| `in.UpdatedBy` | `string` | Não | Identificador do usuário que fez a última edição. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyDocumentWriteResult, *Response, error)`. Devolve PolicyDocumentWriteResult com o documento criado e eventuais avisos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Policy` | `PolicyDocument` | Documento de política salvo. |
| `Warnings` | `[]PolicyWarning` | Avisos não bloqueantes detectados nas regras. |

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
res, _, err := client.Policies.CreateCredentialTypePolicyDocument(ctx, n8n.PolicyDocument{
	Rules: []n8n.PolicyRule{{ID: "r1", Action: "allow", Selector: n8n.PolicySelector{Kind: "name", Value: "httpHeaderAuth"}}},
})
if err != nil {
	return err
}
fmt.Println(res.Policy.ID)
```

### Policies.CreateNodeTypePolicyDocument

Cria um documento reutilizável de política de tipos de nó (Enterprise).

**Quando usar:** Use para padronizar quais nós podem ou não ser usados nos workflows da empresa.

**Rota da API:** `POST /node-type-policies/policies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) CreateNodeTypePolicyDocument(ctx context.Context, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único do documento. |
| `in.Kind` | `string` | Não | Tipo do documento de política. |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.Version` | `int` | Não | Versão de controle de concorrência. |
| `in.UpdatedBy` | `string` | Não | Identificador do usuário que fez a última edição. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyDocumentWriteResult, *Response, error)`. Devolve PolicyDocumentWriteResult com o documento criado e avisos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Policy` | `PolicyDocument` | Documento de política salvo. |
| `Warnings` | `[]PolicyWarning` | Avisos não bloqueantes detectados nas regras. |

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
res, _, err := client.Policies.CreateNodeTypePolicyDocument(ctx, n8n.PolicyDocument{
	Rules: []n8n.PolicyRule{{ID: "r1", Action: "deny", Selector: n8n.PolicySelector{Kind: "name", Value: "n8n-nodes-base.executeCommand"}}},
})
if err != nil {
	return err
}
fmt.Println(res.Policy.ID)
```

### Policies.DeleteCredentialTypePolicyDocument

Exclui permanentemente um documento de política de tipos de credencial (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover um documento de política de credenciais fora de uso.

**Rota da API:** `DELETE /credential-type-policies/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) DeleteCredentialTypePolicyDocument(ctx context.Context, policyID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | Identificador do documento de política. |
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
if _, err := client.Policies.DeleteCredentialTypePolicyDocument(ctx, "pdoc_exemplo_001"); err != nil {
	return err
}
```

### Policies.DeleteNodeTypePolicyDocument

Exclui permanentemente um documento de política de tipos de nó (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover um documento de política de nós fora de uso.

**Rota da API:** `DELETE /node-type-policies/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) DeleteNodeTypePolicyDocument(ctx context.Context, policyID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | Identificador do documento de política. |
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
if _, err := client.Policies.DeleteNodeTypePolicyDocument(ctx, "pdoc_exemplo_002"); err != nil {
	return err
}
```

### Policies.GetCredentialTypeInstancePolicy

Consulta a política efetiva de tipos de credencial em nível de instância (Enterprise).

**Quando usar:** Use para auditar quais tipos de credencial estão liberados ou bloqueados globalmente.

**Rota da API:** `GET /credential-type-policies/instance` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetCredentialTypeInstancePolicy(ctx context.Context) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective com ação padrão, regras e versão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.GetCredentialTypeInstancePolicy(ctx)
if err != nil {
	return err
}
fmt.Println(pol.DefaultAction, len(pol.Rules))
```

### Policies.GetCredentialTypePolicyAttachments

Consulta os documentos de política de credencial anexados a um escopo específico (Enterprise).

**Quando usar:** Use para ver a ordem de prioridade e pisos (floor) de políticas de credencial num escopo.

**Rota da API:** `GET /credential-type-policies/scopes/{scopeID}/attachments` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetCredentialTypePolicyAttachments(ctx context.Context, scopeID string) (*PolicyAttachments, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `scopeID` | `string` | Sim | Identificador do escopo consultado. |

**Retorno:** `(*PolicyAttachments, *Response, error)`. Devolve PolicyAttachments com a lista ordenada de anexos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attachments` | `[]PolicyAttachment` | Lista de documentos anexados por ordem de prioridade. |
| `Version` | `int` | Número de versão para controle otimista de concorrência. |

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
att, _, err := client.Policies.GetCredentialTypePolicyAttachments(ctx, "scope_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(att.Attachments))
```

### Policies.GetCredentialTypePolicyDocument

Busca um documento de política de tipos de credencial pelo ID (Enterprise).

**Quando usar:** Use para inspecionar as regras e a versão atual antes de editar o documento.

**Rota da API:** `GET /credential-type-policies/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetCredentialTypePolicyDocument(ctx context.Context, policyID string) (*PolicyDocument, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | Identificador do documento de política. |

**Retorno:** `(*PolicyDocument, *Response, error)`. Devolve o PolicyDocument encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do documento. |
| `Kind` | `string` | Tipo do documento de política. |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras do documento. |
| `Version` | `int` | Versão de controle de concorrência. |
| `UpdatedBy` | `string` | Identificador do usuário que fez a última edição. |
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
doc, _, err := client.Policies.GetCredentialTypePolicyDocument(ctx, "pdoc_exemplo_001")
if err != nil {
	return err
}
fmt.Println(doc.Version, len(doc.Rules))
```

### Policies.GetCredentialTypeProjectPolicy

Consulta a política efetiva de tipos de credencial aplicada a um projeto (Enterprise).

**Quando usar:** Use para verificar as regras de credenciais vigentes para um projeto específico.

**Rota da API:** `GET /credential-type-policies/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetCredentialTypeProjectPolicy(ctx context.Context, projectID string) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective do projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.GetCredentialTypeProjectPolicy(ctx, "proj_exemplo_001")
if err != nil {
	return err
}
fmt.Println(pol.DefaultAction)
```

### Policies.GetNodeTypeInstancePolicy

Consulta a política efetiva de tipos de nó em nível de instância (Enterprise).

**Quando usar:** Use para auditar quais nós estão bloqueados ou permitidos globalmente.

**Rota da API:** `GET /node-type-policies/instance` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetNodeTypeInstancePolicy(ctx context.Context) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective de tipos de nó da instância.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.GetNodeTypeInstancePolicy(ctx)
if err != nil {
	return err
}
fmt.Println(pol.DefaultAction, len(pol.Rules))
```

### Policies.GetNodeTypePolicyAttachments

Consulta os documentos de política de tipos de nó anexados a um escopo (Enterprise).

**Quando usar:** Use para verificar quais políticas de nó incidem sobre um escopo e em qual prioridade.

**Rota da API:** `GET /node-type-policies/scopes/{scopeID}/attachments` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetNodeTypePolicyAttachments(ctx context.Context, scopeID string) (*PolicyAttachments, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `scopeID` | `string` | Sim | Identificador do escopo consultado. |

**Retorno:** `(*PolicyAttachments, *Response, error)`. Devolve PolicyAttachments do escopo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attachments` | `[]PolicyAttachment` | Lista de documentos anexados por ordem de prioridade. |
| `Version` | `int` | Número de versão para controle otimista de concorrência. |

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
att, _, err := client.Policies.GetNodeTypePolicyAttachments(ctx, "scope_exemplo_001")
if err != nil {
	return err
}
fmt.Println(len(att.Attachments))
```

### Policies.GetNodeTypePolicyDocument

Busca um documento de política de tipos de nó pelo ID (Enterprise).

**Quando usar:** Use para ler as regras e a versão do documento antes de alterá-lo.

**Rota da API:** `GET /node-type-policies/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetNodeTypePolicyDocument(ctx context.Context, policyID string) (*PolicyDocument, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | Identificador do documento de política. |

**Retorno:** `(*PolicyDocument, *Response, error)`. Devolve o PolicyDocument encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do documento. |
| `Kind` | `string` | Tipo do documento de política. |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras do documento. |
| `Version` | `int` | Versão de controle de concorrência. |
| `UpdatedBy` | `string` | Identificador do usuário que fez a última edição. |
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
doc, _, err := client.Policies.GetNodeTypePolicyDocument(ctx, "pdoc_exemplo_002")
if err != nil {
	return err
}
fmt.Println(doc.Version)
```

### Policies.GetNodeTypeProjectPolicy

Consulta a política efetiva de tipos de nó aplicada a um projeto (Enterprise).

**Quando usar:** Use para conferir restrições de nós válidas em um projeto específico.

**Rota da API:** `GET /node-type-policies/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) GetNodeTypeProjectPolicy(ctx context.Context, projectID string) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective do projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.GetNodeTypeProjectPolicy(ctx, "proj_exemplo_001")
if err != nil {
	return err
}
fmt.Println(pol.DefaultAction)
```

### Policies.ListCredentialTypePolicyDocuments

Lista uma página de documentos de política de tipos de credencial (Enterprise).

**Quando usar:** Use para inventariar todos os documentos de política de credenciais disponíveis.

**Rota da API:** `GET /credential-type-policies/policies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) ListCredentialTypePolicyDocuments(ctx context.Context, opts ListOptions) (Page[PolicyDocument], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[PolicyDocument], *Response, error)`. Devolve Page[PolicyDocument] com os documentos e NextCursor.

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
page, _, err := client.Policies.ListCredentialTypePolicyDocuments(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Policies.ListNodeTypePolicyDocuments

Lista uma página de documentos de política de tipos de nó (Enterprise).

**Quando usar:** Use para inventariar todos os documentos de política de nós disponíveis.

**Rota da API:** `GET /node-type-policies/policies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) ListNodeTypePolicyDocuments(ctx context.Context, opts ListOptions) (Page[PolicyDocument], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[PolicyDocument], *Response, error)`. Devolve Page[PolicyDocument] com os documentos e NextCursor.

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
page, _, err := client.Policies.ListNodeTypePolicyDocuments(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Policies.PutCredentialTypeInstancePolicy

Atualiza a política global de tipos de credencial da instância (Enterprise).

**Quando usar:** Use para definir a regra padrão e exceções de credenciais para toda a instância.

**Rota da API:** `PUT /credential-type-policies/instance` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) PutCredentialTypeInstancePolicy(ctx context.Context, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.DefaultAction` | `string` | Sim | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.ScopeID` | `string` | Não | Identificador do escopo, quando devolvido. |
| `in.Version` | `int` | Sim | Versão de concorrência otimista. |
| `in.Warnings.Kind` | `string` | Sim | Categoria do aviso ("shadowed", "notLoaded" ou "blockedByInstance"). |
| `in.Warnings.RuleID` | `string` | Sim | Identificador da regra afetada. |
| `in.Warnings.ShadowedByRuleID` | `string` | Não | Identificador da regra anterior que ofuscou esta, quando Kind é "shadowed". |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective atualizado com eventuais avisos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.PutCredentialTypeInstancePolicy(ctx, n8n.PolicyEffective{
	DefaultAction: "allow",
	Rules:         []n8n.PolicyRule{},
})
if err != nil {
	return err
}
fmt.Println(pol.Version)
```

### Policies.PutCredentialTypeProjectPolicy

Atualiza a política de tipos de credencial de um projeto específico (Enterprise).

**Quando usar:** Use para restringir ou delegar tipos de credencial em um projeto.

**Rota da API:** `PUT /credential-type-policies/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) PutCredentialTypeProjectPolicy(ctx context.Context, projectID string, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `in.DefaultAction` | `string` | Sim | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.ScopeID` | `string` | Não | Identificador do escopo, quando devolvido. |
| `in.Version` | `int` | Sim | Versão de concorrência otimista. |
| `in.Warnings.Kind` | `string` | Sim | Categoria do aviso ("shadowed", "notLoaded" ou "blockedByInstance"). |
| `in.Warnings.RuleID` | `string` | Sim | Identificador da regra afetada. |
| `in.Warnings.ShadowedByRuleID` | `string` | Não | Identificador da regra anterior que ofuscou esta, quando Kind é "shadowed". |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective salvo no projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.PutCredentialTypeProjectPolicy(ctx, "proj_exemplo_001", n8n.PolicyEffective{
	DefaultAction: "delegate",
	Rules:         []n8n.PolicyRule{},
})
if err != nil {
	return err
}
fmt.Println(pol.DefaultAction)
```

### Policies.PutNodeTypeInstancePolicy

Atualiza a política global de tipos de nó da instância (Enterprise).

**Quando usar:** Use para bloquear nós perigosos (como execução de comandos) em toda a instância.

**Rota da API:** `PUT /node-type-policies/instance` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) PutNodeTypeInstancePolicy(ctx context.Context, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.DefaultAction` | `string` | Sim | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.ScopeID` | `string` | Não | Identificador do escopo, quando devolvido. |
| `in.Version` | `int` | Sim | Versão de concorrência otimista. |
| `in.Warnings.Kind` | `string` | Sim | Categoria do aviso ("shadowed", "notLoaded" ou "blockedByInstance"). |
| `in.Warnings.RuleID` | `string` | Sim | Identificador da regra afetada. |
| `in.Warnings.ShadowedByRuleID` | `string` | Não | Identificador da regra anterior que ofuscou esta, quando Kind é "shadowed". |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.PutNodeTypeInstancePolicy(ctx, n8n.PolicyEffective{
	DefaultAction: "allow",
	Rules:         []n8n.PolicyRule{{ID: "r1", Action: "deny", Selector: n8n.PolicySelector{Kind: "name", Value: "n8n-nodes-base.executeCommand"}}},
})
if err != nil {
	return err
}
fmt.Println(pol.Version)
```

### Policies.PutNodeTypeProjectPolicy

Atualiza a política de tipos de nó de um projeto específico (Enterprise).

**Quando usar:** Use para aplicar regras de nós sob medida a um projeto.

**Rota da API:** `PUT /node-type-policies/projects/{projectID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) PutNodeTypeProjectPolicy(ctx context.Context, projectID string, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `projectID` | `string` | Sim | Identificador do projeto. |
| `in.DefaultAction` | `string` | Sim | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.ScopeID` | `string` | Não | Identificador do escopo, quando devolvido. |
| `in.Version` | `int` | Sim | Versão de concorrência otimista. |
| `in.Warnings.Kind` | `string` | Sim | Categoria do aviso ("shadowed", "notLoaded" ou "blockedByInstance"). |
| `in.Warnings.RuleID` | `string` | Sim | Identificador da regra afetada. |
| `in.Warnings.ShadowedByRuleID` | `string` | Não | Identificador da regra anterior que ofuscou esta, quando Kind é "shadowed". |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyEffective, *Response, error)`. Devolve PolicyEffective salvo no projeto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultAction` | `string` | Ação padrão quando nenhuma regra casa ("allow", "deny" ou "delegate"). |
| `Rules` | `[]PolicyRule` | Lista ordenada de regras avaliadas. |
| `ScopeID` | `string` | Identificador do escopo, quando devolvido. |
| `Version` | `int` | Versão de concorrência otimista. |
| `Warnings` | `[]PolicyWarning` | Avisos detectados na política. |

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
pol, _, err := client.Policies.PutNodeTypeProjectPolicy(ctx, "proj_exemplo_001", n8n.PolicyEffective{
	DefaultAction: "delegate",
	Rules:         []n8n.PolicyRule{},
})
if err != nil {
	return err
}
fmt.Println(pol.DefaultAction)
```

### Policies.ReplaceCredentialTypePolicyAttachments

Substitui todos os anexos de documentos de política de credencial em um escopo (Enterprise).

**Quando usar:** Use para anexar ou reordenar documentos de política de credencial num projeto ou escopo.

**Rota da API:** `PUT /credential-type-policies/scopes/{scopeID}/attachments` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) ReplaceCredentialTypePolicyAttachments(ctx context.Context, scopeID string, in PolicyAttachments, opts ...CallOption) (*PolicyAttachments, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `scopeID` | `string` | Sim | Identificador do escopo alvo. |
| `in.Attachments.PolicyID` | `string` | Sim | Identificador do documento de política anexado. |
| `in.Attachments.Priority` | `int` | Sim | Ordem de precedência na avaliação. |
| `in.Attachments.IsFloor` | `bool` | Sim | Quando ligado, impede que escopos filhos enfraqueçam esta política. |
| `in.Attachments.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Attachments.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Attachments.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Attachments.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.Version` | `int` | Sim | Número de versão para controle otimista de concorrência. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyAttachments, *Response, error)`. Devolve PolicyAttachments atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attachments` | `[]PolicyAttachment` | Lista de documentos anexados por ordem de prioridade. |
| `Version` | `int` | Número de versão para controle otimista de concorrência. |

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
att, _, err := client.Policies.ReplaceCredentialTypePolicyAttachments(ctx, "scope_exemplo_001", n8n.PolicyAttachments{
	Attachments: []n8n.PolicyAttachment{{PolicyID: "pdoc_exemplo_001", Priority: 1}},
})
if err != nil {
	return err
}
fmt.Println(att.Version)
```

### Policies.ReplaceNodeTypePolicyAttachments

Substitui todos os anexos de documentos de política de tipos de nó em um escopo (Enterprise).

**Quando usar:** Use para vincular ou alterar a prioridade dos documentos de política de nó num escopo.

**Rota da API:** `PUT /node-type-policies/scopes/{scopeID}/attachments` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) ReplaceNodeTypePolicyAttachments(ctx context.Context, scopeID string, in PolicyAttachments, opts ...CallOption) (*PolicyAttachments, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `scopeID` | `string` | Sim | Identificador do escopo alvo. |
| `in.Attachments.PolicyID` | `string` | Sim | Identificador do documento de política anexado. |
| `in.Attachments.Priority` | `int` | Sim | Ordem de precedência na avaliação. |
| `in.Attachments.IsFloor` | `bool` | Sim | Quando ligado, impede que escopos filhos enfraqueçam esta política. |
| `in.Attachments.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Attachments.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Attachments.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Attachments.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.Version` | `int` | Sim | Número de versão para controle otimista de concorrência. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyAttachments, *Response, error)`. Devolve PolicyAttachments atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attachments` | `[]PolicyAttachment` | Lista de documentos anexados por ordem de prioridade. |
| `Version` | `int` | Número de versão para controle otimista de concorrência. |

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
att, _, err := client.Policies.ReplaceNodeTypePolicyAttachments(ctx, "scope_exemplo_001", n8n.PolicyAttachments{
	Attachments: []n8n.PolicyAttachment{{PolicyID: "pdoc_exemplo_002", Priority: 1}},
})
if err != nil {
	return err
}
fmt.Println(att.Version)
```

### Policies.UpdateCredentialTypePolicyDocument

Atualiza as regras de um documento de política de tipos de credencial existente (Enterprise).

**Quando usar:** Use para revisar as regras de um documento reutilizado em vários escopos.

**Rota da API:** `PUT /credential-type-policies/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) UpdateCredentialTypePolicyDocument(ctx context.Context, policyID string, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | Identificador do documento de política. |
| `in.ID` | `string` | Não | Identificador único do documento. |
| `in.Kind` | `string` | Não | Tipo do documento de política. |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.Version` | `int` | Não | Versão de controle de concorrência. |
| `in.UpdatedBy` | `string` | Não | Identificador do usuário que fez a última edição. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyDocumentWriteResult, *Response, error)`. Devolve PolicyDocumentWriteResult com o documento atualizado e avisos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Policy` | `PolicyDocument` | Documento de política salvo. |
| `Warnings` | `[]PolicyWarning` | Avisos não bloqueantes detectados nas regras. |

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
res, _, err := client.Policies.UpdateCredentialTypePolicyDocument(ctx, "pdoc_exemplo_001", n8n.PolicyDocument{
	Rules:   []n8n.PolicyRule{{ID: "r1", Action: "allow", Selector: n8n.PolicySelector{Kind: "name", Value: "httpHeaderAuth"}}},
	Version: 1,
})
if err != nil {
	return err
}
fmt.Println(res.Policy.Version)
```

### Policies.UpdateNodeTypePolicyDocument

Atualiza as regras de um documento de política de tipos de nó existente (Enterprise).

**Quando usar:** Use para revisar regras de nós compartilhadas entre escopos.

**Rota da API:** `PUT /node-type-policies/policies/{policyID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *PoliciesService) UpdateNodeTypePolicyDocument(ctx context.Context, policyID string, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `policyID` | `string` | Sim | Identificador do documento de política. |
| `in.ID` | `string` | Não | Identificador único do documento. |
| `in.Kind` | `string` | Não | Tipo do documento de política. |
| `in.Rules.ID` | `string` | Sim | Identificador único da regra. |
| `in.Rules.Action` | `string` | Sim | Ação aplicada ("allow", "deny" ou "delegate"). |
| `in.Rules.Selector.Kind` | `string` | Sim | Modo de seleção ("name", "package" ou "extends"). |
| `in.Rules.Selector.Value` | `string` | Sim | Nome do tipo de nó, pacote npm ou credencial base. |
| `in.Version` | `int` | Não | Versão de controle de concorrência. |
| `in.UpdatedBy` | `string` | Não | Identificador do usuário que fez a última edição. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*PolicyDocumentWriteResult, *Response, error)`. Devolve PolicyDocumentWriteResult com o documento atualizado e avisos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Policy` | `PolicyDocument` | Documento de política salvo. |
| `Warnings` | `[]PolicyWarning` | Avisos não bloqueantes detectados nas regras. |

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
res, _, err := client.Policies.UpdateNodeTypePolicyDocument(ctx, "pdoc_exemplo_002", n8n.PolicyDocument{
	Rules:   []n8n.PolicyRule{{ID: "r1", Action: "deny", Selector: n8n.PolicySelector{Kind: "name", Value: "n8n-nodes-base.executeCommand"}}},
	Version: 1,
})
if err != nil {
	return err
}
fmt.Println(res.Policy.Version)
```

