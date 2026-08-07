// Package tmux turns a set of panes into a tmux session: it creates a detached
// session, splits a window into one pane per host, applies a layout, and then
// attaches (or switches, when already inside tmux).
package tmux

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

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

// buildCommands returns the ordered tmux argument vectors that construct the
// session (excluding the final attach/switch step).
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
	cmds = append(cmds,
		[]string{"select-layout", "-t", s.Name, layout},
		// Friendly, self-contained defaults applied ONLY to this session (not
		// the user's global tmux config): mouse for click/scroll/resize, and a
		// persistent status bar spelling out how to detach / quit.
		[]string{"set-option", "-t", s.Name, "mouse", "on"},
		[]string{"set-option", "-t", s.Name, "pane-border-status", "top"},
		[]string{"set-option", "-t", s.Name, "status", "on"},
		[]string{"set-option", "-t", s.Name, "status-left-length", "20"},
		[]string{"set-option", "-t", s.Name, "status-left", " sshmux "},
		[]string{"set-option", "-t", s.Name, "status-right-length", "90"},
		[]string{"set-option", "-t", s.Name, "status-right", " detach: Ctrl-b then d · switch pane: click · quit a pane: type exit "},
		[]string{"select-pane", "-t", s.Name + ":0.0"},
	)
	return cmds
}

// Run realizes the session. When dryRun is set it only prints the tmux
// commands that would run and does not touch tmux.
func (s Session) Run(dryRun bool) error {
	cmds := s.buildCommands()
	if len(cmds) == 0 {
		return fmt.Errorf("no panes to open")
	}

	if dryRun {
		for _, args := range cmds {
			fmt.Println("tmux", strings.Join(args, " "))
		}
		fmt.Println("tmux", strings.Join(attachArgs(s.Name), " "))
		return nil
	}

	for _, args := range cmds {
		if out, err := exec.Command("tmux", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("tmux %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
	}
	return attach(s.Name)
}

func attachArgs(name string) []string {
	if InsideTmux() {
		return []string{"switch-client", "-t", name}
	}
	return []string{"attach-session", "-t", name}
}

func attach(name string) error {
	c := exec.Command("tmux", attachArgs(name)...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}
