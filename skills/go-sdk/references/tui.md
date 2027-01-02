# Usar `tui`

O módulo `github.com/promovaweb/go-sdk/runtime/tui` fornece um shell completo e componentes de terminal construídos sobre Bubble Tea v2 (`charm.land/bubbletea/v2`), desenhando cada frame em uma grade explícita de células (`Canvas`) com paleta ANSI de 16 cores, teclado, mouse e paleta de comandos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/tui
```

## Quando usar e integrações recomendadas

Use `runtime/tui` para interfaces interativas de terminal que precisam ser responsivas, acessíveis em qualquer tema de terminal e 100% testáveis frame a frame sem PTY real.

- **`runtime/cli`**: mantenha o motor CLI desacoplado; carregue a TUI apenas no subcomando ou flag interativa correspondente.
- **`core/vault`**: use `ctx.Secret` para entrada mascarada de credenciais e nunca exiba segredos brutos em `Canvas` ou logs.
- **Regras de arquitetura**: mantenha lógica HTTP e de banco fora dos renderizadores; use `ctx.Async` (descartado se a tela mudar) ou `ctx.Do` (sempre entregue) para trabalho não bloqueante.

## Exemplo completo de uso

```go
package main

import (
	"log"

	"github.com/promovaweb/go-sdk/runtime/tui"
)

type statusScreen struct {
	tui.BaseScreen
	scroll tui.ScrollPanel
	lines  []tui.Line
}

func (s *statusScreen) ID() string          { return "status" }
func (s *statusScreen) Title() string       { return "Status" }
func (s *statusScreen) Icon() tui.IconName  { return tui.IconState }
func (s *statusScreen) Description() string { return "Estado atual do serviço" }

func (s *statusScreen) Mount(ctx *tui.Context) {
	ctx.Status("Conectado")
	s.lines = tui.KeyValueTable(ctx, []tui.KVRow{
		tui.KV("Ícones", ctx.Icons().Name),
		tui.KV("Layout", string(ctx.Layout())),
	})
}

func (s *statusScreen) Render(ctx *tui.Context, c *tui.Canvas, area tui.Rect) {
	s.scroll.Render(ctx, c, area, tui.PanelOptions{
		Title:  "Diagnóstico",
		Icon:   tui.IconState,
		Active: true,
	}, s.lines)
}

func main() {
	if err := tui.Run(tui.RunOptions{
		Title:   "Meu App",
		Version: "0.6.1",
		Screens: []tui.Screen{&statusScreen{}},
	}); err != nil {
		log.Fatal(err)
	}
}
```

## Principais tipos e APIs

- **Entrada e shell**: `Run`, `RunOptions`, `Options`, `Preferences`, `DefaultPreferences`, `NewModel`, `Model`, `MinWidth`, `MinHeight`, `ErrInterrupted`.
- **Telas e ações**: `Screen`, `BaseScreen`, `Action` (`Keys`, `Label`, `Description`, `Icon`, `Hidden`, `Run`).
- **`Context`**: `Theme`, `Icons`, `Layout`, `Space`, `Motion`, `Width`, `Height`, `GoTo`, `Refresh`, `Notify`, `Status`, `Confirm`, `Prompt`, `Choose`, `Secret`, `Copy`, `Async`, `Do`, `Quit`, `Focused`, `Hovered`, `Frame`, `Animate`, `Focus`.
- **Canvas e texto**: `Canvas`, `NewCanvas`, `Rect`, `Cell`, `Style`, `Color`, `Zone`, `FocusStop`, `Seg`, `Line`, `L`, `Plain`, `Fg`, `TextWidth`, `FitText`, `Wrap`, `ParseANSI`, `RenderMarkdown`.
- **Tema e ícones**: `Theme`, `TerminalSlots`, `TerminalColors`, `TerminalTheme`, `ChooseTerminalSlots`, `Contrast`, `IconSet`, `IconSets`, `IconModes`, `DetectIconSet`, `ResolveIcons`.
- **Componentes**: `Panel`, `PanelOptions`, `ScrollPanel`, `Split`, `KeyValueTable`, `KV`, `Table`, `TableOptions`, `Column`, `List`, `ListOptions`, `StateView`, `Spinner`, `ProgressBar`, `Link`, `Button`, `Buttons`, `Heading`, `Dim`, `Bullets`.
- **Overlays**: `ConfirmOptions`, `PromptOptions`, `ChooseOptions`, `SecretOptions`, `PaletteEntry`, `HelpRow`, `HelpSection`.

## Testes determinísticos por frame

Para testar sem PTY e sem timers reais, use `NewModel` com `Manual: true`, `Theme: &th`, `Width` e `Height` fixos:

```go
th := tui.TerminalTheme(nil)
m := tui.NewModel(tui.Options{
	Title:   "Test",
	Screens: []tui.Screen{&statusScreen{}},
	Icons:   tui.IconSets["unicode"],
	Theme:   &th,
	Width:   100,
	Height:  30,
	Manual:  true,
})
_ = m.Init()
frame := m.Draw()
_ = frame.PlainLines()
```

Use `m.FocusRing()`, `m.FocusID()`, `m.ModalOpen()`, `m.Quitting()` e `m.FireTimers()` (toasts e ciclos de `Screen.Watch`) em `go test -race ./runtime/tui/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/tui/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/tui.md
