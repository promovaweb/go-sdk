package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	netmail "net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// ErrMissingSMTPHost is returned when SMTPConfig.Host is empty.
var ErrMissingSMTPHost = errors.New("mail: missing SMTP host")

// SMTPConfig holds connection and authentication settings for SMTPMailer.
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

// DialAndSendFunc is the transport function used by SMTPMailer to deliver a
// raw MIME payload. It can be injected in tests to avoid network connections.
type DialAndSendFunc func(ctx context.Context, addr string, auth smtp.Auth, from string, to []string, raw []byte) error

// SMTPMailer implements Mailer over SMTP using net/smtp.
type SMTPMailer struct {
	config      SMTPConfig
	dialAndSend DialAndSendFunc
}

// NewSMTPMailer creates a new SMTPMailer from cfg. If cfg.Port is 0, it
// defaults to 587.
func NewSMTPMailer(cfg SMTPConfig) (*SMTPMailer, error) {
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, ErrMissingSMTPHost
	}
	if cfg.Port == 0 {
		cfg.Port = 587
	}

	m := &SMTPMailer{
		config: cfg,
	}
	m.dialAndSend = m.defaultDialAndSend
	return m, nil
}

// WithDialAndSend replaces the underlying SMTP delivery function.
// This is primarily useful for offline unit tests.
func (m *SMTPMailer) WithDialAndSend(fn DialAndSendFunc) *SMTPMailer {
	if fn != nil {
		m.dialAndSend = fn
	}
	return m
}

// Send builds the MIME payload for msg and delivers it via the configured SMTP
// transport.
func (m *SMTPMailer) Send(ctx context.Context, msg Message) (Result, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
	}

	msgID := ""
	for k, v := range msg.Headers {
		if strings.EqualFold(k, "Message-ID") {
			msgID = v
			break
		}
	}
	if msgID == "" {
		msgID = generateMessageID(msg.From)
		msg = msg.Clone()
		if msg.Headers == nil {
			msg.Headers = make(map[string]string, 1)
		}
		msg.Headers["Message-ID"] = msgID
	}

	raw, err := BuildMIME(msg)
	if err != nil {
		return Result{}, err
	}

	fromParsed, err := netmail.ParseAddress(msg.From)
	if err != nil {
		return Result{}, fmt.Errorf("%w: from %q: %v", ErrInvalidAddress, msg.From, err)
	}
	recipients, err := msg.AllRecipients()
	if err != nil {
		return Result{}, err
	}

	var auth smtp.Auth
	if m.config.Username != "" {
		auth = smtp.PlainAuth(m.config.Identity, m.config.Username, m.config.Password, m.config.Host)
	}

	addr := net.JoinHostPort(m.config.Host, strconv.Itoa(m.config.Port))
	if err := m.dialAndSend(ctx, addr, auth, fromParsed.Address, recipients, raw); err != nil {
		return Result{}, err
	}

	return Result{
		MessageID:  msgID,
		AcceptedAt: time.Now().UTC(),
	}, nil
}

func (m *SMTPMailer) defaultDialAndSend(ctx context.Context, addr string, auth smtp.Auth, from string, to []string, raw []byte) error {
	if ctx == nil {
		ctx = context.Background()
	}

	dialer := &net.Dialer{Timeout: m.config.DialTimeout}
	var (
		conn net.Conn
		err  error
	)

	tlsCfg := m.config.TLSConfig
	if tlsCfg == nil {
		tlsCfg = &tls.Config{ServerName: m.config.Host, MinVersion: tls.VersionTLS12}
	}

	if m.config.UseTLS {
		tlsDialer := &tls.Dialer{NetDialer: dialer, Config: tlsCfg}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return err
	}

	client, err := smtp.NewClient(conn, m.config.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()

	if !m.config.UseTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsCfg); err != nil {
				return err
			}
		}
	}

	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}

	if err := client.Mail(from); err != nil {
		return err
	}
	for _, rcpt := range to {
		if err := client.Rcpt(rcpt); err != nil {
			return err
		}
	}

	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		_ = w.Close()
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}

	return client.Quit()
}
