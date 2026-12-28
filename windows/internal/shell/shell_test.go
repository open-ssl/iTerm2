package shell

import (
	"errors"
	"os"
	"strings"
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

func TestIsPowerShell(t *testing.T) {
	for _, p := range []string{`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, "pwsh.exe", `C:\Program Files\PowerShell\7\pwsh.exe`} {
		if !IsPowerShell(p) {
			t.Fatal(p)
		}
	}
	if IsPowerShell(`C:\Windows\System32\cmd.exe`) {
		t.Fatal("cmd")
	}
}

func TestWriteInit(t *testing.T) {
	dir := t.TempDir()
	a, err := WriteInit(dir, "robbyrussell")
	if err != nil || a[len(a)-2] != "-File" {
		t.Fatal(a, err)
	}
	b, _ := os.ReadFile(a[len(a)-1])
	if !strings.Contains(string(b), "function global:prompt") || !strings.HasPrefix(string(b), "\ufeff") {
		t.Fatal("bad script")
	}
	if !strings.Contains(string(b), "$dir = '~'") {
		t.Fatal("home directory must show ~")
	}
	if !strings.Contains(string(b), "-EditMode Emacs") {
		t.Fatal("no readline setup")
	}
	p, _ := WriteInit(dir, "plain")
	pb, _ := os.ReadFile(p[len(p)-1])
	if strings.Contains(string(pb), "function global:prompt") || !strings.Contains(string(pb), "-EditMode Emacs") {
		t.Fatal("plain must keep readline only")
	}
}
