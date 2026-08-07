package tmux

import "testing"

func TestBuildCommandsShape(t *testing.T) {
	s := Session{
		Name:   "sshmux-test",
		Layout: "tiled",
		Panes: []Pane{
			{Title: "web-1", Command: "ssh web-1"},
			{Title: "web-2", Command: "ssh web-2"},
		},
	}
	cmds := s.buildCommands()
	if len(cmds) == 0 {
		t.Fatal("expected commands")
	}
	if cmds[0][0] != "new-session" {
		t.Errorf("first command should be new-session, got %v", cmds[0])
	}
	// Exactly one new-session, one split-window (2 panes -> 1 split).
	news, splits := 0, 0
	for _, c := range cmds {
		switch c[0] {
		case "new-session":
			news++
		case "split-window":
			splits++
		}
	}
	if news != 1 || splits != 1 {
		t.Errorf("want 1 new-session and 1 split-window, got %d/%d", news, splits)
	}
}

func TestBuildCommandsEmpty(t *testing.T) {
	if got := (Session{Name: "x"}).buildCommands(); got != nil {
		t.Errorf("empty session should yield no commands, got %v", got)
	}
}

func TestValidLayout(t *testing.T) {
	if !ValidLayout("tiled") {
		t.Error("tiled should be valid")
	}
	if ValidLayout("nonsense") {
		t.Error("nonsense should be invalid")
	}
}
