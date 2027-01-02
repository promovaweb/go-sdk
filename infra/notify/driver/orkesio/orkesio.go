package notifyorkesio

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/infra/notify"
)

const defaultChannelName = "orkesio"

var (
	// ErrNilClient é retornado quando Config.Client não é informado.
	ErrNilClient = errors.New("notifyorkesio: client is required")

	// ErrMissingRecipient é retornado quando nenhum número ou identificador de
	// destinatário está disponível na notificação, no Recipient ou em DefaultNumber.
	ErrMissingRecipient = errors.New("notifyorkesio: missing recipient phone/number")
)

// Config configura o canal de notificações da Orkesio.
type Config struct {
	// Client é o cliente HTTP da Orkesio já configurado com base URL (*.orkesio.dev),
	// token e inboxid. Obrigatório.
	Client *orkesio.Client

	// DefaultNumber é o número de telefone (ou chat_id) padrão utilizado quando
	// a notificação e o Recipient não informam um destinatário específico.
	DefaultNumber string

	// Name define o nome do canal registrado no notify.Router.
	// Quando vazio, assume "orkesio".
	Name string
}

// Channel implementa [notify.Channel] enviando notificações através da API da Orkesio.
type Channel struct {
	client        *orkesio.Client
	defaultNumber string
	name          string
}

var _ notify.Channel = (*Channel)(nil)

// New cria um novo [Channel] da Orkesio a partir de cfg.
func New(cfg Config) (*Channel, error) {
	if cfg.Client == nil {
		return nil, ErrNilClient
	}

	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = defaultChannelName
	}

	return &Channel{
		client:        cfg.Client,
		defaultNumber: strings.TrimSpace(cfg.DefaultNumber),
		name:          name,
	}, nil
}

// Name retorna o nome do canal.
func (c *Channel) Name() string {
	return c.name
}

// Send formata a notificação (severidade, título e corpo) e a envia via API da
// Orkesio para o destinatário resolvido.
//
// Ordem de resolução do destinatário:
//  1. n.Metadata["phone"]
//  2. n.Metadata["number"]
//  3. recipient.Phone
//  4. recipient.Address[c.Name()], recipient.Address["orkesio"] ou recipient.Address["whatsapp"]
//  5. Config.DefaultNumber
func (c *Channel) Send(ctx context.Context, recipient notify.Recipient, n notify.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	target := c.resolveTarget(recipient, n)
	if target == "" {
		return ErrMissingRecipient
	}

	text := formatNotification(n)
	if text == "" {
		return fmt.Errorf("%w: empty notification content", notify.ErrInvalidNotification)
	}

	params := orkesio.SendMessageParams{
		To:          target,
		Type:        "text",
		Text:        text,
		TrackSource: c.name,
		TrackID:     strings.TrimSpace(n.ID),
	}

	if _, _, err := c.client.Messages.Send(ctx, params); err != nil {
		return sanitizeError(err)
	}

	return nil
}

func (c *Channel) resolveTarget(recipient notify.Recipient, n notify.Notification) string {
	if n.Metadata != nil {
		if v := strings.TrimSpace(n.Metadata["phone"]); v != "" {
			return v
		}
		if v := strings.TrimSpace(n.Metadata["number"]); v != "" {
			return v
		}
	}
	if v := strings.TrimSpace(recipient.Phone); v != "" {
		return v
	}
	if recipient.Address != nil {
		for _, key := range []string{c.name, defaultChannelName, "whatsapp"} {
			if v := strings.TrimSpace(recipient.Address[key]); v != "" {
				return v
			}
		}
	}
	return c.defaultNumber
}

func formatNotification(n notify.Notification) string {
	severity := resolveSeverity(n)
	subject := strings.TrimSpace(n.Subject)
	body := strings.TrimSpace(n.Body)

	var header string
	switch {
	case severity != "" && subject != "":
		header = fmt.Sprintf("[%s] %s", strings.ToUpper(severity), subject)
	case subject != "":
		header = subject
	case severity != "":
		header = fmt.Sprintf("[%s]", strings.ToUpper(severity))
	}

	switch {
	case header != "" && body != "":
		return header + "\n\n" + body
	case header != "":
		return header
	default:
		return body
	}
}

func resolveSeverity(n notify.Notification) string {
	if s := strings.TrimSpace(string(n.Severity)); s != "" {
		return s
	}
	return strings.TrimSpace(string(n.Level))
}

func sanitizeError(err error) error {
	var apiErr *orkesio.APIError
	if errors.As(err, &apiErr) {
		if apiErr.Code != "" {
			return fmt.Errorf("notifyorkesio: orkesio api error (status %d, code %s)", apiErr.StatusCode, apiErr.Code)
		}
		return fmt.Errorf("notifyorkesio: orkesio api error (status %d)", apiErr.StatusCode)
	}
	return fmt.Errorf("notifyorkesio: send failed: %w", err)
}
