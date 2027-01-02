// Frame-level tests of the TUI shell: layout bands, tab navigation, command
// palette, help overlay, modals, toasts, clipboard, async/do delivery, file
// watching, focus traversal and quit handling.
package tui_test

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/promovaweb/go-sdk/runtime/tui"
)

type mockScreen struct {
	tui.BaseScreen
	id      string
	title   string
	icon    tui.IconName
	desc    string
	body    string
	actions []tui.Action
	watch   []string

	mounts   int
	enters   int
	leaves   int
	pauses   int
	resumes  int
	received []any
	onMount  func(ctx *tui.Context)
	onRender func(ctx *tui.Context, c *tui.Canvas, area tui.Rect)
}

func (s *mockScreen) ID() string            { return s.id }
func (s *mockScreen) Title() string         { return s.title }
func (s *mockScreen) Icon() tui.IconName    { return s.icon }
func (s *mockScreen) Description() string   { return s.desc }
func (s *mockScreen) Actions() []tui.Action { return s.actions }
func (s *mockScreen) Watch() []string       { return s.watch }

func (s *mockScreen) Mount(ctx *tui.Context) {
	s.mounts++
	if s.onMount != nil {
		s.onMount(ctx)
	}
}

func (s *mockScreen) Render(ctx *tui.Context, c *tui.Canvas, area tui.Rect) {
	if s.onRender != nil {
		s.onRender(ctx, c, area)
		return
	}
	c.Text(area.X, area.Y, area.W, s.body, tui.Fg(ctx.Theme().Text))
}

func (s *mockScreen) Update(_ *tui.Context, msg any) { s.received = append(s.received, msg) }
func (s *mockScreen) OnEnter(*tui.Context)           { s.enters++ }
func (s *mockScreen) OnLeave(*tui.Context)           { s.leaves++ }
func (s *mockScreen) OnPause(*tui.Context)           { s.pauses++ }
func (s *mockScreen) OnResume(*tui.Context)          { s.resumes++ }

func demoScreens() (*mockScreen, *mockScreen) {
	home := &mockScreen{
		id:    "home",
		title: "Overview",
		icon:  tui.IconOverview,
		desc:  "Overview screen",
		body:  "Welcome to Overview",
	}
	settings := &mockScreen{
		id:    "settings",
		title: "Settings",
		icon:  tui.IconSettings,
		desc:  "Settings screen",
		body:  "Settings panel body",
	}
	return home, settings
}

func TestShellHeaderAndTabNavigation(t *testing.T) {
	home, settings := demoScreens()
	hs := newHarness(t, 120, 30, harnessOptions{
		title:   "MyTool",
		version: "1.2.3",
		screens: []tui.Screen{home, settings},
	})

	hs.mustContain("MyTool", "v1.2.3", "Test OS", "Overview", "Settings", "Welcome to Overview")
	if home.mounts != 1 || home.enters != 1 {
		t.Fatalf("expected initial mount/enter once, got mounts=%d enters=%d", home.mounts, home.enters)
	}

	// Switch via number key.
	hs.key("2")
	hs.mustContain("Settings panel body")
	hs.mustNotContain("Welcome to Overview")
	if home.leaves != 1 || settings.mounts != 1 || settings.enters != 1 {
		t.Fatalf("tab switch lifecycle mismatch: home.leaves=%d settings.mounts=%d settings.enters=%d",
			home.leaves, settings.mounts, settings.enters)
	}

	// Switch back via left arrow.
	hs.key("left")
	hs.mustContain("Welcome to Overview")

	// Switch via mouse click on tab title.
	hs.clickText("Settings")
	hs.mustContain("Settings panel body")

	// Switch via mouse wheel over menu bar.
	mx, my := hs.find("Overview")
	hs.wheel(mx, my, -1)
	hs.mustContain("Welcome to Overview")
}

func TestShellTooSmallAndResizeRemount(t *testing.T) {
	home, settings := demoScreens()
	hs := newHarness(t, 120, 30, harnessOptions{
		screens: []tui.Screen{home, settings},
	})
	if home.mounts != 1 {
		t.Fatalf("expected 1 mount, got %d", home.mounts)
	}

	// Shrink below minimum size.
	hs.send(tea.WindowSizeMsg{Width: 50, Height: 12})
	hs.mustContain("Terminal too small")

	// Resize to medium band (80..119): triggers another remount (wide -> compact -> medium).
	hs.send(tea.WindowSizeMsg{Width: 90, Height: 24})
	hs.mustContain("Welcome to Overview")
	if home.mounts != 3 {
		t.Fatalf("expected 3 mounts across wide->compact->medium, got mounts=%d", home.mounts)
	}
}

func TestShellCommandPaletteAndHelp(t *testing.T) {
	ran := false
	home, settings := demoScreens()
	home.actions = []tui.Action{
		{
			Keys:        []string{"r"},
			Description: "Reload data",
			Icon:        tui.IconRefresh,
			Run: func(ctx *tui.Context) {
				ran = true
				ctx.Notify("Reloaded", tui.ToneOK)
			},
		},
	}

	hs := newHarness(t, 120, 30, harnessOptions{
		screens: []tui.Screen{home, settings},
	})

	// Open help with ? and close with Esc.
	hs.key("?")
	hs.mustContain("Reload data")
	hs.key("esc")
	if hs.quit {
		t.Fatal("esc should close help, not quit")
	}

	// Open command palette with ctrl+k, filter and run action.
	hs.key("ctrl+k")
	hs.typeText("Reload")
	hs.key("enter")
	if !ran {
		t.Fatal("expected palette to run Reload data action")
	}
	hs.mustContain("Reloaded")
}

func TestShellModalsConfirmPromptChooseSecret(t *testing.T) {
	home, _ := demoScreens()
	var confirmed bool
	var prompted string
	var chosen int
	var secretDone bool

	home.actions = []tui.Action{
		{
			Keys:        []string{"c"},
			Description: "Confirm",
			Run: func(ctx *tui.Context) {
				ctx.Confirm(tui.ConfirmOptions{Title: "Delete item?", Message: "Cannot undo"}, func(ok bool) {
					confirmed = ok
				})
			},
		},
		{
			Keys:        []string{"p"},
			Description: "Prompt",
			Run: func(ctx *tui.Context) {
				ctx.Prompt(tui.PromptOptions{
					Title: "Enter name",
					Label: "Name",
					Validate: func(v string) string {
						if v == "" {
							return "Required"
						}
						return ""
					},
				}, func(val string, ok bool) {
					if ok {
						prompted = val
					}
				})
			},
		},
		{
			Keys:        []string{"k"},
			Description: "Choose",
			Run: func(ctx *tui.Context) {
				ctx.Choose(tui.ChooseOptions{Title: "Pick one", Items: []string{"Alpha", "Beta"}}, func(idx int, ok bool) {
					if ok {
						chosen = idx
					}
				})
			},
		},
		{
			Keys:        []string{"s"},
			Description: "Secret",
			Run: func(ctx *tui.Context) {
				ctx.Secret(tui.SecretOptions{Title: "API Token", Value: "tok_secret_123"}, func() {
					secretDone = true
				})
			},
		},
	}

	hs := newHarness(t, 120, 30, harnessOptions{screens: []tui.Screen{home}})

	// Confirm dialog.
	hs.key("c")
	hs.mustContain("Delete item?", "Cannot undo")
	hs.key("enter")
	if !confirmed {
		t.Fatal("expected confirm callback true")
	}

	// Prompt dialog with validation.
	hs.key("p")
	hs.mustContain("Enter name")
	hs.key("enter")
	hs.mustContain("Required")
	hs.typeText("alice")
	hs.key("enter")
	if prompted != "alice" {
		t.Fatalf("expected prompted=alice, got %q", prompted)
	}

	// Choose dialog.
	hs.key("k")
	hs.mustContain("Pick one", "Alpha", "Beta")
	hs.key("down", "enter")
	if chosen != 1 {
		t.Fatalf("expected chosen=1, got %d", chosen)
	}

	// Secret dialog: hidden by default, revealed with v.
	hs.key("s")
	hs.mustContain("API Token")
	hs.mustNotContain("tok_secret_123")
	hs.key("v")
	hs.mustContain("tok_secret_123")
	hs.key("esc")
	if !secretDone {
		t.Fatal("expected secret done callback")
	}
}

func TestShellAsyncDropsStaleAndDoDelivers(t *testing.T) {
	home, settings := demoScreens()
	home.onMount = func(ctx *tui.Context) {
		ctx.Async(func() any { return "async-result" })
		ctx.Do(func() any { return "do-result" })
	}

	hs := newHarness(t, 120, 30, harnessOptions{screens: []tui.Screen{home, settings}})
	// Both ran during Init.
	if len(home.received) != 2 {
		t.Fatalf("expected 2 messages on mount, got %v", home.received)
	}

	// Hold async commands, trigger refresh, switch tabs before releasing:
	// Async must be dropped, Do must still arrive.
	home.received = nil
	hs.hold = true
	hs.key("1") // already on 1, trigger refresh via action
	home.onMount = func(ctx *tui.Context) {
		ctx.Async(func() any { return "stale-async" })
		ctx.Do(func() any { return "important-do" })
	}
	hs.key("2")
	hs.key("1") // mounts home with held commands
	hs.key("2") // leaves home before commands execute
	hs.release()

	if len(home.received) != 1 || home.received[0] != "important-do" {
		t.Fatalf("expected only important-do to arrive, got %v", home.received)
	}
}

func TestShellWatchRefreshesOnFileChange(t *testing.T) {
	watched := filepath.Join(t.TempDir(), "state.txt")
	if err := os.WriteFile(watched, []byte("v1"), 0o600); err != nil {
		t.Fatal(err)
	}

	home, _ := demoScreens()
	home.watch = []string{watched}

	hs := newHarness(t, 120, 30, harnessOptions{screens: []tui.Screen{home}})
	if home.mounts != 1 {
		t.Fatalf("expected 1 mount, got %d", home.mounts)
	}

	// First tick establishes baseline without remounting.
	hs.fire()
	if home.mounts != 1 {
		t.Fatalf("expected no remount without change, got %d", home.mounts)
	}

	// Modify file and fire timer: should remount.
	if err := os.WriteFile(watched, []byte("v2-longer"), 0o600); err != nil {
		t.Fatal(err)
	}
	hs.fire()
	if home.mounts != 2 {
		t.Fatalf("expected remount after watched file changed, got %d", home.mounts)
	}
}

func TestShellClipboardPauseResumeAndQuit(t *testing.T) {
	home, _ := demoScreens()
	home.actions = []tui.Action{
		{
			Keys:        []string{"y"},
			Description: "Copy value",
			Run: func(ctx *tui.Context) {
				ctx.Copy("copied-payload", "Value")
			},
		},
	}

	hs := newHarness(t, 120, 30, harnessOptions{screens: []tui.Screen{home}})

	hs.key("y")
	if len(hs.clipboard) != 1 || hs.clipboard[0] != "copied-payload" {
		t.Fatalf("expected clipboard payload, got %v", hs.clipboard)
	}
	hs.mustContain("OSC 52")

	// Blur/Focus call OnPause/OnResume.
	hs.send(tea.BlurMsg{})
	hs.send(tea.FocusMsg{})
	if home.pauses != 1 || home.resumes != 1 {
		t.Fatalf("expected pause=1 resume=1, got pause=%d resume=%d", home.pauses, home.resumes)
	}

	// Quit with q.
	hs.key("q")
	if !hs.quit {
		t.Fatal("expected q to quit")
	}
}
