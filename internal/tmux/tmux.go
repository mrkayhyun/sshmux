// Package tmux turns a set of panes into a tmux session: it creates a detached
// session, splits a window into one pane per host, applies a layout, and then
// attaches.
//
// sshmux runs on its OWN tmux server socket ("sshmux") so that all the
// friendly customizations below — mouse, status-bar cheatsheet, extra key
// bindings — are fully isolated from the user's normal tmux (their config,
// sessions, and key bindings are never touched).
package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Socket is the dedicated tmux server socket sshmux uses, keeping it isolated
// from the user's default tmux server.
const Socket = "sshmux"

// Valid tmux layouts sshmux exposes.
var Layouts = []string{"tiled", "even-horizontal", "even-vertical", "main-vertical", "main-horizontal"}

// Pane is a single tmux pane: a title (shown in the pane border) and the shell
// command to run in it.
type Pane struct {
	Title   string
	Command string
}

// Session is a full tmux session to realize.
type Session struct {
	Name   string
	Layout string
	Panes  []Pane
}

// Available reports whether tmux is on PATH.
func Available() bool {
	_, err := exec.LookPath("tmux")
	return err == nil
}

// InsideTmux reports whether we are running inside a tmux client.
func InsideTmux() bool {
	return os.Getenv("TMUX") != ""
}

// ValidLayout reports whether name is a layout sshmux supports.
func ValidLayout(name string) bool {
	for _, l := range Layouts {
		if l == name {
			return true
		}
	}
	return false
}

// statusRight is the always-visible keyboard cheatsheet shown at the bottom.
const statusRight = " keys: Ctrl-b then  ←↑↓→ move · o next · z zoom · d detach · X quit-all   (or type exit) "

// buildCommands returns the ordered tmux argument vectors (WITHOUT the leading
// "-L <socket>") that construct the session, excluding the final attach step.
func (s Session) buildCommands() [][]string {
	if len(s.Panes) == 0 {
		return nil
	}
	layout := s.Layout
	if !ValidLayout(layout) {
		layout = "tiled"
	}

	var cmds [][]string
	// First pane creates the session.
	cmds = append(cmds,
		[]string{"new-session", "-d", "-s", s.Name, "-n", "sshmux", s.Panes[0].Command},
		[]string{"select-pane", "-t", s.Name + ":0.0", "-T", s.Panes[0].Title},
	)
	// Remaining panes are added by splitting, re-balancing after each split so
	// tmux never runs out of space ("no space for new pane").
	for i := 1; i < len(s.Panes); i++ {
		cmds = append(cmds,
			[]string{"split-window", "-t", s.Name, s.Panes[i].Command},
			[]string{"select-layout", "-t", s.Name, layout},
			[]string{"select-pane", "-T", s.Panes[i].Title},
		)
	}
	cmds = append(cmds, []string{"select-layout", "-t", s.Name, layout})

	// Friendly defaults + keyboard cheatsheet. Session-scoped options plus a
	// few key bindings; safe to set globally because this is our own isolated
	// socket server.
	cmds = append(cmds,
		[]string{"set-option", "-t", s.Name, "mouse", "on"},
		[]string{"set-option", "-t", s.Name, "pane-border-status", "top"},
		[]string{"set-option", "-t", s.Name, "pane-border-format", " #{pane_index}: #{pane_title} "},
		[]string{"set-option", "-t", s.Name, "status", "on"},
		[]string{"set-option", "-t", s.Name, "status-interval", "0"},
		[]string{"set-option", "-t", s.Name, "status-left-length", "16"},
		[]string{"set-option", "-t", s.Name, "status-left", " sshmux "},
		[]string{"set-option", "-t", s.Name, "status-right-length", "120"},
		[]string{"set-option", "-t", s.Name, "status-right", statusRight},
		// Ctrl-b then o cycles to the next pane (repeatable: hold and tap o).
		[]string{"bind-key", "-r", "o", "select-pane", "-t", ":.+"},
		// Ctrl-b then X closes everything at once (with a confirm prompt).
		[]string{"bind-key", "X", "confirm-before", "-p", "quit all sshmux panes? (y/n)", "kill-session"},
	)
	cmds = append(cmds, []string{"select-pane", "-t", s.Name + ":0.0"})
	return cmds
}

// argv prepends the isolated socket flag to a tmux subcommand.
func argv(args []string) []string {
	return append([]string{"-L", Socket}, args...)
}

// Run realizes the session. When dryRun is set it only prints the tmux
// commands that would run and does not touch tmux.
func (s Session) Run(dryRun bool) error {
	cmds := s.buildCommands()
	if len(cmds) == 0 {
		return fmt.Errorf("no panes to open")
	}

	if dryRun {
		for _, c := range cmds {
			fmt.Println("tmux", strings.Join(argv(c), " "))
		}
		fmt.Println("tmux", strings.Join(argv([]string{"attach-session", "-t", s.Name}), " "))
		return nil
	}

	for _, c := range cmds {
		if out, err := exec.Command("tmux", argv(c)...).CombinedOutput(); err != nil {
			return fmt.Errorf("tmux %s: %v: %s", strings.Join(c, " "), err, strings.TrimSpace(string(out)))
		}
	}
	if InsideTmux() {
		fmt.Fprintln(os.Stderr, "sshmux: opening inside your existing tmux (nested). "+
			"To send keys to the inner sshmux session, press Ctrl-b twice.")
	}
	return attach(s.Name)
}

func attach(name string) error {
	c := exec.Command("tmux", argv([]string{"attach-session", "-t", name})...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}
