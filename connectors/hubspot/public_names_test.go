package hubspot_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
	"unicode"
)

// TestPublicNamingConventions enforces idiomatic Go public naming across the
// package using go/ast:
//   - no exported name longer than 50 characters;
//   - no broken acronyms (Id, Api, Url, Gdpr, Md5, Http, Json, Crm, Oauth);
//   - no method starting with Post, Put, or Patch;
//   - no parameter named iD;
//   - no type comment that simply repeats the type name ("X represents X in the API");
//   - no repeated consecutive words (ParamsParams, ResultResult, ItemItem);
//   - no exported type ending in a digit;
//   - no service method repeating its own service name.
func TestPublicNamingConventions(t *testing.T) {
	t.Parallel()

	brokenAcronyms := []string{
		"Id", "Api", "Url", "Sso", "Doi", "Sms", "Mcp", "Smtp", "Gdpr", "Md5", "Http", "Json", "Oauth",
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	var violations []string
	checkName := func(kind, name string) {
		if len(name) > 50 {
			violations = append(violations, fmt.Sprintf("%s %q exceeds 50 chars (%d)", kind, name, len(name)))
		}
		words := splitIdentWords(name)
		for i, w := range words {
			for _, bad := range brokenAcronyms {
				if w == bad {
					violations = append(violations, fmt.Sprintf("%s %q has broken acronym %q", kind, name, bad))
				}
			}
			if i > 0 && strings.EqualFold(words[i-1], w) {
				violations = append(violations, fmt.Sprintf("%s %q repeats word %q", kind, name, w))
			}
		}
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(fset, entry.Name(), nil, parser.ParseComments)
		if parseErr != nil {
			t.Fatalf("ParseFile(%s): %v", entry.Name(), parseErr)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || !ts.Name.IsExported() {
						continue
					}
					name := ts.Name.Name
					checkName("type", name)
					if last := rune(name[len(name)-1]); unicode.IsDigit(last) {
						violations = append(violations, fmt.Sprintf("type %q ends in a digit", name))
					}
					doc := ts.Doc
					if doc == nil {
						doc = d.Doc
					}
					if doc != nil {
						text := strings.TrimSpace(doc.Text())
						if strings.Contains(text, name+" represents "+name) || strings.HasSuffix(text, "...") {
							violations = append(violations, fmt.Sprintf("type %q has tautological or truncated doc comment", name))
						}
					}
				}
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				name := d.Name.Name
				checkName("func", name)
				for _, prefix := range []string{"Post", "Put", "Patch"} {
					if strings.HasPrefix(name, prefix) {
						violations = append(violations, fmt.Sprintf("method/func %q starts with HTTP verb %q", name, prefix))
					}
				}
				if d.Recv != nil && len(d.Recv.List) > 0 {
					recvName := receiverTypeName(d.Recv.List[0].Type)
					if svc, ok := strings.CutSuffix(recvName, "Service"); ok && svc != "" {
						if strings.Contains(name, svc) {
							violations = append(violations, fmt.Sprintf("method %s.%s repeats service name %q", recvName, name, svc))
						}
					}
				}
				if d.Type.Params != nil {
					for _, p := range d.Type.Params.List {
						for _, pn := range p.Names {
							if pn.Name == "iD" {
								violations = append(violations, fmt.Sprintf("func %q has parameter named iD", name))
							}
						}
					}
				}
			}
		}
	}

	if len(violations) > 0 {
		t.Fatalf("public naming violations:\n%s", strings.Join(violations, "\n"))
	}
}

// splitIdentWords splits a Go identifier into case-preserved words on
// camelCase/acronym boundaries.
func splitIdentWords(ident string) []string {
	runes := []rune(ident)
	var words []string
	start := 0
	for i := 1; i < len(runes); i++ {
		prev := runes[i-1]
		curr := runes[i]
		nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
		if (unicode.IsLower(prev) && unicode.IsUpper(curr)) ||
			(unicode.IsUpper(prev) && unicode.IsUpper(curr) && nextLower) {
			words = append(words, string(runes[start:i]))
			start = i
		}
	}
	if start < len(runes) {
		words = append(words, string(runes[start:]))
	}
	return words
}

// receiverTypeName extracts the base type identifier from a method receiver.
func receiverTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiverTypeName(t.X)
	case *ast.IndexExpr:
		return receiverTypeName(t.X)
	case *ast.Ident:
		return t.Name
	default:
		return ""
	}
}
