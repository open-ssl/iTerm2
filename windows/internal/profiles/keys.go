package profiles

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// KeyBinding is one iTerm2 key mapping in a platform-neutral form.
// Key is a KeyboardEvent.code-style token (KeyT, Digit1, Minus, ArrowLeft, F5, Tab, Backspace ...).
// Mods is a sorted subset of cmd, ctrl, opt, shift (iTerm2 names; the UI maps them to Windows keys).
// Action is the iTerm2 KEY_ACTION_* number; Text is its parameter (escape sequence, hex bytes, text ...).
type KeyBinding struct {
	Key    string   `json:"key"`
	Mods   []string `json:"mods"`
	Action int      `json:"action"`
	Text   string   `json:"text"`
}

const (
	modShift = 0x20000
	modCtrl  = 0x40000
	modOpt   = 0x80000
	modCmd   = 0x100000
)

var namedKeys = map[int]string{
	0xf700: "ArrowUp", 0xf701: "ArrowDown", 0xf702: "ArrowLeft", 0xf703: "ArrowRight",
	0xf728: "Delete", 0xf729: "Home", 0xf72b: "End", 0xf72c: "PageUp", 0xf72d: "PageDown",
	0x9: "Tab", 0x19: "Tab", 0xd: "Enter", 0x3: "Enter", 0x1b: "Escape", 0x7f: "Backspace", 0x20: "Space",
}

var punct = map[rune]string{
	'-': "Minus", '=': "Equal", '[': "BracketLeft", ']': "BracketRight", ',': "Comma", '.': "Period",
	'/': "Slash", ';': "Semicolon", '\'': "Quote", '`': "Backquote", '\\': "Backslash",
}

// parseKeySpec decodes "0x2d-0x100000-0x1b" (character, modifier flags, key code).
func parseKeySpec(spec string) (key string, mods []string, ok bool) {
	parts := strings.Split(spec, "-")
	if len(parts) < 2 {
		return "", nil, false
	}
	ch, err := strconv.ParseInt(strings.TrimPrefix(parts[0], "0x"), 16, 32)
	if err != nil {
		return "", nil, false
	}
	fl, err := strconv.ParseInt(strings.TrimPrefix(parts[1], "0x"), 16, 64)
	if err != nil {
		return "", nil, false
	}
	c := int(ch)
	switch {
	case namedKeys[c] != "":
		key = namedKeys[c]
		if c == 0x19 { // back-tab already implies shift
			fl |= modShift
		}
	case c >= 0xf704 && c <= 0xf70f:
		key = fmt.Sprintf("F%d", c-0xf704+1)
	case c >= 'a' && c <= 'z':
		key = "Key" + strings.ToUpper(string(rune(c)))
	case c >= 'A' && c <= 'Z':
		key = "Key" + string(rune(c))
	case c >= '0' && c <= '9':
		key = "Digit" + string(rune(c))
	case punct[rune(c)] != "":
		key = punct[rune(c)]
	default:
		return "", nil, false
	}
	if fl&modShift != 0 {
		mods = append(mods, "shift")
	}
	if fl&modCtrl != 0 {
		mods = append(mods, "ctrl")
	}
	if fl&modOpt != 0 {
		mods = append(mods, "opt")
	}
	if fl&modCmd != 0 {
		mods = append(mods, "cmd")
	}
	sort.Strings(mods)
	return key, mods, true
}

func comboID(b KeyBinding) string { return strings.Join(b.Mods, "+") + "|" + b.Key }

// parseKeyMap reads a "Keyboard Map" / "GlobalKeyMap" dict.
func parseKeyMap(v *pval) []KeyBinding {
	if v == nil || v.kind != "dict" {
		return nil
	}
	specs := make([]string, 0, len(v.dict))
	for s := range v.dict {
		specs = append(specs, s)
	}
	sort.Strings(specs)
	var out []KeyBinding
	for _, s := range specs {
		e := v.dict[s]
		key, mods, ok := parseKeySpec(s)
		if !ok || e.kind != "dict" {
			continue
		}
		out = append(out, KeyBinding{Key: key, Mods: mods, Action: int(e.get("Action").num()), Text: e.get("Text").str()})
	}
	return out
}

// mergeKeys puts profile bindings over global ones (the same key combination: profile wins).
func mergeKeys(global, profile []KeyBinding) []KeyBinding {
	seen := map[string]bool{}
	var out []KeyBinding
	for _, b := range profile {
		seen[comboID(b)] = true
		out = append(out, b)
	}
	for _, b := range global {
		if !seen[comboID(b)] {
			out = append(out, b)
		}
	}
	return out
}
