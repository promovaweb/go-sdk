// Entry point of the TUI on a real terminal.
//
// Run builds the shell over the screens it receives and runs the Bubble Tea
// program until the user quits with q, Esc or Ctrl+C. Bubble Tea leaves the
// alternate screen, the mouse modes and the raw mode on every exit path, so
// the terminal is handed back as it was.
package tui

import (
	"os"
	"os/signal"
	"syscall"

	tea "charm.land/bubbletea/v2"
)

// Preferences are the user-configurable TUI preferences.
type Preferences struct {
	InitialTab string
	Icons      string
	Motion     bool
	Mouse      bool
}

// DefaultPreferences returns the default TUI preferences: first tab,
// automatic icons, motion and mouse enabled.
func DefaultPreferences() Preferences {
	return Preferences{
		Icons:  "auto",
		Motion: true,
		Mouse:  true,
	}
}

// RunOptions configure Run.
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

// ErrInterrupted is returned by Run when a SIGINT from outside the TUI
// (kill -INT) closed it. Ctrl+C inside the TUI is a normal exit.
var ErrInterrupted = tea.ErrInterrupted

// Run opens the TUI on the process terminal and returns when it closes.
func Run(opts RunOptions) error {
	prefs := DefaultPreferences()
	if opts.Preferences != nil {
		prefs = *opts.Preferences
		if prefs.Icons == "" {
			prefs.Icons = "auto"
		}
	}
	home, _ := os.UserHomeDir()
	initial := opts.InitialTab
	if initial == "" {
		initial = prefs.InitialTab
	}
	model := NewModel(Options{
		Title:      opts.Title,
		Version:    opts.Version,
		Screens:    opts.Screens,
		InitialTab: initial,
		Icons:      ResolveIcons(prefs.Icons, IconEnvironment{Home: home}),
		Motion:     prefs.Motion,
		Mouse:      prefs.Mouse,
		Theme:      opts.Theme,
		System:     opts.System,
	})
	// While the TUI runs, Bubble Tea owns SIGINT so it can restore the
	// terminal before the process exits.
	signal.Reset(os.Interrupt, syscall.SIGINT)
	program := tea.NewProgram(model)
	_, err := program.Run()
	return err
}
