package profiles

import "testing"

func TestKeySpec(t *testing.T) {
	cases := []struct {
		spec, key, mods string
	}{
		{"0x2d-0x100000-0x1b", "Minus", "cmd"},
		{"0xf702-0x280000-0x7b", "ArrowLeft", "opt"},  // numpad flag ignored
		{"0xf702-0x320000", "ArrowLeft", "cmd+shift"}, // move tab left
		{"0x19-0x60000", "Tab", "ctrl+shift"},
		{"0x9-0x40000", "Tab", "ctrl"},
		{"0x75-0x100000-0x20", "KeyU", "cmd"},
		{"0xf708-0x20000", "F5", "shift"},
	}
	for _, c := range cases {
		k, m, ok := parseKeySpec(c.spec)
		got := ""
		for i, x := range m {
			if i > 0 {
				got += "+"
			}
			got += x
		}
		if !ok || k != c.key || got != c.mods {
			t.Errorf("%s: got %s %s ok=%v, want %s %s", c.spec, k, got, ok, c.key, c.mods)
		}
	}
}

// The author's real iTerm2 export: Default profile, Monaco 12, 36 profile keys + 25 global keys.
func TestRealUserPrefs(t *testing.T) {
	ps, err := ImportPlist("testdata/user-prefs.plist")
	if err != nil || len(ps) != 1 {
		t.Fatalf("err=%v n=%d", err, len(ps))
	}
	p := ps[0]
	if p.Name != "Default" || p.FontSize != 12 || !p.BrightBold {
		t.Errorf("%+v", p)
	}
	find := func(key string, mods ...string) *KeyBinding {
		for i, k := range p.Keys {
			if k.Key == key && len(k.Mods) == len(mods) {
				same := true
				for j := range mods {
					same = same && k.Mods[j] == mods[j]
				}
				if same {
					return &p.Keys[i]
				}
			}
		}
		return nil
	}
	if k := find("Minus", "cmd"); k == nil || k.Action != 28 {
		t.Errorf("cmd+- split: %+v", k)
	}
	if k := find("Equal", "cmd"); k == nil || k.Action != 29 {
		t.Errorf("cmd+= split: %+v", k)
	}
	if k := find("ArrowLeft", "ctrl"); k == nil || k.Action != 10 || k.Text != "[1;5D" {
		t.Errorf("ctrl+left: %+v", k)
	}
	if k := find("KeyU", "cmd"); k == nil || k.Action != 11 || k.Text != "0x15" {
		t.Errorf("cmd+u: %+v", k)
	}
	if k := find("Tab", "ctrl"); k == nil || k.Action != 32 {
		t.Errorf("ctrl+tab: %+v", k)
	}
	if len(p.Keys) < 40 {
		t.Errorf("only %d keys", len(p.Keys))
	}
}
