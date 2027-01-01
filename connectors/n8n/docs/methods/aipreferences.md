# AIPreferences (n8n SDK para Go)

Gestão de regras de preferência de IA em escopo de usuário, projeto ou instância.

### AIPreferences.All

Percorre automaticamente todas as páginas de preferências de IA compatíveis com o filtro.

**Quando usar:** Use para auditar ou exportar todas as regras de preferência de IA sem controlar paginação.

**Rota da API:** Iterador de paginação que chama repetidamente GET /ai-preferences até esgotar os cursores.

```go
func (s *AIPreferencesService) All(ctx context.Context, opts AIPreferenceListOptions) iter.Seq2[AIPreference, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Scope` | `string` | Não | Filtra por escopo ("user", "project" ou "instance"). |
| `opts.ProjectID` | `string` | Não | Filtra preferências pertencentes a um projeto específico. |

**Retorno:** `iter.Seq2[AIPreference, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma AIPreference por vez.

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
for pref, err := range client.AIPreferences.All(ctx, n8n.AIPreferenceListOptions{Scope: "instance"}) {
	if err != nil {
		return err
	}
	fmt.Println(pref.ID, pref.Content)
}
```

### AIPreferences.Create

Cria uma nova regra de preferência de IA para usuário, projeto ou instância.

**Quando usar:** Use para registrar instruções padrão que os recursos de IA do n8n devem seguir.

**Rota da API:** `POST /ai-preferences` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AIPreferencesService) Create(ctx context.Context, in AIPreference, opts ...CallOption) (*AIPreference, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | UUID único da preferência. |
| `in.Scope` | `string` | Sim | Escopo de aplicação ("user", "project" ou "instance"). |
| `in.Content` | `string` | Sim | Texto da instrução de preferência. |
| `in.ProjectID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.ProjectID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.ProjectID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.UserID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.UserID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.UserID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.Source` | `string` | Não | Origem da criação ("ui", "aia", "mcp", "api" ou "import"). |
| `in.CreatedAt` | `string` | Não | Data e hora de criação da preferência. |
| `in.UpdatedAt` | `string` | Não | Data e hora da última alteração da preferência. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*AIPreference, *Response, error)`. Devolve a AIPreference criada com UUID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da preferência. |
| `Scope` | `string` | Escopo de aplicação ("user", "project" ou "instance"). |
| `Content` | `string` | Texto da instrução de preferência. |
| `ProjectID` | `Nullable[string]` | Identificador do projeto quando Scope é "project". |
| `UserID` | `Nullable[string]` | UUID do usuário quando Scope é "user". |
| `Source` | `string` | Origem da criação ("ui", "aia", "mcp", "api" ou "import"). |
| `CreatedAt` | `string` | Data e hora de criação da preferência. |
| `UpdatedAt` | `string` | Data e hora da última alteração da preferência. |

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
pref, _, err := client.AIPreferences.Create(ctx, n8n.AIPreference{
	Scope:   "instance",
	Content: "Responder sempre em português do Brasil.",
})
if err != nil {
	return err
}
fmt.Println(pref.ID)
```

### AIPreferences.Delete

Exclui permanentemente uma preferência de IA pelo UUID. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover uma regra de IA obsoleta.

**Rota da API:** `DELETE /ai-preferences/{aiPreferenceID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AIPreferencesService) Delete(ctx context.Context, aiPreferenceID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `aiPreferenceID` | `string` | Sim | UUID da preferência de IA a excluir. |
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
if _, err := client.AIPreferences.Delete(ctx, "pref_exemplo_001"); err != nil {
	return err
}
```

### AIPreferences.Get

Consulta uma preferência de IA específica pelo UUID.

**Quando usar:** Use para inspecionar o texto e o escopo de uma preferência cadastrada.

**Rota da API:** `GET /ai-preferences/{aiPreferenceID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AIPreferencesService) Get(ctx context.Context, aiPreferenceID string) (*AIPreference, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `aiPreferenceID` | `string` | Sim | UUID da preferência consultada. |

**Retorno:** `(*AIPreference, *Response, error)`. Devolve a AIPreference encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da preferência. |
| `Scope` | `string` | Escopo de aplicação ("user", "project" ou "instance"). |
| `Content` | `string` | Texto da instrução de preferência. |
| `ProjectID` | `Nullable[string]` | Identificador do projeto quando Scope é "project". |
| `UserID` | `Nullable[string]` | UUID do usuário quando Scope é "user". |
| `Source` | `string` | Origem da criação ("ui", "aia", "mcp", "api" ou "import"). |
| `CreatedAt` | `string` | Data e hora de criação da preferência. |
| `UpdatedAt` | `string` | Data e hora da última alteração da preferência. |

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
pref, _, err := client.AIPreferences.Get(ctx, "pref_exemplo_001")
if err != nil {
	return err
}
fmt.Println(pref.Scope, pref.Content)
```

### AIPreferences.List

Lista uma página de preferências de IA filtradas por escopo ou projeto.

**Quando usar:** Use para exibir preferências cadastradas em interfaces paginadas.

**Rota da API:** `GET /ai-preferences` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AIPreferencesService) List(ctx context.Context, opts AIPreferenceListOptions) (Page[AIPreference], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.Scope` | `string` | Não | Filtra por escopo ("user", "project" ou "instance"). |
| `opts.ProjectID` | `string` | Não | Filtra preferências pertencentes a um projeto específico. |

**Retorno:** `(Page[AIPreference], *Response, error)`. Devolve Page[AIPreference] com os itens e NextCursor.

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
page, _, err := client.AIPreferences.List(ctx, n8n.AIPreferenceListOptions{Scope: "project", ProjectID: "proj_exemplo_001"})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### AIPreferences.Update

Atualiza o conteúdo ou escopo de uma preferência de IA existente pelo UUID.

**Quando usar:** Use para ajustar uma instrução de IA sem criar nova regra.

**Rota da API:** `PUT /ai-preferences/{aiPreferenceID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AIPreferencesService) Update(ctx context.Context, aiPreferenceID string, in AIPreference, opts ...CallOption) (*AIPreference, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `aiPreferenceID` | `string` | Sim | UUID da preferência a atualizar. |
| `in.ID` | `string` | Não | UUID único da preferência. |
| `in.Scope` | `string` | Sim | Escopo de aplicação ("user", "project" ou "instance"). |
| `in.Content` | `string` | Sim | Texto da instrução de preferência. |
| `in.ProjectID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.ProjectID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.ProjectID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.UserID.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.UserID.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.UserID.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.Source` | `string` | Não | Origem da criação ("ui", "aia", "mcp", "api" ou "import"). |
| `in.CreatedAt` | `string` | Não | Data e hora de criação da preferência. |
| `in.UpdatedAt` | `string` | Não | Data e hora da última alteração da preferência. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*AIPreference, *Response, error)`. Devolve a AIPreference atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | UUID único da preferência. |
| `Scope` | `string` | Escopo de aplicação ("user", "project" ou "instance"). |
| `Content` | `string` | Texto da instrução de preferência. |
| `ProjectID` | `Nullable[string]` | Identificador do projeto quando Scope é "project". |
| `UserID` | `Nullable[string]` | UUID do usuário quando Scope é "user". |
| `Source` | `string` | Origem da criação ("ui", "aia", "mcp", "api" ou "import"). |
| `CreatedAt` | `string` | Data e hora de criação da preferência. |
| `UpdatedAt` | `string` | Data e hora da última alteração da preferência. |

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
pref, _, err := client.AIPreferences.Update(ctx, "pref_exemplo_001", n8n.AIPreference{
	Scope:   "instance",
	Content: "Usar tom direto e exemplos em reais.",
})
if err != nil {
	return err
}
fmt.Println(pref.Content)
```

