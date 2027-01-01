# Tags (n8n SDK para Go)

Criação, listagem, consulta, renomeação e exclusão de tags usadas para organizar workflows e execuções.

### Tags.All

Percorre automaticamente todas as páginas de tags cadastradas na instância.

**Quando usar:** Use para carregar todas as tags de uma vez sem paginação manual.

**Rota da API:** Iterador de paginação que chama repetidamente GET /tags até esgotar os cursores.

```go
func (s *TagsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tag, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `iter.Seq2[Tag, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma Tag por vez.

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
for tag, err := range client.Tags.All(ctx, n8n.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(tag.ID, tag.Name)
}
```

### Tags.Create

Cria uma nova tag para organizar workflows e execuções no n8n.

**Quando usar:** Use para padronizar rótulos como "produção", "financeiro" ou "crm".

**Rota da API:** `POST /tags` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *TagsService) Create(ctx context.Context, in Tag, opts ...CallOption) (*Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único da tag. |
| `in.Name` | `string` | Sim | Nome de exibição da tag. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Tag, *Response, error)`. Devolve a Tag criada com ID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag. |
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
tag, _, err := client.Tags.Create(ctx, n8n.Tag{Name: "financeiro"})
if err != nil {
	return err
}
fmt.Println(tag.ID, tag.Name)
```

### Tags.Delete

Exclui permanentemente uma tag pelo ID. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para limpar tags sem uso na instância.

**Rota da API:** `DELETE /tags/{tagID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *TagsService) Delete(ctx context.Context, tagID string, opts ...CallOption) (*Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `tagID` | `string` | Sim | Identificador da tag a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Tag, *Response, error)`. Devolve o resumo da Tag excluída.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag. |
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
tag, _, err := client.Tags.Delete(ctx, "tag_exemplo_001")
if err != nil {
	return err
}
fmt.Println(tag.ID)
```

### Tags.Get

Busca uma tag específica pelo ID.

**Quando usar:** Use para conferir o nome atual de uma tag referenciada por ID.

**Rota da API:** `GET /tags/{tagID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *TagsService) Get(ctx context.Context, tagID string) (*Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `tagID` | `string` | Sim | Identificador da tag consultada. |

**Retorno:** `(*Tag, *Response, error)`. Devolve a Tag encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag. |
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
tag, _, err := client.Tags.Get(ctx, "tag_exemplo_001")
if err != nil {
	return err
}
fmt.Println(tag.Name)
```

### Tags.List

Lista uma página de tags cadastradas na instância.

**Quando usar:** Use em interfaces paginadas de seleção de tags.

**Rota da API:** `GET /tags` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *TagsService) List(ctx context.Context, opts ListOptions) (Page[Tag], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[Tag], *Response, error)`. Devolve Page[Tag] com as tags e NextCursor.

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
page, _, err := client.Tags.List(ctx, n8n.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Tags.Update

Renomeia uma tag existente preservando os vínculos com workflows e execuções.

**Quando usar:** Use para padronizar o nome de uma tag já em uso.

**Rota da API:** `PUT /tags/{tagID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *TagsService) Update(ctx context.Context, tagID string, in Tag, opts ...CallOption) (*Tag, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `tagID` | `string` | Sim | Identificador da tag a renomear. |
| `in.ID` | `string` | Não | Identificador único da tag. |
| `in.Name` | `string` | Sim | Nome de exibição da tag. |
| `in.CreatedAt` | `*time.Time` | Não | Data e hora de criação. |
| `in.UpdatedAt` | `*time.Time` | Não | Data e hora da última alteração. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Tag, *Response, error)`. Devolve a Tag atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da tag. |
| `Name` | `string` | Nome de exibição da tag. |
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
tag, _, err := client.Tags.Update(ctx, "tag_exemplo_001", n8n.Tag{Name: "faturamento"})
if err != nil {
	return err
}
fmt.Println(tag.Name)
```

