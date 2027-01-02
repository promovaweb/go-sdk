# `brand`

Módulo `github.com/promovaweb/go-sdk/core/brand` (Go 1.27, biblioteca padrão pura) para modelagem canônica de marca, validação de contraste WCAG 2.1 (AA/AAA) e exportação determinística de tokens para CSS e JSON.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/brand
```

## Quando usar e integrações

Use `core/brand` para validar cores e acessibilidade de temas antes de aplicar em interfaces, e-mails, PDFs ou endpoints de configuração.

- **`infra/reports`**: injete `b.ExportCSS()` em `WithBaseCSS` para padronizar a identidade visual de relatórios HTML/PDF.
- **`runtime/router`**: exponha os tokens validados em JSON (`ExportJSON`) ou CSS (`ExportCSS`) com cache.
- **`infra/cache`**: armazene o CSS/JSON exportado por tenant com `NamespacedStore`.

## Exemplo completo de uso

```go
package main

import (
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/brand"
)

func main() {
	b := brand.Brand{
		Name:    "Promovaweb",
		Tagline: "Engenharia direta ao ponto",
		Palette: brand.Palette{
			Primary:    "#0F172A",
			Secondary:  "#334155",
			Accent:     "#2563EB",
			Background: "#FFFFFF",
			Surface:    "#F8FAFC",
			Text:       "#0F172A",
			TextMuted:  "#475569",
			Success:    "#16A34A",
			Warning:    "#CA8A04",
			Error:      "#DC2626",
			Custom:     map[string]string{"highlight_bg": "#EFF6FF"},
		},
		Typography: brand.Typography{
			HeadingFont: "Inter, sans-serif",
			BodyFont:    "Inter, sans-serif",
			MonoFont:    "JetBrains Mono, monospace",
			BaseSize:    "16px",
			Scale:       1.25,
		},
		Voice: brand.Voice{
			Tone:       "objetivo",
			Guidelines: []string{"use frases curtas", "evite jargão desnecessário"},
		},
	}

	if errs := b.Validate(); len(errs) > 0 {
		for _, err := range errs {
			log.Printf("validação: %s", err)
		}
		return
	}

	fg, err := brand.ParseHexColor(b.Palette.Text)
	if err != nil {
		log.Fatal(err)
	}
	bg, err := brand.ParseHexColor(b.Palette.Background)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("hex=%s ratio=%.2f AA=%v AAA=%v\n",
		fg.Hex(),
		brand.ContrastRatio(fg, bg),
		brand.MeetsAA(fg, bg, false),
		brand.MeetsAAA(fg, bg, false),
	)
	fmt.Print(b.ExportCSS())
}
```

## API principal

### Erro sentinela

- `ErrInvalidHexColor` — retornado por `ParseHexColor` quando a cor não segue o formato `#RGB` ou `#RRGGBB`.

### Tipos principais

- `Brand`: `{Name, Tagline, Palette, Typography, Logos, Voice}`
- `Palette`: `{Primary, Secondary, Accent, Background, Surface, Text, TextMuted, Success, Warning, Error, Custom map[string]string}`
- `Typography`: `{HeadingFont, BodyFont, MonoFont, BaseSize, Scale}`
- `Logos`: `{Light, Dark, Icon, Social}`
- `Voice`: `{Tone, Guidelines []string}`
- `RGB`: `{R, G, B uint8}` com `Hex() string`
- `ValidationError`: `{Field, Message string}` com `Error() string`

### Funções e métodos

- `ParseHexColor(hex string) (RGB, error)` — aceita `#RGB` e `#RRGGBB`.
- `RelativeLuminance(c RGB) float64` — intervalo `[0, 1]`.
- `ContrastRatio(fg, bg RGB) float64` — intervalo `[1, 21]`.
- `MeetsAA(fg, bg RGB, largeText bool) bool` — `4.5:1` texto normal, `3.0:1` texto grande.
- `MeetsAAA(fg, bg RGB, largeText bool) bool` — `7.0:1` texto normal, `4.5:1` texto grande.
- `(b Brand) Validate() []ValidationError` — valida campos obrigatórios, cores hex e contraste WCAG AA entre texto/fundo e texto/surface.
- `(b Brand) ExportCSS() string` — bloco `:root { --brand-... }` ordenado e determinístico, sanitizando chaves de `Palette.Custom`.
- `(b Brand) ExportJSON() ([]byte, error)` — JSON indentado.

## Persistência e verificação

Módulo *stateless* de domínio puro (sem migrations SQL nem `SQLStore`).

```bash
cd core/brand && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/core/brand/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/brand.md
