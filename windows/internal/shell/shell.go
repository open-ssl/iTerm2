// Package shell resolves which program a profile launches.
package shell

import (
	"os"
	"os/exec"
	"strings"
)

// Lookup is injected so the logic is testable without Windows.
type Lookup struct {
	Path func(name string) (string, error)
	WSL  func(wsl string) ([]string, error) // distro names from `wsl.exe -l -q`
	Env  func(k string) string
}

func Real() Lookup {
	return Lookup{
		Path: exec.LookPath,
		Env:  os.Getenv,
		WSL: func(wsl string) ([]string, error) {
			out, err := exec.Command(wsl, "-l", "-q").Output()
			if err != nil {
				return nil, err
			}
			// wsl.exe prints UTF-16LE; drop NUL bytes.
			s := strings.ReplaceAll(string(out), "\x00", "")
			var r []string
			for _, l := range strings.Split(s, "\n") {
				if l = strings.TrimSpace(l); l != "" {
					r = append(r, l)
				}
			}
			return r, nil
		},
	}
}

// Resolve returns program and args. kind: wsl|powershell|cmd; command overrides everything.
func Resolve(l Lookup, kind, distro, command string) (string, []string) {
	if command != "" {
		if p, err := l.Path(command); err == nil {
			return p, nil
		}
	}
	if kind == "" || kind == "wsl" {
		if w, err := l.Path("wsl.exe"); err == nil {
			if ds, err := l.WSL(w); err == nil && len(ds) > 0 {
				args := []string{}
				if distro != "" {
					args = append(args, "-d", distro)
				}
				return w, append(args, "--cd", "~", "--", "zsh", "-l")
			}
		}
		kind = "powershell"
	}
	if kind == "powershell" {
		for _, n := range []string{"pwsh.exe", "powershell.exe"} {
			if p, err := l.Path(n); err == nil {
				return p, nil
			}
		}
	}
	if c := l.Env("ComSpec"); c != "" {
		return c, nil
	}
	return "cmd.exe", nil
}
