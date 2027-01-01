# Forms (Mautic SDK para Go)

Formulários de captura, remoção de campos ou ações e consulta de submissões por formulário ou contato.

### Forms.All

Itera por todos os formulários de captura (standalone ou de campanha) do Mautic.

**Quando usar:** Inventarie todos os formulários publicados sem controlar paginação manual.

**Rota da API:** Iterador Go que pagina Forms.List automaticamente.

```go
func (s *FormsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Form, error]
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

**Retorno:** `iter.Seq2[Form, error]`. iter.Seq2[Form, error] entregando cada formulário.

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
for form, err := range client.Forms.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(form.ID, form.Alias)
}
```

### Forms.BatchCreate

Cria vários formulários de captura em uma só chamada.

**Quando usar:** Provisione formulários padrão para múltiplas landing pages de uma vez.

**Rota da API:** `POST /api/forms/batch/new`

```go
func (s *FormsService) BatchCreate(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do formulário alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do formulário. |
| `items.Alias` | `*string` | Não | Alias único do formulário. |
| `items.Description` | `*string` | Não | Observação sobre a captura. |
| `items.FormType` | `*string` | Não | Define "standalone" ou "campaign". |
| `items.IsPublished` | `*bool` | Não | Libera ou pausa envios no formulário. |
| `items.InKioskMode` | `*bool` | Não | Ativa ou desativa modo quiosque sem cookies. |
| `items.RenderStyle` | `*bool` | Não | Controla renderização do estilo padrão. |
| `items.PostAction` | `*string` | Não | Define o comportamento pós-submissão. |
| `items.PostActionProperty` | `*string` | Não | Texto de agradecimento ou URL de destino pós-envio. |
| `items.Fields.ID` | `FlexInt` | Não | Identificador do campo no formulário. |
| `items.Fields.Label` | `string` | Não | Rótulo visível ao visitante. |
| `items.Fields.ShowLabel` | `*bool` | Não | Controla se o rótulo aparece acima do input. |
| `items.Fields.Alias` | `string` | Não | Chave única do campo na submissão. |
| `items.Fields.Type` | `string` | Não | Tipo do controle (text, email, select, checkboxgrp, button, etc.). |
| `items.Fields.DefaultValue` | `string` | Não | Valor inicial preenchido no campo. |
| `items.Fields.IsRequired` | `*bool` | Não | Torna o preenchimento obrigatório. |
| `items.Fields.ValidationMessage` | `string` | Não | Mensagem exibida quando a validação falha. |
| `items.Fields.HelpMessage` | `string` | Não | Texto de ajuda abaixo do campo. |
| `items.Fields.Order` | `FlexInt` | Não | Posição visual do campo no formulário. |
| `items.Fields.SaveResult` | `*bool` | Não | Define se o valor enviado é salvo na submissão. |
| `items.Fields.IsAutoFill` | `*bool` | Não | Preenche automaticamente com dados já conhecidos do contato. |
| `items.Fields.MappedObject` | `string` | Não | Entidade destino do mapeamento ("contact" ou "company"). |
| `items.Fields.MappedField` | `string` | Não | Alias do campo do contato ou empresa atualizado pelo envio. |
| `items.Fields.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de campo. |
| `items.Actions.ID` | `FlexInt` | Não | Identificador da ação no formulário. |
| `items.Actions.Name` | `string` | Não | Nome exibido da ação. |
| `items.Actions.Description` | `string` | Não | Notas sobre o que a ação faz. |
| `items.Actions.Type` | `string` | Não | Chave técnica da ação (ex.: "email.send.lead"). |
| `items.Actions.Order` | `FlexInt` | Não | Ordem de execução após o envio. |
| `items.Actions.Properties` | `json.RawMessage` | Não | Configuração JSON específica da ação. |
| `items.Category` | `*int` | Não | ID da categoria do formulário. |

**Retorno:** `(BatchResult[Form], *Response, error)`. BatchResult[Form] com os formulários salvos.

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
n := "Contato Site"
ft := "standalone"
res, _, err := client.Forms.BatchCreate(ctx, []mautic.FormInput{{Name: &n, FormType: &ft}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Forms.BatchDelete

Apaga definitivamente os formulários listados em ids.

**Quando usar:** Exclua em lote formulários de campanhas antigas.

**Rota da API:** `DELETE /api/forms/batch/delete`

```go
func (s *FormsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Form], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos formulários a apagar. |

**Retorno:** `(BatchResult[Form], *Response, error)`. BatchResult[Form] das exclusões.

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
res, _, err := client.Forms.BatchDelete(ctx, []int{8, 9})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Forms.BatchReplace

Substitui integralmente vários formulários via PUT.

**Quando usar:** Reenvie a definição completa de campos e ações de múltiplos formulários.

**Rota da API:** `PUT /api/forms/batch/edit`

```go
func (s *FormsService) BatchReplace(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do formulário alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do formulário. |
| `items.Alias` | `*string` | Não | Alias único do formulário. |
| `items.Description` | `*string` | Não | Observação sobre a captura. |
| `items.FormType` | `*string` | Não | Define "standalone" ou "campaign". |
| `items.IsPublished` | `*bool` | Não | Libera ou pausa envios no formulário. |
| `items.InKioskMode` | `*bool` | Não | Ativa ou desativa modo quiosque sem cookies. |
| `items.RenderStyle` | `*bool` | Não | Controla renderização do estilo padrão. |
| `items.PostAction` | `*string` | Não | Define o comportamento pós-submissão. |
| `items.PostActionProperty` | `*string` | Não | Texto de agradecimento ou URL de destino pós-envio. |
| `items.Fields.ID` | `FlexInt` | Não | Identificador do campo no formulário. |
| `items.Fields.Label` | `string` | Não | Rótulo visível ao visitante. |
| `items.Fields.ShowLabel` | `*bool` | Não | Controla se o rótulo aparece acima do input. |
| `items.Fields.Alias` | `string` | Não | Chave única do campo na submissão. |
| `items.Fields.Type` | `string` | Não | Tipo do controle (text, email, select, checkboxgrp, button, etc.). |
| `items.Fields.DefaultValue` | `string` | Não | Valor inicial preenchido no campo. |
| `items.Fields.IsRequired` | `*bool` | Não | Torna o preenchimento obrigatório. |
| `items.Fields.ValidationMessage` | `string` | Não | Mensagem exibida quando a validação falha. |
| `items.Fields.HelpMessage` | `string` | Não | Texto de ajuda abaixo do campo. |
| `items.Fields.Order` | `FlexInt` | Não | Posição visual do campo no formulário. |
| `items.Fields.SaveResult` | `*bool` | Não | Define se o valor enviado é salvo na submissão. |
| `items.Fields.IsAutoFill` | `*bool` | Não | Preenche automaticamente com dados já conhecidos do contato. |
| `items.Fields.MappedObject` | `string` | Não | Entidade destino do mapeamento ("contact" ou "company"). |
| `items.Fields.MappedField` | `string` | Não | Alias do campo do contato ou empresa atualizado pelo envio. |
| `items.Fields.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de campo. |
| `items.Actions.ID` | `FlexInt` | Não | Identificador da ação no formulário. |
| `items.Actions.Name` | `string` | Não | Nome exibido da ação. |
| `items.Actions.Description` | `string` | Não | Notas sobre o que a ação faz. |
| `items.Actions.Type` | `string` | Não | Chave técnica da ação (ex.: "email.send.lead"). |
| `items.Actions.Order` | `FlexInt` | Não | Ordem de execução após o envio. |
| `items.Actions.Properties` | `json.RawMessage` | Não | Configuração JSON específica da ação. |
| `items.Category` | `*int` | Não | ID da categoria do formulário. |

**Retorno:** `(BatchResult[Form], *Response, error)`. BatchResult[Form] após substituição.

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
id := 8
n := "Contato v2"
res, _, err := client.Forms.BatchReplace(ctx, []mautic.FormInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Forms.BatchUpdate

Altera parcialmente múltiplos formulários via PATCH preservando campos e ações não enviados.

**Quando usar:** Ajuste ação pós-envio ou publicação de vários formulários em lote.

**Rota da API:** `PATCH /api/forms/batch/edit`

```go
func (s *FormsService) BatchUpdate(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do formulário alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do formulário. |
| `items.Alias` | `*string` | Não | Alias único do formulário. |
| `items.Description` | `*string` | Não | Observação sobre a captura. |
| `items.FormType` | `*string` | Não | Define "standalone" ou "campaign". |
| `items.IsPublished` | `*bool` | Não | Libera ou pausa envios no formulário. |
| `items.InKioskMode` | `*bool` | Não | Ativa ou desativa modo quiosque sem cookies. |
| `items.RenderStyle` | `*bool` | Não | Controla renderização do estilo padrão. |
| `items.PostAction` | `*string` | Não | Define o comportamento pós-submissão. |
| `items.PostActionProperty` | `*string` | Não | Texto de agradecimento ou URL de destino pós-envio. |
| `items.Fields.ID` | `FlexInt` | Não | Identificador do campo no formulário. |
| `items.Fields.Label` | `string` | Não | Rótulo visível ao visitante. |
| `items.Fields.ShowLabel` | `*bool` | Não | Controla se o rótulo aparece acima do input. |
| `items.Fields.Alias` | `string` | Não | Chave única do campo na submissão. |
| `items.Fields.Type` | `string` | Não | Tipo do controle (text, email, select, checkboxgrp, button, etc.). |
| `items.Fields.DefaultValue` | `string` | Não | Valor inicial preenchido no campo. |
| `items.Fields.IsRequired` | `*bool` | Não | Torna o preenchimento obrigatório. |
| `items.Fields.ValidationMessage` | `string` | Não | Mensagem exibida quando a validação falha. |
| `items.Fields.HelpMessage` | `string` | Não | Texto de ajuda abaixo do campo. |
| `items.Fields.Order` | `FlexInt` | Não | Posição visual do campo no formulário. |
| `items.Fields.SaveResult` | `*bool` | Não | Define se o valor enviado é salvo na submissão. |
| `items.Fields.IsAutoFill` | `*bool` | Não | Preenche automaticamente com dados já conhecidos do contato. |
| `items.Fields.MappedObject` | `string` | Não | Entidade destino do mapeamento ("contact" ou "company"). |
| `items.Fields.MappedField` | `string` | Não | Alias do campo do contato ou empresa atualizado pelo envio. |
| `items.Fields.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de campo. |
| `items.Actions.ID` | `FlexInt` | Não | Identificador da ação no formulário. |
| `items.Actions.Name` | `string` | Não | Nome exibido da ação. |
| `items.Actions.Description` | `string` | Não | Notas sobre o que a ação faz. |
| `items.Actions.Type` | `string` | Não | Chave técnica da ação (ex.: "email.send.lead"). |
| `items.Actions.Order` | `FlexInt` | Não | Ordem de execução após o envio. |
| `items.Actions.Properties` | `json.RawMessage` | Não | Configuração JSON específica da ação. |
| `items.Category` | `*int` | Não | ID da categoria do formulário. |

**Retorno:** `(BatchResult[Form], *Response, error)`. BatchResult[Form] atualizado.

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
id := 8
pub := true
res, _, err := client.Forms.BatchUpdate(ctx, []mautic.FormInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Forms.Create

Cria um novo formulário com seus campos, mapeamentos e ações pós-envio.

**Quando usar:** Cadastre um formulário de captura de leads ou inscrição de evento.

**Rota da API:** `POST /api/forms/new`

```go
func (s *FormsService) Create(ctx context.Context, in FormInput) (Form, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do formulário alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do formulário. |
| `in.Alias` | `*string` | Não | Alias único do formulário. |
| `in.Description` | `*string` | Não | Observação sobre a captura. |
| `in.FormType` | `*string` | Não | Define "standalone" ou "campaign". |
| `in.IsPublished` | `*bool` | Não | Libera ou pausa envios no formulário. |
| `in.InKioskMode` | `*bool` | Não | Ativa ou desativa modo quiosque sem cookies. |
| `in.RenderStyle` | `*bool` | Não | Controla renderização do estilo padrão. |
| `in.PostAction` | `*string` | Não | Define o comportamento pós-submissão. |
| `in.PostActionProperty` | `*string` | Não | Texto de agradecimento ou URL de destino pós-envio. |
| `in.Fields.ID` | `FlexInt` | Não | Identificador do campo no formulário. |
| `in.Fields.Label` | `string` | Não | Rótulo visível ao visitante. |
| `in.Fields.ShowLabel` | `*bool` | Não | Controla se o rótulo aparece acima do input. |
| `in.Fields.Alias` | `string` | Não | Chave única do campo na submissão. |
| `in.Fields.Type` | `string` | Não | Tipo do controle (text, email, select, checkboxgrp, button, etc.). |
| `in.Fields.DefaultValue` | `string` | Não | Valor inicial preenchido no campo. |
| `in.Fields.IsRequired` | `*bool` | Não | Torna o preenchimento obrigatório. |
| `in.Fields.ValidationMessage` | `string` | Não | Mensagem exibida quando a validação falha. |
| `in.Fields.HelpMessage` | `string` | Não | Texto de ajuda abaixo do campo. |
| `in.Fields.Order` | `FlexInt` | Não | Posição visual do campo no formulário. |
| `in.Fields.SaveResult` | `*bool` | Não | Define se o valor enviado é salvo na submissão. |
| `in.Fields.IsAutoFill` | `*bool` | Não | Preenche automaticamente com dados já conhecidos do contato. |
| `in.Fields.MappedObject` | `string` | Não | Entidade destino do mapeamento ("contact" ou "company"). |
| `in.Fields.MappedField` | `string` | Não | Alias do campo do contato ou empresa atualizado pelo envio. |
| `in.Fields.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de campo. |
| `in.Actions.ID` | `FlexInt` | Não | Identificador da ação no formulário. |
| `in.Actions.Name` | `string` | Não | Nome exibido da ação. |
| `in.Actions.Description` | `string` | Não | Notas sobre o que a ação faz. |
| `in.Actions.Type` | `string` | Não | Chave técnica da ação (ex.: "email.send.lead"). |
| `in.Actions.Order` | `FlexInt` | Não | Ordem de execução após o envio. |
| `in.Actions.Properties` | `json.RawMessage` | Não | Configuração JSON específica da ação. |
| `in.Category` | `*int` | Não | ID da categoria do formulário. |

**Retorno:** `(Form, *Response, error)`. Form criado com ID e alias.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do formulário. |
| `Name` | `string` | Nome interno do formulário. |
| `Alias` | `string` | Identificador único usado no embed e na URL. |
| `Description` | `string` | Resumo do objetivo de captura. |
| `FormType` | `string` | Tipo do formulário: "standalone" ou "campaign". |
| `IsPublished` | `bool` | Indica se o formulário aceita novos envios. |
| `InKioskMode` | `bool` | Quando true, desabilita cookies de rastreamento no envio (útil em totens/eventos). |
| `RenderStyle` | `bool` | Indica se o Mautic aplica CSS padrão ao renderizar o formulário. |
| `PostAction` | `string` | Ação após envio ("return", "redirect" ou "message"). |
| `PostActionProperty` | `string` | Mensagem exibida ou URL de redirecionamento após envio. |
| `Fields` | `ListMap[FormField]` | Mapa de campos configurados no formulário. |
| `Actions` | `ListMap[FormAction]` | Mapa de ações disparadas ao receber submissões. |
| `Category` | `*CategorySummary` | Categoria do formulário, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do formulário. |
| `DateModified` | `Timestamp` | Data da última edição do formulário. |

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
n := "Inscrição Webinar"
ft := "standalone"
form, _, err := client.Forms.Create(ctx, mautic.FormInput{Name: &n, FormType: &ft})
if err != nil {
	return err
}
fmt.Println(form.ID)
```

### Forms.Delete

Exclui permanentemente um formulário pelo ID.

**Quando usar:** Remova um formulário encerrado que não deve mais aceitar envios.

**Rota da API:** `DELETE /api/forms/{id}/delete`

```go
func (s *FormsService) Delete(ctx context.Context, id int) (Form, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do formulário a apagar. |

**Retorno:** `(Form, *Response, error)`. Form removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do formulário. |
| `Name` | `string` | Nome interno do formulário. |
| `Alias` | `string` | Identificador único usado no embed e na URL. |
| `Description` | `string` | Resumo do objetivo de captura. |
| `FormType` | `string` | Tipo do formulário: "standalone" ou "campaign". |
| `IsPublished` | `bool` | Indica se o formulário aceita novos envios. |
| `InKioskMode` | `bool` | Quando true, desabilita cookies de rastreamento no envio (útil em totens/eventos). |
| `RenderStyle` | `bool` | Indica se o Mautic aplica CSS padrão ao renderizar o formulário. |
| `PostAction` | `string` | Ação após envio ("return", "redirect" ou "message"). |
| `PostActionProperty` | `string` | Mensagem exibida ou URL de redirecionamento após envio. |
| `Fields` | `ListMap[FormField]` | Mapa de campos configurados no formulário. |
| `Actions` | `ListMap[FormAction]` | Mapa de ações disparadas ao receber submissões. |
| `Category` | `*CategorySummary` | Categoria do formulário, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do formulário. |
| `DateModified` | `Timestamp` | Data da última edição do formulário. |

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
form, _, err := client.Forms.Delete(ctx, 8)
if err != nil {
	return err
}
fmt.Println(form.Name)
```

### Forms.DeleteActions

Remove permanentemente as ações pós-envio indicadas de um formulário.

**Quando usar:** Desative ações específicas (como envio de e-mail ou webhook) sem recriar o formulário.

**Rota da API:** `DELETE /api/forms/{formID}/actions/delete`

```go
func (s *FormsService) DeleteActions(ctx context.Context, formID int, actionIDs []int) (Form, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `formID` | `int` | Sim | ID do formulário. |
| `actionIDs` | `[]int` | Sim | IDs das ações a remover do formulário. |

**Retorno:** `(Form, *Response, error)`. Form atualizado sem as ações removidas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do formulário. |
| `Name` | `string` | Nome interno do formulário. |
| `Alias` | `string` | Identificador único usado no embed e na URL. |
| `Description` | `string` | Resumo do objetivo de captura. |
| `FormType` | `string` | Tipo do formulário: "standalone" ou "campaign". |
| `IsPublished` | `bool` | Indica se o formulário aceita novos envios. |
| `InKioskMode` | `bool` | Quando true, desabilita cookies de rastreamento no envio (útil em totens/eventos). |
| `RenderStyle` | `bool` | Indica se o Mautic aplica CSS padrão ao renderizar o formulário. |
| `PostAction` | `string` | Ação após envio ("return", "redirect" ou "message"). |
| `PostActionProperty` | `string` | Mensagem exibida ou URL de redirecionamento após envio. |
| `Fields` | `ListMap[FormField]` | Mapa de campos configurados no formulário. |
| `Actions` | `ListMap[FormAction]` | Mapa de ações disparadas ao receber submissões. |
| `Category` | `*CategorySummary` | Categoria do formulário, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do formulário. |
| `DateModified` | `Timestamp` | Data da última edição do formulário. |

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
form, _, err := client.Forms.DeleteActions(ctx, 8, []int{101, 102})
if err != nil {
	return err
}
fmt.Println(form.ID)
```

### Forms.DeleteFields

Remove permanentemente os campos indicados de um formulário.

**Quando usar:** Simplifique um formulário retirando perguntas específicas sem afetar o restante.

**Rota da API:** `DELETE /api/forms/{formID}/fields/delete`

```go
func (s *FormsService) DeleteFields(ctx context.Context, formID int, fieldIDs []int) (Form, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `formID` | `int` | Sim | ID do formulário. |
| `fieldIDs` | `[]int` | Sim | IDs dos campos a remover do formulário. |

**Retorno:** `(Form, *Response, error)`. Form atualizado sem os campos removidos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do formulário. |
| `Name` | `string` | Nome interno do formulário. |
| `Alias` | `string` | Identificador único usado no embed e na URL. |
| `Description` | `string` | Resumo do objetivo de captura. |
| `FormType` | `string` | Tipo do formulário: "standalone" ou "campaign". |
| `IsPublished` | `bool` | Indica se o formulário aceita novos envios. |
| `InKioskMode` | `bool` | Quando true, desabilita cookies de rastreamento no envio (útil em totens/eventos). |
| `RenderStyle` | `bool` | Indica se o Mautic aplica CSS padrão ao renderizar o formulário. |
| `PostAction` | `string` | Ação após envio ("return", "redirect" ou "message"). |
| `PostActionProperty` | `string` | Mensagem exibida ou URL de redirecionamento após envio. |
| `Fields` | `ListMap[FormField]` | Mapa de campos configurados no formulário. |
| `Actions` | `ListMap[FormAction]` | Mapa de ações disparadas ao receber submissões. |
| `Category` | `*CategorySummary` | Categoria do formulário, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do formulário. |
| `DateModified` | `Timestamp` | Data da última edição do formulário. |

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
form, _, err := client.Forms.DeleteFields(ctx, 8, []int{201})
if err != nil {
	return err
}
fmt.Println(form.ID)
```

### Forms.Get

Consulta estrutura, campos, ações e modo quiosque de um formulário pelo ID.

**Quando usar:** Inspecione os aliases de campo antes de enviar submissões ou alterar o formulário.

**Rota da API:** `GET /api/forms/{id}`

```go
func (s *FormsService) Get(ctx context.Context, id int) (Form, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do formulário. |

**Retorno:** `(Form, *Response, error)`. Form encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do formulário. |
| `Name` | `string` | Nome interno do formulário. |
| `Alias` | `string` | Identificador único usado no embed e na URL. |
| `Description` | `string` | Resumo do objetivo de captura. |
| `FormType` | `string` | Tipo do formulário: "standalone" ou "campaign". |
| `IsPublished` | `bool` | Indica se o formulário aceita novos envios. |
| `InKioskMode` | `bool` | Quando true, desabilita cookies de rastreamento no envio (útil em totens/eventos). |
| `RenderStyle` | `bool` | Indica se o Mautic aplica CSS padrão ao renderizar o formulário. |
| `PostAction` | `string` | Ação após envio ("return", "redirect" ou "message"). |
| `PostActionProperty` | `string` | Mensagem exibida ou URL de redirecionamento após envio. |
| `Fields` | `ListMap[FormField]` | Mapa de campos configurados no formulário. |
| `Actions` | `ListMap[FormAction]` | Mapa de ações disparadas ao receber submissões. |
| `Category` | `*CategorySummary` | Categoria do formulário, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do formulário. |
| `DateModified` | `Timestamp` | Data da última edição do formulário. |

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
form, _, err := client.Forms.Get(ctx, 8)
if err != nil {
	return err
}
fmt.Println(form.Name, form.FormType)
```

### Forms.GetSubmission

Busca uma submissão específica de formulário com IP, data, contato e respostas preenchidas.

**Quando usar:** Consulte o detalhe de um envio individual registrado no Mautic.

**Rota da API:** `GET /api/forms/{formID}/submissions/{submissionID}`

```go
func (s *FormsService) GetSubmission(ctx context.Context, formID, submissionID int) (FormSubmission, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `formID` | `int` | Sim | ID do formulário. |
| `submissionID` | `int` | Sim | ID da submissão consultada. |

**Retorno:** `(FormSubmission, *Response, error)`. FormSubmission completa com mapa de resultados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da submissão. |
| `DateSubmitted` | `Timestamp` | Data e hora em que o envio foi gravado. |
| `Referer` | `string` | URL da página onde o formulário foi preenchido. |
| `Form` | `*FormSummary` | Resumo do formulário preenchido. |
| `Lead` | `*ContactSummary` | Resumo do contato que realizou o envio. |
| `IPAddress` | `*IPAddress` | Registro do endereço IP do remetente. |
| `Results` | `FormSubmissionResults` | Valores enviados indexados pelo alias de cada campo. |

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
sub, _, err := client.Forms.GetSubmission(ctx, 8, 501)
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.Referer)
```

### Forms.List

Lista uma página de formulários configurados no Mautic.

**Quando usar:** Pagine ou pesquise formulários por nome e alias.

**Rota da API:** `GET /api/forms`

```go
func (s *FormsService) List(ctx context.Context, opts ListOptions) (Page[Form], *Response, error)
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

**Retorno:** `(Page[Form], *Response, error)`. Page[Form] da consulta.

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
page, _, err := client.Forms.List(ctx, mautic.ListOptions{Search: "webinar", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Forms.ListSubmissions

Lista as submissões registradas para um formulário com paginação e filtro.

**Quando usar:** Exporte leads ou audite respostas enviadas em determinado formulário.

**Rota da API:** `GET /api/forms/{formID}/submissions`

```go
func (s *FormsService) ListSubmissions(ctx context.Context, formID int, opts ListOptions) (Page[FormSubmission], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `formID` | `int` | Sim | ID do formulário. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[FormSubmission], *Response, error)`. Page[FormSubmission] com total e submissões.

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
page, _, err := client.Forms.ListSubmissions(ctx, 8, mautic.ListOptions{Limit: 50})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Forms.ListSubmissionsByContact

Lista todas as submissões feitas por um contato específico em um formulário.

**Quando usar:** Verifique quantas vezes e com quais dados um lead preencheu o formulário.

**Rota da API:** `GET /api/forms/{formID}/submissions/contact/{contactID}`

```go
func (s *FormsService) ListSubmissionsByContact(ctx context.Context, formID, contactID int, opts ListOptions) (Page[FormSubmission], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `formID` | `int` | Sim | ID do formulário. |
| `contactID` | `int` | Sim | ID do contato. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[FormSubmission], *Response, error)`. Page[FormSubmission] do contato naquele formulário.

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
page, _, err := client.Forms.ListSubmissionsByContact(ctx, 8, 101, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Forms.Replace

Sobrescreve totalmente um formulário via PUT (zera campos omitidos e cria novo registro se o ID não existir).

**Quando usar:** Adote apenas em reescritas completas; prefira Forms.Update (PATCH) para ajustes pontuais.

**Rota da API:** `PUT /api/forms/{id}/edit`

```go
func (s *FormsService) Replace(ctx context.Context, id int, in FormInput) (Form, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do formulário. |
| `in.ID` | `*int` | Não | ID do formulário alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do formulário. |
| `in.Alias` | `*string` | Não | Alias único do formulário. |
| `in.Description` | `*string` | Não | Observação sobre a captura. |
| `in.FormType` | `*string` | Não | Define "standalone" ou "campaign". |
| `in.IsPublished` | `*bool` | Não | Libera ou pausa envios no formulário. |
| `in.InKioskMode` | `*bool` | Não | Ativa ou desativa modo quiosque sem cookies. |
| `in.RenderStyle` | `*bool` | Não | Controla renderização do estilo padrão. |
| `in.PostAction` | `*string` | Não | Define o comportamento pós-submissão. |
| `in.PostActionProperty` | `*string` | Não | Texto de agradecimento ou URL de destino pós-envio. |
| `in.Fields.ID` | `FlexInt` | Não | Identificador do campo no formulário. |
| `in.Fields.Label` | `string` | Não | Rótulo visível ao visitante. |
| `in.Fields.ShowLabel` | `*bool` | Não | Controla se o rótulo aparece acima do input. |
| `in.Fields.Alias` | `string` | Não | Chave única do campo na submissão. |
| `in.Fields.Type` | `string` | Não | Tipo do controle (text, email, select, checkboxgrp, button, etc.). |
| `in.Fields.DefaultValue` | `string` | Não | Valor inicial preenchido no campo. |
| `in.Fields.IsRequired` | `*bool` | Não | Torna o preenchimento obrigatório. |
| `in.Fields.ValidationMessage` | `string` | Não | Mensagem exibida quando a validação falha. |
| `in.Fields.HelpMessage` | `string` | Não | Texto de ajuda abaixo do campo. |
| `in.Fields.Order` | `FlexInt` | Não | Posição visual do campo no formulário. |
| `in.Fields.SaveResult` | `*bool` | Não | Define se o valor enviado é salvo na submissão. |
| `in.Fields.IsAutoFill` | `*bool` | Não | Preenche automaticamente com dados já conhecidos do contato. |
| `in.Fields.MappedObject` | `string` | Não | Entidade destino do mapeamento ("contact" ou "company"). |
| `in.Fields.MappedField` | `string` | Não | Alias do campo do contato ou empresa atualizado pelo envio. |
| `in.Fields.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de campo. |
| `in.Actions.ID` | `FlexInt` | Não | Identificador da ação no formulário. |
| `in.Actions.Name` | `string` | Não | Nome exibido da ação. |
| `in.Actions.Description` | `string` | Não | Notas sobre o que a ação faz. |
| `in.Actions.Type` | `string` | Não | Chave técnica da ação (ex.: "email.send.lead"). |
| `in.Actions.Order` | `FlexInt` | Não | Ordem de execução após o envio. |
| `in.Actions.Properties` | `json.RawMessage` | Não | Configuração JSON específica da ação. |
| `in.Category` | `*int` | Não | ID da categoria do formulário. |

**Retorno:** `(Form, *Response, error)`. Form gravado após PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do formulário. |
| `Name` | `string` | Nome interno do formulário. |
| `Alias` | `string` | Identificador único usado no embed e na URL. |
| `Description` | `string` | Resumo do objetivo de captura. |
| `FormType` | `string` | Tipo do formulário: "standalone" ou "campaign". |
| `IsPublished` | `bool` | Indica se o formulário aceita novos envios. |
| `InKioskMode` | `bool` | Quando true, desabilita cookies de rastreamento no envio (útil em totens/eventos). |
| `RenderStyle` | `bool` | Indica se o Mautic aplica CSS padrão ao renderizar o formulário. |
| `PostAction` | `string` | Ação após envio ("return", "redirect" ou "message"). |
| `PostActionProperty` | `string` | Mensagem exibida ou URL de redirecionamento após envio. |
| `Fields` | `ListMap[FormField]` | Mapa de campos configurados no formulário. |
| `Actions` | `ListMap[FormAction]` | Mapa de ações disparadas ao receber submissões. |
| `Category` | `*CategorySummary` | Categoria do formulário, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do formulário. |
| `DateModified` | `Timestamp` | Data da última edição do formulário. |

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
n := "Cadastro Completo"
form, _, err := client.Forms.Replace(ctx, 8, mautic.FormInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(form.Name)
```

### Forms.Update

Atualiza parcialmente nome, comportamento pós-envio ou publicação de um formulário via PATCH.

**Quando usar:** Modifique configurações do formulário sem apagar seus campos existentes.

**Rota da API:** `PATCH /api/forms/{id}/edit`

```go
func (s *FormsService) Update(ctx context.Context, id int, in FormInput) (Form, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do formulário. |
| `in.ID` | `*int` | Não | ID do formulário alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do formulário. |
| `in.Alias` | `*string` | Não | Alias único do formulário. |
| `in.Description` | `*string` | Não | Observação sobre a captura. |
| `in.FormType` | `*string` | Não | Define "standalone" ou "campaign". |
| `in.IsPublished` | `*bool` | Não | Libera ou pausa envios no formulário. |
| `in.InKioskMode` | `*bool` | Não | Ativa ou desativa modo quiosque sem cookies. |
| `in.RenderStyle` | `*bool` | Não | Controla renderização do estilo padrão. |
| `in.PostAction` | `*string` | Não | Define o comportamento pós-submissão. |
| `in.PostActionProperty` | `*string` | Não | Texto de agradecimento ou URL de destino pós-envio. |
| `in.Fields.ID` | `FlexInt` | Não | Identificador do campo no formulário. |
| `in.Fields.Label` | `string` | Não | Rótulo visível ao visitante. |
| `in.Fields.ShowLabel` | `*bool` | Não | Controla se o rótulo aparece acima do input. |
| `in.Fields.Alias` | `string` | Não | Chave única do campo na submissão. |
| `in.Fields.Type` | `string` | Não | Tipo do controle (text, email, select, checkboxgrp, button, etc.). |
| `in.Fields.DefaultValue` | `string` | Não | Valor inicial preenchido no campo. |
| `in.Fields.IsRequired` | `*bool` | Não | Torna o preenchimento obrigatório. |
| `in.Fields.ValidationMessage` | `string` | Não | Mensagem exibida quando a validação falha. |
| `in.Fields.HelpMessage` | `string` | Não | Texto de ajuda abaixo do campo. |
| `in.Fields.Order` | `FlexInt` | Não | Posição visual do campo no formulário. |
| `in.Fields.SaveResult` | `*bool` | Não | Define se o valor enviado é salvo na submissão. |
| `in.Fields.IsAutoFill` | `*bool` | Não | Preenche automaticamente com dados já conhecidos do contato. |
| `in.Fields.MappedObject` | `string` | Não | Entidade destino do mapeamento ("contact" ou "company"). |
| `in.Fields.MappedField` | `string` | Não | Alias do campo do contato ou empresa atualizado pelo envio. |
| `in.Fields.Properties` | `json.RawMessage` | Não | Opções JSON específicas do tipo de campo. |
| `in.Actions.ID` | `FlexInt` | Não | Identificador da ação no formulário. |
| `in.Actions.Name` | `string` | Não | Nome exibido da ação. |
| `in.Actions.Description` | `string` | Não | Notas sobre o que a ação faz. |
| `in.Actions.Type` | `string` | Não | Chave técnica da ação (ex.: "email.send.lead"). |
| `in.Actions.Order` | `FlexInt` | Não | Ordem de execução após o envio. |
| `in.Actions.Properties` | `json.RawMessage` | Não | Configuração JSON específica da ação. |
| `in.Category` | `*int` | Não | ID da categoria do formulário. |

**Retorno:** `(Form, *Response, error)`. Form atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do formulário. |
| `Name` | `string` | Nome interno do formulário. |
| `Alias` | `string` | Identificador único usado no embed e na URL. |
| `Description` | `string` | Resumo do objetivo de captura. |
| `FormType` | `string` | Tipo do formulário: "standalone" ou "campaign". |
| `IsPublished` | `bool` | Indica se o formulário aceita novos envios. |
| `InKioskMode` | `bool` | Quando true, desabilita cookies de rastreamento no envio (útil em totens/eventos). |
| `RenderStyle` | `bool` | Indica se o Mautic aplica CSS padrão ao renderizar o formulário. |
| `PostAction` | `string` | Ação após envio ("return", "redirect" ou "message"). |
| `PostActionProperty` | `string` | Mensagem exibida ou URL de redirecionamento após envio. |
| `Fields` | `ListMap[FormField]` | Mapa de campos configurados no formulário. |
| `Actions` | `ListMap[FormAction]` | Mapa de ações disparadas ao receber submissões. |
| `Category` | `*CategorySummary` | Categoria do formulário, se houver. |
| `DateAdded` | `Timestamp` | Data de criação do formulário. |
| `DateModified` | `Timestamp` | Data da última edição do formulário. |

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
msg := "Obrigado pela inscrição!"
form, _, err := client.Forms.Update(ctx, 8, mautic.FormInput{PostActionProperty: &msg})
if err != nil {
	return err
}
fmt.Println(form.ID)
```

