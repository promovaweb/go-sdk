# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/notify/driver/googlechat`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 2 tipo(s), 2 função(ões), 2 método(s), 0 constante(s), 3 variável(is)

## Pacote `notifygooglechat`

```go
import "github.com/promovaweb/go-sdk/infra/notify/driver/googlechat"
```

Package notifygooglechat provides a notify.Channel driver that delivers
notifications to Google Chat spaces via Incoming Webhooks using either
rich Cards v2 payloads or plain text messages, built exclusively with
the Go standard library.

### Variáveis e Erros

- `ErrInvalidWebhookURL`: ErrInvalidWebhookURL is returned when Config.WebhookURL is not a valid HTTP/HTTPS URL.
- `ErrMissingWebhookURL`: ErrMissingWebhookURL is returned when Config.WebhookURL is empty.
- `ErrUnexpectedStatus`: ErrUnexpectedStatus is returned when Google Chat responds with a non-2xx HTTP status code.

### Tipos

#### `type Channel` (struct)

```go
type Channel struct {
	name        string
	webhookURL  string
	redactedURL string
	useCards    bool
	threadKey   string
	client      *http.Client
}
```

Channel delivers notifications to Google Chat via Incoming Webhooks.

**Construtores:**

```go
func New(cfg Config) (*Channel, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Channel`, `error`

New validates cfg and creates a new Google Chat Channel.

**Métodos:**

```go
func (c *Channel) Name() string
```

- **Retornos:** `string`

Name returns the unique channel identifier.

```go
func (c *Channel) Send(ctx context.Context, recipient notify.Recipient, n notify.Notification) error
```

- **Parâmetros:** `ctx context.Context`, `recipient notify.Recipient`, `n notify.Notification`
- **Retornos:** `error`

Send delivers the notification to the configured Google Chat webhook.

#### `type Config` (struct)

```go
type Config struct {
	// WebhookURL is the Google Chat incoming webhook URL (including key and token query parameters).
	WebhookURL string

	// UseCards enables rich Cards v2 payloads with header, subtitle, and metadata widgets.
	// When false, notifications are sent as plain text messages.
	// Use DefaultConfig for the recommended default (UseCards: true).
	UseCards bool

	// ThreadKey optionally groups messages into a specific Google Chat thread.
	// Can be overridden per notification via Metadata["thread_key"].
	ThreadKey string

	// HTTPClient is an optional custom HTTP client. If nil, a client with Timeout is created.
	HTTPClient *http.Client

	// Timeout is the HTTP request timeout used when HTTPClient is nil. Defaults to 15s.
	Timeout time.Duration

	// Name is the channel identifier registered in notify.Router. Defaults to "googlechat".
	Name string
}
```

Config configures a Google Chat webhook notification channel.

**Campos:**

- `WebhookURL` (`string`): WebhookURL is the Google Chat incoming webhook URL (including key and token query parameters).
- `UseCards` (`bool`): UseCards enables rich Cards v2 payloads with header, subtitle, and metadata widgets.
- `ThreadKey` (`string`): ThreadKey optionally groups messages into a specific Google Chat thread.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional custom HTTP client. If nil, a client with Timeout is created.
- `Timeout` (`time.Duration`): Timeout is the HTTP request timeout used when HTTPClient is nil. Defaults to 15s.
- `Name` (`string`): Name is the channel identifier registered in notify.Router. Defaults to "googlechat".

**Construtores:**

```go
func DefaultConfig(webhookURL string) Config
```

- **Parâmetros:** `webhookURL string`
- **Retornos:** `Config`

DefaultConfig returns a Config initialized with the recommended defaults:
UseCards enabled, 15s timeout, and channel name "googlechat".

