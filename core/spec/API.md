# Referência Completa de API — `github.com/promovaweb/go-sdk/core/spec`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 5 função(ões), 1 método(s), 5 constante(s), 4 variável(is)

## Pacote `spec`

```go
import "github.com/promovaweb/go-sdk/core/spec"
```

Package spec fornece parser, validador, calculador de progresso e gerador de
índice para especificações técnicas em Markdown com frontmatter YAML,
utilizando exclusivamente a biblioteca padrão do Go.

### Constantes

- `StatusBlocked` = `"blocked"`: Status válidos para uma especificação.
- `StatusDone` = `"done"`: Status válidos para uma especificação.
- `StatusDraft` = `"draft"`: Status válidos para uma especificação.
- `StatusInProgress` = `"in_progress"`: Status válidos para uma especificação.
- `StatusReady` = `"ready"`: Status válidos para uma especificação.

### Variáveis e Erros

- `ErrInvalidFrontmatter`: Erros sentinela retornados pelo parser e carregador.
- `ErrNilFS`: Erros sentinela retornados pelo parser e carregador.
- `ErrNilReader`: Erros sentinela retornados pelo parser e carregador.
- `ErrUnclosedFrontmatter`: Erros sentinela retornados pelo parser e carregador.

### Funções

```go
func RenderIndex(docs []*Document) string
```

- **Parâmetros:** `docs []*Document`
- **Retornos:** `string`

RenderIndex gera uma tabela Markdown limpa listando as especificações informadas.

### Tipos

#### `type Document` (struct)

```go
type Document struct {
	ID            string
	Slug          string
	Title         string
	Status        string
	TargetRelease string
	Modules       []string
	Meta          map[string]string
	Body          string
	Tasks         []Task
	Progress      Progress
}
```

Document representa uma especificação Markdown com frontmatter YAML e checklist de tarefas.

**Campos:**

- `ID` (`string`)
- `Slug` (`string`)
- `Title` (`string`)
- `Status` (`string`)
- `TargetRelease` (`string`)
- `Modules` (`[]string`)
- `Meta` (`map[string]string`)
- `Body` (`string`)
- `Tasks` (`[]Task`)
- `Progress` (`Progress`)

**Construtores:**

```go
func LoadDir(fsys fs.FS, dir string) ([]*Document, error)
```

- **Parâmetros:** `fsys fs.FS`, `dir string`
- **Retornos:** `[]*Document`, `error`

LoadDir carrega todos os arquivos .md de dir em fsys, retornando-os ordenados por ID.

```go
func Parse(r io.Reader) (*Document, error)
```

- **Parâmetros:** `r io.Reader`
- **Retornos:** `*Document`, `error`

Parse lê uma especificação Markdown com frontmatter YAML opcional de r.

```go
func ParseFile(filePath string) (*Document, error)
```

- **Parâmetros:** `filePath string`
- **Retornos:** `*Document`, `error`

ParseFile lê e faz parsing de uma especificação a partir de um arquivo em disco.

#### `type Progress` (struct)

```go
type Progress struct {
	Total   int
	Done    int
	Pending int
	Percent float64
}
```

Progress agrega as métricas de conclusão das tarefas de um Document.

**Campos:**

- `Total` (`int`)
- `Done` (`int`)
- `Pending` (`int`)
- `Percent` (`float64`)

#### `type Task` (struct)

```go
type Task struct {
	Text string
	Done bool
	Line int
}
```

Task representa um item de checklist Markdown (- [ ] / - [x] / - [X]).

**Campos:**

- `Text` (`string`)
- `Done` (`bool`)
- `Line` (`int`)

#### `type ValidationError` (struct)

```go
type ValidationError struct {
	Field   string
	Message string
}
```

ValidationError descreve uma violação de regra de validação em um Document.

**Campos:**

- `Field` (`string`)
- `Message` (`string`)

**Construtores:**

```go
func Validate(doc *Document) []ValidationError
```

- **Parâmetros:** `doc *Document`
- **Retornos:** `[]ValidationError`

Validate verifica se os campos obrigatórios do Document estão preenchidos e se Status é válido.

**Métodos:**

```go
func (e ValidationError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

