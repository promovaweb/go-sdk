# Proxy (Orkesio SDK para Go)

Consulta e configuração do proxy residencial ou personalizado da caixa de entrada, além da listagem pública de países e cidades disponíveis.

### Proxy.Get

Consulta a configuração atual de proxy da caixa de entrada e o resultado do último teste de conectividade.

**Quando usar:** Use para conferir o modo de proxy ativo, a região selecionada e se o último teste de conexão funcionou.

**Rota da API:** `GET /inbox/proxy` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ProxyService) Get(ctx context.Context) (ProxyConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(ProxyConfig, *Response, error)`. Devolve ProxyConfig com modo ativo, região residencial, fallback e eventuais erros de teste.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Mode` | `string` | Modo de proxy configurado. |
| `EffectiveMode` | `string` | Modo de proxy efetivamente ativo no momento. |
| `EffectiveDetail` | `string` | Rota ativa do proxy ("managed_pool", "internal_route" ou "relay"). |
| `URL` | `Secret` | URL do proxy personalizado (pode conter credenciais), protegida em Secret. |
| `Fallback` | `Secret` | Política aplicada em falha do proxy ("internal", "never" ou URL de reserva). |
| `LastTestAt` | `string` | Data e hora em UTC do último teste de conectividade. |
| `LastTestError` | `string` | Erro retornado no último teste de proxy, quando houver. |
| `Country` | `string` | Código ISO do país residencial configurado. |
| `State` | `string` | Código do estado residencial configurado. |
| `City` | `string` | Cidade residencial configurada. |
| `Reconnecting` | `bool` | Indica se a caixa está reconectando após alterar o proxy. |
| `FallbackState` | `*ProxyFallbackState` | Estado atual do modo de contingência (fallback). |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
cfg, _, err := client.Proxy.Get(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.EffectiveMode, cfg.Country)
```

### Proxy.ListCities

Lista as cidades disponíveis para proxy residencial. Rota pública sem autenticação, com limite de 120 requisições por minuto por IP.

**Quando usar:** Use antes de configurar proxy residencial para obter os códigos oficiais de cidade aceitos pela API.

**Rota da API:** `GET /proxy-regions/cities` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ProxyService) ListCities(ctx context.Context, params ProxyRegionCitiesParams) (ProxyRegionCities, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Country` | `string` | Não | Código ISO do país para filtrar cidades. |
| `params.State` | `string` | Não | Código do estado para filtrar cidades. |
| `params.Search` | `string` | Não | Termo de busca pelo nome da cidade. |

**Retorno:** `(ProxyRegionCities, *Response, error)`. Devolve ProxyRegionCities com as cidades disponíveis para o país e estado consultados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Country` | `string` | Código do país consultado. |
| `State` | `string` | Código do estado consultado. |
| `Cities` | `[]ProxyRegionCity` | Lista de cidades disponíveis na região. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
cities, _, err := client.Proxy.ListCities(ctx, orkesio.ProxyRegionCitiesParams{Country: "br"})
if err != nil {
	return err
}
fmt.Println(len(cities.Cities))
```

### Proxy.ListCountries

Lista os países disponíveis para proxy residencial. Rota pública sem autenticação, com limite de 120 requisições por minuto por IP.

**Quando usar:** Use antes de configurar proxy residencial para listar os países disponíveis.

**Rota da API:** `GET /proxy-regions/countries` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ProxyService) ListCountries(ctx context.Context) ([]ProxyRegionCountry, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]ProxyRegionCountry, *Response, error)`. Devolve a lista de ProxyRegionCountry com código ISO e nome de exibição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `string` | Código ISO alpha-2 em minúsculas para enviar em proxy.country. |
| `Label` | `string` | Nome legível do país. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
countries, _, err := client.Proxy.ListCountries(ctx)
if err != nil {
	return err
}
fmt.Println(len(countries))
```

### Proxy.Update

Altera a configuração de proxy da caixa de entrada ou força a troca de IP. Pode causar breve reconexão da sessão WhatsApp. Nunca é repetida automaticamente.

**Quando usar:** Use para trocar a região do proxy residencial, informar um proxy próprio ou rotacionar o IP da caixa.

**Rota da API:** `PATCH /inbox/proxy` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *ProxyService) Update(ctx context.Context, params ProxyUpdateParams) (ProxyConfig, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Mode` | `*string` | Não | Novo modo de proxy desejado. |
| `params.URL` | `*Secret` | Não | Endereço do proxy personalizado encapsulado em Secret. |
| `params.Fallback` | `*bool` | Não | Ativa (true) ou desativa (false) a contingência em caso de falha. |
| `params.ConfirmNoProxy` | `*bool` | Não | Confirmação explícita para desligar a proteção de proxy. |
| `params.RotateNow` | `*bool` | Não | Quando ligado, solicita troca imediata de IP residencial. |
| `params.Country` | `*string` | Não | Novo código ISO do país residencial. |
| `params.State` | `*string` | Não | Novo código do estado residencial. |
| `params.City` | `*string` | Não | Novo código da cidade residencial. |

**Retorno:** `(ProxyConfig, *Response, error)`. Devolve o ProxyConfig atualizado e indica se a caixa está reconectando.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Mode` | `string` | Modo de proxy configurado. |
| `EffectiveMode` | `string` | Modo de proxy efetivamente ativo no momento. |
| `EffectiveDetail` | `string` | Rota ativa do proxy ("managed_pool", "internal_route" ou "relay"). |
| `URL` | `Secret` | URL do proxy personalizado (pode conter credenciais), protegida em Secret. |
| `Fallback` | `Secret` | Política aplicada em falha do proxy ("internal", "never" ou URL de reserva). |
| `LastTestAt` | `string` | Data e hora em UTC do último teste de conectividade. |
| `LastTestError` | `string` | Erro retornado no último teste de proxy, quando houver. |
| `Country` | `string` | Código ISO do país residencial configurado. |
| `State` | `string` | Código do estado residencial configurado. |
| `City` | `string` | Cidade residencial configurada. |
| `Reconnecting` | `bool` | Indica se a caixa está reconectando após alterar o proxy. |
| `FallbackState` | `*ProxyFallbackState` | Estado atual do modo de contingência (fallback). |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
rotate := true
cfg, _, err := client.Proxy.Update(ctx, orkesio.ProxyUpdateParams{RotateNow: &rotate})
if err != nil {
	return err
}
fmt.Println(cfg.Reconnecting)
```

