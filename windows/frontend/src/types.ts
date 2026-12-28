export interface Profile {
  id: string
  name: string
  fontFamily: string
  fontSize: number
  colors: { foreground: string; background: string; cursor: string; selection: string; bold?: string; selectedText?: string; cursorText?: string; ansi: string[] }
  transparency: number
  blur: number
  cursorStyle: 'block' | 'bar' | 'underline'
  scrollback: number
  prompt?: 'robbyrussell' | 'plain'
  brightBold?: boolean
  minContrast?: number
  keys?: { key: string; mods: string[]; action: number; text: string }[]
  shell: { kind: 'powershell' | 'cmd'; distro: string; command: string }
}
