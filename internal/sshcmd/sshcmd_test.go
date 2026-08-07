package sshcmd

import (
	"strings"
	"testing"
)

func TestBuildPlain(t *testing.T) {
	got := Build("web-1", "", nil)
	want := "ssh -t 'web-1' 'exec $SHELL -l'"
	if got != want {
		t.Errorf("Build plain = %q want %q", got, want)
	}
}

func TestBuildWithCDAndRun(t *testing.T) {
	got := Build("web-1", "/srv/app", []string{"git pull", "docker compose ps"})
	want := "ssh -t 'web-1' 'cd '\\''/srv/app'\\''; git pull; docker compose ps; exec $SHELL -l'"
	if got != want {
		t.Errorf("Build = %q want %q", got, want)
	}
}

func TestBuildEscapesQuotes(t *testing.T) {
	got := Build("h", "", []string{`echo 'hi'`})
	// The embedded single quotes must be escaped so the outer quoting stays valid.
	if !strings.Contains(got, `'\''hi'\''`) {
		t.Errorf("single quotes not escaped: %q", got)
	}
}
