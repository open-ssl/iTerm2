// zshsync copies zsh config files into a WSL distro home.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var items = []string{".zshrc", ".zshenv", ".zprofile", ".p10k.zsh", ".oh-my-zsh"}

func wsl(distro string, args ...string) (string, error) {
	a := append([]string{"-d", distro, "--"}, args...)
	out, err := exec.Command("wsl.exe", a...).Output()
	return strings.TrimSpace(string(out)), err
}

func main() {
	distro := flag.String("distro", "", "WSL distro name")
	from := flag.String("from", "", "source dir (default %USERPROFILE%\\zsh-config)")
	flag.Parse()
	if *distro == "" {
		fmt.Fprintln(os.Stderr, "usage: zshsync --distro <name> [--from <dir>]")
		os.Exit(2)
	}
	src := *from
	if src == "" {
		h := os.Getenv("USERPROFILE")
		if h == "" {
			h, _ = os.UserHomeDir()
		}
		src = filepath.Join(h, "zsh-config")
	}
	home, err := wsl(*distro, "sh", "-c", "printf %s $HOME")
	if err != nil || home == "" {
		fmt.Fprintln(os.Stderr, "cannot reach distro:", *distro)
		os.Exit(1)
	}
	copied, backed, skipped, failed := 0, 0, 0, 0
	for _, it := range items {
		sp := filepath.Join(src, it)
		if _, err := os.Stat(sp); err != nil {
			skipped++
			fmt.Printf("skip   %s (not found)\n", it)
			continue
		}
		wp, err := wsl(*distro, "wslpath", "-a", sp)
		if err != nil || wp == "" {
			wp, err = wsl(*distro, "wslpath", "-a", filepath.ToSlash(sp))
		}
		if err != nil || wp == "" {
			failed++
			fmt.Printf("fail   %s (wslpath)\n", it)
			continue
		}
		dst := home + "/" + it
		if _, err := wsl(*distro, "test", "-e", dst); err == nil {
			if _, err := wsl(*distro, "cp", "-r", "-f", dst, dst+".bak"); err == nil {
				backed++
			}
		}
		if _, err := wsl(*distro, "cp", "-r", wp, dst); err != nil {
			failed++
			fmt.Printf("fail   %s (cp)\n", it)
			continue
		}
		copied++
		fmt.Printf("copied %s\n", it)
	}
	fmt.Printf("summary: copied=%d backed_up=%d skipped=%d failed=%d\n", copied, backed, skipped, failed)
	if _, err := wsl(*distro, "sh", "-c", "command -v zsh"); err != nil {
		fmt.Println("zsh is not installed in this distro. Run: sudo apt install zsh")
	}
	if failed > 0 {
		os.Exit(1)
	}
}
