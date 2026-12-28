# iTerm2 for Windows

A Windows-only terminal that mimics iTerm2: tabs, split panes, iTerm2-style profiles (colors, font, cursor,
transparency) and zsh through WSL. It is a new app (Go + Wails/WebView2 + xterm.js + ConPTY), not an official port.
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
2. Mac: copy `~/.zshrc ~/.zshenv ~/.zprofile ~/.p10k.zsh ~/.oh-my-zsh` into a folder `zsh-config`.
3. Windows: `wsl --install`, then in WSL `sudo apt install zsh`.
4. Put `zsh-config` at `%USERPROFILE%\zsh-config`, build or copy `zshsync` (`go run ./cmd/zshsync --distro Ubuntu`).
5. Start iTerm2, press Ctrl+, and use "Import iTerm2 plist…" with the path of `iterm2.plist`.

Install the fonts your profile uses (e.g. MesloLGS NF) on Windows too.

## Shortcuts
Ctrl+Shift+T new tab · Ctrl+Shift+W close pane · Ctrl+Shift+D / E split · Ctrl+Alt+Arrows move focus ·
Ctrl+Tab next tab · Alt+1..9 tab · Ctrl+Shift+C/V copy/paste · Ctrl+Shift+F find · Ctrl+, preferences.

## Limits
Profile import covers colors, font, cursor, transparency and scrollback; not triggers, key mappings or status bar.
Without WSL the terminal falls back to PowerShell, then cmd.
