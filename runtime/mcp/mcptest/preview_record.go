package mcptest

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"sort"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// PreviewSample holds representative inputs used to capture a real confirmation
// preview from a tool against a fake server.
type PreviewSample struct {
	// Account is the optional account alias set on ToolCall.Account.
	Account string
	// Identity is the caller identity set on ToolCall.Identity (defaults to local).
	Identity auth.Identity
	// Arguments holds the tool arguments passed to tool.Preview.
	Arguments map[string]any
}

// exposedToolName returns the exposed MCP tool name for tool in mod.
func exposedToolName(mod sdkmcp.Module, tool sdkmcp.Tool, prefixTools *bool) string {
	prefix := true
	if prefixTools != nil {
		prefix = *prefixTools
	}
	if prefix && mod.Name != "" {
		return mod.Name + "_" + tool.Name
	}
	return tool.Name
}

// toolHasConfirmation reports whether tool requires or may request human confirmation.
func toolHasConfirmation(tool sdkmcp.Tool) bool {
	return tool.RequireConfirmation || tool.ShouldConfirm != nil ||
		tool.Permission == sdkmcp.PermissionDelete ||
		tool.BulkDestructive ||
		tool.BulkWrite
}

// RecordPreviews executes tool.Preview against a fake server for every
// confirming tool in mod using the representative inputs in samples (keyed by
// exposed or local tool name). It returns a map from exposed tool name to the
// trimmed Preview.Summary produced by the live tool.
func RecordPreviews(ctx context.Context, mod sdkmcp.Module, samples map[string]PreviewSample, prefixTools *bool) (map[string]string, error) {
	recorded := make(map[string]string)
	for _, tool := range mod.Tools {
		if !toolHasConfirmation(tool) || tool.Preview == nil {
			continue
		}
		exposed := exposedToolName(mod, tool, prefixTools)
		sample, ok := samples[exposed]
		if !ok {
			sample, ok = samples[tool.Name]
		}
		if !ok {
			return nil, fmt.Errorf("mcptest: missing PreviewSample for confirming tool %q", exposed)
		}
		id := sample.Identity
		if id.Subject == "" {
			id = auth.Identity{Subject: "local", ClientID: "mcptest-preview"}
		}
		argsCopy := make(map[string]any, len(sample.Arguments))
		maps.Copy(argsCopy, sample.Arguments)
		prev, err := tool.Preview(ctx, sdkmcp.ToolCall{
			Account:   sample.Account,
			Identity:  id,
			Arguments: argsCopy,
		})
		if err != nil {
			return nil, fmt.Errorf("mcptest: preview for %q failed: %w", exposed, err)
		}
		summary := strings.TrimSpace(prev.Summary)
		if summary == "" {
			return nil, fmt.Errorf("mcptest: preview for %q returned empty summary", exposed)
		}
		recorded[exposed] = summary
	}
	return recorded, nil
}

// UpdateCatalogPreviews loads ptJSONPath, replaces tools[name].confirmation_example
// with the real recorded previews, and writes the formatted JSON back.
func UpdateCatalogPreviews(ptJSONPath string, previews map[string]string) error {
	raw, err := os.ReadFile(ptJSONPath) //nolint:gosec // caller-supplied catalog path
	if err != nil {
		return fmt.Errorf("mcptest: read catalog %q: %w", ptJSONPath, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("mcptest: parse catalog %q: %w", ptJSONPath, err)
	}
	toolsRaw, ok := doc["tools"].(map[string]any)
	if !ok {
		return fmt.Errorf("mcptest: catalog %q missing tools object", ptJSONPath)
	}
	for name, summary := range previews {
		entry, ok := toolsRaw[name].(map[string]any)
		if !ok {
			return fmt.Errorf("mcptest: catalog %q missing tool %q", ptJSONPath, name)
		}
		entry["confirmation_example"] = strings.TrimSpace(summary)
	}
	out, _ := json.MarshalIndent(doc, "", "  ")
	out = append(out, '\n')
	if err := os.WriteFile(ptJSONPath, out, 0o600); err != nil {
		return fmt.Errorf("mcptest: write catalog %q: %w", ptJSONPath, err)
	}
	return nil
}

// AssertPreviewsMatch verifies that every recorded preview in previews matches
// tools[name].confirmation_example in ptJSONPath byte-for-byte (after trimming
// surrounding whitespace).
func AssertPreviewsMatch(t testing.TB, ptJSONPath string, previews map[string]string) {
	t.Helper()
	raw, err := os.ReadFile(ptJSONPath) //nolint:gosec // caller-supplied catalog path
	if err != nil {
		t.Errorf("mcptest: read catalog %q: %v", ptJSONPath, err)
		return
	}
	var doc struct {
		Tools map[string]struct {
			ConfirmationExample string `json:"confirmation_example"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Errorf("mcptest: parse catalog %q: %v", ptJSONPath, err)
		return
	}
	names := make([]string, 0, len(previews))
	for name := range previews {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		want := strings.TrimSpace(previews[name])
		got := strings.TrimSpace(doc.Tools[name].ConfirmationExample)
		if got != want {
			t.Errorf("mcptest: %s confirmation_example in %s differs from live preview\nwant:\n%s\ngot:\n%s", name, ptJSONPath, want, got)
		}
	}
}
