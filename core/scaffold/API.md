# Referência Completa de API — `github.com/promovaweb/go-sdk/core/scaffold`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 8 tipo(s), 12 função(ões), 3 método(s), 3 constante(s), 4 variável(is)

## Pacote `scaffold`

```go
import "github.com/promovaweb/go-sdk/core/scaffold"
```

### Constantes

- `DefaultLeftDelim` = `"{{"`: DefaultLeftDelim é o delimitador esquerdo padrão dos templates.
- `DefaultRightDelim` = `"}}"`: DefaultRightDelim é o delimitador direito padrão dos templates.
- `DefaultTemplateSuffix` = `".tmpl"`: DefaultTemplateSuffix é o sufixo padrão removido dos arquivos renderizados.

### Variáveis e Erros

- `ErrConflict`: ErrConflict indica existência de arquivo conflitante sob política FailOnConflict.
- `ErrInvalidPlan`: ErrInvalidPlan indica um plano nulo ou inválido.
- `ErrPathTraversal`: ErrPathTraversal indica tentativa de escrita fora do diretório alvo ou uso de "..".
- `ErrTemplateRender`: ErrTemplateRender indica erro ao analisar ou executar um template.

### Funções

```go
func Camel(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

Camel converte a string para formato camelCase.

```go
func DefaultFuncMap() template.FuncMap
```

- **Retornos:** `template.FuncMap`

DefaultFuncMap retorna o mapa de funções embutidas disponíveis em templates
de conteúdo e de caminhos de arquivo.

```go
func Lower(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

Lower converte a string para minúsculas.

```go
func Pascal(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

Pascal converte a string para formato PascalCase.

```go
func Slug(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

Slug converte a string para formato kebab-case em minúsculas.

```go
func Snake(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

Snake converte a string para formato snake_case em minúsculas.

```go
func Upper(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

Upper converte a string para maiúsculas.

### Tipos

#### `type Action` (struct)

```go
type Action struct {
	Kind       ActionKind
	Source     string
	Path       string
	TargetPath string
	Content    []byte
	Mode       fs.FileMode
	Reason     string
}
```

Action descreve uma operação planejada sobre um arquivo destino.

**Campos:**

- `Kind` (`ActionKind`)
- `Source` (`string`)
- `Path` (`string`)
- `TargetPath` (`string`)
- `Content` (`[]byte`)
- `Mode` (`fs.FileMode`)
- `Reason` (`string`)

#### `type ActionKind` (named)

```go
type ActionKind string
```

ActionKind representa o tipo de operação planejada para um arquivo.

#### `type ConflictPolicy` (named)

```go
type ConflictPolicy string
```

ConflictPolicy define como lidar com arquivos que já existem no diretório alvo.

#### `type Engine` (struct)

```go
type Engine struct {
	leftDelim      string
	rightDelim     string
	templateSuffix string
	funcs          template.FuncMap
}
```

Engine renderiza árvores de templates sobre fs.FS e aplica planos no disco.

**Construtores:**

```go
func NewEngine(opts ...Option) *Engine
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Engine`

NewEngine cria um novo motor de scaffolding com helpers embutidos.

**Métodos:**

```go
func (e *Engine) Apply(plan *Plan) (*Report, error)
```

- **Parâmetros:** `plan *Plan`
- **Retornos:** `*Report`, `error`

Apply executa um plano validando path traversal, política de conflito e gravando de forma atômica.

```go
func (e *Engine) Plan(src fs.FS, targetDir string, vars map[string]any, opts PlanOptions) (*Plan, error)
```

- **Parâmetros:** `src fs.FS`, `targetDir string`, `vars map[string]any`, `opts PlanOptions`
- **Retornos:** `*Plan`, `error`

Plan percorre src, interpola caminhos e conteúdos e calcula as ações sem tocar no disco.

#### `type Option` (named)

```go
type Option func(*Engine)
```

Option configura uma instância de Engine.

**Construtores:**

```go
func WithDelims(left, right string) Option
```

- **Parâmetros:** `left string`, `right string`
- **Retornos:** `Option`

WithDelims define os delimitadores esquerdo e direito de template.

```go
func WithFuncMap(funcs template.FuncMap) Option
```

- **Parâmetros:** `funcs template.FuncMap`
- **Retornos:** `Option`

WithFuncMap adiciona ou sobrescreve funções disponíveis nos templates.

```go
func WithTemplateSuffix(suffix string) Option
```

- **Parâmetros:** `suffix string`
- **Retornos:** `Option`

WithTemplateSuffix define o sufixo de arquivos tratados como templates.

#### `type Plan` (struct)

```go
type Plan struct {
	TargetDir string
	Conflict  ConflictPolicy
	DryRun    bool
	Actions   []Action
}
```

Plan contém a lista ordenada de ações calculadas sem modificar o disco.

**Campos:**

- `TargetDir` (`string`)
- `Conflict` (`ConflictPolicy`)
- `DryRun` (`bool`)
- `Actions` (`[]Action`)

#### `type PlanOptions` (struct)

```go
type PlanOptions struct {
	Conflict ConflictPolicy
	DryRun   bool
}
```

PlanOptions controla o cálculo e a aplicação do plano.

**Campos:**

- `Conflict` (`ConflictPolicy`)
- `DryRun` (`bool`)

#### `type Report` (struct)

```go
type Report struct {
	Created []string
	Updated []string
	Skipped []string
	DryRun  bool
}
```

Report resume o resultado da execução de Apply.

**Campos:**

- `Created` (`[]string`)
- `Updated` (`[]string`)
- `Skipped` (`[]string`)
- `DryRun` (`bool`)

**Construtores:**

```go
func Apply(plan *Plan) (*Report, error)
```

- **Parâmetros:** `plan *Plan`
- **Retornos:** `*Report`, `error`

Apply executa um plano previamente calculado.

**Métodos:**

```go
func (r *Report) Total() int
```

- **Retornos:** `int`

Total retorna o total de ações processadas no relatório.

