// Package tui implements the interactive host picker: a fuzzy-filterable,
// multi-selectable list of ssh config hosts with a cycleable tmux layout and
// the ability to save a selection as a reusable group (ctrl+s).
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mrkayhyun/sshmux/internal/profile"
	"github.com/mrkayhyun/sshmux/internal/sshconfig"
	"github.com/mrkayhyun/sshmux/internal/tmux"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("62"))
	cursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	okStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	errStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
)

// Result is what the picker returns once the user confirms.
type Result struct {
	Hosts    []sshconfig.Host
	Layout   string
	Canceled bool
}

type model struct {
	all         []sshconfig.Host
	filtered    []int
	selected    map[string]bool
	cursor      int
	filter      textinput.Model
	layoutIx    int
	profilePath string

	naming    bool
	nameInput textinput.Model
	status    string
	statusErr bool

	canceled bool
	done     bool
	height   int
}

func newModel(hosts []sshconfig.Host, profilePath string) model {
	ti := textinput.New()
	ti.Placeholder = "type to filter…"
	ti.Prompt = "🔍 "
	ti.Focus()

	ni := textinput.New()
	ni.Prompt = "group name: "
	ni.CharLimit = 60

	m := model{
		all:         hosts,
		selected:    map[string]bool{},
		filter:      ti,
		nameInput:   ni,
		profilePath: profilePath,
		height:      20,
	}
	m.applyFilter()
	return m
}

func (m *model) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	m.filtered = m.filtered[:0]
	for i, h := range m.all {
		if q == "" || strings.Contains(strings.ToLower(h.Alias+" "+h.HostName+" "+h.User), q) {
			m.filtered = append(m.filtered, i)
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

func (m model) currentLayout() string { return tmux.Layouts[m.layoutIx] }

func (m *model) selectedAliases() []string {
	var out []string
	for _, h := range m.all {
		if m.selected[h.Alias] {
			out = append(out, h.Alias)
		}
	}
	return out
}

func (m model) Init() tea.Cmd { return textinput.Blink }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if sz, ok := msg.(tea.WindowSizeMsg); ok {
		m.height = sz.Height
	}

	// Naming mode: capture text for the new group name.
	if m.naming {
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.String() {
			case "enter":
				return m.confirmSave(), nil
			case "esc", "ctrl+c":
				m.naming = false
				m.nameInput.Blur()
				m.filter.Focus()
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.nameInput, cmd = m.nameInput.Update(msg)
		return m, cmd
	}

	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "ctrl+c", "esc":
			m.canceled = true
			return m, tea.Quit
		case "up", "ctrl+k":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "down", "ctrl+j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
			return m, nil
		case "tab":
			if len(m.filtered) > 0 {
				alias := m.all[m.filtered[m.cursor]].Alias
				if m.selected[alias] {
					delete(m.selected, alias)
				} else {
					m.selected[alias] = true
				}
				m.status = ""
			}
			return m, nil
		case "ctrl+a":
			for _, ix := range m.filtered {
				m.selected[m.all[ix].Alias] = true
			}
			return m, nil
		case "ctrl+l":
			m.layoutIx = (m.layoutIx + 1) % len(tmux.Layouts)
			return m, nil
		case "ctrl+s":
			if len(m.selected) == 0 {
				m.status, m.statusErr = "select hosts first with tab, then ctrl+s to save a group", true
				return m, nil
			}
			m.naming = true
			m.status = ""
			m.filter.Blur()
			m.nameInput.Focus()
			return m, textinput.Blink
		case "enter":
			m.done = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m model) confirmSave() model {
	name := strings.TrimSpace(m.nameInput.Value())
	m.naming = false
	m.nameInput.Blur()
	m.filter.Focus()
	m.nameInput.SetValue("")
	if name == "" {
		return m
	}
	aliases := m.selectedAliases()
	hs := make([]profile.HostSpec, 0, len(aliases))
	for _, a := range aliases {
		hs = append(hs, profile.HostSpec{Host: a})
	}
	g := profile.Group{Layout: m.currentLayout(), Hosts: hs}
	if err := profile.AddGroup(m.profilePath, name, g); err != nil {
		m.status, m.statusErr = "save failed: "+err.Error(), true
		return m
	}
	m.status = fmt.Sprintf("✓ saved group '%s' (%d hosts) — run it anytime with:  sshmux %s", name, len(hs), name)
	m.statusErr = false
	return m
}

func (m model) View() string {
	if m.done || m.canceled {
		return ""
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("sshmux — select hosts") + "\n")
	b.WriteString(m.filter.View() + "\n\n")

	visible := m.height - 9
	if visible < 3 {
		visible = 3
	}
	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}
	end := min(len(m.filtered), start+visible)

	if len(m.filtered) == 0 {
		b.WriteString(dimStyle.Render("  (no matching hosts)") + "\n")
	}
	for i := start; i < end; i++ {
		h := m.all[m.filtered[i]]
		cursor := "  "
		box := "[ ]"
		if m.selected[h.Alias] {
			box = selectedStyle.Render("[x]")
		}
		label := h.Display()
		if i == m.cursor {
			cursor = cursorStyle.Render("▸ ")
			label = lipgloss.NewStyle().Bold(true).Render(label)
		}
		b.WriteString(cursor + box + " " + label + "\n")
	}

	b.WriteString("\n")
	if m.naming {
		b.WriteString(m.nameInput.View() + "  " + dimStyle.Render("(enter = save, esc = cancel)") + "\n")
	} else if m.status != "" {
		st := okStyle
		if m.statusErr {
			st = errStyle
		}
		b.WriteString(st.Render(m.status) + "\n")
	} else {
		b.WriteString(dimStyle.Render("selected ") + selectedStyle.Render(itoa(len(m.selected))) +
			dimStyle.Render("   layout ") + lipgloss.NewStyle().Bold(true).Render(m.currentLayout()) + "\n")
	}
	b.WriteString(helpStyle.Render("↑/↓ move · tab pick · ctrl+a all · ctrl+l layout · ctrl+s save group · enter open · esc quit") + "\n")
	return b.String()
}

// Run shows the picker and blocks until the user confirms or cancels.
// profilePath is where ctrl+s saves a new group.
func Run(hosts []sshconfig.Host, profilePath string) (Result, error) {
	m := newModel(hosts, profilePath)
	p := tea.NewProgram(m)
	final, err := p.Run()
	if err != nil {
		return Result{}, err
	}
	fm := final.(model)
	if fm.canceled || !fm.done {
		return Result{Canceled: true}, nil
	}
	res := Result{Layout: fm.currentLayout()}
	if len(fm.selected) == 0 {
		if len(fm.filtered) > 0 {
			res.Hosts = []sshconfig.Host{fm.all[fm.filtered[fm.cursor]]}
		}
	} else {
		for _, h := range fm.all {
			if fm.selected[h.Alias] {
				res.Hosts = append(res.Hosts, h)
			}
		}
	}
	if len(res.Hosts) == 0 {
		res.Canceled = true
	}
	return res, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
