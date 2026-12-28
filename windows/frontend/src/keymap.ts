// iTerm2 key bindings on Windows.
//
// iTerm2 profiles carry key mappings written for a Mac keyboard (Cmd, Option, Ctrl, Shift). On a PC the
// physical key next to the space bar is Alt where the Mac has Cmd, so by default:
//   Cmd -> Alt, Option -> Ctrl, Ctrl -> Ctrl, Shift -> Shift      (cmdAs = 'alt')
// or, if you prefer Cmd on Ctrl:
//   Cmd -> Ctrl, Option -> Alt                                      (cmdAs = 'ctrl')
// When two bindings land on the same keys, the one that was already a plain Ctrl/Shift binding wins,
// so the shell keeps the sequences iTerm2 sends for Ctrl combinations.
import type { Action } from './state'

export interface KeyBinding { key: string; mods: string[]; action: number; text: string }
export type CmdAs = 'alt' | 'ctrl'
export type Resolved = { kind: 'app'; action: Action } | { kind: 'send'; data: string } | { kind: 'ignore' }
export interface KeyEventLike { code: string; key?: string; ctrlKey: boolean; altKey: boolean; shiftKey: boolean }

/** Windows modifier signature of an iTerm2 modifier set. */
export function physicalMods(mods: string[], cmdAs: CmdAs): { ctrl: boolean; alt: boolean; shift: boolean } {
  const has = (m: string) => mods.includes(m)
  const cmd = has('cmd')
  const opt = has('opt')
  return {
    ctrl: has('ctrl') || (cmdAs === 'alt' ? opt : cmd),
    alt: cmdAs === 'alt' ? cmd : opt,
    shift: has('shift'),
  }
}

export const sig = (m: { ctrl: boolean; alt: boolean; shift: boolean }, code: string) =>
  `${m.ctrl ? 'C' : ''}${m.alt ? 'A' : ''}${m.shift ? 'S' : ''}|${code}`

/** iTerm2 default menu shortcuts (Mac terms), used unless the profile rebinds the same keys. */
export function defaultBindings(): { key: string; mods: string[]; app: Action }[] {
  const d: { key: string; mods: string[]; app: Action }[] = [
    { key: 'KeyT', mods: ['cmd'], app: 'newTab' },
    { key: 'KeyW', mods: ['cmd'], app: 'closePane' },
    { key: 'KeyD', mods: ['cmd'], app: 'splitV' },
    { key: 'KeyD', mods: ['cmd', 'shift'], app: 'splitH' },
    { key: 'BracketLeft', mods: ['cmd'], app: 'focusPrev' },
    { key: 'BracketRight', mods: ['cmd'], app: 'focusNext' },
    { key: 'BracketLeft', mods: ['cmd', 'shift'], app: 'prevTab' },
    { key: 'BracketRight', mods: ['cmd', 'shift'], app: 'nextTab' },
    { key: 'ArrowLeft', mods: ['cmd', 'opt'], app: 'focusPrev' },
    { key: 'ArrowUp', mods: ['cmd', 'opt'], app: 'focusPrev' },
    { key: 'ArrowRight', mods: ['cmd', 'opt'], app: 'focusNext' },
    { key: 'ArrowDown', mods: ['cmd', 'opt'], app: 'focusNext' },
    { key: 'KeyF', mods: ['cmd'], app: 'find' },
    { key: 'KeyK', mods: ['cmd'], app: 'clear' },
    { key: 'KeyC', mods: ['cmd'], app: 'copy' },
    { key: 'KeyV', mods: ['cmd'], app: 'paste' },
    { key: 'KeyA', mods: ['cmd'], app: 'selectAll' },
    { key: 'Comma', mods: ['cmd'], app: 'prefs' },
    { key: 'Equal', mods: ['cmd'], app: 'fontUp' },
    { key: 'Minus', mods: ['cmd'], app: 'fontDown' },
    { key: 'Digit0', mods: ['cmd'], app: 'fontReset' },
  ]
  for (let i = 1; i <= 9; i++) d.push({ key: `Digit${i}`, mods: ['cmd'], app: `tab${i - 1}` as Action })
  return d
}

/** Maps an iTerm2 KEY_ACTION_* number (and its text) to what the terminal should do; null = not supported. */
export function fromITerm(action: number, text: string): Resolved | null {
  const app = (a: Action): Resolved => ({ kind: 'app', action: a })
  switch (action) {
    case 0: case 32: return app('nextTab')
    case 2: case 39: return app('prevTab')
    case 30: case 19: case 21: return app('focusNext')
    case 31: case 18: case 20: return app('focusPrev')
    case 4: return app('scrollEnd')
    case 5: return app('scrollHome')
    case 6: return app('lineDown')
    case 7: return app('lineUp')
    case 8: return app('pageDown')
    case 9: return app('pageUp')
    case 28: return app('splitH')
    case 29: return app('splitV')
    case 33: return app('moveTabLeft')
    case 34: return app('moveTabRight')
    case 10: return { kind: 'send', data: '\x1b' + text }
    case 11: return { kind: 'send', data: text.split(/\s+/).filter(Boolean).map((h) => String.fromCharCode(parseInt(h, 16))).join('') }
    case 12: return { kind: 'send', data: text }
    case 13: return { kind: 'ignore' }
    default: return null
  }
}

export type KeyTable = Map<string, Resolved>

/** Builds the lookup table: defaults first, then the profile's bindings; native Ctrl/Shift bindings win collisions. */
export function buildKeyTable(keys: KeyBinding[] | undefined, cmdAs: CmdAs): KeyTable {
  const t: KeyTable = new Map()
  for (const d of defaultBindings()) t.set(sig(physicalMods(d.mods, cmdAs), d.key), { kind: 'app', action: d.app })
  const native: KeyBinding[] = []
  for (const k of keys ?? []) {
    const r = fromITerm(k.action, k.text)
    if (!r) continue
    if (k.mods.includes('cmd') || k.mods.includes('opt')) t.set(sig(physicalMods(k.mods, cmdAs), k.key), r)
    else native.push(k)
  }
  for (const k of native) {
    const r = fromITerm(k.action, k.text)
    if (r) t.set(sig(physicalMods(k.mods, cmdAs), k.key), r)
  }
  return t
}

const PUNCT: Record<string, string> = {
  '-': 'Minus', '_': 'Minus', '=': 'Equal', '+': 'Equal', '[': 'BracketLeft', '{': 'BracketLeft', ']': 'BracketRight', '}': 'BracketRight',
  ',': 'Comma', '<': 'Comma', '.': 'Period', '>': 'Period', '/': 'Slash', '?': 'Slash', ';': 'Semicolon', ':': 'Semicolon',
  "'": 'Quote', '"': 'Quote', '`': 'Backquote', '~': 'Backquote', '\\': 'Backslash', '|': 'Backslash',
}

/** Physical key name. Synthetic keyboards (remote control, SendKeys) send no scan code, so `code` can be
 *  empty; then the character in `key` is used instead. */
export function codeOf(e: { code: string; key?: string }): string {
  if (e.code && e.code !== 'Unidentified') return e.code
  const k = e.key ?? ''
  if (/^[a-z]$/i.test(k)) return 'Key' + k.toUpperCase()
  if (/^[0-9]$/.test(k)) return 'Digit' + k
  return PUNCT[k] ?? k
}

export function resolveKey(t: KeyTable, e: KeyEventLike): Resolved | null {
  return t.get(sig({ ctrl: e.ctrlKey, alt: e.altKey, shift: e.shiftKey }, codeOf(e))) ?? null
}

export const getCmdAs = (): CmdAs => (globalThis.localStorage?.getItem('cmdAs') === 'ctrl' ? 'ctrl' : 'alt')
