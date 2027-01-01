# Settings (n8n SDK para Go)

Configuração de limites de taxa da API, política de segurança, LDAP, OpenTelemetry, OIDC, SAML 2.0 e destinos de log streaming.

### Settings.CreateLogStreamingDestination

Cria um novo destino de envio de logs de auditoria e eventos (webhook, syslog ou Sentry) (Enterprise).

**Quando usar:** Use para enviar eventos operacionais do n8n ao seu SIEM ou sistema de observabilidade.

**Rota da API:** `POST /settings/log-streaming/destinations` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) CreateLogStreamingDestination(ctx context.Context, in LogStreamingDestination, opts ...CallOption) (*LogStreamingDestination, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ID` | `string` | Não | Identificador único do destino. |
| `in.Type` | `string` | Sim | Tipo do destino ("webhook", "syslog" ou "sentry"). |
| `in.Label` | `string` | Sim | Rótulo legível do destino. |
| `in.Enabled` | `bool` | Sim | Ativa ou pausa o envio de eventos para este destino. |
| `in.AnonymizeAuditMessages` | `bool` | Não | Quando ligado, oculta dados sensíveis nas mensagens de auditoria. |
| `in.SubscribedEvents` | `[]string` | Não | Padrões de tipos de evento assinados. |
| `in.CircuitBreaker.MaxFailures` | `int` | Não | Número máximo de falhas antes de abrir o circuito. |
| `in.CircuitBreaker.FailureWindow` | `int` | Não | Janela de contagem de falhas em milissegundos. |
| `in.URL` | `string` | Não | URL de destino quando Type é "webhook". |
| `in.Method` | `string` | Não | Verbo HTTP usado na entrega webhook. |
| `in.SendHeaders` | `bool` | Não | Habilita o envio de cabeçalhos personalizados. |
| `in.SpecifyHeaders` | `string` | Não | Modo de definição dos cabeçalhos personalizados. |
| `in.HeaderParameters.Parameters.Name` | `string` | Sim | Nome do cabeçalho ou parâmetro. |
| `in.HeaderParameters.Parameters.Value` | `any` | Sim | Valor enviado (string, número, booleano ou null). |
| `in.JSONHeaders` | `Secret` | Não | Cabeçalhos em JSON bruto protegidos em Secret. |
| `in.SendQuery` | `bool` | Não | Habilita envio de parâmetros de query. |
| `in.SpecifyQuery` | `string` | Não | Modo de definição dos parâmetros de query. |
| `in.QueryParameters.Parameters.Name` | `string` | Sim | Nome do cabeçalho ou parâmetro. |
| `in.QueryParameters.Parameters.Value` | `any` | Sim | Valor enviado (string, número, booleano ou null). |
| `in.JSONQuery` | `string` | Não | Parâmetros de query em JSON bruto. |
| `in.Options.AllowUnauthorizedCerts` | `bool` | Não | Aceita certificados TLS autoassinados quando ligado. |
| `in.Options.Timeout` | `int` | Não | Tempo limite da requisição em milissegundos. |
| `in.Options.QueryParameterArrays` | `string` | Não | Formato de arrays na query ("indices", "brackets" ou "repeat"). |
| `in.Options.Proxy.Proxy.Protocol` | `string` | Não | Protocolo do proxy ("http" ou "https"). |
| `in.Options.Proxy.Proxy.Host` | `string` | Não | Host do servidor proxy. |
| `in.Options.Proxy.Proxy.Port` | `int` | Não | Porta do servidor proxy. |
| `in.Options.Redirect.Redirect.FollowRedirects` | `bool` | Não | Permite seguir redirecionamentos HTTP quando ligado. |
| `in.Options.Redirect.Redirect.MaxRedirects` | `int` | Não | Quantidade máxima de saltos de redirecionamento. |
| `in.Options.Socket.KeepAlive` | `bool` | Não | Mantém conexões HTTP persistentes quando ligado. |
| `in.Options.Socket.MaxSockets` | `int` | Não | Limite máximo de sockets simultâneos. |
| `in.Options.Socket.MaxFreeSockets` | `int` | Não | Limite de sockets ociosos mantidos abertos. |
| `in.Host` | `string` | Não | Endereço do servidor syslog quando Type é "syslog". |
| `in.Port` | `int` | Não | Porta do servidor syslog. |
| `in.Protocol` | `string` | Não | Protocolo syslog ("udp", "tcp" ou "tls"). |
| `in.Facility` | `int` | Não | Código numérico facility do syslog. |
| `in.AppName` | `string` | Não | Nome da aplicação enviado no syslog. |
| `in.TLSCA` | `string` | Não | Certificado CA em PEM para syslog TLS. |
| `in.DSN` | `Secret` | Não | URI DSN do Sentry protegida em Secret quando Type é "sentry". |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*LogStreamingDestination, *Response, error)`. Devolve o LogStreamingDestination criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do destino. |
| `Type` | `string` | Tipo do destino ("webhook", "syslog" ou "sentry"). |
| `Label` | `string` | Rótulo legível do destino. |
| `Enabled` | `bool` | Ativa ou pausa o envio de eventos para este destino. |
| `AnonymizeAuditMessages` | `bool` | Quando ligado, oculta dados sensíveis nas mensagens de auditoria. |
| `SubscribedEvents` | `[]string` | Padrões de tipos de evento assinados. |
| `CircuitBreaker` | `*LogStreamingCircuitBreaker` | Limites de falha para pausar entregas instáveis. |
| `URL` | `string` | URL de destino quando Type é "webhook". |
| `Method` | `string` | Verbo HTTP usado na entrega webhook. |
| `SendHeaders` | `bool` | Habilita o envio de cabeçalhos personalizados. |
| `SpecifyHeaders` | `string` | Modo de definição dos cabeçalhos personalizados. |
| `HeaderParameters` | `*LogStreamingParameterList` | Lista estruturada de cabeçalhos personalizados. |
| `JSONHeaders` | `Secret` | Cabeçalhos em JSON bruto protegidos em Secret. |
| `SendQuery` | `bool` | Habilita envio de parâmetros de query. |
| `SpecifyQuery` | `string` | Modo de definição dos parâmetros de query. |
| `QueryParameters` | `*LogStreamingParameterList` | Lista estruturada de parâmetros de query. |
| `JSONQuery` | `string` | Parâmetros de query em JSON bruto. |
| `Options` | `*LogStreamingWebhookOptions` | Opções de transporte HTTP para entregas webhook. |
| `Host` | `string` | Endereço do servidor syslog quando Type é "syslog". |
| `Port` | `int` | Porta do servidor syslog. |
| `Protocol` | `string` | Protocolo syslog ("udp", "tcp" ou "tls"). |
| `Facility` | `int` | Código numérico facility do syslog. |
| `AppName` | `string` | Nome da aplicação enviado no syslog. |
| `TLSCA` | `string` | Certificado CA em PEM para syslog TLS. |
| `DSN` | `Secret` | URI DSN do Sentry protegida em Secret quando Type é "sentry". |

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
dst, _, err := client.Settings.CreateLogStreamingDestination(ctx, n8n.LogStreamingDestination{
	Type:    "webhook",
	Label:   "SIEM Corporativo",
	Enabled: true,
	URL:     "https://logs.example.com/ingest",
})
if err != nil {
	return err
}
fmt.Println(dst.ID)
```

### Settings.DeleteLogStreamingDestination

Exclui permanentemente um destino de log streaming (Enterprise). Ação irreversível que nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover um destino de logs desativado.

**Rota da API:** `DELETE /settings/log-streaming/destinations/{destinationID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) DeleteLogStreamingDestination(ctx context.Context, destinationID string, opts ...CallOption) (*LogStreamingDestination, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `destinationID` | `string` | Sim | Identificador do destino a excluir. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*LogStreamingDestination, *Response, error)`. Devolve o LogStreamingDestination excluído.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do destino. |
| `Type` | `string` | Tipo do destino ("webhook", "syslog" ou "sentry"). |
| `Label` | `string` | Rótulo legível do destino. |
| `Enabled` | `bool` | Ativa ou pausa o envio de eventos para este destino. |
| `AnonymizeAuditMessages` | `bool` | Quando ligado, oculta dados sensíveis nas mensagens de auditoria. |
| `SubscribedEvents` | `[]string` | Padrões de tipos de evento assinados. |
| `CircuitBreaker` | `*LogStreamingCircuitBreaker` | Limites de falha para pausar entregas instáveis. |
| `URL` | `string` | URL de destino quando Type é "webhook". |
| `Method` | `string` | Verbo HTTP usado na entrega webhook. |
| `SendHeaders` | `bool` | Habilita o envio de cabeçalhos personalizados. |
| `SpecifyHeaders` | `string` | Modo de definição dos cabeçalhos personalizados. |
| `HeaderParameters` | `*LogStreamingParameterList` | Lista estruturada de cabeçalhos personalizados. |
| `JSONHeaders` | `Secret` | Cabeçalhos em JSON bruto protegidos em Secret. |
| `SendQuery` | `bool` | Habilita envio de parâmetros de query. |
| `SpecifyQuery` | `string` | Modo de definição dos parâmetros de query. |
| `QueryParameters` | `*LogStreamingParameterList` | Lista estruturada de parâmetros de query. |
| `JSONQuery` | `string` | Parâmetros de query em JSON bruto. |
| `Options` | `*LogStreamingWebhookOptions` | Opções de transporte HTTP para entregas webhook. |
| `Host` | `string` | Endereço do servidor syslog quando Type é "syslog". |
| `Port` | `int` | Porta do servidor syslog. |
| `Protocol` | `string` | Protocolo syslog ("udp", "tcp" ou "tls"). |
| `Facility` | `int` | Código numérico facility do syslog. |
| `AppName` | `string` | Nome da aplicação enviado no syslog. |
| `TLSCA` | `string` | Certificado CA em PEM para syslog TLS. |
| `DSN` | `Secret` | URI DSN do Sentry protegida em Secret quando Type é "sentry". |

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
dst, _, err := client.Settings.DeleteLogStreamingDestination(ctx, "dst_exemplo_001")
if err != nil {
	return err
}
fmt.Println(dst.ID)
```

### Settings.GetLDAP

Consulta a configuração atual de autenticação e sincronização LDAP da instância (Enterprise).

**Quando usar:** Use para verificar servidor, atributos mapeados e periodicidade de sincronização LDAP.

**Rota da API:** `GET /settings/ldap` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) GetLDAP(ctx context.Context) (*LDAPConfiguration, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*LDAPConfiguration, *Response, error)`. Devolve LDAPConfiguration vigente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LoginEnabled` | `bool` | Ativa ou desativa o login por LDAP. |
| `LoginLabel` | `string` | Rótulo exibido no botão de login LDAP. |
| `ConnectionURL` | `string` | Endereço do servidor LDAP. |
| `ConnectionPort` | `int` | Porta TCP do servidor LDAP. |
| `ConnectionSecurity` | `string` | Segurança de transporte ("none", "tls" ou "startTls"). |
| `AllowUnauthorizedCerts` | `bool` | Aceita certificados TLS autoassinados quando ligado. |
| `BaseDN` | `string` | Distinguished Name base para buscas LDAP. |
| `BindingAdminDN` | `string` | DN da conta administrativa usada para consultas. |
| `BindingAdminPassword` | `Secret` | Senha da conta de bind protegida em Secret. |
| `EmailAttribute` | `string` | Atributo LDAP que guarda o e-mail do usuário. |
| `FirstNameAttribute` | `string` | Atributo LDAP que guarda o primeiro nome. |
| `LastNameAttribute` | `string` | Atributo LDAP que guarda o sobrenome. |
| `LDAPIDAttribute` | `string` | Atributo LDAP usado como identificador único. |
| `LoginIDAttribute` | `string` | Atributo LDAP usado como identificador de login. |
| `UserFilter` | `string` | Filtro LDAP aplicado para localizar usuários. |
| `EnforceEmailUniqueness` | `bool` | Exige e-mails únicos entre usuários sincronizados. |
| `LinkExistingAccountsByEmail` | `bool` | Vincula contas n8n já existentes pelo e-mail. |
| `SearchPageSize` | `int` | Tamanho da página nas consultas LDAP. |
| `SearchTimeout` | `int` | Tempo limite em segundos das buscas LDAP. |
| `SynchronizationEnabled` | `bool` | Ativa sincronização periódica automática. |
| `SynchronizationInterval` | `int` | Intervalo em minutos entre sincronizações. |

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
cfg, _, err := client.Settings.GetLDAP(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.LoginEnabled, cfg.ConnectionURL)
```

### Settings.GetLogStreamingDestination

Consulta os detalhes de um destino específico de log streaming pelo ID (Enterprise).

**Quando usar:** Use para inspecionar eventos assinados e opções de transporte de um destino.

**Rota da API:** `GET /settings/log-streaming/destinations/{destinationID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) GetLogStreamingDestination(ctx context.Context, destinationID string) (*LogStreamingDestination, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `destinationID` | `string` | Sim | Identificador do destino consultado. |

**Retorno:** `(*LogStreamingDestination, *Response, error)`. Devolve o LogStreamingDestination encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do destino. |
| `Type` | `string` | Tipo do destino ("webhook", "syslog" ou "sentry"). |
| `Label` | `string` | Rótulo legível do destino. |
| `Enabled` | `bool` | Ativa ou pausa o envio de eventos para este destino. |
| `AnonymizeAuditMessages` | `bool` | Quando ligado, oculta dados sensíveis nas mensagens de auditoria. |
| `SubscribedEvents` | `[]string` | Padrões de tipos de evento assinados. |
| `CircuitBreaker` | `*LogStreamingCircuitBreaker` | Limites de falha para pausar entregas instáveis. |
| `URL` | `string` | URL de destino quando Type é "webhook". |
| `Method` | `string` | Verbo HTTP usado na entrega webhook. |
| `SendHeaders` | `bool` | Habilita o envio de cabeçalhos personalizados. |
| `SpecifyHeaders` | `string` | Modo de definição dos cabeçalhos personalizados. |
| `HeaderParameters` | `*LogStreamingParameterList` | Lista estruturada de cabeçalhos personalizados. |
| `JSONHeaders` | `Secret` | Cabeçalhos em JSON bruto protegidos em Secret. |
| `SendQuery` | `bool` | Habilita envio de parâmetros de query. |
| `SpecifyQuery` | `string` | Modo de definição dos parâmetros de query. |
| `QueryParameters` | `*LogStreamingParameterList` | Lista estruturada de parâmetros de query. |
| `JSONQuery` | `string` | Parâmetros de query em JSON bruto. |
| `Options` | `*LogStreamingWebhookOptions` | Opções de transporte HTTP para entregas webhook. |
| `Host` | `string` | Endereço do servidor syslog quando Type é "syslog". |
| `Port` | `int` | Porta do servidor syslog. |
| `Protocol` | `string` | Protocolo syslog ("udp", "tcp" ou "tls"). |
| `Facility` | `int` | Código numérico facility do syslog. |
| `AppName` | `string` | Nome da aplicação enviado no syslog. |
| `TLSCA` | `string` | Certificado CA em PEM para syslog TLS. |
| `DSN` | `Secret` | URI DSN do Sentry protegida em Secret quando Type é "sentry". |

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
dst, _, err := client.Settings.GetLogStreamingDestination(ctx, "dst_exemplo_001")
if err != nil {
	return err
}
fmt.Println(dst.Label, dst.Enabled)
```

### Settings.GetOIDC

Consulta a configuração de SSO via OpenID Connect da instância (Enterprise).

**Quando usar:** Use para conferir endpoint de descoberta, escopos e estado do login OIDC.

**Rota da API:** `GET /settings/sso/oidc` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) GetOIDC(ctx context.Context) (*OIDCConfiguration, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*OIDCConfiguration, *Response, error)`. Devolve OIDCConfiguration vigente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LoginEnabled` | `bool` | Ativa ou desativa o login por OIDC. |
| `ClientID` | `string` | Identificador do cliente OIDC. |
| `ClientSecret` | `Secret` | Segredo do cliente OIDC protegido em Secret. |
| `DiscoveryEndpoint` | `string` | URL do documento .well-known/openid-configuration. |
| `AdditionalScopes` | `string` | Escopos extras separados por espaço. |
| `AuthenticationContextClassReference` | `[]string` | Lista de acr_values solicitados. |
| `EmailVerifiedRequired` | `bool` | Exige que o provedor informe email_verified igual a true. |
| `Prompt` | `string` | Parâmetro prompt OIDC ("none", "login", "consent", "select_account" ou "create"). |
| `RPInitiatedLogoutEnabled` | `bool` | Habilita logout iniciado pela aplicação no provedor OIDC. |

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
cfg, _, err := client.Settings.GetOIDC(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.LoginEnabled, cfg.DiscoveryEndpoint)
```

### Settings.GetOTel

Consulta as configurações de exportação de traces OpenTelemetry da instância (Enterprise).

**Quando usar:** Use para verificar endpoint OTLP, taxa de amostragem e protocolo configurados.

**Rota da API:** `GET /settings/otel` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) GetOTel(ctx context.Context) (*OTelSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*OTelSettings, *Response, error)`. Devolve OTelSettings vigente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Liga ou desliga a exportação de traces. |
| `ExporterEndpoint` | `string` | Endereço do coletor OTLP. |
| `ExporterHeaders` | `Secret` | Cabeçalhos de autenticação OTLP protegidos em Secret. |
| `ExporterProtocol` | `string` | Protocolo OTLP ("http/protobuf" ou "grpc"). |
| `ExporterServiceName` | `string` | Atributo service.name reportado nos traces. |
| `ExporterTracingPath` | `string` | Caminho HTTP usado na exportação OTLP. |
| `StartupConnectivityTimeoutMs` | `int` | Tempo limite em milissegundos do teste de conectividade inicial. |
| `TracesSampleRate` | `float64` | Taxa de amostragem de traces entre 0.0 e 1.0. |
| `EmitNodeStartSpan` | `bool` | Emite span ao iniciar cada nó. |
| `EmitWorkflowStartSpan` | `bool` | Emite span ao iniciar cada workflow. |
| `IncludeNodeSpans` | `bool` | Inclui spans individuais de nós nos traces. |
| `InjectOutbound` | `bool` | Propaga contexto W3C nas chamadas HTTP de saída. |
| `ProductionExecutionsOnly` | `bool` | Restringe a exportação de traces apenas a execuções de produção. |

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
cfg, _, err := client.Settings.GetOTel(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.Enabled, cfg.ExporterProtocol)
```

### Settings.GetRateLimits

Consulta os limites de taxa configurados na API Pública e quais campos vêm de variáveis de ambiente.

**Quando usar:** Use para dimensionar a concorrência da sua integração sem receber HTTP 429.

**Rota da API:** `GET /settings/rate-limits` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) GetRateLimits(ctx context.Context) (*RateLimitSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*RateLimitSettings, *Response, error)`. Devolve RateLimitSettings com limites globais e por endpoint.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Liga ou desliga o controle de taxa da API Pública. |
| `GlobalReadLimit` | `int` | Máximo de requisições de leitura na janela global. |
| `GlobalReadWindowSeconds` | `int` | Duração em segundos da janela global de leitura. |
| `GlobalWriteLimit` | `int` | Máximo de requisições de escrita na janela global. |
| `GlobalWriteWindowSeconds` | `int` | Duração em segundos da janela global de escrita. |
| `EndpointReadLimit` | `int` | Máximo de leituras por endpoint na janela. |
| `EndpointReadWindowSeconds` | `int` | Duração em segundos da janela de leitura por endpoint. |
| `EndpointWriteLimit` | `int` | Máximo de escritas por endpoint na janela. |
| `EndpointWriteWindowSeconds` | `int` | Duração em segundos da janela de escrita por endpoint. |
| `EnvManagedFields` | `[]string` | Lista somente leitura dos campos controlados por variáveis de ambiente. |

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
rl, _, err := client.Settings.GetRateLimits(ctx)
if err != nil {
	return err
}
fmt.Println(rl.Enabled, rl.GlobalReadLimit)
```

### Settings.GetSAML

Consulta a configuração de SSO via SAML 2.0 da instância (Enterprise).

**Quando usar:** Use para conferir metadados do IdP, bindings e mapeamento de atributos SAML.

**Rota da API:** `GET /settings/sso/saml` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) GetSAML(ctx context.Context) (*SAMLConfiguration, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*SAMLConfiguration, *Response, error)`. Devolve SAMLConfiguration vigente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LoginEnabled` | `bool` | Ativa ou desativa login por SAML. |
| `LoginLabel` | `string` | Rótulo personalizado do botão de login SAML. |
| `LoginBinding` | `string` | Binding do login ("redirect" ou "post"). |
| `ACSBinding` | `string` | Binding do Assertion Consumer Service ("redirect" ou "post"). |
| `EntityID` | `string` | Entity ID do Service Provider. |
| `ReturnURL` | `string` | URL de retorno (ACS) do Service Provider. |
| `RelayState` | `string` | Valor padrão de RelayState. |
| `Metadata` | `string` | XML bruto de metadados do provedor de identidade. |
| `MetadataURL` | `string` | URL para baixar os metadados XML do IdP. |
| `IgnoreSSL` | `bool` | Ignora validação de certificado TLS ao buscar MetadataURL. |
| `AuthnRequestsSigned` | `bool` | Assina requisições SAML AuthnRequest de saída. |
| `WantAssertionsSigned` | `bool` | Exige assinatura nas asserções SAML. |
| `WantMessageSigned` | `bool` | Exige assinatura nas mensagens de resposta SAML. |
| `EmailVerifiedRequired` | `bool` | Exige atributo de e-mail verificado. |
| `SigningCertificate` | `string` | Certificado público X.509 em PEM. |
| `SigningPrivateKey` | `Secret` | Chave privada de assinatura PEM protegida em Secret. |
| `Mapping` | `*SAMLAttributeMapping` | Mapeamento de atributos SAML para campos do usuário. |
| `SignatureConfig` | `*SAMLSignatureConfig` | Configuração de posicionamento da assinatura XML. |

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
cfg, _, err := client.Settings.GetSAML(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.LoginEnabled, cfg.EntityID)
```

### Settings.GetSecurityPolicy

Consulta a política de segurança da instância sobre espaços pessoais e redação de dados de execução (Enterprise).

**Quando usar:** Use para auditar se workflows pessoais podem ser publicados ou compartilhados.

**Rota da API:** `GET /settings/security-policy` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) GetSecurityPolicy(ctx context.Context) (*SecurityPolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*SecurityPolicy, *Response, error)`. Devolve SecurityPolicy com regras e contadores atuais.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PersonalSpacePublishing` | `bool` | Permite publicar workflows em espaços pessoais. |
| `PersonalSpaceSharing` | `bool` | Permite compartilhar recursos a partir de espaços pessoais. |
| `PublishedPersonalWorkflowsCount` | `int` | Quantidade atual de workflows pessoais publicados. |
| `SharedPersonalCredentialsCount` | `int` | Quantidade atual de credenciais pessoais compartilhadas. |
| `SharedPersonalWorkflowsCount` | `int` | Quantidade atual de workflows pessoais compartilhados. |
| `RedactionEnforcement` | `*RedactionEnforcement` | Piso mínimo de redação de dados de execução. |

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
pol, _, err := client.Settings.GetSecurityPolicy(ctx)
if err != nil {
	return err
}
fmt.Println(pol.PersonalSpacePublishing, pol.PersonalSpaceSharing)
```

### Settings.ListLDAPSyncRuns

Lista uma página com o histórico de execuções de sincronização LDAP (Enterprise).

**Quando usar:** Use para acompanhar quantos usuários foram criados, atualizados ou desativados pelo LDAP.

**Rota da API:** `GET /settings/ldap/sync` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) ListLDAPSyncRuns(ctx context.Context, opts ListOptions) (Page[LDAPSyncRun], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (1 a 250; zero usa o padrão do servidor). |
| `opts.Cursor` | `string` | Não | Marcador devolvido em Page.NextCursor. |

**Retorno:** `(Page[LDAPSyncRun], *Response, error)`. Devolve Page[LDAPSyncRun] com o histórico de sincronizações.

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
page, _, err := client.Settings.ListLDAPSyncRuns(ctx, n8n.ListOptions{Limit: 10})
if err != nil {
	return err
}
fmt.Println(len(page.Data))
```

### Settings.ListLogStreamingDestinations

Lista todos os destinos de log streaming configurados na instância (Enterprise).

**Quando usar:** Use para auditar para onde os logs de eventos do n8n estão sendo enviados.

**Rota da API:** `GET /settings/log-streaming/destinations` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) ListLogStreamingDestinations(ctx context.Context) (*LogStreamingDestinationsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*LogStreamingDestinationsResponse, *Response, error)`. Devolve LogStreamingDestinationsResponse com todos os destinos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]LogStreamingDestination` | Destinos cadastrados na instância. |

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
res, _, err := client.Settings.ListLogStreamingDestinations(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Settings.ListLogStreamingEventTypes

Lista todos os identificadores de tipos de evento disponíveis para assinar em log streaming (Enterprise).

**Quando usar:** Use antes de criar ou editar um destino de log streaming para escolher os eventos válidos.

**Rota da API:** `GET /settings/log-streaming/event-types` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) ListLogStreamingEventTypes(ctx context.Context) (*LogStreamingEventTypesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*LogStreamingEventTypesResponse, *Response, error)`. Devolve LogStreamingEventTypesResponse com a lista de nomes de eventos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Data` | `[]string` | Nomes dos tipos de evento disponíveis. |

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
res, _, err := client.Settings.ListLogStreamingEventTypes(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Data))
```

### Settings.RunLDAPSync

Dispara uma sincronização de usuários LDAP em modo simulação (dry) ou real (live) (Enterprise). Atenção: o modo live cria, atualiza e desativa usuários reais; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use em modo dry para validar a consulta LDAP antes de sincronizar em produção com live.

**Rota da API:** `POST /settings/ldap/sync` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) RunLDAPSync(ctx context.Context, in LDAPSyncRequest, opts ...CallOption) (*LDAPSyncRun, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Type` | `string` | Sim | Modo da sincronização ("dry" para simulação ou "live" para aplicar mudanças). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*LDAPSyncRun, *Response, error)`. Devolve o LDAPSyncRun com contadores de escaneados, criados, atualizados e desativados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int` | Identificador numérico da execução. |
| `RunMode` | `string` | Modo executado ("dry" ou "live"). |
| `Status` | `string` | Situação final da execução. |
| `Scanned` | `int` | Quantidade de registros lidos no diretório. |
| `Created` | `int` | Quantidade de contas criadas. |
| `Updated` | `int` | Quantidade de contas atualizadas. |
| `Disabled` | `int` | Quantidade de contas desativadas. |
| `Error` | `string` | Mensagem de erro em caso de falha. |
| `StartedAt` | `*time.Time` | Data e hora de início. |
| `EndedAt` | `*time.Time` | Data e hora de término. |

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
run, _, err := client.Settings.RunLDAPSync(ctx, n8n.LDAPSyncRequest{Type: "dry"})
if err != nil {
	return err
}
fmt.Println(run.Status, run.Scanned)
```

### Settings.TestLogStreamingDestination

Envia um evento de teste para validar a conectividade de um destino de log streaming (Enterprise).

**Quando usar:** Use logo após cadastrar um webhook, syslog ou Sentry para confirmar a entrega.

**Rota da API:** `POST /settings/log-streaming/destinations/{destinationID}/test` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) TestLogStreamingDestination(ctx context.Context, destinationID string, opts ...CallOption) (*LogStreamingTestResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `destinationID` | `string` | Sim | Identificador do destino a testar. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*LogStreamingTestResult, *Response, error)`. Devolve LogStreamingTestResult indicando se a entrega de teste funcionou.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o destino aceitou o evento de teste. |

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
res, _, err := client.Settings.TestLogStreamingDestination(ctx, "dst_exemplo_001")
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Settings.TestOTelTrace

Envia um trace de teste para verificar se o coletor OTLP aceita conexões (Enterprise).

**Quando usar:** Use antes de habilitar OpenTelemetry em produção para validar URL e cabeçalhos.

**Rota da API:** `POST /settings/otel/test-trace` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) TestOTelTrace(ctx context.Context, in OTelTestTraceRequest, opts ...CallOption) (*OTelTestTraceResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.ExporterEndpoint` | `string` | Sim | URL do coletor OTLP a testar. |
| `in.ExporterHeaders` | `Secret` | Não | Cabeçalhos OTLP opcionais protegidos em Secret. |
| `in.ExporterProtocol` | `string` | Não | Protocolo ("http/protobuf" ou "grpc"). |
| `in.ExporterServiceName` | `string` | Não | Nome do serviço enviado no trace de teste. |
| `in.ExporterTracingPath` | `string` | Não | Caminho HTTP do coletor OTLP. |
| `in.StartupConnectivityTimeoutMs` | `int` | Não | Tempo limite do teste em milissegundos. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*OTelTestTraceResult, *Response, error)`. Devolve OTelTestTraceResult com Success e eventual detalhe de erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o coletor aceitou o trace de teste. |
| `Error` | `string` | Mensagem de erro quando Success é false. |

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
res, _, err := client.Settings.TestOTelTrace(ctx, n8n.OTelTestTraceRequest{
	ExporterEndpoint: "https://otel.example.com:4318",
	ExporterProtocol: "http/protobuf",
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Settings.UpdateLDAP

Atualiza a configuração de autenticação e sincronização LDAP da instância (Enterprise).

**Quando usar:** Use para configurar ou ajustar a integração com Active Directory ou servidor LDAP.

**Rota da API:** `PUT /settings/ldap` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) UpdateLDAP(ctx context.Context, in LDAPConfiguration, opts ...CallOption) (*LDAPConfiguration, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.LoginEnabled` | `bool` | Sim | Ativa ou desativa o login por LDAP. |
| `in.LoginLabel` | `string` | Não | Rótulo exibido no botão de login LDAP. |
| `in.ConnectionURL` | `string` | Não | Endereço do servidor LDAP. |
| `in.ConnectionPort` | `int` | Não | Porta TCP do servidor LDAP. |
| `in.ConnectionSecurity` | `string` | Não | Segurança de transporte ("none", "tls" ou "startTls"). |
| `in.AllowUnauthorizedCerts` | `bool` | Não | Aceita certificados TLS autoassinados quando ligado. |
| `in.BaseDN` | `string` | Não | Distinguished Name base para buscas LDAP. |
| `in.BindingAdminDN` | `string` | Não | DN da conta administrativa usada para consultas. |
| `in.BindingAdminPassword` | `Secret` | Não | Senha da conta de bind protegida em Secret. |
| `in.EmailAttribute` | `string` | Não | Atributo LDAP que guarda o e-mail do usuário. |
| `in.FirstNameAttribute` | `string` | Não | Atributo LDAP que guarda o primeiro nome. |
| `in.LastNameAttribute` | `string` | Não | Atributo LDAP que guarda o sobrenome. |
| `in.LDAPIDAttribute` | `string` | Não | Atributo LDAP usado como identificador único. |
| `in.LoginIDAttribute` | `string` | Não | Atributo LDAP usado como identificador de login. |
| `in.UserFilter` | `string` | Não | Filtro LDAP aplicado para localizar usuários. |
| `in.EnforceEmailUniqueness` | `bool` | Não | Exige e-mails únicos entre usuários sincronizados. |
| `in.LinkExistingAccountsByEmail` | `bool` | Não | Vincula contas n8n já existentes pelo e-mail. |
| `in.SearchPageSize` | `int` | Não | Tamanho da página nas consultas LDAP. |
| `in.SearchTimeout` | `int` | Não | Tempo limite em segundos das buscas LDAP. |
| `in.SynchronizationEnabled` | `bool` | Não | Ativa sincronização periódica automática. |
| `in.SynchronizationInterval` | `int` | Não | Intervalo em minutos entre sincronizações. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*LDAPConfiguration, *Response, error)`. Devolve a LDAPConfiguration salva.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LoginEnabled` | `bool` | Ativa ou desativa o login por LDAP. |
| `LoginLabel` | `string` | Rótulo exibido no botão de login LDAP. |
| `ConnectionURL` | `string` | Endereço do servidor LDAP. |
| `ConnectionPort` | `int` | Porta TCP do servidor LDAP. |
| `ConnectionSecurity` | `string` | Segurança de transporte ("none", "tls" ou "startTls"). |
| `AllowUnauthorizedCerts` | `bool` | Aceita certificados TLS autoassinados quando ligado. |
| `BaseDN` | `string` | Distinguished Name base para buscas LDAP. |
| `BindingAdminDN` | `string` | DN da conta administrativa usada para consultas. |
| `BindingAdminPassword` | `Secret` | Senha da conta de bind protegida em Secret. |
| `EmailAttribute` | `string` | Atributo LDAP que guarda o e-mail do usuário. |
| `FirstNameAttribute` | `string` | Atributo LDAP que guarda o primeiro nome. |
| `LastNameAttribute` | `string` | Atributo LDAP que guarda o sobrenome. |
| `LDAPIDAttribute` | `string` | Atributo LDAP usado como identificador único. |
| `LoginIDAttribute` | `string` | Atributo LDAP usado como identificador de login. |
| `UserFilter` | `string` | Filtro LDAP aplicado para localizar usuários. |
| `EnforceEmailUniqueness` | `bool` | Exige e-mails únicos entre usuários sincronizados. |
| `LinkExistingAccountsByEmail` | `bool` | Vincula contas n8n já existentes pelo e-mail. |
| `SearchPageSize` | `int` | Tamanho da página nas consultas LDAP. |
| `SearchTimeout` | `int` | Tempo limite em segundos das buscas LDAP. |
| `SynchronizationEnabled` | `bool` | Ativa sincronização periódica automática. |
| `SynchronizationInterval` | `int` | Intervalo em minutos entre sincronizações. |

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
cfg, _, err := client.Settings.UpdateLDAP(ctx, n8n.LDAPConfiguration{
	LoginEnabled:       true,
	ConnectionURL:      "ldaps://ldap.example.com",
	ConnectionPort:     636,
	ConnectionSecurity: "tls",
})
if err != nil {
	return err
}
fmt.Println(cfg.LoginEnabled)
```

### Settings.UpdateLogStreamingDestination

Atualiza a configuração de um destino de log streaming existente (Enterprise).

**Quando usar:** Use para trocar a URL, ativar/pausar ou alterar eventos assinados de um destino.

**Rota da API:** `PUT /settings/log-streaming/destinations/{destinationID}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) UpdateLogStreamingDestination(ctx context.Context, destinationID string, in LogStreamingDestination, opts ...CallOption) (*LogStreamingDestination, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `destinationID` | `string` | Sim | Identificador do destino a atualizar. |
| `in.ID` | `string` | Não | Identificador único do destino. |
| `in.Type` | `string` | Sim | Tipo do destino ("webhook", "syslog" ou "sentry"). |
| `in.Label` | `string` | Sim | Rótulo legível do destino. |
| `in.Enabled` | `bool` | Sim | Ativa ou pausa o envio de eventos para este destino. |
| `in.AnonymizeAuditMessages` | `bool` | Não | Quando ligado, oculta dados sensíveis nas mensagens de auditoria. |
| `in.SubscribedEvents` | `[]string` | Não | Padrões de tipos de evento assinados. |
| `in.CircuitBreaker.MaxFailures` | `int` | Não | Número máximo de falhas antes de abrir o circuito. |
| `in.CircuitBreaker.FailureWindow` | `int` | Não | Janela de contagem de falhas em milissegundos. |
| `in.URL` | `string` | Não | URL de destino quando Type é "webhook". |
| `in.Method` | `string` | Não | Verbo HTTP usado na entrega webhook. |
| `in.SendHeaders` | `bool` | Não | Habilita o envio de cabeçalhos personalizados. |
| `in.SpecifyHeaders` | `string` | Não | Modo de definição dos cabeçalhos personalizados. |
| `in.HeaderParameters.Parameters.Name` | `string` | Sim | Nome do cabeçalho ou parâmetro. |
| `in.HeaderParameters.Parameters.Value` | `any` | Sim | Valor enviado (string, número, booleano ou null). |
| `in.JSONHeaders` | `Secret` | Não | Cabeçalhos em JSON bruto protegidos em Secret. |
| `in.SendQuery` | `bool` | Não | Habilita envio de parâmetros de query. |
| `in.SpecifyQuery` | `string` | Não | Modo de definição dos parâmetros de query. |
| `in.QueryParameters.Parameters.Name` | `string` | Sim | Nome do cabeçalho ou parâmetro. |
| `in.QueryParameters.Parameters.Value` | `any` | Sim | Valor enviado (string, número, booleano ou null). |
| `in.JSONQuery` | `string` | Não | Parâmetros de query em JSON bruto. |
| `in.Options.AllowUnauthorizedCerts` | `bool` | Não | Aceita certificados TLS autoassinados quando ligado. |
| `in.Options.Timeout` | `int` | Não | Tempo limite da requisição em milissegundos. |
| `in.Options.QueryParameterArrays` | `string` | Não | Formato de arrays na query ("indices", "brackets" ou "repeat"). |
| `in.Options.Proxy.Proxy.Protocol` | `string` | Não | Protocolo do proxy ("http" ou "https"). |
| `in.Options.Proxy.Proxy.Host` | `string` | Não | Host do servidor proxy. |
| `in.Options.Proxy.Proxy.Port` | `int` | Não | Porta do servidor proxy. |
| `in.Options.Redirect.Redirect.FollowRedirects` | `bool` | Não | Permite seguir redirecionamentos HTTP quando ligado. |
| `in.Options.Redirect.Redirect.MaxRedirects` | `int` | Não | Quantidade máxima de saltos de redirecionamento. |
| `in.Options.Socket.KeepAlive` | `bool` | Não | Mantém conexões HTTP persistentes quando ligado. |
| `in.Options.Socket.MaxSockets` | `int` | Não | Limite máximo de sockets simultâneos. |
| `in.Options.Socket.MaxFreeSockets` | `int` | Não | Limite de sockets ociosos mantidos abertos. |
| `in.Host` | `string` | Não | Endereço do servidor syslog quando Type é "syslog". |
| `in.Port` | `int` | Não | Porta do servidor syslog. |
| `in.Protocol` | `string` | Não | Protocolo syslog ("udp", "tcp" ou "tls"). |
| `in.Facility` | `int` | Não | Código numérico facility do syslog. |
| `in.AppName` | `string` | Não | Nome da aplicação enviado no syslog. |
| `in.TLSCA` | `string` | Não | Certificado CA em PEM para syslog TLS. |
| `in.DSN` | `Secret` | Não | URI DSN do Sentry protegida em Secret quando Type é "sentry". |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*LogStreamingDestination, *Response, error)`. Devolve o LogStreamingDestination atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do destino. |
| `Type` | `string` | Tipo do destino ("webhook", "syslog" ou "sentry"). |
| `Label` | `string` | Rótulo legível do destino. |
| `Enabled` | `bool` | Ativa ou pausa o envio de eventos para este destino. |
| `AnonymizeAuditMessages` | `bool` | Quando ligado, oculta dados sensíveis nas mensagens de auditoria. |
| `SubscribedEvents` | `[]string` | Padrões de tipos de evento assinados. |
| `CircuitBreaker` | `*LogStreamingCircuitBreaker` | Limites de falha para pausar entregas instáveis. |
| `URL` | `string` | URL de destino quando Type é "webhook". |
| `Method` | `string` | Verbo HTTP usado na entrega webhook. |
| `SendHeaders` | `bool` | Habilita o envio de cabeçalhos personalizados. |
| `SpecifyHeaders` | `string` | Modo de definição dos cabeçalhos personalizados. |
| `HeaderParameters` | `*LogStreamingParameterList` | Lista estruturada de cabeçalhos personalizados. |
| `JSONHeaders` | `Secret` | Cabeçalhos em JSON bruto protegidos em Secret. |
| `SendQuery` | `bool` | Habilita envio de parâmetros de query. |
| `SpecifyQuery` | `string` | Modo de definição dos parâmetros de query. |
| `QueryParameters` | `*LogStreamingParameterList` | Lista estruturada de parâmetros de query. |
| `JSONQuery` | `string` | Parâmetros de query em JSON bruto. |
| `Options` | `*LogStreamingWebhookOptions` | Opções de transporte HTTP para entregas webhook. |
| `Host` | `string` | Endereço do servidor syslog quando Type é "syslog". |
| `Port` | `int` | Porta do servidor syslog. |
| `Protocol` | `string` | Protocolo syslog ("udp", "tcp" ou "tls"). |
| `Facility` | `int` | Código numérico facility do syslog. |
| `AppName` | `string` | Nome da aplicação enviado no syslog. |
| `TLSCA` | `string` | Certificado CA em PEM para syslog TLS. |
| `DSN` | `Secret` | URI DSN do Sentry protegida em Secret quando Type é "sentry". |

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
dst, _, err := client.Settings.UpdateLogStreamingDestination(ctx, "dst_exemplo_001", n8n.LogStreamingDestination{
	Type:    "webhook",
	Label:   "SIEM Atualizado",
	Enabled: true,
	URL:     "https://logs.example.com/v2/ingest",
})
if err != nil {
	return err
}
fmt.Println(dst.Label)
```

### Settings.UpdateOIDC

Atualiza a configuração de SSO OpenID Connect da instância (Enterprise).

**Quando usar:** Use para configurar provedores OIDC como Okta, Auth0 ou Microsoft Entra ID.

**Rota da API:** `PUT /settings/sso/oidc` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) UpdateOIDC(ctx context.Context, in OIDCConfiguration, opts ...CallOption) (*OIDCConfiguration, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.LoginEnabled` | `bool` | Sim | Ativa ou desativa o login por OIDC. |
| `in.ClientID` | `string` | Não | Identificador do cliente OIDC. |
| `in.ClientSecret` | `Secret` | Não | Segredo do cliente OIDC protegido em Secret. |
| `in.DiscoveryEndpoint` | `string` | Não | URL do documento .well-known/openid-configuration. |
| `in.AdditionalScopes` | `string` | Não | Escopos extras separados por espaço. |
| `in.AuthenticationContextClassReference` | `[]string` | Não | Lista de acr_values solicitados. |
| `in.EmailVerifiedRequired` | `bool` | Não | Exige que o provedor informe email_verified igual a true. |
| `in.Prompt` | `string` | Não | Parâmetro prompt OIDC ("none", "login", "consent", "select_account" ou "create"). |
| `in.RPInitiatedLogoutEnabled` | `bool` | Não | Habilita logout iniciado pela aplicação no provedor OIDC. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*OIDCConfiguration, *Response, error)`. Devolve a OIDCConfiguration salva.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LoginEnabled` | `bool` | Ativa ou desativa o login por OIDC. |
| `ClientID` | `string` | Identificador do cliente OIDC. |
| `ClientSecret` | `Secret` | Segredo do cliente OIDC protegido em Secret. |
| `DiscoveryEndpoint` | `string` | URL do documento .well-known/openid-configuration. |
| `AdditionalScopes` | `string` | Escopos extras separados por espaço. |
| `AuthenticationContextClassReference` | `[]string` | Lista de acr_values solicitados. |
| `EmailVerifiedRequired` | `bool` | Exige que o provedor informe email_verified igual a true. |
| `Prompt` | `string` | Parâmetro prompt OIDC ("none", "login", "consent", "select_account" ou "create"). |
| `RPInitiatedLogoutEnabled` | `bool` | Habilita logout iniciado pela aplicação no provedor OIDC. |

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
cfg, _, err := client.Settings.UpdateOIDC(ctx, n8n.OIDCConfiguration{
	LoginEnabled:      true,
	ClientID:          "n8n-client-exemplo",
	ClientSecret:      n8n.NewSecret("oidc_secret_exemplo"),
	DiscoveryEndpoint: "https://idp.example.com/.well-known/openid-configuration",
})
if err != nil {
	return err
}
fmt.Println(cfg.LoginEnabled)
```

### Settings.UpdateOTel

Atualiza a configuração de exportação de traces OpenTelemetry da instância (Enterprise).

**Quando usar:** Use para ligar ou ajustar amostragem e spans enviados ao coletor OTLP.

**Rota da API:** `PUT /settings/otel` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) UpdateOTel(ctx context.Context, in OTelSettings, opts ...CallOption) (*OTelSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Enabled` | `bool` | Sim | Liga ou desliga a exportação de traces. |
| `in.ExporterEndpoint` | `string` | Não | Endereço do coletor OTLP. |
| `in.ExporterHeaders` | `Secret` | Não | Cabeçalhos de autenticação OTLP protegidos em Secret. |
| `in.ExporterProtocol` | `string` | Não | Protocolo OTLP ("http/protobuf" ou "grpc"). |
| `in.ExporterServiceName` | `string` | Não | Atributo service.name reportado nos traces. |
| `in.ExporterTracingPath` | `string` | Não | Caminho HTTP usado na exportação OTLP. |
| `in.StartupConnectivityTimeoutMs` | `int` | Não | Tempo limite em milissegundos do teste de conectividade inicial. |
| `in.TracesSampleRate` | `float64` | Não | Taxa de amostragem de traces entre 0.0 e 1.0. |
| `in.EmitNodeStartSpan` | `bool` | Não | Emite span ao iniciar cada nó. |
| `in.EmitWorkflowStartSpan` | `bool` | Não | Emite span ao iniciar cada workflow. |
| `in.IncludeNodeSpans` | `bool` | Não | Inclui spans individuais de nós nos traces. |
| `in.InjectOutbound` | `bool` | Não | Propaga contexto W3C nas chamadas HTTP de saída. |
| `in.ProductionExecutionsOnly` | `bool` | Não | Restringe a exportação de traces apenas a execuções de produção. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*OTelSettings, *Response, error)`. Devolve o OTelSettings salvo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Liga ou desliga a exportação de traces. |
| `ExporterEndpoint` | `string` | Endereço do coletor OTLP. |
| `ExporterHeaders` | `Secret` | Cabeçalhos de autenticação OTLP protegidos em Secret. |
| `ExporterProtocol` | `string` | Protocolo OTLP ("http/protobuf" ou "grpc"). |
| `ExporterServiceName` | `string` | Atributo service.name reportado nos traces. |
| `ExporterTracingPath` | `string` | Caminho HTTP usado na exportação OTLP. |
| `StartupConnectivityTimeoutMs` | `int` | Tempo limite em milissegundos do teste de conectividade inicial. |
| `TracesSampleRate` | `float64` | Taxa de amostragem de traces entre 0.0 e 1.0. |
| `EmitNodeStartSpan` | `bool` | Emite span ao iniciar cada nó. |
| `EmitWorkflowStartSpan` | `bool` | Emite span ao iniciar cada workflow. |
| `IncludeNodeSpans` | `bool` | Inclui spans individuais de nós nos traces. |
| `InjectOutbound` | `bool` | Propaga contexto W3C nas chamadas HTTP de saída. |
| `ProductionExecutionsOnly` | `bool` | Restringe a exportação de traces apenas a execuções de produção. |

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
cfg, _, err := client.Settings.UpdateOTel(ctx, n8n.OTelSettings{
	Enabled:          true,
	ExporterEndpoint: "https://otel.example.com:4318",
	ExporterProtocol: "http/protobuf",
	TracesSampleRate: 0.25,
})
if err != nil {
	return err
}
fmt.Println(cfg.Enabled)
```

### Settings.UpdateRateLimits

Atualiza os limites de taxa globais e por endpoint da API Pública do n8n.

**Quando usar:** Use para ajustar a proteção contra excesso de requisições na API.

**Rota da API:** `PUT /settings/rate-limits` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) UpdateRateLimits(ctx context.Context, in RateLimitSettings, opts ...CallOption) (*RateLimitSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Enabled` | `bool` | Sim | Liga ou desliga o controle de taxa da API Pública. |
| `in.GlobalReadLimit` | `int` | Sim | Máximo de requisições de leitura na janela global. |
| `in.GlobalReadWindowSeconds` | `int` | Sim | Duração em segundos da janela global de leitura. |
| `in.GlobalWriteLimit` | `int` | Sim | Máximo de requisições de escrita na janela global. |
| `in.GlobalWriteWindowSeconds` | `int` | Sim | Duração em segundos da janela global de escrita. |
| `in.EndpointReadLimit` | `int` | Sim | Máximo de leituras por endpoint na janela. |
| `in.EndpointReadWindowSeconds` | `int` | Sim | Duração em segundos da janela de leitura por endpoint. |
| `in.EndpointWriteLimit` | `int` | Sim | Máximo de escritas por endpoint na janela. |
| `in.EndpointWriteWindowSeconds` | `int` | Sim | Duração em segundos da janela de escrita por endpoint. |
| `in.EnvManagedFields` | `[]string` | Não | Lista somente leitura dos campos controlados por variáveis de ambiente. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*RateLimitSettings, *Response, error)`. Devolve RateLimitSettings atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Enabled` | `bool` | Liga ou desliga o controle de taxa da API Pública. |
| `GlobalReadLimit` | `int` | Máximo de requisições de leitura na janela global. |
| `GlobalReadWindowSeconds` | `int` | Duração em segundos da janela global de leitura. |
| `GlobalWriteLimit` | `int` | Máximo de requisições de escrita na janela global. |
| `GlobalWriteWindowSeconds` | `int` | Duração em segundos da janela global de escrita. |
| `EndpointReadLimit` | `int` | Máximo de leituras por endpoint na janela. |
| `EndpointReadWindowSeconds` | `int` | Duração em segundos da janela de leitura por endpoint. |
| `EndpointWriteLimit` | `int` | Máximo de escritas por endpoint na janela. |
| `EndpointWriteWindowSeconds` | `int` | Duração em segundos da janela de escrita por endpoint. |
| `EnvManagedFields` | `[]string` | Lista somente leitura dos campos controlados por variáveis de ambiente. |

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
rl, _, err := client.Settings.UpdateRateLimits(ctx, n8n.RateLimitSettings{
	Enabled:                    true,
	GlobalReadLimit:            1000,
	GlobalReadWindowSeconds:    60,
	GlobalWriteLimit:           200,
	GlobalWriteWindowSeconds:   60,
	EndpointReadLimit:          300,
	EndpointReadWindowSeconds:  60,
	EndpointWriteLimit:         100,
	EndpointWriteWindowSeconds: 60,
})
if err != nil {
	return err
}
fmt.Println(rl.Enabled)
```

### Settings.UpdateSAML

Atualiza a configuração de SSO SAML 2.0 da instância (Enterprise).

**Quando usar:** Use para integrar login corporativo via SAML 2.0.

**Rota da API:** `PUT /settings/sso/saml` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) UpdateSAML(ctx context.Context, in SAMLConfiguration, opts ...CallOption) (*SAMLConfiguration, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.LoginEnabled` | `bool` | Sim | Ativa ou desativa login por SAML. |
| `in.LoginLabel` | `string` | Não | Rótulo personalizado do botão de login SAML. |
| `in.LoginBinding` | `string` | Não | Binding do login ("redirect" ou "post"). |
| `in.ACSBinding` | `string` | Não | Binding do Assertion Consumer Service ("redirect" ou "post"). |
| `in.EntityID` | `string` | Não | Entity ID do Service Provider. |
| `in.ReturnURL` | `string` | Não | URL de retorno (ACS) do Service Provider. |
| `in.RelayState` | `string` | Não | Valor padrão de RelayState. |
| `in.Metadata` | `string` | Não | XML bruto de metadados do provedor de identidade. |
| `in.MetadataURL` | `string` | Não | URL para baixar os metadados XML do IdP. |
| `in.IgnoreSSL` | `bool` | Não | Ignora validação de certificado TLS ao buscar MetadataURL. |
| `in.AuthnRequestsSigned` | `bool` | Não | Assina requisições SAML AuthnRequest de saída. |
| `in.WantAssertionsSigned` | `bool` | Não | Exige assinatura nas asserções SAML. |
| `in.WantMessageSigned` | `bool` | Não | Exige assinatura nas mensagens de resposta SAML. |
| `in.EmailVerifiedRequired` | `bool` | Não | Exige atributo de e-mail verificado. |
| `in.SigningCertificate` | `string` | Não | Certificado público X.509 em PEM. |
| `in.SigningPrivateKey` | `Secret` | Não | Chave privada de assinatura PEM protegida em Secret. |
| `in.Mapping.Email` | `string` | Não | Nome do atributo SAML para o e-mail. |
| `in.Mapping.EmailVerified` | `string` | Não | Nome do atributo SAML que indica e-mail verificado. |
| `in.Mapping.FirstName` | `string` | Não | Nome do atributo SAML para o primeiro nome. |
| `in.Mapping.LastName` | `string` | Não | Nome do atributo SAML para o sobrenome. |
| `in.Mapping.UserPrincipalName` | `string` | Não | Nome do atributo SAML para User Principal Name. |
| `in.Mapping.N8nInstanceRole` | `string` | Não | Atributo SAML mapeado para o papel global da instância. |
| `in.Mapping.N8nProjectRoles` | `[]string` | Não | Lista de atributos SAML mapeados para papéis de projeto. |
| `in.SignatureConfig.Prefix` | `string` | Não | Prefixo de namespace XML usado na assinatura. |
| `in.SignatureConfig.Location.Action` | `string` | Não | Posição relativa ("before", "after", "prepend" ou "append"). |
| `in.SignatureConfig.Location.Reference` | `string` | Não | Expressão XPath do elemento de referência. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*SAMLConfiguration, *Response, error)`. Devolve a SAMLConfiguration salva.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LoginEnabled` | `bool` | Ativa ou desativa login por SAML. |
| `LoginLabel` | `string` | Rótulo personalizado do botão de login SAML. |
| `LoginBinding` | `string` | Binding do login ("redirect" ou "post"). |
| `ACSBinding` | `string` | Binding do Assertion Consumer Service ("redirect" ou "post"). |
| `EntityID` | `string` | Entity ID do Service Provider. |
| `ReturnURL` | `string` | URL de retorno (ACS) do Service Provider. |
| `RelayState` | `string` | Valor padrão de RelayState. |
| `Metadata` | `string` | XML bruto de metadados do provedor de identidade. |
| `MetadataURL` | `string` | URL para baixar os metadados XML do IdP. |
| `IgnoreSSL` | `bool` | Ignora validação de certificado TLS ao buscar MetadataURL. |
| `AuthnRequestsSigned` | `bool` | Assina requisições SAML AuthnRequest de saída. |
| `WantAssertionsSigned` | `bool` | Exige assinatura nas asserções SAML. |
| `WantMessageSigned` | `bool` | Exige assinatura nas mensagens de resposta SAML. |
| `EmailVerifiedRequired` | `bool` | Exige atributo de e-mail verificado. |
| `SigningCertificate` | `string` | Certificado público X.509 em PEM. |
| `SigningPrivateKey` | `Secret` | Chave privada de assinatura PEM protegida em Secret. |
| `Mapping` | `*SAMLAttributeMapping` | Mapeamento de atributos SAML para campos do usuário. |
| `SignatureConfig` | `*SAMLSignatureConfig` | Configuração de posicionamento da assinatura XML. |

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
cfg, _, err := client.Settings.UpdateSAML(ctx, n8n.SAMLConfiguration{
	LoginEnabled: true,
	LoginLabel:   "Entrar com SSO",
	MetadataURL:  "https://idp.example.com/saml/metadata.xml",
})
if err != nil {
	return err
}
fmt.Println(cfg.LoginEnabled)
```

### Settings.UpdateSecurityPolicy

Atualiza as regras globais de publicação/compartilhamento em espaços pessoais e o piso de redação de execuções (Enterprise).

**Quando usar:** Use para restringir automações fora de projetos de equipe ou exigir redação de dados em produção.

**Rota da API:** `PUT /settings/security-policy` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *SettingsService) UpdateSecurityPolicy(ctx context.Context, in SecurityPolicy, opts ...CallOption) (*SecurityPolicy, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.PersonalSpacePublishing` | `bool` | Sim | Permite publicar workflows em espaços pessoais. |
| `in.PersonalSpaceSharing` | `bool` | Sim | Permite compartilhar recursos a partir de espaços pessoais. |
| `in.PublishedPersonalWorkflowsCount` | `int` | Não | Quantidade atual de workflows pessoais publicados. |
| `in.SharedPersonalCredentialsCount` | `int` | Não | Quantidade atual de credenciais pessoais compartilhadas. |
| `in.SharedPersonalWorkflowsCount` | `int` | Não | Quantidade atual de workflows pessoais compartilhados. |
| `in.RedactionEnforcement.Floor` | `string` | Sim | Nível mínimo obrigatório ("off", "production" ou "all"). |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*SecurityPolicy, *Response, error)`. Devolve SecurityPolicy salvo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PersonalSpacePublishing` | `bool` | Permite publicar workflows em espaços pessoais. |
| `PersonalSpaceSharing` | `bool` | Permite compartilhar recursos a partir de espaços pessoais. |
| `PublishedPersonalWorkflowsCount` | `int` | Quantidade atual de workflows pessoais publicados. |
| `SharedPersonalCredentialsCount` | `int` | Quantidade atual de credenciais pessoais compartilhadas. |
| `SharedPersonalWorkflowsCount` | `int` | Quantidade atual de workflows pessoais compartilhados. |
| `RedactionEnforcement` | `*RedactionEnforcement` | Piso mínimo de redação de dados de execução. |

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
pol, _, err := client.Settings.UpdateSecurityPolicy(ctx, n8n.SecurityPolicy{
	PersonalSpacePublishing: false,
	PersonalSpaceSharing:    false,
	RedactionEnforcement:    &n8n.RedactionEnforcement{Floor: "production"},
})
if err != nil {
	return err
}
fmt.Println(pol.PersonalSpacePublishing)
```

