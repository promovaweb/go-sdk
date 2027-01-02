# Referência Completa de API — `github.com/promovaweb/go-sdk/core/i18n`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 3 tipo(s), 10 função(ões), 8 método(s), 0 constante(s), 0 variável(is)

## Pacote `i18n`

```go
import "github.com/promovaweb/go-sdk/core/i18n"
```

Package i18n fornece catálogos JSON de tradução, fallback de locale,
interpolação segura, pluralização (zero/one/other), propagação via
context.Context, middleware net/http (incluindo parser RFC 9110 de
Accept-Language) e formatação localizada de moeda (int64, sem float64) e data.

O módulo utiliza exclusivamente a biblioteca padrão do Go (zero dependências
externas, zero replace).

### Funções

```go
func FormatDate(locale string, t time.Time, style DateStyle) string
```

- **Parâmetros:** `locale string`, `t time.Time`, `style DateStyle`
- **Retornos:** `string`

FormatDate formata um time.Time no locale e estilo especificados.

```go
func FormatMoneyCents(locale string, cents int64, currency string) string
```

- **Parâmetros:** `locale string`, `cents int64`, `currency string`
- **Retornos:** `string`

FormatMoneyCents formata um valor monetário em centavos usando 100%
aritmética inteira int64 (sem float64), evitando erros de ponto flutuante.

Exemplos:
  - FormatMoneyCents("pt-BR", 123456, "BRL") -> "R$ 1.234,56"
  - FormatMoneyCents("pt-BR", -1234, "BRL")  -> "-R$ 12,34"
  - FormatMoneyCents("en-US", 123456, "USD") -> "$1,234.56"
  - FormatMoneyCents("es-ES", 123456, "EUR") -> "1.234,56 €"

```go
func LocaleFromContext(ctx context.Context) string
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `string`

LocaleFromContext extrai o locale armazenado no context.Context.
Retorna string vazia caso nenhum locale tenha sido definido.

```go
func Middleware(bundle *Bundle, opts ...MiddlewareOption) func(http.Handler) http.Handler
```

- **Parâmetros:** `bundle *Bundle`, `opts ...MiddlewareOption`
- **Retornos:** `func(http.Handler) http.Handler`

Middleware detecta o locale da requisição HTTP e o injeta no context.Context.
Ordem de precedência:
 1. Query param (se configurado com WithQueryParam).
 2. Cookie (se configurado com WithCookieName).
 3. Função de preferência do usuário (se configurada com WithUserLocaleFunc).
 4. Cabeçalho Accept-Language (RFC 9110, com q-values).
 5. Locale padrão do Bundle.

```go
func ParseAcceptLanguage(header string) []string
```

- **Parâmetros:** `header string`
- **Retornos:** `[]string`

ParseAcceptLanguage interpreta o cabeçalho HTTP Accept-Language segundo a
RFC 9110, retornando os locales ordenados por q-value decrescente.
Entradas com q=0 ou inválidas são ignoradas.

```go
func WithLocale(ctx context.Context, locale string) context.Context
```

- **Parâmetros:** `ctx context.Context`, `locale string`
- **Retornos:** `context.Context`

WithLocale retorna um novo context.Context carregando o locale normalizado.

### Tipos

#### `type Bundle` (struct)

```go
type Bundle struct {
	mu            sync.RWMutex
	defaultLocale string
	messages      map[string]map[string]string
}
```

Bundle armazena catálogos de mensagens por locale de forma thread-safe.

**Construtores:**

```go
func NewBundle(defaultLocale string) *Bundle
```

- **Parâmetros:** `defaultLocale string`
- **Retornos:** `*Bundle`

NewBundle cria um novo Bundle com o locale padrão normalizado.
Se defaultLocale for vazio, utiliza "pt-BR".

**Métodos:**

```go
func (b *Bundle) AddMessages(locale string, msgs map[string]any) error
```

- **Parâmetros:** `locale string`, `msgs map[string]any`
- **Retornos:** `error`

AddMessages adiciona ou mescla mensagens ao catálogo de um locale.
Objetos aninhados (map[string]any) são achatados com separador ".".

```go
func (b *Bundle) DefaultLocale() string
```

- **Retornos:** `string`

DefaultLocale retorna o locale padrão normalizado do bundle.

```go
func (b *Bundle) LoadFS(fsys fs.FS) error
```

- **Parâmetros:** `fsys fs.FS`
- **Retornos:** `error`

LoadFS carrega arquivos <locale>.json encontrados no fs.FS informado.
Arquivos JSON podem conter chaves planas ou objetos aninhados, que são
achatados com ponto (ex.: "user.greeting").

```go
func (b *Bundle) Locales() []string
```

- **Retornos:** `[]string`

Locales retorna a lista ordenada de locales carregados no bundle.

```go
func (b *Bundle) T(ctx context.Context, key string, params ...map[string]any) string
```

- **Parâmetros:** `ctx context.Context`, `key string`, `params ...map[string]any`
- **Retornos:** `string`

T traduz key usando o locale presente no context.Context (ou defaultLocale).
Se params for fornecido, substitui placeholders {{var}} de forma segura.

```go
func (b *Bundle) TFor(locale, key string, params ...map[string]any) string
```

- **Parâmetros:** `locale string`, `key string`, `params ...map[string]any`
- **Retornos:** `string`

TFor traduz key para o locale informado, aplicando a cadeia de fallback
(ex.: pt-BR -> pt -> defaultLocale). Caso a chave não exista em nenhum
catálogo, retorna a própria chave.

```go
func (b *Bundle) TN(ctx context.Context, key string, count int64, params ...map[string]any) string
```

- **Parâmetros:** `ctx context.Context`, `key string`, `count int64`, `params ...map[string]any`
- **Retornos:** `string`

TN traduz uma chave pluralizada usando o locale do context.Context.
Suporta as formas "<key>.zero", "<key>.one" e "<key>.other", injetando
automaticamente {{count}} nos parâmetros de interpolação.

```go
func (b *Bundle) TNFor(locale, key string, count int64, params ...map[string]any) string
```

- **Parâmetros:** `locale string`, `key string`, `count int64`, `params ...map[string]any`
- **Retornos:** `string`

TNFor traduz uma chave pluralizada para o locale informado.
Ordem de seleção:
  - count == 0: tenta "<key>.zero", depois "<key>.other", depois "<key>".
  - count == 1 ou count == -1: tenta "<key>.one", depois "<key>.other", depois "<key>".
  - demais valores: tenta "<key>.other", depois "<key>".

#### `type DateStyle` (named)

```go
type DateStyle string
```

DateStyle define o formato de data/hora produzido por FormatDate.

#### `type MiddlewareOption` (named)

```go
type MiddlewareOption func(*middlewareConfig)
```

MiddlewareOption configura o comportamento do Middleware HTTP.

**Construtores:**

```go
func WithCookieName(name string) MiddlewareOption
```

- **Parâmetros:** `name string`
- **Retornos:** `MiddlewareOption`

WithCookieName define o nome do cookie usado para selecionar o idioma.

```go
func WithQueryParam(name string) MiddlewareOption
```

- **Parâmetros:** `name string`
- **Retornos:** `MiddlewareOption`

WithQueryParam define o nome do parâmetro de query usado para selecionar o
idioma (ex.: "lang").

```go
func WithUserLocaleFunc(fn func(*http.Request) string) MiddlewareOption
```

- **Parâmetros:** `fn func(*http.Request) string`
- **Retornos:** `MiddlewareOption`

WithUserLocaleFunc define uma função opcional para obter a preferência de
idioma do usuário autenticado.

