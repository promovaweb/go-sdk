# Roles (Mautic SDK para Go)

Papéis de controle de acesso administrativo da instância Mautic.

### Roles.All

Percorre todos os papéis de controle de acesso configurados no Mautic.

**Quando usar:** Audite perfis de permissão administrativos sem paginar manualmente.

**Rota da API:** Iterador Go que pagina Roles.List automaticamente.

```go
func (s *RolesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Role, error]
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

**Retorno:** `iter.Seq2[Role, error]`. iter.Seq2[Role, error] entregando cada papel.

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
for role, err := range client.Roles.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(role.ID, role.IsAdmin)
}
```

### Roles.BatchCreate

Cadastra vários papéis de acesso em uma só requisição.

**Quando usar:** Provisione perfis padrão (editor, analista, administrador) em uma nova instância.

**Rota da API:** `POST /api/roles/batch/new`

```go
func (s *RolesService) BatchCreate(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do papel alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do papel. |
| `items.Description` | `*string` | Não | Explicação do nível de acesso. |
| `items.IsAdmin` | `*bool` | Não | Define se o papel concede privilégios de administrador. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o papel. |
| `items.RawPermissions` | `json.RawMessage` | Não | Mapa JSON de permissões por módulo. |

**Retorno:** `(BatchResult[Role], *Response, error)`. BatchResult[Role] com os papéis criados.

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
n := "Analista Marketing"
res, _, err := client.Roles.BatchCreate(ctx, []mautic.RoleInput{{Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Roles.BatchDelete

Exclui definitivamente os papéis de acesso listados em ids.

**Quando usar:** Remova em lote papéis sem usuários vinculados.

**Rota da API:** `DELETE /api/roles/batch/delete`

```go
func (s *RolesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Role], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos papéis a apagar. |

**Retorno:** `(BatchResult[Role], *Response, error)`. BatchResult[Role] confirmando as remoções.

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
res, _, err := client.Roles.BatchDelete(ctx, []int{5, 6})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Roles.BatchReplace

Substitui inteiramente vários papéis de acesso via PUT.

**Quando usar:** Reenvie o mapa completo de permissões de múltiplos papéis.

**Rota da API:** `PUT /api/roles/batch/edit`

```go
func (s *RolesService) BatchReplace(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do papel alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do papel. |
| `items.Description` | `*string` | Não | Explicação do nível de acesso. |
| `items.IsAdmin` | `*bool` | Não | Define se o papel concede privilégios de administrador. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o papel. |
| `items.RawPermissions` | `json.RawMessage` | Não | Mapa JSON de permissões por módulo. |

**Retorno:** `(BatchResult[Role], *Response, error)`. BatchResult[Role] após PUT.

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
id := 5
n := "Editor Sênior"
res, _, err := client.Roles.BatchReplace(ctx, []mautic.RoleInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Roles.BatchUpdate

Atualiza parcialmente múltiplos papéis de acesso via PATCH.

**Quando usar:** Ajuste nome ou publicação de vários papéis sem apagar suas permissões.

**Rota da API:** `PATCH /api/roles/batch/edit`

```go
func (s *RolesService) BatchUpdate(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do papel alvo em lotes. |
| `items.Name` | `*string` | Não | Nome do papel. |
| `items.Description` | `*string` | Não | Explicação do nível de acesso. |
| `items.IsAdmin` | `*bool` | Não | Define se o papel concede privilégios de administrador. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o papel. |
| `items.RawPermissions` | `json.RawMessage` | Não | Mapa JSON de permissões por módulo. |

**Retorno:** `(BatchResult[Role], *Response, error)`. BatchResult[Role] modificado.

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
id := 5
pub := true
res, _, err := client.Roles.BatchUpdate(ctx, []mautic.RoleInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Roles.Create

Cria um novo papel de acesso administrativo com mapa de permissões.

**Quando usar:** Defina um perfil restrito antes de criar usuários operacionais ou de integração.

**Rota da API:** `POST /api/roles/new`

```go
func (s *RolesService) Create(ctx context.Context, in RoleInput) (Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do papel alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do papel. |
| `in.Description` | `*string` | Não | Explicação do nível de acesso. |
| `in.IsAdmin` | `*bool` | Não | Define se o papel concede privilégios de administrador. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o papel. |
| `in.RawPermissions` | `json.RawMessage` | Não | Mapa JSON de permissões por módulo. |

**Retorno:** `(Role, *Response, error)`. Role criado.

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
n := "Operador API"
adm := false
role, _, err := client.Roles.Create(ctx, mautic.RoleInput{Name: &n, IsAdmin: &adm})
if err != nil {
	return err
}
fmt.Println(role.ID)
```

### Roles.Delete

Remove permanentemente um papel de acesso pelo ID.

**Quando usar:** Apague um papel obsoleto depois de migrar seus usuários.

**Rota da API:** `DELETE /api/roles/{id}/delete`

```go
func (s *RolesService) Delete(ctx context.Context, id int) (Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do papel. |

**Retorno:** `(Role, *Response, error)`. Role removido.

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
role, _, err := client.Roles.Delete(ctx, 5)
if err != nil {
	return err
}
fmt.Println(role.Name)
```

### Roles.Get

Consulta flag IsAdmin e o mapa bruto de permissões de um papel.

**Quando usar:** Audite o que um perfil pode visualizar, editar ou apagar no Mautic.

**Rota da API:** `GET /api/roles/{id}`

```go
func (s *RolesService) Get(ctx context.Context, id int) (Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do papel. |

**Retorno:** `(Role, *Response, error)`. Role encontrado.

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
role, _, err := client.Roles.Get(ctx, 5)
if err != nil {
	return err
}
fmt.Println(role.Name, role.IsAdmin)
```

### Roles.List

Lista uma página de papéis de controle de acesso.

**Quando usar:** Consulte perfis administrativos com controle manual de paginação.

**Rota da API:** `GET /api/roles`

```go
func (s *RolesService) List(ctx context.Context, opts ListOptions) (Page[Role], *Response, error)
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

**Retorno:** `(Page[Role], *Response, error)`. Page[Role] da consulta.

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
page, _, err := client.Roles.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Roles.Replace

Sobrescreve integralmente um papel de acesso via PUT.

**Quando usar:** Regrave todas as permissões e atributos do papel de uma vez.

**Rota da API:** `PUT /api/roles/{id}/edit`

```go
func (s *RolesService) Replace(ctx context.Context, id int, in RoleInput) (Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do papel. |
| `in.ID` | `*int` | Não | ID do papel alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do papel. |
| `in.Description` | `*string` | Não | Explicação do nível de acesso. |
| `in.IsAdmin` | `*bool` | Não | Define se o papel concede privilégios de administrador. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o papel. |
| `in.RawPermissions` | `json.RawMessage` | Não | Mapa JSON de permissões por módulo. |

**Retorno:** `(Role, *Response, error)`. Role gravado.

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
n := "Operador Restrito"
adm := false
role, _, err := client.Roles.Replace(ctx, 5, mautic.RoleInput{Name: &n, IsAdmin: &adm})
if err != nil {
	return err
}
fmt.Println(role.Name)
```

### Roles.Update

Altera parcialmente nome, descrição ou permissões de um papel via PATCH.

**Quando usar:** Ajuste detalhes do papel sem sobrescrever campos omitidos.

**Rota da API:** `PATCH /api/roles/{id}/edit`

```go
func (s *RolesService) Update(ctx context.Context, id int, in RoleInput) (Role, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do papel. |
| `in.ID` | `*int` | Não | ID do papel alvo em lotes. |
| `in.Name` | `*string` | Não | Nome do papel. |
| `in.Description` | `*string` | Não | Explicação do nível de acesso. |
| `in.IsAdmin` | `*bool` | Não | Define se o papel concede privilégios de administrador. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o papel. |
| `in.RawPermissions` | `json.RawMessage` | Não | Mapa JSON de permissões por módulo. |

**Retorno:** `(Role, *Response, error)`. Role atualizado.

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
desc := "Acesso somente leitura a relatórios"
role, _, err := client.Roles.Update(ctx, 5, mautic.RoleInput{Description: &desc})
if err != nil {
	return err
}
fmt.Println(role.ID)
```

