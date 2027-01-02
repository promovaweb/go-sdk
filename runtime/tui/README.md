# `github.com/promovaweb/go-sdk/runtime/tui`

Shell e kit de componentes TUI sobre Bubble Tea v2 (`charm.land/bubbletea/v2`) com renderização em grade de células (`Canvas`), temas baseados exclusivamente nos 16 slots da paleta ANSI do terminal (sem RGB fixo), suporte completo a teclado + mouse + paleta de comandos (`Ctrl+K` / `:`), diálogos modais (`Confirm`, `Prompt`, `Choose`, `Secret`), toasts, renderização de Markdown com `glamour`, watch de arquivos em disco e modo determinístico para testes por frame.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/tui@latest
```

Requer Go `1.27+`.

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

## Exemplo completo

```go
package main

import (
	"log"

	"github.com/promovaweb/go-sdk/runtime/tui"
)

type overviewScreen struct {
	tui.BaseScreen
	count int
}

func (s *overviewScreen) ID() string          { return "overview" }
func (s *overviewScreen) Title() string       { return "Overview" }
func (s *overviewScreen) Icon() tui.IconName  { return tui.IconOverview }
func (s *overviewScreen) Description() string { return "Visão geral do sistema" }

func (s *overviewScreen) Actions() []tui.Action {
	return []tui.Action{
		{
			Keys:        []string{"r"},
			Description: "incrementar",
			Icon:        tui.IconRefresh,
			Run: func(ctx *tui.Context) {
				s.count++
				ctx.Notify("Contador atualizado", tui.ToneOK)
			},
		},
	}
}

func (s *overviewScreen) Mount(ctx *tui.Context) {
	ctx.Status("Pronto")
}

func (s *overviewScreen) Render(ctx *tui.Context, c *tui.Canvas, area tui.Rect) {
	inner := tui.Panel(ctx, c, area, tui.PanelOptions{
		Title:  "Resumo",
		Icon:   tui.IconOverview,
		Active: true,
	})
	rows := tui.KeyValueTable(ctx, []tui.KVRow{
		tui.KV("Layout", string(ctx.Layout())),
		tui.KV("Cliques", string(rune('0'+s.count%10))),
	})
	for i, line := range rows {
		if i >= inner.H {
			break
		}
		c.Line(inner.X, inner.Y+i, inner.W, line)
	}
}

func main() {
	err := tui.Run(tui.RunOptions{
		Title:   "Minha TUI",
		Version: "1.0.0",
		Screens: []tui.Screen{&overviewScreen{}},
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

## Testes por frame (modo `Manual`)

O `tui.Model` foi desenhado para testes determinísticos sem PTY real:

1. Crie o modelo com `tui.NewModel(tui.Options{ ..., Theme: &th, Width: 100, Height: 30, Manual: true })`.
   - `Theme: &th` pula a consulta OSC 4/10/11 ao terminal e marca o tema como pronto imediatamente.
   - `Manual: true` impede que timers entrem no runtime do Bubble Tea; eles ficam enfileirados e só disparam quando o teste chama `m.FireTimers()`.
2. Execute os `tea.Cmd` retornados por `m.Init()` e `m.Update(msg)` de forma síncrona (incluindo `tea.BatchMsg`), devolvendo a mensagem resultante para `m.Update`.
3. Chame `canvas := m.Draw()` após cada interação para renderizar o frame exato em células e atualizar zonas de mouse (`Zones()`) e ordem de foco (`FocusRing()`).
4. Inspecione o conteúdo com `canvas.PlainLines()` (cada linha tem exatamente a largura do terminal) e simule cliques em textos específicos via `tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}`.

```go
func TestOverviewFrame(t *testing.T) {
	th := tui.TerminalTheme(nil)
	m := tui.NewModel(tui.Options{
		Title:   "Demo",
		Version: "1.0.0",
		Screens: []tui.Screen{&overviewScreen{}},
		Icons:   tui.IconSets["unicode"],
		Mouse:   true,
		Theme:   &th,
		Width:   100,
		Height:  30,
		Manual:  true,
		System:  "Test OS",
	})
	_ = m.Init()
	frame := m.Draw()
	lines := frame.PlainLines()
	if len(lines) != 30 {
		t.Fatalf("esperava 30 linhas, obteve %d", len(lines))
	}

	// Envia tecla 'r' e verifica o novo frame
	_, _ = m.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	frame = m.Draw()
	_ = strings.Join(frame.PlainLines(), "\n")

	// Dispara timers manualmente (ex.: expiração de toast ou watch)
	_ = m.FireTimers()
}
```

## Tipos exportados

### Entrada, shell e contrato de tela

- **`Preferences`** — Preferências configuráveis da TUI.
  - Campos: `InitialTab string`, `Icons string`, `Motion bool`, `Mouse bool`
- **`RunOptions`** — Opções para `Run`.
  - Campos: `Title string`, `Version string`, `Screens []Screen`, `InitialTab string`, `Preferences *Preferences`, `Theme *Theme`, `System string`
- **`Options`** — Opções de baixo nível para `NewModel` (incluindo testes).
  - Campos: `Title string`, `Version string`, `Screens []Screen`, `InitialTab string`, `Icons IconSet`, `Motion bool`, `Mouse bool`, `Theme *Theme`, `Width, Height int`, `Manual bool`, `System string`
- **`Model`** — Modelo Bubble Tea (`tea.Model`); shell principal que gerencia abas, foco, mouse, modais, toasts e watch.
- **`Context`** — Contexto opaco passado às telas; expõe tema, ícones, layout, navegação, diálogos, clipboard e `Async`/`Do`.
- **`Screen`** — Interface de contrato de uma aba da TUI.
  - Métodos: `ID() string`, `Title() string`, `Icon() IconName`, `Description() string`, `Actions() []Action`, `Watch() []string`, `Mount(*Context)`, `Render(*Context, *Canvas, Rect)`, `Update(*Context, any)`, `OnEnter(*Context)`, `OnLeave(*Context)`, `OnPause(*Context)`, `OnResume(*Context)`
- **`BaseScreen`** (`struct{}`) — Implementação no-op dos métodos opcionais de `Screen` para embedding.
- **`Action`** — Comando acessível por tecla, barra inferior, ajuda e paleta.
  - Campos: `Keys []string`, `Label string`, `Description string`, `Icon IconName`, `Hidden bool`, `Run func(ctx *Context)`
- **`NotifyTone`** (`string`: `ToneInfo`, `ToneOK`, `ToneWarn`, `ToneError`) — Tom visual de um toast.
- **`Layout`** (`string`: `LayoutWide`, `LayoutMedium`, `LayoutCompact`) — Classe de largura (`>=120`, `>=80`, `<80`).
- **`Spacing`** — Tokens de espaçamento em células por classe de largura.
  - Campos: `PageX, PageY, CardPadX, CardPadY, GapX, GapY, TabGap, LabelGap int`

### Canvas, texto e tema

- **`Color`** (`int`: `DefaultColor = -1`, `ANSIBlack`..`ANSIBrightWhite`) — Referência de slot ANSI (0..15) ou cor padrão do terminal.
- **`Style`** — Estilo de uma célula (incluindo hyperlink OSC 8).
  - Campos: `FG Color`, `BG Color`, `Bold bool`, `Faint bool`, `Italic bool`, `Underline bool`, `Reverse bool`, `Link string`
- **`Rect`** — Retângulo em células de terminal.
  - Campos: `X, Y, W, H int`
- **`Cell`** — Uma célula do terminal no `Canvas`.
  - Campos: `Ch string`, `Style Style`
- **`Zone`** — Região clicável/hoverável registrada durante o desenho.
  - Campos: `Rect Rect`, `ID string`, `Click func()`, `Wheel func(delta int)`, `Modal bool`
- **`FocusStop`** — Controle alcançável via `Tab`/`Shift+Tab`.
  - Campos: `ID string`, `Rect Rect`, `Activate func()`
- **`Canvas`** — Grade de desenho de um frame (`W, H int`) com clipping, zonas e foco.
- **`Seg`** — Segmento de texto com um único estilo.
  - Campos: `Text string`, `Style Style`
- **`Line`** (`[]Seg`) — Linha composta por segmentos estilizados.
- **`Theme`** — Papéis semânticos de cor da TUI (todos slots ANSI).
  - Campos: `Name string`, `Background, Surface, SurfaceHigh, FormBackground, FormText, Border, BorderActive, Text, TextDim, TextStrong, Accent, AccentSecondary, OK, Warn, Error, BarBackground, BarText, KeyBackground, KeyText Color`
- **`TerminalSlots`** — Mapeamento de slots ANSI escolhidos para o terminal.
  - Campos: `SurfaceHigh, Border, TextDim, Accent, AccentSecondary, OK, Warn, Error, KeyText Color`
- **`RGB`** (`[3]uint8`) — Cor reportada pelo terminal (usada apenas para cálculo de contraste WCAG).
- **`TerminalColors`** — Resposta completa do terminal às consultas OSC 4/10/11.
  - Campos: `Foreground *RGB`, `Background *RGB`, `Palette [16]*RGB`
- **`IconName`** (`string`) — Papel semântico de ícone (`IconOverview`, `IconAbout`, `IconSettings`, `IconKeyboard`, `IconHelp`, `IconQuit`, `IconTabs`, `IconTerminal`, `IconState`, `IconVault`, `IconAgent`, `IconList`, `IconSelect`, `IconRefresh`, `IconCopy`, `IconLink`, `IconUser`, `IconDocs`, `IconCode`, `IconOK`, `IconWarn`, `IconError`, `IconClose`).
- **`IconSet`** — Conjunto de glifos (`nerd`, `unicode`, `ascii`).
  - Campos: `Name string`
- **`IconEnvironment`** — Ambiente injetável para `DetectIconSet`.
  - Campos: `Getenv func(string) string`, `Home string`, `Exists func(string) bool`

### Componentes e overlays

- **`PanelOptions`** — Configuração de `Panel`.
  - Campos: `Title string`, `Icon IconName`, `Active bool`
- **`ScrollPanel`** — Cartão com viewport vertical, barra de rolagem e scroll por roda do mouse.
  - Campos: `Offset int`
- **`KVRow`** — Linha de `KeyValueTable`.
  - Campos: `Label string`, `Value string`, `Color Color`, `Colored bool`
- **`Column`** — Coluna de `Table` (`Width: 0` divide espaço restante).
  - Campos: `Key string`, `Title string`, `Width int`
- **`Table`** — Tabela ordenável por cabeçalho e selecionável por teclado/mouse.
  - Campos: `Columns []Column`, `Selected int`, `Empty string`
- **`TableOptions`** — Opções de renderização de `Table`.
  - Campos: `FocusID string`, `OnActivate func()`, `OnSelect func()`
- **`List`** — Lista selecionável com rolagem.
  - Campos: `Selected int`
- **`ListOptions`** — Opções de `ListPanel`.
  - Campos: `Title string`, `Icon IconName`, `Items []string`, `Active bool`, `FocusID string`, `OnSelect func(index int)`
- **`StateKind`** (`string`: `StateLoading`, `StateEmpty`, `StateError`) — Estado visual de `StateView`.
- **`ButtonSpec`** — Especificação de botão clicável/focável.
  - Campos: `Key string`, `Label string`, `ID string`, `OnPress func()`, `Danger bool`
- **`StateViewOptions`** — Opções de `StateView`.
  - Campos: `Kind StateKind`, `Title string`, `Message string`, `Action *ButtonSpec`
- **`ConfirmOptions`** — Opções de diálogo sim/não.
  - Campos: `Title string`, `Message string`, `ConfirmLabel string`, `Danger bool`
- **`PromptOptions`** — Opções de diálogo de entrada de texto (com suporte a segredo).
  - Campos: `Title string`, `Label string`, `Initial string`, `Placeholder string`, `Secret bool`, `Validate func(string) string`
- **`ChooseOptions`** — Opções de diálogo de escolha única.
  - Campos: `Title string`, `Items []string`, `Initial int`
- **`SecretOptions`** — Opções de diálogo de segredo único (oculto, copiável via OSC 52, limpo ao fechar).
  - Campos: `Title string`, `Message string`, `Value string`
- **`PaletteEntry`** — Item executável da paleta de comandos.
  - Campos: `Label string`, `Hint string`, `Icon IconName`, `Run func()`
- **`HelpRow`** — Linha da janela de ajuda (`?`).
  - Campos: `Key string`, `Description string`, `Icon IconName`, `Run func()`, `Literal bool`
- **`HelpSection`** — Seção agrupada na janela de ajuda.
  - Campos: `Title string`, `Rows []HelpRow`

## Funções, métodos e constantes exportadas

### Execução, modelo e contexto

- `func Run(opts RunOptions) error` — Inicia o programa Bubble Tea no terminal real.
- `func DefaultPreferences() Preferences` — Retorna preferências padrão (`Icons: "auto"`, `Motion: true`, `Mouse: true`).
- `var ErrInterrupted = tea.ErrInterrupted` — Retornado por `Run` em `SIGINT` externo.
- **Constantes de layout e timing** — `MinWidth` (`60`), `MinHeight` (`16`), `ControlGap` (`2`), `ModalPadX` (`2`), `ModalPadY` (`1`), `ToastDuration` (`4*time.Second`): limites mínimos de tela, espaçamentos e duração de toast.
- `func NewModel(opts Options) *Model` — Constrói o shell e monta a aba inicial.
- `(*Model).Init` / `Update` / `View` — Métodos `tea.Model` do ciclo padrão do Bubble Tea.
- `func (m *Model) Draw() *Canvas` — Renderiza o frame atual em um novo `*Canvas` e atualiza zonas/foco.
- `func (m *Model) Last() *Canvas` — Retorna o último `*Canvas` desenhado.
- `func (m *Model) FocusRing() []string` / `func (m *Model) FocusID() string` — Consulta os Tab stops e o ID focado atualmente.
- `func (m *Model) ModalOpen() bool` / `func (m *Model) Quitting() bool` — Estado de modal aberto e encerramento.
- `func (m *Model) FireTimers() []tea.Cmd` — Dispara timers acumulados em modo `Manual` (testes).
- **`(*Context)` métodos** — Serviços do shell disponíveis às telas:
  - `Theme() Theme`, `Icons() IconSet`, `Layout() Layout`, `Space() Spacing`, `Motion() bool`, `Width() int`, `Height() int`
  - `GoTo(id string)`, `Refresh()`, `Notify(msg string, tone NotifyTone)`, `Status(text string)`, `Quit()`
  - `Confirm(...)`, `Prompt(...)`, `Choose(...)`, `Secret(...)`, `Copy(text, what string)`
  - `Async(work func() any)`, `Do(work func() any)`
  - `Focused(id string) bool`, `Hovered(id string) bool`, `Frame() int`, `Animate()`, `Focus(id string)`
- `func (a Action) KeyLabel() string` — Retorna `Label` ou a primeira tecla de `Keys`.

### Canvas, texto, Markdown, ícones e tema

- `func Plain() Style` / `func Fg(c Color) Style` — Construtores rápidos de `Style`.
- `(Rect).Contains` / `Inset` / `Intersect` — Métodos de geometria de `Rect` (operações de retângulo em células).
- `func NewCanvas(w, h int) *Canvas` — Cria grade em branco de `w×h` células.
- **`(*Canvas)` métodos** — Desenho com clipping, registro de interação e renderização:
  - `Clip(Rect) Rect`, `SetClip(Rect)`, `CellAt(x, y int) Cell`, `Fill(Rect, Style)`
  - `Text(x, y, maxW int, s string, st Style) int`, `Line(x, y, maxW int, line Line) int`, `Box(Rect, Style, Line, bool)`
  - `Zone(Zone)`, `Focusable(FocusStop)`, `Zones() []Zone`, `FocusStops() []FocusStop`
  - `PlainLines() []string`, `Render() string`
- **Helpers de texto e ANSI** — `L`, `(Line).Width`, `(Line).String`, `TextWidth`, `FitText`, `Wrap`, `ParseANSI`: medição em células, truncagem, quebra de linha e conversão de ANSI/OSC 8.
- `func MarkdownStyle(t Theme, ascii bool) gansi.StyleConfig` / `func RenderMarkdown(source string, width int, t Theme, ascii bool) ([]Line, error)` — Renderiza Markdown com `glamour` restrito à paleta de 16 cores.
- `func LayoutFor(width int) Layout` / `func SpacingFor(l Layout) Spacing` — Classe de largura e tokens de espaçamento.
- `func SystemLabel(goos string, read func(string) (string, error)) string` / `func CurrentSystemLabel() string` — Rótulo do sistema exibido no cabeçalho.
- **Sistema de ícones** — `IconModes`, `IconSets`, `(IconSet).Get`, `DetectIconSet`, `ResolveIcons`, `WithIcon`: detecção automática (`nerd`/`unicode`/`ascii`) e formatação.
- **Sistema de tema ANSI** — `DefaultTerminalSlots`, `TerminalTheme`, `ChooseTerminalSlots`, `Contrast`, `FromColor`, `ParseXColor`, `ParsePaletteReply`, `PaletteQuery`, `(Theme).ToneColor`, `Glyphs`: consulta OSC 4/10/11, contraste WCAG e seleção automática de slots.
- `func Matches(query, label string) bool` — Matching por subsequência (case-insensitive) da paleta de comandos.

### Componentes de UI

- `func ShortcutBadge(t Theme, key string) Seg` — Badge de tecla em vídeo reverso negrito.
- `func Panel(ctx *Context, c *Canvas, r Rect, opts PanelOptions) Rect` — Cartão com borda arredondada (ou ASCII) e título.
- **`(*ScrollPanel)`** — Painel rolável com scrollbar: `ScrollBy(int)`, `ScrollTo(int)`, `Page() int`, `Render(*Context, *Canvas, Rect, PanelOptions, []Line) Rect`, `Body(*Context, *Canvas, Rect, Rect, []Line)`.
- `func Split(avail, gap, minH int, wants ...int) []int` — Divide altura disponível proporcionalmente entre blocos.
- `func KeyValueTable(ctx *Context, rows []KVRow) []Line` / `func KV(label, value string) KVRow` — Tabela chave/valor alinhada.
- **`(*Table)`** — Tabela ordenável e selecionável: `SetRows`, `Rows`, `Current`, `Move`, `Select`, `SortBy`, `Render`.
- **`(*List)`** — Lista selecionável dentro de cartão: `Move(delta, n int)`, `ListPanel(*Context, *Canvas, Rect, ListOptions)`.
- **Componentes auxiliares** — `StateView`, `Spinner`, `ProgressBar`, `Link`, `LinkZone`, `ButtonWidth`, `Button`, `Buttons`, `Heading`, `Dim`, `Bullets`: estados vazios/carregamento/erro, barras, links OSC 8, botões e tipografia.

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

