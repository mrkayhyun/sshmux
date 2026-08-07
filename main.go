// Command sshmux opens multiple ssh sessions in a split tmux layout,
// optionally cd'ing into a directory and running setup commands on connect.
//
// Usage:
//
//	sshmux                 interactive host picker (fuzzy, multi-select)
//	sshmux <group>         open a saved group (shortcut for `sshmux group <group>`)
//	sshmux ls              list hosts from your ssh config
//	sshmux groups          list saved groups
//	sshmux group <name>    open a saved group
//	sshmux init            create a starter profiles file
//	sshmux help            show help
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

const helpText = `sshmux — open multiple SSH sessions in a split tmux layout.

USAGE
  sshmux                 pick hosts interactively, open them in split panes
  sshmux <group>         open a saved group by name
  sshmux ls              list hosts from your ssh config
  sshmux groups          list saved groups
  sshmux group <name>    open a saved group
  sshmux init            create a starter profiles file you can edit
  sshmux help            show this help

PICKER KEYS
  ↑/↓ move   tab pick   ctrl+a select all   ctrl+l cycle layout
  ctrl+s save the current selection as a group   enter open   esc quit

FLAGS
  --layout <name>   tiled | even-horizontal | even-vertical | main-vertical | main-horizontal
  --dry-run         print the tmux commands instead of running them
  --ssh-config <p>  path to ssh config (default: your ~/.ssh/config)
  --config <p>      path to profiles file (default: ~/.config/sshmux/profiles.yaml)

Groups let you attach a working directory and startup commands to each host.
Create them with ctrl+s in the picker, or by editing the profiles file
(run "sshmux init" to scaffold one).`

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
	fs.Usage = func() { fmt.Fprintln(os.Stderr, helpText) }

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
		err = runInteractive(sshCfg, profCfg, layout, dryRun)
	case args[0] == "help", args[0] == "-h", args[0] == "--help":
		fmt.Println(helpText)
	case args[0] == "ls":
		err = runList(sshCfg)
	case args[0] == "groups":
		err = runGroups(profCfg)
	case args[0] == "init":
		err = runInit(profCfg)
	case args[0] == "group":
		if len(args) < 2 {
			err = fmt.Errorf("usage: sshmux group <name>  (see: sshmux groups)")
		} else {
			err = runGroup(profCfg, args[1], layout, dryRun)
		}
	default:
		// Shortcut: `sshmux <group>` runs a saved group if the name matches.
		err = runGroupOrUnknown(profCfg, args[0], layout, dryRun)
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
		fmt.Printf("no groups yet.\ncreate one with ctrl+s in the picker (run: sshmux), or run: sshmux init\n")
		return nil
	}
	for _, n := range names {
		g := cfg.Groups[n]
		fmt.Printf("%-20s %d host(s)\n", n, len(g.Hosts))
	}
	fmt.Printf("\nopen one with:  sshmux <name>\n")
	return nil
}

func runInit(profCfg string) error {
	if _, err := os.Stat(profCfg); err == nil {
		fmt.Printf("profiles file already exists: %s\n", profCfg)
		return nil
	}
	sample := &profile.Config{Groups: map[string]profile.Group{
		"example": {
			Layout: "tiled",
			Hosts: []profile.HostSpec{
				{Host: "web-1", CD: "/srv/app", Run: []string{"git pull", "docker compose ps"}},
				{Host: "web-2", CD: "/srv/app"},
			},
		},
	}}
	if err := profile.Save(profCfg, sample); err != nil {
		return err
	}
	fmt.Printf("created %s\n", profCfg)
	fmt.Printf("edit it to use your own host aliases (see `sshmux ls`), then run: sshmux example\n")
	return nil
}

func runInteractive(sshCfg, profCfg, layout string, dryRun bool) error {
	hosts, err := sshconfig.Parse(sshCfg)
	if err != nil {
		return err
	}
	if len(hosts) == 0 {
		return fmt.Errorf("no hosts found in %s — add some Host entries there first", sshCfg)
	}
	if err := ensureTmux(); err != nil {
		return err
	}
	res, err := tui.Run(hosts, profCfg)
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
		return fmt.Errorf("group %q not found (try: sshmux groups)", name)
	}
	return launchGroup(g, layoutFlag, dryRun)
}

// runGroupOrUnknown treats a bare positional as a group name if it matches one,
// otherwise reports an unknown-command error with guidance.
func runGroupOrUnknown(profCfg, name, layoutFlag string, dryRun bool) error {
	cfg, err := profile.Load(profCfg)
	if err != nil {
		return err
	}
	if _, ok := cfg.Groups[name]; ok {
		return launchGroup(cfg.Groups[name], layoutFlag, dryRun)
	}
	return fmt.Errorf("unknown command or group %q (try: sshmux help)", name)
}

func launchGroup(g profile.Group, layoutFlag string, dryRun bool) error {
	if len(g.Hosts) == 0 {
		return fmt.Errorf("group has no hosts")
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
