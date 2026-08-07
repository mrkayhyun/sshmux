package sshconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParse(t *testing.T) {
	dir := t.TempDir()
	inc := filepath.Join(dir, "extra.conf")
	if err := os.WriteFile(inc, []byte("Host db\n  HostName 10.0.0.9\n  User postgres\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(dir, "config")
	content := `
# a comment
Host web-1 web-2
  HostName 10.0.0.1
  User deploy
  Port 2222

Host *.internal
  User root

Include ` + inc + `
`
	if err := os.WriteFile(main, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	hosts, err := Parse(main)
	if err != nil {
		t.Fatal(err)
	}

	aliases := map[string]Host{}
	for _, h := range hosts {
		aliases[h.Alias] = h
	}

	if _, ok := aliases["*.internal"]; ok {
		t.Errorf("wildcard host should be skipped")
	}
	for _, want := range []string{"web-1", "web-2", "db"} {
		if _, ok := aliases[want]; !ok {
			t.Errorf("expected host %q to be parsed, got %v", want, aliases)
		}
	}
	if h := aliases["web-1"]; h.HostName != "10.0.0.1" || h.User != "deploy" || h.Port != "2222" {
		t.Errorf("web-1 fields wrong: %+v", h)
	}
	if h := aliases["web-2"]; h.HostName != "10.0.0.1" || h.User != "deploy" {
		t.Errorf("multi-alias host block not applied to web-2: %+v", h)
	}
	if h := aliases["db"]; h.HostName != "10.0.0.9" || h.User != "postgres" {
		t.Errorf("included host wrong: %+v", h)
	}
}

func TestParseMissingFileIsNotError(t *testing.T) {
	hosts, err := Parse(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if len(hosts) != 0 {
		t.Fatalf("expected no hosts, got %d", len(hosts))
	}
}

func TestSplitKV(t *testing.T) {
	cases := map[string][2]string{
		"Host web":       {"Host", "web"},
		"HostName=1.2.3": {"HostName", "1.2.3"},
		"Port   2222":    {"Port", "2222"},
	}
	for in, want := range cases {
		k, v := splitKV(in)
		if k != want[0] || v != want[1] {
			t.Errorf("splitKV(%q) = %q,%q want %q,%q", in, k, v, want[0], want[1])
		}
	}
}
