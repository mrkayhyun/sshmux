// Package sshcmd builds the shell command that runs inside each tmux pane:
// an ssh invocation that optionally cd's into a directory, runs setup
// commands, and then drops into an interactive login shell.
package sshcmd

import (
	"fmt"
	"strings"
)

// Build returns a shell command string of the form:
//
//	ssh -t '<host>' 'cd <dir>; <cmd1>; <cmd2>; exec $SHELL -l'
//
// The whole remote script is single-quoted so that $SHELL and any variables
// are expanded on the remote host, not locally. `exec $SHELL -l` keeps the
// pane open with an interactive login shell after setup commands finish.
func Build(host, cd string, run []string) string {
	parts := make([]string, 0, len(run)+2)
	if cd != "" {
		parts = append(parts, "cd "+shellQuote(cd))
	}
	parts = append(parts, run...)
	parts = append(parts, "exec $SHELL -l")
	remote := strings.Join(parts, "; ")
	return fmt.Sprintf("ssh -t %s %s", shellQuote(host), shellQuote(remote))
}

// shellQuote wraps s in single quotes, escaping any embedded single quotes,
// so it is safe to hand to /bin/sh -c.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
