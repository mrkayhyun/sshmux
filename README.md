# sshmux

Open multiple SSH sessions from your `~/.ssh/config` in a **split tmux layout**,
and (optionally) `cd` into a directory and run setup commands on connect.

- 🔍 **Fuzzy multi-select picker** over your existing `~/.ssh/config` (TUI, powered by Bubble Tea)
- 🧩 **Split panes** — one host per pane, arranged with a chosen tmux layout
- 📂 **Post-connect actions** — `cd` to a folder and run commands, then drop into an interactive shell
- 📇 **Groups** — save a set of hosts + actions as a named group in a YAML profile
- 🔒 **Non-invasive** — your `~/.ssh/config` is never modified

```
┌──────────────┬──────────────┐
│ web-1        │ web-2        │   ← ssh -t web-1 'cd /srv/app; git pull; exec $SHELL -l'
│ /srv/app $   │ /srv/app $   │
├──────────────┴──────────────┤
│ db-primary                  │
│ postgres@… $                │
└─────────────────────────────┘
```

## Requirements

- [tmux](https://github.com/tmux/tmux) (`brew install tmux`)
- Go 1.23+ (to build)

## Install

```bash
git clone https://github.com/mrkayhyun/sshmux
cd sshmux
make install          # builds and installs to /usr/local/bin (may need sudo)
# or, if you use Go: go install github.com/mrkayhyun/sshmux@latest
```

Then run `sshmux` from anywhere.

## Quick start

```bash
sshmux                 # pick hosts, open them in split panes (this is all you need)
sshmux help            # full help
```

That's it — pick hosts with `tab`, press `enter`, and they open in a split tmux
layout. Everything else below is optional.

## Usage

```bash
sshmux                 # interactive host picker (fuzzy, multi-select)
sshmux <group>         # open a saved group by name (shortcut)
sshmux ls              # list hosts from your ssh config
sshmux groups          # list saved groups
sshmux group <name>    # open a saved group
sshmux init            # create a starter profiles file you can edit
sshmux help            # show help
```

Picker keys: `↑/↓` move · `tab` pick · `ctrl+a` select all · `ctrl+l` cycle layout · **`ctrl+s` save selection as a group** · `enter` open · `esc` quit.

### Save a group without editing YAML

In the picker, select the hosts you want (`tab`), choose a layout (`ctrl+l`),
then press `ctrl+s` and type a name. Next time just run `sshmux <name>` — no
config file editing required.

### Flags

| Flag | Default | Description |
|---|---|---|
| `--layout` | `tiled` | `tiled` · `even-horizontal` · `even-vertical` · `main-vertical` · `main-horizontal` |
| `--dry-run` | `false` | Print the tmux commands instead of running them |
| `--ssh-config` | `~/.ssh/config` | Path to ssh config |
| `--config` | `~/.config/sshmux/profiles.yaml` | Path to sshmux profiles (`$SSHMUX_CONFIG` overrides) |

## Profiles (groups, cd, run)

Standard `~/.ssh/config` has no concept of "cd here" or "run this on connect", so
sshmux keeps that in a companion file — see [`profiles.example.yaml`](./profiles.example.yaml):

```yaml
groups:
  prod-web:
    layout: tiled
    hosts:
      - host: web-1        # references a Host alias in ~/.ssh/config
        cd: /srv/app
        run: ["git pull", "docker compose ps"]
      - host: web-2
        cd: /srv/app
  db:
    hosts: [db-primary, db-replica]   # bare strings = connect only
```

Create one the easy way:

```bash
sshmux init      # writes ~/.config/sshmux/profiles.yaml with an example group
```

Then edit it to use your own host aliases (`sshmux ls` shows them). Or skip the
file entirely and build groups with `ctrl+s` in the picker.

## Inside the session (tmux made friendly)

sshmux configures **only the session it creates** (never your global tmux
config) to be approachable:

- **Mouse is on** — click a pane to focus it, drag borders to resize, scroll to
  read back.
- A **status bar** at the bottom always shows the essentials:
  `detach: Ctrl-b then d · switch pane: click · quit a pane: type exit`

To get out:

- **Leave it running (detach):** press `Ctrl-b`, let go, then `d`. Reattach with
  `tmux attach` or just run `sshmux` again.
- **End it:** type `exit` (or `Ctrl-d`) in each pane. When all panes exit, the
  SSH connections and the session close.

## How it works

For each pane sshmux runs:

```
ssh -t <host> 'cd <dir>; <cmd1>; <cmd2>; exec $SHELL -l'
```

`exec $SHELL -l` keeps the pane on an interactive login shell after setup
commands finish. The remote script is single-quoted so `$SHELL` expands on the
remote host. Panes are added by splitting and re-balancing after each split, so
tmux never runs out of space. If you're already inside tmux, sshmux
`switch-client`s to the new session instead of nesting an attach.

## Roadmap

- [x] Save current selection as a new group (`ctrl+s`)
- [ ] Broadcast input to all panes (`synchronize-panes` toggle)
- [ ] Per-host `cd`/`run` editing from the picker
- [ ] WezTerm / iTerm2 native-split backends
- [ ] Homebrew formula + prebuilt release binaries

## License

MIT
