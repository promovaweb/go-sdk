package tooldocs

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// SchemaVersion is the semantic version of the generated tools.json contract.
const SchemaVersion = "1.0.0"

// DefaultMaxPageBytes is the byte threshold (~400 KB) above which WriteFiles
// and CheckFiles split group tool sections into per-group Markdown pages.
const DefaultMaxPageBytes = 409600

// todoMarker is the placeholder emitted by Skeleton and rejected by Build.
const todoMarker = "TODO"

// Config supplies module-level metadata for building tool documentation.
type Config struct {
	// Version is the semantic version of the MCP module (for example, "0.2.0").
	Version string
	// Title is the human-readable title used for the Markdown H1 heading.
	Title string
	// Description summarizes the MCP module in Portuguese (without counts).
	Description string
	// PrefixTools controls whether exposed tool names are prefixed with "<module>_".
	// When nil, defaults to true (matching sdkmcp.PrefixAlways).
	PrefixTools *bool
	// MaxPageBytes sets the maximum byte size of the main Markdown page before
	// splitting group tool details into per-group files. Zero uses DefaultMaxPageBytes.
	MaxPageBytes int
	// ExpectedPreviews optionally maps exposed (or local) tool names to the real
	// confirmation preview summary captured from a fake server (for example, via
	// mcptest.RecordPreviews). When non-empty, Build and AssertUpToDate fail if
	// any confirming tool's confirmation_example differs from its recorded preview.
	ExpectedPreviews map[string]string
}

// GroupDoc holds Portuguese documentation for one tool group in tools.pt.json.
type GroupDoc struct {
	// Description explains what tools in this group do.
	Description string `json:"description"`
	// Enable explains how to activate this group (for example, WithGroups("charges")).
	Enable string `json:"enable"`
}

// ParamDoc holds Portuguese documentation for one parameter (or nested field).
type ParamDoc struct {
	// Description explains what the parameter controls in plain Portuguese.
	Description string `json:"description"`
	// Example provides a fictitious example value for documentation.
	Example string `json:"example,omitempty"`
	// EnumDescriptions maps each JSON Schema enum value to its Portuguese description.
	EnumDescriptions map[string]string `json:"enum_descriptions,omitempty"`
	// Fields maps nested object property names to their ParamDoc entries.
	Fields map[string]ParamDoc `json:"fields,omitempty"`
}

// FieldDoc documents one field in a tool's return payload.
type FieldDoc struct {
	// Name is the JSON field name returned by the tool.
	Name string `json:"name"`
	// Type is the human-readable type (for example, "string", "array", "object").
	Type string `json:"type"`
	// Description explains what the field represents in Portuguese.
	Description string `json:"description"`
}

// ReturnDoc documents what a tool returns.
type ReturnDoc struct {
	// Description summarizes the returned payload in Portuguese.
	Description string `json:"description"`
	// Fields lists the documented fields of the returned payload.
	Fields []FieldDoc `json:"fields,omitempty"`
}

// ErrorDoc documents a common error returned by a tool.
type ErrorDoc struct {
	// Code is the machine-readable ToolError code (for example, "not_found").
	Code string `json:"code"`
	// Description explains when the error occurs and how to handle it in Portuguese.
	Description string `json:"description"`
}

// ToolDoc holds Portuguese documentation for one MCP tool in tools.pt.json.
type ToolDoc struct {
	// Description explains what the tool does and when to use it.
	Description string `json:"description"`
	// ExamplePrompt gives a natural-language request example in Portuguese.
	ExamplePrompt string `json:"example_prompt"`
	// Enable optionally overrides the default enablement instruction for this tool.
	Enable string `json:"enable,omitempty"`
	// ConfirmationExample provides an example confirmation preview (required when the tool confirms).
	ConfirmationExample string `json:"confirmation_example,omitempty"`
	// Methods lists the SDK service methods invoked by this tool (for example, "Payments.Create").
	Methods []string `json:"methods,omitempty"`
	// Params maps InputSchema property names to their Portuguese descriptions.
	Params map[string]ParamDoc `json:"params,omitempty"`
	// Returns describes the tool's output payload and fields.
	Returns ReturnDoc `json:"returns"`
	// Errors lists common errors callers should handle.
	Errors []ErrorDoc `json:"errors,omitempty"`
}

// Catalog is the Portuguese documentation source stored in mcp/docs/tools.pt.json.
type Catalog struct {
	// Description optionally overrides Config.Description.
	Description string `json:"description,omitempty"`
	// CommonParams provides reusable Portuguese descriptions for shared parameters
	// such as "account", "limit", "cursor", or "offset".
	CommonParams map[string]ParamDoc `json:"common_params,omitempty"`
	// Groups maps group names to their Portuguese descriptions and enable hints.
	Groups map[string]GroupDoc `json:"groups"`
	// Tools maps exposed MCP tool names (or local names) to their ToolDoc entries.
	Tools map[string]ToolDoc `json:"tools"`
}

// EnumValueSpec pairs one allowed enum literal with its Portuguese description.
type EnumValueSpec struct {
	// Value is the literal value accepted by the JSON Schema.
	Value string `json:"value"`
	// Description explains what this value means in Portuguese.
	Description string `json:"description"`
}

// ParamSpec is the resolved, validated documentation of one tool parameter.
type ParamSpec struct {
	// Name is the JSON parameter name.
	Name string `json:"name"`
	// Type is the JSON Schema type (string, integer, number, boolean, array, object).
	Type string `json:"type"`
	// Required reports whether the parameter is listed in schema.required.
	Required bool `json:"required"`
	// Description is the validated Portuguese description.
	Description string `json:"description"`
	// Enum lists allowed values and their Portuguese descriptions when declared in schema.
	Enum []EnumValueSpec `json:"enum,omitempty"`
	// Default holds the schema default value formatted as a string, when present.
	Default string `json:"default,omitempty"`
	// Format holds the JSON Schema format (for example, "date" or "uri"), when present.
	Format string `json:"format,omitempty"`
	// Min holds the schema minimum or minLength/minItems constraint, when present.
	Min string `json:"min,omitempty"`
	// Max holds the schema maximum or maxLength/maxItems constraint, when present.
	Max string `json:"max,omitempty"`
	// Example holds a fictitious example value, when provided.
	Example string `json:"example,omitempty"`
	// Fields holds nested object parameters when Type is "object" with properties.
	Fields []ParamSpec `json:"fields,omitempty"`
}

// ConfirmationSpec describes whether and how a tool requests human confirmation.
type ConfirmationSpec struct {
	// Required reports whether confirmation is always required.
	Required bool `json:"required"`
	// Conditional reports whether confirmation is decided per call via ShouldConfirm.
	Conditional bool `json:"conditional,omitempty"`
	// ExamplePreview holds a representative confirmation preview for documentation.
	ExamplePreview string `json:"example_preview,omitempty"`
}

// GroupSpec is the resolved documentation of one MCP tool group.
type GroupSpec struct {
	// Name is the group identifier.
	Name string `json:"name"`
	// Description explains the group's purpose in Portuguese.
	Description string `json:"description"`
	// Isolated reports whether the group is listed in Module.IsolatedGroups.
	Isolated bool `json:"isolated"`
	// Default reports whether any tool in this group is enabled in the default profile.
	Default bool `json:"default"`
	// Enable explains how to activate the group.
	Enable string `json:"enable"`
	// Tools lists the exposed MCP tool names in this group in sorted order.
	Tools []string `json:"tools"`
}

// ToolSpec is the resolved, validated documentation of one MCP tool.
type ToolSpec struct {
	// Name is the exposed MCP tool name.
	Name string `json:"name"`
	// LocalName is the unprefixed tool name inside its module.
	LocalName string `json:"local_name"`
	// Description explains what the tool does in Portuguese.
	Description string `json:"description"`
	// ExamplePrompt is a natural-language request example in Portuguese.
	ExamplePrompt string `json:"example_prompt"`
	// Group is the tool's feature group name (empty if ungrouped).
	Group string `json:"group,omitempty"`
	// Isolated reports whether the tool belongs to an isolated group.
	Isolated bool `json:"isolated,omitempty"`
	// Default reports whether the tool is active in the lean default profile.
	Default bool `json:"default"`
	// Permission is the effective permission class (read, write, bulk_write, delete, bulk_delete).
	Permission string `json:"permission"`
	// Confirmation describes human confirmation requirements and preview example.
	Confirmation ConfirmationSpec `json:"confirmation"`
	// Enable explains how to enable this tool on the server.
	Enable string `json:"enable"`
	// Methods lists the SDK service methods invoked by this tool.
	Methods []string `json:"methods,omitempty"`
	// Params lists all InputSchema parameters (excluding confirm_token) in deterministic order.
	Params []ParamSpec `json:"params"`
	// Returns documents the returned payload and its fields.
	Returns ReturnDoc `json:"returns"`
	// Errors lists common errors returned by this tool.
	Errors []ErrorDoc `json:"errors,omitempty"`
}

// Document is the single canonical representation used to generate both
// mcp/docs/tools.json (merged into docs/sdk.json) and mcp/docs/tools.md.
type Document struct {
	// SchemaVersion is the version of this JSON document schema.
	SchemaVersion string `json:"schema_version"`
	// Module is the MCP module name.
	Module string `json:"module"`
	// Version is the MCP module semantic version.
	Version string `json:"version"`
	// Title is the human-readable documentation title.
	Title string `json:"title"`
	// Description summarizes the MCP module in Portuguese.
	Description string `json:"description"`
	// Groups lists all declared tool groups in sorted order.
	Groups []GroupSpec `json:"groups"`
	// Tools lists all declared tools in deterministic order.
	Tools []ToolSpec `json:"tools"`
}

// LoadCatalog reads and decodes a Portuguese documentation catalog JSON file.
func LoadCatalog(path string) (Catalog, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // caller-supplied catalog file path
	if err != nil {
		return Catalog{}, fmt.Errorf("tooldocs: read catalog %q: %w", path, err)
	}
	var cat Catalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		return Catalog{}, fmt.Errorf("tooldocs: parse catalog %q: %w", path, err)
	}
	return cat, nil
}

// effectivePermissionLabel maps a tool's Permission and bulk flags to a stable label.
func effectivePermissionLabel(tool sdkmcp.Tool) string {
	switch {
	case tool.BulkDestructive:
		return "bulk_delete"
	case tool.BulkWrite:
		return "bulk_write"
	default:
		return string(tool.Permission)
	}
}

// toolNeedsConfirmation reports whether tool requires or conditionally requests confirmation.
func toolNeedsConfirmation(tool sdkmcp.Tool) (required bool, conditional bool) {
	if tool.Permission == sdkmcp.PermissionDelete || tool.BulkDestructive || tool.BulkWrite || tool.RequireConfirmation {
		return true, false
	}
	if tool.Annotations != nil && tool.Annotations.DestructiveHint != nil && *tool.Annotations.DestructiveHint {
		return true, false
	}
	if tool.ShouldConfirm != nil {
		return false, true
	}
	return false, false
}

// exposedName returns the wire tool name for tool within mod.
func exposedName(mod sdkmcp.Module, tool sdkmcp.Tool, prefix bool) string {
	if prefix && !strings.HasPrefix(tool.Name, mod.Name+"_") {
		return mod.Name + "_" + tool.Name
	}
	return tool.Name
}

// validateDescription verifies that text is non-empty, contains no TODO
// placeholder, and is not a trivial repetition of keyName.
func validateDescription(keyPath, keyName, text string) error {
	clean := strings.TrimSpace(text)
	if clean == "" {
		return fmt.Errorf("tooldocs: %s has an empty description", keyPath)
	}
	upper := strings.ToUpper(clean)
	if upper == todoMarker || strings.HasPrefix(upper, todoMarker+":") || strings.HasPrefix(upper, todoMarker+" ") {
		return fmt.Errorf("tooldocs: %s still contains a TODO placeholder", keyPath)
	}
	normText := normalizeToken(clean)
	normKey := normalizeToken(keyName)
	if normKey != "" && normText == normKey {
		return fmt.Errorf("tooldocs: %s repeats the identifier %q instead of describing it", keyPath, keyName)
	}
	return nil
}

// normalizeToken lowers and strips spaces, underscores, hyphens, and punctuation
// to detect descriptions that merely repeat the field name.
func normalizeToken(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// parseSchemaObject parses a raw JSON Schema object into a map.
func parseSchemaObject(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	if obj == nil {
		return map[string]any{}, nil
	}
	return obj, nil
}

// schemaRequiredSet returns the set of required property names from a JSON Schema object.
func schemaRequiredSet(obj map[string]any) map[string]bool {
	out := make(map[string]bool)
	rawReq, ok := obj["required"].([]any)
	if !ok {
		return out
	}
	for _, item := range rawReq {
		if s, ok := item.(string); ok {
			out[s] = true
		}
	}
	return out
}

// schemaConstraintPair formats min/max numeric, length, or item bounds from a property schema.
func schemaConstraintPair(prop map[string]any) (minVal, maxVal string) {
	for _, k := range []string{"minimum", "minLength", "minItems"} {
		if v, ok := prop[k]; ok {
			minVal = fmt.Sprint(v)
			break
		}
	}
	for _, k := range []string{"maximum", "maxLength", "maxItems"} {
		if v, ok := prop[k]; ok {
			maxVal = fmt.Sprint(v)
			break
		}
	}
	return minVal, maxVal
}

// buildParams recursively resolves and validates all properties in schemaObj
// against paramDocs and commonParams, rejecting missing or extra keys.
func buildParams(
	prefixPath string,
	schemaObj map[string]any,
	paramDocs map[string]ParamDoc,
	commonParams map[string]ParamDoc,
	skipConfirmToken bool,
) ([]ParamSpec, error) {
	rawProps, _ := schemaObj["properties"].(map[string]any)
	reqSet := schemaRequiredSet(schemaObj)

	propNames := make([]string, 0, len(rawProps))
	for name := range rawProps {
		if skipConfirmToken && name == "confirm_token" {
			continue
		}
		propNames = append(propNames, name)
	}
	sort.Strings(propNames)

	// Reject extra keys in paramDocs that do not exist in the real InputSchema.
	for docKey := range paramDocs {
		if _, exists := rawProps[docKey]; !exists {
			return nil, fmt.Errorf("tooldocs: %s.%s does not exist in InputSchema", prefixPath, docKey)
		}
	}

	out := make([]ParamSpec, 0, len(propNames))
	for _, name := range propNames {
		propMap, _ := rawProps[name].(map[string]any)
		pdoc, hasSpecific := paramDocs[name]
		if !hasSpecific {
			if common, hasCommon := commonParams[name]; hasCommon {
				pdoc = common
			} else {
				return nil, fmt.Errorf("tooldocs: missing Portuguese description for parameter %s.%s", prefixPath, name)
			}
		}
		keyPath := prefixPath + "." + name
		if err := validateDescription(keyPath, name, pdoc.Description); err != nil {
			return nil, err
		}

		typ, _ := propMap["type"].(string)
		if typ == "" {
			typ = "any"
		}
		format, _ := propMap["format"].(string)
		var defVal string
		if dv, ok := propMap["default"]; ok && dv != nil {
			defVal = fmt.Sprint(dv)
		}
		minVal, maxVal := schemaConstraintPair(propMap)

		var enums []EnumValueSpec
		if rawEnum, ok := propMap["enum"].([]any); ok && len(rawEnum) > 0 {
			seenEnum := make(map[string]bool, len(rawEnum))
			for _, ev := range rawEnum {
				valStr := fmt.Sprint(ev)
				seenEnum[valStr] = true
				evDesc, ok := pdoc.EnumDescriptions[valStr]
				if !ok {
					return nil, fmt.Errorf("tooldocs: missing enum description for %s=%q", keyPath, valStr)
				}
				if err := validateDescription(keyPath+"["+valStr+"]", valStr, evDesc); err != nil {
					return nil, err
				}
				enums = append(enums, EnumValueSpec{
					Value:       valStr,
					Description: strings.TrimSpace(evDesc),
				})
			}
			for extra := range pdoc.EnumDescriptions {
				if !seenEnum[extra] {
					return nil, fmt.Errorf("tooldocs: extra enum description %q on %s", extra, keyPath)
				}
			}
		} else if len(pdoc.EnumDescriptions) > 0 {
			return nil, fmt.Errorf("tooldocs: %s declares enum_descriptions but schema has no enum", keyPath)
		}

		var fields []ParamSpec
		if nestedProps, ok := propMap["properties"].(map[string]any); ok && len(nestedProps) > 0 {
			nested, err := buildParams(keyPath, propMap, pdoc.Fields, commonParams, false)
			if err != nil {
				return nil, err
			}
			fields = nested
		} else if len(pdoc.Fields) > 0 {
			return nil, fmt.Errorf("tooldocs: %s declares nested fields but schema has no nested properties", keyPath)
		}

		out = append(out, ParamSpec{
			Name:        name,
			Type:        typ,
			Required:    reqSet[name],
			Description: strings.TrimSpace(pdoc.Description),
			Enum:        enums,
			Default:     defVal,
			Format:      format,
			Min:         minVal,
			Max:         maxVal,
			Example:     strings.TrimSpace(pdoc.Example),
			Fields:      fields,
		})
	}
	return out, nil
}

// Build validates mod against cat and produces the canonical Document used to
// render both Markdown and JSON outputs.
func Build(mod sdkmcp.Module, cfg Config, cat Catalog) (Document, error) {
	if strings.TrimSpace(mod.Name) == "" {
		return Document{}, errors.New("tooldocs: module Name must not be empty")
	}
	desc := strings.TrimSpace(cfg.Description)
	if strings.TrimSpace(cat.Description) != "" {
		desc = strings.TrimSpace(cat.Description)
	}
	if err := validateDescription("description", mod.Name, desc); err != nil {
		return Document{}, err
	}
	title := strings.TrimSpace(cfg.Title)
	if title == "" {
		title = fmt.Sprintf("Ferramentas MCP (%s)", mod.Name)
	}
	prefix := true
	if cfg.PrefixTools != nil {
		prefix = *cfg.PrefixTools
	}

	// Collect all groups declared by tools.
	groupTools := make(map[string][]string)
	groupHasDefault := make(map[string]bool)
	exposedSet := make(map[string]bool, len(mod.Tools))
	for _, tl := range mod.Tools {
		name := exposedName(mod, tl, prefix)
		exposedSet[name] = true
		if tl.Group != "" {
			groupTools[tl.Group] = append(groupTools[tl.Group], name)
			if tl.Default {
				groupHasDefault[tl.Group] = true
			}
		}
	}

	// Reject extra group entries in catalog.
	for g := range cat.Groups {
		if _, exists := groupTools[g]; !exists {
			return Document{}, fmt.Errorf("tooldocs: catalog group %q does not exist in module %q", g, mod.Name)
		}
	}
	// Reject extra tool entries in catalog.
	for tName := range cat.Tools {
		if !exposedSet[tName] {
			return Document{}, fmt.Errorf("tooldocs: catalog tool %q does not exist in module %q", tName, mod.Name)
		}
	}

	groupNames := make([]string, 0, len(groupTools))
	for g := range groupTools {
		groupNames = append(groupNames, g)
	}
	sort.Strings(groupNames)

	groups := make([]GroupSpec, 0, len(groupNames))
	for _, g := range groupNames {
		gdoc, ok := cat.Groups[g]
		if !ok {
			return Document{}, fmt.Errorf("tooldocs: missing catalog entry for group %q", g)
		}
		if err := validateDescription("groups."+g+".description", g, gdoc.Description); err != nil {
			return Document{}, err
		}
		if err := validateDescription("groups."+g+".enable", g, gdoc.Enable); err != nil {
			return Document{}, err
		}
		tList := slices.Clone(groupTools[g])
		sort.Strings(tList)
		groups = append(groups, GroupSpec{
			Name:        g,
			Description: strings.TrimSpace(gdoc.Description),
			Isolated:    slices.Contains(mod.IsolatedGroups, g),
			Default:     groupHasDefault[g],
			Enable:      strings.TrimSpace(gdoc.Enable),
			Tools:       tList,
		})
	}

	// Build tools sorted by exposed name for deterministic output.
	sortedTools := slices.Clone(mod.Tools)
	sort.Slice(sortedTools, func(i, j int) bool {
		return exposedName(mod, sortedTools[i], prefix) < exposedName(mod, sortedTools[j], prefix)
	})

	tools := make([]ToolSpec, 0, len(sortedTools))
	for _, tl := range sortedTools {
		fullName := exposedName(mod, tl, prefix)
		tdoc, ok := cat.Tools[fullName]
		if !ok {
			return Document{}, fmt.Errorf("tooldocs: missing catalog entry for tool %q", fullName)
		}
		if err := validateDescription("tools."+fullName+".description", fullName, tdoc.Description); err != nil {
			return Document{}, err
		}
		if err := validateDescription("tools."+fullName+".example_prompt", fullName, tdoc.ExamplePrompt); err != nil {
			return Document{}, err
		}
		if err := validateDescription("tools."+fullName+".returns.description", "returns", tdoc.Returns.Description); err != nil {
			return Document{}, err
		}
		for idx, f := range tdoc.Returns.Fields {
			if strings.TrimSpace(f.Name) == "" {
				return Document{}, fmt.Errorf("tooldocs: tools.%s.returns.fields[%d] has empty name", fullName, idx)
			}
			if err := validateDescription(fmt.Sprintf("tools.%s.returns.fields.%s", fullName, f.Name), f.Name, f.Description); err != nil {
				return Document{}, err
			}
		}
		for idx, e := range tdoc.Errors {
			if strings.TrimSpace(e.Code) == "" {
				return Document{}, fmt.Errorf("tooldocs: tools.%s.errors[%d] has empty code", fullName, idx)
			}
			if err := validateDescription(fmt.Sprintf("tools.%s.errors.%s", fullName, e.Code), e.Code, e.Description); err != nil {
				return Document{}, err
			}
		}

		reqConfirm, condConfirm := toolNeedsConfirmation(tl)
		if (reqConfirm || condConfirm) && validateDescription("tools."+fullName+".confirmation_example", "confirmation_example", tdoc.ConfirmationExample) != nil {
			return Document{}, fmt.Errorf("tooldocs: tool %q requires confirmation and must provide confirmation_example", fullName)
		}
		if (reqConfirm || condConfirm) && len(cfg.ExpectedPreviews) > 0 {
			want, hasWant := cfg.ExpectedPreviews[fullName]
			if !hasWant {
				want, hasWant = cfg.ExpectedPreviews[tl.Name]
			}
			if !hasWant {
				return Document{}, fmt.Errorf("tooldocs: tool %q requires confirmation and is missing from Config.ExpectedPreviews", fullName)
			}
			if strings.TrimSpace(tdoc.ConfirmationExample) != strings.TrimSpace(want) {
				return Document{}, fmt.Errorf("tooldocs: tool %q confirmation_example differs from live preview; regenerate previews", fullName)
			}
		}

		schemaObj, err := parseSchemaObject(tl.InputSchema)
		if err != nil {
			return Document{}, fmt.Errorf("tooldocs: parse InputSchema for %q: %w", fullName, err)
		}
		params, err := buildParams("tools."+fullName+".params", schemaObj, tdoc.Params, cat.CommonParams, true)
		if err != nil {
			return Document{}, err
		}

		enable := strings.TrimSpace(tdoc.Enable)
		if enable == "" {
			if tl.Default {
				enable = "Ligada no perfil padrão."
			} else if gdoc, ok := cat.Groups[tl.Group]; ok {
				enable = strings.TrimSpace(gdoc.Enable)
			} else {
				enable = fmt.Sprintf("sdkmcp.WithTools(%q)", fullName)
			}
		}

		methods := slices.Clone(tdoc.Methods)
		sort.Strings(methods)

		tools = append(tools, ToolSpec{
			Name:          fullName,
			LocalName:     tl.Name,
			Description:   strings.TrimSpace(tdoc.Description),
			ExamplePrompt: strings.TrimSpace(tdoc.ExamplePrompt),
			Group:         tl.Group,
			Isolated:      tl.Group != "" && slices.Contains(mod.IsolatedGroups, tl.Group),
			Default:       tl.Default,
			Permission:    effectivePermissionLabel(tl),
			Confirmation: ConfirmationSpec{
				Required:       reqConfirm,
				Conditional:    condConfirm,
				ExamplePreview: strings.TrimSpace(tdoc.ConfirmationExample),
			},
			Enable:  enable,
			Methods: methods,
			Params:  params,
			Returns: ReturnDoc{
				Description: strings.TrimSpace(tdoc.Returns.Description),
				Fields:      slices.Clone(tdoc.Returns.Fields),
			},
			Errors: slices.Clone(tdoc.Errors),
		})
	}

	return Document{
		SchemaVersion: SchemaVersion,
		Module:        mod.Name,
		Version:       strings.TrimSpace(cfg.Version),
		Title:         title,
		Description:   desc,
		Groups:        groups,
		Tools:         tools,
	}, nil
}

// skeletonParams populates missing ParamDoc entries (including enum values and
// nested object properties) with TODO placeholders while preserving existing text.
func skeletonParams(schemaObj map[string]any, existing map[string]ParamDoc, common map[string]ParamDoc, skipConfirmToken bool) map[string]ParamDoc {
	rawProps, _ := schemaObj["properties"].(map[string]any)
	if len(rawProps) == 0 {
		return nil
	}
	out := make(map[string]ParamDoc, len(rawProps))
	for name, rawProp := range rawProps {
		if skipConfirmToken && name == "confirm_token" {
			continue
		}
		if _, inCommon := common[name]; inCommon {
			if _, hasOverride := existing[name]; !hasOverride {
				continue
			}
		}
		cur := existing[name]
		if strings.TrimSpace(cur.Description) == "" {
			cur.Description = todoMarker
		}
		propMap, _ := rawProp.(map[string]any)
		if rawEnum, ok := propMap["enum"].([]any); ok && len(rawEnum) > 0 {
			if cur.EnumDescriptions == nil {
				cur.EnumDescriptions = make(map[string]string, len(rawEnum))
			} else {
				cur.EnumDescriptions = maps.Clone(cur.EnumDescriptions)
			}
			for _, ev := range rawEnum {
				k := fmt.Sprint(ev)
				if strings.TrimSpace(cur.EnumDescriptions[k]) == "" {
					cur.EnumDescriptions[k] = todoMarker
				}
			}
		}
		if nestedProps, ok := propMap["properties"].(map[string]any); ok && len(nestedProps) > 0 {
			cur.Fields = skeletonParams(propMap, cur.Fields, common, false)
		}
		out[name] = cur
	}
	return out
}

// Skeleton returns a Catalog preserving all existing entries from existing
// (when non-nil) and inserting "TODO" placeholders for every missing group,
// tool, parameter, enum value, nested field, return description, or
// confirmation preview. Build rejects any remaining "TODO" entries.
func Skeleton(mod sdkmcp.Module, cfg Config, existing *Catalog) Catalog {
	prefix := true
	if cfg.PrefixTools != nil {
		prefix = *cfg.PrefixTools
	}
	out := Catalog{
		Groups: make(map[string]GroupDoc),
		Tools:  make(map[string]ToolDoc),
	}
	if existing != nil {
		out.Description = existing.Description
		out.CommonParams = maps.Clone(existing.CommonParams)
		maps.Copy(out.Groups, existing.Groups)
		maps.Copy(out.Tools, existing.Tools)
	}
	if strings.TrimSpace(out.Description) == "" && strings.TrimSpace(cfg.Description) == "" {
		out.Description = todoMarker
	}

	for _, tl := range mod.Tools {
		if tl.Group != "" {
			g := out.Groups[tl.Group]
			if strings.TrimSpace(g.Description) == "" {
				g.Description = todoMarker
			}
			if strings.TrimSpace(g.Enable) == "" {
				g.Enable = fmt.Sprintf("sdkmcp.WithGroups(%q)", tl.Group)
			}
			out.Groups[tl.Group] = g
		}
		fullName := exposedName(mod, tl, prefix)
		td := out.Tools[fullName]
		if strings.TrimSpace(td.Description) == "" {
			td.Description = todoMarker
		}
		if strings.TrimSpace(td.ExamplePrompt) == "" {
			td.ExamplePrompt = todoMarker
		}
		if strings.TrimSpace(td.Returns.Description) == "" {
			td.Returns.Description = todoMarker
		}
		reqConfirm, condConfirm := toolNeedsConfirmation(tl)
		if (reqConfirm || condConfirm) && strings.TrimSpace(td.ConfirmationExample) == "" {
			td.ConfirmationExample = todoMarker
		}
		if schemaObj, err := parseSchemaObject(tl.InputSchema); err == nil {
			td.Params = skeletonParams(schemaObj, td.Params, out.CommonParams, true)
		}
		out.Tools[fullName] = td
	}
	return out
}

// resolveSplitPaths maps the relative keys returned by RenderMarkdownFiles
// ("" for the main page and "<group>.md" for split group pages) to filesystem paths.
func resolveSplitPaths(mdPath string, files map[string]string) map[string]string {
	dir := filepath.Dir(mdPath)
	base := strings.TrimSuffix(filepath.Base(mdPath), filepath.Ext(mdPath))
	out := make(map[string]string, len(files))
	for rel, content := range files {
		if rel == "" {
			out[mdPath] = content
			continue
		}
		out[filepath.Join(dir, base, rel)] = content
	}
	return out
}

// WriteFiles validates mod against ptJSONPath and writes both the Markdown
// reference page(s) (mdPath, splitting per group above cfg.MaxPageBytes) and
// the JSON mirror fragment (jsonPath).
func WriteFiles(mod sdkmcp.Module, cfg Config, ptJSONPath, mdPath, jsonPath string) error {
	cat, err := LoadCatalog(ptJSONPath)
	if err != nil {
		return err
	}
	doc, err := Build(mod, cfg, cat)
	if err != nil {
		return err
	}
	jsonBytes := RenderJSON(doc)
	files := resolveSplitPaths(mdPath, RenderMarkdownFiles(doc, cfg.MaxPageBytes, mdPath))
	for target, content := range files {
		if target != mdPath {
			if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
				return fmt.Errorf("tooldocs: create dir for %q: %w", target, err)
			}
		}
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			return fmt.Errorf("tooldocs: write markdown %q: %w", target, err)
		}
	}
	if err := os.WriteFile(jsonPath, jsonBytes, 0o600); err != nil {
		return fmt.Errorf("tooldocs: write json %q: %w", jsonPath, err)
	}
	return nil
}

// CheckFiles verifies that ptJSONPath is complete and valid for mod and that
// both mdPath (including any split group pages) and jsonPath match the freshly
// rendered outputs byte-for-byte.
func CheckFiles(mod sdkmcp.Module, cfg Config, ptJSONPath, mdPath, jsonPath string) error {
	cat, err := LoadCatalog(ptJSONPath)
	if err != nil {
		return err
	}
	doc, err := Build(mod, cfg, cat)
	if err != nil {
		return err
	}
	wantJSON := RenderJSON(doc)
	wantFiles := resolveSplitPaths(mdPath, RenderMarkdownFiles(doc, cfg.MaxPageBytes, mdPath))
	paths := make([]string, 0, len(wantFiles))
	for p := range wantFiles {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, target := range paths {
		gotMD, readErr := os.ReadFile(target) //nolint:gosec // caller-supplied reference doc path
		if readErr != nil {
			return fmt.Errorf("tooldocs: read markdown %q: %w", target, readErr)
		}
		if string(gotMD) != wantFiles[target] {
			return fmt.Errorf("tooldocs: %q is out of date; regenerate tool docs", target)
		}
	}

	gotJSON, err := os.ReadFile(jsonPath) //nolint:gosec // caller-supplied reference json path
	if err != nil {
		return fmt.Errorf("tooldocs: read json %q: %w", jsonPath, err)
	}
	if string(gotJSON) != string(wantJSON) {
		return fmt.Errorf("tooldocs: %q is out of date; regenerate tool docs", jsonPath)
	}
	return nil
}

// AssertUpToDate fails t when ptJSONPath, mdPath, or jsonPath is missing,
// invalid, or out of sync with mod.
func AssertUpToDate(t testing.TB, mod sdkmcp.Module, cfg Config, ptJSONPath, mdPath, jsonPath string) {
	t.Helper()
	if err := CheckFiles(mod, cfg, ptJSONPath, mdPath, jsonPath); err != nil {
		t.Errorf("%v", err)
	}
}
