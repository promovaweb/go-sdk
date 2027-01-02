# `core/brand` — Tokens de Marca, Contraste WCAG e Exportação CSS/JSON

## Visão Geral e Casos de Uso

O pacote `core/brand` define o modelo canônico de identidade visual e verbal de uma marca (`Brand`, `Palette`, `Typography`, `Logos`, `Voice`), valida cores hexadecimais e contraste WCAG 2.1 AA/AAA, e exporta tokens de forma determinística para CSS (`:root { --brand-... }`) e JSON. É **stdlib pura**.

- **Termfy Go**: valida paletas de tema antes de gerar arquivos CSS ou JSON para apps e CLIs.
- **Full-Stack Go**: expõe um endpoint ou template que injeta `ExportCSS()` com tokens do tenant validados quanto à acessibilidade.
- **Laravel Go**: padroniza o contrato de marca compartilhado entre backend, e-mails, PDFs e frontend.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/brand
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Validação estrita de cores**: `ParseHexColor` aceita apenas `#RGB` ou `#RRGGBB`, retornando `ErrInvalidHexColor` para qualquer outro formato.
- **Acessibilidade obrigatória**: `Brand.Validate()` verifica contraste mínimo **WCAG AA (4.5:1)** entre `palette.text` e `palette.background` (e entre `palette.text` e `palette.surface`, quando definida).
- **Exportação determinística**: `ExportCSS()` ordena todas as chaves CSS alfabeticamente e sanitiza nomes de cores customizadas (`sanitizeCSSKey`) para `[a-z0-9-]`, prevenindo injeção de regras CSS.

## Exemplos Completos de Código em Go

### Exemplo 1: Validar marca e exportar CSS `:root`

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/brand"
)

func main() {
	b := brand.Brand{
		Name:    "Promovaweb",
		Tagline: "Engenharia direta ao ponto",
		Palette: brand.Palette{
			Primary:    "#0F172A",
			Accent:     "#2563EB",
			Background: "#FFFFFF",
			Surface:    "#F8FAFC",
			Text:       "#0F172A",
			Custom:     map[string]string{"highlight_bg": "#EFF6FF"},
		},
		Typography: brand.Typography{
			HeadingFont: "Inter, sans-serif",
			BodyFont:    "Inter, sans-serif",
			BaseSize:    "16px",
			Scale:       1.25,
		},
	}

	if errs := b.Validate(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println("erro:", err)
		}
		return
	}

	fmt.Print(b.ExportCSS())
}
```

### Exemplo 2: Verificar contraste WCAG AA e AAA diretamente

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/brand"
)

func main() {
	fg, _ := brand.ParseHexColor("#0F172A")
	bg, _ := brand.ParseHexColor("#FFFFFF")

	fmt.Printf("hex=%s ratio=%.2f AA=%v AAA=%v\n",
		fg.Hex(),
		brand.ContrastRatio(fg, bg),
		brand.MeetsAA(fg, bg, false),
		brand.MeetsAAA(fg, bg, false),
	)
}
```

## Referência Completa da API

### Erros sentinela

- `ErrInvalidHexColor` — cor fora do formato `#RGB` ou `#RRGGBB`.

### Tipos principais

- `Brand`: `{Name, Tagline, Palette, Typography, Logos, Voice}` com `Validate() []ValidationError`, `ExportCSS() string`, `ExportJSON() ([]byte, error)`.
- `Palette`: `{Primary, Secondary, Accent, Background, Surface, Text, TextMuted, Success, Warning, Error, Custom}`.
- `Typography`: `{HeadingFont, BodyFont, MonoFont, BaseSize, Scale}`.
- `Logos`: `{Light, Dark, Icon, Social}`.
- `Voice`: `{Tone, Guidelines}`.
- `ValidationError`: `{Field, Message}` com `Error() string`.
- `RGB`: `{R, G, B uint8}` com `Hex() string`.

### Funções de cor e contraste

- `ParseHexColor(hex string) (RGB, error)`
- `RelativeLuminance(c RGB) float64` (intervalo `[0, 1]`)
- `ContrastRatio(fg, bg RGB) float64` (intervalo `[1, 21]`)
- `MeetsAA(fg, bg RGB, largeText bool) bool` (`4.5:1` normal, `3.0:1` texto grande)
- `MeetsAAA(fg, bg RGB, largeText bool) bool` (`7.0:1` normal, `4.5:1` texto grande)

## Testes Offline

```bash
cd core/brand && go test -race ./...
```

- Valide combinações de alto e baixo contraste com `MeetsAA`/`MeetsAAA`.
- Confirme que `ExportCSS()` gera saída idêntica em múltiplas execuções mesmo com `Palette.Custom` contendo várias chaves.
