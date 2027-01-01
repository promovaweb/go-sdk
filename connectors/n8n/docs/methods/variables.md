# Variables (n8n SDK para Go)

Criação, listagem, atualização e exclusão de variáveis customizadas acessíveis em expressões ($vars) (Enterprise).

### Variables.All

Percorre automaticamente todas as páginas de variáveis customizadas da instância (Enterprise).

**Quando usar:** Use para inventariar todas as variáveis ($vars) globais e de projeto.

**Rota da API:** Iterador de paginação que chama repetidamente GET /variables até esgotar os cursores.

```go
func (s *VariablesService) All(ctx context.Context, opts VariableListOptions) iter.Seq2[Variable, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.ProjectID` | `string` | Não | Filtra variáveis pertencentes a um projeto específico. |
| `opts.State` | `string` | Não | Filtra variáveis por estado (por exemplo, "empty"). |

**Retorno:** `iter.Seq2[Variable, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Variable por vez.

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
for v, err := range client.Variables.All(ctx, n8n.VariableListOptions{ListOptions: n8n.ListOptions{Limit: 50}}) {
	if err != nil {
		return err
	}
	fmt.Println(v.Key, v.Value)
}
```

### Variables.Create

Cria uma nova variável customizada acessível em expressões ($vars.<chave>) (Enterprise).

**Quando usar:** Use para configurar parâmetros compartilhados entre workflows sem duplicar valores.

**Rota da API:** `POST /variables` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *VariablesService) Create(ctx context.Context, in Variable, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único da variável. |
| `in.Key` | `string` | Sim | Nome da variável usado em $vars. |
| `in.Value` | `string` | Sim | Valor armazenado na variável. |
| `in.Type` | `string` | Não | Tipo da variável (normalmente "string"). |
| `in.ProjectID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.ProjectID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.ProjectID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.Project.ID` | `string` | Não | Identificador único do projeto. |
| `in.Project.Name` | `string` | Sim | Nome de exibição do projeto. |
| `in.Project.Type` | `string` | Não | Tipo do projeto ("personal" ou "team"). |
| `in.Project.Description` | `string` | Não | Descrição opcional do projeto. |
| `in.Project.CreatorID` | `string` | Não | Identificador do usuário criador. |
| `in.Project.Icon.Type` | `string` | Sim | Tipo do ícone ("emoji" ou "icon"). |
| `in.Project.Icon.Value` | `string` | Sim | Caractere emoji ou nome do ícone. |
| `in.Project.Icon.Color` | `string` | Não | Cor opcional do ícone. |
| `in.Project.CustomTelemetryTags.Key` | `string` | Sim | Nome da chave da tag de telemetria. |
| `in.Project.CustomTelemetryTags.Value` | `string` | Sim | Valor associado à chave. |
| `in.Project.Role` | `string` | Não | Papel do chamador no projeto, quando devolvido na criação. |
| `in.Project.Scopes` | `[]string` | Não | Escopos de permissão do chamador no projeto. |
| `in.Project.CreatedAt` | `*time.Time` | Não | Data e hora de criação do projeto. |
| `in.Project.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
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
if _, err := client.Variables.Create(ctx, n8n.Variable{
	Key:   "URL_LOJA",
	Value: "https://loja.example.com",
}); err != nil {
	return err
}
```

### Variables.Delete

Exclui permanentemente uma variável customizada pelo ID (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover variáveis obsoletas após garantir que nenhum workflow as referencia.

**Rota da API:** `DELETE /variables/{id}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *VariablesService) Delete(ctx context.Context, id string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | Identificador da variável a excluir. |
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
if _, err := client.Variables.Delete(ctx, "var_exemplo_001"); err != nil {
	return err
}
```

### Variables.List

Lista uma página de variáveis customizadas filtradas por projeto ou estado (Enterprise).

**Quando usar:** Use para encontrar variáveis vazias ou pertencentes a um projeto específico.

**Rota da API:** `GET /variables` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *VariablesService) List(ctx context.Context, opts VariableListOptions) (Page[Variable], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.ProjectID` | `string` | Não | Filtra variáveis pertencentes a um projeto específico. |
| `opts.State` | `string` | Não | Filtra variáveis por estado (por exemplo, "empty"). |

**Retorno:** `(Page[Variable], *Response, error)`. Devolve Page[Variable] com as variáveis e NextCursor.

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
page, _, err := client.Variables.List(ctx, n8n.VariableListOptions{State: "empty"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Variables.Update

Atualiza chave, valor ou projeto de uma variável customizada existente (Enterprise).

**Quando usar:** Use para trocar endpoints ou parâmetros globais sem editar workflow por workflow.

**Rota da API:** `PUT /variables/{id}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *VariablesService) Update(ctx context.Context, id string, in Variable, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `id` | `string` | Sim | Identificador da variável a atualizar. |
| `in.ID` | `string` | Não | Identificador único da variável. |
| `in.Key` | `string` | Sim | Nome da variável usado em $vars. |
| `in.Value` | `string` | Sim | Valor armazenado na variável. |
| `in.Type` | `string` | Não | Tipo da variável (normalmente "string"). |
| `in.ProjectID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.ProjectID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.ProjectID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.Project.ID` | `string` | Não | Identificador único do projeto. |
| `in.Project.Name` | `string` | Sim | Nome de exibição do projeto. |
| `in.Project.Type` | `string` | Não | Tipo do projeto ("personal" ou "team"). |
| `in.Project.Description` | `string` | Não | Descrição opcional do projeto. |
| `in.Project.CreatorID` | `string` | Não | Identificador do usuário criador. |
| `in.Project.Icon.Type` | `string` | Sim | Tipo do ícone ("emoji" ou "icon"). |
| `in.Project.Icon.Value` | `string` | Sim | Caractere emoji ou nome do ícone. |
| `in.Project.Icon.Color` | `string` | Não | Cor opcional do ícone. |
| `in.Project.CustomTelemetryTags.Key` | `string` | Sim | Nome da chave da tag de telemetria. |
| `in.Project.CustomTelemetryTags.Value` | `string` | Sim | Valor associado à chave. |
| `in.Project.Role` | `string` | Não | Papel do chamador no projeto, quando devolvido na criação. |
| `in.Project.Scopes` | `[]string` | Não | Escopos de permissão do chamador no projeto. |
| `in.Project.CreatedAt` | `*time.Time` | Não | Data e hora de criação do projeto. |
| `in.Project.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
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
if _, err := client.Variables.Update(ctx, "var_exemplo_001", n8n.Variable{
	Key:   "URL_LOJA",
	Value: "https://v2.loja.example.com",
}); err != nil {
	return err
}
```

