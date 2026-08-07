// Package sshconfig parses ~/.ssh/config into a flat list of concrete hosts.
//
// It intentionally implements only the subset needed by sshmux: Host aliases,
// HostName, User, Port, and Include expansion. Wildcard/negated patterns
// (containing * ? !) are skipped for the picker since they are not real
// connectable targets.
package sshconfig

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Host is a single connectable entry from an ssh config file.
type Host struct {
	Alias    string
	HostName string
	User     string
	Port     string
}

// Display returns a human-friendly one-line summary of the host.
func (h Host) Display() string {
	target := h.HostName
	if target == "" {
		target = h.Alias
	}
	if h.User != "" {
		target = h.User + "@" + target
	}
	if h.Port != "" && h.Port != "22" {
		target += ":" + h.Port
	}
	if target == h.Alias {
		return h.Alias
	}
	return h.Alias + "  →  " + target
}

// DefaultPath returns the conventional ~/.ssh/config location.
func DefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ssh", "config")
}

// Parse reads an ssh config file (recursively following Include directives)
// and returns the concrete hosts it declares. A missing file is not an error;
// it simply yields no hosts.
func Parse(path string) ([]Host, error) {
	var out []*Host
	seen := map[string]bool{}
	if err := parseFile(path, &out, seen); err != nil {
		return nil, err
	}
	hosts := make([]Host, len(out))
	for i, h := range out {
		hosts[i] = *h
	}
	return hosts, nil
}

func parseFile(path string, out *[]*Host, seen map[string]bool) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	var current []*Host // aliases currently being defined by the active Host block

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val := splitKV(line)
		switch strings.ToLower(key) {
		case "host":
			current = nil
			for _, alias := range strings.Fields(val) {
				if strings.ContainsAny(alias, "*?!") || seen[alias] {
					continue
				}
				seen[alias] = true
				h := &Host{Alias: alias}
				*out = append(*out, h)
				current = append(current, h)
			}
		case "hostname":
			for _, h := range current {
				h.HostName = val
			}
		case "user":
			for _, h := range current {
				h.User = val
			}
		case "port":
			for _, h := range current {
				h.Port = val
			}
		case "include":
			for _, pat := range strings.Fields(val) {
				for _, m := range expandInclude(pat) {
					_ = parseFile(m, out, seen)
				}
			}
		}
	}
	return sc.Err()
}

// splitKV splits an ssh config line into a key and value, accepting both
// "Key value" and "Key=value" forms.
func splitKV(line string) (string, string) {
	if i := strings.IndexAny(line, " \t="); i >= 0 {
		key := line[:i]
		val := strings.TrimSpace(strings.TrimLeft(line[i:], " \t="))
		return key, val
	}
	return line, ""
}

// expandInclude resolves an Include pattern relative to ~/.ssh (per ssh(1))
// and glob-expands it.
func expandInclude(pat string) []string {
	home, _ := os.UserHomeDir()
	switch {
	case strings.HasPrefix(pat, "~/"):
		pat = filepath.Join(home, pat[2:])
	case !filepath.IsAbs(pat):
		pat = filepath.Join(home, ".ssh", pat)
	}
	m, _ := filepath.Glob(pat)
	return m
}
