// Package mail provides a pure standard library abstraction for sending
// transactional emails, building RFC-compliant MIME payloads, rendering text
// and HTML templates, and testing email flows offline.
package mail

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	netmail "net/mail"
	"slices"
	"strings"
	"time"
)

var (
	// ErrMissingFrom is returned when a message has no sender address.
	ErrMissingFrom = errors.New("mail: missing sender address")
	// ErrMissingRecipients is returned when a message has no To, CC, or BCC recipients.
	ErrMissingRecipients = errors.New("mail: at least one recipient is required")
	// ErrMissingSubject is returned when a message has an empty subject.
	ErrMissingSubject = errors.New("mail: missing subject")
	// ErrMissingBody is returned when both Text and HTML bodies are empty.
	ErrMissingBody = errors.New("mail: at least one of text or html body is required")
	// ErrHeaderInjection is returned when a header field contains CR or LF characters.
	ErrHeaderInjection = errors.New("mail: header injection detected")
	// ErrInvalidAddress is returned when an email address cannot be parsed.
	ErrInvalidAddress = errors.New("mail: invalid email address")
	// ErrInvalidAttachment is returned when an attachment is missing a filename.
	ErrInvalidAttachment = errors.New("mail: invalid attachment")
	// ErrInvalidHeader is returned when a custom header has an empty name.
	ErrInvalidHeader = errors.New("mail: invalid header name")
)

// Attachment represents a file attached to an email message.
type Attachment struct {
	Filename    string
	ContentType string
	Content     []byte
}

// Message represents a transactional email message.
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

// Result contains metadata returned by a Mailer after accepting a message.
type Result struct {
	MessageID  string
	AcceptedAt time.Time
}

// Mailer sends transactional email messages.
type Mailer interface {
	Send(ctx context.Context, msg Message) (Result, error)
}

// Validate checks that the message has valid sender, recipients, subject,
// body, headers, and attachments, and rejects any CRLF header injection.
func (m Message) Validate() error {
	if hasCRLF(m.From) || hasCRLF(m.ReplyTo) || hasCRLF(m.Subject) {
		return ErrHeaderInjection
	}

	if strings.TrimSpace(m.From) == "" {
		return ErrMissingFrom
	}
	if _, err := netmail.ParseAddress(m.From); err != nil {
		return fmt.Errorf("%w: from %q: %v", ErrInvalidAddress, m.From, err)
	}

	if len(m.To)+len(m.CC)+len(m.BCC) == 0 {
		return ErrMissingRecipients
	}

	for _, list := range [][]string{m.To, m.CC, m.BCC} {
		for _, addr := range list {
			if hasCRLF(addr) {
				return ErrHeaderInjection
			}
			if strings.TrimSpace(addr) == "" {
				return fmt.Errorf("%w: empty recipient", ErrInvalidAddress)
			}
			if _, err := netmail.ParseAddress(addr); err != nil {
				return fmt.Errorf("%w: %q: %v", ErrInvalidAddress, addr, err)
			}
		}
	}

	if m.ReplyTo != "" {
		if _, err := netmail.ParseAddress(m.ReplyTo); err != nil {
			return fmt.Errorf("%w: reply-to %q: %v", ErrInvalidAddress, m.ReplyTo, err)
		}
	}

	if strings.TrimSpace(m.Subject) == "" {
		return ErrMissingSubject
	}

	if m.Text == "" && m.HTML == "" {
		return ErrMissingBody
	}

	for k, v := range m.Headers {
		if hasCRLF(k) || hasCRLF(v) {
			return ErrHeaderInjection
		}
		if strings.TrimSpace(k) == "" {
			return ErrInvalidHeader
		}
	}

	for _, att := range m.Attachments {
		if hasCRLF(att.Filename) || hasCRLF(att.ContentType) {
			return ErrHeaderInjection
		}
		if strings.TrimSpace(att.Filename) == "" {
			return ErrInvalidAttachment
		}
	}

	return nil
}

// Clone returns a deep copy of the message, isolating slices, headers, and
// attachment byte slices from external mutation.
func (m Message) Clone() Message {
	cp := m
	cp.To = slices.Clone(m.To)
	cp.CC = slices.Clone(m.CC)
	cp.BCC = slices.Clone(m.BCC)
	cp.Headers = maps.Clone(m.Headers)
	if m.Attachments != nil {
		cp.Attachments = make([]Attachment, len(m.Attachments))
		for i, att := range m.Attachments {
			cp.Attachments[i] = Attachment{
				Filename:    att.Filename,
				ContentType: att.ContentType,
				Content:     slices.Clone(att.Content),
			}
		}
	}
	return cp
}

// AllRecipients returns all parsed email addresses from To, CC, and BCC.
func (m Message) AllRecipients() ([]string, error) {
	total := len(m.To) + len(m.CC) + len(m.BCC)
	out := make([]string, 0, total)
	for _, list := range [][]string{m.To, m.CC, m.BCC} {
		for _, raw := range list {
			parsed, err := netmail.ParseAddress(raw)
			if err != nil {
				return nil, fmt.Errorf("%w: %q: %v", ErrInvalidAddress, raw, err)
			}
			out = append(out, parsed.Address)
		}
	}
	return out, nil
}

func hasCRLF(s string) bool {
	return strings.ContainsAny(s, "\r\n")
}

func generateMessageID(from string) string {
	domain := "localhost"
	if parsed, err := netmail.ParseAddress(from); err == nil {
		if _, d, ok := strings.Cut(parsed.Address, "@"); ok && d != "" {
			domain = d
		}
	}
	var b [12]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("<%d.%s@%s>", time.Now().UTC().UnixNano(), hex.EncodeToString(b[:]), domain)
}
