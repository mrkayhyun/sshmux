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
go build -o sshmux .
# then move ./sshmux somewhere on your PATH
```

## Usage

```bash
sshmux                 # interactive host picker (fuzzy, multi-select)
sshmux ls              # list hosts from ~/.ssh/config
sshmux groups          # list groups from the profiles file
sshmux group prod-web  # open a predefined group
```

Picker keys: `↑/↓` move · `tab` select · `ctrl+a` select all · `ctrl+l` cycle layout · `enter` launch · `esc` quit.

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

Copy it into place:

```bash
mkdir -p ~/.config/sshmux
cp profiles.example.yaml ~/.config/sshmux/profiles.yaml
```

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

- [ ] Broadcast input to all panes (`synchronize-panes` toggle)
- [ ] Per-host `cd`/`run` editing from the picker
- [ ] Save current selection as a new group
- [ ] WezTerm / iTerm2 native-split backends
- [ ] Homebrew formula + prebuilt release binaries

## License

MIT
