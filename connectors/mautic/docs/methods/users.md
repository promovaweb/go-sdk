# Users (Mautic SDK para Go)

Usuários administrativos do Mautic, perfil autenticado e verificação de permissões.

### Users.All

Percorre todos os usuários administrativos cadastrados na instância Mautic.

**Quando usar:** Audite contas da equipe e seus papéis de acesso sem paginar manualmente.

**Rota da API:** Iterador Go que pagina Users.List automaticamente.

```go
func (s *UsersService) All(ctx context.Context, opts ListOptions) iter.Seq2[User, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `iter.Seq2[User, error]`. iter.Seq2[User, error] entregando cada usuário.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
for u, err := range client.Users.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(u.ID, u.Username)
}
```

### Users.BatchCreate

Cria vários usuários administrativos em uma só chamada.

**Quando usar:** Provisione contas para novos membros da equipe em lote.

**Rota da API:** `POST /api/users/batch/new`

```go
func (s *UsersService) BatchCreate(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do usuário alvo em lotes. |
| `items.Username` | `*string` | Não | Nome de login. |
| `items.FirstName` | `*string` | Não | Primeiro nome. |
| `items.LastName` | `*string` | Não | Sobrenome. |
| `items.Email` | `*string` | Não | E-mail do usuário. |
| `items.Position` | `*string` | Não | Cargo exibido no perfil. |
| `items.Timezone` | `*string` | Não | Fuso horário IANA. |
| `items.Locale` | `*string` | Não | Idioma preferido. |
| `items.IsPublished` | `*bool` | Não | Habilita ou desabilita a conta. |
| `items.Role` | `*int` | Não | ID do papel de acesso atribuído. |
| `items.PlainPassword.Password` | `Secret` | Sim | Nova senha encapsulada em Secret. |
| `items.PlainPassword.Confirm` | `Secret` | Sim | Confirmação idêntica da senha encapsulada em Secret. |

**Retorno:** `(BatchResult[User], *Response, error)`. BatchResult[User] com os usuários criados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
un := "maria"
em := "maria@example.com"
res, _, err := client.Users.BatchCreate(ctx, []mautic.UserInput{{Username: &un, Email: &em}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Users.BatchDelete

Apaga definitivamente os usuários listados em ids.

**Quando usar:** Revogue e exclua em lote contas encerradas.

**Rota da API:** `DELETE /api/users/batch/delete`

```go
func (s *UsersService) BatchDelete(ctx context.Context, ids []int) (BatchResult[User], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos usuários a apagar. |

**Retorno:** `(BatchResult[User], *Response, error)`. BatchResult[User] confirmando as remoções.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
res, _, err := client.Users.BatchDelete(ctx, []int{41, 42})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Users.BatchReplace

Substitui inteiramente vários usuários administrativos via PUT.

**Quando usar:** Reenvie dados cadastrais, papel e fuso horário completos de vários usuários.

**Rota da API:** `PUT /api/users/batch/edit`

```go
func (s *UsersService) BatchReplace(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do usuário alvo em lotes. |
| `items.Username` | `*string` | Não | Nome de login. |
| `items.FirstName` | `*string` | Não | Primeiro nome. |
| `items.LastName` | `*string` | Não | Sobrenome. |
| `items.Email` | `*string` | Não | E-mail do usuário. |
| `items.Position` | `*string` | Não | Cargo exibido no perfil. |
| `items.Timezone` | `*string` | Não | Fuso horário IANA. |
| `items.Locale` | `*string` | Não | Idioma preferido. |
| `items.IsPublished` | `*bool` | Não | Habilita ou desabilita a conta. |
| `items.Role` | `*int` | Não | ID do papel de acesso atribuído. |
| `items.PlainPassword.Password` | `Secret` | Sim | Nova senha encapsulada em Secret. |
| `items.PlainPassword.Confirm` | `Secret` | Sim | Confirmação idêntica da senha encapsulada em Secret. |

**Retorno:** `(BatchResult[User], *Response, error)`. BatchResult[User] após PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 41
tz := "America/Sao_Paulo"
res, _, err := client.Users.BatchReplace(ctx, []mautic.UserInput{{ID: &id, Timezone: &tz}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Users.BatchUpdate

Atualiza parcialmente múltiplos usuários administrativos via PATCH.

**Quando usar:** Desative contas ou troque papéis de vários usuários em lote.

**Rota da API:** `PATCH /api/users/batch/edit`

```go
func (s *UsersService) BatchUpdate(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do usuário alvo em lotes. |
| `items.Username` | `*string` | Não | Nome de login. |
| `items.FirstName` | `*string` | Não | Primeiro nome. |
| `items.LastName` | `*string` | Não | Sobrenome. |
| `items.Email` | `*string` | Não | E-mail do usuário. |
| `items.Position` | `*string` | Não | Cargo exibido no perfil. |
| `items.Timezone` | `*string` | Não | Fuso horário IANA. |
| `items.Locale` | `*string` | Não | Idioma preferido. |
| `items.IsPublished` | `*bool` | Não | Habilita ou desabilita a conta. |
| `items.Role` | `*int` | Não | ID do papel de acesso atribuído. |
| `items.PlainPassword.Password` | `Secret` | Sim | Nova senha encapsulada em Secret. |
| `items.PlainPassword.Confirm` | `Secret` | Sim | Confirmação idêntica da senha encapsulada em Secret. |

**Retorno:** `(BatchResult[User], *Response, error)`. BatchResult[User] modificado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 41
pub := false
res, _, err := client.Users.BatchUpdate(ctx, []mautic.UserInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Users.Create

Cria um novo usuário administrativo no Mautic com senha protegida em Secret.

**Quando usar:** Cadastre um operador ou conta de serviço vinculada a um papel de acesso.

**Rota da API:** `POST /api/users/new`

```go
func (s *UsersService) Create(ctx context.Context, in UserInput) (User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do usuário alvo em lotes. |
| `in.Username` | `*string` | Não | Nome de login. |
| `in.FirstName` | `*string` | Não | Primeiro nome. |
| `in.LastName` | `*string` | Não | Sobrenome. |
| `in.Email` | `*string` | Não | E-mail do usuário. |
| `in.Position` | `*string` | Não | Cargo exibido no perfil. |
| `in.Timezone` | `*string` | Não | Fuso horário IANA. |
| `in.Locale` | `*string` | Não | Idioma preferido. |
| `in.IsPublished` | `*bool` | Não | Habilita ou desabilita a conta. |
| `in.Role` | `*int` | Não | ID do papel de acesso atribuído. |
| `in.PlainPassword.Password` | `Secret` | Sim | Nova senha encapsulada em Secret. |
| `in.PlainPassword.Confirm` | `Secret` | Sim | Confirmação idêntica da senha encapsulada em Secret. |

**Retorno:** `(User, *Response, error)`. User criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do usuário. |
| `Username` | `string` | Login usado para autenticação. |
| `FirstName` | `string` | Primeiro nome do operador. |
| `LastName` | `string` | Sobrenome do operador. |
| `Email` | `string` | Endereço de e-mail administrativo. |
| `Position` | `string` | Cargo ou função na equipe. |
| `Timezone` | `string` | Fuso horário IANA da conta. |
| `Locale` | `string` | Idioma da interface (ex.: "pt_BR"). |
| `IsPublished` | `bool` | Indica se a conta está habilitada para login. |
| `Role` | `Role` | Papel de acesso atribuído ao usuário. |
| `DateAdded` | `Timestamp` | Data de criação da conta. |
| `DateModified` | `Timestamp` | Data da última modificação na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
un := "pedro"
fn := "Pedro"
ln := "Silva"
em := "pedro@example.com"
roleID := 2
u, _, err := client.Users.Create(ctx, mautic.UserInput{
	Username:      &un,
	FirstName:     &fn,
	LastName:      &ln,
	Email:         &em,
	Role:          &roleID,
	PlainPassword: &mautic.UserPasswordInput{Password: mautic.NewSecret("SenhaForte123!"), Confirm: mautic.NewSecret("SenhaForte123!")},
})
if err != nil {
	return err
}
fmt.Println(u.ID)
```

### Users.Delete

Remove permanentemente um usuário administrativo pelo ID.

**Quando usar:** Exclua uma conta administrativa encerrada.

**Rota da API:** `DELETE /api/users/{id}/delete`

```go
func (s *UsersService) Delete(ctx context.Context, id int) (User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do usuário. |

**Retorno:** `(User, *Response, error)`. User removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do usuário. |
| `Username` | `string` | Login usado para autenticação. |
| `FirstName` | `string` | Primeiro nome do operador. |
| `LastName` | `string` | Sobrenome do operador. |
| `Email` | `string` | Endereço de e-mail administrativo. |
| `Position` | `string` | Cargo ou função na equipe. |
| `Timezone` | `string` | Fuso horário IANA da conta. |
| `Locale` | `string` | Idioma da interface (ex.: "pt_BR"). |
| `IsPublished` | `bool` | Indica se a conta está habilitada para login. |
| `Role` | `Role` | Papel de acesso atribuído ao usuário. |
| `DateAdded` | `Timestamp` | Data de criação da conta. |
| `DateModified` | `Timestamp` | Data da última modificação na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
u, _, err := client.Users.Delete(ctx, 41)
if err != nil {
	return err
}
fmt.Println(u.Username)
```

### Users.Get

Consulta dados cadastrais, fuso horário, idioma e papel de um usuário administrativo.

**Quando usar:** Inspecione um operador específico pelo ID.

**Rota da API:** `GET /api/users/{id}`

```go
func (s *UsersService) Get(ctx context.Context, id int) (User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do usuário. |

**Retorno:** `(User, *Response, error)`. User encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do usuário. |
| `Username` | `string` | Login usado para autenticação. |
| `FirstName` | `string` | Primeiro nome do operador. |
| `LastName` | `string` | Sobrenome do operador. |
| `Email` | `string` | Endereço de e-mail administrativo. |
| `Position` | `string` | Cargo ou função na equipe. |
| `Timezone` | `string` | Fuso horário IANA da conta. |
| `Locale` | `string` | Idioma da interface (ex.: "pt_BR"). |
| `IsPublished` | `bool` | Indica se a conta está habilitada para login. |
| `Role` | `Role` | Papel de acesso atribuído ao usuário. |
| `DateAdded` | `Timestamp` | Data de criação da conta. |
| `DateModified` | `Timestamp` | Data da última modificação na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
u, _, err := client.Users.Get(ctx, 41)
if err != nil {
	return err
}
fmt.Println(u.Username, u.Role.Name)
```

### Users.List

Lista uma página de usuários administrativos do Mautic.

**Quando usar:** Pesquise usuários por nome ou email com controle manual de página.

**Rota da API:** `GET /api/users`

```go
func (s *UsersService) List(ctx context.Context, opts ListOptions) (Page[User], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[User], *Response, error)`. Page[User] da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int` | Quantidade total de registros que correspondem à consulta. |
| `Items` | `[]T` | Slice de entidades retornadas nesta página em ordem determinística. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
page, _, err := client.Users.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Users.ListRoles

Lista os papéis de acesso disponíveis para atribuição a usuários pela rota /api/users/list/roles.

**Quando usar:** Carregue as opções válidas de Role antes de criar ou editar usuários.

**Rota da API:** `GET /api/users/list/roles`

```go
func (s *UsersService) ListRoles(ctx context.Context) ([]Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]Role, *Response, error)`. Slice de Role atribuíveis.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do papel. |
| `Name` | `string` | Nome do perfil de acesso. |
| `Description` | `string` | Escopo de responsabilidades deste papel. |
| `IsAdmin` | `bool` | Quando true, concede acesso administrativo irrestrito. |
| `IsPublished` | `bool` | Indica se o papel está ativo. |
| `RawPermissions` | `json.RawMessage` | Mapa JSON bruto com as permissões por módulo. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
roles, _, err := client.Users.ListRoles(ctx)
if err != nil {
	return err
}
fmt.Println(len(roles))
```

### Users.PermissionCheck

Avalia se um usuário específico possui cada uma das permissões do Mautic solicitadas.

**Quando usar:** Valide permissões granulares (como "lead:leads:viewown") antes de liberar ações no seu portal.

**Rota da API:** `POST /api/users/{id}/permissioncheck`

```go
func (s *UsersService) PermissionCheck(ctx context.Context, id int, in PermissionCheckInput) (PermissionCheckResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do usuário avaliado. |
| `in.Permissions` | `[]string` | Sim | Permissões do Mautic consultadas (ex.: "lead:leads:viewown"). |

**Retorno:** `(PermissionCheckResponse, *Response, error)`. PermissionCheckResponse mapeando cada permissão para true ou false.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Permissions` | `map[string]bool` | Mapa de cada permissão solicitada para true (permitida) ou false (negada). |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
res, _, err := client.Users.PermissionCheck(ctx, 41, mautic.PermissionCheckInput{
	Permissions: []string{"lead:leads:viewown", "email:emails:publishown"},
})
if err != nil {
	return err
}
fmt.Println(res.Permissions["lead:leads:viewown"])
```

### Users.Replace

Sobrescreve integralmente um usuário administrativo via PUT.

**Quando usar:** Reenvie todos os campos cadastrais do usuário de uma vez.

**Rota da API:** `PUT /api/users/{id}/edit`

```go
func (s *UsersService) Replace(ctx context.Context, id int, in UserInput) (User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do usuário. |
| `in.ID` | `*int` | Não | ID do usuário alvo em lotes. |
| `in.Username` | `*string` | Não | Nome de login. |
| `in.FirstName` | `*string` | Não | Primeiro nome. |
| `in.LastName` | `*string` | Não | Sobrenome. |
| `in.Email` | `*string` | Não | E-mail do usuário. |
| `in.Position` | `*string` | Não | Cargo exibido no perfil. |
| `in.Timezone` | `*string` | Não | Fuso horário IANA. |
| `in.Locale` | `*string` | Não | Idioma preferido. |
| `in.IsPublished` | `*bool` | Não | Habilita ou desabilita a conta. |
| `in.Role` | `*int` | Não | ID do papel de acesso atribuído. |
| `in.PlainPassword.Password` | `Secret` | Sim | Nova senha encapsulada em Secret. |
| `in.PlainPassword.Confirm` | `Secret` | Sim | Confirmação idêntica da senha encapsulada em Secret. |

**Retorno:** `(User, *Response, error)`. User gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do usuário. |
| `Username` | `string` | Login usado para autenticação. |
| `FirstName` | `string` | Primeiro nome do operador. |
| `LastName` | `string` | Sobrenome do operador. |
| `Email` | `string` | Endereço de e-mail administrativo. |
| `Position` | `string` | Cargo ou função na equipe. |
| `Timezone` | `string` | Fuso horário IANA da conta. |
| `Locale` | `string` | Idioma da interface (ex.: "pt_BR"). |
| `IsPublished` | `bool` | Indica se a conta está habilitada para login. |
| `Role` | `Role` | Papel de acesso atribuído ao usuário. |
| `DateAdded` | `Timestamp` | Data de criação da conta. |
| `DateModified` | `Timestamp` | Data da última modificação na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
pos := "Coordenador"
u, _, err := client.Users.Replace(ctx, 41, mautic.UserInput{Position: &pos})
if err != nil {
	return err
}
fmt.Println(u.Position)
```

### Users.Self

Retorna o usuário atualmente autenticado na API (/api/users/self).

**Quando usar:** Use como health check para validar URL base e credenciais logo após criar o cliente.

**Rota da API:** `GET /api/users/self`

```go
func (s *UsersService) Self(ctx context.Context) (User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(User, *Response, error)`. User autenticado com seu papel.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do usuário. |
| `Username` | `string` | Login usado para autenticação. |
| `FirstName` | `string` | Primeiro nome do operador. |
| `LastName` | `string` | Sobrenome do operador. |
| `Email` | `string` | Endereço de e-mail administrativo. |
| `Position` | `string` | Cargo ou função na equipe. |
| `Timezone` | `string` | Fuso horário IANA da conta. |
| `Locale` | `string` | Idioma da interface (ex.: "pt_BR"). |
| `IsPublished` | `bool` | Indica se a conta está habilitada para login. |
| `Role` | `Role` | Papel de acesso atribuído ao usuário. |
| `DateAdded` | `Timestamp` | Data de criação da conta. |
| `DateModified` | `Timestamp` | Data da última modificação na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
me, _, err := client.Users.Self(ctx)
if err != nil {
	return err
}
fmt.Println(me.Username, me.Email)
```

### Users.Update

Altera parcialmente cargo, fuso horário, papel ou senha de um usuário via PATCH.

**Quando usar:** Atualize atributos pontuais da conta sem reenviar todos os campos.

**Rota da API:** `PATCH /api/users/{id}/edit`

```go
func (s *UsersService) Update(ctx context.Context, id int, in UserInput) (User, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do usuário. |
| `in.ID` | `*int` | Não | ID do usuário alvo em lotes. |
| `in.Username` | `*string` | Não | Nome de login. |
| `in.FirstName` | `*string` | Não | Primeiro nome. |
| `in.LastName` | `*string` | Não | Sobrenome. |
| `in.Email` | `*string` | Não | E-mail do usuário. |
| `in.Position` | `*string` | Não | Cargo exibido no perfil. |
| `in.Timezone` | `*string` | Não | Fuso horário IANA. |
| `in.Locale` | `*string` | Não | Idioma preferido. |
| `in.IsPublished` | `*bool` | Não | Habilita ou desabilita a conta. |
| `in.Role` | `*int` | Não | ID do papel de acesso atribuído. |
| `in.PlainPassword.Password` | `Secret` | Sim | Nova senha encapsulada em Secret. |
| `in.PlainPassword.Confirm` | `Secret` | Sim | Confirmação idêntica da senha encapsulada em Secret. |

**Retorno:** `(User, *Response, error)`. User atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do usuário. |
| `Username` | `string` | Login usado para autenticação. |
| `FirstName` | `string` | Primeiro nome do operador. |
| `LastName` | `string` | Sobrenome do operador. |
| `Email` | `string` | Endereço de e-mail administrativo. |
| `Position` | `string` | Cargo ou função na equipe. |
| `Timezone` | `string` | Fuso horário IANA da conta. |
| `Locale` | `string` | Idioma da interface (ex.: "pt_BR"). |
| `IsPublished` | `bool` | Indica se a conta está habilitada para login. |
| `Role` | `Role` | Papel de acesso atribuído ao usuário. |
| `DateAdded` | `Timestamp` | Data de criação da conta. |
| `DateModified` | `Timestamp` | Data da última modificação na conta. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
loc := "pt_BR"
u, _, err := client.Users.Update(ctx, 41, mautic.UserInput{Locale: &loc})
if err != nil {
	return err
}
fmt.Println(u.Locale)
```

