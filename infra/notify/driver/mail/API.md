# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/notify/driver/mail`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 2 tipo(s), 1 função(ões), 2 método(s), 0 constante(s), 3 variável(is)

## Pacote `notifymail`

```go
import "github.com/promovaweb/go-sdk/infra/notify/driver/mail"
```

Package notifymail provides a notify.Channel driver that delivers
notifications as transactional emails using infra/mail.

### Variáveis e Erros

- `ErrMissingFrom`: ErrMissingFrom is returned when Config.From is empty.
- `ErrNilMailer`: ErrNilMailer is returned when Config.Mailer is nil.
- `ErrNoRecipients`: ErrNoRecipients is returned when no target email address can be resolved.

### Tipos

#### `type Channel` (struct)

```go
type Channel struct {
	mailer        mail.Mailer
	from          string
	defaultTo     []string
	subjectPrefix string
	name          string
}
```

Channel implements notify.Channel by forwarding notifications to a mail.Mailer.

**Construtores:**

```go
func New(cfg Config) (*Channel, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Channel`, `error`

New creates a new email notification Channel from cfg.

**Métodos:**

```go
func (c *Channel) Name() string
```

- **Retornos:** `string`

Name returns the unique identifier of this notification channel.

```go
func (c *Channel) Send(ctx context.Context, recipient notify.Recipient, n notify.Notification) error
```

- **Parâmetros:** `ctx context.Context`, `recipient notify.Recipient`, `n notify.Notification`
- **Retornos:** `error`

Send converts the notification into a mail.Message and delivers it via the configured Mailer.

#### `type Config` (struct)

```go
type Config struct {
	// Mailer is the underlying infra/mail transport used to send emails. Required.
	Mailer mail.Mailer

	// From is the sender email address (for example, "noreply@acme.com"). Required.
	From string

	// DefaultTo is used as fallback when neither Metadata["email"] nor Recipient.Email is set.
	DefaultTo []string

	// SubjectPrefix is prepended to the notification subject when non-empty.
	SubjectPrefix string

	// Name overrides the channel name registered in notify.Router. Defaults to "mail".
	Name string
}
```

Config configures the email notification channel.

**Campos:**

- `Mailer` (`mail.Mailer`): Mailer is the underlying infra/mail transport used to send emails. Required.
- `From` (`string`): From is the sender email address (for example, "noreply@acme.com"). Required.
- `DefaultTo` (`[]string`): DefaultTo is used as fallback when neither Metadata["email"] nor Recipient.Email is set.
- `SubjectPrefix` (`string`): SubjectPrefix is prepended to the notification subject when non-empty.
- `Name` (`string`): Name overrides the channel name registered in notify.Router. Defaults to "mail".

