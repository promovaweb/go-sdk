# Fields (Mautic SDK para Go)

Definições de campos personalizados de contatos ("contact") e empresas ("company").

### Fields.All

Itera sobre todos os campos personalizados definidos para contatos ou empresas.

**Quando usar:** Mapeie todos os aliases customizados de um objeto ("contact" ou "company") sem paginar manualmente.

**Rota da API:** Iterador Go que pagina Fields.List automaticamente.

```go
func (s *FieldsService) All(ctx context.Context, object string, opts ListOptions) iter.Seq2[Field, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo (FieldObjectContact "contact" ou FieldObjectCompany "company"). |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `iter.Seq2[Field, error]`. iter.Seq2[Field, error] emitindo cada definição de campo.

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
for f, err := range client.Fields.All(ctx, mautic.FieldObjectContact, mautic.ListOptions{Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(f.Alias, f.Type)
}
```

### Fields.BatchCreate

Cria vários campos personalizados em contatos ou empresas de uma vez.

**Quando usar:** Provisione em lote o esquema de campos extras exigido pela sua integração.

**Rota da API:** `POST /api/fields/{object}/batch/new`

```go
func (s *FieldsService) BatchCreate(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `items.ID` | `*int` | Não | ID do campo alvo em lotes. |
| `items.Label` | `*string` | Não | Rótulo visível do campo. |
| `items.Alias` | `*string` | Não | Alias único da coluna. |
| `items.Type` | `*string` | Não | Tipo de dado do campo. |
| `items.Group` | `*string` | Não | Grupo de exibição no perfil. |
| `items.Object` | `*string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.DefaultValue` | `*string` | Não | Valor padrão opcional. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o campo. |
| `items.IsRequired` | `*bool` | Sim | Exige preenchimento. |
| `items.IsPubliclyUpdatable` | `*bool` | Não | Libera atualização por rastreamento público. |
| `items.IsUniqueIdentifier` | `*bool` | Não | Usa o campo na deduplicação. |
| `items.Order` | `*int` | Não | Ordem de exibição. |
| `items.Properties` | `json.RawMessage` | Não | Configuração JSON específica do tipo. |

**Retorno:** `(BatchResult[Field], *Response, error)`. BatchResult[Field] com os campos criados.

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
l := "Plano Atual"
t := "text"
res, _, err := client.Fields.BatchCreate(ctx, mautic.FieldObjectContact, []mautic.FieldInput{{Label: &l, Type: &t}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Fields.BatchDelete

Remove permanentemente os campos personalizados listados em ids e apaga os valores salvos desses campos em todos os contatos ou empresas.

**Quando usar:** Exclua em lote campos customizados sem uso apenas após confirmar que os dados gravados neles podem ser descartados.

**Rota da API:** `DELETE /api/fields/{object}/batch/delete`

```go
func (s *FieldsService) BatchDelete(ctx context.Context, object string, ids []int) (BatchResult[Field], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `ids` | `[]int` | Sim | IDs dos campos a excluir. |

**Retorno:** `(BatchResult[Field], *Response, error)`. BatchResult[Field] com o desfecho das exclusões.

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
res, _, err := client.Fields.BatchDelete(ctx, mautic.FieldObjectContact, []int{60, 61})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Fields.BatchReplace

Substitui inteiramente vários campos personalizados via PUT.

**Quando usar:** Reenvie a definição completa de múltiplos campos de contato ou empresa.

**Rota da API:** `PUT /api/fields/{object}/batch/edit`

```go
func (s *FieldsService) BatchReplace(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `items.ID` | `*int` | Não | ID do campo alvo em lotes. |
| `items.Label` | `*string` | Não | Rótulo visível do campo. |
| `items.Alias` | `*string` | Não | Alias único da coluna. |
| `items.Type` | `*string` | Não | Tipo de dado do campo. |
| `items.Group` | `*string` | Não | Grupo de exibição no perfil. |
| `items.Object` | `*string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.DefaultValue` | `*string` | Não | Valor padrão opcional. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o campo. |
| `items.IsRequired` | `*bool` | Sim | Exige preenchimento. |
| `items.IsPubliclyUpdatable` | `*bool` | Não | Libera atualização por rastreamento público. |
| `items.IsUniqueIdentifier` | `*bool` | Não | Usa o campo na deduplicação. |
| `items.Order` | `*int` | Não | Ordem de exibição. |
| `items.Properties` | `json.RawMessage` | Não | Configuração JSON específica do tipo. |

**Retorno:** `(BatchResult[Field], *Response, error)`. BatchResult[Field] resultante.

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
id := 60
l := "Plano Assinado"
res, _, err := client.Fields.BatchReplace(ctx, mautic.FieldObjectContact, []mautic.FieldInput{{ID: &id, Label: &l}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Fields.BatchUpdate

Aplica edições parciais via PATCH em múltiplos campos personalizados.

**Quando usar:** Reordene, publique ou renomeie vários campos sem alterar tipo ou propriedades.

**Rota da API:** `PATCH /api/fields/{object}/batch/edit`

```go
func (s *FieldsService) BatchUpdate(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `items.ID` | `*int` | Não | ID do campo alvo em lotes. |
| `items.Label` | `*string` | Não | Rótulo visível do campo. |
| `items.Alias` | `*string` | Não | Alias único da coluna. |
| `items.Type` | `*string` | Não | Tipo de dado do campo. |
| `items.Group` | `*string` | Não | Grupo de exibição no perfil. |
| `items.Object` | `*string` | Não | Entidade alvo ("lead" ou "company"). |
| `items.DefaultValue` | `*string` | Não | Valor padrão opcional. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o campo. |
| `items.IsRequired` | `*bool` | Sim | Exige preenchimento. |
| `items.IsPubliclyUpdatable` | `*bool` | Não | Libera atualização por rastreamento público. |
| `items.IsUniqueIdentifier` | `*bool` | Não | Usa o campo na deduplicação. |
| `items.Order` | `*int` | Não | Ordem de exibição. |
| `items.Properties` | `json.RawMessage` | Não | Configuração JSON específica do tipo. |

**Retorno:** `(BatchResult[Field], *Response, error)`. BatchResult[Field] atualizado.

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
id := 60
pub := true
res, _, err := client.Fields.BatchUpdate(ctx, mautic.FieldObjectContact, []mautic.FieldInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Fields.Create

Cria um novo campo personalizado em contatos ou empresas.

**Quando usar:** Adicione um atributo próprio do seu negócio ao esquema do Mautic.

**Rota da API:** `POST /api/fields/{object}/new`

```go
func (s *FieldsService) Create(ctx context.Context, object string, in FieldInput) (Field, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `in.ID` | `*int` | Não | ID do campo alvo em lotes. |
| `in.Label` | `*string` | Não | Rótulo visível do campo. |
| `in.Alias` | `*string` | Não | Alias único da coluna. |
| `in.Type` | `*string` | Não | Tipo de dado do campo. |
| `in.Group` | `*string` | Não | Grupo de exibição no perfil. |
| `in.Object` | `*string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.DefaultValue` | `*string` | Não | Valor padrão opcional. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o campo. |
| `in.IsRequired` | `*bool` | Sim | Exige preenchimento. |
| `in.IsPubliclyUpdatable` | `*bool` | Não | Libera atualização por rastreamento público. |
| `in.IsUniqueIdentifier` | `*bool` | Não | Usa o campo na deduplicação. |
| `in.Order` | `*int` | Não | Ordem de exibição. |
| `in.Properties` | `json.RawMessage` | Não | Configuração JSON específica do tipo. |

**Retorno:** `(Field, *Response, error)`. Field criado com alias e ID.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do campo. |
| `Label` | `string` | Rótulo exibido na interface. |
| `Alias` | `string` | Nome único da coluna na API e no banco. |
| `Type` | `string` | Tipo de dado (text, email, select, boolean, etc.). |
| `Group` | `string` | Grupo visual (core, social, personal ou professional). |
| `Object` | `string` | Entidade dona do campo ("lead" ou "company"). |
| `DefaultValue` | `string` | Valor padrão preenchido em novos cadastros. |
| `IsPublished` | `bool` | Indica se o campo está ativo. |
| `IsRequired` | `bool` | Torna o preenchimento obrigatório. |
| `IsPubliclyUpdatable` | `bool` | Permite atualizar o campo por pixels ou chamadas públicas de rastreamento. |
| `IsUniqueIdentifier` | `bool` | Inclui o campo na chave de deduplicação de contatos/empresas. |
| `Order` | `FlexInt` | Posição visual do campo no grupo. |
| `Properties` | `json.RawMessage` | Opções JSON específicas do tipo (como lista de opções de select). |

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
l := "Código Cliente"
a := "codigo_cliente"
t := "text"
f, _, err := client.Fields.Create(ctx, mautic.FieldObjectContact, mautic.FieldInput{Label: &l, Alias: &a, Type: &t})
if err != nil {
	return err
}
fmt.Println(f.ID, f.Alias)
```

### Fields.Delete

Exclui definitivamente um campo personalizado e apaga os valores desse campo em todos os contatos ou empresas da instância.

**Quando usar:** Remova um campo customizado apenas quando não precisar mais dos valores já gravados nele.

**Rota da API:** `DELETE /api/fields/{object}/{id}/delete`

```go
func (s *FieldsService) Delete(ctx context.Context, object string, id int) (Field, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `id` | `int` | Sim | ID do campo a excluir. |

**Retorno:** `(Field, *Response, error)`. Field excluído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do campo. |
| `Label` | `string` | Rótulo exibido na interface. |
| `Alias` | `string` | Nome único da coluna na API e no banco. |
| `Type` | `string` | Tipo de dado (text, email, select, boolean, etc.). |
| `Group` | `string` | Grupo visual (core, social, personal ou professional). |
| `Object` | `string` | Entidade dona do campo ("lead" ou "company"). |
| `DefaultValue` | `string` | Valor padrão preenchido em novos cadastros. |
| `IsPublished` | `bool` | Indica se o campo está ativo. |
| `IsRequired` | `bool` | Torna o preenchimento obrigatório. |
| `IsPubliclyUpdatable` | `bool` | Permite atualizar o campo por pixels ou chamadas públicas de rastreamento. |
| `IsUniqueIdentifier` | `bool` | Inclui o campo na chave de deduplicação de contatos/empresas. |
| `Order` | `FlexInt` | Posição visual do campo no grupo. |
| `Properties` | `json.RawMessage` | Opções JSON específicas do tipo (como lista de opções de select). |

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
f, _, err := client.Fields.Delete(ctx, mautic.FieldObjectContact, 60)
if err != nil {
	return err
}
fmt.Println(f.Alias)
```

### Fields.Get

Consulta tipo, grupo, alias, obrigatoriedade e opções de um campo personalizado.

**Quando usar:** Verifique se um campo aceita atualização pública ou atua como identificador único.

**Rota da API:** `GET /api/fields/{object}/{id}`

```go
func (s *FieldsService) Get(ctx context.Context, object string, id int) (Field, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `id` | `int` | Sim | ID do campo. |

**Retorno:** `(Field, *Response, error)`. Field encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do campo. |
| `Label` | `string` | Rótulo exibido na interface. |
| `Alias` | `string` | Nome único da coluna na API e no banco. |
| `Type` | `string` | Tipo de dado (text, email, select, boolean, etc.). |
| `Group` | `string` | Grupo visual (core, social, personal ou professional). |
| `Object` | `string` | Entidade dona do campo ("lead" ou "company"). |
| `DefaultValue` | `string` | Valor padrão preenchido em novos cadastros. |
| `IsPublished` | `bool` | Indica se o campo está ativo. |
| `IsRequired` | `bool` | Torna o preenchimento obrigatório. |
| `IsPubliclyUpdatable` | `bool` | Permite atualizar o campo por pixels ou chamadas públicas de rastreamento. |
| `IsUniqueIdentifier` | `bool` | Inclui o campo na chave de deduplicação de contatos/empresas. |
| `Order` | `FlexInt` | Posição visual do campo no grupo. |
| `Properties` | `json.RawMessage` | Opções JSON específicas do tipo (como lista de opções de select). |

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
f, _, err := client.Fields.Get(ctx, mautic.FieldObjectContact, 60)
if err != nil {
	return err
}
fmt.Println(f.Label, f.IsUniqueIdentifier)
```

### Fields.List

Lista uma página de definições de campos para "contact" ou "company".

**Quando usar:** Consulte o esquema de campos personalizados com paginação manual.

**Rota da API:** `GET /api/fields/{object}`

```go
func (s *FieldsService) List(ctx context.Context, object string, opts ListOptions) (Page[Field], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[Field], *Response, error)`. Page[Field] da consulta.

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
page, _, err := client.Fields.List(ctx, mautic.FieldObjectContact, mautic.ListOptions{Limit: 50})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Fields.Replace

Substitui completamente um campo personalizado via PUT (campos omitidos são limpos).

**Quando usar:** Use apenas em substituições integrais da definição; prefira Fields.Update para ajustes simples.

**Rota da API:** `PUT /api/fields/{object}/{id}/edit`

```go
func (s *FieldsService) Replace(ctx context.Context, object string, id int, in FieldInput) (Field, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `id` | `int` | Sim | ID do campo. |
| `in.ID` | `*int` | Não | ID do campo alvo em lotes. |
| `in.Label` | `*string` | Não | Rótulo visível do campo. |
| `in.Alias` | `*string` | Não | Alias único da coluna. |
| `in.Type` | `*string` | Não | Tipo de dado do campo. |
| `in.Group` | `*string` | Não | Grupo de exibição no perfil. |
| `in.Object` | `*string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.DefaultValue` | `*string` | Não | Valor padrão opcional. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o campo. |
| `in.IsRequired` | `*bool` | Sim | Exige preenchimento. |
| `in.IsPubliclyUpdatable` | `*bool` | Não | Libera atualização por rastreamento público. |
| `in.IsUniqueIdentifier` | `*bool` | Não | Usa o campo na deduplicação. |
| `in.Order` | `*int` | Não | Ordem de exibição. |
| `in.Properties` | `json.RawMessage` | Não | Configuração JSON específica do tipo. |

**Retorno:** `(Field, *Response, error)`. Field gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do campo. |
| `Label` | `string` | Rótulo exibido na interface. |
| `Alias` | `string` | Nome único da coluna na API e no banco. |
| `Type` | `string` | Tipo de dado (text, email, select, boolean, etc.). |
| `Group` | `string` | Grupo visual (core, social, personal ou professional). |
| `Object` | `string` | Entidade dona do campo ("lead" ou "company"). |
| `DefaultValue` | `string` | Valor padrão preenchido em novos cadastros. |
| `IsPublished` | `bool` | Indica se o campo está ativo. |
| `IsRequired` | `bool` | Torna o preenchimento obrigatório. |
| `IsPubliclyUpdatable` | `bool` | Permite atualizar o campo por pixels ou chamadas públicas de rastreamento. |
| `IsUniqueIdentifier` | `bool` | Inclui o campo na chave de deduplicação de contatos/empresas. |
| `Order` | `FlexInt` | Posição visual do campo no grupo. |
| `Properties` | `json.RawMessage` | Opções JSON específicas do tipo (como lista de opções de select). |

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
l := "Código ERP"
f, _, err := client.Fields.Replace(ctx, mautic.FieldObjectContact, 60, mautic.FieldInput{Label: &l})
if err != nil {
	return err
}
fmt.Println(f.Label)
```

### Fields.Update

Altera parcialmente rótulo, grupo, ordem ou flags de um campo personalizado via PATCH.

**Quando usar:** Ajuste propriedades do campo sem apagar suas opções ou tipo.

**Rota da API:** `PATCH /api/fields/{object}/{id}/edit`

```go
func (s *FieldsService) Update(ctx context.Context, object string, id int, in FieldInput) (Field, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `object` | `string` | Sim | Objeto alvo ("contact" ou "company"). |
| `id` | `int` | Sim | ID do campo. |
| `in.ID` | `*int` | Não | ID do campo alvo em lotes. |
| `in.Label` | `*string` | Não | Rótulo visível do campo. |
| `in.Alias` | `*string` | Não | Alias único da coluna. |
| `in.Type` | `*string` | Não | Tipo de dado do campo. |
| `in.Group` | `*string` | Não | Grupo de exibição no perfil. |
| `in.Object` | `*string` | Não | Entidade alvo ("lead" ou "company"). |
| `in.DefaultValue` | `*string` | Não | Valor padrão opcional. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o campo. |
| `in.IsRequired` | `*bool` | Sim | Exige preenchimento. |
| `in.IsPubliclyUpdatable` | `*bool` | Não | Libera atualização por rastreamento público. |
| `in.IsUniqueIdentifier` | `*bool` | Não | Usa o campo na deduplicação. |
| `in.Order` | `*int` | Não | Ordem de exibição. |
| `in.Properties` | `json.RawMessage` | Não | Configuração JSON específica do tipo. |

**Retorno:** `(Field, *Response, error)`. Field atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do campo. |
| `Label` | `string` | Rótulo exibido na interface. |
| `Alias` | `string` | Nome único da coluna na API e no banco. |
| `Type` | `string` | Tipo de dado (text, email, select, boolean, etc.). |
| `Group` | `string` | Grupo visual (core, social, personal ou professional). |
| `Object` | `string` | Entidade dona do campo ("lead" ou "company"). |
| `DefaultValue` | `string` | Valor padrão preenchido em novos cadastros. |
| `IsPublished` | `bool` | Indica se o campo está ativo. |
| `IsRequired` | `bool` | Torna o preenchimento obrigatório. |
| `IsPubliclyUpdatable` | `bool` | Permite atualizar o campo por pixels ou chamadas públicas de rastreamento. |
| `IsUniqueIdentifier` | `bool` | Inclui o campo na chave de deduplicação de contatos/empresas. |
| `Order` | `FlexInt` | Posição visual do campo no grupo. |
| `Properties` | `json.RawMessage` | Opções JSON específicas do tipo (como lista de opções de select). |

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
req := true
f, _, err := client.Fields.Update(ctx, mautic.FieldObjectContact, 60, mautic.FieldInput{IsRequired: &req})
if err != nil {
	return err
}
fmt.Println(f.IsRequired)
```

