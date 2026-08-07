// Package tui implements the interactive host picker: a fuzzy-filterable,
// multi-selectable list of ssh config hosts with a cycleable tmux layout.
package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/mrkayhyun/sshmux/internal/sshconfig"
	"github.com/mrkayhyun/sshmux/internal/tmux"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("62"))
	cursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
)

// Result is what the picker returns once the user confirms.
type Result struct {
	Hosts    []sshconfig.Host
	Layout   string
	Canceled bool
}

type model struct {
	all      []sshconfig.Host
	filtered []int
	selected map[string]bool
	cursor   int
	filter   textinput.Model
	layoutIx int
	canceled bool
	done     bool
	height   int
}

func newModel(hosts []sshconfig.Host) model {
	ti := textinput.New()
	ti.Placeholder = "type to filter…"
	ti.Prompt = "🔍 "
	ti.Focus()

	m := model{
		all:      hosts,
		selected: map[string]bool{},
		filter:   ti,
		height:   20,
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

func (m model) Init() tea.Cmd { return textinput.Blink }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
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

func (m model) View() string {
	if m.done || m.canceled {
		return ""
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("sshmux — select hosts") + "\n")
	b.WriteString(m.filter.View() + "\n\n")

	// Scroll window sizing: leave room for title, filter, help.
	visible := m.height - 8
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
		if i == m.cursor {
			cursor = cursorStyle.Render("▸ ")
		}
		box := "[ ]"
		if m.selected[h.Alias] {
			box = selectedStyle.Render("[x]")
		}
		line := cursor + box + " " + h.Display()
		if i == m.cursor {
			line = cursorStyle.Render(cursor) + box + " " + lipgloss.NewStyle().Bold(true).Render(h.Display())
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\n")
	b.WriteString(dimStyle.Render(
		"selected: ") + selectedStyle.Render(itoa(len(m.selected))) +
		dimStyle.Render("   layout: ") + lipgloss.NewStyle().Bold(true).Render(m.currentLayout()) + "\n")
	b.WriteString(helpStyle.Render(
		"↑/↓ move · tab select · ctrl+a all · ctrl+l layout · enter launch · esc quit") + "\n")
	return b.String()
}

// Run shows the picker and blocks until the user confirms or cancels.
func Run(hosts []sshconfig.Host) (Result, error) {
	m := newModel(hosts)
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
	// If nothing was explicitly selected, fall back to the host under the cursor.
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
