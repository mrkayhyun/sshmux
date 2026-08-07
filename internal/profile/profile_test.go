package profile

import (
	"path/filepath"
	"testing"
)

func TestAddGroupRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "profiles.yaml") // dir must be created by Save

	// First group.
	if err := AddGroup(path, "prod", Group{
		Layout: "tiled",
		Hosts:  []HostSpec{{Host: "web-1", CD: "/srv/app", Run: []string{"git pull"}}, {Host: "web-2"}},
	}); err != nil {
		t.Fatalf("AddGroup 1: %v", err)
	}
	// Second group must not clobber the first.
	if err := AddGroup(path, "db", Group{Hosts: []HostSpec{{Host: "db-1"}}}); err != nil {
		t.Fatalf("AddGroup 2: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(cfg.Groups))
	}
	prod, ok := cfg.Groups["prod"]
	if !ok {
		t.Fatal("prod group missing after adding db")
	}
	if prod.Layout != "tiled" || len(prod.Hosts) != 2 {
		t.Errorf("prod group wrong: %+v", prod)
	}
	if prod.Hosts[0].Host != "web-1" || prod.Hosts[0].CD != "/srv/app" || len(prod.Hosts[0].Run) != 1 {
		t.Errorf("prod host[0] wrong: %+v", prod.Hosts[0])
	}
	if _, ok := cfg.Groups["db"]; !ok {
		t.Error("db group missing")
	}
}
