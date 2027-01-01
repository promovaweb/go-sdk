# WebhookEndpoints (Composio SDK para Go)

Gestão dos endpoints de webhook vinculados a toolkits, incluindo rotação de segredo.

### WebhookEndpoints.Create

Cria um novo endpoint de webhook vinculado a um toolkit. Não repete automaticamente em falha.

**Quando usar:** Use ao registrar um novo receptor de webhooks de provedor na Composio.

**Rota da API:** `POST /api/v3.1/webhook_endpoints`

```go
func (s *WebhookEndpointsService) Create(ctx context.Context, in WebhookEndpointCreateRequest) (WebhookEndpoint, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.ClientID` | `string` | Sim | Identificador de cliente OAuth ou de integração. |
| `in.ToolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |

**Retorno:** `(WebhookEndpoint, *Response, error)`. Devolve o endpoint criado (WebhookEndpoint) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ClientID` | `string` | Identificador de cliente OAuth ou de integração. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `ToolkitSlug` | `string` | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |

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
ep, _, err := client.WebhookEndpoints.Create(ctx, composio.WebhookEndpointCreateRequest{
	ToolkitSlug: "github",
	ClientID:    "client-ficticio",
})
if err != nil {
	return err
}
fmt.Println(ep.ID)
```

### WebhookEndpoints.Get

Consulta os detalhes de um endpoint de webhook específico pelo nanoID.

**Quando usar:** Use para inspecionar configuração e URL de um endpoint de webhook já criado.

**Rota da API:** `GET /api/v3.1/webhook_endpoints/{nano_id}`

```go
func (s *WebhookEndpointsService) Get(ctx context.Context, nanoID string) (WebhookEndpoint, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |

**Retorno:** `(WebhookEndpoint, *Response, error)`. Devolve os dados completos do endpoint (WebhookEndpoint) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ClientID` | `string` | Identificador de cliente OAuth ou de integração. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `ToolkitSlug` | `string` | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |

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
ep, _, err := client.WebhookEndpoints.Get(ctx, "we_ficticio123")
if err != nil {
	return err
}
fmt.Println(ep.ID)
```

### WebhookEndpoints.List

Lista os endpoints de webhook de entrada configurados por toolkit no projeto.

**Quando usar:** Use para consultar endpoints já provisionados para receber eventos de provedores externos.

**Rota da API:** `GET /api/v3.1/webhook_endpoints`

```go
func (s *WebhookEndpointsService) List(ctx context.Context, opts *WebhookEndpointListOptions) (WebhookEndpointListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlug` | `string` | Não | Slug identificador do toolkit (por exemplo, gmail ou slack). |

**Retorno:** `(WebhookEndpointListResponse, *Response, error)`. Devolve a lista de endpoints de webhook (WebhookEndpointListResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]WebhookEndpointListResponseItemsItem` | Registros retornados nesta página ou lista. |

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
res, _, err := client.WebhookEndpoints.List(ctx, &composio.WebhookEndpointListOptions{ToolkitSlug: "github"})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### WebhookEndpoints.Rotate

Rotaciona o segredo de um endpoint de webhook. Atenção: altera o segredo de verificação e exige atualização no servidor receptor. Nunca repete automaticamente.

**Quando usar:** Use em rotinas periódicas de segurança ou após suspeita de exposição do segredo.

**Rota da API:** `POST /api/v3.1/webhook_endpoints/{nano_id}`

```go
func (s *WebhookEndpointsService) Rotate(ctx context.Context, nanoID string, in WebhookEndpointRotateRequest) (WebhookEndpoint, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `in.Data` | `json.RawMessage` | Sim | Carga útil de dados retornada pela API ou pela ferramenta. |

**Retorno:** `(WebhookEndpoint, *Response, error)`. Devolve o endpoint com o segredo rotacionado (WebhookEndpoint) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ClientID` | `string` | Identificador de cliente OAuth ou de integração. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `ToolkitSlug` | `string` | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |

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
ep, _, err := client.WebhookEndpoints.Rotate(ctx, "we_ficticio123", composio.WebhookEndpointRotateRequest{
	Data: json.RawMessage("{}"),
})
if err != nil {
	return err
}
fmt.Println(ep.ID)
```

### WebhookEndpoints.Update

Atualiza os dados de configuração de um endpoint de webhook existente. Não repete automaticamente.

**Quando usar:** Use para ajustar parâmetros de um endpoint de webhook já criado.

**Rota da API:** `PATCH /api/v3.1/webhook_endpoints/{nano_id}`

```go
func (s *WebhookEndpointsService) Update(ctx context.Context, nanoID string, in WebhookEndpointUpdateRequest) (WebhookEndpoint, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `nanoID` | `string` | Sim | Identificador curto nanoID do recurso na rota da API. |
| `in.Data` | `json.RawMessage` | Sim | Carga útil de dados retornada pela API ou pela ferramenta. |

**Retorno:** `(WebhookEndpoint, *Response, error)`. Devolve o endpoint atualizado (WebhookEndpoint) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ClientID` | `string` | Identificador de cliente OAuth ou de integração. |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `Data` | `json.RawMessage` | Carga útil de dados retornada pela API ou pela ferramenta. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `ToolkitSlug` | `string` | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |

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
ep, _, err := client.WebhookEndpoints.Update(ctx, "we_ficticio123", composio.WebhookEndpointUpdateRequest{
	Data: json.RawMessage("{}"),
})
if err != nil {
	return err
}
fmt.Println(ep.ID)
```

