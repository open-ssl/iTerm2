// Package profiles stores terminal profiles and imports them from iTerm2.
package profiles

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

type Colors struct {
	Foreground string     `json:"foreground"`
	Background string     `json:"background"`
	Cursor     string     `json:"cursor"`
	Selection  string     `json:"selection"`
	ANSI       [16]string `json:"ansi"`
}

type Shell struct {
	Kind    string `json:"kind"`
	Distro  string `json:"distro"`
	Command string `json:"command"`
}

type Profile struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	FontFamily   string  `json:"fontFamily"`
	FontSize     int     `json:"fontSize"`
	Colors       Colors  `json:"colors"`
	Transparency float64 `json:"transparency"`
	Blur         int     `json:"blur"`
	CursorStyle  string  `json:"cursorStyle"`
	Scrollback   int     `json:"scrollback"`
	Shell        Shell   `json:"shell"`
}

const defaultFontStack = "MesloLGS NF, Menlo, Consolas, monospace"

func defaultProfile() Profile {
	return Profile{
		ID: "default", Name: "Default", FontFamily: defaultFontStack, FontSize: 12,
		Colors: Colors{
			Foreground: "#c7c7c7", Background: "#000000", Cursor: "#c7c7c7", Selection: "#c1deff",
			ANSI: [16]string{"#000000", "#c91b00", "#00c200", "#c7c400", "#0225c7", "#c930c7", "#00c5c7", "#c7c7c7",
				"#686868", "#ff6e67", "#5ffa68", "#fffc67", "#6871ff", "#ff77ff", "#60fdff", "#ffffff"},
		},
		CursorStyle: "block", Scrollback: 10000, Shell: Shell{Kind: "powershell"},
	}
}

func storePath() (string, error) {
	if runtime.GOOS == "windows" {
		if a := os.Getenv("APPDATA"); a != "" {
			return filepath.Join(a, "iTerm2Win", "profiles.json"), nil
		}
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(h, "AppData", "Roaming", "iTerm2Win", "profiles.json"), nil
	}
	return filepath.Join(h, ".iterm2win", "profiles.json"), nil
}

// Load reads the stored profiles, or returns the built-in default when absent.
func Load() ([]Profile, error) {
	p, err := storePath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return []Profile{defaultProfile()}, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Profile
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Shell.Kind == "" || out[i].Shell.Kind == "wsl" {
			out[i].Shell.Kind = "powershell"
		}
	}
	return out, nil
}

// Save writes profiles atomically (temp file + rename).
func Save(ps []Profile) error {
	p, err := storePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(ps, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), "profiles-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, p); err != nil {
		if runtime.GOOS != "windows" {
			os.Remove(name)
			return err
		}
		os.Remove(p)
		if err := os.Rename(name, p); err != nil {
			os.Remove(name)
			return err
		}
	}
	return nil
}
