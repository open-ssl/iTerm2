package shell

import (
	"errors"
	"testing"
)

func lk(have map[string]bool, distros []string) Lookup {
	return Lookup{
		Path: func(n string) (string, error) {
			if have[n] {
				return "C:\\" + n, nil
			}
			return "", errors.New("no")
		},
		WSL: func(string) ([]string, error) { return distros, nil },
		Env: func(string) string { return "" },
	}
}

func TestWSLZsh(t *testing.T) {
	p, a := Resolve(lk(map[string]bool{"wsl.exe": true}, []string{"Ubuntu"}), "wsl", "Ubuntu", "")
	if p != "C:\\wsl.exe" || len(a) != 7 || a[0] != "-d" || a[len(a)-2] != "zsh" {
		t.Fatal(p, a)
	}
}

func TestFallbackPowerShell(t *testing.T) {
	p, _ := Resolve(lk(map[string]bool{"wsl.exe": true, "powershell.exe": true}, nil), "wsl", "", "")
	if p != "C:\\powershell.exe" {
		t.Fatal(p)
	}
}

func TestFallbackCmd(t *testing.T) {
	if p, _ := Resolve(lk(nil, nil), "powershell", "", ""); p != "cmd.exe" {
		t.Fatal(p)
	}
}
