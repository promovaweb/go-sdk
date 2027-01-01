package composio_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// TestPublicNamingConventions audits all non-test Go files across the module
// with go/ast and rejects:
//   - any exported declaration name longer than 50 characters,
//   - broken acronyms (such as Idresponse, Idrequest, Idoptions, Apikey, Oauth, Mcp, Url),
//   - repeated consecutive words in exported names (e.g. ParamsParams, ResultResult, ItemItem),
//   - exported methods starting with HTTP verbs Post, Put, or Patch,
//   - exported methods whose name contains their own service or subpackage name,
//   - parameter or result types shared across different services outside a short documented allowlist,
//   - parameters named iD, and
//   - type doc comments that merely repeat the type name or appear truncated mid-sentence.
func TestPublicNamingConventions(t *testing.T) {
	t.Parallel()

	brokenAcronymRe := regexp.MustCompile(`(Idresponse|Idrequest|Idoptions|Id[a-z]|Apikey|Oauth|Mcp|Url[A-Z]|Sso[A-Z]|Doi[A-Z]|Sms[A-Z]|Smtp[A-Z])`)
	brokenParamPrefixRe := regexp.MustCompile(`^[a-z][A-Z]`)
	httpVerbPrefixRe := regexp.MustCompile(`^(Post|Put|Patch)[A-Z]`)

	// Short documented allowlist of genuinely shared/generic types that may appear
	// in parameters or results of more than one *Service.
	sharedServiceTypeAllowlist := map[string]string{
		"Response":            "HTTP response metadata wrapper returned by every operation",
		"Page":                "generic paginated result envelope",
		"PutPresignedOptions": "shared options for presigned PUT uploads",
		"SuccessResult":       "minimal {success: bool} response shared by status and delete endpoints",
		"UsageSummary":        "usage summary object returned identically by Org and Projects usage endpoints",
		"UsageByEntity":       "entity usage object returned identically by Org and Projects usage endpoints",
	}

	dirs := []string{".", "composiotest"}
	fset := token.NewFileSet()
	var violations []string

	// typeToServices tracks local exported type names used in parameters/results
	// of exported methods on each *<Name>Service in the root package.
	typeToServices := map[string]map[string]bool{}

	checkIdent := func(file, kind, name string) {
		if len(name) > 50 {
			violations = append(violations, fmt.Sprintf("%s: exported %s %q exceeds 50 chars (%d)", file, kind, name, len(name)))
		}
		if m := brokenAcronymRe.FindString(name); m != "" {
			// Allow legitimate English words like "Identity", "Idle", "Idempotency", "Identifier".
			if !strings.Contains(name, "Identity") &&
				!strings.Contains(name, "Idle") &&
				!strings.Contains(name, "Idempotency") &&
				!strings.Contains(name, "Identifier") &&
				!strings.Contains(name, "Idea") {
				violations = append(violations, fmt.Sprintf("%s: exported %s %q contains broken acronym %q", file, kind, name, m))
			}
		}
		words := splitCamelWords(name)
		for i := 1; i < len(words); i++ {
			if strings.EqualFold(words[i], words[i-1]) {
				violations = append(violations, fmt.Sprintf("%s: exported %s %q repeats consecutive word %q", file, kind, name, words[i]))
			}
		}
	}

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir(%s): %v", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			fullPath := filepath.Join(dir, entry.Name())
			file, err := parser.ParseFile(fset, fullPath, nil, parser.ParseComments)
			if err != nil {
				t.Fatalf("ParseFile(%s): %v", fullPath, err)
			}

			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							if !s.Name.IsExported() {
								continue
							}
							checkIdent(fullPath, "type", s.Name.Name)
							docText := strings.TrimSpace(d.Doc.Text())
							if s.Doc != nil && strings.TrimSpace(s.Doc.Text()) != "" {
								docText = strings.TrimSpace(s.Doc.Text())
							}
							if strings.HasPrefix(docText, s.Name.Name+" represents "+s.Name.Name) {
								violations = append(violations, fmt.Sprintf("%s: type %s has tautological doc comment %q", fullPath, s.Name.Name, docText))
							}
							firstLine := strings.Split(docText, "\n")[0]
							if firstLine != "" && !strings.HasSuffix(firstLine, ".") && !strings.HasSuffix(firstLine, ":") && !strings.HasSuffix(firstLine, ")") {
								// Multi-line sentences are fine; only flag single-line comments missing terminal punctuation.
								if !strings.Contains(docText, "\n") {
									violations = append(violations, fmt.Sprintf("%s: type %s doc comment looks truncated: %q", fullPath, s.Name.Name, firstLine))
								}
							}
						case *ast.ValueSpec:
							for _, n := range s.Names {
								if n.IsExported() {
									checkIdent(fullPath, "value", n.Name)
								}
							}
						}
					}
				case *ast.FuncDecl:
					if d.Name.IsExported() {
						checkIdent(fullPath, "func/method", d.Name.Name)
						// Exported methods must not start with Post, Put, or Patch.
						// Exception: PutPresigned is an explicit HTTP PUT presigned upload helper.
						if d.Recv != nil && httpVerbPrefixRe.MatchString(d.Name.Name) && d.Name.Name != "PutPresigned" {
							violations = append(violations, fmt.Sprintf("%s: exported method %q starts with HTTP verb", fullPath, d.Name.Name))
						}
						if d.Recv != nil {
							recvName := receiverTypeName(d.Recv)
							if dir == "." && strings.HasSuffix(recvName, "Service") {
								svcBase := strings.TrimSuffix(recvName, "Service")
								if svcBase != "" && strings.Contains(strings.ToLower(d.Name.Name), strings.ToLower(svcBase)) {
									violations = append(violations, fmt.Sprintf("%s: method %s.%s repeats service name %q", fullPath, recvName, d.Name.Name, svcBase))
								}
								for _, ty := range collectLocalExportedTypes(d.Type.Params) {
									if typeToServices[ty] == nil {
										typeToServices[ty] = map[string]bool{}
									}
									typeToServices[ty][recvName] = true
								}
								for _, ty := range collectLocalExportedTypes(d.Type.Results) {
									if typeToServices[ty] == nil {
										typeToServices[ty] = map[string]bool{}
									}
									typeToServices[ty][recvName] = true
								}
							}
						}
					}
					if d.Type.Params != nil {
						for _, field := range d.Type.Params.List {
							for _, pn := range field.Names {
								if pn.Name == "iD" || brokenParamPrefixRe.MatchString(pn.Name) {
									violations = append(violations, fmt.Sprintf("%s: func %s has parameter %q starting with broken acronym", fullPath, d.Name.Name, pn.Name))
								}
							}
						}
					}
				}
			}
		}
	}

	for ty, svcs := range typeToServices {
		if len(svcs) <= 1 {
			continue
		}
		if _, ok := sharedServiceTypeAllowlist[ty]; ok {
			continue
		}
		names := make([]string, 0, len(svcs))
		for s := range svcs {
			names = append(names, s)
		}
		slices.Sort(names)
		violations = append(violations, fmt.Sprintf("cross-service type %q used by %s (split per service or justify in sharedServiceTypeAllowlist)", ty, strings.Join(names, ", ")))
	}

	if len(violations) > 0 {
		slices.Sort(violations)
		t.Fatalf("public naming convention violations:\n%s", strings.Join(violations, "\n"))
	}
}

// receiverTypeName extracts the base type identifier of a method receiver.
func receiverTypeName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	expr := recv.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if idx, ok := expr.(*ast.IndexExpr); ok {
		expr = idx.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

// collectLocalExportedTypes returns all unqualified exported type identifiers referenced in fields.
func collectLocalExportedTypes(fields *ast.FieldList) []string {
	if fields == nil {
		return nil
	}
	var out []string
	var walk func(ast.Expr)
	walk = func(e ast.Expr) {
		switch x := e.(type) {
		case *ast.Ident:
			if x.IsExported() {
				out = append(out, x.Name)
			}
		case *ast.StarExpr:
			walk(x.X)
		case *ast.ArrayType:
			walk(x.Elt)
		case *ast.MapType:
			walk(x.Key)
			walk(x.Value)
		case *ast.Ellipsis:
			walk(x.Elt)
		case *ast.IndexExpr:
			walk(x.X)
			walk(x.Index)
		case *ast.IndexListExpr:
			walk(x.X)
			for _, idx := range x.Indices {
				walk(idx)
			}
		}
	}
	for _, f := range fields.List {
		walk(f.Type)
	}
	return out
}

// splitCamelWords splits a CamelCase identifier into its component words, preserving acronyms.
func splitCamelWords(s string) []string {
	runes := []rune(s)
	var words []string
	start := 0
	for i := 1; i < len(runes); i++ {
		prev, cur := runes[i-1], runes[i]
		nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
		if unicode.IsUpper(cur) && (unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextIsLower)) {
			words = append(words, string(runes[start:i]))
			start = i
		}
	}
	if start < len(runes) {
		words = append(words, string(runes[start:]))
	}
	return words
}
