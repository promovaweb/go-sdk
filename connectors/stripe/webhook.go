package stripe

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultWebhookTolerance é a tolerância padrão anti-replay para webhooks.
	DefaultWebhookTolerance = 5 * time.Minute
)

var (
	// ErrInvalidSignature indica que o header Stripe-Signature é inválido ou não corresponde ao segredo.
	ErrInvalidSignature = errors.New("stripe: invalid webhook signature")

	// ErrTimestampExpired indica que o timestamp do webhook está fora da janela de tolerância.
	ErrTimestampExpired = errors.New("stripe: webhook timestamp outside tolerance")
)

// Event representa um evento de webhook enviado pelo Stripe.
type Event struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Created  int64  `json:"created"`
	Livemode bool   `json:"livemode"`
	Data     struct {
		Object json.RawMessage `json:"object"`
	} `json:"data"`
}

// ComputeSignature calcula o HMAC-SHA256 em hexadecimal de "{timestamp}.{payload}".
func ComputeSignature(timestamp int64, payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	mac.Write([]byte("."))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature valida o header Stripe-Signature (t= e todos os v1=)
// em tempo constante com hmac.Equal, aplica a janela anti-replay (padrão 5m
// quando tolerance == 0) e retorna o Event decodificado.
func VerifyWebhookSignature(
	payload []byte,
	sigHeader string,
	secret string,
	tolerance time.Duration,
	now time.Time,
) (Event, error) {
	if strings.TrimSpace(secret) == "" || strings.TrimSpace(sigHeader) == "" {
		return Event{}, ErrInvalidSignature
	}

	var (
		hasTimestamp bool
		timestamp    int64
		v1Sigs       []string
	)

	for _, part := range strings.Split(sigHeader, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		switch k {
		case "t":
			ts, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return Event{}, ErrInvalidSignature
			}
			timestamp = ts
			hasTimestamp = true
		case "v1":
			if v != "" {
				v1Sigs = append(v1Sigs, v)
			}
		}
	}

	if !hasTimestamp || len(v1Sigs) == 0 {
		return Event{}, ErrInvalidSignature
	}

	if tolerance == 0 {
		tolerance = DefaultWebhookTolerance
	}
	if now.IsZero() {
		now = time.Now()
	}
	if tolerance > 0 {
		diff := now.Sub(time.Unix(timestamp, 0))
		if diff < 0 {
			diff = -diff
		}
		if diff > tolerance {
			return Event{}, ErrTimestampExpired
		}
	}

	expectedHex := ComputeSignature(timestamp, payload, secret)
	expectedBytes, err := hex.DecodeString(expectedHex)
	if err != nil {
		return Event{}, ErrInvalidSignature
	}

	matched := false
	for _, sig := range v1Sigs {
		sigBytes, err := hex.DecodeString(sig)
		if err != nil {
			continue
		}
		if hmac.Equal(expectedBytes, sigBytes) {
			matched = true
			break
		}
	}
	if !matched {
		return Event{}, ErrInvalidSignature
	}

	var evt Event
	if err := json.Unmarshal(payload, &evt); err != nil {
		return Event{}, fmt.Errorf("stripe: decode webhook event: %w", err)
	}
	return evt, nil
}
