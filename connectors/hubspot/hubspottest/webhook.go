package hubspottest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// SignWebhookV3 computes HubSpot's X-HubSpot-Signature-v3 and
// X-HubSpot-Request-Timestamp headers for method, requestURI, payload, secret,
// and timestamp ts. If ts is zero, [time.Now] is used.
func SignWebhookV3(method, requestURI string, payload []byte, secret hubspot.Secret, ts time.Time) http.Header {
	if ts.IsZero() {
		ts = time.Now()
	}
	tsMillis := strconv.FormatInt(ts.UnixMilli(), 10)
	normalizedURI := normalizeURI(requestURI)

	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write([]byte(strings.ToUpper(strings.TrimSpace(method))))
	_, _ = mac.Write([]byte(normalizedURI))
	_, _ = mac.Write(payload)
	_, _ = mac.Write([]byte(tsMillis))

	header := make(http.Header)
	header.Set(hubspot.WebhookSignatureV3Header, base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	header.Set(hubspot.WebhookTimestampHeader, tsMillis)
	return header
}

// SignWebhookV2 computes HubSpot's legacy X-HubSpot-Signature (v2) header for
// method, requestURI, payload, and secret.
func SignWebhookV2(method, requestURI string, payload []byte, secret hubspot.Secret) http.Header {
	sum := sha256.New()
	_, _ = sum.Write([]byte(secret.Reveal()))
	_, _ = sum.Write([]byte(strings.ToUpper(strings.TrimSpace(method))))
	_, _ = sum.Write([]byte(requestURI))
	_, _ = sum.Write(payload)

	header := make(http.Header)
	header.Set(hubspot.WebhookSignatureV2Header, hex.EncodeToString(sum.Sum(nil)))
	return header
}

// normalizeURI applies HubSpot's v3 percent-decoding table before signing.
func normalizeURI(rawURI string) string {
	return strings.NewReplacer(
		"%3A", ":", "%3a", ":",
		"%2F", "/", "%2f", "/",
		"%3F", "?", "%3f", "?",
		"%40", "@",
		"%21", "!",
		"%24", "$",
		"%27", "'",
		"%28", "(",
		"%29", ")",
		"%2A", "*", "%2a", "*",
		"%2C", ",", "%2c", ",",
		"%3B", ";", "%3b", ";",
	).Replace(rawURI)
}
