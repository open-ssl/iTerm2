// importprefs converts an iTerm2 XML plist export into the profiles file used by iTerm2 for Windows.
//
//	go run ./cmd/importprefs iterm2.plist            # writes %APPDATA%\iTerm2Win\profiles.json
//	go run ./cmd/importprefs iterm2.plist out.json   # writes a file you choose (e.g. to copy to another PC)
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"iterm2win/internal/profiles"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: importprefs <iterm2.plist> [out.json]")
		os.Exit(2)
	}
	ps, err := profiles.ImportPlist(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "import failed:", err)
		os.Exit(1)
	}
	if len(os.Args) > 2 {
		b, _ := json.MarshalIndent(ps, "", "  ")
		if err := os.WriteFile(os.Args[2], b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else if err := profiles.Save(ps); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, p := range ps {
		fmt.Printf("imported %q: font %s %d, %d key bindings\n", p.Name, p.FontFamily, p.FontSize, len(p.Keys))
	}
}
