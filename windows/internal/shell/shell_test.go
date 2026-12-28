package shell

import (
	"errors"
	"testing"
)

func lk(have map[string]bool) Lookup {
	return Lookup{
		Path: func(n string) (string, error) {
			if have[n] {
				return "C:\\" + n, nil
			}
			return "", errors.New("no")
		},
		Env: func(string) string { return "" },
	}
}

func TestPowerShellDefault(t *testing.T) {
	for _, k := range []string{"", "powershell", "wsl"} {
		p, a := Resolve(lk(map[string]bool{"powershell.exe": true}), k, "", "")
		if p != "C:\\powershell.exe" || len(a) != 1 {
			t.Fatal(k, p, a)
		}
	}
}

func TestPwshPreferred(t *testing.T) {
	if p, _ := Resolve(lk(map[string]bool{"pwsh.exe": true, "powershell.exe": true}), "powershell", "", ""); p != "C:\\pwsh.exe" {
		t.Fatal(p)
	}
}

func TestCmdKind(t *testing.T) {
	if p, _ := Resolve(lk(map[string]bool{"powershell.exe": true}), "cmd", "", ""); p != "cmd.exe" {
		t.Fatal(p)
	}
}

func TestFallbackCmd(t *testing.T) {
	if p, _ := Resolve(lk(nil), "powershell", "", ""); p != "cmd.exe" {
		t.Fatal(p)
	}
}
