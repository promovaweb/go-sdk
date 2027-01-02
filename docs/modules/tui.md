# Módulo `tui` (`github.com/promovaweb/go-sdk/runtime/tui`)

O módulo `tui` fornece um shell completo e um conjunto de componentes de terminal construídos sobre Bubble Tea v2 (`charm.land/bubbletea/v2`), desenhando cada frame em uma grade explícita de células (`Canvas`).

Principais garantias arquiteturais:
- **Grade de células (`Canvas`)**: toda linha tem exatamente a largura do terminal, o texto sofre clipping no retângulo do componente e zonas de mouse/foco compartilham as mesmas coordenadas do desenho.
- **Paleta ANSI de 16 cores**: nenhuma cor RGB fixa é emitida; o shell consulta o terminal via OSC 4/10/11 (com timeout de 300 ms) e usa contraste WCAG (`ChooseTerminalSlots`) para escolher os slots ANSI mais legíveis.
- **Teclado + Mouse + Paleta**: toda `Action` declarada por uma `Screen` funciona por atalho, clique na barra inferior, caixa de ajuda (`?`) e paleta de comandos (`Ctrl+K` ou `:`).
- **Não bloqueante**: trabalho lento roda via `ctx.Async` (descartado se a tela mudar) ou `ctx.Do` (sempre entregue, ideal para mutações e segredos).
- **Testável por frame**: modo `Manual: true` permite dirigir `Model.Update`, `Model.Draw` e `Model.FireTimers` sem PTY.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/tui@latest
```

## Exemplo completo de tela e execução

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
		tui.KV("Terminal", ctx.Icons().Name),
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

## Testes por frame

Para testar telas, diálogos, foco e mouse sem terminal real:

1. Inicialize `tui.NewModel` com `Width`, `Height`, `Theme: &th` (evita aguardar OSC) e `Manual: true` (timers controlados pelo teste).
2. Execute `m.Init()` e drene os `tea.Cmd` (incluindo `tea.BatchMsg`) de forma síncrona.
3. Chame `c := m.Draw()` após cada `m.Update(msg)` e inspecione `c.PlainLines()`, `m.FocusRing()`, `m.FocusID()` e `m.ModalOpen()`.
4. Use `m.FireTimers()` para disparar expiração de toasts (`ToastDuration`) e ciclos de watch de arquivos (`Screen.Watch`).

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
	System:  "Test OS",
})
_ = m.Init()
frame := m.Draw()
// frame.PlainLines() contém exatamente 30 linhas de 100 células.
```

## Referência de tipos exportados

| Tipo | Campos / Definição | Descrição |
| --- | --- | --- |
| `Preferences` | `InitialTab string`, `Icons string`, `Motion bool`, `Mouse bool` | Preferências do usuário para `Run`. |
| `RunOptions` | `Title string`, `Version string`, `Screens []Screen`, `InitialTab string`, `Preferences *Preferences`, `Theme *Theme`, `System string` | Configuração de `Run`. |
| `Options` | `Title string`, `Version string`, `Screens []Screen`, `InitialTab string`, `Icons IconSet`, `Motion bool`, `Mouse bool`, `Theme *Theme`, `Width, Height int`, `Manual bool`, `System string` | Configuração de `NewModel`. |
| `Model` | `tea.Model` | Modelo principal do shell TUI. |
| `Context` | Serviços do shell | Entregue a `Screen` durante callbacks. |
| `Screen` | Interface de aba (`ID`, `Title`, `Icon`, `Description`, `Actions`, `Watch`, `Mount`, `Render`, `Update`, `OnEnter`, `OnLeave`, `OnPause`, `OnResume`) | Contrato de uma tela/aba. |
| `BaseScreen` | `struct{}` | Métodos no-op de `Screen` para embedding. |
| `Action` | `Keys []string`, `Label string`, `Description string`, `Icon IconName`, `Hidden bool`, `Run func(ctx *Context)` | Ação de tela/shell. |
| `NotifyTone` | `string` (`ToneInfo`, `ToneOK`, `ToneWarn`, `ToneError`) | Tom de notificação toast. |
| `Layout` | `string` (`LayoutWide`, `LayoutMedium`, `LayoutCompact`) | Classe responsiva de largura. |
| `Spacing` | `PageX, PageY, CardPadX, CardPadY, GapX, GapY, TabGap, LabelGap int` | Tokens de espaçamento. |
| `Color` | `int` (`DefaultColor`, `ANSIBlack`..`ANSIBrightWhite`) | Slot ANSI 0..15 ou padrão do terminal. |
| `Style` | `FG, BG Color`, `Bold, Faint, Italic, Underline, Reverse bool`, `Link string` | Estilo de célula. |
| `Rect` | `X, Y, W, H int` | Retângulo em células. |
| `Cell` | `Ch string`, `Style Style` | Célula do `Canvas`. |
| `Zone` | `Rect Rect`, `ID string`, `Click func()`, `Wheel func(delta int)`, `Modal bool` | Região interativa de mouse. |
| `FocusStop` | `ID string`, `Rect Rect`, `Activate func()` | Parada de foco por `Tab`. |
| `Canvas` | `W, H int` | Grade de desenho de um frame. |
| `Seg` / `Line` | `Seg{Text string, Style Style}` / `[]Seg` | Segmento e linha estilizada. |
| `Theme` | 19 papéis semânticos `Color` + `Name string` | Tema completo baseado em slots ANSI. |
| `TerminalSlots` | 9 slots semânticos `Color` | Mapeamento intermediário de slots. |
| `RGB` / `TerminalColors` | `[3]uint8` / `Foreground, Background *RGB`, `Palette [16]*RGB` | Cores reportadas pelo terminal para contraste. |
| `IconName` / `IconSet` / `IconEnvironment` | Papéis e conjuntos de ícones | Sistema de ícones (`nerd`, `unicode`, `ascii`). |
| `PanelOptions`, `ScrollPanel`, `KVRow`, `Column`, `Table`, `TableOptions`, `List`, `ListOptions`, `StateKind`, `ButtonSpec`, `StateViewOptions` | Componentes de UI | Blocos reutilizáveis de interface. |
| `ConfirmOptions`, `PromptOptions`, `ChooseOptions`, `SecretOptions`, `PaletteEntry`, `HelpRow`, `HelpSection` | Overlays e diálogos | Modais, paleta de comandos e ajuda. |

## Referência de funções e métodos exportados

| Grupo | Símbolos | Descrição |
| --- | --- | --- |
| Entrada e shell | `Run`, `DefaultPreferences`, `ErrInterrupted`, `NewModel`, `(*Model).Init`, `Update`, `View`, `Draw`, `Last`, `FocusRing`, `FocusID`, `ModalOpen`, `Quitting`, `FireTimers`, `MinWidth`, `MinHeight` | Inicialização, loop Bubble Tea e controle de frames/timers. |
| Contexto | `(*Context).Theme`, `Icons`, `Layout`, `Space`, `Motion`, `Width`, `Height`, `GoTo`, `Refresh`, `Notify`, `Status`, `Confirm`, `Prompt`, `Choose`, `Secret`, `Copy`, `Async`, `Do`, `Quit`, `Focused`, `Hovered`, `Frame`, `Animate`, `Focus` | API de serviços para telas. |
| Canvas e texto | `NewCanvas`, `Plain`, `Fg`, `(Rect).Contains/Inset/Intersect`, `(*Canvas).Clip/SetClip/CellAt/Fill/Text/Line/Box/Zone/Focusable/Zones/FocusStops/PlainLines/Render`, `L`, `(Line).Width/String`, `TextWidth`, `FitText`, `Wrap`, `ParseANSI` | Desenho de baixa nível e processamento de texto/ANSI. |
| Markdown e sistema | `MarkdownStyle`, `RenderMarkdown`, `LayoutFor`, `SpacingFor`, `SystemLabel`, `CurrentSystemLabel`, `ControlGap`, `ModalPadX`, `ModalPadY`, `ToastDuration`, `Matches` | Renderização de Markdown, layout responsivo e utilitários. |
| Ícones e tema | `IconModes`, `IconSets`, `(IconSet).Get`, `DetectIconSet`, `ResolveIcons`, `WithIcon`, `DefaultTerminalSlots`, `TerminalTheme`, `ChooseTerminalSlots`, `Contrast`, `FromColor`, `ParseXColor`, `ParsePaletteReply`, `PaletteQuery`, `(Theme).ToneColor`, `Glyphs` | Detecção de ícones e adaptação automática à paleta do terminal. |
| Componentes | `ShortcutBadge`, `Panel`, `(*ScrollPanel).ScrollBy/ScrollTo/Page/Render/Body`, `Split`, `KeyValueTable`, `KV`, `(*Table).SetRows/Rows/Current/Move/Select/SortBy/Render`, `(*List).Move/ListPanel`, `StateView`, `Spinner`, `ProgressBar`, `Link`, `LinkZone`, `ButtonWidth`, `Button`, `Buttons`, `Heading`, `Dim`, `Bullets`, `(Action).KeyLabel` | Componentes prontos de interface. |
