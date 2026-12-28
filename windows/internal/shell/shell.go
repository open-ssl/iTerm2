// Package shell resolves which program a profile launches. Windows uses PowerShell only (no WSL).
package shell

import (
	"os"
	"os/exec"
)

// Lookup is injected so the logic is testable without Windows.
type Lookup struct {
	Path func(name string) (string, error)
	Env  func(k string) string
}

func Real() Lookup { return Lookup{Path: exec.LookPath, Env: os.Getenv} }

// Resolve returns program and args. kind: powershell|cmd (anything else, including legacy "wsl", means
// PowerShell); a non-empty command that is on PATH overrides everything.
func Resolve(l Lookup, kind, _ string, command string) (string, []string) {
	if command != "" {
		if p, err := l.Path(command); err == nil {
			return p, nil
		}
	}
	if kind != "cmd" {
		for _, n := range []string{"pwsh.exe", "powershell.exe"} {
			if p, err := l.Path(n); err == nil {
				return p, []string{"-NoLogo"}
			}
		}
	}
	if c := l.Env("ComSpec"); c != "" {
		return c, nil
	}
	return "cmd.exe", nil
}
