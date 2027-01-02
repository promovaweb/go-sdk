# `core/brand`: Modelo Canônico de Marca, Contraste WCAG e Exportação de Tokens

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/brand.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/brand)

O pacote `brand` fornece um modelo canônico em Go para representar a identidade visual e verbal de uma marca — paleta de cores, tipografia, logotipos e tom de voz — com validação de acessibilidade WCAG 2.1 (AA e AAA) e exportação determinística para CSS Custom Properties (`:root`) e JSON.

Construído exclusivamente com a biblioteca padrão do Go (`go 1.27`), sem dependências externas. É ideal para painéis multi-tenant com *white-label*, geradores de temas em CLIs, sistemas de e-mail/PDF e pipelines de design tokens.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/brand
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/brand`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas biblioteca padrão do Go (zero dependências externas).

---

## Arquitetura e Segurança

- **Validação estrita de cores:** `ParseHexColor` aceita exclusivamente `#RGB` ou `#RRGGBB`, impedindo injeção de CSS arbitrário através de valores de paleta.
- **Acessibilidade embutida:** `Brand.Validate` verifica automaticamente a razão de contraste WCAG 2.1 AA entre `Text` e `Background`/`Surface`, evitando temas ilegíveis em aplicações *white-label*.
- **Saída determinística:** `ExportCSS()` ordena chaves de `Palette.Custom` alfabeticamente, garantindo diffs limpos em controle de versão e cache HTTP estável.
- **Zero estado global:** todas as funções são puras e seguras para uso concorrente em servidores HTTP.

---

## Exemplos de Uso

### 1. Definição, Validação e Exportação CSS/JSON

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
		Tagline: "Engenharia de software",
		Palette: brand.Palette{
			Primary:    "#0F62FE",
			Secondary:  "#393939",
			Background: "#FFFFFF",
			Surface:    "#F4F4F4",
			Text:       "#161616",
			Custom: map[string]string{
				"badge-bg": "#E0ECFF",
			},
		},
		Typography: brand.Typography{
			HeadingFont: "Inter, sans-serif",
			BodyFont:    "Inter, sans-serif",
			MonoFont:    "JetBrains Mono, monospace",
			BaseSize:    "16px",
			Scale:       1.25,
		},
		Logos: brand.Logos{
			Light:  "https://cdn.example.com/logo-light.svg",
			Dark:   "https://cdn.example.com/logo-dark.svg",
			Icon:   "https://cdn.example.com/icon.svg",
			Social: "https://cdn.example.com/og.png",
		},
		Voice: brand.Voice{
			Tone:       "Direto e técnico",
			Guidelines: []string{"Preferir frases curtas", "Evitar jargões sem contexto"},
		},
	}

	if errs := b.Validate(); len(errs) > 0 {
		for _, err := range errs {
			log.Printf("erro de validação: %s", err)
		}
		return
	}

	fmt.Println(b.ExportCSS())

	raw, err := b.ExportJSON()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(raw))
}
```

### 2. Auditoria de Contraste WCAG AA / AAA

```go
package main

import (
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/brand"
)

func main() {
	fg, err := brand.ParseHexColor("#161616")
	if err != nil {
		log.Fatal(err)
	}
	bg, err := brand.ParseHexColor("#FFFFFF")
	if err != nil {
		log.Fatal(err)
	}

	ratio := brand.ContrastRatio(fg, bg)
	fmt.Printf("Contraste: %.2f:1 | AA=%v | AAA=%v\n",
		ratio,
		brand.MeetsAA(fg, bg, false),
		brand.MeetsAAA(fg, bg, false),
	)
}
```

---

## Referência Completa da API

### Modelo de Marca

| Tipo / Campo | Descrição |
| --- | --- |
| `Brand` | Struct raiz: `Name`, `Tagline`, `Palette`, `Typography`, `Logos`, `Voice` |
| `Palette` | `Primary`, `Secondary`, `Accent`, `Background`, `Surface`, `Text`, `TextMuted`, `Success`, `Warning`, `Error`, `Custom` |
| `Typography` | `HeadingFont`, `BodyFont`, `MonoFont`, `BaseSize`, `Scale` |
| `Logos` | `Light`, `Dark`, `Icon`, `Social` (caminhos ou URLs) |
| `Voice` | `Tone` e `Guidelines []string` |
| `ValidationError` | `Field`, `Message` e método `Error() string` |

### Cores e Acessibilidade WCAG 2.1

- **`RGB`**: struct `{R, G, B uint8}` com método `Hex() string`.
- **`ParseHexColor(hex string) (RGB, error)`**: converte `#RGB` ou `#RRGGBB` em `RGB`, retornando `ErrInvalidHexColor` se inválido.
- **`RelativeLuminance(c RGB) float64`**: calcula a luminância relativa WCAG 2.1 no intervalo `[0, 1]`.
- **`ContrastRatio(fg, bg RGB) float64`**: calcula a razão de contraste WCAG 2.1 no intervalo `[1, 21]` (preto sobre branco = `21.0`).
- **`MeetsAA(fg, bg RGB, largeText bool) bool`**: valida contraste `>= 4.5` (normal) ou `>= 3.0` (texto grande).
- **`MeetsAAA(fg, bg RGB, largeText bool) bool`**: valida contraste `>= 7.0` (normal) ou `>= 4.5` (texto grande).

### Validação e Exportação

- **`(Brand) Validate() []ValidationError`**: valida campos obrigatórios (`Name`, `Palette.Primary`, `Palette.Background`, `Palette.Text`), formato hexadecimal e contraste mínimo WCAG AA entre texto e fundo/superfície.
- **`(Brand) ExportCSS() string`**: gera bloco `:root { --brand-... }` com chaves ordenadas alfabeticamente.
- **`(Brand) ExportJSON() ([]byte, error)`**: serializa o modelo em JSON indentado.

### Erros Sentinela

- **`ErrInvalidHexColor`**: retornado por `ParseHexColor` quando a string não segue `#RGB` ou `#RRGGBB`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd core/brand && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
