# iTerm2 for Windows

A Windows-only terminal that mimics iTerm2: tabs, split panes, iTerm2-style profiles (colors, font, cursor,
transparency) and PowerShell (no WSL). It is a new app (Go + Wails/WebView2 + xterm.js + ConPTY), not an official port.
Windows 10 and 11, x64. No code signing.

## Build (on the Mac)
    brew install makensis   # optional: without it you get a zip instead of an installer
    make -C windows windows # -> windows/dist-windows/iTerm2-Setup.exe (+ iTerm2.exe)

Copy `iTerm2-Setup.exe` to the Windows machine and run it (installs for the current user; downloads WebView2 if missing).

## Build on Windows (PowerShell)
Install Go, Node.js and pnpm (`npm i -g pnpm`); optional NSIS (`winget install NSIS.NSIS`) for an installer. Then, in this folder:

    powershell -ExecutionPolicy Bypass -File .\build.ps1

`make -C windows windows` is for the Mac/Linux shell only (it does not work in cmd/PowerShell).

## Move your setup (colors, font, key bindings)
1. Mac: `plutil -convert xml1 -o iterm2.plist ~/Library/Preferences/com.googlecode.iterm2.plist`
2. Copy `iterm2.plist` to the Windows machine.
3. Windows, in this folder: `go run ./cmd/importprefs C:\path\to\iterm2.plist` (or, in the app: Ctrl+, -> "Import iTerm2 plist...").

The import brings the ANSI palette, foreground/background/cursor/selection/bold colors, font, cursor, transparency,
scrollback, "Use Bright Bold", "Minimum Contrast" and **all key mappings** (the profile's *Keyboard Map* plus the global
*GlobalKeyMap*). Install the fonts your profile uses on Windows too; a font that Windows does not have (Monaco, Menlo)
falls back to Cascadia Mono / Consolas.

## Same shortcuts as on the Mac
iTerm2 key bindings are written for a Mac keyboard. Here the key next to the Space bar (Alt) plays the role of Cmd:

| Mac (iTerm2) | Windows |
| --- | --- |
| Cmd | Alt |
| Option | Ctrl |
| Ctrl, Shift | Ctrl, Shift |

So Cmd+T is Alt+T, Cmd+D is Alt+D, Cmd+Shift+D is Alt+Shift+D, Cmd+1..9 is Alt+1..9, Cmd+[ / ] is Alt+[ / ], Cmd+W is Alt+W,
Cmd+K is Alt+K (clear), Cmd+C / V is Alt+C / V, Cmd+, is Alt+, and so on; your own bindings (for example Cmd+- and Cmd+= splits,
Cmd+Left/Right line start/end, Cmd+U / Cmd+Backspace delete line, Ctrl+Tab next tab, Cmd+Shift+Left/Right move tab) work the same.
Ctrl+C, Ctrl+D etc. stay plain terminal keys. If a binding lands on the same Windows keys as a plain Ctrl binding, the plain
Ctrl binding wins. Prefer Cmd on Ctrl? Preferences -> "Cmd key acts as" -> Ctrl (Option then becomes Alt).

## Highlighting and prompt
PowerShell runs in readline mode (Ctrl+A/E line start/end, Ctrl+U/W kill, Ctrl+_ undo, Alt+B/F word moves) and shows the
oh-my-zsh **robbyrussell** prompt: green/red arrow by exit status, cyan folder, `git:(branch)` and a yellow `✗` when the tree is dirty.
Colors come from your ANSI palette. Set `"prompt": "plain"` in `%APPDATA%\iTerm2Win\profiles.json` to keep PowerShell's own prompt.

## Extra shortcuts (always on)
Ctrl+Shift+T new tab · Ctrl+Shift+W close pane · Ctrl+Shift+D / E split · Ctrl+Alt+Arrows move focus ·
Ctrl+Tab next tab · Alt+1..9 tab · Ctrl+Shift+C/V copy/paste · Ctrl+Shift+F find · Ctrl+, preferences.

## Limits
Profile import covers colors, font, cursor, transparency and scrollback; not triggers, key mappings or status bar.
The shell is `pwsh.exe` if installed, else `powershell.exe`, else cmd. Profile `command` overrides it.
