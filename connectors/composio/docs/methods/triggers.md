# Triggers (Composio SDK para Go)

Descoberta de tipos de gatilho (triggers) e gestão das instâncias ativas que disparam eventos para o seu sistema.

### Triggers.AllActive

Percorre automaticamente todas as páginas de instâncias de gatilho ativas no projeto.

**Quando usar:** Use para sincronizar ou auditar todos os gatilhos ativos sem controlar cursor.

**Rota da API:** Iterador local que chama Triggers.ListActive página a página até o fim.

```go
func (s *TriggersService) AllActive(ctx context.Context, opts *ActiveTriggerListOptions) iter.Seq2[TriggerInstance, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.UserIDs` | `[]string` | Não | Lista de identificadores de usuários finais. |
| `opts.ConnectedAccountIDs` | `[]string` | Não | Lista de identificadores de contas conectadas. |
| `opts.AuthConfigIDs` | `[]string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.TriggerIDs` | `[]string` | Não | Lista de identificadores de instâncias de gatilho. |
| `opts.TriggerNames` | `[]string` | Não | Lista de slugs de tipos de gatilho para filtrar. |
| `opts.ConnectedAccountIDsAlt` | `[]string` | Não | Lista alternativa de identificadores de contas conectadas para compatibilidade. |
| `opts.AuthConfigIDsAlt` | `[]string` | Não | Propriedade auth config i ds alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.TriggerIDsAlt` | `[]string` | Não | Propriedade trigger i ds alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.ShowDisabled` | `*bool` | Não | Quando true, inclui itens desabilitados nos resultados. |
| `opts.TriggerNamesAlt` | `[]string` | Não | Propriedade trigger names alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.ShowDisabledAlt` | `*bool` | Não | Propriedade show disabled alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.DeprecatedConnectedAccountUUIDs` | `[]string` | Não | Identificação de deprecated connected account uui ds vinculada a ActiveTriggerListOptions. |
| `opts.DeprecatedAuthConfigUUIDs` | `[]string` | Não | Identificação de deprecated auth config uui ds vinculada a ActiveTriggerListOptions. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `iter.Seq2[TriggerInstance, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma instância de gatilho ativa por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
for inst, err := range client.Triggers.AllActive(ctx, nil) {
	if err != nil {
		return err
	}
	fmt.Println(inst.ID)
}
```

### Triggers.AllTypes

Percorre automaticamente todas as páginas de tipos de gatilho disponíveis.

**Quando usar:** Use para carregar todo o catálogo de gatilhos sem controlar cursor.

**Rota da API:** Iterador local que chama Triggers.ListTypes página a página até o fim.

```go
func (s *TriggersService) AllTypes(ctx context.Context, opts *TriggerTypeListOptions) iter.Seq2[TriggerTypeSummary, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlugs` | `[]string` | Não | Lista de slugs de toolkits para filtrar. |
| `opts.ToolkitVersions` | `string` | Não | Mapa ou texto com versões específicas fixadas por toolkit. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `iter.Seq2[TriggerTypeSummary, error]`. Devolve um iterador Go (iter.Seq2) que entrega um tipo de gatilho por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
for tt, err := range client.Triggers.AllTypes(ctx, &composio.TriggerTypeListOptions{ToolkitSlugs: []string{"gmail"}}) {
	if err != nil {
		return err
	}
	fmt.Println(tt.Slug)
}
```

### Triggers.DeleteInstance

Remove permanentemente uma instância de gatilho. Atenção: não pode ser desfeita e interrompe o recebimento desses eventos. Nunca repete automaticamente.

**Quando usar:** Use para excluir definitivamente um gatilho que não será mais monitorado.

**Rota da API:** `DELETE /api/v3.1/trigger_instances/manage/{triggerId}`

```go
func (s *TriggersService) DeleteInstance(ctx context.Context, triggerID string) (TriggerDeleteResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `triggerID` | `string` | Sim | Identificador da instância de gatilho. |

**Retorno:** `(TriggerDeleteResponse, *Response, error)`. Devolve a confirmação da remoção (TriggerDeleteResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `TriggerID` | `string` | Identificador da instância de gatilho. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.Triggers.DeleteInstance(ctx, "trg_ficticio123")
if err != nil {
	return err
}
fmt.Println(res.TriggerID)
```

### Triggers.EnumTypes

Retorna a lista simples com os slugs de todos os tipos de gatilho suportados.

**Quando usar:** Use para validar nomes de gatilho sem baixar schemas completos.

**Rota da API:** `GET /api/v3.1/triggers_types/list/enum`

```go
func (s *TriggersService) EnumTypes(ctx context.Context) ([]string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |

**Retorno:** `([]string, *Response, error)`. Devolve a lista de slugs de gatilhos (slice de string) e os metadados HTTP.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
slugs, _, err := client.Triggers.EnumTypes(ctx)
if err != nil {
	return err
}
fmt.Println(len(slugs))
```

### Triggers.GetType

Consulta a definição e o schema de configuração de um tipo de gatilho pelo slug.

**Quando usar:** Use para conhecer os campos aceitos em TriggerConfig antes de ativar uma instância.

**Rota da API:** `GET /api/v3.1/triggers_types/{slug}`

```go
func (s *TriggersService) GetType(ctx context.Context, slug string, opts *TriggerTypeOptions) (TriggerTypeSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `slug` | `string` | Sim | Slug identificador do recurso na rota da API. |
| `opts.ToolkitVersions` | `string` | Não | Mapa ou texto com versões específicas fixadas por toolkit. |

**Retorno:** `(TriggerTypeSummary, *Response, error)`. Devolve o resumo detalhado do tipo de gatilho (TriggerTypeSummary) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Config` | `json.RawMessage` | Objeto de configuração detalhada do recurso. |
| `Description` | `string` | Texto explicativo sobre a finalidade do recurso. |
| `Instructions` | `string` | Propriedade instructions usada no objeto TriggerTypeSummary da API Composio. |
| `Name` | `string` | Nome de exibição do recurso. |
| `Payload` | `json.RawMessage` | Propriedade payload usada no objeto TriggerTypeSummary da API Composio. |
| `RequiresWebhookEndpointSetup` | `bool` | Propriedade requires webhook endpoint setup usada no objeto TriggerTypeSummary da API Composio. |
| `Slug` | `string` | Identificador curto em formato slug usado nas rotas e referências. |
| `Toolkit` | `*RouterToolToolkit` | Aplicativo externo integrado associado à operação. |
| `Type` | `string` | Categoria ou classificação do item. |
| `Types` | `[]string` | Propriedade types usada no objeto TriggerTypeSummary da API Composio. |
| `Version` | `string` | Versão do esquema, toolkit ou configuração. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
tt, _, err := client.Triggers.GetType(ctx, "GMAIL_NEW_GMAIL_MESSAGE", nil)
if err != nil {
	return err
}
fmt.Println(tt.Slug, tt.Name)
```

### Triggers.ListActive

Lista uma página de instâncias de gatilho ativas no projeto com filtros por usuário, conta ou gatilho.

**Quando usar:** Use para auditar gatilhos ligados e obter o triggerID antes de pausar ou remover.

**Rota da API:** `GET /api/v3.1/trigger_instances/active`

```go
func (s *TriggersService) ListActive(ctx context.Context, opts *ActiveTriggerListOptions) (Page[TriggerInstance], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.UserIDs` | `[]string` | Não | Lista de identificadores de usuários finais. |
| `opts.ConnectedAccountIDs` | `[]string` | Não | Lista de identificadores de contas conectadas. |
| `opts.AuthConfigIDs` | `[]string` | Não | Lista de identificadores de configurações de autenticação. |
| `opts.TriggerIDs` | `[]string` | Não | Lista de identificadores de instâncias de gatilho. |
| `opts.TriggerNames` | `[]string` | Não | Lista de slugs de tipos de gatilho para filtrar. |
| `opts.ConnectedAccountIDsAlt` | `[]string` | Não | Lista alternativa de identificadores de contas conectadas para compatibilidade. |
| `opts.AuthConfigIDsAlt` | `[]string` | Não | Propriedade auth config i ds alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.TriggerIDsAlt` | `[]string` | Não | Propriedade trigger i ds alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.ShowDisabled` | `*bool` | Não | Quando true, inclui itens desabilitados nos resultados. |
| `opts.TriggerNamesAlt` | `[]string` | Não | Propriedade trigger names alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.ShowDisabledAlt` | `*bool` | Não | Propriedade show disabled alt usada no objeto ActiveTriggerListOptions da API Composio. |
| `opts.DeprecatedConnectedAccountUUIDs` | `[]string` | Não | Identificação de deprecated connected account uui ds vinculada a ActiveTriggerListOptions. |
| `opts.DeprecatedAuthConfigUUIDs` | `[]string` | Não | Identificação de deprecated auth config uui ds vinculada a ActiveTriggerListOptions. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[TriggerInstance], *Response, error)`. Devolve uma página de instâncias ativas (Page[TriggerInstance]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página ou lista. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `CurrentPage` | `int` | Número da página atual retornada. |
| `TotalItems` | `int` | Total geral de itens encontrados. |
| `TotalPages` | `int` | Total de páginas disponíveis na consulta. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
page, _, err := client.Triggers.ListActive(ctx, &composio.ActiveTriggerListOptions{UserIDs: []string{"user-001"}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Triggers.ListTypes

Lista uma página de tipos de gatilho (triggers) disponíveis na Composio.

**Quando usar:** Use para descobrir quais eventos de aplicativos externos podem disparar notificações automáticas.

**Rota da API:** `GET /api/v3.1/triggers_types`

```go
func (s *TriggersService) ListTypes(ctx context.Context, opts *TriggerTypeListOptions) (Page[TriggerTypeSummary], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlugs` | `[]string` | Não | Lista de slugs de toolkits para filtrar. |
| `opts.ToolkitVersions` | `string` | Não | Mapa ou texto com versões específicas fixadas por toolkit. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[TriggerTypeSummary], *Response, error)`. Devolve uma página de tipos de gatilho (Page[TriggerTypeSummary]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página ou lista. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `CurrentPage` | `int` | Número da página atual retornada. |
| `TotalItems` | `int` | Total geral de itens encontrados. |
| `TotalPages` | `int` | Total de páginas disponíveis na consulta. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
page, _, err := client.Triggers.ListTypes(ctx, &composio.TriggerTypeListOptions{ToolkitSlugs: []string{"gmail"}})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Triggers.UpdateInstance

Habilita, desabilita ou altera a URL de saída de uma instância de gatilho existente. Não repete automaticamente.

**Quando usar:** Use para pausar temporariamente um gatilho ou trocar o endereço de entrega.

**Rota da API:** `PATCH /api/v3.1/trigger_instances/manage/{triggerId}`

```go
func (s *TriggersService) UpdateInstance(ctx context.Context, triggerID string, in TriggerUpdateRequest) (TriggerUpdateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `triggerID` | `string` | Sim | Identificador da instância de gatilho. |
| `in.EgressURL` | `string` | Não | URL HTTPS de destino para entrega dos eventos do gatilho. |
| `in.Status` | `string` | Não | Situação operacional atual do recurso. |
| `in.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |

**Retorno:** `(TriggerUpdateResponse, *Response, error)`. Devolve a confirmação da atualização (TriggerUpdateResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Situação operacional atual do recurso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.Triggers.UpdateInstance(ctx, "trg_ficticio123", composio.TriggerUpdateRequest{
	Status: "disable",
})
if err != nil {
	return err
}
fmt.Println(res.Status)
```

### Triggers.UpsertInstance

Cria ou atualiza uma instância de gatilho para uma conta conectada. Não repete automaticamente em falha.

**Quando usar:** Use para ativar o monitoramento de um evento externo (como novo e-mail recebido) para um usuário.

**Rota da API:** `POST /api/v3.1/trigger_instances/{slug}/upsert`

```go
func (s *TriggersService) UpsertInstance(ctx context.Context, slug string, in TriggerUpsertRequest) (TriggerUpsertResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `slug` | `string` | Sim | Slug identificador do recurso na rota da API. |
| `in.ConnectedAuthID` | `string` | Não | Identificador alternativo da autenticação conectada. |
| `in.ConnectedAccountID` | `string` | Não | Identificador da conta conectada que fornecerá credenciais. |
| `in.EgressURL` | `string` | Não | URL HTTPS de destino para entrega dos eventos do gatilho. |
| `in.PollingInterval` | `*int64` | Não | Intervalo em segundos entre verificações periódicas de um gatilho por polling. |
| `in.ToolkitVersions` | `json.RawMessage` | Não | Mapa ou texto com versões específicas fixadas por toolkit. |
| `in.TriggerConfig` | `json.RawMessage` | Não | Configuração específica do gatilho em JSON bruto. |
| `in.TriggerConfigAlt` | `json.RawMessage` | Não | Propriedade trigger config alt usada no objeto TriggerUpsertRequest da API Composio. |
| `in.Type` | `string` | Não | Categoria ou classificação do item. |
| `in.UserID` | `string` | Não | Identificador do usuário final na sua aplicação. |
| `in.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |

**Retorno:** `(TriggerUpsertResponse, *Response, error)`. Devolve o identificador da instância criada ou atualizada (TriggerUpsertResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FallbackReason` | `string` | Propriedade fallback reason usada no objeto TriggerUpsertResponse da API Composio. |
| `PollingInterval` | `int64` | Intervalo em segundos entre verificações periódicas de um gatilho por polling. |
| `TriggerID` | `string` | Identificador da instância de gatilho. |
| `Type` | `string` | Categoria ou classificação do item. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.Triggers.UpsertInstance(ctx, "GMAIL_NEW_GMAIL_MESSAGE", composio.TriggerUpsertRequest{
	ConnectedAccountID: "ca_ficticio123",
	TriggerConfig:      json.RawMessage("{}"),
})
if err != nil {
	return err
}
fmt.Println(res.TriggerID)
```

