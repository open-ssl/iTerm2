//go:build windows

package pty

import (
	"strings"
	"sync"
	"testing"
	"time"

	"iterm2win/internal/shell"
)

func TestPowerShellEcho(t *testing.T) {
	var mu sync.Mutex
	var out strings.Builder
	exited := make(chan int, 1)
	m := New(func(e Event) {
		mu.Lock()
		defer mu.Unlock()
		if e.Data != nil {
			out.WriteString(*e.Data)
		}
		if e.Exit != nil {
			exited <- *e.Exit
		}
	})
	prog, args := shell.Resolve(shell.Real(), "powershell", "", "")
	if _, err := m.Spawn("t1", "", 100, 30, Config{Shell: prog, Args: args}); err != nil {
		t.Fatal(err)
	}
	m.Write("t1", "echo SELF$((1+2))OK; exit 7\r\n")
	select {
	case code := <-exited:
		mu.Lock()
		defer mu.Unlock()
		if !strings.Contains(out.String(), "SELF3OK") || code != 7 {
			t.Fatalf("code=%d out=%q", code, out.String())
		}
	case <-time.After(20 * time.Second):
		m.Kill("t1")
		t.Fatalf("timeout, out=%q", out.String())
	}
}
