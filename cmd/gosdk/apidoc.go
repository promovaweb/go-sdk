package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// APICatalogReport is the root JSON schema written to api-catalog.json.
type APICatalogReport struct {
	Version       string         `json:"version"`
	ModuleCount   int            `json:"module_count"`
	TotalPackages int            `json:"total_packages"`
	TotalTypes    int            `json:"total_types"`
	TotalFuncs    int            `json:"total_funcs"`
	TotalMethods  int            `json:"total_methods"`
	TotalConsts   int            `json:"total_consts"`
	TotalVars     int            `json:"total_vars"`
	Modules       []ModuleAPIDoc `json:"modules"`
}

// ModuleAPIDoc describes all exported symbols of a single Go module.
type ModuleAPIDoc struct {
	Path         string          `json:"path"`
	ImportPath   string          `json:"import_path"`
	APIDocPath   string          `json:"api_doc_path"`
	PackageCount int             `json:"package_count"`
	TypeCount    int             `json:"type_count"`
	FuncCount    int             `json:"func_count"`
	MethodCount  int             `json:"method_count"`
	ConstCount   int             `json:"const_count"`
	VarCount     int             `json:"var_count"`
	Packages     []PackageAPIDoc `json:"packages"`
}

// PackageAPIDoc describes all exported symbols of a single Go package.
type PackageAPIDoc struct {
	Name       string        `json:"name"`
	ImportPath string        `json:"import_path"`
	SubPath    string        `json:"sub_path"`
	Doc        string        `json:"doc,omitempty"`
	Consts     []ValueAPIDoc `json:"consts,omitempty"`
	Vars       []ValueAPIDoc `json:"vars,omitempty"`
	Funcs      []FuncAPIDoc  `json:"funcs,omitempty"`
	Types      []TypeAPIDoc  `json:"types,omitempty"`
}

// ValueAPIDoc describes an exported const or var declaration.
type ValueAPIDoc struct {
	Names []string `json:"names"`
	Type  string   `json:"type,omitempty"`
	Value string   `json:"value,omitempty"`
	Doc   string   `json:"doc,omitempty"`
}

// ParamAPIDoc describes a function or method parameter or return value.
type ParamAPIDoc struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
}

// FuncAPIDoc describes an exported function or type constructor.
type FuncAPIDoc struct {
	Name      string        `json:"name"`
	Signature string        `json:"signature"`
	Params    []ParamAPIDoc `json:"params,omitempty"`
	Results   []ParamAPIDoc `json:"results,omitempty"`
	Doc       string        `json:"doc,omitempty"`
}

// MethodAPIDoc describes an exported method attached to a type.
type MethodAPIDoc struct {
	Receiver  string        `json:"receiver"`
	Name      string        `json:"name"`
	Signature string        `json:"signature"`
	Params    []ParamAPIDoc `json:"params,omitempty"`
	Results   []ParamAPIDoc `json:"results,omitempty"`
	Doc       string        `json:"doc,omitempty"`
}

// FieldAPIDoc describes an exported struct field, embedded field, or interface method/embed.
type FieldAPIDoc struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Tag  string `json:"tag,omitempty"`
	Doc  string `json:"doc,omitempty"`
}

// TypeAPIDoc describes an exported Go type.
type TypeAPIDoc struct {
	Name         string         `json:"name"`
	Kind         string         `json:"kind"`
	Signature    string         `json:"signature"`
	Doc          string         `json:"doc,omitempty"`
	Fields       []FieldAPIDoc  `json:"fields,omitempty"`
	Constructors []FuncAPIDoc   `json:"constructors,omitempty"`
	Methods      []MethodAPIDoc `json:"methods,omitempty"`
}

func runAPIDoc(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("apidoc", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "repository root directory")
	writeFile := fs.Bool("write", false, "write <module>/API.md and api-catalog.json to disk")
	outCatalog := fs.String("out-catalog", "", "custom output path for api-catalog.json when --write is set")

	pos, err := parseInterspersed(fs, args, map[string]bool{"write": true})
	if err != nil {
		return fmt.Errorf("apidoc: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("apidoc: unexpected argument %q", pos[0])
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		return fmt.Errorf("apidoc: resolve root: %w", err)
	}

	report, err := buildAPICatalogReport(absRoot)
	if err != nil {
		return fmt.Errorf("apidoc: %w", err)
	}

	if !*writeFile {
		fmt.Fprintf(stdout, "modules=%d packages=%d types=%d funcs=%d methods=%d consts=%d vars=%d\n",
			report.ModuleCount,
			report.TotalPackages,
			report.TotalTypes,
			report.TotalFuncs,
			report.TotalMethods,
			report.TotalConsts,
			report.TotalVars,
		)
		return nil
	}

	for _, mod := range report.Modules {
		apiPath := filepath.Join(absRoot, filepath.FromSlash(mod.APIDocPath))
		content := renderModuleAPIMarkdown(mod)
		if err := os.WriteFile(apiPath, []byte(content), 0o644); err != nil {
			return fmt.Errorf("apidoc: write %q: %w", apiPath, err)
		}
	}

	target := strings.TrimSpace(*outCatalog)
	if target == "" {
		target = filepath.Join(absRoot, "api-catalog.json")
	}
	if err := writeAPICatalogJSON(target, report); err != nil {
		return fmt.Errorf("apidoc: %w", err)
	}

	fmt.Fprintf(stdout, "wrote %d API.md files and %s (packages=%d types=%d funcs=%d methods=%d)\n",
		report.ModuleCount, target, report.TotalPackages, report.TotalTypes, report.TotalFuncs, report.TotalMethods)
	return nil
}

func writeAPICatalogJSON(target string, report APICatalogReport) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create parent dir for %q: %w", target, err)
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal api-catalog json: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return fmt.Errorf("write %q: %w", target, err)
	}
	return nil
}

func buildAPICatalogReport(rootDir string) (APICatalogReport, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return APICatalogReport{}, fmt.Errorf("resolve root: %w", err)
	}

	mods, err := discoverGoMods(absRoot)
	if err != nil {
		return APICatalogReport{}, err
	}

	report := APICatalogReport{
		Version: Version,
		Modules: make([]ModuleAPIDoc, 0, len(mods)),
	}
	for _, m := range mods {
		modDir := filepath.Dir(m.FileAbsPath)
		modDoc, err := extractModuleAPI(absRoot, modDir, m.Module)
		if err != nil {
			return APICatalogReport{}, fmt.Errorf("extract %s: %w", m.Path, err)
		}
		report.Modules = append(report.Modules, modDoc)
		report.ModuleCount++
		report.TotalPackages += modDoc.PackageCount
		report.TotalTypes += modDoc.TypeCount
		report.TotalFuncs += modDoc.FuncCount
		report.TotalMethods += modDoc.MethodCount
		report.TotalConsts += modDoc.ConstCount
		report.TotalVars += modDoc.VarCount
	}

	return report, nil
}

// extractModuleAPI parses all exported Go declarations inside modDir using stdlib AST/doc packages.
func extractModuleAPI(repoRoot, modDir, importPath string) (ModuleAPIDoc, error) {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return ModuleAPIDoc{}, err
	}
	absMod, err := filepath.Abs(modDir)
	if err != nil {
		return ModuleAPIDoc{}, err
	}

	relMod, err := filepath.Rel(absRoot, absMod)
	if err != nil {
		relMod = absMod
	}
	relMod = filepath.ToSlash(relMod)
	if relMod == "" {
		relMod = "."
	}

	apiDocPath := "API.md"
	if relMod != "." {
		apiDocPath = relMod + "/API.md"
	}

	var pkgDirs []string
	err = filepath.WalkDir(absMod, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		if path != absMod {
			if name == ".git" || name == "testdata" || name == "vendor" || name == "internal" {
				return filepath.SkipDir
			}
			// Skip nested independent submodules.
			if fileExists(filepath.Join(path, "go.mod")) {
				return filepath.SkipDir
			}
		}
		hasGo, err := dirHasNonTestGoFiles(path)
		if err != nil {
			return err
		}
		if hasGo {
			pkgDirs = append(pkgDirs, path)
		}
		return nil
	})
	if err != nil {
		return ModuleAPIDoc{}, err
	}
	sort.Strings(pkgDirs)

	modDoc := ModuleAPIDoc{
		Path:       relMod,
		ImportPath: importPath,
		APIDocPath: apiDocPath,
		Packages:   make([]PackageAPIDoc, 0, len(pkgDirs)),
	}

	for _, dir := range pkgDirs {
		subRel, err := filepath.Rel(absMod, dir)
		if err != nil {
			return ModuleAPIDoc{}, err
		}
		subRel = filepath.ToSlash(subRel)
		pkgImport := importPath
		if subRel != "." {
			pkgImport = strings.TrimRight(importPath, "/") + "/" + subRel
		}

		fset := token.NewFileSet()
		filter := func(info fs.FileInfo) bool {
			name := info.Name()
			return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
		}
		pkgs, err := parser.ParseDir(fset, dir, filter, parser.ParseComments)
		if err != nil {
			return ModuleAPIDoc{}, fmt.Errorf("parse dir %s: %w", dir, err)
		}

		pkgNames := make([]string, 0, len(pkgs))
		for name := range pkgs {
			if strings.HasSuffix(name, "_test") {
				continue
			}
			pkgNames = append(pkgNames, name)
		}
		sort.Strings(pkgNames)

		for _, name := range pkgNames {
			astPkg := pkgs[name]
			docPkg := doc.New(astPkg, pkgImport, doc.AllDecls)
			pkgDoc := buildPackageAPIDoc(fset, pkgImport, subRel, docPkg)
			modDoc.Packages = append(modDoc.Packages, pkgDoc)
			modDoc.PackageCount++
			modDoc.ConstCount += len(pkgDoc.Consts)
			modDoc.VarCount += len(pkgDoc.Vars)
			modDoc.FuncCount += len(pkgDoc.Funcs)
			modDoc.TypeCount += len(pkgDoc.Types)
			for _, t := range pkgDoc.Types {
				modDoc.FuncCount += len(t.Constructors)
				modDoc.MethodCount += len(t.Methods)
			}
		}
	}

	return modDoc, nil
}

func dirHasNonTestGoFiles(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			return true, nil
		}
	}
	return false, nil
}

func buildPackageAPIDoc(fset *token.FileSet, importPath, subPath string, docPkg *doc.Package) PackageAPIDoc {
	pkgDoc := PackageAPIDoc{
		Name:       docPkg.Name,
		ImportPath: importPath,
		SubPath:    subPath,
		Doc:        cleanDoc(docPkg.Doc),
	}

	for _, c := range docPkg.Consts {
		vals := extractValues(fset, c, true)
		pkgDoc.Consts = append(pkgDoc.Consts, vals...)
	}
	sort.Slice(pkgDoc.Consts, func(i, j int) bool {
		return strings.Join(pkgDoc.Consts[i].Names, ",") < strings.Join(pkgDoc.Consts[j].Names, ",")
	})

	for _, v := range docPkg.Vars {
		vals := extractValues(fset, v, false)
		pkgDoc.Vars = append(pkgDoc.Vars, vals...)
	}
	sort.Slice(pkgDoc.Vars, func(i, j int) bool {
		return strings.Join(pkgDoc.Vars[i].Names, ",") < strings.Join(pkgDoc.Vars[j].Names, ",")
	})

	for _, fn := range docPkg.Funcs {
		if !ast.IsExported(fn.Name) {
			continue
		}
		pkgDoc.Funcs = append(pkgDoc.Funcs, buildFuncAPIDoc(fset, fn))
	}
	sort.Slice(pkgDoc.Funcs, func(i, j int) bool {
		return pkgDoc.Funcs[i].Name < pkgDoc.Funcs[j].Name
	})

	for _, t := range docPkg.Types {
		if !ast.IsExported(t.Name) {
			continue
		}
		td := buildTypeAPIDoc(fset, t)
		pkgDoc.Types = append(pkgDoc.Types, td)
	}
	sort.Slice(pkgDoc.Types, func(i, j int) bool {
		return pkgDoc.Types[i].Name < pkgDoc.Types[j].Name
	})

	return pkgDoc
}

func extractValues(fset *token.FileSet, val *doc.Value, includeValue bool) []ValueAPIDoc {
	var out []ValueAPIDoc
	if val.Decl == nil {
		return out
	}
	for _, spec := range val.Decl.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		var names []string
		for _, id := range vs.Names {
			if ast.IsExported(id.Name) {
				names = append(names, id.Name)
			}
		}
		if len(names) == 0 {
			continue
		}
		typeStr := ""
		if vs.Type != nil {
			typeStr = formatNode(fset, vs.Type)
		}
		valStr := ""
		if includeValue && len(vs.Values) > 0 {
			parts := make([]string, 0, len(vs.Values))
			for _, expr := range vs.Values {
				parts = append(parts, formatNode(fset, expr))
			}
			valStr = strings.Join(parts, ", ")
		}
		docText := cleanDoc(vs.Doc.Text())
		if docText == "" {
			docText = cleanDoc(val.Doc)
		}
		out = append(out, ValueAPIDoc{
			Names: names,
			Type:  typeStr,
			Value: valStr,
			Doc:   docText,
		})
	}
	return out
}

func buildFuncAPIDoc(fset *token.FileSet, fn *doc.Func) FuncAPIDoc {
	sig := ""
	var params, results []ParamAPIDoc
	if fn.Decl != nil {
		sig = formatFuncSignature(fset, fn.Decl)
		if fn.Decl.Type != nil {
			params = extractFieldListParams(fset, fn.Decl.Type.Params)
			results = extractFieldListParams(fset, fn.Decl.Type.Results)
		}
	}
	return FuncAPIDoc{
		Name:      fn.Name,
		Signature: sig,
		Params:    params,
		Results:   results,
		Doc:       cleanDoc(fn.Doc),
	}
}

func buildMethodAPIDoc(fset *token.FileSet, fn *doc.Func) MethodAPIDoc {
	sig := ""
	var params, results []ParamAPIDoc
	if fn.Decl != nil {
		sig = formatFuncSignature(fset, fn.Decl)
		if fn.Decl.Type != nil {
			params = extractFieldListParams(fset, fn.Decl.Type.Params)
			results = extractFieldListParams(fset, fn.Decl.Type.Results)
		}
	}
	return MethodAPIDoc{
		Receiver:  fn.Recv,
		Name:      fn.Name,
		Signature: sig,
		Params:    params,
		Results:   results,
		Doc:       cleanDoc(fn.Doc),
	}
}

func buildTypeAPIDoc(fset *token.FileSet, t *doc.Type) TypeAPIDoc {
	td := TypeAPIDoc{
		Name: t.Name,
		Kind: "named",
		Doc:  cleanDoc(t.Doc),
	}

	if t.Decl != nil {
		for _, spec := range t.Decl.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != t.Name {
				continue
			}
			td.Signature = "type " + formatNode(fset, ts)
			if ts.Assign.IsValid() {
				td.Kind = "alias"
			} else {
				switch typ := ts.Type.(type) {
				case *ast.StructType:
					td.Kind = "struct"
					td.Fields = extractStructFields(fset, typ)
				case *ast.InterfaceType:
					td.Kind = "interface"
					td.Fields = extractInterfaceFields(fset, typ)
				default:
					td.Kind = "named"
				}
			}
			break
		}
	}

	for _, fn := range t.Funcs {
		if !ast.IsExported(fn.Name) {
			continue
		}
		td.Constructors = append(td.Constructors, buildFuncAPIDoc(fset, fn))
	}
	sort.Slice(td.Constructors, func(i, j int) bool {
		return td.Constructors[i].Name < td.Constructors[j].Name
	})

	for _, m := range t.Methods {
		if !ast.IsExported(m.Name) {
			continue
		}
		td.Methods = append(td.Methods, buildMethodAPIDoc(fset, m))
	}
	sort.Slice(td.Methods, func(i, j int) bool {
		return td.Methods[i].Name < td.Methods[j].Name
	})

	return td
}

func extractStructFields(fset *token.FileSet, st *ast.StructType) []FieldAPIDoc {
	if st == nil || st.Fields == nil {
		return nil
	}
	var fields []FieldAPIDoc
	for _, f := range st.Fields.List {
		typeStr := formatNode(fset, f.Type)
		tag := ""
		if f.Tag != nil {
			tag = f.Tag.Value
		}
		docText := cleanDoc(f.Doc.Text())
		if docText == "" {
			docText = cleanDoc(f.Comment.Text())
		}
		if len(f.Names) == 0 {
			// Embedded field: check if exported.
			embedName := embeddedTypeName(f.Type)
			if ast.IsExported(embedName) {
				fields = append(fields, FieldAPIDoc{
					Name: embedName,
					Type: typeStr,
					Tag:  tag,
					Doc:  docText,
				})
			}
			continue
		}
		for _, id := range f.Names {
			if !ast.IsExported(id.Name) {
				continue
			}
			fields = append(fields, FieldAPIDoc{
				Name: id.Name,
				Type: typeStr,
				Tag:  tag,
				Doc:  docText,
			})
		}
	}
	return fields
}

func extractInterfaceFields(fset *token.FileSet, it *ast.InterfaceType) []FieldAPIDoc {
	if it == nil || it.Methods == nil {
		return nil
	}
	var fields []FieldAPIDoc
	for _, m := range it.Methods.List {
		typeStr := formatNode(fset, m.Type)
		docText := cleanDoc(m.Doc.Text())
		if docText == "" {
			docText = cleanDoc(m.Comment.Text())
		}
		if len(m.Names) == 0 {
			embedName := embeddedTypeName(m.Type)
			if embedName == "" || ast.IsExported(embedName) {
				fields = append(fields, FieldAPIDoc{
					Name: typeStr,
					Type: "embedded",
					Doc:  docText,
				})
			}
			continue
		}
		for _, id := range m.Names {
			if !ast.IsExported(id.Name) {
				continue
			}
			fields = append(fields, FieldAPIDoc{
				Name: id.Name,
				Type: typeStr,
				Doc:  docText,
			})
		}
	}
	return fields
}

func embeddedTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return embeddedTypeName(e.X)
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.IndexExpr:
		return embeddedTypeName(e.X)
	case *ast.IndexListExpr:
		return embeddedTypeName(e.X)
	default:
		return ""
	}
}

func extractFieldListParams(fset *token.FileSet, fl *ast.FieldList) []ParamAPIDoc {
	if fl == nil {
		return nil
	}
	var out []ParamAPIDoc
	for _, f := range fl.List {
		typeStr := formatNode(fset, f.Type)
		if len(f.Names) == 0 {
			out = append(out, ParamAPIDoc{Type: typeStr})
			continue
		}
		for _, id := range f.Names {
			out = append(out, ParamAPIDoc{
				Name: id.Name,
				Type: typeStr,
			})
		}
	}
	return out
}

func formatFuncSignature(fset *token.FileSet, fn *ast.FuncDecl) string {
	decl := &ast.FuncDecl{
		Recv: fn.Recv,
		Name: fn.Name,
		Type: fn.Type,
	}
	return strings.TrimSpace(formatNode(fset, decl))
}

func formatNode(fset *token.FileSet, node any) string {
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 4}
	if err := cfg.Fprint(&buf, fset, node); err != nil {
		return ""
	}
	return strings.TrimSpace(buf.String())
}

func cleanDoc(s string) string {
	return strings.TrimSpace(s)
}

func renderModuleAPIMarkdown(mod ModuleAPIDoc) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# Referência Completa de API — `%s`\n\n", mod.ImportPath)
	b.WriteString("> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.\n\n")
	fmt.Fprintf(&b, "- Voltar para o guia do módulo: [README.md](./README.md)\n")
	fmt.Fprintf(&b, "- Resumo: %d pacote(s), %d tipo(s), %d função(ões), %d método(s), %d constante(s), %d variável(is)\n\n",
		mod.PackageCount, mod.TypeCount, mod.FuncCount, mod.MethodCount, mod.ConstCount, mod.VarCount)

	for _, pkg := range mod.Packages {
		fmt.Fprintf(&b, "## Pacote `%s`\n\n", pkg.Name)
		fmt.Fprintf(&b, "```go\nimport %q\n```\n\n", pkg.ImportPath)
		if pkg.Doc != "" {
			fmt.Fprintf(&b, "%s\n\n", pkg.Doc)
		}

		if len(pkg.Consts) > 0 {
			b.WriteString("### Constantes\n\n")
			for _, c := range pkg.Consts {
				line := fmt.Sprintf("- `%s`", strings.Join(c.Names, ", "))
				if c.Type != "" {
					line += fmt.Sprintf(" (`%s`)", c.Type)
				}
				if c.Value != "" {
					line += fmt.Sprintf(" = `%s`", c.Value)
				}
				if c.Doc != "" {
					line += ": " + firstLine(c.Doc)
				}
				b.WriteString(line + "\n")
			}
			b.WriteString("\n")
		}

		if len(pkg.Vars) > 0 {
			b.WriteString("### Variáveis e Erros\n\n")
			for _, v := range pkg.Vars {
				line := fmt.Sprintf("- `%s`", strings.Join(v.Names, ", "))
				if v.Type != "" {
					line += fmt.Sprintf(" (`%s`)", v.Type)
				}
				if v.Doc != "" {
					line += ": " + firstLine(v.Doc)
				}
				b.WriteString(line + "\n")
			}
			b.WriteString("\n")
		}

		if len(pkg.Funcs) > 0 {
			b.WriteString("### Funções\n\n")
			for _, fn := range pkg.Funcs {
				writeFuncMarkdown(&b, fn)
			}
		}

		if len(pkg.Types) > 0 {
			b.WriteString("### Tipos\n\n")
			for _, t := range pkg.Types {
				fmt.Fprintf(&b, "#### `type %s` (%s)\n\n", t.Name, t.Kind)
				if t.Signature != "" {
					fmt.Fprintf(&b, "```go\n%s\n```\n\n", t.Signature)
				}
				if t.Doc != "" {
					fmt.Fprintf(&b, "%s\n\n", t.Doc)
				}
				if len(t.Fields) > 0 {
					if t.Kind == "interface" {
						b.WriteString("**Métodos da interface:**\n\n")
					} else {
						b.WriteString("**Campos:**\n\n")
					}
					for _, f := range t.Fields {
						line := fmt.Sprintf("- `%s` (`%s`)", f.Name, f.Type)
						if f.Tag != "" {
							line += fmt.Sprintf(" — tag `%s`", f.Tag)
						}
						if f.Doc != "" {
							line += ": " + firstLine(f.Doc)
						}
						b.WriteString(line + "\n")
					}
					b.WriteString("\n")
				}
				if len(t.Constructors) > 0 {
					b.WriteString("**Construtores:**\n\n")
					for _, fn := range t.Constructors {
						writeFuncMarkdown(&b, fn)
					}
				}
				if len(t.Methods) > 0 {
					b.WriteString("**Métodos:**\n\n")
					for _, m := range t.Methods {
						fmt.Fprintf(&b, "```go\n%s\n```\n\n", m.Signature)
						writeParamsResultsMarkdown(&b, m.Params, m.Results)
						if m.Doc != "" {
							fmt.Fprintf(&b, "%s\n\n", m.Doc)
						}
					}
				}
			}
		}
	}

	return b.String()
}

func writeFuncMarkdown(b *strings.Builder, fn FuncAPIDoc) {
	fmt.Fprintf(b, "```go\n%s\n```\n\n", fn.Signature)
	writeParamsResultsMarkdown(b, fn.Params, fn.Results)
	if fn.Doc != "" {
		fmt.Fprintf(b, "%s\n\n", fn.Doc)
	}
}

func writeParamsResultsMarkdown(b *strings.Builder, params, results []ParamAPIDoc) {
	if len(params) > 0 {
		b.WriteString("- **Parâmetros:** ")
		fmt.Fprintf(b, "%s\n", formatParamList(params))
	}
	if len(results) > 0 {
		b.WriteString("- **Retornos:** ")
		fmt.Fprintf(b, "%s\n", formatParamList(results))
	}
	if len(params) > 0 || len(results) > 0 {
		b.WriteString("\n")
	}
}

func formatParamList(params []ParamAPIDoc) string {
	parts := make([]string, 0, len(params))
	for _, p := range params {
		if p.Name != "" {
			parts = append(parts, fmt.Sprintf("`%s %s`", p.Name, p.Type))
		} else {
			parts = append(parts, fmt.Sprintf("`%s`", p.Type))
		}
	}
	return strings.Join(parts, ", ")
}

func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return strings.TrimSpace(s[:idx])
	}
	return strings.TrimSpace(s)
}
