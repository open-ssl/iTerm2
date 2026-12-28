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
iTerm2 key bindings are written for a Mac keyboard. Cmd becomes Ctrl and Option becomes Alt:

| Mac (iTerm2) | Windows |
| --- | --- |
| Cmd | Ctrl |
| Option | Alt |
| Ctrl, Shift | Ctrl, Shift |

So Cmd+T is Ctrl+T, Cmd+D is Ctrl+D, Cmd+Shift+D is Ctrl+Shift+D, Cmd+1..9 is Ctrl+1..9, Cmd+W is Ctrl+W, Cmd+K is Ctrl+K (clear),
Cmd+C / V is Ctrl+C / V (Ctrl+C copies when text is selected, otherwise it sends ^C), Cmd+, is Ctrl+, and so on; your own bindings
(Cmd+Left/Right line start/end, Cmd+Backspace delete line, Cmd+Shift+Left/Right move tab) map the same way. When a Cmd binding and a
plain Ctrl key collide, the Cmd binding wins. With one tab the tab bar is hidden, like on the Mac.

## Highlighting and prompt
PowerShell runs in readline mode (Ctrl+A/E line start/end, Ctrl+U/W kill, Ctrl+_ undo, Alt+B/F word moves) and shows the
oh-my-zsh **robbyrussell** prompt: green/red arrow by exit status, cyan folder, `git:(branch)` and a yellow `✗` when the tree is dirty.
Colors come from your ANSI palette. Set `"prompt": "plain"` in `%APPDATA%\iTerm2Win\profiles.json` to keep PowerShell's own prompt.

## Limits
Profile import covers colors, font, cursor, transparency and scrollback; not triggers, key mappings or status bar.
The shell is `pwsh.exe` if installed, else `powershell.exe`, else cmd. Profile `command` overrides it.
