# Skills (n8n SDK para Go)

Criação, listagem, consulta, atualização e exclusão de Skills reutilizáveis por agentes e assistente (v3+).

### Skills.All

Percorre automaticamente todas as páginas de Skills cadastradas na instância ou projeto (v3+).

**Quando usar:** Use para listar todas as Skills disponíveis sem controlar paginação.

**Rota da API:** Iterador de paginação que chama repetidamente GET /skills até esgotar os cursores.

```go
func (s *SkillsService) All(ctx context.Context, opts SkillListOptions) iter.Seq2[Skill, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.ProjectID` | `string` | Não | Filtra skills pertencentes a um projeto específico. |

**Retorno:** `iter.Seq2[Skill, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Skill por vez.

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
for sk, err := range client.Skills.All(ctx, n8n.SkillListOptions{ListOptions: n8n.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(sk.ID, sk.Name)
}
```

### Skills.Create

Cria uma nova Skill reutilizável por agentes de IA e pelo assistente do n8n (v3+).

**Quando usar:** Use para versionar instruções e referências operacionais aplicadas a múltiplos agentes.

**Rota da API:** `POST /skills` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SkillsService) Create(ctx context.Context, in Skill, opts ...CallOption) (*Skill, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único da skill. |
| `in.Name` | `string` | Sim | Nome de exibição da skill. |
| `in.Description` | `string` | Sim | Resumo do objetivo da skill. |
| `in.Instructions` | `string` | Não | Texto completo das instruções seguidas pelos agentes. |
| `in.Scope` | `string` | Não | Visibilidade ("project" ou "instance"). |
| `in.ProjectID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.ProjectID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.ProjectID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.Source` | `string` | Não | Origem da criação ("ui", "agent", "mcp", "assistant", "import", "github" ou "api"). |
| `in.AvailableToAssistant` | `bool` | Não | Disponibiliza a skill para o assistente do n8n. |
| `in.AvailableToMCP` | `bool` | Não | Expõe a skill via MCP. |
| `in.LatestVersion` | `int` | Não | Número sequencial da versão mais recente. |
| `in.SkillHash` | `string` | Não | Hash de conteúdo da skill. |
| `in.References.Path` | `string` | Sim | Caminho relativo do arquivo de referência. |
| `in.References.Content` | `string` | Sim | Conteúdo textual ou base64 (quando IsBinary é true). |
| `in.References.IsBinary` | `bool` | Não | Indica se Content contém dados binários. |
| `in.CreatedAt` | `string` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `string` | Não | Data e hora da última atualização. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Skill, *Response, error)`. Devolve a Skill criada com ID e hash de conteúdo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da skill. |
| `Name` | `string` | Nome de exibição da skill. |
| `Description` | `string` | Resumo do objetivo da skill. |
| `Instructions` | `string` | Texto completo das instruções seguidas pelos agentes. |
| `Scope` | `string` | Visibilidade ("project" ou "instance"). |
| `ProjectID` | `Nullable[string]` | Projeto dono quando Scope é "project". |
| `Source` | `string` | Origem da criação ("ui", "agent", "mcp", "assistant", "import", "github" ou "api"). |
| `AvailableToAssistant` | `bool` | Disponibiliza a skill para o assistente do n8n. |
| `AvailableToMCP` | `bool` | Expõe a skill via MCP. |
| `LatestVersion` | `int` | Número sequencial da versão mais recente. |
| `SkillHash` | `string` | Hash de conteúdo da skill. |
| `References` | `[]SkillReference` | Arquivos de referência anexados à skill. |
| `CreatedAt` | `string` | Data e hora de criação. |
| `UpdatedAt` | `string` | Data e hora da última atualização. |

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
sk, _, err := client.Skills.Create(ctx, n8n.Skill{
	Name:         "Padrão de Atendimento",
	Description:  "Regras de triagem para suporte.",
	Instructions: "Confirmar o número do pedido antes de abrir chamado.",
})
if err != nil {
	return err
}
fmt.Println(sk.ID)
```

### Skills.Delete

Exclui permanentemente uma Skill pelo ID (v3+). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover uma Skill que não é mais seguida por agentes.

**Rota da API:** `DELETE /skills/{skillID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SkillsService) Delete(ctx context.Context, skillID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `skillID` | `string` | Sim | Identificador da Skill a excluir. |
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
if _, err := client.Skills.Delete(ctx, "sk_exemplo_001"); err != nil {
	return err
}
```

### Skills.Get

Consulta instruções, referências e versão mais recente de uma Skill pelo ID (v3+).

**Quando usar:** Use para ler o conteúdo completo de uma Skill antes de editá-la.

**Rota da API:** `GET /skills/{skillID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SkillsService) Get(ctx context.Context, skillID string) (*Skill, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `skillID` | `string` | Sim | Identificador da Skill consultada. |

**Retorno:** `(*Skill, *Response, error)`. Devolve a Skill encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da skill. |
| `Name` | `string` | Nome de exibição da skill. |
| `Description` | `string` | Resumo do objetivo da skill. |
| `Instructions` | `string` | Texto completo das instruções seguidas pelos agentes. |
| `Scope` | `string` | Visibilidade ("project" ou "instance"). |
| `ProjectID` | `Nullable[string]` | Projeto dono quando Scope é "project". |
| `Source` | `string` | Origem da criação ("ui", "agent", "mcp", "assistant", "import", "github" ou "api"). |
| `AvailableToAssistant` | `bool` | Disponibiliza a skill para o assistente do n8n. |
| `AvailableToMCP` | `bool` | Expõe a skill via MCP. |
| `LatestVersion` | `int` | Número sequencial da versão mais recente. |
| `SkillHash` | `string` | Hash de conteúdo da skill. |
| `References` | `[]SkillReference` | Arquivos de referência anexados à skill. |
| `CreatedAt` | `string` | Data e hora de criação. |
| `UpdatedAt` | `string` | Data e hora da última atualização. |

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
sk, _, err := client.Skills.Get(ctx, "sk_exemplo_001")
if err != nil {
	return err
}
fmt.Println(sk.Name, sk.LatestVersion)
```

### Skills.List

Lista uma página de Skills filtradas opcionalmente por projeto (v3+).

**Quando usar:** Use em interfaces paginadas para escolher Skills.

**Rota da API:** `GET /skills` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SkillsService) List(ctx context.Context, opts SkillListOptions) (Page[Skill], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.ProjectID` | `string` | Não | Filtra skills pertencentes a um projeto específico. |

**Retorno:** `(Page[Skill], *Response, error)`. Devolve Page[Skill] com as Skills e NextCursor.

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
page, _, err := client.Skills.List(ctx, n8n.SkillListOptions{ProjectID: "proj_exemplo_001"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Skills.Update

Substitui o conteúdo, instruções e referências de uma Skill existente (v3+).

**Quando usar:** Use para publicar uma nova versão de instruções de uma Skill.

**Rota da API:** `PUT /skills/{skillID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SkillsService) Update(ctx context.Context, skillID string, in Skill, opts ...CallOption) (*Skill, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `skillID` | `string` | Sim | Identificador da Skill a atualizar. |
| `in.ID` | `string` | Não | Identificador único da skill. |
| `in.Name` | `string` | Sim | Nome de exibição da skill. |
| `in.Description` | `string` | Sim | Resumo do objetivo da skill. |
| `in.Instructions` | `string` | Não | Texto completo das instruções seguidas pelos agentes. |
| `in.Scope` | `string` | Não | Visibilidade ("project" ou "instance"). |
| `in.ProjectID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.ProjectID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.ProjectID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.Source` | `string` | Não | Origem da criação ("ui", "agent", "mcp", "assistant", "import", "github" ou "api"). |
| `in.AvailableToAssistant` | `bool` | Não | Disponibiliza a skill para o assistente do n8n. |
| `in.AvailableToMCP` | `bool` | Não | Expõe a skill via MCP. |
| `in.LatestVersion` | `int` | Não | Número sequencial da versão mais recente. |
| `in.SkillHash` | `string` | Não | Hash de conteúdo da skill. |
| `in.References.Path` | `string` | Sim | Caminho relativo do arquivo de referência. |
| `in.References.Content` | `string` | Sim | Conteúdo textual ou base64 (quando IsBinary é true). |
| `in.References.IsBinary` | `bool` | Não | Indica se Content contém dados binários. |
| `in.CreatedAt` | `string` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `string` | Não | Data e hora da última atualização. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Skill, *Response, error)`. Devolve a Skill atualizada com novo hash.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da skill. |
| `Name` | `string` | Nome de exibição da skill. |
| `Description` | `string` | Resumo do objetivo da skill. |
| `Instructions` | `string` | Texto completo das instruções seguidas pelos agentes. |
| `Scope` | `string` | Visibilidade ("project" ou "instance"). |
| `ProjectID` | `Nullable[string]` | Projeto dono quando Scope é "project". |
| `Source` | `string` | Origem da criação ("ui", "agent", "mcp", "assistant", "import", "github" ou "api"). |
| `AvailableToAssistant` | `bool` | Disponibiliza a skill para o assistente do n8n. |
| `AvailableToMCP` | `bool` | Expõe a skill via MCP. |
| `LatestVersion` | `int` | Número sequencial da versão mais recente. |
| `SkillHash` | `string` | Hash de conteúdo da skill. |
| `References` | `[]SkillReference` | Arquivos de referência anexados à skill. |
| `CreatedAt` | `string` | Data e hora de criação. |
| `UpdatedAt` | `string` | Data e hora da última atualização. |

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
sk, _, err := client.Skills.Update(ctx, "sk_exemplo_001", n8n.Skill{
	Name:         "Padrão de Atendimento",
	Description:  "Regras atualizadas de triagem.",
	Instructions: "Confirmar pedido e prazo antes de encaminhar.",
})
if err != nil {
	return err
}
fmt.Println(sk.LatestVersion)
```

