# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/notify/driver/discord`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 2 tipo(s), 1 função(ões), 2 método(s), 0 constante(s), 3 variável(is)

## Pacote `notifydiscord`

```go
import "github.com/promovaweb/go-sdk/infra/notify/driver/discord"
```

Package notifydiscord implements notify.Channel over Discord Webhooks with
rich embeds using only the Go standard library.

### Variáveis e Erros

- `ErrHTTPStatus`: ErrHTTPStatus is returned when Discord responds with a non-2xx HTTP status code.
- `ErrInvalidWebhookURL`: ErrInvalidWebhookURL is returned when Config.WebhookURL is not a valid HTTP/HTTPS URL.
- `ErrMissingWebhookURL`: ErrMissingWebhookURL is returned when Config.WebhookURL is empty.

### Tipos

#### `type Channel` (struct)

```go
type Channel struct {
	name        string
	webhookURL  string
	redactedURL string
	username    string
	avatarURL   string
	client      *http.Client
}
```

Channel implements notify.Channel by sending rich embeds to a Discord Webhook.

**Construtores:**

```go
func New(cfg Config) (*Channel, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Channel`, `error`

New creates a new Discord webhook Channel from the provided Config.

**Métodos:**

```go
func (c *Channel) Name() string
```

- **Retornos:** `string`

Name returns the channel identifier.

```go
func (c *Channel) Send(ctx context.Context, _ notify.Recipient, n notify.Notification) error
```

- **Parâmetros:** `ctx context.Context`, `_ notify.Recipient`, `n notify.Notification`
- **Retornos:** `error`

Send formats the notification as a Discord rich embed and posts it to the configured webhook.

#### `type Config` (struct)

```go
type Config struct {
	// WebhookURL is the Discord webhook endpoint URL (required).
	WebhookURL string

	// Username overrides the default username of the webhook (optional).
	Username string

	// AvatarURL overrides the default avatar of the webhook (optional).
	AvatarURL string

	// HTTPClient is an optional custom HTTP client. When nil, a default client
	// with Timeout (default 15s) is created.
	HTTPClient *http.Client

	// Timeout sets the HTTP client timeout when HTTPClient is nil.
	// Defaults to 15s.
	Timeout time.Duration

	// Name is the channel identifier registered in notify.Router.
	// Defaults to "discord".
	Name string
}
```

Config configures a Discord webhook notification channel.

**Campos:**

- `WebhookURL` (`string`): WebhookURL is the Discord webhook endpoint URL (required).
- `Username` (`string`): Username overrides the default username of the webhook (optional).
- `AvatarURL` (`string`): AvatarURL overrides the default avatar of the webhook (optional).
- `HTTPClient` (`*http.Client`): HTTPClient is an optional custom HTTP client. When nil, a default client
- `Timeout` (`time.Duration`): Timeout sets the HTTP client timeout when HTTPClient is nil.
- `Name` (`string`): Name is the channel identifier registered in notify.Router.

