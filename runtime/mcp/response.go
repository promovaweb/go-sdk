package sdkmcp

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DefaultMaxResponseBytes is the default maximum serialized response size (32 KiB).
const DefaultMaxResponseBytes = 32 * 1024

// minMaxResponseBytes is the smallest response cap accepted by WithMaxResponseBytes
// so truncation notices always fit inside the cap.
const minMaxResponseBytes = 256

// ListResult is a standard paginated response envelope for list tools.
type ListResult[T any] struct {
	// Items holds the projected records returned in this page.
	Items []T `json:"items"`
	// HasMore reports whether additional pages exist after this one.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor to pass on the next call.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total is the optional total count of matching records.
	Total int `json:"total,omitempty"`
}

// buildSuccessResult serializes value into a CallToolResult while enforcing
// maxBytes and attaching a truncation notice whenever data is omitted.
func buildSuccessResult(value any, maxBytes int) (*mcp.CallToolResult, error) {
	if value == nil {
		value = map[string]any{"ok": true}
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if len(raw) <= maxBytes {
		return resultFromJSON(raw), nil
	}
	truncated := truncateJSON(raw, maxBytes)
	return resultFromJSON(truncated), nil
}

// resultFromJSON builds a CallToolResult with TextContent and, when raw is a
// JSON object, StructuredContent preserving exact numbers via json.Number.
func resultFromJSON(raw []byte) *mcp.CallToolResult {
	res := &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}},
	}
	if obj, err := unmarshalObjectUseNumber(raw); err == nil && obj != nil {
		res.StructuredContent = obj
	}
	return res
}

// truncateJSON trims a serialized JSON payload so it fits within maxBytes.
// When the payload is an object with an "items" array, it trims trailing items
// first, clears next_cursor to prevent skipping omitted items, and preserves
// exact number formatting and item order.
func truncateJSON(raw []byte, maxBytes int) []byte {
	if obj, err := unmarshalObjectUseNumber(raw); err == nil && obj != nil {
		if items, ok := obj["items"].([]any); ok && len(items) > 0 {
			if trimmed, ok := trimItemsObject(obj, items, maxBytes); ok {
				return trimmed
			}
		}
	}
	return buildTruncationEnvelope(raw, maxBytes)
}

// trimItemsObject removes trailing elements from obj["items"] until the
// marshaled payload fits within maxBytes, clearing next_cursor so pagination
// never skips omitted records.
func trimItemsObject(obj map[string]any, items []any, maxBytes int) ([]byte, bool) {
	originalCount := len(items)
	low, high := 0, originalCount-1
	var best []byte
	for low <= high {
		mid := low + (high-low)/2
		omitted := originalCount - mid
		candidate := make(map[string]any, len(obj)+4)
		for k, v := range obj {
			if k == "next_cursor" {
				continue
			}
			candidate[k] = v
		}
		candidate["items"] = items[:mid]
		candidate["has_more"] = true
		candidate["truncated"] = true
		candidate["omitted_items"] = omitted
		candidate["truncation_notice"] = fmt.Sprintf(
			"Response exceeded %d bytes; omitted %d of %d items and cleared next_cursor to avoid skipping records. Retry with a smaller limit or tighter filters.",
			maxBytes, omitted, originalCount,
		)
		encoded, err := json.Marshal(candidate)
		if err == nil && len(encoded) <= maxBytes {
			best = encoded
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	if best != nil {
		return best, true
	}
	return nil, false
}

// buildTruncationEnvelope wraps an oversized payload in a compact JSON object
// guaranteed to fit within maxBytes.
func buildTruncationEnvelope(raw []byte, maxBytes int) []byte {
	notice := fmt.Sprintf("Response exceeded %d bytes (original %d bytes). Narrow filters or request fewer fields.", maxBytes, len(raw))
	envelope := map[string]any{
		"truncated":      true,
		"max_bytes":      maxBytes,
		"original_bytes": len(raw),
		"notice":         notice,
		"preview":        "",
	}
	base, _ := json.Marshal(envelope)
	budget := maxBytes - len(base)
	if budget > 32 {
		envelope["preview"] = truncateUTF8(string(raw), budget-16)
		encoded, _ := json.Marshal(envelope)
		if len(encoded) <= maxBytes {
			return encoded
		}
	}
	envelope["preview"] = ""
	encoded, _ := json.Marshal(envelope)
	return encoded
}

// truncateUTF8 truncates s to at most maxBytes bytes without splitting a
// multi-byte UTF-8 rune.
func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	if maxBytes <= 0 {
		return ""
	}
	n := maxBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
