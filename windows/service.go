package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"iterm2win/internal/profiles"
	"iterm2win/internal/pty"
	"iterm2win/internal/shell"
)

// Terminal is bound to the frontend by Wails.
type Terminal struct {
	m    *pty.Manager
	emit func(name string, data any)
}

func newTerminal(emit func(string, any)) *Terminal {
	t := &Terminal{emit: emit}
	t.m = pty.New(func(e pty.Event) {
		if e.Exit != nil {
			emit("pty:exit", map[string]any{"id": e.ID, "code": *e.Exit})
			return
		}
		if e.Data != nil {
			emit("pty:data", map[string]any{"id": e.ID, "data": *e.Data})
		}
	})
	return t
}

func (t *Terminal) profile(id string) profiles.Profile {
	ps, _ := profiles.Load()
	for _, p := range ps {
		if p.ID == id {
			return p
		}
	}
	return ps[0]
}

func (t *Terminal) Spawn(id, profileID string, cols, rows int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("spawn: %v", r)
		}
	}()
	p := t.profile(profileID)
	prog, args := shell.Resolve(shell.Real(), p.Shell.Kind, p.Shell.Distro, p.Shell.Command)
	if p.Shell.Command == "" && shell.IsPowerShell(prog) {
		if dir, derr := profiles.Dir(); derr == nil {
			if a, werr := shell.WriteInit(dir, p.Prompt); werr == nil {
				args = a
			} else {
				log.Printf("prompt init: %v", werr)
			}
		}
	}
	_, err = t.m.Spawn(id, "", cols, rows, pty.Config{Shell: prog, Args: args, Env: map[string]string{
		"TERM": "xterm-256color", "COLORTERM": "truecolor", "TERM_PROGRAM": "iTerm.app", "LC_TERMINAL": "iTerm2",
	}})
	if err != nil {
		log.Printf("spawn %s: %v", id, err)
	}
	return err
}

func (t *Terminal) Write(id, data string)      { t.m.Write(id, data) }
func (t *Terminal) Resize(id string, c, r int) { t.m.Resize(id, c, r) }
func (t *Terminal) Kill(id string)             { t.m.Kill(id) }
func (t *Terminal) ListProfiles() []profiles.Profile {
	ps, _ := profiles.Load()
	return ps
}
func (t *Terminal) SaveProfiles(ps []profiles.Profile) error { return profiles.Save(ps) }

// ImportITermPrefs imports an XML plist exported from iTerm2, saves and returns the profiles.
func (t *Terminal) ImportITermPrefs(path string) ([]profiles.Profile, error) {
	ps, err := profiles.ImportPlist(strings.Trim(path, "\" "))
	if err != nil {
		return nil, err
	}
	return ps, profiles.Save(ps)
}

var _ = json.Marshal
