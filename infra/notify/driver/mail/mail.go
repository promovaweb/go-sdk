package notifymail

import (
	"context"
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/promovaweb/go-sdk/infra/mail"
	"github.com/promovaweb/go-sdk/infra/notify"
)

const (
	defaultChannelName = "mail"
	defaultSubject     = "Notification"
)

var (
	// ErrNilMailer is returned when Config.Mailer is nil.
	ErrNilMailer = errors.New("notifymail: mailer is required")

	// ErrMissingFrom is returned when Config.From is empty.
	ErrMissingFrom = errors.New("notifymail: from address is required")

	// ErrNoRecipients is returned when no target email address can be resolved.
	ErrNoRecipients = errors.New("notifymail: no email recipient resolved")
)

// Config configures the email notification channel.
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

// Channel implements notify.Channel by forwarding notifications to a mail.Mailer.
type Channel struct {
	mailer        mail.Mailer
	from          string
	defaultTo     []string
	subjectPrefix string
	name          string
}

var _ notify.Channel = (*Channel)(nil)

// New creates a new email notification Channel from cfg.
func New(cfg Config) (*Channel, error) {
	if cfg.Mailer == nil {
		return nil, ErrNilMailer
	}
	from := strings.TrimSpace(cfg.From)
	if from == "" {
		return nil, ErrMissingFrom
	}

	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = defaultChannelName
	}

	defaultTo := cleanAddresses(cfg.DefaultTo)

	return &Channel{
		mailer:        cfg.Mailer,
		from:          from,
		defaultTo:     defaultTo,
		subjectPrefix: strings.TrimSpace(cfg.SubjectPrefix),
		name:          name,
	}, nil
}

// Name returns the unique identifier of this notification channel.
func (c *Channel) Name() string {
	return c.name
}

// Send converts the notification into a mail.Message and delivers it via the configured Mailer.
func (c *Channel) Send(ctx context.Context, recipient notify.Recipient, n notify.Notification) error {
	to := c.resolveRecipients(recipient, n)
	if len(to) == 0 {
		return ErrNoRecipients
	}

	subject := c.buildSubject(n.Subject)
	textBody := n.Body
	if strings.TrimSpace(textBody) == "" {
		textBody = subject
	}

	msg := mail.Message{
		From:    c.from,
		To:      to,
		Subject: subject,
		Text:    textBody,
		HTML:    renderSafeHTML(subject, textBody),
	}

	if _, err := c.mailer.Send(ctx, msg); err != nil {
		return fmt.Errorf("notifymail: send failed: %w", err)
	}
	return nil
}

func (c *Channel) resolveRecipients(recipient notify.Recipient, n notify.Notification) []string {
	if n.Metadata != nil {
		if raw := strings.TrimSpace(n.Metadata["email"]); raw != "" {
			if addrs := splitAddresses(raw); len(addrs) > 0 {
				return addrs
			}
		}
	}

	if email := strings.TrimSpace(recipient.Email); email != "" {
		return []string{email}
	}

	if recipient.Address != nil {
		if raw := strings.TrimSpace(recipient.Address["email"]); raw != "" {
			if addrs := splitAddresses(raw); len(addrs) > 0 {
				return addrs
			}
		}
	}

	if len(c.defaultTo) > 0 {
		out := make([]string, len(c.defaultTo))
		copy(out, c.defaultTo)
		return out
	}

	return nil
}

func (c *Channel) buildSubject(raw string) string {
	subject := strings.TrimSpace(raw)
	if subject == "" {
		subject = defaultSubject
	}
	if c.subjectPrefix != "" {
		return c.subjectPrefix + " " + subject
	}
	return subject
}

func renderSafeHTML(subject, body string) string {
	escapedSubject := html.EscapeString(subject)
	escapedBody := strings.ReplaceAll(html.EscapeString(body), "\n", "<br>")
	return "<!DOCTYPE html><html><body><h2>" + escapedSubject + "</h2><p>" + escapedBody + "</p></body></html>"
}

func splitAddresses(raw string) []string {
	parts := strings.Split(raw, ",")
	return cleanAddresses(parts)
}

func cleanAddresses(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, addr := range in {
		if trimmed := strings.TrimSpace(addr); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
