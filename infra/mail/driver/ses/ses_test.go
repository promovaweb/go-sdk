package ses_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/mail"
	"github.com/promovaweb/go-sdk/infra/mail/driver/ses"
)

func TestNewConfigValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     ses.Config
		opts    []ses.Option
		wantErr error
	}{
		{
			name:    "missing region",
			cfg:     ses.Config{AccessKeyID: "AKIA_TEST", SecretAccessKey: "SECRET_TEST"},
			wantErr: ses.ErrMissingRegion,
		},
		{
			name:    "missing access key id",
			cfg:     ses.Config{Region: "us-east-1", SecretAccessKey: "SECRET_TEST"},
			wantErr: ses.ErrMissingAccessKeyID,
		},
		{
			name:    "missing secret access key",
			cfg:     ses.Config{Region: "us-east-1", AccessKeyID: "AKIA_TEST"},
			wantErr: ses.ErrMissingSecretAccessKey,
		},
		{
			name: "invalid endpoint",
			cfg: ses.Config{
				Region:          "us-east-1",
				AccessKeyID:     "AKIA_TEST",
				SecretAccessKey: "SECRET_TEST",
				Endpoint:        "ftp://invalid.local",
			},
			wantErr: ses.ErrInvalidEndpoint,
		},
		{
			name: "invalid endpoint via option",
			cfg: ses.Config{
				Region:          "us-east-1",
				AccessKeyID:     "AKIA_TEST",
				SecretAccessKey: "SECRET_TEST",
			},
			opts:    []ses.Option{ses.WithEndpoint("://bad")},
			wantErr: ses.ErrInvalidEndpoint,
		},
		{
			name: "valid minimal config",
			cfg: ses.Config{
				Region:          "sa-east-1",
				AccessKeyID:     "AKIA_TEST",
				SecretAccessKey: "SECRET_TEST",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m, err := ses.New(tc.cfg, tc.opts...)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("New() error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("New() unexpected error = %v", err)
			}
			if m == nil {
				t.Fatal("New() returned nil Mailer")
			}
		})
	}
}

func TestSendSimpleAndSigV4Headers(t *testing.T) {
	t.Parallel()

	fixedTime := time.Date(2027, 1, 15, 10, 30, 0, 0, time.UTC)

	var gotMethod, gotPath string
	var gotAuth, gotAmzDate, gotPayloadHash, gotSecToken string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotAmzDate = r.Header.Get("X-Amz-Date")
		gotPayloadHash = r.Header.Get("X-Amz-Content-Sha256")
		gotSecToken = r.Header.Get("X-Amz-Security-Token")

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Errorf("unmarshal body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"MessageId":"0100018f-simple-123"}`))
	}))
	defer srv.Close()

	mailer, err := ses.New(
		ses.Config{
			Region:               "us-east-1",
			AccessKeyID:          "AKIAEXAMPLE123",
			SecretAccessKey:      "SECRETEXAMPLE456",
			SessionToken:         "SESSIONTOKEN789",
			Endpoint:             srv.URL,
			ConfigurationSetName: "transactional-set",
			DefaultFrom:          "Acme <noreply@acme.com>",
			HTTPClient:           srv.Client(),
		},
		ses.WithClock(func() time.Time { return fixedTime }),
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	res, err := mailer.Send(context.Background(), mail.Message{
		To:      []string{"ana@acme.com"},
		CC:      []string{"cc@acme.com"},
		BCC:     []string{"bcc@acme.com"},
		ReplyTo: "suporte@acme.com",
		Subject: "Bem-vinda",
		Text:    "Texto simples",
		HTML:    "<p>Texto HTML</p>",
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	if res.MessageID != "0100018f-simple-123" {
		t.Errorf("MessageID = %q, want %q", res.MessageID, "0100018f-simple-123")
	}
	if !res.AcceptedAt.Equal(fixedTime) {
		t.Errorf("AcceptedAt = %v, want %v", res.AcceptedAt, fixedTime)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/v2/email/outbound-emails" {
		t.Errorf("path = %q, want /v2/email/outbound-emails", gotPath)
	}
	if gotAmzDate != "20270115T103000Z" {
		t.Errorf("X-Amz-Date = %q, want 20270115T103000Z", gotAmzDate)
	}
	if len(gotPayloadHash) != 64 {
		t.Errorf("X-Amz-Content-Sha256 = %q, want 64-char sha256 hex", gotPayloadHash)
	}
	if gotSecToken != "SESSIONTOKEN789" {
		t.Errorf("X-Amz-Security-Token = %q, want SESSIONTOKEN789", gotSecToken)
	}
	if !strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=AKIAEXAMPLE123/20270115/us-east-1/ses/aws4_request, ") {
		t.Errorf("Authorization = %q, missing expected SigV4 prefix", gotAuth)
	}
	if !strings.Contains(gotAuth, "x-amz-security-token") {
		t.Errorf("Authorization = %q, expected x-amz-security-token in SignedHeaders", gotAuth)
	}
	if !strings.Contains(gotAuth, "Signature=") {
		t.Errorf("Authorization = %q, missing Signature", gotAuth)
	}

	if gotBody["FromEmailAddress"] != "Acme <noreply@acme.com>" {
		t.Errorf("FromEmailAddress = %v, want DefaultFrom", gotBody["FromEmailAddress"])
	}
	if gotBody["ConfigurationSetName"] != "transactional-set" {
		t.Errorf("ConfigurationSetName = %v, want transactional-set", gotBody["ConfigurationSetName"])
	}

	content, ok := gotBody["Content"].(map[string]any)
	if !ok || content["Simple"] == nil {
		t.Fatalf("expected Content.Simple payload, got %#v", gotBody["Content"])
	}
	if content["Raw"] != nil {
		t.Errorf("expected Content.Raw to be omitted for simple message")
	}
}

func TestSendRawMIMEWithAttachmentsAndHeaders(t *testing.T) {
	t.Parallel()

	var gotRawData string
	var gotDest map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Destination map[string]any `json:"Destination"`
			Content     struct {
				Simple any `json:"Simple"`
				Raw    *struct {
					Data string `json:"Data"`
				} `json:"Raw"`
			} `json:"Content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		if payload.Content.Simple != nil {
			t.Errorf("expected Content.Simple to be nil when attachments/headers are present")
		}
		if payload.Content.Raw == nil {
			t.Fatalf("expected Content.Raw to be populated")
		}
		gotDest = payload.Destination
		gotRawData = payload.Content.Raw.Data

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"MessageId":"0100018f-raw-456"}`))
	}))
	defer srv.Close()

	mailer, err := ses.New(ses.Config{
		Region:          "us-east-1",
		AccessKeyID:     "AKIA_RAW",
		SecretAccessKey: "SECRET_RAW",
		Endpoint:        srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	res, err := mailer.Send(context.Background(), mail.Message{
		From:    "billing@acme.com",
		To:      []string{"cliente@acme.com"},
		Subject: "Fatura",
		Text:    "Segue fatura em anexo.",
		Headers: map[string]string{
			"X-Invoice-ID": "inv-2027-01",
		},
		Attachments: []mail.Attachment{
			{
				Filename:    "fatura.txt",
				ContentType: "text/plain",
				Content:     []byte("conteudo-da-fatura"),
			},
		},
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if res.MessageID != "0100018f-raw-456" {
		t.Errorf("MessageID = %q, want 0100018f-raw-456", res.MessageID)
	}
	if gotDest == nil {
		t.Fatalf("expected Destination to be sent")
	}

	decoded, err := base64.StdEncoding.DecodeString(gotRawData)
	if err != nil {
		t.Fatalf("decode raw MIME base64: %v", err)
	}
	mimeStr := string(decoded)
	if !strings.Contains(mimeStr, "X-Invoice-ID: inv-2027-01") {
		t.Errorf("raw MIME missing custom header: %s", mimeStr)
	}
	if !strings.Contains(mimeStr, "fatura.txt") {
		t.Errorf("raw MIME missing attachment filename: %s", mimeStr)
	}
}

func TestSendAPIErrorRedactsCredentials(t *testing.T) {
	t.Parallel()

	accessKey := "AKIA_SUPER_SECRET_ID"
	secretKey := "SECRET_SUPER_VALUE_999"
	sessionToken := "SESSION_SUPER_TOKEN_777"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Amzn-Errortype", "MessageRejected:http://internal.amazon.com/coral/com.amazonaws.ses/")
		w.Header().Set("X-Amzn-Requestid", "req-abc-123")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"message":"rejected for %s with %s and %s"}`, accessKey, secretKey, sessionToken)
	}))
	defer srv.Close()

	mailer, err := ses.New(ses.Config{
		Region:          "us-east-1",
		AccessKeyID:     accessKey,
		SecretAccessKey: secretKey,
		SessionToken:    sessionToken,
		Endpoint:        srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = mailer.Send(context.Background(), mail.Message{
		From:    "noreply@acme.com",
		To:      []string{"user@acme.com"},
		Subject: "Teste",
		Text:    "Corpo",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *ses.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *ses.APIError, got %T: %v", err, err)
	}

	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
	}
	if apiErr.Code != "MessageRejected" {
		t.Errorf("Code = %q, want MessageRejected", apiErr.Code)
	}
	if apiErr.RequestID != "req-abc-123" {
		t.Errorf("RequestID = %q, want req-abc-123", apiErr.RequestID)
	}

	for _, leaked := range []string{accessKey, secretKey, sessionToken} {
		if strings.Contains(apiErr.Error(), leaked) || strings.Contains(apiErr.Message, leaked) || strings.Contains(apiErr.Body, leaked) {
			t.Errorf("credential %q leaked in APIError: %#v", leaked, apiErr)
		}
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		t.Errorf("expected [REDACTED] in APIError.Message, got %q", apiErr.Message)
	}
}

func TestSendConcurrentRace(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"MessageId":"0100018f-race"}`))
	}))
	defer srv.Close()

	mailer, err := ses.New(ses.Config{
		Region:          "us-east-1",
		AccessKeyID:     "AKIA_RACE",
		SecretAccessKey: "SECRET_RACE",
		Endpoint:        srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_, err := mailer.Send(context.Background(), mail.Message{
				From:    "noreply@acme.com",
				To:      []string{fmt.Sprintf("user%d@acme.com", id)},
				Subject: fmt.Sprintf("Assunto %d", id),
				Text:    "Mensagem concorrente",
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent Send() error = %v", err)
	}
}
