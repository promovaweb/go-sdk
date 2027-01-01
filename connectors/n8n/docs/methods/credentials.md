# Credentials (n8n SDK para Go)

Criação, consulta, edição, teste de conectividade, transferência, dependências e schema de credenciais sem expor segredos.

### Credentials.All

Percorre automaticamente todas as páginas de metadados de credenciais da instância (nunca retorna segredos brutos).

**Quando usar:** Use para inventariar todas as credenciais cadastradas sem paginação manual.

**Rota da API:** Iterador de paginação que chama repetidamente GET /credentials até esgotar os cursores.

```go
func (s *CredentialsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Credential, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `iter.Seq2[Credential, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Credential por vez.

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
for cred, err := range client.Credentials.All(ctx, n8n.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(cred.ID, cred.Name, cred.Type)
}
```

### Credentials.Create

Cria uma nova credencial na instância n8n enviando os dados sobre HTTPS e redigindo segredos automaticamente em erros.

**Quando usar:** Use para provisionar credenciais de integrações após consultar o schema em Credentials.Schema.

**Rota da API:** `POST /credentials` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Create(ctx context.Context, in CredentialCreate, opts ...CallOption) (*Credential, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador opcional escolhido pelo chamador. |
| `in.Name` | `string` | Sim | Nome de exibição da nova credencial. |
| `in.Type` | `string` | Sim | Tipo de credencial exigido pelo n8n. |
| `in.Data` | `CredentialData` | Sim | Mapa de campos da credencial conforme Credentials.Schema (valores Secret e strings são redigidos em erros). |
| `in.Description.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.Description.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.Description.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.ProjectID` | `string` | Não | Projeto opcional onde a credencial será criada. |
| `in.IsResolvable` | `*bool` | Não | Habilita resolução dinâmica quando ligado. |
| `in.CreatedAt` | `*time.Time` | Não | Campo somente leitura ignorado na criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Campo somente leitura ignorado na criação. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Credential, *Response, error)`. Devolve os metadados da Credential criada (sem devolver os segredos).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da credencial. |
| `Name` | `string` | Nome de exibição da credencial. |
| `Type` | `string` | Tipo de credencial no n8n (por exemplo, httpHeaderAuth). |
| `Description` | `string` | Descrição opcional da credencial. |
| `IsGlobal` | `bool` | Indica se está compartilhada globalmente entre projetos. |
| `IsManaged` | `bool` | Indica se é gerenciada por sistema externo. |
| `IsResolvable` | `bool` | Indica se usa resolução dinâmica de credenciais. |
| `ResolvableAllowFallback` | `bool` | Indica se aceita fallback caso a resolução dinâmica falhe. |
| `ResolverID` | `string` | Identificador do resolvedor dinâmico, se houver. |
| `UsageScope` | `string` | Escopo de uso ("project" ou "instance"). |
| `Shared` | `[]SharedCredential` | Vínculos de compartilhamento com projetos. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da credencial. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da credencial. |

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
cred, _, err := client.Credentials.Create(ctx, n8n.CredentialCreate{
	Name: "API Externa",
	Type: "httpHeaderAuth",
	Data: n8n.CredentialData{"name": "X-API-Key", "value": n8n.NewSecret("tok_exemplo_001")},
})
if err != nil {
	return err
}
fmt.Println(cred.ID)
```

### Credentials.Delete

Exclui permanentemente uma credencial pelo ID. Ação irreversível que interrompe workflows dependentes; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use após confirmar em Credentials.Dependencies que nenhum workflow ativo depende dela.

**Rota da API:** `DELETE /credentials/{credentialID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Delete(ctx context.Context, credentialID string, opts ...CallOption) (*Credential, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `credentialID` | `string` | Sim | Identificador da credencial a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Credential, *Response, error)`. Devolve os metadados da Credential excluída.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da credencial. |
| `Name` | `string` | Nome de exibição da credencial. |
| `Type` | `string` | Tipo de credencial no n8n (por exemplo, httpHeaderAuth). |
| `Description` | `string` | Descrição opcional da credencial. |
| `IsGlobal` | `bool` | Indica se está compartilhada globalmente entre projetos. |
| `IsManaged` | `bool` | Indica se é gerenciada por sistema externo. |
| `IsResolvable` | `bool` | Indica se usa resolução dinâmica de credenciais. |
| `ResolvableAllowFallback` | `bool` | Indica se aceita fallback caso a resolução dinâmica falhe. |
| `ResolverID` | `string` | Identificador do resolvedor dinâmico, se houver. |
| `UsageScope` | `string` | Escopo de uso ("project" ou "instance"). |
| `Shared` | `[]SharedCredential` | Vínculos de compartilhamento com projetos. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da credencial. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da credencial. |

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
cred, _, err := client.Credentials.Delete(ctx, "cred_exemplo_001")
if err != nil {
	return err
}
fmt.Println(cred.ID)
```

### Credentials.Dependencies

Lista uma página de workflows ou recursos que dependem de uma credencial específica.

**Quando usar:** Use antes de excluir ou transferir uma credencial para medir o impacto.

**Rota da API:** `GET /credentials/{credentialID}/dependencies` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Dependencies(ctx context.Context, credentialID string, opts ListOptions) (*DependencyList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `credentialID` | `string` | Sim | Identificador da credencial consultada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(*DependencyList, *Response, error)`. Devolve DependencyList com os recursos dependentes e contagem de inacessíveis.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]Dependency` | Dependências acessíveis nesta página. |
| `InaccessibleCount` | `int` | Quantidade de dependências às quais a chave atual não tem acesso. |
| `NextCursor` | `string` | Marcador para a próxima página, se houver. |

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
deps, _, err := client.Credentials.Dependencies(ctx, "cred_exemplo_001", n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(deps.Data), deps.InaccessibleCount)
```

### Credentials.Get

Consulta os metadados de uma credencial pelo ID sem expor seus segredos.

**Quando usar:** Use para conferir tipo, escopo e compartilhamento de uma credencial.

**Rota da API:** `GET /credentials/{credentialID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Get(ctx context.Context, credentialID string) (*Credential, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `credentialID` | `string` | Sim | Identificador da credencial consultada. |

**Retorno:** `(*Credential, *Response, error)`. Devolve a Credential encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da credencial. |
| `Name` | `string` | Nome de exibição da credencial. |
| `Type` | `string` | Tipo de credencial no n8n (por exemplo, httpHeaderAuth). |
| `Description` | `string` | Descrição opcional da credencial. |
| `IsGlobal` | `bool` | Indica se está compartilhada globalmente entre projetos. |
| `IsManaged` | `bool` | Indica se é gerenciada por sistema externo. |
| `IsResolvable` | `bool` | Indica se usa resolução dinâmica de credenciais. |
| `ResolvableAllowFallback` | `bool` | Indica se aceita fallback caso a resolução dinâmica falhe. |
| `ResolverID` | `string` | Identificador do resolvedor dinâmico, se houver. |
| `UsageScope` | `string` | Escopo de uso ("project" ou "instance"). |
| `Shared` | `[]SharedCredential` | Vínculos de compartilhamento com projetos. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da credencial. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da credencial. |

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
cred, _, err := client.Credentials.Get(ctx, "cred_exemplo_001")
if err != nil {
	return err
}
fmt.Println(cred.Name, cred.Type)
```

### Credentials.List

Lista uma página de metadados de credenciais da instância (sem valores secretos).

**Quando usar:** Use para exibir credenciais em painéis paginados.

**Rota da API:** `GET /credentials` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) List(ctx context.Context, opts ListOptions) (Page[Credential], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[Credential], *Response, error)`. Devolve Page[Credential] com os itens e NextCursor.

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
page, _, err := client.Credentials.List(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Credentials.Schema

Retorna o JSON Schema com os campos obrigatórios e opcionais exigidos para um tipo de credencial.

**Quando usar:** Use antes de Credentials.Create para validar quais campos preencher em CredentialCreate.Data.

**Rota da API:** `GET /credentials/schema/{credentialTypeName}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Schema(ctx context.Context, credentialTypeName string) (*CredentialSchema, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `credentialTypeName` | `string` | Sim | Nome do tipo de credencial no n8n (por exemplo, httpHeaderAuth). |

**Retorno:** `(*CredentialSchema, *Response, error)`. Devolve CredentialSchema com Properties e lista de Required.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AdditionalProperties` | `bool` | Indica se o schema aceita propriedades extras. |
| `Type` | `string` | Tipo raiz do JSON Schema ("object"). |
| `Properties` | `json.RawMessage` | Definições JSON Schema de cada campo da credencial. |
| `Required` | `[]string` | Nomes dos campos obrigatórios. |
| `AllOf` | `[]json.RawMessage` | Regras condicionais adicionais do schema, quando presentes. |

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
schema, _, err := client.Credentials.Schema(ctx, "httpHeaderAuth")
if err != nil {
	return err
}
fmt.Println(schema.Type, schema.Required)
```

### Credentials.Test

Executa o teste de conectividade de uma credencial já salva no n8n.

**Quando usar:** Use após criar ou rotacionar uma credencial para confirmar se o serviço externo aceita o acesso.

**Rota da API:** `POST /credentials/{credentialID}/test` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Test(ctx context.Context, credentialID string, opts ...CallOption) (*CredentialTestResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `credentialID` | `string` | Sim | Identificador da credencial a testar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*CredentialTestResult, *Response, error)`. Devolve CredentialTestResult com Status ("OK" ou "Error") e mensagem.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Resultado do teste ("OK" ou "Error"). |
| `Message` | `string` | Mensagem detalhando o resultado do teste. |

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
res, _, err := client.Credentials.Test(ctx, "cred_exemplo_001")
if err != nil {
	return err
}
fmt.Println(res.Status, res.Message)
```

### Credentials.Transfer

Transfere uma credencial para outro projeto (exige licença Enterprise).

**Quando usar:** Use ao reorganizar credenciais entre projetos de equipes.

**Rota da API:** `PUT /credentials/{credentialID}/transfer` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Transfer(ctx context.Context, credentialID string, in TransferRequest, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `credentialID` | `string` | Sim | Identificador da credencial a transferir. |
| `in.DestinationProjectID` | `string` | Sim | Identificador do projeto que receberá o recurso. |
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
if _, err := client.Credentials.Transfer(ctx, "cred_exemplo_001", n8n.TransferRequest{
	DestinationProjectID: "proj_exemplo_002",
}); err != nil {
	return err
}
```

### Credentials.Update

Atualiza nome, dados ou escopo de uma credencial existente protegendo valores secretos em erros e logs.

**Quando usar:** Use para rotacionar tokens ou renomear uma credencial sem recriá-la.

**Rota da API:** `PATCH /credentials/{credentialID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CredentialsService) Update(ctx context.Context, credentialID string, in CredentialUpdate, opts ...CallOption) (*Credential, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `credentialID` | `string` | Sim | Identificador da credencial a atualizar. |
| `in.Name` | `string` | Não | Novo nome de exibição. |
| `in.Type` | `string` | Não | Novo tipo de credencial. |
| `in.Data` | `CredentialData` | Não | Novos valores de campos da credencial. |
| `in.Description.Val` | `T` | Não | Valor concreto quando Set é verdadeiro e IsNull é falso. |
| `in.Description.Set` | `bool` | Não | Indica se o campo foi definido explicitamente. |
| `in.Description.IsNull` | `bool` | Não | Indica se o campo foi definido explicitamente como JSON null. |
| `in.IsGlobal` | `*bool` | Não | Altera o compartilhamento global. |
| `in.IsPartialData` | `*bool` | Não | Quando ligado, mescla Data sem apagar os campos omitidos. |
| `in.IsResolvable` | `*bool` | Não | Altera a configuração de resolução dinâmica. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Credential, *Response, error)`. Devolve os metadados atualizados da Credential.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da credencial. |
| `Name` | `string` | Nome de exibição da credencial. |
| `Type` | `string` | Tipo de credencial no n8n (por exemplo, httpHeaderAuth). |
| `Description` | `string` | Descrição opcional da credencial. |
| `IsGlobal` | `bool` | Indica se está compartilhada globalmente entre projetos. |
| `IsManaged` | `bool` | Indica se é gerenciada por sistema externo. |
| `IsResolvable` | `bool` | Indica se usa resolução dinâmica de credenciais. |
| `ResolvableAllowFallback` | `bool` | Indica se aceita fallback caso a resolução dinâmica falhe. |
| `ResolverID` | `string` | Identificador do resolvedor dinâmico, se houver. |
| `UsageScope` | `string` | Escopo de uso ("project" ou "instance"). |
| `Shared` | `[]SharedCredential` | Vínculos de compartilhamento com projetos. |
| `CreatedAt` | `*time.Time` | Data e hora de criação da credencial. |
| `UpdatedAt` | `*time.Time` | Data e hora da última alteração da credencial. |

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
partial := true
cred, _, err := client.Credentials.Update(ctx, "cred_exemplo_001", n8n.CredentialUpdate{
	Data:          n8n.CredentialData{"value": n8n.NewSecret("tok_novo_exemplo")},
	IsPartialData: &partial,
})
if err != nil {
	return err
}
fmt.Println(cred.ID)
```

