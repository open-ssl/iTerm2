import { Call, Events } from '@wailsio/runtime'
import type { Profile } from './types'

const live = typeof window !== 'undefined' && '_wails' in window
const call = <T>(m: string, ...a: unknown[]) => Call.ByName(`main.Terminal.${m}`, ...a) as Promise<T>

const mockProfile: Profile = {
  id: 'default', name: 'Default', fontFamily: 'MesloLGS NF, Menlo, Consolas, monospace', fontSize: 12,
  colors: { foreground: '#c7c7c7', background: '#000000', cursor: '#c7c7c7', selection: '#c1deff', ansi: [] },
  transparency: 0, blur: 0, cursorStyle: 'block', scrollback: 10000, shell: { kind: 'powershell', distro: '', command: '' },
}

export const api = {
  spawn: (id: string, profileID: string, cols: number, rows: number) => (live ? call<void>('Spawn', id, profileID, cols, rows) : Promise.resolve()),
  write: (id: string, data: string) => (live ? call<void>('Write', id, data) : Promise.resolve()),
  resize: (id: string, cols: number, rows: number) => (live ? call<void>('Resize', id, cols, rows) : Promise.resolve()),
  kill: (id: string) => (live ? call<void>('Kill', id) : Promise.resolve()),
  listProfiles: () => (live ? call<Profile[]>('ListProfiles') : Promise.resolve([mockProfile])),
  saveProfiles: (p: Profile[]) => (live ? call<void>('SaveProfiles', p) : Promise.resolve()),
  importITermPrefs: (path: string) => (live ? call<Profile[]>('ImportITermPrefs', path) : Promise.resolve([mockProfile])),
  onData: (cb: (e: { id: string; data: string }) => void) => (live ? Events.On('pty:data', (ev: { data: { id: string; data: string } }) => cb(ev.data)) : () => {}),
  onExit: (cb: (e: { id: string; code: number }) => void) => (live ? Events.On('pty:exit', (ev: { data: { id: string; code: number } }) => cb(ev.data)) : () => {}),
}
