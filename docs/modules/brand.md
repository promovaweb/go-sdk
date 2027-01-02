# Módulo `brand`

O módulo `github.com/promovaweb/go-sdk/core/brand` fornece um modelo canônico de marca em Go com cálculo de contraste WCAG 2.1, validação de tokens visuais e exportação determinística para CSS e JSON, usando apenas a biblioteca padrão.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/brand
```

- **Import path:** `github.com/promovaweb/go-sdk/core/brand`
- **Go:** `1.27+`
- **Dependências:** apenas biblioteca padrão do Go.

---

## Modelo Canônico

O tipo `Brand` centraliza a identidade da aplicação em uma estrutura serializável:

- **`Palette`**: cores hexadecimais (`Primary`, `Secondary`, `Accent`, `Background`, `Surface`, `Text`, `TextMuted`, `Success`, `Warning`, `Error` e `Custom`).
- **`Typography`**: famílias de fonte (`HeadingFont`, `BodyFont`, `MonoFont`), `BaseSize` e `Scale`.
- **`Logos`**: referências para variantes `Light`, `Dark`, `Icon` e `Social`.
- **`Voice`**: tom de voz (`Tone`) e lista de diretrizes editoriais (`Guidelines`).

---

## Cores e Acessibilidade WCAG 2.1

- **`ParseHexColor(hex string) (RGB, error)`**: aceita formatos `#RGB` e `#RRGGBB` e retorna `ErrInvalidHexColor` para entradas inválidas.
- **`RelativeLuminance(c RGB) float64`**: calcula a luminância relativa sRGB no intervalo `[0, 1]`.
- **`ContrastRatio(fg, bg RGB) float64`**: calcula a razão de contraste entre duas cores no intervalo `[1, 21]`.
- **`MeetsAA(fg, bg RGB, largeText bool) bool`**: verifica conformidade WCAG AA (`4.5:1` normal, `3.0:1` texto grande).
- **`MeetsAAA(fg, bg RGB, largeText bool) bool`**: verifica conformidade WCAG AAA (`7.0:1` normal, `4.5:1` texto grande).

---

## Validação e Exportação

- **`Validate() []ValidationError`**: verifica campos obrigatórios (`Name`, `Palette.Primary`, `Palette.Background`, `Palette.Text`), validade hexadecimal de todas as cores informadas e contraste mínimo WCAG AA entre texto e fundo/superfície.
- **`ExportCSS() string`**: gera um bloco `:root { --brand-... }` determinístico com variáveis ordenadas alfabeticamente.
- **`ExportJSON() ([]byte, error)`**: exporta o modelo completo em JSON indentado.
