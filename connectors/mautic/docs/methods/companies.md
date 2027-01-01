# Companies (Mautic SDK para Go)

Cadastro de empresas B2B, pontuação corporativa e associação de contatos.

### Companies.AddContact

Vincula um contato existente a uma empresa no Mautic.

**Quando usar:** Associe um lead B2B à conta corporativa correspondente após criá-lo.

**Rota da API:** `POST /api/companies/{companyID}/contact/{contactID}/add`

```go
func (s *CompaniesService) AddContact(ctx context.Context, companyID, contactID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `companyID` | `int` | Sim | ID da empresa. |
| `contactID` | `int` | Sim | ID do contato a vincular. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando o vínculo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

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
res, _, err := client.Companies.AddContact(ctx, 20, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Companies.All

Itera por todas as empresas cadastradas na base B2B do Mautic.

**Quando usar:** Sincronize o cadastro completo de empresas com seu CRM ou ERP.

**Rota da API:** Iterador Go que pagina Companies.List automaticamente.

```go
func (s *CompaniesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Company, error]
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

**Retorno:** `iter.Seq2[Company, error]`. iter.Seq2[Company, error] emitindo cada empresa.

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
for comp, err := range client.Companies.All(ctx, mautic.ListOptions{Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(comp.ID, comp.Score)
}
```

### Companies.BatchAddContacts

Associa listas de contatos a várias empresas em uma única chamada em lote.

**Quando usar:** Vincule dezenas de leads às suas empresas durante importações B2B.

**Rota da API:** `POST /api/companies/batch/addcontacts`

```go
func (s *CompaniesService) BatchAddContacts(ctx context.Context, items []CompanyBatchAddContactsInput) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.CompanyID` | `int` | Sim | ID da empresa destino. |
| `items.ContactIDs` | `[]int` | Sim | Lista de IDs de contatos a associar. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse indicando o desfecho do lote.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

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
res, _, err := client.Companies.BatchAddContacts(ctx, []mautic.CompanyBatchAddContactsInput{
	{CompanyID: 20, ContactIDs: []int{101, 102}},
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Companies.BatchCreate

Cadastra várias empresas em lote em uma só requisição.

**Quando usar:** Importe contas corporativas de outro sistema economizando chamadas HTTP.

**Rota da API:** `POST /api/companies/batch/new`

```go
func (s *CompaniesService) BatchCreate(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da empresa alvo em lotes. |
| `items.CompanyName` | `*string` | Não | Razão social ou nome fantasia da empresa. |
| `items.CompanyEmail` | `*string` | Não | E-mail institucional da empresa. |
| `items.CompanyWebsite` | `*string` | Não | Site corporativo. |
| `items.CompanyPhone` | `*string` | Não | Telefone principal da empresa. |
| `items.CompanyCity` | `*string` | Não | Cidade da sede. |
| `items.CompanyState` | `*string` | Não | Estado da sede. |
| `items.CompanyCountry` | `*string` | Não | País da sede. |
| `items.CompanyIndustry` | `*string` | Não | Setor ou ramo de atuação. |
| `items.Score` | `*int` | Não | Pontuação corporativa definida manualmente. |
| `items.Owner` | `*int` | Não | ID do usuário responsável pela conta. |
| `items.OverwriteWithBlank` | `*bool` | Não | Permite que valores vazios apaguem campos existentes durante mesclagem. |

**Retorno:** `(BatchResult[Company], *Response, error)`. BatchResult[Company] com as empresas salvas.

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
n := "Acme Ltda"
res, _, err := client.Companies.BatchCreate(ctx, []mautic.CompanyInput{{CompanyName: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Companies.BatchDelete

Exclui permanentemente as empresas indicadas em ids.

**Quando usar:** Remova em lote contas corporativas duplicadas ou encerradas.

**Rota da API:** `DELETE /api/companies/batch/delete`

```go
func (s *CompaniesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Company], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das empresas a apagar. |

**Retorno:** `(BatchResult[Company], *Response, error)`. BatchResult[Company] detalhando as exclusões.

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
res, _, err := client.Companies.BatchDelete(ctx, []int{20, 21})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Companies.BatchReplace

Substitui completamente várias empresas via PUT (campos omitidos são apagados).

**Quando usar:** Reserve para reescrita total de cadastros corporativos; prefira Companies.BatchUpdate em edições parciais.

**Rota da API:** `PUT /api/companies/batch/edit`

```go
func (s *CompaniesService) BatchReplace(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da empresa alvo em lotes. |
| `items.CompanyName` | `*string` | Não | Razão social ou nome fantasia da empresa. |
| `items.CompanyEmail` | `*string` | Não | E-mail institucional da empresa. |
| `items.CompanyWebsite` | `*string` | Não | Site corporativo. |
| `items.CompanyPhone` | `*string` | Não | Telefone principal da empresa. |
| `items.CompanyCity` | `*string` | Não | Cidade da sede. |
| `items.CompanyState` | `*string` | Não | Estado da sede. |
| `items.CompanyCountry` | `*string` | Não | País da sede. |
| `items.CompanyIndustry` | `*string` | Não | Setor ou ramo de atuação. |
| `items.Score` | `*int` | Não | Pontuação corporativa definida manualmente. |
| `items.Owner` | `*int` | Não | ID do usuário responsável pela conta. |
| `items.OverwriteWithBlank` | `*bool` | Não | Permite que valores vazios apaguem campos existentes durante mesclagem. |

**Retorno:** `(BatchResult[Company], *Response, error)`. BatchResult[Company] após substituição.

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
id := 20
n := "Acme Brasil"
res, _, err := client.Companies.BatchReplace(ctx, []mautic.CompanyInput{{ID: &id, CompanyName: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Companies.BatchUpdate

Atualiza parcialmente múltiplas empresas via PATCH mantendo intactos os campos não informados.

**Quando usar:** Enriqueça segmento, cidade ou score de várias empresas em lote.

**Rota da API:** `PATCH /api/companies/batch/edit`

```go
func (s *CompaniesService) BatchUpdate(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da empresa alvo em lotes. |
| `items.CompanyName` | `*string` | Não | Razão social ou nome fantasia da empresa. |
| `items.CompanyEmail` | `*string` | Não | E-mail institucional da empresa. |
| `items.CompanyWebsite` | `*string` | Não | Site corporativo. |
| `items.CompanyPhone` | `*string` | Não | Telefone principal da empresa. |
| `items.CompanyCity` | `*string` | Não | Cidade da sede. |
| `items.CompanyState` | `*string` | Não | Estado da sede. |
| `items.CompanyCountry` | `*string` | Não | País da sede. |
| `items.CompanyIndustry` | `*string` | Não | Setor ou ramo de atuação. |
| `items.Score` | `*int` | Não | Pontuação corporativa definida manualmente. |
| `items.Owner` | `*int` | Não | ID do usuário responsável pela conta. |
| `items.OverwriteWithBlank` | `*bool` | Não | Permite que valores vazios apaguem campos existentes durante mesclagem. |

**Retorno:** `(BatchResult[Company], *Response, error)`. BatchResult[Company] atualizado.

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
id := 20
city := "Curitiba"
res, _, err := client.Companies.BatchUpdate(ctx, []mautic.CompanyInput{{ID: &id, CompanyCity: &city}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Companies.Create

Cria uma nova empresa com campos padrão e campos personalizados opcionais.

**Quando usar:** Registre uma nova conta B2B antes de associar seus contatos.

**Rota da API:** `POST /api/companies/new`

```go
func (s *CompaniesService) Create(ctx context.Context, in CompanyInput) (Company, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da empresa alvo em lotes. |
| `in.CompanyName` | `*string` | Não | Razão social ou nome fantasia da empresa. |
| `in.CompanyEmail` | `*string` | Não | E-mail institucional da empresa. |
| `in.CompanyWebsite` | `*string` | Não | Site corporativo. |
| `in.CompanyPhone` | `*string` | Não | Telefone principal da empresa. |
| `in.CompanyCity` | `*string` | Não | Cidade da sede. |
| `in.CompanyState` | `*string` | Não | Estado da sede. |
| `in.CompanyCountry` | `*string` | Não | País da sede. |
| `in.CompanyIndustry` | `*string` | Não | Setor ou ramo de atuação. |
| `in.Score` | `*int` | Não | Pontuação corporativa definida manualmente. |
| `in.Owner` | `*int` | Não | ID do usuário responsável pela conta. |
| `in.OverwriteWithBlank` | `*bool` | Não | Permite que valores vazios apaguem campos existentes durante mesclagem. |

**Retorno:** `(Company, *Response, error)`. Company criada com ID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da empresa. |
| `Score` | `FlexInt` | Pontuação corporativa acumulada. |
| `IsPublished` | `bool` | Indica se o cadastro da empresa está ativo. |
| `Fields` | `EntityFields` | Campos agrupados e mapa plano All incluindo campos personalizados. |
| `Owner` | `*UserSummary` | Resumo do proprietário da conta corporativa. |
| `DateAdded` | `Timestamp` | Data de cadastro da empresa. |
| `DateModified` | `Timestamp` | Última alteração gravada na empresa. |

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
n := "Horizonte Tech"
site := "https://horizonte.example.com"
comp, _, err := client.Companies.Create(ctx, mautic.CompanyInput{CompanyName: &n, CompanyWebsite: &site})
if err != nil {
	return err
}
fmt.Println(comp.ID)
```

### Companies.Delete

Remove definitivamente uma empresa pelo ID.

**Quando usar:** Exclua um cadastro corporativo individual que não deve mais existir.

**Rota da API:** `DELETE /api/companies/{id}/delete`

```go
func (s *CompaniesService) Delete(ctx context.Context, id int) (Company, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da empresa a apagar. |

**Retorno:** `(Company, *Response, error)`. Company removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da empresa. |
| `Score` | `FlexInt` | Pontuação corporativa acumulada. |
| `IsPublished` | `bool` | Indica se o cadastro da empresa está ativo. |
| `Fields` | `EntityFields` | Campos agrupados e mapa plano All incluindo campos personalizados. |
| `Owner` | `*UserSummary` | Resumo do proprietário da conta corporativa. |
| `DateAdded` | `Timestamp` | Data de cadastro da empresa. |
| `DateModified` | `Timestamp` | Última alteração gravada na empresa. |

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
comp, _, err := client.Companies.Delete(ctx, 20)
if err != nil {
	return err
}
fmt.Println(comp.ID)
```

### Companies.Get

Busca todos os campos padrão e personalizados de uma empresa pelo ID.

**Quando usar:** Leia os dados cadastrais e o score de uma conta corporativa específica.

**Rota da API:** `GET /api/companies/{id}`

```go
func (s *CompaniesService) Get(ctx context.Context, id int) (Company, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da empresa consultada. |

**Retorno:** `(Company, *Response, error)`. Company encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da empresa. |
| `Score` | `FlexInt` | Pontuação corporativa acumulada. |
| `IsPublished` | `bool` | Indica se o cadastro da empresa está ativo. |
| `Fields` | `EntityFields` | Campos agrupados e mapa plano All incluindo campos personalizados. |
| `Owner` | `*UserSummary` | Resumo do proprietário da conta corporativa. |
| `DateAdded` | `Timestamp` | Data de cadastro da empresa. |
| `DateModified` | `Timestamp` | Última alteração gravada na empresa. |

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
comp, _, err := client.Companies.Get(ctx, 20)
if err != nil {
	return err
}
fmt.Println(comp.ID, comp.Score)
```

### Companies.List

Lista uma página de empresas com suporte a pesquisa do Mautic e ordenação.

**Quando usar:** Busque contas por nome, domínio ou cidade com paginação manual.

**Rota da API:** `GET /api/companies`

```go
func (s *CompaniesService) List(ctx context.Context, opts ListOptions) (Page[Company], *Response, error)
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

**Retorno:** `(Page[Company], *Response, error)`. Page[Company] com total e empresas da página.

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
page, _, err := client.Companies.List(ctx, mautic.ListOptions{Search: "companyname:Horizonte", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Companies.RemoveContact

Desvincula um contato de uma empresa no Mautic.

**Quando usar:** Atualize o relacionamento quando o contato mudar de organização.

**Rota da API:** `POST /api/companies/{companyID}/contact/{contactID}/remove`

```go
func (s *CompaniesService) RemoveContact(ctx context.Context, companyID, contactID int) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `companyID` | `int` | Sim | ID da empresa. |
| `contactID` | `int` | Sim | ID do contato a desvincular. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando a remoção do vínculo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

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
res, _, err := client.Companies.RemoveContact(ctx, 20, 101)
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Companies.Replace

Sobrescreve integralmente uma empresa via PUT (limpa campos omitidos e cria novo registro se o ID não existir).

**Quando usar:** Use apenas quando o payload tiver o cadastro completo da empresa; caso contrário prefira Companies.Update.

**Rota da API:** `PUT /api/companies/{id}/edit`

```go
func (s *CompaniesService) Replace(ctx context.Context, id int, in CompanyInput) (Company, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da empresa a substituir. |
| `in.ID` | `*int` | Não | ID da empresa alvo em lotes. |
| `in.CompanyName` | `*string` | Não | Razão social ou nome fantasia da empresa. |
| `in.CompanyEmail` | `*string` | Não | E-mail institucional da empresa. |
| `in.CompanyWebsite` | `*string` | Não | Site corporativo. |
| `in.CompanyPhone` | `*string` | Não | Telefone principal da empresa. |
| `in.CompanyCity` | `*string` | Não | Cidade da sede. |
| `in.CompanyState` | `*string` | Não | Estado da sede. |
| `in.CompanyCountry` | `*string` | Não | País da sede. |
| `in.CompanyIndustry` | `*string` | Não | Setor ou ramo de atuação. |
| `in.Score` | `*int` | Não | Pontuação corporativa definida manualmente. |
| `in.Owner` | `*int` | Não | ID do usuário responsável pela conta. |
| `in.OverwriteWithBlank` | `*bool` | Não | Permite que valores vazios apaguem campos existentes durante mesclagem. |

**Retorno:** `(Company, *Response, error)`. Company gravada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da empresa. |
| `Score` | `FlexInt` | Pontuação corporativa acumulada. |
| `IsPublished` | `bool` | Indica se o cadastro da empresa está ativo. |
| `Fields` | `EntityFields` | Campos agrupados e mapa plano All incluindo campos personalizados. |
| `Owner` | `*UserSummary` | Resumo do proprietário da conta corporativa. |
| `DateAdded` | `Timestamp` | Data de cadastro da empresa. |
| `DateModified` | `Timestamp` | Última alteração gravada na empresa. |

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
n := "Horizonte S.A."
comp, _, err := client.Companies.Replace(ctx, 20, mautic.CompanyInput{CompanyName: &n})
if err != nil {
	return err
}
fmt.Println(comp.ID)
```

### Companies.Update

Edita parcialmente campos de uma empresa via PATCH.

**Quando usar:** Atualize telefone, responsável ou score sem perder os demais campos corporativos.

**Rota da API:** `PATCH /api/companies/{id}/edit`

```go
func (s *CompaniesService) Update(ctx context.Context, id int, in CompanyInput) (Company, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da empresa a atualizar. |
| `in.ID` | `*int` | Não | ID da empresa alvo em lotes. |
| `in.CompanyName` | `*string` | Não | Razão social ou nome fantasia da empresa. |
| `in.CompanyEmail` | `*string` | Não | E-mail institucional da empresa. |
| `in.CompanyWebsite` | `*string` | Não | Site corporativo. |
| `in.CompanyPhone` | `*string` | Não | Telefone principal da empresa. |
| `in.CompanyCity` | `*string` | Não | Cidade da sede. |
| `in.CompanyState` | `*string` | Não | Estado da sede. |
| `in.CompanyCountry` | `*string` | Não | País da sede. |
| `in.CompanyIndustry` | `*string` | Não | Setor ou ramo de atuação. |
| `in.Score` | `*int` | Não | Pontuação corporativa definida manualmente. |
| `in.Owner` | `*int` | Não | ID do usuário responsável pela conta. |
| `in.OverwriteWithBlank` | `*bool` | Não | Permite que valores vazios apaguem campos existentes durante mesclagem. |

**Retorno:** `(Company, *Response, error)`. Company atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da empresa. |
| `Score` | `FlexInt` | Pontuação corporativa acumulada. |
| `IsPublished` | `bool` | Indica se o cadastro da empresa está ativo. |
| `Fields` | `EntityFields` | Campos agrupados e mapa plano All incluindo campos personalizados. |
| `Owner` | `*UserSummary` | Resumo do proprietário da conta corporativa. |
| `DateAdded` | `Timestamp` | Data de cadastro da empresa. |
| `DateModified` | `Timestamp` | Última alteração gravada na empresa. |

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
score := 80
comp, _, err := client.Companies.Update(ctx, 20, mautic.CompanyInput{Score: &score})
if err != nil {
	return err
}
fmt.Println(comp.Score)
```

