package mail

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	netmail "net/mail"
	"net/smtp"
	"strings"
	"sync"
	"testing"
)

func validMessage() Message {
	return Message{
		From:    "No Reply <noreply@acme.com>",
		To:      []string{"Ana <ana@acme.com>"},
		Subject: "Welcome to Acme",
		Text:    "Hello Ana, welcome aboard!",
	}
}

func TestMessageValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Message)
		wantErr error
	}{
		{
			name:    "valid plain text",
			mutate:  func(m *Message) {},
			wantErr: nil,
		},
		{
			name:    "missing from",
			mutate:  func(m *Message) { m.From = "" },
			wantErr: ErrMissingFrom,
		},
		{
			name:    "invalid from address",
			mutate:  func(m *Message) { m.From = "not-an-email" },
			wantErr: ErrInvalidAddress,
		},
		{
			name:    "missing recipients",
			mutate:  func(m *Message) { m.To = nil },
			wantErr: ErrMissingRecipients,
		},
		{
			name: "valid with only BCC",
			mutate: func(m *Message) {
				m.To = nil
				m.BCC = []string{"audit@acme.com"}
			},
			wantErr: nil,
		},
		{
			name:    "invalid recipient",
			mutate:  func(m *Message) { m.CC = []string{"bad-address"} },
			wantErr: ErrInvalidAddress,
		},
		{
			name:    "invalid reply-to",
			mutate:  func(m *Message) { m.ReplyTo = "bad-reply" },
			wantErr: ErrInvalidAddress,
		},
		{
			name:    "missing subject",
			mutate:  func(m *Message) { m.Subject = "   " },
			wantErr: ErrMissingSubject,
		},
		{
			name:    "missing body",
			mutate:  func(m *Message) { m.Text = ""; m.HTML = "" },
			wantErr: ErrMissingBody,
		},
		{
			name:    "header injection in subject",
			mutate:  func(m *Message) { m.Subject = "Hello\r\nBcc: evil@attacker.com" },
			wantErr: ErrHeaderInjection,
		},
		{
			name:    "header injection in from",
			mutate:  func(m *Message) { m.From = "a@b.com\nX-Evil: 1" },
			wantErr: ErrHeaderInjection,
		},
		{
			name:    "header injection in recipient",
			mutate:  func(m *Message) { m.To = []string{"ana@acme.com\r\nBcc: x@y.com"} },
			wantErr: ErrHeaderInjection,
		},
		{
			name:    "header injection in custom header value",
			mutate:  func(m *Message) { m.Headers = map[string]string{"X-Test": "ok\r\nEvil: yes"} },
			wantErr: ErrHeaderInjection,
		},
		{
			name:    "header injection in attachment filename",
			mutate:  func(m *Message) { m.Attachments = []Attachment{{Filename: "a.pdf\r\nX: 1"}} },
			wantErr: ErrHeaderInjection,
		},
		{
			name:    "empty attachment filename",
			mutate:  func(m *Message) { m.Attachments = []Attachment{{Filename: "  ", Content: []byte("x")}} },
			wantErr: ErrInvalidAttachment,
		},
		{
			name:    "empty custom header key",
			mutate:  func(m *Message) { m.Headers = map[string]string{"": "val"} },
			wantErr: ErrInvalidHeader,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := validMessage()
			tc.mutate(&msg)
			err := msg.Validate()
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestBuildMIMEPlain(t *testing.T) {
	msg := validMessage()
	msg.ReplyTo = "support@acme.com"
	msg.Headers = map[string]string{
		"X-Trace-ID": "trc_123",
		"Bcc":        "should-not-appear@acme.com",
	}

	raw, err := BuildMIME(msg)
	if err != nil {
		t.Fatalf("BuildMIME failed: %v", err)
	}

	parsed, err := netmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("net/mail.ReadMessage failed: %v", err)
	}

	if got := parsed.Header.Get("X-Trace-ID"); got != "trc_123" {
		t.Fatalf("expected X-Trace-ID=trc_123, got %q", got)
	}
	if got := parsed.Header.Get("Bcc"); got != "" {
		t.Fatalf("Bcc header must not be emitted, got %q", got)
	}
	if got := parsed.Header.Get("Reply-To"); got != "support@acme.com" {
		t.Fatalf("expected Reply-To=support@acme.com, got %q", got)
	}
	if !strings.HasPrefix(parsed.Header.Get("Content-Type"), "text/plain") {
		t.Fatalf("expected text/plain, got %q", parsed.Header.Get("Content-Type"))
	}

	bodyBytes, err := io.ReadAll(quotedprintable.NewReader(parsed.Body))
	if err != nil {
		t.Fatalf("read body failed: %v", err)
	}
	if string(bodyBytes) != msg.Text {
		t.Fatalf("expected body %q, got %q", msg.Text, string(bodyBytes))
	}
}

func TestBuildMIMEAlternative(t *testing.T) {
	msg := validMessage()
	msg.HTML = "<h1>Hello Ana</h1><p>Welcome aboard!</p>"

	raw, err := BuildMIME(msg)
	if err != nil {
		t.Fatalf("BuildMIME failed: %v", err)
	}

	parsed, err := netmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}

	mediaType, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("ParseMediaType failed: %v", err)
	}
	if mediaType != "multipart/alternative" {
		t.Fatalf("expected multipart/alternative, got %q", mediaType)
	}

	mr := multipart.NewReader(parsed.Body, params["boundary"])
	var parts []string
	for {
		p, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("NextPart failed: %v", err)
		}
		b, err := io.ReadAll(quotedprintable.NewReader(p))
		if err != nil {
			t.Fatalf("read part failed: %v", err)
		}
		parts = append(parts, p.Header.Get("Content-Type")+"|"+string(b))
	}

	if len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %d", len(parts))
	}
	if !strings.HasPrefix(parts[0], "text/plain") || !strings.Contains(parts[0], msg.Text) {
		t.Fatalf("unexpected text part: %q", parts[0])
	}
	if !strings.HasPrefix(parts[1], "text/html") || !strings.Contains(parts[1], msg.HTML) {
		t.Fatalf("unexpected html part: %q", parts[1])
	}
}

func TestBuildMIMEAttachments(t *testing.T) {
	payload := []byte("invoice-pdf-binary-content-0123456789")
	msg := validMessage()
	msg.HTML = "<p>See attached invoice.</p>"
	msg.Attachments = []Attachment{
		{
			Filename:    "invoice.pdf",
			ContentType: "application/pdf",
			Content:     payload,
		},
	}

	raw, err := BuildMIME(msg)
	if err != nil {
		t.Fatalf("BuildMIME failed: %v", err)
	}

	parsed, err := netmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}

	mediaType, params, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("ParseMediaType failed: %v", err)
	}
	if mediaType != "multipart/mixed" {
		t.Fatalf("expected multipart/mixed, got %q", mediaType)
	}

	mr := multipart.NewReader(parsed.Body, params["boundary"])

	bodyPart, err := mr.NextPart()
	if err != nil {
		t.Fatalf("NextPart(body) failed: %v", err)
	}
	if !strings.HasPrefix(bodyPart.Header.Get("Content-Type"), "multipart/alternative") {
		t.Fatalf("expected nested multipart/alternative, got %q", bodyPart.Header.Get("Content-Type"))
	}

	attPart, err := mr.NextPart()
	if err != nil {
		t.Fatalf("NextPart(attachment) failed: %v", err)
	}
	if attPart.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("expected application/pdf, got %q", attPart.Header.Get("Content-Type"))
	}
	if !strings.Contains(attPart.Header.Get("Content-Disposition"), "invoice.pdf") {
		t.Fatalf("expected filename invoice.pdf, got %q", attPart.Header.Get("Content-Disposition"))
	}

	encoded, err := io.ReadAll(attPart)
	if err != nil {
		t.Fatalf("read attachment failed: %v", err)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(encoded), "\r\n", ""))
	if err != nil {
		t.Fatalf("base64 decode failed: %v", err)
	}
	if !bytes.Equal(decoded, payload) {
		t.Fatalf("attachment content mismatch: got %q, want %q", decoded, payload)
	}
}

func TestMemoryMailerConcurrencyAndError(t *testing.T) {
	mailer := NewMemoryMailer()
	ctx := context.Background()

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(n int) {
			defer wg.Done()
			msg := validMessage()
			msg.Headers = map[string]string{"X-Worker": strings.Repeat("a", n+1)}
			res, err := mailer.Send(ctx, msg)
			if err != nil {
				t.Errorf("Send failed: %v", err)
				return
			}
			if res.MessageID == "" || res.AcceptedAt.IsZero() {
				t.Errorf("expected populated Result, got %+v", res)
			}
		}(i)
	}
	wg.Wait()

	msgs := mailer.Messages()
	if len(msgs) != workers {
		t.Fatalf("expected %d messages, got %d", workers, len(msgs))
	}

	last, ok := mailer.Last()
	if !ok || last.Subject != "Welcome to Acme" {
		t.Fatalf("unexpected Last(): ok=%v msg=%+v", ok, last)
	}

	// Mutating returned clone must not affect internal state.
	msgs[0].To[0] = "mutated@example.com"
	if mailer.Messages()[0].To[0] == "mutated@example.com" {
		t.Fatal("MemoryMailer did not isolate returned messages")
	}

	sentinel := errors.New("smtp unavailable")
	mailer.SetError(sentinel)
	if _, err := mailer.Send(ctx, validMessage()); !errors.Is(err, sentinel) {
		t.Fatalf("expected %v, got %v", sentinel, err)
	}

	mailer.Reset()
	if len(mailer.Messages()) != 0 {
		t.Fatal("expected empty messages after Reset")
	}
	if _, ok := mailer.Last(); ok {
		t.Fatal("expected Last() to return false after Reset")
	}
}

func TestSMTPMailerOfflineTransport(t *testing.T) {
	if _, err := NewSMTPMailer(SMTPConfig{}); !errors.Is(err, ErrMissingSMTPHost) {
		t.Fatalf("expected ErrMissingSMTPHost, got %v", err)
	}

	mailer, err := NewSMTPMailer(SMTPConfig{
		Host:     "smtp.acme.test",
		Username: "apikey",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("NewSMTPMailer failed: %v", err)
	}

	var (
		gotAddr string
		gotAuth smtp.Auth
		gotFrom string
		gotTo   []string
		gotRaw  []byte
	)

	mailer.WithDialAndSend(func(_ context.Context, addr string, auth smtp.Auth, from string, to []string, raw []byte) error {
		gotAddr = addr
		gotAuth = auth
		gotFrom = from
		gotTo = to
		gotRaw = raw
		return nil
	})

	msg := validMessage()
	msg.CC = []string{"Bob <bob@acme.com>"}
	msg.BCC = []string{"audit@acme.com"}

	res, err := mailer.Send(context.Background(), msg)
	if err != nil {
		t.Fatalf("SMTPMailer.Send failed: %v", err)
	}
	if res.MessageID == "" || res.AcceptedAt.IsZero() {
		t.Fatalf("expected populated Result, got %+v", res)
	}
	if gotAddr != "smtp.acme.test:587" {
		t.Fatalf("expected default port 587, got %q", gotAddr)
	}
	if gotAuth == nil {
		t.Fatal("expected non-nil smtp.Auth")
	}
	if gotFrom != "noreply@acme.com" {
		t.Fatalf("expected envelope from noreply@acme.com, got %q", gotFrom)
	}
	if len(gotTo) != 3 || gotTo[0] != "ana@acme.com" || gotTo[1] != "bob@acme.com" || gotTo[2] != "audit@acme.com" {
		t.Fatalf("unexpected envelope recipients: %v", gotTo)
	}
	if !bytes.Contains(gotRaw, []byte(res.MessageID)) {
		t.Fatalf("expected raw MIME to contain Message-ID %q", res.MessageID)
	}
}

func TestTemplateRenderer(t *testing.T) {
	r := NewTemplateRenderer()
	err := r.Register(
		"welcome",
		"Hello {{.Name}}, code: {{.Code}}",
		"<p>Hello <strong>{{.Name}}</strong>, code: {{.Code}}</p>",
	)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	data := map[string]string{
		"Name": "Ana <script>",
		"Code": "4299",
	}

	text, html, err := r.Render("welcome", data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if text != "Hello Ana <script>, code: 4299" {
		t.Fatalf("unexpected text output: %q", text)
	}
	if !strings.Contains(html, "Ana &lt;script&gt;") {
		t.Fatalf("expected html/template escaping, got %q", html)
	}

	msg, err := r.RenderMessage("welcome", data, Message{
		From:    "noreply@acme.com",
		To:      []string{"ana@acme.com"},
		Subject: "Your code",
	})
	if err != nil {
		t.Fatalf("RenderMessage failed: %v", err)
	}
	if msg.Text != text || msg.HTML != html {
		t.Fatalf("RenderMessage did not populate bodies: %+v", msg)
	}

	if _, _, err := r.Render("missing", nil); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("expected ErrTemplateNotFound, got %v", err)
	}
}
