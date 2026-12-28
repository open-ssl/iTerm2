export interface Profile {
  id: string
  name: string
  fontFamily: string
  fontSize: number
  colors: { foreground: string; background: string; cursor: string; selection: string; ansi: string[] }
  transparency: number
  blur: number
  cursorStyle: 'block' | 'bar' | 'underline'
  scrollback: number
  shell: { kind: 'wsl' | 'powershell' | 'cmd'; distro: string; command: string }
}
