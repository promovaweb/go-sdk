package discord

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// redactedPlaceholder is the fixed placeholder emitted whenever a [Secret]
// value is formatted or marshaled.
const redactedPlaceholder = "[REDACTED]"

// Secret wraps a sensitive credential such as a Discord webhook token or full
// webhook URL so it cannot leak through fmt formatting, logs, or JSON/text
// marshaling. Call [Secret.Expose] only at the boundary that needs the raw
// value.
type Secret struct {
	// value holds the unexported sensitive string.
	value string
}

// NewSecret wraps v in a [Secret]. Leading and trailing whitespace is trimmed.
func NewSecret(v string) Secret {
	return Secret{value: strings.TrimSpace(v)}
}

// Expose returns the raw underlying secret value.
func (s Secret) Expose() string {
	return s.value
}

// IsEmpty reports whether the secret holds no non-whitespace characters.
func (s Secret) IsEmpty() bool {
	return s.value == ""
}

// String implements [fmt.Stringer], always returning [redactedPlaceholder].
func (s Secret) String() string {
	return redactedPlaceholder
}

// GoString implements [fmt.GoStringer], always returning a redacted form so
// %#v and %+v never reveal the secret.
func (s Secret) GoString() string {
	return "discord.Secret(" + redactedPlaceholder + ")"
}

// Format implements [fmt.Formatter], ensuring every verb (%v, %+v, %#v, %s, %q)
// prints only the redacted placeholder.
func (s Secret) Format(f fmt.State, verb rune) {
	if verb == 'v' && f.Flag('#') {
		_, _ = f.Write([]byte(s.GoString()))
		return
	}
	_, _ = f.Write([]byte(redactedPlaceholder))
}

// MarshalText implements [encoding.TextMarshaler] by redacting the value.
func (s Secret) MarshalText() ([]byte, error) {
	return []byte(redactedPlaceholder), nil
}

// MarshalJSON implements [encoding/json.Marshaler] by redacting the value.
func (s Secret) MarshalJSON() ([]byte, error) {
	return []byte(`"` + redactedPlaceholder + `"`), nil
}

// Webhook URL token patterns covering raw, JSON-escaped (\/), and URL-encoded
// (%2F) representations so tokens cannot leak in any encoding.
var (
	// webhookURLTokenPattern matches plain Discord webhook URL paths.
	webhookURLTokenPattern = regexp.MustCompile(`(?i)(/api(?:/v\d+)?/webhooks/\d+/)([^\s"'?&/\\]+)`)
	// webhookJSONEscapedPattern matches JSON-escaped Discord webhook URL paths.
	webhookJSONEscapedPattern = regexp.MustCompile(`(?i)(\\/api(?:\\/v\d+)?\\/webhooks\\/\d+\\/)([^\s"'?&/\\]+)`)
	// webhookURLEncodedPattern matches percent-encoded Discord webhook URL paths.
	webhookURLEncodedPattern = regexp.MustCompile(`(?i)(%2fapi(?:%2fv\d+)?%2fwebhooks%2f\d+%2f)([^\s"'?&/%]+)`)
)

// redactWebhookSecrets strips Discord webhook URL tokens (plain, JSON-escaped,
// and URL-encoded) and any explicitly supplied secrets (including their JSON
// and URL-encoded forms) from s.
func redactWebhookSecrets(s string, secrets ...string) string {
	if s == "" {
		return ""
	}
	out := webhookURLTokenPattern.ReplaceAllString(s, "${1}"+redactedPlaceholder)
	out = webhookJSONEscapedPattern.ReplaceAllString(out, "${1}"+redactedPlaceholder)
	out = webhookURLEncodedPattern.ReplaceAllString(out, "${1}"+redactedPlaceholder)
	for _, sec := range secrets {
		trimmed := strings.TrimSpace(sec)
		if trimmed == "" {
			continue
		}
		out = strings.ReplaceAll(out, trimmed, redactedPlaceholder)
		if jb, err := json.Marshal(trimmed); err == nil && len(jb) >= 2 {
			jEsc := string(jb[1 : len(jb)-1])
			if jEsc != trimmed {
				out = strings.ReplaceAll(out, jEsc, redactedPlaceholder)
			}
		}
		if qEsc := url.QueryEscape(trimmed); qEsc != trimmed {
			out = strings.ReplaceAll(out, qEsc, redactedPlaceholder)
		}
		if pEsc := url.PathEscape(trimmed); pEsc != trimmed {
			out = strings.ReplaceAll(out, pEsc, redactedPlaceholder)
		}
	}
	return out
}

// redactJSONRaw scrubs webhook URL tokens and explicit secrets from raw JSON.
func redactJSONRaw(raw json.RawMessage, secrets ...string) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	cleaned := redactWebhookSecrets(string(raw), secrets...)
	return json.RawMessage(cleaned)
}

// extractWebhookSecretsFromArgs inspects marshaled tool arguments for a
// webhook_token field so direct webhook tools automatically scrub secrets.
func extractWebhookSecretsFromArgs(rawArgs json.RawMessage) []string {
	var probe struct {
		WebhookToken string `json:"webhook_token"`
	}
	if json.Unmarshal(rawArgs, &probe) == nil && strings.TrimSpace(probe.WebhookToken) != "" {
		return []string{strings.TrimSpace(probe.WebhookToken)}
	}
	return nil
}

// scrubToolExecutionError returns a copy of te with all string and Data fields
// scrubbed of webhook URL tokens and explicit secrets.
func scrubToolExecutionError(te *composio.ToolExecutionError, secrets ...string) *composio.ToolExecutionError {
	if te == nil {
		return nil
	}
	cp := *te
	cp.LogID = redactWebhookSecrets(cp.LogID, secrets...)
	cp.Message = redactWebhookSecrets(cp.Message, secrets...)
	cp.ProviderCode = redactWebhookSecrets(cp.ProviderCode, secrets...)
	cp.ProviderSubcode = redactWebhookSecrets(cp.ProviderSubcode, secrets...)
	cp.Data = redactJSONRaw(cp.Data, secrets...)
	return &cp
}

// scrubErrorSecrets returns an error with webhook tokens removed from every
// accessible field (Message, Data, LogID, Code, and wrapped cause), preserving
// errors.Is and errors.As matching without exposing raw unredacted text.
func scrubErrorSecrets(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	var pe *ProviderError
	if errors.As(err, &pe) {
		cp := *pe
		cp.LogID = redactWebhookSecrets(cp.LogID, secrets...)
		cp.Message = redactWebhookSecrets(cp.Message, secrets...)
		cp.Code = redactWebhookSecrets(cp.Code, secrets...)
		cp.Data = redactJSONRaw(cp.Data, secrets...)
		cp.Err = scrubToolExecutionError(cp.Err, secrets...)
		return &cp
	}
	var te *composio.ToolExecutionError
	if errors.As(err, &te) {
		return scrubToolExecutionError(te, secrets...)
	}
	raw := err.Error()
	redacted := redactWebhookSecrets(raw, secrets...)
	if redacted == raw {
		return err
	}
	return &redactedError{msg: redacted, target: err}
}

// redactedError replaces the Error string of an underlying error while
// supporting errors.Is matching against target without exposing target via
// errors.Unwrap (which could leak unredacted secret text).
type redactedError struct {
	// msg is the sanitized error string.
	msg string
	// target is matched via Is without being exposed via Unwrap.
	target error
}

// Error returns the redacted error text.
func (e *redactedError) Error() string { return e.msg }

// Is reports whether target matches the underlying error via errors.Is.
func (e *redactedError) Is(target error) bool {
	return errors.Is(e.target, target)
}
