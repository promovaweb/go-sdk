package composiotest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// SignWebhook computes Standard Webhooks headers (webhook-id,
// webhook-timestamp, webhook-signature) for payload using msgID, secret, and
// timestamp ts. If msgID is empty, "msg_test_1" is used. If ts is zero,
// [time.Now] is used. When secret starts with "whsec_", its suffix is
// base64-decoded as key material per Standard Webhooks.
func SignWebhook(msgID string, payload []byte, secret composio.Secret, ts time.Time) http.Header {
	if msgID == "" {
		msgID = "msg_test_1"
	}
	if ts.IsZero() {
		ts = time.Now()
	}
	unixStr := strconv.FormatInt(ts.Unix(), 10)

	raw := secret.Reveal()
	key := []byte(raw)
	if b64, ok := strings.CutPrefix(raw, "whsec_"); ok {
		if decoded, err := base64.StdEncoding.DecodeString(b64); err == nil && len(decoded) > 0 {
			key = decoded
		}
	}

	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(msgID))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write([]byte(unixStr))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)

	header := make(http.Header)
	header.Set(composio.WebhookHeaderID, msgID)
	header.Set(composio.WebhookHeaderTimestamp, unixStr)
	header.Set(composio.WebhookHeaderSignature, "v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	return header
}
