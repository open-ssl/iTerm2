import { describe, expect, it } from 'vitest'
import { buildKeyTable, fromITerm, physicalMods, resolveKey, type KeyBinding } from './keymap'

const ev = (code: string, o: Partial<{ ctrlKey: boolean; altKey: boolean; shiftKey: boolean }> = {}) =>
  ({ code, ctrlKey: false, altKey: false, shiftKey: false, ...o })

// The author's real iTerm2 bindings (a subset): global map + profile "Keyboard Map".
const user: KeyBinding[] = [
  { key: 'Minus', mods: ['cmd'], action: 28, text: '' },
  { key: 'Equal', mods: ['cmd'], action: 29, text: '' },
  { key: 'KeyU', mods: ['cmd'], action: 11, text: '0x15' },
  { key: 'KeyZ', mods: ['cmd'], action: 11, text: '0x1f' },
  { key: 'Backspace', mods: ['cmd'], action: 11, text: '0x15' },
  { key: 'Backspace', mods: ['opt'], action: 11, text: '0x1B 0x08' },
  { key: 'ArrowLeft', mods: ['opt'], action: 10, text: 'b' },
  { key: 'ArrowRight', mods: ['opt'], action: 10, text: 'f' },
  { key: 'ArrowLeft', mods: ['ctrl'], action: 10, text: '[1;5D' },
  { key: 'ArrowLeft', mods: ['cmd'], action: 11, text: '0x01' },
  { key: 'ArrowRight', mods: ['cmd'], action: 11, text: '0x05' },
  { key: 'ArrowLeft', mods: ['cmd', 'shift'], action: 33, text: '' },
  { key: 'Tab', mods: ['ctrl'], action: 32, text: '' },
  { key: 'Tab', mods: ['ctrl', 'shift'], action: 39, text: '' },
]

describe('iTerm2 keymap on Windows (Cmd -> Ctrl, Option -> Alt)', () => {
  it('maps modifiers', () => {
    expect(physicalMods(['cmd'])).toEqual({ ctrl: true, alt: false, shift: false })
    expect(physicalMods(['opt'])).toEqual({ ctrl: false, alt: true, shift: false })
    expect(physicalMods(['cmd', 'shift'])).toEqual({ ctrl: true, alt: false, shift: true })
    expect(physicalMods(['ctrl'])).toEqual({ ctrl: true, alt: false, shift: false })
  })

  it('applies iTerm2 default menu shortcuts on Ctrl', () => {
    const t = buildKeyTable([])
    expect(resolveKey(t, ev('KeyT', { ctrlKey: true }))).toEqual({ kind: 'app', action: 'newTab' })
    expect(resolveKey(t, ev('KeyD', { ctrlKey: true, shiftKey: true }))).toEqual({ kind: 'app', action: 'splitH' })
    expect(resolveKey(t, ev('KeyD', { ctrlKey: true }))).toEqual({ kind: 'app', action: 'splitV' })
    expect(resolveKey(t, ev('Digit3', { ctrlKey: true }))).toEqual({ kind: 'app', action: 'tab2' })
    expect(resolveKey(t, ev('KeyC', { ctrlKey: true }))).toEqual({ kind: 'app', action: 'copy' })
    expect(resolveKey(t, ev('KeyT', { altKey: true }))).toBeNull() // Alt is not Cmd any more
  })

  it("applies the user's own bindings over the defaults", () => {
    const t = buildKeyTable(user)
    expect(resolveKey(t, ev('Minus', { ctrlKey: true }))).toEqual({ kind: 'app', action: 'splitH' }) // not font size
    expect(resolveKey(t, ev('Equal', { ctrlKey: true }))).toEqual({ kind: 'app', action: 'splitV' })
    expect(resolveKey(t, ev('KeyU', { ctrlKey: true }))).toEqual({ kind: 'send', data: '\x15' })
    expect(resolveKey(t, ev('Backspace', { ctrlKey: true }))).toEqual({ kind: 'send', data: '\x15' })
    expect(resolveKey(t, ev('ArrowRight', { ctrlKey: true }))).toEqual({ kind: 'send', data: '\x05' })
    expect(resolveKey(t, ev('ArrowLeft', { ctrlKey: true, shiftKey: true }))).toEqual({ kind: 'app', action: 'moveTabLeft' })
    expect(resolveKey(t, ev('Tab', { ctrlKey: true }))).toEqual({ kind: 'app', action: 'nextTab' })
    expect(resolveKey(t, ev('Tab', { ctrlKey: true, shiftKey: true }))).toEqual({ kind: 'app', action: 'prevTab' })
  })

  it('Option becomes Alt', () => {
    const t = buildKeyTable(user)
    expect(resolveKey(t, ev('ArrowLeft', { altKey: true }))).toEqual({ kind: 'send', data: '\x1bb' })
    expect(resolveKey(t, ev('ArrowRight', { altKey: true }))).toEqual({ kind: 'send', data: '\x1bf' })
    expect(resolveKey(t, ev('Backspace', { altKey: true }))).toEqual({ kind: 'send', data: '\x1b\b' })
  })

  it('a Cmd binding wins over a plain Ctrl binding on the same keys', () => {
    const t = buildKeyTable(user) // Cmd+Left = line start (0x01) and Ctrl+Left = CSI 1;5D both land on Ctrl+Left
    expect(resolveKey(t, ev('ArrowLeft', { ctrlKey: true }))).toEqual({ kind: 'send', data: '\x01' })
  })

  it('falls back to the typed character when the key has no scan code', () => {
    const t = buildKeyTable([])
    expect(resolveKey(t, { code: '', key: 't', ctrlKey: true, altKey: false, shiftKey: false })).toEqual({ kind: 'app', action: 'newTab' })
    expect(resolveKey(t, { code: '', key: 'D', ctrlKey: true, altKey: false, shiftKey: true })).toEqual({ kind: 'app', action: 'splitH' })
  })

  it('decodes iTerm2 actions', () => {
    expect(fromITerm(11, '0x1B 0x08')).toEqual({ kind: 'send', data: '\x1b\b' })
    expect(fromITerm(10, '[1;2A')).toEqual({ kind: 'send', data: '\x1b[1;2A' })
    expect(fromITerm(13, '')).toEqual({ kind: 'ignore' })
    expect(fromITerm(999, '')).toBeNull()
  })
})
