package mail

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"slices"
	"strings"
	"time"
)

// BuildMIME validates msg and encodes it as an RFC 5322 / MIME byte slice.
// It supports plain text, HTML, multipart/alternative (text + HTML), and
// multipart/mixed with base64-encoded attachments.
func BuildMIME(msg Message) ([]byte, error) {
	if err := msg.Validate(); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	writeHeader := func(key, value string) {
		fmt.Fprintf(&buf, "%s: %s\r\n", key, value)
	}

	writeHeader("From", msg.From)
	if len(msg.To) > 0 {
		writeHeader("To", strings.Join(msg.To, ", "))
	}
	if len(msg.CC) > 0 {
		writeHeader("Cc", strings.Join(msg.CC, ", "))
	}
	if msg.ReplyTo != "" {
		writeHeader("Reply-To", msg.ReplyTo)
	}
	writeHeader("Subject", mime.QEncoding.Encode("utf-8", msg.Subject))
	writeHeader("Date", time.Now().UTC().Format(time.RFC1123Z))

	hasMessageID := false
	if len(msg.Headers) > 0 {
		keys := make([]string, 0, len(msg.Headers))
		for k := range msg.Headers {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			if strings.EqualFold(k, "Bcc") {
				continue
			}
			if strings.EqualFold(k, "Message-ID") {
				hasMessageID = true
			}
			writeHeader(k, msg.Headers[k])
		}
	}
	if !hasMessageID {
		writeHeader("Message-ID", generateMessageID(msg.From))
	}
	writeHeader("MIME-Version", "1.0")

	if len(msg.Attachments) > 0 {
		mixed := multipart.NewWriter(&buf)
		writeHeader("Content-Type", fmt.Sprintf("multipart/mixed; boundary=%q", mixed.Boundary()))
		buf.WriteString("\r\n")

		if err := writeBodyPart(mixed, msg.Text, msg.HTML); err != nil {
			return nil, err
		}

		for _, att := range msg.Attachments {
			if err := writeAttachmentPart(mixed, att); err != nil {
				return nil, err
			}
		}

		if err := mixed.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}

	switch {
	case msg.Text != "" && msg.HTML != "":
		alt := multipart.NewWriter(&buf)
		writeHeader("Content-Type", fmt.Sprintf("multipart/alternative; boundary=%q", alt.Boundary()))
		buf.WriteString("\r\n")

		if err := writeQPPart(alt, "text/plain; charset=utf-8", msg.Text); err != nil {
			return nil, err
		}
		if err := writeQPPart(alt, "text/html; charset=utf-8", msg.HTML); err != nil {
			return nil, err
		}
		if err := alt.Close(); err != nil {
			return nil, err
		}
	case msg.HTML != "":
		writeHeader("Content-Type", "text/html; charset=utf-8")
		writeHeader("Content-Transfer-Encoding", "quoted-printable")
		buf.WriteString("\r\n")
		if err := writeQuotedPrintable(&buf, msg.HTML); err != nil {
			return nil, err
		}
	default:
		writeHeader("Content-Type", "text/plain; charset=utf-8")
		writeHeader("Content-Transfer-Encoding", "quoted-printable")
		buf.WriteString("\r\n")
		if err := writeQuotedPrintable(&buf, msg.Text); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}

func writeBodyPart(mixed *multipart.Writer, textBody, htmlBody string) error {
	switch {
	case textBody != "" && htmlBody != "":
		var altBuf bytes.Buffer
		alt := multipart.NewWriter(&altBuf)
		if err := writeQPPart(alt, "text/plain; charset=utf-8", textBody); err != nil {
			return err
		}
		if err := writeQPPart(alt, "text/html; charset=utf-8", htmlBody); err != nil {
			return err
		}
		if err := alt.Close(); err != nil {
			return err
		}

		h := make(textproto.MIMEHeader)
		h.Set("Content-Type", fmt.Sprintf("multipart/alternative; boundary=%q", alt.Boundary()))
		part, err := mixed.CreatePart(h)
		if err != nil {
			return err
		}
		_, err = part.Write(altBuf.Bytes())
		return err
	case htmlBody != "":
		return writeQPPart(mixed, "text/html; charset=utf-8", htmlBody)
	default:
		return writeQPPart(mixed, "text/plain; charset=utf-8", textBody)
	}
}

func writeQPPart(w *multipart.Writer, contentType, body string) error {
	h := make(textproto.MIMEHeader)
	h.Set("Content-Type", contentType)
	h.Set("Content-Transfer-Encoding", "quoted-printable")
	part, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	return writeQuotedPrintable(part, body)
}

func writeQuotedPrintable(w interface{ Write([]byte) (int, error) }, body string) error {
	qp := quotedprintable.NewWriter(w)
	if _, err := qp.Write([]byte(body)); err != nil {
		return err
	}
	return qp.Close()
}

func writeAttachmentPart(w *multipart.Writer, att Attachment) error {
	ct := strings.TrimSpace(att.ContentType)
	if ct == "" {
		ct = "application/octet-stream"
	}

	h := make(textproto.MIMEHeader)
	h.Set("Content-Type", ct)
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": att.Filename}))
	h.Set("Content-Transfer-Encoding", "base64")

	part, err := w.CreatePart(h)
	if err != nil {
		return err
	}

	encoded := base64.StdEncoding.EncodeToString(att.Content)
	for i := 0; i < len(encoded); i += 76 {
		end := min(i+76, len(encoded))
		if _, err := part.Write([]byte(encoded[i:end] + "\r\n")); err != nil {
			return err
		}
	}
	return nil
}
