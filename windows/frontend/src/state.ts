export type Node = { type: 'pane'; id: string } | { type: 'split'; dir: 'h' | 'v'; a: Node; b: Node }
export interface Tab { id: string; root: Node; active: string }
export interface State { tabs: Tab[]; cur: number }

let seq = 0
export const uid = (p = 'p') => `${p}${Date.now().toString(36)}${(seq++).toString(36)}`

export const panesOf = (n: Node): string[] => (n.type === 'pane' ? [n.id] : [...panesOf(n.a), ...panesOf(n.b)])

export function newTab(s: State, paneId = uid()): State {
  const t: Tab = { id: uid('t'), root: { type: 'pane', id: paneId }, active: paneId }
  return { tabs: [...s.tabs, t], cur: s.tabs.length }
}

const replace = (n: Node, id: string, f: (p: Node) => Node | null): Node | null => {
  if (n.type === 'pane') return n.id === id ? f(n) : n
  const a = replace(n.a, id, f)
  const b = replace(n.b, id, f)
  if (!a) return b
  if (!b) return a
  return { ...n, a, b }
}

export function split(s: State, dir: 'h' | 'v', newId = uid()): State {
  const tabs = s.tabs.map((t, i) =>
    i !== s.cur ? t : { ...t, root: replace(t.root, t.active, (p) => ({ type: 'split', dir, a: p, b: { type: 'pane', id: newId } }))!, active: newId },
  )
  return { ...s, tabs }
}

// Closes a pane; removes the tab when it was the last one.
export function closePane(s: State, paneId: string): State {
  const i = s.tabs.findIndex((t) => panesOf(t.root).includes(paneId))
  if (i < 0) return s
  const t = s.tabs[i]
  const root = replace(t.root, paneId, () => null)
  if (!root) {
    const tabs = s.tabs.filter((_, k) => k !== i)
    return { tabs, cur: Math.max(0, Math.min(s.cur > i ? s.cur - 1 : s.cur, tabs.length - 1)) }
  }
  const ids = panesOf(root)
  const active = ids.includes(t.active) ? t.active : ids[0]
  return { ...s, tabs: s.tabs.map((x, k) => (k === i ? { ...x, root, active } : x)) }
}

export function closeTab(s: State): State {
  const t = s.tabs[s.cur]
  return t ? panesOf(t.root).reduce((st, id) => closePane(st, id), s) : s
}

export const goTab = (s: State, i: number): State => (s.tabs.length ? { ...s, cur: ((i % s.tabs.length) + s.tabs.length) % s.tabs.length } : s)

export function focusNeighbor(s: State, delta: number): State {
  const t = s.tabs[s.cur]
  if (!t) return s
  const ids = panesOf(t.root)
  const next = ids[(ids.indexOf(t.active) + delta + ids.length) % ids.length]
  return { ...s, tabs: s.tabs.map((x, k) => (k === s.cur ? { ...x, active: next } : x)) }
}

export function moveTab(s: State, delta: number): State {
  const j = s.cur + delta
  if (j < 0 || j >= s.tabs.length) return s
  const tabs = [...s.tabs]
  ;[tabs[s.cur], tabs[j]] = [tabs[j], tabs[s.cur]]
  return { tabs, cur: j }
}

export type Action = 'newTab' | 'closePane' | 'closeTab' | 'nextTab' | 'prevTab' | 'splitV' | 'splitH' | 'focusNext' | 'focusPrev' | 'prefs' | 'copy' | 'paste' | 'find' | 'clear' | 'selectAll' | 'fontUp' | 'fontDown' | 'fontReset' | 'scrollHome' | 'scrollEnd' | 'lineUp' | 'lineDown' | 'pageUp' | 'pageDown' | 'moveTabLeft' | 'moveTabRight' | `tab${number}`

export function shortcut(e: { ctrlKey: boolean; shiftKey: boolean; altKey: boolean; key: string }): Action | null {
  const k = e.key.length === 1 ? e.key.toLowerCase() : e.key
  if (e.ctrlKey && e.shiftKey && !e.altKey) {
    const m: Record<string, Action> = { t: 'newTab', w: 'closePane', d: 'splitV', e: 'splitH', c: 'copy', v: 'paste', f: 'find', Tab: 'prevTab' }
    return m[k] ?? null
  }
  if (e.ctrlKey && !e.shiftKey && !e.altKey) {
    if (k === 'Tab') return 'nextTab'
    if (k === ',') return 'prefs'
  }
  if (e.ctrlKey && e.altKey) {
    if (k === 'ArrowRight' || k === 'ArrowDown') return 'focusNext'
    if (k === 'ArrowLeft' || k === 'ArrowUp') return 'focusPrev'
  }
  if (e.altKey && !e.ctrlKey && !e.shiftKey && /^[1-9]$/.test(k)) return `tab${Number(k) - 1}` as Action
  return null
}
