# Users (n8n SDK para Go)

Convite, listagem, consulta, alteração de papel global e exclusão de usuários na instância n8n.

### Users.All

Percorre automaticamente todas as páginas de usuários cadastrados na instância.

**Quando usar:** Use para auditar contas ativas, pendentes ou com MFA habilitado sem controlar cursores.

**Rota da API:** Iterador de paginação que chama repetidamente GET /users até esgotar os cursores.

```go
func (s *UsersService) All(ctx context.Context, opts UserListOptions) iter.Seq2[User, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.IncludeRole` | `*bool` | Não | Quando ligado, inclui o campo Role em cada usuário. |
| `opts.ProjectID` | `string` | Não | Filtra usuários pertencentes a um projeto específico. |

**Retorno:** `iter.Seq2[User, error]`. Devolve um iterador Go (iter.Seq2) que entrega um User por vez.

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
inc := true
for u, err := range client.Users.All(ctx, n8n.UserListOptions{IncludeRole: &inc}) {
	if err != nil {
		return err
	}
	fmt.Println(u.ID, u.Email, u.Role)
}
```

### Users.ChangeRole

Altera o papel global de um usuário na instância n8n.

**Quando usar:** Use para promover um membro a administrador ou restringir um usuário a chatUser.

**Rota da API:** `PATCH /users/{userID}/role` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *UsersService) ChangeRole(ctx context.Context, userID string, in UserRoleChangeRequest, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `userID` | `string` | Sim | Identificador do usuário. |
| `in.NewRoleName` | `string` | Sim | Slug do novo papel global do usuário. |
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
if _, err := client.Users.ChangeRole(ctx, "usr_exemplo_001", n8n.UserRoleChangeRequest{
	NewRoleName: "global:member",
}); err != nil {
	return err
}
```

### Users.Create

Cria e convida um ou mais usuários na instância n8n. Atenção: pode enviar e-mails de convite para pessoas reais; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para automatizar o onboarding de novos membros da equipe.

**Rota da API:** `POST /users` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *UsersService) Create(ctx context.Context, in []UserCreateItem, opts ...CallOption) ([]UserCreateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Email` | `string` | Sim | E-mail da pessoa convidada. |
| `in.Role` | `string` | Não | Papel global inicial ("global:admin", "global:member", "global:chatUser" ou customizado). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `([]UserCreateResult, *Response, error)`. Devolve a lista de UserCreateResult com o resultado e link de convite protegido por usuário.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `User` | `*CreatedUser` | Dados do usuário criado quando houve sucesso. |
| `Error` | `string` | Mensagem de erro quando a criação falhou para este e-mail. |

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
res, _, err := client.Users.Create(ctx, []n8n.UserCreateItem{
	{Email: "maria@example.com", Role: "global:member"},
})
if err != nil {
	return err
}
fmt.Println(len(res))
```

### Users.Delete

Exclui permanentemente uma conta de usuário, podendo transferir os recursos dela para transferID. Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use no desligamento de um colaborador transferindo workflows para outro responsável.

**Rota da API:** `DELETE /users/{userID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *UsersService) Delete(ctx context.Context, userID, transferID string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `userID` | `string` | Sim | Identificador do usuário a excluir. |
| `transferID` | `string` | Sim | Identificador opcional do usuário que receberá os recursos transferidos. |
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
if _, err := client.Users.Delete(ctx, "usr_exemplo_001", "usr_exemplo_002"); err != nil {
	return err
}
```

### Users.Get

Busca um usuário específico por ID ou endereço de e-mail.

**Quando usar:** Use para verificar se um colaborador já possui conta, papel e MFA ativo.

**Rota da API:** `GET /users/{userID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *UsersService) Get(ctx context.Context, userID string, includeRole *bool) (*User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `userID` | `string` | Sim | ID do usuário ou endereço de e-mail. |
| `includeRole` | `*bool` | Não | Quando ligado, inclui o papel global do usuário na resposta. |

**Retorno:** `(*User, *Response, error)`. Devolve o User encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do usuário. |
| `Email` | `string` | Endereço de e-mail do usuário. |
| `FirstName` | `string` | Primeiro nome do usuário. |
| `LastName` | `string` | Sobrenome do usuário. |
| `IsPending` | `bool` | Indica se o usuário ainda não aceitou o convite. |
| `MFAEnabled` | `bool` | Indica se a autenticação em dois fatores está ativa. |
| `Role` | `string` | Papel global do usuário (por exemplo, "global:admin"). |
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
inc := true
u, _, err := client.Users.Get(ctx, "maria@example.com", &inc)
if err != nil {
	return err
}
fmt.Println(u.ID, u.MFAEnabled)
```

### Users.List

Lista uma página de usuários da instância com filtro opcional por projeto.

**Quando usar:** Use em telas administrativas paginadas de usuários.

**Rota da API:** `GET /users` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *UsersService) List(ctx context.Context, opts UserListOptions) (Page[User], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |
| `opts.IncludeRole` | `*bool` | Não | Quando ligado, inclui o campo Role em cada usuário. |
| `opts.ProjectID` | `string` | Não | Filtra usuários pertencentes a um projeto específico. |

**Retorno:** `(Page[User], *Response, error)`. Devolve Page[User] com os usuários e NextCursor.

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
inc := true
page, _, err := client.Users.List(ctx, n8n.UserListOptions{IncludeRole: &inc})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

