package shell

import (
	"os"
	"path/filepath"
	"strings"
)

// RobbyrussellScript is a PowerShell (5.1 and 7) port of the oh-my-zsh "robbyrussell" prompt:
//
//	➜  folder git:(branch) ✗
//
// The arrow is green after a successful command and red after a failed one, the folder cyan,
// "git:(" blue, the branch red, and "✗" yellow when the work tree is dirty.
const RobbyrussellScript = `# iTerm2 for Windows: robbyrussell-style prompt (generated, do not edit)
function global:prompt {
  $ok = $?
  $e = [char]27
  $arrow = [char]0x279C
  $cross = [char]0x2717
  $loc = (Get-Location).Path
  $dir = Split-Path -Leaf $loc
  if (-not $dir) { $dir = $loc }
  if ($loc -eq $HOME) { $dir = '~' }  # zsh %c shows ~ in the home directory
  $color = if ($ok) { '1;32' } else { '1;31' }
  $git = ''
  if (Get-Command git -ErrorAction SilentlyContinue) {
    $branch = git symbolic-ref --short HEAD 2>$null
    if (-not $branch) { $branch = git rev-parse --short HEAD 2>$null }
    if ($branch) {
      $dirty = ''
      if (git status --porcelain 2>$null) { $dirty = " $e[1;33m$cross" }
      $git = " $e[1;34mgit:($e[31m$branch$e[34m)$dirty$e[0m"
    }
  }
  "$e[${color}m$arrow$e[0m  $e[36m$dir$e[0m$git "
}
`

// ReadlineScript makes PSReadLine behave like zsh/readline, so the sequences iTerm2 key mappings send work:
// Ctrl+A/E line start/end, Ctrl+U kill line, Ctrl+W kill word, Ctrl+_ undo, Alt+B/F word left/right.
const ReadlineScript = `# iTerm2 for Windows: readline-style line editing (generated, do not edit)
try { Set-PSReadLineOption -EditMode Emacs -BellStyle None } catch {}
try { Set-PSReadLineKeyHandler -Chord 'Ctrl+u' -Function BackwardKillLine } catch {}
try { Set-PSReadLineKeyHandler -Chord 'Ctrl+w' -Function BackwardKillWord } catch {}
try { Set-PSReadLineKeyHandler -Chord 'Ctrl+_' -Function Undo } catch {}
`

// IsPowerShell reports whether the program is Windows PowerShell or PowerShell 7.
func IsPowerShell(prog string) bool {
	b := strings.ToLower(filepath.Base(strings.ReplaceAll(prog, "\\", "/")))
	return b == "powershell.exe" || b == "pwsh.exe" || b == "powershell" || b == "pwsh"
}

// WriteInit writes the prompt script to dir/init.ps1 (atomically) and returns the PowerShell arguments
// that start an interactive session running it.
func WriteInit(dir, style string) ([]string, error) {
	script := ReadlineScript
	if style != "plain" {
		script += RobbyrussellScript
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "init.ps1")
	tmp, err := os.CreateTemp(dir, "init-*.tmp")
	if err != nil {
		return nil, err
	}
	name := tmp.Name()
	// UTF-8 with BOM so Windows PowerShell 5.1 reads the file as UTF-8.
	_, werr := tmp.WriteString("\ufeff" + script)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(name)
		return nil, werr
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(path)
		if err := os.Rename(name, path); err != nil {
			os.Remove(name)
			return nil, err
		}
	}
	return []string{"-NoLogo", "-NoExit", "-ExecutionPolicy", "Bypass", "-File", path}, nil
}
