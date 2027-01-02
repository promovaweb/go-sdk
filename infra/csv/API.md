# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/csv`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 5 tipo(s), 4 função(ões), 4 método(s), 0 constante(s), 0 variável(is)

## Pacote `csv`

```go
import "github.com/promovaweb/go-sdk/infra/csv"
```

### Funções

```go
func DetectDelimiter(sample []byte) rune
```

- **Parâmetros:** `sample []byte`
- **Retornos:** `rune`

DetectDelimiter detecta automaticamente se o CSV usa vírgula (',') ou ponto e vírgula (';')
analisando a primeira linha não vazia da amostra, com suporte a BOM UTF-8 e campos entre aspas.

```go
func Export[T any](
	ctx context.Context,
	w io.Writer,
	headers []string,
	items []T,
	rowFn func(T) []string,
	opts WriteOptions,
) error
```

- **Parâmetros:** `ctx context.Context`, `w io.Writer`, `headers []string`, `items []T`, `rowFn func(T) []string`, `opts WriteOptions`
- **Retornos:** `error`

Export grava os itens em formato CSV no writer informado, respeitando cancelamento
de contexto, delimitador configurado, BOM UTF-8 opcional e sanitização de fórmulas.

```go
func SanitizeCell(v string) string
```

- **Parâmetros:** `v string`
- **Retornos:** `string`

SanitizeCell protege uma célula contra CSV Formula Injection prefixando com apóstrofo (')
valores iniciados por '=', '+', '-', '@', '\t' ou '\r'.

### Tipos

#### `type ImportReport` (struct)

```go
type ImportReport struct {
	TotalRows int
	Imported  int
	Skipped   int
	Errors    []RowError
}
```

ImportReport resume o resultado de uma operação de importação em streaming.

**Campos:**

- `TotalRows` (`int`)
- `Imported` (`int`)
- `Skipped` (`int`)
- `Errors` (`[]RowError`)

**Construtores:**

```go
func Import[T any](
	ctx context.Context,
	r io.Reader,
	opts ReadOptions,
	mapper func(Row) (T, error),
	sink func(context.Context, T) error,
) (ImportReport, error)
```

- **Parâmetros:** `ctx context.Context`, `r io.Reader`, `opts ReadOptions`, `mapper func(Row) (T, error)`, `sink func(context.Context, T) error`
- **Retornos:** `ImportReport`, `error`

Import processa um stream CSV linha a linha, convertendo cada Row via mapper e entregando
o resultado ao sink. Erros individuais são registrados em ImportReport sem abortar o lote,
exceto quando opts.StopOnError é true ou o contexto é cancelado.

#### `type ReadOptions` (struct)

```go
type ReadOptions struct {
	// Delimiter define o separador de colunas (ex: ',' ou ';').
	// Quando zero, o delimitador é detectado automaticamente via DetectDelimiter.
	Delimiter rune
	// NoHeader indica que a primeira linha já contém dados e não cabeçalhos.
	NoHeader bool
	// TrimSpace remove espaços em branco nas extremidades dos cabeçalhos e valores.
	TrimSpace bool
	// SkipEmptyRows ignora linhas onde todas as colunas estão vazias.
	SkipEmptyRows bool
	// StopOnError interrompe a importação imediatamente ao primeiro erro de linha.
	StopOnError bool
	// MaxRows limita a quantidade máxima de linhas de dados processadas (0 = ilimitado).
	MaxRows int
	// LazyQuotes repassa a configuração LazyQuotes para encoding/csv.Reader.
	LazyQuotes bool
	// FieldsPerRecord repassa FieldsPerRecord para encoding/csv.Reader.
	FieldsPerRecord int
}
```

ReadOptions configura o comportamento da leitura e importação de CSV em streaming.

**Campos:**

- `Delimiter` (`rune`): Delimiter define o separador de colunas (ex: ',' ou ';').
- `NoHeader` (`bool`): NoHeader indica que a primeira linha já contém dados e não cabeçalhos.
- `TrimSpace` (`bool`): TrimSpace remove espaços em branco nas extremidades dos cabeçalhos e valores.
- `SkipEmptyRows` (`bool`): SkipEmptyRows ignora linhas onde todas as colunas estão vazias.
- `StopOnError` (`bool`): StopOnError interrompe a importação imediatamente ao primeiro erro de linha.
- `MaxRows` (`int`): MaxRows limita a quantidade máxima de linhas de dados processadas (0 = ilimitado).
- `LazyQuotes` (`bool`): LazyQuotes repassa a configuração LazyQuotes para encoding/csv.Reader.
- `FieldsPerRecord` (`int`): FieldsPerRecord repassa FieldsPerRecord para encoding/csv.Reader.

#### `type Row` (struct)

```go
type Row struct {
	Line   int
	Values map[string]string
	Raw    []string
}
```

Row representa uma linha lida do arquivo CSV.

**Campos:**

- `Line` (`int`)
- `Values` (`map[string]string`)
- `Raw` (`[]string`)

**Métodos:**

```go
func (r Row) Get(col string) string
```

- **Parâmetros:** `col string`
- **Retornos:** `string`

Get retorna o valor da coluna informada.
Faz busca exata primeiro e, se não encontrar, tenta correspondência case-insensitive.

```go
func (r Row) GetAny(cols ...string) string
```

- **Parâmetros:** `cols ...string`
- **Retornos:** `string`

GetAny retorna o primeiro valor não vazio entre os nomes de coluna (aliases) informados.

#### `type RowError` (struct)

```go
type RowError struct {
	Line    int
	Field   string
	Message string
	Err     error
}
```

RowError descreve um erro ocorrido ao processar uma linha específica do CSV.

**Campos:**

- `Line` (`int`)
- `Field` (`string`)
- `Message` (`string`)
- `Err` (`error`)

**Métodos:**

```go
func (e RowError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

```go
func (e RowError) Unwrap() error
```

- **Retornos:** `error`

Unwrap retorna o erro subjacente para compatibilidade com errors.Is e errors.As.

#### `type WriteOptions` (struct)

```go
type WriteOptions struct {
	// Delimiter define o separador de colunas. Padrão: ','.
	Delimiter rune
	// IncludeBOM grava o marcador BOM UTF-8 (\xef\xbb\xbf) no início do arquivo
	// para garantir acentuação correta ao abrir no Excel.
	IncludeBOM bool
	// SanitizeFormulas aplica SanitizeCell em todas as células exportadas
	// para prevenir ataques de CSV Formula Injection.
	SanitizeFormulas bool
	// UseCRLF utiliza \r\n como quebra de linha.
	UseCRLF bool
}
```

WriteOptions configura o comportamento da exportação de CSV.

**Campos:**

- `Delimiter` (`rune`): Delimiter define o separador de colunas. Padrão: ','.
- `IncludeBOM` (`bool`): IncludeBOM grava o marcador BOM UTF-8 (\xef\xbb\xbf) no início do arquivo
- `SanitizeFormulas` (`bool`): SanitizeFormulas aplica SanitizeCell em todas as células exportadas
- `UseCRLF` (`bool`): UseCRLF utiliza \r\n como quebra de linha.

