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

## Move your setup
1. Mac: `plutil -convert xml1 -o iterm2.plist ~/Library/Preferences/com.googlecode.iterm2.plist`
2. Copy `iterm2.plist` to the Windows machine.
3. Start iTerm2, press Ctrl+, and use "Import iTerm2 plist…" with the path of `iterm2.plist`.

Install the fonts your profile uses (e.g. MesloLGS NF) on Windows too. zsh config is not used: the shell is PowerShell.

## Shortcuts
Ctrl+Shift+T new tab · Ctrl+Shift+W close pane · Ctrl+Shift+D / E split · Ctrl+Alt+Arrows move focus ·
Ctrl+Tab next tab · Alt+1..9 tab · Ctrl+Shift+C/V copy/paste · Ctrl+Shift+F find · Ctrl+, preferences.

## Limits
Profile import covers colors, font, cursor, transparency and scrollback; not triggers, key mappings or status bar.
The shell is `pwsh.exe` if installed, else `powershell.exe`, else cmd. Profile `command` overrides it.
