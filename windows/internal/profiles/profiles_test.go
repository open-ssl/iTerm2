package profiles

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func colorXML(r, g, b string) string {
	return "<dict><key>Blue Component</key><real>" + b + "</real><key>Green Component</key><real>" + g +
		"</real><key>Red Component</key><real>" + r + "</real></dict>"
}

func fixture(t *testing.T) string {
	x := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Other</key><string>x</string>
<key>New Bookmarks</key><array><dict>
<key>Name</key><string>Dev</string>
<key>Guid</key><string>G-1</string>
<key>Normal Font</key><string>MesloLGS-NF-Regular 13</string>
<key>Foreground Color</key>` + colorXML("1", "1", "1") + `
<key>Background Color</key>` + colorXML("0", "0", "0") + `
<key>Cursor Color</key>` + colorXML("1", "0", "0") + `
<key>Selection Color</key>` + colorXML("0.5", "0.5", "0.5") + `
<key>Ansi 0 Color</key>` + colorXML("0", "0", "1") + `
<key>Ansi 15 Color</key>` + colorXML("1", "0.2", "0") + `
<key>Transparency</key><real>0.25</real>
<key>Blur Radius</key><real>7.4</real>
<key>Cursor Type</key><integer>1</integer>
<key>Scrollback Lines</key><integer>5000</integer>
</dict></array></dict></plist>`
	p := filepath.Join(t.TempDir(), "iterm2.plist")
	if err := os.WriteFile(p, []byte(x), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestImportPlist(t *testing.T) {
	ps, err := ImportPlist(fixture(t))
	if err != nil || len(ps) != 1 {
		t.Fatalf("err=%v n=%d", err, len(ps))
	}
	p := ps[0]
	if p.ID != "G-1" || p.Name != "Dev" || p.FontFamily != "MesloLGS-NF-Regular, Cascadia Mono, Consolas, monospace" || p.FontSize != 13 {
		t.Errorf("basic: %+v", p)
	}
	c := p.Colors
	if c.Foreground != "#ffffff" || c.Background != "#000000" || c.Cursor != "#ff0000" || c.Selection != "#808080" {
		t.Errorf("colors: %+v", c)
	}
	if c.ANSI[0] != "#0000ff" || c.ANSI[15] != "#ff3300" {
		t.Errorf("ansi: %v", c.ANSI)
	}
	if p.CursorStyle != "bar" || p.Scrollback != 5000 || p.Transparency != 0.25 || p.Blur != 7 || p.Shell.Kind != "powershell" {
		t.Errorf("misc: %+v", p)
	}
	if cursorStyle(0) != "underline" || cursorStyle(2) != "block" {
		t.Error("cursor mapping")
	}
}

func TestRoundTrip(t *testing.T) {
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("APPDATA", d)
	def, err := Load()
	if err != nil || len(def) != 1 || def[0].FontSize != 12 || def[0].Shell.Kind != "powershell" {
		t.Fatalf("default: %v %+v", err, def)
	}
	ps, _ := ImportPlist(fixture(t))
	if err := Save(ps); err != nil {
		t.Fatal(err)
	}
	if err := Save(ps); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil || !reflect.DeepEqual(got, ps) {
		t.Fatalf("roundtrip: %v\n%+v\n%+v", err, got, ps)
	}
}
