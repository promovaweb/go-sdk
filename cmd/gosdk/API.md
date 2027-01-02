# Referência Completa de API — `github.com/promovaweb/go-sdk/cmd/gosdk`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 9 tipo(s), 0 função(ões), 0 método(s), 1 constante(s), 0 variável(is)

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/cmd/gosdk"
```

Command gosdk manages the Promovaweb Go SDK multi-module monorepo.
It uses only the Go standard library and runs 100% offline.

### Constantes

- `Version` = `"v0.6.0"`: Version is the current release version of the gosdk CLI.

### Tipos

#### `type APICatalogReport` (struct)

```go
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
```

APICatalogReport is the root JSON schema written to api-catalog.json.

**Campos:**

- `Version` (`string`) — tag ``json:"version"``
- `ModuleCount` (`int`) — tag ``json:"module_count"``
- `TotalPackages` (`int`) — tag ``json:"total_packages"``
- `TotalTypes` (`int`) — tag ``json:"total_types"``
- `TotalFuncs` (`int`) — tag ``json:"total_funcs"``
- `TotalMethods` (`int`) — tag ``json:"total_methods"``
- `TotalConsts` (`int`) — tag ``json:"total_consts"``
- `TotalVars` (`int`) — tag ``json:"total_vars"``
- `Modules` (`[]ModuleAPIDoc`) — tag ``json:"modules"``

#### `type FieldAPIDoc` (struct)

```go
type FieldAPIDoc struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Tag  string `json:"tag,omitempty"`
	Doc  string `json:"doc,omitempty"`
}
```

FieldAPIDoc describes an exported struct field, embedded field, or interface method/embed.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Type` (`string`) — tag ``json:"type"``
- `Tag` (`string`) — tag ``json:"tag,omitempty"``
- `Doc` (`string`) — tag ``json:"doc,omitempty"``

#### `type FuncAPIDoc` (struct)

```go
type FuncAPIDoc struct {
	Name      string        `json:"name"`
	Signature string        `json:"signature"`
	Params    []ParamAPIDoc `json:"params,omitempty"`
	Results   []ParamAPIDoc `json:"results,omitempty"`
	Doc       string        `json:"doc,omitempty"`
}
```

FuncAPIDoc describes an exported function or type constructor.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Signature` (`string`) — tag ``json:"signature"``
- `Params` (`[]ParamAPIDoc`) — tag ``json:"params,omitempty"``
- `Results` (`[]ParamAPIDoc`) — tag ``json:"results,omitempty"``
- `Doc` (`string`) — tag ``json:"doc,omitempty"``

#### `type MethodAPIDoc` (struct)

```go
type MethodAPIDoc struct {
	Receiver  string        `json:"receiver"`
	Name      string        `json:"name"`
	Signature string        `json:"signature"`
	Params    []ParamAPIDoc `json:"params,omitempty"`
	Results   []ParamAPIDoc `json:"results,omitempty"`
	Doc       string        `json:"doc,omitempty"`
}
```

MethodAPIDoc describes an exported method attached to a type.

**Campos:**

- `Receiver` (`string`) — tag ``json:"receiver"``
- `Name` (`string`) — tag ``json:"name"``
- `Signature` (`string`) — tag ``json:"signature"``
- `Params` (`[]ParamAPIDoc`) — tag ``json:"params,omitempty"``
- `Results` (`[]ParamAPIDoc`) — tag ``json:"results,omitempty"``
- `Doc` (`string`) — tag ``json:"doc,omitempty"``

#### `type ModuleAPIDoc` (struct)

```go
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
```

ModuleAPIDoc describes all exported symbols of a single Go module.

**Campos:**

- `Path` (`string`) — tag ``json:"path"``
- `ImportPath` (`string`) — tag ``json:"import_path"``
- `APIDocPath` (`string`) — tag ``json:"api_doc_path"``
- `PackageCount` (`int`) — tag ``json:"package_count"``
- `TypeCount` (`int`) — tag ``json:"type_count"``
- `FuncCount` (`int`) — tag ``json:"func_count"``
- `MethodCount` (`int`) — tag ``json:"method_count"``
- `ConstCount` (`int`) — tag ``json:"const_count"``
- `VarCount` (`int`) — tag ``json:"var_count"``
- `Packages` (`[]PackageAPIDoc`) — tag ``json:"packages"``

#### `type PackageAPIDoc` (struct)

```go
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
```

PackageAPIDoc describes all exported symbols of a single Go package.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `ImportPath` (`string`) — tag ``json:"import_path"``
- `SubPath` (`string`) — tag ``json:"sub_path"``
- `Doc` (`string`) — tag ``json:"doc,omitempty"``
- `Consts` (`[]ValueAPIDoc`) — tag ``json:"consts,omitempty"``
- `Vars` (`[]ValueAPIDoc`) — tag ``json:"vars,omitempty"``
- `Funcs` (`[]FuncAPIDoc`) — tag ``json:"funcs,omitempty"``
- `Types` (`[]TypeAPIDoc`) — tag ``json:"types,omitempty"``

#### `type ParamAPIDoc` (struct)

```go
type ParamAPIDoc struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
}
```

ParamAPIDoc describes a function or method parameter or return value.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``
- `Type` (`string`) — tag ``json:"type"``

#### `type TypeAPIDoc` (struct)

```go
type TypeAPIDoc struct {
	Name         string         `json:"name"`
	Kind         string         `json:"kind"`
	Signature    string         `json:"signature"`
	Doc          string         `json:"doc,omitempty"`
	Fields       []FieldAPIDoc  `json:"fields,omitempty"`
	Constructors []FuncAPIDoc   `json:"constructors,omitempty"`
	Methods      []MethodAPIDoc `json:"methods,omitempty"`
}
```

TypeAPIDoc describes an exported Go type.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Kind` (`string`) — tag ``json:"kind"``
- `Signature` (`string`) — tag ``json:"signature"``
- `Doc` (`string`) — tag ``json:"doc,omitempty"``
- `Fields` (`[]FieldAPIDoc`) — tag ``json:"fields,omitempty"``
- `Constructors` (`[]FuncAPIDoc`) — tag ``json:"constructors,omitempty"``
- `Methods` (`[]MethodAPIDoc`) — tag ``json:"methods,omitempty"``

#### `type ValueAPIDoc` (struct)

```go
type ValueAPIDoc struct {
	Names []string `json:"names"`
	Type  string   `json:"type,omitempty"`
	Value string   `json:"value,omitempty"`
	Doc   string   `json:"doc,omitempty"`
}
```

ValueAPIDoc describes an exported const or var declaration.

**Campos:**

- `Names` (`[]string`) — tag ``json:"names"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `Value` (`string`) — tag ``json:"value,omitempty"``
- `Doc` (`string`) — tag ``json:"doc,omitempty"``

