# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/tui`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 45 tipo(s), 44 função(ões), 77 método(s), 6 constante(s), 5 variável(is)

## Pacote `tui`

```go
import "github.com/promovaweb/go-sdk/runtime/tui"
```

Cell canvas of the TUI.

Bubble Tea renders whatever string View returns. The shell does not glue
styled strings together: it draws every frame into a grid of cells, one
per terminal column and row, and turns the grid into a string at the end.
That gives three guarantees the tests rely on:

  - every line of a frame has exactly the terminal width;
  - text is clipped to the rectangle it was drawn in, so it never lands
    on a border or leaves its panel;
  - mouse zones and focus stops are recorded with the same coordinates the
    text was drawn at, so a click always hits what the person sees.

Overlays (dialogs, palette, help, toasts) are drawn on the same grid after
the screen, so they cover it cell by cell.

Shared components of the TUI.

Every component draws into a rectangle of the canvas and clips to it, so
content never lands on a border or outside its panel. Components that can
be clicked record a mouse zone with the same rectangle they drew, and the
ones that take the keyboard record a Tab stop in drawing order. A click on
a button runs the same function as the key of its action.

  - ShortcutBadge: a key in bold reverse video, used wherever a key shows.
  - Panel: rounded card with the title inside the top border.
  - ScrollPanel: Panel with a viewport, wheel scrolling and a thin
    scrollbar on the right border, shown only when the content overflows.
  - KeyValueTable: dim labels and values aligned in two columns.
  - Table: header that sorts on click, `›` selection, rows that select on
    the first click and activate on the second, keyboard and wheel.
  - ListPanel: list with scrolling, selection and clickable rows.
  - StateView: centered block for loading, empty and error, with a button.
  - Spinner, ProgressBar, Link and Button.

Context handed to screens: theme, icons, layout and the services of the
shell (navigation, toasts, status, dialogs, clipboard, async work).

Every method only records what to do; the shell turns the records into
tea.Cmd values at the end of Update. Dialogs answer through callbacks,
because Bubble Tea never waits inside Update.

TUI icons.

Three sets with the same role names, chosen by `tui.icons` in
settings.toml:

  - nerd: Nerd Font glyphs. Ghostty, Kitty and WezTerm ship them as a
    fallback font; Omarchy configures a Nerd Font in its terminals.
  - unicode: single-cell symbols found in common monospace fonts.
  - ascii: plain characters for the Linux console and minimal fonts.

`auto` (default) picks nerd on terminals known to draw Nerd Font glyphs,
ascii on the Linux console and unicode elsewhere. Screens read icons from
the context and never hard-code a glyph.

Markdown rendering for the TUI with glamour.

The style config is built here from the theme, so every color glamour
emits is a palette slot (`"4"`, `"5"`…), never a 256-color index or RGB.
Code blocks are not highlighted (chroma brings fixed colors). The ANSI
output is parsed back into styled lines for the canvas; ParseANSI drops
any color outside the 16 slots as a second guard.

Modal layer of the TUI: dialogs, command palette, help and toasts.

One modal is open at a time. While it is open it receives every key, the
shell's Tab ring is suspended (the dialog keeps Tab inside itself) and a
backdrop zone covers the screen: a click outside the modal cancels it. On
close the focus goes back to the control that had it. Every modal works by
keyboard and mouse:

  - confirm: Enter runs the focused button, y and n answer, ← → and Tab
    move between buttons, Esc cancels.
  - prompt: one-line editor (typing, paste, Backspace, Ctrl+U clears,
    ← → Home End), Enter submits through Validate, Esc cancels. Secret
    prompts show bullets; the value never reaches a frame.
  - choose and palette: ↑ ↓, PgUp PgDn, Home End, Enter, Esc; j and k in
    choose; the palette filters by the typed text (letters in sequence).
  - secret: a one-time value hidden by bullets; c copies through OSC 52,
    v shows or hides, Esc closes; Tab, Shift+Tab, ← → move between the
    buttons. The value is wiped from the dialog when it closes.
  - help: rows with a command run on click or Enter; Esc or ? closes it.

Toasts stack at the bottom right, at most three, close after 4 seconds or
on a click and never take the keyboard.

Entry point of the TUI on a real terminal.

Run builds the shell over the screens it receives and runs the Bubble Tea
program until the user quits with q, Esc or Ctrl+C. Bubble Tea leaves the
alternate screen, the mouse modes and the raw mode on every exit path, so
the terminal is handed back as it was.

Contract of a TUI screen (tab).

Each screen lives in `screens/<id>.go`, implements Screen and is listed in
`screens/registry.go`; the order of the list is the order of the tabs.

Every interaction has a key, a mouse path and a palette entry. A screen
declares its commands in Actions: the shell runs each one by key, shows it
in the key bar, in the help box and in the command palette (Ctrl+K), and
runs it on a click. Clickable elements inside the content (rows, buttons)
call the same function an action calls.

Bubble Tea's rule holds: Update never blocks. A screen that reads files,
decrypts the vault or renders Markdown does it in ctx.Async, which runs
the work as a tea.Cmd and hands the result to Screen.Update. A result that
arrives after the screen was left or rebuilt is discarded by the shell.

The shell owns layout and dialogs. Screens read ctx.Layout() to compose
for the current width, ask with ctx.Confirm, ctx.Prompt and ctx.Choose,
hand a one-time secret to ctx.Secret, report with ctx.Notify and
ctx.Status, and list files in Watch to be refreshed when another process
changes them.

TUI shell: the Bubble Tea model that owns the frame.

Frame layout:

	▌ Title  v0.1.0  platform
	╭ Menu ───────────────────────────────────────────╮
	│ 1 ⌂ Overview   2 ⚙ Settings   3 ◈ Credentials …  │
	╰─────────────────────────────────────────────────╯
	active screen (or "Terminal too small" below 60×16)
	status   screen actions   ? help   q quit          ^K commands

Every command has a key, a mouse path and a palette entry. Keys: ← → [ ]
and 1..9 switch tabs; Tab and Shift+Tab walk the menu, the controls of the
screen and the footer in visual order and wrap around; Ctrl+K or : opens
the palette; ? opens the help; q, Esc or Ctrl+C quit (Esc closes a dialog
first). Mouse: click a tab, a bar item, a palette or help row, a button or
a row; the wheel over the tabs switches tabs.

The shell remounts the active screen when the width class changes,
refreshes screens whose Watch files change on disk (polled once a second),
pauses the active screen while the terminal window is in the background,
sets the window title and drops async results of screens that were left.

Spacing tokens of the TUI, in terminal cells, by width class.

System label shown in the header: the Linux distribution's display name,
macOS, Windows or the platform name.

Text helpers of the TUI: styled lines, cell width, truncation with an
ellipsis, word wrapping and the parser that turns ANSI-styled text (the
Markdown rendered by glamour) back into styled segments for the canvas.

Theme of the TUI: every role points at a slot of the terminal's 16-color
ANSI palette or at the terminal's default foreground and background.

There is no RGB color in this file or anywhere in the TUI. The terminal
paints each slot with its own theme, so changing the terminal theme changes
the TUI at once and transparency keeps working. When the terminal answers
the palette query (OSC 4 for the 16 slots, OSC 10 and OSC 11 for the
defaults) within 300 ms, ChooseTerminalSlots uses the reported colors only
to decide which slot fills each role (readable dim text, selection shade,
accents with contrast, key bar text). Without an answer the defaults hold.

### Constantes

- `ControlGap` = `2`: Control spacing for inline controls and modal content.
- `MinHeight` = `16`: Smallest terminal the shell lays screens out in.
- `MinWidth` = `60`: Smallest terminal the shell lays screens out in.
- `ModalPadX` = `2`: Control spacing for inline controls and modal content.
- `ModalPadY` = `1`: Control spacing for inline controls and modal content.
- `ToastDuration` = `4 * time.Second`: ToastDuration is how long a toast stays on screen.

### Variáveis e Erros

- `DefaultTerminalSlots`: DefaultTerminalSlots are the slots used when the terminal does not report
- `ErrInterrupted`: ErrInterrupted is returned by Run when a SIGINT from outside the TUI
- `Glyphs`: Glyphs used by the screens; all take one cell.
- `IconModes`: IconModes are the values accepted by `tui.icons`; the first is the default.
- `IconSets`: IconSets holds the three glyph sets by name.

### Funções

```go
func Button(ctx *Context, c *Canvas, x, y, maxW int, b ButtonSpec) int
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `x int`, `y int`, `maxW int`, `b ButtonSpec`
- **Retornos:** `int`

Button draws a key badge and a label, records a zone and a Tab stop, and
returns its width.

```go
func ButtonWidth(b ButtonSpec) int
```

- **Parâmetros:** `b ButtonSpec`
- **Retornos:** `int`

ButtonWidth returns the cells a button takes.

```go
func Buttons(ctx *Context, c *Canvas, x, y, maxW int, buttons []ButtonSpec) int
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `x int`, `y int`, `maxW int`, `buttons []ButtonSpec`
- **Retornos:** `int`

Buttons draws a row of buttons two cells apart and returns the width used.

```go
func Contrast(a, b RGB) float64
```

- **Parâmetros:** `a RGB`, `b RGB`
- **Retornos:** `float64`

Contrast returns the WCAG contrast ratio between two colors, from 1 to 21.

```go
func CurrentSystemLabel() string
```

- **Retornos:** `string`

CurrentSystemLabel returns SystemLabel for the running system.

```go
func DetectIconSet(env IconEnvironment) string
```

- **Parâmetros:** `env IconEnvironment`
- **Retornos:** `string`

DetectIconSet chooses the set for `auto`: nerd on Ghostty, Kitty, WezTerm
and Omarchy, ascii on the Linux console and `dumb`, unicode elsewhere.

```go
func FitText(s string, maxW int, middle bool) string
```

- **Parâmetros:** `s string`, `maxW int`, `middle bool`
- **Retornos:** `string`

FitText cuts s to at most max cells. It keeps the start and ends with "…",
or, with middle, keeps the start and the end around a "…" (paths and URLs
keep their suffix).

```go
func LinkZone(ctx *Context, c *Canvas, r Rect, url string)
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `r Rect`, `url string`

LinkZone makes a drawn link clickable: the click copies the URL.

```go
func MarkdownStyle(t Theme, ascii bool) gansi.StyleConfig
```

- **Parâmetros:** `t Theme`, `ascii bool`
- **Retornos:** `gansi.StyleConfig`

MarkdownStyle returns the glamour style config of the theme.

```go
func Matches(query, label string) bool
```

- **Parâmetros:** `query string`, `label string`
- **Retornos:** `bool`

Matches is the case-insensitive subsequence match used by the palette.

```go
func PaletteQuery() string
```

- **Retornos:** `string`

PaletteQuery is the escape sequence that asks the terminal for the 16
palette slots (OSC 4). OSC 10 and 11 are asked through Bubble Tea.

```go
func Run(opts RunOptions) error
```

- **Parâmetros:** `opts RunOptions`
- **Retornos:** `error`

Run opens the TUI on the process terminal and returns when it closes.

```go
func Spinner(ctx *Context) string
```

- **Parâmetros:** `ctx *Context`
- **Retornos:** `string`

Spinner returns the current spinner frame and asks for animation frames.

```go
func Split(avail, gap, minH int, wants ...int) []int
```

- **Parâmetros:** `avail int`, `gap int`, `minH int`, `wants ...int`
- **Retornos:** `[]int`

Split divides avail rows among parts separated by gap rows. Each part gets
what it wants when everything fits; otherwise parts shrink in proportion,
keeping at least minH rows each while there is room.

```go
func StateView(ctx *Context, c *Canvas, r Rect, opts StateViewOptions)
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `r Rect`, `opts StateViewOptions`

StateView draws a centered block for loading, empty or error states.

```go
func SystemLabel(goos string, read func(string) (string, error)) string
```

- **Parâmetros:** `goos string`, `read func(string) (string, error)`
- **Retornos:** `string`

SystemLabel returns the display name of the system. read is injectable for
tests; nil reads the file system.

```go
func TextWidth(s string) int
```

- **Parâmetros:** `s string`
- **Retornos:** `int`

TextWidth returns the number of terminal cells s takes.

```go
func WithIcon(icons IconSet, name IconName, text string) string
```

- **Parâmetros:** `icons IconSet`, `name IconName`, `text string`
- **Retornos:** `string`

WithIcon prefixes text with the icon and a space; an empty icon adds nothing.

```go
func Wrap(s string, width int) []string
```

- **Parâmetros:** `s string`, `width int`
- **Retornos:** `[]string`

Wrap breaks s into lines of at most width cells, at spaces when possible.
Existing newlines are kept; a word longer than the width is split.

### Tipos

#### `type Action` (struct)

```go
type Action struct {
	// Keys are Bubble Tea key strings ("r", "enter", "delete", "pgup", "G").
	Keys []string
	// Label is the key shown in the bar and help; the first key by default.
	Label string
	// Description is the short verb shown next to the key and searched by the palette.
	Description string
	Icon        IconName
	// Hidden keeps the action out of the key bar (still in help, palette and keys).
	Hidden bool
	Run    func(ctx *Context)
}
```

Action is a command reachable by key, mouse, help and palette.

**Campos:**

- `Keys` (`[]string`): Keys are Bubble Tea key strings ("r", "enter", "delete", "pgup", "G").
- `Label` (`string`): Label is the key shown in the bar and help; the first key by default.
- `Description` (`string`): Description is the short verb shown next to the key and searched by the palette.
- `Icon` (`IconName`)
- `Hidden` (`bool`): Hidden keeps the action out of the key bar (still in help, palette and keys).
- `Run` (`func(ctx *Context)`)

**Métodos:**

```go
func (a Action) KeyLabel() string
```

- **Retornos:** `string`

KeyLabel returns the label shown for the action key.

#### `type BaseScreen` (struct)

```go
type BaseScreen struct{}
```

BaseScreen gives no-op lifecycle methods to embed in a screen.

**Métodos:**

```go
func (BaseScreen) Actions() []Action
```

- **Retornos:** `[]Action`

Actions returns no actions.

```go
func (BaseScreen) OnEnter(*Context)
```

- **Parâmetros:** `*Context`

OnEnter does nothing.

```go
func (BaseScreen) OnLeave(*Context)
```

- **Parâmetros:** `*Context`

OnLeave does nothing.

```go
func (BaseScreen) OnPause(*Context)
```

- **Parâmetros:** `*Context`

OnPause does nothing.

```go
func (BaseScreen) OnResume(*Context)
```

- **Parâmetros:** `*Context`

OnResume does nothing.

```go
func (BaseScreen) Update(*Context, any)
```

- **Parâmetros:** `*Context`, `any`

Update ignores async results.

```go
func (BaseScreen) Watch() []string
```

- **Retornos:** `[]string`

Watch returns no files.

#### `type ButtonSpec` (struct)

```go
type ButtonSpec struct {
	Key     string
	Label   string
	ID      string
	OnPress func()
	Danger  bool
}
```

ButtonSpec describes a button: key, label and the function it runs.

**Campos:**

- `Key` (`string`)
- `Label` (`string`)
- `ID` (`string`)
- `OnPress` (`func()`)
- `Danger` (`bool`)

#### `type Canvas` (struct)

```go
type Canvas struct {
	W, H  int
	cells [][]Cell
	zones []Zone
	focus []FocusStop
	// clip limits every drawing call; the shell sets it per region.
	clip Rect
}
```

Canvas is the grid one frame is drawn into.

**Campos:**

- `W` (`int`)
- `H` (`int`)

**Construtores:**

```go
func NewCanvas(w, h int) *Canvas
```

- **Parâmetros:** `w int`, `h int`
- **Retornos:** `*Canvas`

NewCanvas returns a blank canvas of w×h cells in the default colors.

**Métodos:**

```go
func (c *Canvas) Box(r Rect, border Style, title Line, ascii bool)
```

- **Parâmetros:** `r Rect`, `border Style`, `title Line`, `ascii bool`

Box draws a rounded border around r with an optional title inside the top
edge. The title is clipped so it never covers a corner.

```go
func (c *Canvas) CellAt(x, y int) Cell
```

- **Parâmetros:** `x int`, `y int`
- **Retornos:** `Cell`

CellAt returns the cell at (x, y); out of range returns a blank cell.

```go
func (c *Canvas) Clip(r Rect) Rect
```

- **Parâmetros:** `r Rect`
- **Retornos:** `Rect`

Clip restricts drawing to r (inside the canvas) and returns the previous clip.

```go
func (c *Canvas) Fill(r Rect, st Style)
```

- **Parâmetros:** `r Rect`, `st Style`

Fill paints every cell of r with a space in style st.

```go
func (c *Canvas) FocusStops() []FocusStop
```

- **Retornos:** `[]FocusStop`

FocusStops returns the Tab stops recorded in drawing order.

```go
func (c *Canvas) Focusable(stop FocusStop)
```

- **Parâmetros:** `stop FocusStop`

Focusable records a Tab stop in visual order.

```go
func (c *Canvas) Line(x, y, maxW int, line Line) int
```

- **Parâmetros:** `x int`, `y int`, `maxW int`, `line Line`
- **Retornos:** `int`

Line draws a styled line at (x, y) within maxW cells and returns the cells used.

```go
func (c *Canvas) PlainLines() []string
```

- **Retornos:** `[]string`

PlainLines returns the frame as text without styles, one string per row.

```go
func (c *Canvas) Render() string
```

- **Retornos:** `string`

Render returns the frame with ANSI styles, rows joined by newlines.

```go
func (c *Canvas) SetClip(r Rect)
```

- **Parâmetros:** `r Rect`

SetClip restores a clip returned by Clip.

```go
func (c *Canvas) Text(x, y, maxW int, s string, st Style) int
```

- **Parâmetros:** `x int`, `y int`, `maxW int`, `s string`, `st Style`
- **Retornos:** `int`

Text draws s at (x, y) using at most maxW cells and returns the cells used.
Control characters are dropped; wide characters that do not fit are cut.

```go
func (c *Canvas) Zone(z Zone)
```

- **Parâmetros:** `z Zone`

Zone records a mouse zone; it is clipped to the current clip.

```go
func (c *Canvas) Zones() []Zone
```

- **Retornos:** `[]Zone`

Zones returns the mouse zones recorded in drawing order.

#### `type Cell` (struct)

```go
type Cell struct {
	Ch    string
	Style Style
	cont  bool
}
```

Cell is one terminal cell. A wide character occupies its cell and marks the
next one as a continuation.

**Campos:**

- `Ch` (`string`)
- `Style` (`Style`)

#### `type ChooseOptions` (struct)

```go
type ChooseOptions struct {
	Title   string
	Items   []string
	Initial int
}
```

ChooseOptions configure a single-choice dialog.

**Campos:**

- `Title` (`string`)
- `Items` (`[]string`)
- `Initial` (`int`)

#### `type Color` (named)

```go
type Color int
```

Color is a palette reference: a slot from 0 to 15 of the terminal's ANSI
palette, or DefaultColor for the terminal's own foreground or background.
The TUI never holds an RGB value.

#### `type Column` (struct)

```go
type Column struct {
	Key   string
	Title string
	// Width fixes the column width; 0 shares the remaining space.
	Width int
}
```

Column describes a Table column.

**Campos:**

- `Key` (`string`)
- `Title` (`string`)
- `Width` (`int`): Width fixes the column width; 0 shares the remaining space.

#### `type ConfirmOptions` (struct)

```go
type ConfirmOptions struct {
	Title   string
	Message string
	// ConfirmLabel is the label of the confirm button; "Confirm" by default.
	ConfirmLabel string
	// Danger paints the confirm button with the error color.
	Danger bool
}
```

ConfirmOptions configure a yes/no dialog.

**Campos:**

- `Title` (`string`)
- `Message` (`string`)
- `ConfirmLabel` (`string`): ConfirmLabel is the label of the confirm button; "Confirm" by default.
- `Danger` (`bool`): Danger paints the confirm button with the error color.

#### `type Context` (struct)

```go
type Context struct {
	m      *Model
	screen Screen
}
```

Context is the view a screen has of the shell. It is valid only during
the call that received it.

**Métodos:**

```go
func (c *Context) Animate()
```

Animate asks the shell for animation frames while something moves. Frames
stop when no render asks for them and while the window is in the background.

```go
func (c *Context) Async(work func() any)
```

- **Parâmetros:** `work func() any`

Async runs work as a tea.Cmd and hands its result to Screen.Update. The
result is dropped when the screen was left or rebuilt in the meantime.

```go
func (c *Context) Choose(opts ChooseOptions, answer func(index int, ok bool))
```

- **Parâmetros:** `opts ChooseOptions`, `answer func(index int, ok bool)`

Choose opens a choice dialog; answer receives the index and ok=false on Esc.

```go
func (c *Context) Confirm(opts ConfirmOptions, answer func(ok bool))
```

- **Parâmetros:** `opts ConfirmOptions`, `answer func(ok bool)`

Confirm opens a yes/no dialog; answer receives true on confirm.

```go
func (c *Context) Copy(text, what string)
```

- **Parâmetros:** `text string`, `what string`

Copy sends text to the terminal clipboard through OSC 52 and shows a toast.
OSC 52 never confirms the write, so the toast asks to paste and check.

```go
func (c *Context) Do(work func() any)
```

- **Parâmetros:** `work func() any`

Do runs work that changes data outside the event loop. Unlike Async, the
answer always reaches the screen, even when it was left or reloaded in the
meantime: a new secret shown once must never be dropped.

```go
func (c *Context) Focus(id string)
```

- **Parâmetros:** `id string`

Focus moves the keyboard focus to the control with this id.

```go
func (c *Context) Focused(id string) bool
```

- **Parâmetros:** `id string`
- **Retornos:** `bool`

Focused reports whether the control with this id has the keyboard focus.

```go
func (c *Context) Frame() int
```

- **Retornos:** `int`

Frame returns the animation frame counter for spinners.

```go
func (c *Context) GoTo(id string)
```

- **Parâmetros:** `id string`

GoTo switches to the tab with the given id.

```go
func (c *Context) Height() int
```

- **Retornos:** `int`

Height returns the terminal height in cells.

```go
func (c *Context) Hovered(id string) bool
```

- **Parâmetros:** `id string`
- **Retornos:** `bool`

Hovered reports whether the pointer is over the zone with this id.

```go
func (c *Context) Icons() IconSet
```

- **Retornos:** `IconSet`

Icons returns the active icon set.

```go
func (c *Context) Layout() Layout
```

- **Retornos:** `Layout`

Layout returns the current width class.

```go
func (c *Context) Motion() bool
```

- **Retornos:** `bool`

Motion reports whether `tui.motion` allows short animations.

```go
func (c *Context) Notify(message string, tone NotifyTone)
```

- **Parâmetros:** `message string`, `tone NotifyTone`

Notify shows a toast at the bottom right for a few seconds.

```go
func (c *Context) Prompt(opts PromptOptions, answer func(value string, ok bool))
```

- **Parâmetros:** `opts PromptOptions`, `answer func(value string, ok bool)`

Prompt opens a text dialog; answer receives the value and ok=false on Esc.

```go
func (c *Context) Quit()
```

Quit closes the TUI.

```go
func (c *Context) Refresh()
```

Refresh rebuilds the active screen from scratch (OnLeave, Mount, OnEnter).

A screen that is no longer open ignores it: opening it again mounts it.

```go
func (c *Context) Secret(opts SecretOptions, done func())
```

- **Parâmetros:** `opts SecretOptions`, `done func()`

Secret shows a one-time secret; done runs when the dialog closes.

```go
func (c *Context) Space() Spacing
```

- **Retornos:** `Spacing`

Space returns the spacing tokens of the current width class.

```go
func (c *Context) Status(text string)
```

- **Parâmetros:** `text string`

Status sets the text at the left of the status bar for this screen.

```go
func (c *Context) Theme() Theme
```

- **Retornos:** `Theme`

Theme returns the active theme.

```go
func (c *Context) Width() int
```

- **Retornos:** `int`

Width returns the terminal width in cells.

#### `type FocusStop` (struct)

```go
type FocusStop struct {
	ID       string
	Rect     Rect
	Activate func()
}
```

FocusStop is one control reachable by Tab, in drawing (visual) order.

**Campos:**

- `ID` (`string`)
- `Rect` (`Rect`)
- `Activate` (`func()`)

#### `type HelpRow` (struct)

```go
type HelpRow struct {
	Key         string
	Description string
	Icon        IconName
	Run         func()
	// Literal shows the key as plain text instead of a badge (mouse rows).
	Literal bool
}
```

HelpRow is one row of the help box; Run makes it clickable.

**Campos:**

- `Key` (`string`)
- `Description` (`string`)
- `Icon` (`IconName`)
- `Run` (`func()`)
- `Literal` (`bool`): Literal shows the key as plain text instead of a badge (mouse rows).

#### `type HelpSection` (struct)

```go
type HelpSection struct {
	Title string
	Rows  []HelpRow
}
```

HelpSection groups help rows under a title.

**Campos:**

- `Title` (`string`)
- `Rows` (`[]HelpRow`)

#### `type IconEnvironment` (struct)

```go
type IconEnvironment struct {
	Getenv func(string) string
	Home   string
	Exists func(string) bool
}
```

IconEnvironment is what DetectIconSet reads; injectable for tests.

**Campos:**

- `Getenv` (`func(string) string`)
- `Home` (`string`)
- `Exists` (`func(string) bool`)

#### `type IconName` (named)

```go
type IconName string
```

IconName is the role of an icon: what it means, not how it looks.

#### `type IconSet` (struct)

```go
type IconSet struct {
	Name   string
	glyphs map[IconName]string
}
```

IconSet maps every role to a glyph; an empty glyph means no icon.

**Campos:**

- `Name` (`string`)

**Construtores:**

```go
func ResolveIcons(mode string, env IconEnvironment) IconSet
```

- **Parâmetros:** `mode string`, `env IconEnvironment`
- **Retornos:** `IconSet`

ResolveIcons returns the set for a mode; `auto` and unknown values detect.

**Métodos:**

```go
func (s IconSet) Get(name IconName) string
```

- **Parâmetros:** `name IconName`
- **Retornos:** `string`

Get returns the glyph of a role.

#### `type KVRow` (struct)

```go
type KVRow struct {
	Label   string
	Value   string
	Color   Color
	Colored bool
}
```

KVRow is one row of a KeyValueTable. Without Colored the value uses the text color.

**Campos:**

- `Label` (`string`)
- `Value` (`string`)
- `Color` (`Color`)
- `Colored` (`bool`)

**Construtores:**

```go
func KV(label, value string) KVRow
```

- **Parâmetros:** `label string`, `value string`
- **Retornos:** `KVRow`

KV builds a KVRow in the text color.

#### `type Layout` (named)

```go
type Layout string
```

Layout is the width class: wide from 120 columns, medium from 80,
compact below. Below 60×16 the shell shows "Terminal too small" instead.

**Construtores:**

```go
func LayoutFor(width int) Layout
```

- **Parâmetros:** `width int`
- **Retornos:** `Layout`

LayoutFor returns the width class of a terminal width.

#### `type Line` (named)

```go
type Line []Seg
```

Line is a sequence of styled segments drawn on one row.

**Construtores:**

```go
func Bullets(ctx *Context, items []string, marker string) []Line
```

- **Parâmetros:** `ctx *Context`, `items []string`, `marker string`
- **Retornos:** `[]Line`

Bullets returns one line per item with a marker.

```go
func Dim(ctx *Context, text string) Line
```

- **Parâmetros:** `ctx *Context`, `text string`
- **Retornos:** `Line`

Dim returns a dim line.

```go
func Heading(ctx *Context, text string) Line
```

- **Parâmetros:** `ctx *Context`, `text string`
- **Retornos:** `Line`

Heading returns a bold heading line.

```go
func KeyValueTable(ctx *Context, rows []KVRow) []Line
```

- **Parâmetros:** `ctx *Context`, `rows []KVRow`
- **Retornos:** `[]Line`

KeyValueTable returns dim labels padded to the widest one and the values.

```go
func L(text string, st Style) Line
```

- **Parâmetros:** `text string`, `st Style`
- **Retornos:** `Line`

L builds a one-segment line.

```go
func ParseANSI(s string, base Style) []Line
```

- **Parâmetros:** `s string`, `base Style`
- **Retornos:** `[]Line`

ParseANSI converts text with SGR escape sequences into styled lines.
Only palette colors survive: 30-37, 90-97, 40-47, 100-107 and the
256-color forms with an index below 16. Any other color (an index of 16 or
more, or RGB) falls back to the base color, so a rendered document can never
bring a fixed color into the TUI. OSC 8 hyperlinks become Style.Link.

```go
func ProgressBar(ctx *Context, value float64, width int, label string) Line
```

- **Parâmetros:** `ctx *Context`, `value float64`, `width int`, `label string`
- **Retornos:** `Line`

ProgressBar returns a bar of width cells for a value from 0 to 1.

```go
func RenderMarkdown(source string, width int, t Theme, ascii bool) ([]Line, error)
```

- **Parâmetros:** `source string`, `width int`, `t Theme`, `ascii bool`
- **Retornos:** `[]Line`, `error`

RenderMarkdown renders Markdown wrapped at width cells into styled lines.
Leading and trailing blank lines are removed.

**Métodos:**

```go
func (l Line) String() string
```

- **Retornos:** `string`

String returns the text of the line without styles.

```go
func (l Line) Width() int
```

- **Retornos:** `int`

Width returns the cell width of the line.

#### `type List` (struct)

```go
type List struct {
	Selected int
	offset   int
}
```

List is a selectable list of items.

**Campos:**

- `Selected` (`int`)

**Métodos:**

```go
func (l *List) ListPanel(ctx *Context, c *Canvas, r Rect, opts ListOptions)
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `r Rect`, `opts ListOptions`

ListPanel draws a list inside a card.

```go
func (l *List) Move(delta, n int)
```

- **Parâmetros:** `delta int`, `n int`

Move changes the highlight by delta without activating.

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	Title   string
	Icon    IconName
	Items   []string
	Active  bool
	FocusID string
	// OnSelect runs when a row is clicked or Enter is pressed while focused.
	OnSelect func(index int)
}
```

ListOptions configure one render of a ListPanel.

**Campos:**

- `Title` (`string`)
- `Icon` (`IconName`)
- `Items` (`[]string`)
- `Active` (`bool`)
- `FocusID` (`string`)
- `OnSelect` (`func(index int)`): OnSelect runs when a row is clicked or Enter is pressed while focused.

#### `type Model` (struct)

```go
type Model struct {
	opts    Options
	screens []Screen
	active  int

	width, height int
	layout        Layout
	small         bool

	theme      Theme
	themeReady bool
	colors     TerminalColors
	icons      IconSet
	motion     bool
	mouse      bool
	title      string
	version    string
	system     string

	gens     map[string]int
	statuses map[string]string

	pending []tea.Cmd
	timers  []timer

	zones   []Zone
	focus   []FocusStop
	focusID string
	hoverID string
	pointer bool

	modal        modal
	modalFocus   string
	modalSlide   int
	toasts       []*toast
	toastSeq     int
	frame        int
	animWanted   bool
	animRunning  bool
	paused       bool
	watchSig     string
	watchPending bool

	quitting bool
	last     *Canvas
}
```

Model is the Bubble Tea model of the TUI.

**Construtores:**

```go
func NewModel(opts Options) *Model
```

- **Parâmetros:** `opts Options`
- **Retornos:** `*Model`

NewModel builds the shell. The initial tab is mounted at once.

**Métodos:**

```go
func (m *Model) Draw() *Canvas
```

- **Retornos:** `*Canvas`

Draw renders the frame into a canvas and keeps its zones and Tab stops.

```go
func (m *Model) FireTimers() []tea.Cmd
```

- **Retornos:** `[]tea.Cmd`

FireTimers delivers the messages scheduled in Manual mode and returns
their commands. Tests use it to expire toasts and run the file watch.

```go
func (m *Model) FocusID() string
```

- **Retornos:** `string`

FocusID returns the id of the focused control.

```go
func (m *Model) FocusRing() []string
```

- **Retornos:** `[]string`

FocusRing returns the ids of the Tab stops of the last frame, in order.

```go
func (m *Model) Init() tea.Cmd
```

- **Retornos:** `tea.Cmd`

Init starts the palette query, the file watch and the first loads.

```go
func (m *Model) Last() *Canvas
```

- **Retornos:** `*Canvas`

Last returns the canvas of the last frame.

```go
func (m *Model) ModalOpen() bool
```

- **Retornos:** `bool`

ModalOpen reports whether a dialog, the palette or the help is open.

```go
func (m *Model) Quitting() bool
```

- **Retornos:** `bool`

Quitting reports whether the shell asked Bubble Tea to quit.

```go
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
```

- **Parâmetros:** `msg tea.Msg`
- **Retornos:** `tea.Model`, `tea.Cmd`

Update handles one message. It never blocks: slow work runs in commands.

```go
func (m *Model) View() tea.View
```

- **Retornos:** `tea.View`

View renders the frame.

#### `type NotifyTone` (named)

```go
type NotifyTone string
```

NotifyTone is the tone of a toast.

#### `type Options` (struct)

```go
type Options struct {
	// Title is the application title shown in the header and window title.
	Title string
	// Version is the application version shown in the header (without leading "v").
	Version string
	// Screens are the tabs, in order.
	Screens []Screen
	// InitialTab is the id of the first tab; empty uses the first screen.
	InitialTab string
	Icons      IconSet
	Motion     bool
	Mouse      bool
	// Theme skips the palette query and uses this theme (tests).
	Theme *Theme
	// Width and Height set the initial size (tests); the terminal reports it otherwise.
	Width, Height int
	// Manual keeps timers out of Bubble Tea so tests fire them by hand.
	Manual bool
	// System is the platform label in the header; empty detects it.
	System string
}
```

Options configure the shell.

**Campos:**

- `Title` (`string`): Title is the application title shown in the header and window title.
- `Version` (`string`): Version is the application version shown in the header (without leading "v").
- `Screens` (`[]Screen`): Screens are the tabs, in order.
- `InitialTab` (`string`): InitialTab is the id of the first tab; empty uses the first screen.
- `Icons` (`IconSet`)
- `Motion` (`bool`)
- `Mouse` (`bool`)
- `Theme` (`*Theme`): Theme skips the palette query and uses this theme (tests).
- `Width` (`int`): Width and Height set the initial size (tests); the terminal reports it otherwise.
- `Height` (`int`): Width and Height set the initial size (tests); the terminal reports it otherwise.
- `Manual` (`bool`): Manual keeps timers out of Bubble Tea so tests fire them by hand.
- `System` (`string`): System is the platform label in the header; empty detects it.

#### `type PaletteEntry` (struct)

```go
type PaletteEntry struct {
	Label string
	Hint  string
	Icon  IconName
	Run   func()
}
```

PaletteEntry is one runnable entry of the command palette.

**Campos:**

- `Label` (`string`)
- `Hint` (`string`)
- `Icon` (`IconName`)
- `Run` (`func()`)

#### `type PanelOptions` (struct)

```go
type PanelOptions struct {
	Title  string
	Icon   IconName
	Active bool
}
```

PanelOptions configure a card.

**Campos:**

- `Title` (`string`)
- `Icon` (`IconName`)
- `Active` (`bool`)

#### `type Preferences` (struct)

```go
type Preferences struct {
	InitialTab string
	Icons      string
	Motion     bool
	Mouse      bool
}
```

Preferences are the user-configurable TUI preferences.

**Campos:**

- `InitialTab` (`string`)
- `Icons` (`string`)
- `Motion` (`bool`)
- `Mouse` (`bool`)

**Construtores:**

```go
func DefaultPreferences() Preferences
```

- **Retornos:** `Preferences`

DefaultPreferences returns the default TUI preferences: first tab,
automatic icons, motion and mouse enabled.

#### `type PromptOptions` (struct)

```go
type PromptOptions struct {
	Title       string
	Label       string
	Initial     string
	Placeholder string
	// Secret shows bullets; the typed value never reaches a frame.
	Secret bool
	// Validate returns a message to keep the dialog open, or "" to accept.
	Validate func(string) string
}
```

PromptOptions configure a one-line text dialog.

**Campos:**

- `Title` (`string`)
- `Label` (`string`)
- `Initial` (`string`)
- `Placeholder` (`string`)
- `Secret` (`bool`): Secret shows bullets; the typed value never reaches a frame.
- `Validate` (`func(string) string`): Validate returns a message to keep the dialog open, or "" to accept.

#### `type RGB` (named)

```go
type RGB [3]uint8
```

RGB is a color reported by the terminal, used only to measure contrast.

**Construtores:**

```go
func FromColor(c color.Color) *RGB
```

- **Parâmetros:** `c color.Color`
- **Retornos:** `*RGB`

FromColor converts a color reported by Bubble Tea into an RGB value.

```go
func ParsePaletteReply(s string) (slot int, rgb *RGB, ok bool)
```

- **Parâmetros:** `s string`
- **Retornos:** `slot int`, `rgb *RGB`, `ok bool`

ParsePaletteReply reads one OSC 4 answer (`ESC ] 4 ; N ; rgb:… BEL`) and
returns the slot and its color. ok is false for anything else.

```go
func ParseXColor(s string) *RGB
```

- **Parâmetros:** `s string`
- **Retornos:** `*RGB`

ParseXColor parses the forms terminals use in OSC answers:
`rgb:rrrr/gggg/bbbb` (1 to 4 hex digits per channel) and `#rrggbb`.

#### `type Rect` (struct)

```go
type Rect struct{ X, Y, W, H int }
```

Rect is a rectangle of cells.

**Campos:**

- `X` (`int`)
- `Y` (`int`)
- `W` (`int`)
- `H` (`int`)

**Construtores:**

```go
func Panel(ctx *Context, c *Canvas, r Rect, opts PanelOptions) Rect
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `r Rect`, `opts PanelOptions`
- **Retornos:** `Rect`

Panel draws a rounded card and returns the content rectangle inside the
border and the card padding.

**Métodos:**

```go
func (r Rect) Contains(x, y int) bool
```

- **Parâmetros:** `x int`, `y int`
- **Retornos:** `bool`

Contains reports whether the cell (x, y) is inside the rectangle.

```go
func (r Rect) Inset(dx, dy int) Rect
```

- **Parâmetros:** `dx int`, `dy int`
- **Retornos:** `Rect`

Inset shrinks the rectangle by dx columns and dy rows on each side.

```go
func (r Rect) Intersect(o Rect) Rect
```

- **Parâmetros:** `o Rect`
- **Retornos:** `Rect`

Intersect returns the part of r that is also inside o.

#### `type RunOptions` (struct)

```go
type RunOptions struct {
	// Title is the application title shown in the header and window title.
	Title string
	// Version is the application version shown in the header.
	Version string
	// Screens are the tabs, in order.
	Screens []Screen
	// InitialTab overrides Preferences.InitialTab when non-empty.
	InitialTab string
	// Preferences sets icons, motion, mouse and default initial tab.
	// When zero-valued, DefaultPreferences is used.
	Preferences *Preferences
	// Theme skips the terminal palette query when non-nil.
	Theme *Theme
	// System overrides the platform label in the header when non-empty.
	System string
}
```

RunOptions configure Run.

**Campos:**

- `Title` (`string`): Title is the application title shown in the header and window title.
- `Version` (`string`): Version is the application version shown in the header.
- `Screens` (`[]Screen`): Screens are the tabs, in order.
- `InitialTab` (`string`): InitialTab overrides Preferences.InitialTab when non-empty.
- `Preferences` (`*Preferences`): Preferences sets icons, motion, mouse and default initial tab.
- `Theme` (`*Theme`): Theme skips the terminal palette query when non-nil.
- `System` (`string`): System overrides the platform label in the header when non-empty.

#### `type Screen` (interface)

```go
type Screen interface {
	// ID is stable and used by tui.initialTab and --tab.
	ID() string
	// Title is the short tab title.
	Title() string
	// Icon is shown in the tab, the help and the palette.
	Icon() IconName
	// Description is shown in the help and the palette.
	Description() string
	// Actions are the commands of the screen.
	Actions() []Action
	// Watch lists files whose change on disk refreshes the screen.
	Watch() []string
	// Mount (re)builds the state: on first display, on refresh and when the
	// width class changes. Slow work goes through ctx.Async.
	Mount(ctx *Context)
	// Render draws the screen into area. It must not block or change files.
	Render(ctx *Context, c *Canvas, area Rect)
	// Update receives the results of ctx.Async.
	Update(ctx *Context, msg any)
	// OnEnter runs when the tab is shown.
	OnEnter(ctx *Context)
	// OnLeave runs when the tab is hidden, rebuilt or the TUI closes.
	OnLeave(ctx *Context)
	// OnPause runs when the terminal window loses focus; stop timers here.
	OnPause(ctx *Context)
	// OnResume runs when the terminal window gets the focus back.
	OnResume(ctx *Context)
}
```

Screen is one tab of the TUI.

**Métodos da interface:**

- `ID` (`func() string`): ID is stable and used by tui.initialTab and --tab.
- `Title` (`func() string`): Title is the short tab title.
- `Icon` (`func() IconName`): Icon is shown in the tab, the help and the palette.
- `Description` (`func() string`): Description is shown in the help and the palette.
- `Actions` (`func() []Action`): Actions are the commands of the screen.
- `Watch` (`func() []string`): Watch lists files whose change on disk refreshes the screen.
- `Mount` (`func(ctx *Context)`): Mount (re)builds the state: on first display, on refresh and when the
- `Render` (`func(ctx *Context, c *Canvas, area Rect)`): Render draws the screen into area. It must not block or change files.
- `Update` (`func(ctx *Context, msg any)`): Update receives the results of ctx.Async.
- `OnEnter` (`func(ctx *Context)`): OnEnter runs when the tab is shown.
- `OnLeave` (`func(ctx *Context)`): OnLeave runs when the tab is hidden, rebuilt or the TUI closes.
- `OnPause` (`func(ctx *Context)`): OnPause runs when the terminal window loses focus; stop timers here.
- `OnResume` (`func(ctx *Context)`): OnResume runs when the terminal window gets the focus back.

#### `type ScrollPanel` (struct)

```go
type ScrollPanel struct {
	// Offset is the first visible line.
	Offset int
	// lastView is the visible height of the last render, for paging.
	lastView int
	total    int
}
```

ScrollPanel is a card with a vertical viewport over lines of content.

**Campos:**

- `Offset` (`int`): Offset is the first visible line.

**Métodos:**

```go
func (s *ScrollPanel) Body(ctx *Context, c *Canvas, inner, frame Rect, lines []Line)
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `inner Rect`, `frame Rect`, `lines []Line`

Body draws lines in a viewport inside frame (a card already drawn): the
scrollbar goes on the right border of frame and the wheel scrolls.

```go
func (s *ScrollPanel) Page() int
```

- **Retornos:** `int`

Page returns the visible height of the last render (at least 1).

```go
func (s *ScrollPanel) Render(ctx *Context, c *Canvas, r Rect, opts PanelOptions, lines []Line) Rect
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `r Rect`, `opts PanelOptions`, `lines []Line`
- **Retornos:** `Rect`

Render draws the card with lines and returns the content rectangle.

```go
func (s *ScrollPanel) ScrollBy(delta int)
```

- **Parâmetros:** `delta int`

ScrollBy moves the viewport by delta lines, clamped to the content.

```go
func (s *ScrollPanel) ScrollTo(line int)
```

- **Parâmetros:** `line int`

ScrollTo moves the viewport to a line; a negative value goes to the end.

#### `type SecretOptions` (struct)

```go
type SecretOptions struct {
	Title   string
	Message string
	Value   string
}
```

SecretOptions configure the one-time secret dialog. The value starts
hidden; it reaches the frame only after `v` and leaves the dialog's memory
when it closes.

**Campos:**

- `Title` (`string`)
- `Message` (`string`)
- `Value` (`string`)

#### `type Seg` (struct)

```go
type Seg struct {
	Text  string
	Style Style
}
```

Seg is a run of text in one style.

**Campos:**

- `Text` (`string`)
- `Style` (`Style`)

**Construtores:**

```go
func Link(ctx *Context, url, text string) Seg
```

- **Parâmetros:** `ctx *Context`, `url string`, `text string`
- **Retornos:** `Seg`

Link returns a hyperlink segment (OSC 8) in the secondary accent.

```go
func ShortcutBadge(t Theme, key string) Seg
```

- **Parâmetros:** `t Theme`, `key string`
- **Retornos:** `Seg`

ShortcutBadge returns a key drawn in bold reverse video with the terminal's
own foreground and background.

#### `type Spacing` (struct)

```go
type Spacing struct {
	PageX, PageY       int
	CardPadX, CardPadY int
	GapX, GapY         int
	TabGap, LabelGap   int
}
```

Spacing holds the margins, paddings and gaps of one width class.

**Campos:**

- `PageX` (`int`)
- `PageY` (`int`)
- `CardPadX` (`int`)
- `CardPadY` (`int`)
- `GapX` (`int`)
- `GapY` (`int`)
- `TabGap` (`int`)
- `LabelGap` (`int`)

**Construtores:**

```go
func SpacingFor(l Layout) Spacing
```

- **Parâmetros:** `l Layout`
- **Retornos:** `Spacing`

SpacingFor returns the tokens of a width class.

#### `type StateKind` (named)

```go
type StateKind string
```

StateKind is the kind of a StateView.

#### `type StateViewOptions` (struct)

```go
type StateViewOptions struct {
	Kind    StateKind
	Title   string
	Message string
	Action  *ButtonSpec
}
```

StateViewOptions configure a StateView.

**Campos:**

- `Kind` (`StateKind`)
- `Title` (`string`)
- `Message` (`string`)
- `Action` (`*ButtonSpec`)

#### `type Style` (struct)

```go
type Style struct {
	FG        Color
	BG        Color
	Bold      bool
	Faint     bool
	Italic    bool
	Underline bool
	Reverse   bool
	// Link turns the cell into part of an OSC 8 hyperlink.
	Link string
}
```

Style is the look of one cell. Colors are palette references only.

**Campos:**

- `FG` (`Color`)
- `BG` (`Color`)
- `Bold` (`bool`)
- `Faint` (`bool`)
- `Italic` (`bool`)
- `Underline` (`bool`)
- `Reverse` (`bool`)
- `Link` (`string`): Link turns the cell into part of an OSC 8 hyperlink.

**Construtores:**

```go
func Fg(c Color) Style
```

- **Parâmetros:** `c Color`
- **Retornos:** `Style`

Fg returns a plain style with the given foreground.

```go
func Plain() Style
```

- **Retornos:** `Style`

Plain returns the style of unstyled text in the terminal's default colors.

#### `type Table` (struct)

```go
type Table struct {
	Columns []Column
	rows    []map[string]string
	// Selected is the index in the displayed (sorted) order.
	Selected int
	offset   int
	sortKey  string
	desc     bool
	// Empty is the text shown without rows.
	Empty string
}
```

Table is a sortable, selectable table. Rows are maps from column key to text.

**Campos:**

- `Columns` (`[]Column`)
- `Selected` (`int`): Selected is the index in the displayed (sorted) order.
- `Empty` (`string`): Empty is the text shown without rows.

**Métodos:**

```go
func (t *Table) Current() map[string]string
```

- **Retornos:** `map[string]string`

Current returns the selected row, or nil without rows.

```go
func (t *Table) Move(delta int)
```

- **Parâmetros:** `delta int`

Move changes the selection by delta rows.

```go
func (t *Table) Render(ctx *Context, c *Canvas, r Rect, opts TableOptions)
```

- **Parâmetros:** `ctx *Context`, `c *Canvas`, `r Rect`, `opts TableOptions`

Render draws the header and the visible rows inside r.

```go
func (t *Table) Rows() []map[string]string
```

- **Retornos:** `[]map[string]string`

Rows returns the rows in display order.

```go
func (t *Table) Select(i int)
```

- **Parâmetros:** `i int`

Select selects a displayed row by index.

```go
func (t *Table) SetRows(rows []map[string]string)
```

- **Parâmetros:** `rows []map[string]string`

SetRows replaces the rows and keeps the selection when it still exists.

```go
func (t *Table) SortBy(key string)
```

- **Parâmetros:** `key string`

SortBy sorts by a column key; sorting the same key again flips the order.

#### `type TableOptions` (struct)

```go
type TableOptions struct {
	// FocusID registers the table as a Tab stop.
	FocusID string
	// OnActivate runs on Enter while focused and on a second click on a row.
	OnActivate func()
	// OnSelect runs when a click changes the selection.
	OnSelect func()
}
```

TableOptions configure one render of a Table.

**Campos:**

- `FocusID` (`string`): FocusID registers the table as a Tab stop.
- `OnActivate` (`func()`): OnActivate runs on Enter while focused and on a second click on a row.
- `OnSelect` (`func()`): OnSelect runs when a click changes the selection.

#### `type TerminalColors` (struct)

```go
type TerminalColors struct {
	Foreground *RGB
	Background *RGB
	Palette    [16]*RGB
}
```

TerminalColors is what the terminal answered to the palette query.
A nil entry means no answer for that slot.

**Campos:**

- `Foreground` (`*RGB`)
- `Background` (`*RGB`)
- `Palette` (`[16]*RGB`)

**Métodos:**

```go
func (t TerminalColors) Complete() bool
```

- **Retornos:** `bool`

Complete reports whether both defaults and all 16 slots arrived.

#### `type TerminalSlots` (struct)

```go
type TerminalSlots struct {
	SurfaceHigh     Color
	Border          Color
	TextDim         Color
	Accent          Color
	AccentSecondary Color
	OK              Color
	Warn            Color
	Error           Color
	KeyText         Color
}
```

TerminalSlots says which slot fills each role. DefaultColor stands for the
terminal default ("bg" or "fg" in the Bun kit).

**Campos:**

- `SurfaceHigh` (`Color`)
- `Border` (`Color`)
- `TextDim` (`Color`)
- `Accent` (`Color`)
- `AccentSecondary` (`Color`)
- `OK` (`Color`)
- `Warn` (`Color`)
- `Error` (`Color`)
- `KeyText` (`Color`)

**Construtores:**

```go
func ChooseTerminalSlots(colors *TerminalColors) TerminalSlots
```

- **Parâmetros:** `colors *TerminalColors`
- **Retornos:** `TerminalSlots`

ChooseTerminalSlots picks the slot for each role from the reported colors.
An incomplete answer keeps the defaults: contrast cannot be checked for
slots whose colors are unknown.

#### `type Theme` (struct)

```go
type Theme struct {
	Name            string
	Background      Color
	Surface         Color
	SurfaceHigh     Color
	FormBackground  Color
	FormText        Color
	Border          Color
	BorderActive    Color
	Text            Color
	TextDim         Color
	TextStrong      Color
	Accent          Color
	AccentSecondary Color
	OK              Color
	Warn            Color
	Error           Color
	BarBackground   Color
	BarText         Color
	KeyBackground   Color
	KeyText         Color
}
```

Theme holds the semantic roles of the TUI, all palette references.

**Campos:**

- `Name` (`string`)
- `Background` (`Color`)
- `Surface` (`Color`)
- `SurfaceHigh` (`Color`)
- `FormBackground` (`Color`)
- `FormText` (`Color`)
- `Border` (`Color`)
- `BorderActive` (`Color`)
- `Text` (`Color`)
- `TextDim` (`Color`)
- `TextStrong` (`Color`)
- `Accent` (`Color`)
- `AccentSecondary` (`Color`)
- `OK` (`Color`)
- `Warn` (`Color`)
- `Error` (`Color`)
- `BarBackground` (`Color`)
- `BarText` (`Color`)
- `KeyBackground` (`Color`)
- `KeyText` (`Color`)

**Construtores:**

```go
func TerminalTheme(colors *TerminalColors) Theme
```

- **Parâmetros:** `colors *TerminalColors`
- **Retornos:** `Theme`

TerminalTheme builds the theme from the chosen slots. nil colors give the
default mapping.

**Métodos:**

```go
func (t Theme) ToneColor(tone NotifyTone) Color
```

- **Parâmetros:** `tone NotifyTone`
- **Retornos:** `Color`

ToneColor returns the color of a notification tone.

#### `type Zone` (struct)

```go
type Zone struct {
	Rect Rect
	// ID identifies the zone for hover highlighting; empty means no hover.
	ID string
	// Click runs on a left click inside the zone.
	Click func()
	// Wheel runs on a wheel event inside the zone; delta is -1 up, +1 down.
	Wheel func(delta int)
	// Modal marks zones drawn by an open dialog; other zones ignore clicks then.
	Modal bool
}
```

Zone is a clickable or hoverable rectangle recorded while drawing.

**Campos:**

- `Rect` (`Rect`)
- `ID` (`string`): ID identifies the zone for hover highlighting; empty means no hover.
- `Click` (`func()`): Click runs on a left click inside the zone.
- `Wheel` (`func(delta int)`): Wheel runs on a wheel event inside the zone; delta is -1 up, +1 down.
- `Modal` (`bool`): Modal marks zones drawn by an open dialog; other zones ignore clicks then.

