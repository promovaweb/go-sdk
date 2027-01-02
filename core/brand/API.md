# Referência Completa de API — `github.com/promovaweb/go-sdk/core/brand`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 5 função(ões), 5 método(s), 0 constante(s), 1 variável(is)

## Pacote `brand`

```go
import "github.com/promovaweb/go-sdk/core/brand"
```

### Variáveis e Erros

- `ErrInvalidHexColor`: ErrInvalidHexColor indica que uma cor hexadecimal não segue o formato #RGB ou #RRGGBB.

### Funções

```go
func ContrastRatio(fg, bg RGB) float64
```

- **Parâmetros:** `fg RGB`, `bg RGB`
- **Retornos:** `float64`

ContrastRatio calcula a razão de contraste WCAG 2.1 entre duas cores no intervalo [1, 21].

```go
func MeetsAA(fg, bg RGB, largeText bool) bool
```

- **Parâmetros:** `fg RGB`, `bg RGB`, `largeText bool`
- **Retornos:** `bool`

MeetsAA verifica se o par de cores atinge WCAG AA (4.5:1 normal, 3.0:1 texto grande).

```go
func MeetsAAA(fg, bg RGB, largeText bool) bool
```

- **Parâmetros:** `fg RGB`, `bg RGB`, `largeText bool`
- **Retornos:** `bool`

MeetsAAA verifica se o par de cores atinge WCAG AAA (7.0:1 normal, 4.5:1 texto grande).

```go
func RelativeLuminance(c RGB) float64
```

- **Parâmetros:** `c RGB`
- **Retornos:** `float64`

RelativeLuminance calcula a luminância relativa WCAG 2.1 no intervalo [0, 1].

### Tipos

#### `type Brand` (struct)

```go
type Brand struct {
	Name       string     `json:"name"`
	Tagline    string     `json:"tagline,omitempty"`
	Palette    Palette    `json:"palette"`
	Typography Typography `json:"typography,omitempty"`
	Logos      Logos      `json:"logos,omitempty"`
	Voice      Voice      `json:"voice,omitempty"`
}
```

Brand representa o modelo canônico de identidade visual e verbal de uma marca.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Tagline` (`string`) — tag ``json:"tagline,omitempty"``
- `Palette` (`Palette`) — tag ``json:"palette"``
- `Typography` (`Typography`) — tag ``json:"typography,omitempty"``
- `Logos` (`Logos`) — tag ``json:"logos,omitempty"``
- `Voice` (`Voice`) — tag ``json:"voice,omitempty"``

**Métodos:**

```go
func (b Brand) ExportCSS() string
```

- **Retornos:** `string`

ExportCSS gera um bloco :root { --brand-... } determinístico com as variáveis ordenadas.

```go
func (b Brand) ExportJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

ExportJSON serializa o modelo de marca em JSON indentado.

```go
func (b Brand) Validate() []ValidationError
```

- **Retornos:** `[]ValidationError`

Validate verifica campos obrigatórios, formato hexadecimal das cores e contraste mínimo WCAG AA
entre texto e fundo (e entre texto e superfície, quando informada).

#### `type Logos` (struct)

```go
type Logos struct {
	Light  string `json:"light,omitempty"`
	Dark   string `json:"dark,omitempty"`
	Icon   string `json:"icon,omitempty"`
	Social string `json:"social,omitempty"`
}
```

Logos reúne os caminhos ou URLs dos ativos de logotipo da marca.

**Campos:**

- `Light` (`string`) — tag ``json:"light,omitempty"``
- `Dark` (`string`) — tag ``json:"dark,omitempty"``
- `Icon` (`string`) — tag ``json:"icon,omitempty"``
- `Social` (`string`) — tag ``json:"social,omitempty"``

#### `type Palette` (struct)

```go
type Palette struct {
	Primary    string            `json:"primary"`
	Secondary  string            `json:"secondary,omitempty"`
	Accent     string            `json:"accent,omitempty"`
	Background string            `json:"background"`
	Surface    string            `json:"surface,omitempty"`
	Text       string            `json:"text"`
	TextMuted  string            `json:"text_muted,omitempty"`
	Success    string            `json:"success,omitempty"`
	Warning    string            `json:"warning,omitempty"`
	Error      string            `json:"error,omitempty"`
	Custom     map[string]string `json:"custom,omitempty"`
}
```

Palette define os tokens de cores da marca em formato hexadecimal (#RGB ou #RRGGBB).

**Campos:**

- `Primary` (`string`) — tag ``json:"primary"``
- `Secondary` (`string`) — tag ``json:"secondary,omitempty"``
- `Accent` (`string`) — tag ``json:"accent,omitempty"``
- `Background` (`string`) — tag ``json:"background"``
- `Surface` (`string`) — tag ``json:"surface,omitempty"``
- `Text` (`string`) — tag ``json:"text"``
- `TextMuted` (`string`) — tag ``json:"text_muted,omitempty"``
- `Success` (`string`) — tag ``json:"success,omitempty"``
- `Warning` (`string`) — tag ``json:"warning,omitempty"``
- `Error` (`string`) — tag ``json:"error,omitempty"``
- `Custom` (`map[string]string`) — tag ``json:"custom,omitempty"``

#### `type RGB` (struct)

```go
type RGB struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
}
```

RGB representa uma cor no espaço sRGB com canais de 8 bits.

**Campos:**

- `R` (`uint8`) — tag ``json:"r"``
- `G` (`uint8`) — tag ``json:"g"``
- `B` (`uint8`) — tag ``json:"b"``

**Construtores:**

```go
func ParseHexColor(hex string) (RGB, error)
```

- **Parâmetros:** `hex string`
- **Retornos:** `RGB`, `error`

ParseHexColor converte uma cor hexadecimal (#RGB ou #RRGGBB) em RGB.

**Métodos:**

```go
func (c RGB) Hex() string
```

- **Retornos:** `string`

Hex formata a cor RGB em notação hexadecimal maiúscula #RRGGBB.

#### `type Typography` (struct)

```go
type Typography struct {
	HeadingFont string  `json:"heading_font,omitempty"`
	BodyFont    string  `json:"body_font,omitempty"`
	MonoFont    string  `json:"mono_font,omitempty"`
	BaseSize    string  `json:"base_size,omitempty"`
	Scale       float64 `json:"scale,omitempty"`
}
```

Typography define as famílias tipográficas e escala base da marca.

**Campos:**

- `HeadingFont` (`string`) — tag ``json:"heading_font,omitempty"``
- `BodyFont` (`string`) — tag ``json:"body_font,omitempty"``
- `MonoFont` (`string`) — tag ``json:"mono_font,omitempty"``
- `BaseSize` (`string`) — tag ``json:"base_size,omitempty"``
- `Scale` (`float64`) — tag ``json:"scale,omitempty"``

#### `type ValidationError` (struct)

```go
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
```

ValidationError representa uma inconsistência encontrada na validação da marca.

**Campos:**

- `Field` (`string`) — tag ``json:"field"``
- `Message` (`string`) — tag ``json:"message"``

**Métodos:**

```go
func (e ValidationError) Error() string
```

- **Retornos:** `string`

Error formata o erro de validação com o nome do campo e a mensagem.

#### `type Voice` (struct)

```go
type Voice struct {
	Tone       string   `json:"tone,omitempty"`
	Guidelines []string `json:"guidelines,omitempty"`
}
```

Voice descreve o tom de voz e diretrizes editoriais da marca.

**Campos:**

- `Tone` (`string`) — tag ``json:"tone,omitempty"``
- `Guidelines` (`[]string`) — tag ``json:"guidelines,omitempty"``

