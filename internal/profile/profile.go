// Package profile loads the sshmux companion config that layers post-connect
// behavior (working directory, setup commands, layout) on top of the hosts
// declared in ~/.ssh/config. The ssh config itself is never modified.
package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// HostSpec describes one host within a group and what to do after connecting.
//
// In YAML it may be written either as a bare string (just the ssh config Host
// alias) or as a map with cd/run fields.
type HostSpec struct {
	Host string   `yaml:"host"`
	CD   string   `yaml:"cd,omitempty"`
	Run  []string `yaml:"run,omitempty"`
}

// UnmarshalYAML accepts both the scalar ("web-1") and mapping forms.
func (h *HostSpec) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		h.Host = value.Value
		return nil
	}
	type raw HostSpec
	var r raw
	if err := value.Decode(&r); err != nil {
		return err
	}
	*h = HostSpec(r)
	return nil
}

// Group is a named collection of hosts opened together in one tmux session.
type Group struct {
	Layout string     `yaml:"layout,omitempty"`
	Hosts  []HostSpec `yaml:"hosts"`
}

// Config is the whole profiles file.
type Config struct {
	Groups map[string]Group `yaml:"groups"`
}

// DefaultPath returns the profiles file location, honoring $SSHMUX_CONFIG.
func DefaultPath() string {
	if p := os.Getenv("SSHMUX_CONFIG"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "sshmux", "profiles.yaml")
}

// Load reads the profiles file. A missing file yields an empty config.
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Groups: map[string]Group{}}, nil
		}
		return nil, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if c.Groups == nil {
		c.Groups = map[string]Group{}
	}
	return &c, nil
}

// GroupNames returns the sorted group names.
func (c *Config) GroupNames() []string {
	names := make([]string, 0, len(c.Groups))
	for n := range c.Groups {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Save writes the config to path (creating parent directories as needed).
func Save(path string, c *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	header := "# sshmux profiles — edit by hand, or let `sshmux` manage groups (ctrl+s in the picker).\n\n"
	return os.WriteFile(path, append([]byte(header), body...), 0o644)
}

// AddGroup adds or replaces a named group in the profiles file, preserving
// any other groups already present.
func AddGroup(path, name string, g Group) error {
	c, err := Load(path)
	if err != nil {
		return err
	}
	c.Groups[name] = g
	return Save(path, c)
}
