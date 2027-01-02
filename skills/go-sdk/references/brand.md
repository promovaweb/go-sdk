# Usar `brand`

O módulo `github.com/promovaweb/go-sdk/core/brand` define o modelo canônico de marca, utilitários de contraste WCAG 2.1 e exportadores CSS/JSON (`go 1.27`, stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/brand
```

## Tipos Principais

- `Brand`: `Name`, `Tagline`, `Palette`, `Typography`, `Logos`, `Voice`.
- `Palette`: `Primary`, `Secondary`, `Accent`, `Background`, `Surface`, `Text`, `TextMuted`, `Success`, `Warning`, `Error`, `Custom map[string]string`.
- `Typography`: `HeadingFont`, `BodyFont`, `MonoFont`, `BaseSize`, `Scale`.
- `Logos`: `Light`, `Dark`, `Icon`, `Social`.
- `Voice`: `Tone`, `Guidelines []string`.
- `RGB`: `{R, G, B uint8}` com `Hex() string`.
- `ValidationError`: `{Field, Message string}` com `Error() string`.

## Funções e Métodos

- `ParseHexColor(hex string) (RGB, error)` (`#RGB` e `#RRGGBB`, erro `ErrInvalidHexColor`).
- `RelativeLuminance(c RGB) float64` e `ContrastRatio(fg, bg RGB) float64`.
- `MeetsAA(fg, bg RGB, largeText bool) bool` e `MeetsAAA(fg, bg RGB, largeText bool) bool`.
- `(Brand) Validate() []ValidationError`: valida obrigatoriedade, cores hex e contraste WCAG AA.
- `(Brand) ExportCSS() string`: bloco `:root { --brand-... }` ordenado e determinístico.
- `(Brand) ExportJSON() ([]byte, error)`: serialização JSON indentada.

## Verificação

```bash
cd core/brand && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
