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

func TestRobbyrussellPromptAndReadline(t *testing.T) {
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
	prog, _ := shell.Resolve(shell.Real(), "powershell", "", "")
	args, err := shell.WriteInit(t.TempDir(), "robbyrussell")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Spawn("p", "", 120, 30, Config{Shell: prog, Args: args}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(4 * time.Second)
	// Ctrl+U must kill the typed line before it runs; then a real command and exit.
	m.Write("p", "echo SHOULDNOTRUN\x15echo OK$((20+22))\r")
	time.Sleep(1500 * time.Millisecond)
	m.Write("p", "exit\r")
	select {
	case <-exited:
	case <-time.After(20 * time.Second):
		m.Kill("p")
		t.Fatal("timeout")
	}
	mu.Lock()
	defer mu.Unlock()
	s := out.String()
	if !strings.Contains(s, "\u279c") {
		t.Errorf("no robbyrussell arrow in %q", s)
	}
	if !strings.Contains(s, "OK42") {
		t.Errorf("command did not run: %q", s)
	}
	if strings.Contains(s, "\r\nSHOULDNOTRUN\r\n") {
		t.Errorf("Ctrl+U did not kill the line: %q", s)
	}
}
