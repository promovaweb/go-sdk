# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/mail`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 9 tipo(s), 4 função(ões), 13 método(s), 0 constante(s), 10 variável(is)

## Pacote `mail`

```go
import "github.com/promovaweb/go-sdk/infra/mail"
```

Package mail provides a pure standard library abstraction for sending
transactional emails, building RFC-compliant MIME payloads, rendering text
and HTML templates, and testing email flows offline.

### Variáveis e Erros

- `ErrHeaderInjection`: ErrHeaderInjection is returned when a header field contains CR or LF characters.
- `ErrInvalidAddress`: ErrInvalidAddress is returned when an email address cannot be parsed.
- `ErrInvalidAttachment`: ErrInvalidAttachment is returned when an attachment is missing a filename.
- `ErrInvalidHeader`: ErrInvalidHeader is returned when a custom header has an empty name.
- `ErrMissingBody`: ErrMissingBody is returned when both Text and HTML bodies are empty.
- `ErrMissingFrom`: ErrMissingFrom is returned when a message has no sender address.
- `ErrMissingRecipients`: ErrMissingRecipients is returned when a message has no To, CC, or BCC recipients.
- `ErrMissingSMTPHost`: ErrMissingSMTPHost is returned when SMTPConfig.Host is empty.
- `ErrMissingSubject`: ErrMissingSubject is returned when a message has an empty subject.
- `ErrTemplateNotFound`: ErrTemplateNotFound is returned when a requested template name is not registered.

### Funções

```go
func BuildMIME(msg Message) ([]byte, error)
```

- **Parâmetros:** `msg Message`
- **Retornos:** `[]byte`, `error`

BuildMIME validates msg and encodes it as an RFC 5322 / MIME byte slice.
It supports plain text, HTML, multipart/alternative (text + HTML), and
multipart/mixed with base64-encoded attachments.

### Tipos

#### `type Attachment` (struct)

```go
type Attachment struct {
	Filename    string
	ContentType string
	Content     []byte
}
```

Attachment represents a file attached to an email message.

**Campos:**

- `Filename` (`string`)
- `ContentType` (`string`)
- `Content` (`[]byte`)

#### `type DialAndSendFunc` (named)

```go
type DialAndSendFunc func(ctx context.Context, addr string, auth smtp.Auth, from string, to []string, raw []byte) error
```

DialAndSendFunc is the transport function used by SMTPMailer to deliver a
raw MIME payload. It can be injected in tests to avoid network connections.

#### `type Mailer` (interface)

```go
type Mailer interface {
	Send(ctx context.Context, msg Message) (Result, error)
}
```

Mailer sends transactional email messages.

**Métodos da interface:**

- `Send` (`func(ctx context.Context, msg Message) (Result, error)`)

#### `type MemoryMailer` (struct)

```go
type MemoryMailer struct {
	mu       sync.Mutex
	messages []Message
	err      error
}
```

MemoryMailer is a thread-safe in-memory Mailer implementation intended for
unit tests and local development without network calls.

**Construtores:**

```go
func NewMemoryMailer() *MemoryMailer
```

- **Retornos:** `*MemoryMailer`

NewMemoryMailer creates a new MemoryMailer.

**Métodos:**

```go
func (m *MemoryMailer) Last() (Message, bool)
```

- **Retornos:** `Message`, `bool`

Last returns a defensive clone of the most recently accepted message.

```go
func (m *MemoryMailer) Messages() []Message
```

- **Retornos:** `[]Message`

Messages returns defensive clones of all messages accepted so far.

```go
func (m *MemoryMailer) Reset()
```

Reset clears all recorded messages and any configured error.

```go
func (m *MemoryMailer) Send(ctx context.Context, msg Message) (Result, error)
```

- **Parâmetros:** `ctx context.Context`, `msg Message`
- **Retornos:** `Result`, `error`

Send validates msg, checks for a configured error, stores a defensive clone
in memory, and returns a Result with a generated MessageID.

```go
func (m *MemoryMailer) SetError(err error)
```

- **Parâmetros:** `err error`

SetError configures an error to be returned by subsequent Send calls.
Pass nil to clear the error.

#### `type Message` (struct)

```go
type Message struct {
	From        string
	To          []string
	CC          []string
	BCC         []string
	ReplyTo     string
	Subject     string
	Text        string
	HTML        string
	Headers     map[string]string
	Attachments []Attachment
}
```

Message represents a transactional email message.

**Campos:**

- `From` (`string`)
- `To` (`[]string`)
- `CC` (`[]string`)
- `BCC` (`[]string`)
- `ReplyTo` (`string`)
- `Subject` (`string`)
- `Text` (`string`)
- `HTML` (`string`)
- `Headers` (`map[string]string`)
- `Attachments` (`[]Attachment`)

**Métodos:**

```go
func (m Message) AllRecipients() ([]string, error)
```

- **Retornos:** `[]string`, `error`

AllRecipients returns all parsed email addresses from To, CC, and BCC.

```go
func (m Message) Clone() Message
```

- **Retornos:** `Message`

Clone returns a deep copy of the message, isolating slices, headers, and
attachment byte slices from external mutation.

```go
func (m Message) Validate() error
```

- **Retornos:** `error`

Validate checks that the message has valid sender, recipients, subject,
body, headers, and attachments, and rejects any CRLF header injection.

#### `type Result` (struct)

```go
type Result struct {
	MessageID  string
	AcceptedAt time.Time
}
```

Result contains metadata returned by a Mailer after accepting a message.

**Campos:**

- `MessageID` (`string`)
- `AcceptedAt` (`time.Time`)

#### `type SMTPConfig` (struct)

```go
type SMTPConfig struct {
	Host        string
	Port        int
	Username    string
	Password    string
	Identity    string
	TLSConfig   *tls.Config
	UseTLS      bool
	DialTimeout time.Duration
}
```

SMTPConfig holds connection and authentication settings for SMTPMailer.

**Campos:**

- `Host` (`string`)
- `Port` (`int`)
- `Username` (`string`)
- `Password` (`string`)
- `Identity` (`string`)
- `TLSConfig` (`*tls.Config`)
- `UseTLS` (`bool`)
- `DialTimeout` (`time.Duration`)

#### `type SMTPMailer` (struct)

```go
type SMTPMailer struct {
	config      SMTPConfig
	dialAndSend DialAndSendFunc
}
```

SMTPMailer implements Mailer over SMTP using net/smtp.

**Construtores:**

```go
func NewSMTPMailer(cfg SMTPConfig) (*SMTPMailer, error)
```

- **Parâmetros:** `cfg SMTPConfig`
- **Retornos:** `*SMTPMailer`, `error`

NewSMTPMailer creates a new SMTPMailer from cfg. If cfg.Port is 0, it
defaults to 587.

**Métodos:**

```go
func (m *SMTPMailer) Send(ctx context.Context, msg Message) (Result, error)
```

- **Parâmetros:** `ctx context.Context`, `msg Message`
- **Retornos:** `Result`, `error`

Send builds the MIME payload for msg and delivers it via the configured SMTP
transport.

```go
func (m *SMTPMailer) WithDialAndSend(fn DialAndSendFunc) *SMTPMailer
```

- **Parâmetros:** `fn DialAndSendFunc`
- **Retornos:** `*SMTPMailer`

WithDialAndSend replaces the underlying SMTP delivery function.
This is primarily useful for offline unit tests.

#### `type TemplateRenderer` (struct)

```go
type TemplateRenderer struct {
	mu        sync.RWMutex
	templates map[string]templatePair
}
```

TemplateRenderer renders named text/template and html/template email bodies.

**Construtores:**

```go
func NewTemplateRenderer() *TemplateRenderer
```

- **Retornos:** `*TemplateRenderer`

NewTemplateRenderer creates an empty TemplateRenderer.

**Métodos:**

```go
func (r *TemplateRenderer) Register(name, textTmpl, htmlTmpl string) error
```

- **Parâmetros:** `name string`, `textTmpl string`, `htmlTmpl string`
- **Retornos:** `error`

Register parses and stores optional text and HTML templates under name.

```go
func (r *TemplateRenderer) Render(name string, data any) (text, html string, err error)
```

- **Parâmetros:** `name string`, `data any`
- **Retornos:** `text string`, `html string`, `err error`

Render executes the registered text and/or HTML templates for name using data.

```go
func (r *TemplateRenderer) RenderMessage(name string, data any, base Message) (Message, error)
```

- **Parâmetros:** `name string`, `data any`, `base Message`
- **Retornos:** `Message`, `error`

RenderMessage renders the named template with data and returns a copy of base
populated with the rendered Text and HTML bodies.

