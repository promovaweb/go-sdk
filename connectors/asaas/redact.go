package asaas

import (
	"fmt"
	"io"
)

// redactedJSONBytes is the JSON string literal emitted when redacting
// sensitive structs in [json.Marshal] and [log/slog] JSON handlers.
var redactedJSONBytes = []byte(`"` + redactedValue + `"`)

// formatRedacted implements [fmt.Formatter] for sensitive types so every
// formatting verb (%v, %+v, %#v, %s, %q, %x, %d, etc.) emits [REDACTED].
func formatRedacted(f fmt.State) {
	_, _ = io.WriteString(f, redactedValue)
}

// marshalRedactedJSON implements [json.Marshaler] for sensitive types so
// [json.Marshal] and [log/slog.JSONHandler] never emit raw card, token, Pix
// key, bank account, or holder data.
func marshalRedactedJSON() ([]byte, error) {
	out := make([]byte, len(redactedJSONBytes))
	copy(out, redactedJSONBytes)
	return out, nil
}
