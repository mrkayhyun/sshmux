// Command sshmux opens multiple ssh sessions from ~/.ssh/config in a split
// tmux layout, optionally cd'ing into a directory and running setup commands
// on connect.
//
// Usage:
//
//	sshmux                 interactive host picker (fuzzy, multi-select)
//	sshmux ls              list hosts from ~/.ssh/config
//	sshmux groups          list groups defined in the profiles file
//	sshmux group <name>    open a predefined group
//
// Flags:
//
//	--layout <name>    tmux layout: tiled|even-horizontal|even-vertical|main-vertical|main-horizontal
//	--dry-run          print the tmux commands instead of running them
//	--ssh-config <p>   path to ssh config (default ~/.ssh/config)
//	--config <p>       path to profiles file (default ~/.config/sshmux/profiles.yaml)
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/mrkayhyun/sshmux/internal/profile"
	"github.com/mrkayhyun/sshmux/internal/sshcmd"
	"github.com/mrkayhyun/sshmux/internal/sshconfig"
	"github.com/mrkayhyun/sshmux/internal/tmux"
	"github.com/mrkayhyun/sshmux/internal/tui"
)

var version = "0.1.0-dev"

func main() {
	var (
		layout  string
		dryRun  bool
		sshCfg  string
		profCfg string
		showVer bool
	)

	fs := flag.NewFlagSet("sshmux", flag.ExitOnError)
	fs.StringVar(&layout, "layout", "tiled", "tmux layout")
	fs.BoolVar(&dryRun, "dry-run", false, "print tmux commands instead of running them")
	fs.StringVar(&sshCfg, "ssh-config", sshconfig.DefaultPath(), "path to ssh config")
	fs.StringVar(&profCfg, "config", profile.DefaultPath(), "path to sshmux profiles file")
	fs.BoolVar(&showVer, "version", false, "print version and exit")

	// Parse flags that may be interspersed with positional subcommand args
	// (e.g. `sshmux group prod-web --dry-run`). flag.Parse stops at the first
	// non-flag token, so we loop: collect that positional, then keep parsing.
	var args []string
	rest := os.Args[1:]
	for {
		if err := fs.Parse(rest); err != nil {
			os.Exit(2)
		}
		r := fs.Args()
		if len(r) == 0 {
			break
		}
		args = append(args, r[0])
		rest = r[1:]
	}

	if showVer {
		fmt.Println("sshmux", version)
		return
	}

	var err error
	switch {
	case len(args) == 0:
		err = runInteractive(sshCfg, layout, dryRun)
	case args[0] == "ls":
		err = runList(sshCfg)
	case args[0] == "groups":
		err = runGroups(profCfg)
	case args[0] == "group":
		if len(args) < 2 {
			err = fmt.Errorf("usage: sshmux group <name>")
		} else {
			err = runGroup(profCfg, args[1], layout, dryRun)
		}
	default:
		err = fmt.Errorf("unknown command %q (try: ls, groups, group <name>)", args[0])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "sshmux:", err)
		os.Exit(1)
	}
}

func runList(sshCfg string) error {
	hosts, err := sshconfig.Parse(sshCfg)
	if err != nil {
		return err
	}
	if len(hosts) == 0 {
		fmt.Println("no hosts found in", sshCfg)
		return nil
	}
	for _, h := range hosts {
		fmt.Println(h.Display())
	}
	return nil
}

func runGroups(profCfg string) error {
	cfg, err := profile.Load(profCfg)
	if err != nil {
		return err
	}
	names := cfg.GroupNames()
	if len(names) == 0 {
		fmt.Printf("no groups defined in %s\n", profCfg)
		return nil
	}
	for _, n := range names {
		g := cfg.Groups[n]
		fmt.Printf("%-20s %d host(s)\n", n, len(g.Hosts))
	}
	return nil
}

func runInteractive(sshCfg, layout string, dryRun bool) error {
	hosts, err := sshconfig.Parse(sshCfg)
	if err != nil {
		return err
	}
	if len(hosts) == 0 {
		return fmt.Errorf("no hosts found in %s", sshCfg)
	}
	if err := ensureTmux(); err != nil {
		return err
	}
	res, err := tui.Run(hosts)
	if err != nil {
		return err
	}
	if res.Canceled {
		fmt.Println("canceled")
		return nil
	}
	panes := make([]tmux.Pane, 0, len(res.Hosts))
	for _, h := range res.Hosts {
		panes = append(panes, tmux.Pane{Title: h.Alias, Command: sshcmd.Build(h.Alias, "", nil)})
	}
	return launch(panes, res.Layout, dryRun)
}

func runGroup(profCfg, name, layoutFlag string, dryRun bool) error {
	cfg, err := profile.Load(profCfg)
	if err != nil {
		return err
	}
	g, ok := cfg.Groups[name]
	if !ok {
		return fmt.Errorf("group %q not found in %s (try: sshmux groups)", name, profCfg)
	}
	if len(g.Hosts) == 0 {
		return fmt.Errorf("group %q has no hosts", name)
	}
	if err := ensureTmux(); err != nil {
		return err
	}
	panes := make([]tmux.Pane, 0, len(g.Hosts))
	for _, h := range g.Hosts {
		panes = append(panes, tmux.Pane{Title: h.Host, Command: sshcmd.Build(h.Host, h.CD, h.Run)})
	}
	layout := g.Layout
	if layout == "" {
		layout = layoutFlag
	}
	return launch(panes, layout, dryRun)
}

func ensureTmux() error {
	if !tmux.Available() {
		return fmt.Errorf("tmux not found in PATH — install it (macOS: brew install tmux)")
	}
	return nil
}

func launch(panes []tmux.Pane, layout string, dryRun bool) error {
	sess := tmux.Session{
		Name:   fmt.Sprintf("sshmux-%d", time.Now().Unix()),
		Layout: layout,
		Panes:  panes,
	}
	return sess.Run(dryRun)
}
