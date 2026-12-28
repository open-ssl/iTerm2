package profiles

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

type pval struct {
	kind string // dict, array, scalar
	text string
	dict map[string]*pval
	arr  []*pval
}

func parseValue(d *xml.Decoder, start xml.StartElement) (*pval, error) {
	switch start.Name.Local {
	case "dict":
		v := &pval{kind: "dict", dict: map[string]*pval{}}
		key := ""
		for {
			t, err := d.Token()
			if err != nil {
				return nil, err
			}
			switch e := t.(type) {
			case xml.StartElement:
				if e.Name.Local == "key" {
					var k string
					if err := d.DecodeElement(&k, &e); err != nil {
						return nil, err
					}
					key = k
					continue
				}
				c, err := parseValue(d, e)
				if err != nil {
					return nil, err
				}
				v.dict[key] = c
			case xml.EndElement:
				return v, nil
			}
		}
	case "array":
		v := &pval{kind: "array"}
		for {
			t, err := d.Token()
			if err != nil {
				return nil, err
			}
			switch e := t.(type) {
			case xml.StartElement:
				c, err := parseValue(d, e)
				if err != nil {
					return nil, err
				}
				v.arr = append(v.arr, c)
			case xml.EndElement:
				return v, nil
			}
		}
	default:
		var s string
		if err := d.DecodeElement(&s, &start); err != nil {
			return nil, err
		}
		if n := start.Name.Local; n == "true" || n == "false" {
			s = n
		}
		return &pval{kind: "scalar", text: s}, nil
	}
}

func parsePlist(r io.Reader) (*pval, error) {
	d := xml.NewDecoder(r)
	d.Strict = false
	for {
		t, err := d.Token()
		if err != nil {
			return nil, fmt.Errorf("plist: no root value: %w", err)
		}
		if s, ok := t.(xml.StartElement); ok && s.Name.Local != "plist" {
			return parseValue(d, s)
		}
	}
}

func (v *pval) get(k string) *pval {
	if v == nil || v.dict == nil {
		return nil
	}
	return v.dict[k]
}

func (v *pval) str() string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(v.text)
}

func (v *pval) num() float64 {
	f, _ := strconv.ParseFloat(v.str(), 64)
	return f
}

func hexColor(v *pval) string {
	if v == nil || v.kind != "dict" {
		return ""
	}
	c := func(k string) int {
		f := math.Max(0, math.Min(1, v.get(k).num()))
		return int(math.Round(f * 255))
	}
	return fmt.Sprintf("#%02x%02x%02x", c("Red Component"), c("Green Component"), c("Blue Component"))
}

// splitFont turns "MesloLGS-NF-Regular 13" into family and size.
func splitFont(s string) (string, int) {
	s = strings.TrimSpace(s)
	i := strings.LastIndex(s, " ")
	if i < 0 {
		return s, 0
	}
	size, err := strconv.ParseFloat(s[i+1:], 64)
	if err != nil {
		return s, 0
	}
	return strings.TrimSpace(s[:i]), int(math.Round(size))
}

// cursorStyle maps iTerm2 Cursor Type (0 underline, 1 bar, 2 block).
func cursorStyle(n int) string {
	switch n {
	case 0:
		return "underline"
	case 1:
		return "bar"
	default:
		return "block"
	}
}

// ImportPlist converts an XML iTerm2 preferences plist into profiles.
func ImportPlist(path string) ([]Profile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	root, err := parsePlist(f)
	if err != nil {
		return nil, err
	}
	bm := root.get("New Bookmarks")
	if bm == nil || bm.kind != "array" {
		return nil, fmt.Errorf("plist: key %q not found (binary plist? convert with plutil -convert xml1)", "New Bookmarks")
	}
	globalKeys := parseKeyMap(root.get("GlobalKeyMap"))
	var out []Profile
	for _, b := range bm.arr {
		if b.kind != "dict" {
			continue
		}
		fam, size := splitFont(b.get("Normal Font").str())
		p := Profile{
			ID: b.get("Guid").str(), Name: b.get("Name").str(),
			FontFamily: fam + ", " + winFallback, FontSize: size,
			Prompt: "robbyrussell", BrightBold: b.get("Use Bright Bold").str() == "true", MinContrast: b.get("Minimum Contrast").num(),
			Transparency: b.get("Transparency").num(),
			Blur:         int(math.Round(b.get("Blur Radius").num())),
			CursorStyle:  cursorStyle(int(b.get("Cursor Type").num())),
			Scrollback:   int(b.get("Scrollback Lines").num()),
			Shell:        Shell{Kind: "powershell"},
		}
		p.Colors.Foreground = hexColor(b.get("Foreground Color"))
		p.Colors.Background = hexColor(b.get("Background Color"))
		p.Colors.Cursor = hexColor(b.get("Cursor Color"))
		p.Colors.Selection = hexColor(b.get("Selection Color"))
		p.Colors.Bold = hexColor(b.get("Bold Color"))
		p.Colors.SelectedText = hexColor(b.get("Selected Text Color"))
		p.Colors.CursorText = hexColor(b.get("Cursor Text Color"))
		p.Keys = mergeKeys(globalKeys, parseKeyMap(b.get("Keyboard Map")))
		for i := 0; i < 16; i++ {
			p.Colors.ANSI[i] = hexColor(b.get(fmt.Sprintf("Ansi %d Color", i)))
		}
		out = append(out, p)
	}
	return out, nil
}
