# RealtimeConfig (Supabase SDK para Go)

Consulta, ajuste de limites e encerramento forçado de conexões do Supabase Realtime.

### RealtimeConfig.GetRealtimeConfig

Consulta limites de conexões simultâneas, eventos por segundo, tamanho de payload e canais privados do serviço de tempo real.

**Quando usar:** Verifique os tetos atuais do Realtime antes de escalar tráfego WebSocket.

**Rota da API:** `GET /v1/projects/{ref}/config/realtime`

```go
func (s *RealtimeConfigService) GetRealtimeConfig(ctx context.Context, ref string) (*RealtimeConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*RealtimeConfigResponse, *Response, error)`. RealtimeConfigResponse com os limites vigentes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AdminSuspendedAt` | `string` | Campo de configuração ou resposta referente a admin suspended at em realtime config. |
| `ConnectionPool` | `int64` | Tamanho do pool de conexões usado pelo serviço Realtime. |
| `MaxBytesPerSecond` | `int64` | Limite de tráfego do Realtime em bytes por segundo. |
| `MaxChannelsPerClient` | `int64` | Máximo de canais simultâneos por cliente WebSocket. |
| `MaxConcurrentUsers` | `int64` | Número máximo de usuários conectados simultaneamente ao Realtime. |
| `MaxEventsPerSecond` | `int64` | Limite de eventos Realtime processados por segundo. |
| `MaxJoinsPerSecond` | `int64` | Limite de entradas em canais Realtime por segundo. |
| `MaxPayloadSizeInKB` | `int64` | Tamanho máximo de mensagem Realtime em kilobytes. |
| `MaxPresenceEventsPerSecond` | `int64` | Limite de eventos de presença por segundo no Realtime. |
| `PostgresChangesPool` | `int64` | Campo de configuração ou resposta referente a postgres changes pool em realtime config. |
| `PresenceEnabled` | `bool` | Campo de configuração ou resposta referente a presence enabled em realtime config. |
| `PrivateOnly` | `bool` | Campo de configuração ou resposta referente a private only em realtime config. |
| `Suspend` | `bool` | Campo de configuração ou resposta referente a suspend em realtime config. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
cfg, _, err := mgmt.Realtime.GetRealtimeConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.MaxConcurrentUsers, cfg.MaxEventsPerSecond)
```

### RealtimeConfig.ShutdownRealtime

Encerra imediatamente todas as conexões WebSocket ativas do serviço de tempo real no projeto.

**Quando usar:** Use em emergências ou para forçar reconexão limpa de todos os clientes após mudança crítica.

**Rota da API:** `POST /v1/projects/{ref}/config/realtime/shutdown`

```go
func (s *RealtimeConfigService) ShutdownRealtime(ctx context.Context, ref string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando o encerramento.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
if _, err := mgmt.Realtime.ShutdownRealtime(ctx, "proj_ref_exemplo"); err != nil {
	return err
}
```

### RealtimeConfig.UpdateRealtimeConfig

Atualiza limites de concorrência, taxa de eventos, payload e política de canais privados do serviço de tempo real.

**Quando usar:** Ajuste os parâmetros do Realtime conforme a demanda de chat, presença ou broadcast.

**Rota da API:** `PATCH /v1/projects/{ref}/config/realtime`

```go
func (s *RealtimeConfigService) UpdateRealtimeConfig(ctx context.Context, ref string, body UpdateRealtimeConfigBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.ConnectionPool` | `*int64` | Não | Tamanho do pool de conexões usado pelo serviço Realtime. |
| `body.MaxBytesPerSecond` | `*int64` | Não | Limite de tráfego do Realtime em bytes por segundo. |
| `body.MaxChannelsPerClient` | `*int64` | Não | Máximo de canais simultâneos por cliente WebSocket. |
| `body.MaxConcurrentUsers` | `*int64` | Não | Número máximo de usuários conectados simultaneamente ao Realtime. |
| `body.MaxEventsPerSecond` | `*int64` | Não | Limite de eventos Realtime processados por segundo. |
| `body.MaxJoinsPerSecond` | `*int64` | Não | Limite de entradas em canais Realtime por segundo. |
| `body.MaxPayloadSizeInKB` | `*int64` | Não | Tamanho máximo de mensagem Realtime em kilobytes. |
| `body.MaxPresenceEventsPerSecond` | `*int64` | Não | Limite de eventos de presença por segundo no Realtime. |
| `body.PostgresChangesPool` | `*int64` | Não | Campo de configuração ou resposta referente a postgres changes pool em update realtime config. |
| `body.PresenceEnabled` | `*bool` | Não | Campo de configuração ou resposta referente a presence enabled em update realtime config. |
| `body.PrivateOnly` | `*bool` | Não | Campo de configuração ou resposta referente a private only em update realtime config. |
| `body.Suspend` | `*bool` | Não | Campo de configuração ou resposta referente a suspend em update realtime config. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a atualização.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
maxUsers := int64(500)
if _, err := mgmt.Realtime.UpdateRealtimeConfig(ctx, "proj_ref_exemplo", supabase.UpdateRealtimeConfigBody{MaxConcurrentUsers: &maxUsers}); err != nil {
	return err
}
```

