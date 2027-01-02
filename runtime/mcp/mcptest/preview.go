package mcptest

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// PreviewVariant defines one test round for a tool's confirmation preview.
type PreviewVariant struct {
	// Name identifies this variant in failure messages (for example, "create" or "pix").
	Name string
	// Account is the optional account alias set on ToolCall.Account.
	Account string
	// Identity is the caller identity set on ToolCall.Identity (defaults to local).
	Identity auth.Identity
	// Arguments holds the tool arguments passed to Preview.
	Arguments map[string]any
	// AlternateArguments optionally overrides the mutated value used on the
	// second Preview call that proves each property actually affects the preview.
	AlternateArguments map[string]any
	// Expect maps each schema property name to a distinct substring expected in Preview.Summary.
	Expect map[string]string
	// SkipProperties lists schema properties intentionally omitted in this variant mapped to a non-empty reason.
	SkipProperties map[string]string
}

// PreviewCoverageConfig configures AssertPreviewCoversInputSchema.
type PreviewCoverageConfig struct {
	// IgnoreProperties lists schema properties exempt across all tools.
	// When empty, defaults to []string{"account", "confirm_token"}.
	IgnoreProperties []string
	// Variants maps local tool names to one or more PreviewVariant rounds.
	Variants map[string][]PreviewVariant
	// ExemptTools maps write/delete tool names intentionally exempt from preview checks to a non-empty reason.
	ExemptTools map[string]string
}

// schemaPropsDoc extracts top-level property keys from a tool's InputSchema.
type schemaPropsDoc struct {
	// Properties maps JSON Schema property names to their definitions.
	Properties map[string]any `json:"properties"`
}

// mutatePreviewArg returns a distinct value for v so a second Preview call can
// prove that changing the argument actually changes the expected preview text.
func mutatePreviewArg(v any) any {
	switch cur := v.(type) {
	case string:
		if d, err := time.Parse(time.DateOnly, strings.TrimSpace(cur)); err == nil {
			return d.AddDate(0, 0, 1).Format(time.DateOnly)
		}
		if cur == "alt_mutated_value" {
			return "alt_mutated_other"
		}
		return "alt_mutated_value"
	case bool:
		return !cur
	case int:
		return cur + 7919
	case int64:
		return cur + 7919
	case float64:
		return cur + 7919
	case json.Number:
		if n, err := cur.Int64(); err == nil {
			return json.Number(fmt.Sprintf("%d", n+7919))
		}
		return json.Number("98765")
	case []string:
		return []string{"alt_mutated_item"}
	case []any:
		return []any{"alt_mutated_item"}
	default:
		return "alt_mutated_value"
	}
}

// AssertPreviewCoversInputSchema inspects every tool in mod that mutates state
// (PermissionWrite, PermissionDelete, BulkDestructive, BulkWrite, or
// RequireConfirmation) and verifies that:
//  1. Unless listed in cfg.ExemptTools with a non-empty reason, the tool defines
//     a non-nil Preview function and at least one PreviewVariant.
//  2. For each variant, every InputSchema property (outside IgnoreProperties)
//     is either present in Arguments and Expect, or listed in SkipProperties
//     with a non-empty reason.
//  3. Expected substrings in Expect are distinct across properties (preventing
//     loose matches such as repeating the tool title or a trivial digit).
//  4. Running tool.Preview succeeds, every expected substring appears in
//     Preview.Summary, and running tool.Preview a second time with each
//     property mutated removes that property's expected substring from the
//     preview (proving the property is genuinely rendered).
func AssertPreviewCoversInputSchema(ctx context.Context, t testing.TB, mod sdkmcp.Module, cfg PreviewCoverageConfig) {
	t.Helper()

	ignore := cfg.IgnoreProperties
	if len(ignore) == 0 {
		ignore = []string{"account", "confirm_token"}
	}

	for _, tool := range mod.Tools {
		if tool.Permission == sdkmcp.PermissionRead && !tool.RequireConfirmation {
			continue
		}
		if reason, exempt := cfg.ExemptTools[tool.Name]; exempt {
			if strings.TrimSpace(reason) == "" {
				t.Errorf("mcptest: exempt tool %q must declare a non-empty reason", tool.Name)
			}
			continue
		}
		if tool.Preview == nil {
			t.Errorf("mcptest: write/delete tool %q must define Preview", tool.Name)
			continue
		}

		var doc schemaPropsDoc
		if len(tool.InputSchema) > 0 {
			if err := json.Unmarshal(tool.InputSchema, &doc); err != nil {
				t.Errorf("mcptest: tool %q has invalid InputSchema JSON: %v", tool.Name, err)
				continue
			}
		}

		variants := cfg.Variants[tool.Name]
		if len(variants) == 0 {
			t.Errorf("mcptest: missing PreviewVariant for write/delete tool %q", tool.Name)
			continue
		}

		propNames := make([]string, 0, len(doc.Properties))
		for prop := range doc.Properties {
			if !slices.Contains(ignore, prop) {
				propNames = append(propNames, prop)
			}
		}
		sort.Strings(propNames)

		for idx, v := range variants {
			label := v.Name
			if label == "" {
				label = "default"
			}
			seenExpect := make(map[string]string, len(propNames))
			for _, prop := range propNames {
				if reason, skipped := v.SkipProperties[prop]; skipped {
					if strings.TrimSpace(reason) == "" {
						t.Errorf("mcptest: %s/%s[%d]: skipped property %q must declare a non-empty reason", tool.Name, label, idx, prop)
					}
					continue
				}
				if _, hasArg := v.Arguments[prop]; !hasArg {
					t.Errorf("mcptest: %s/%s[%d]: schema property %q not supplied in Arguments", tool.Name, label, idx, prop)
				}
				want, hasExp := v.Expect[prop]
				if !hasExp || strings.TrimSpace(want) == "" {
					t.Errorf("mcptest: %s/%s[%d]: schema property %q missing non-empty expected preview match", tool.Name, label, idx, prop)
					continue
				}
				if otherProp, dup := seenExpect[want]; dup {
					t.Errorf("mcptest: %s/%s[%d]: properties %q and %q share the same Expect value %q; use distinct values per property", tool.Name, label, idx, otherProp, prop, want)
				} else {
					seenExpect[want] = prop
				}
			}

			id := v.Identity
			if id.Subject == "" {
				id = auth.Identity{Subject: "local", Method: auth.MethodEnv}
			}
			runPreview := func(args map[string]any) (sdkmcp.Preview, error) {
				rawArgs, _ := json.Marshal(args)
				return tool.Preview(ctx, sdkmcp.ToolCall{
					Tool:         mod.Name + "_" + tool.Name,
					Module:       mod.Name,
					Account:      v.Account,
					Identity:     id,
					RawArguments: rawArgs,
					Arguments:    args,
				})
			}

			prev, err := runPreview(v.Arguments)
			if err != nil {
				t.Errorf("mcptest: %s/%s[%d]: Preview returned error: %v", tool.Name, label, idx, err)
				continue
			}

			for _, prop := range propNames {
				if _, skipped := v.SkipProperties[prop]; skipped {
					continue
				}
				want := v.Expect[prop]
				if want == "" {
					continue
				}
				if !strings.Contains(prev.Summary, want) {
					t.Errorf("mcptest: %s/%s[%d]: preview missing %q for property %q:\n%s", tool.Name, label, idx, want, prop, prev.Summary)
					continue
				}

				// Run Preview a second time with prop changed to prove want is not
				// static text (such as the tool title) or unrelated to prop.
				mutatedArgs := make(map[string]any, len(v.Arguments))
				maps.Copy(mutatedArgs, v.Arguments)
				if alt, hasAlt := v.AlternateArguments[prop]; hasAlt {
					mutatedArgs[prop] = alt
				} else {
					mutatedArgs[prop] = mutatePreviewArg(v.Arguments[prop])
				}
				mutatedPrev, mutErr := runPreview(mutatedArgs)
				if mutErr == nil && strings.Contains(mutatedPrev.Summary, want) {
					t.Errorf("mcptest: %s/%s[%d]: property %q failed sensitivity check — preview still contains %q after changing %q", tool.Name, label, idx, prop, want, prop)
				}
			}
		}
	}
}
