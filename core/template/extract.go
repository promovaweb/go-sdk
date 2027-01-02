package tmpl

import (
	"fmt"
	"sort"
	"strings"
)

// ExtractVariables parses src and returns a sorted, deduplicated slice of all
// variable paths referenced in the template (excluding comments, partials,
// and the implicit "." current-item marker).
func ExtractVariables(src string) []string {
	nodes, err := parse(src)
	if err != nil {
		return nil
	}
	seen := make(map[string]struct{})
	collectVars(nodes, "", seen)
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func collectVars(nodes []node, prefix string, seen map[string]struct{}) {
	for _, n := range nodes {
		switch n.kind {
		case nodeVar, nodeRaw:
			varPath, _, err := parseExpr(n.val)
			if err != nil || varPath == "." {
				continue
			}
			seen[varPath] = struct{}{}
		case nodeSection, nodeInverted:
			name := strings.TrimSpace(n.val)
			if name != "" && name != "." {
				seen[name] = struct{}{}
			}
			collectVars(n.children, prefix, seen)
		}
	}
}

// ValidateVars verifies that every variable extracted from src exists in data.
// It returns ErrMissingVariable wrapping the first missing variable name.
func ValidateVars(src string, data any) error {
	vars := ExtractVariables(src)
	for _, v := range vars {
		if _, ok := lookupPath(data, strings.Split(v, ".")); !ok {
			return fmt.Errorf("%w: %s", ErrMissingVariable, v)
		}
	}
	return nil
}

// ValidateVars delegates to the package-level ValidateVars function.
func (e *Engine) ValidateVars(src string, data any) error {
	return ValidateVars(src, data)
}
