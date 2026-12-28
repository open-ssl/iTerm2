import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { SearchAddon } from '@xterm/addon-search'
import { Unicode11Addon } from '@xterm/addon-unicode11'
import { WebLinksAddon } from '@xterm/addon-web-links'
import { WebglAddon } from '@xterm/addon-webgl'
import '@xterm/xterm/css/xterm.css'
import { api } from './api'
import type { Profile } from './types'
import { buildKeyTable, resolveKey, type KeyTable } from './keymap'
import { closePane, closeTab, focusNeighbor, goTab, moveTab, newTab, panesOf, shortcut, split, uid, type Action, type Node, type State } from './state'

interface Pane { term: Terminal; fit: FitAddon; search: SearchAddon; el: HTMLElement; done: boolean }

let profiles: Profile[] = []
let state: State = { tabs: [], cur: 0 }
const panes = new Map<string, Pane>()
const ratios = new Map<string, number>()
const $ = (id: string) => document.getElementById(id) as HTMLElement
const profile = () => profiles[0]
let keyTable: KeyTable = buildKeyTable([])
const rebuildKeys = () => { keyTable = buildKeyTable(profile()?.keys) }

// Runs a key binding. Returns true when the key was consumed (the terminal must not see it).
function handleKey(e: KeyboardEvent, paneId?: string): boolean {
  const r = resolveKey(keyTable, e)
  if (!r) return false
  e.preventDefault()
  e.stopPropagation() // the terminal and the window both listen: run a binding once
  if (r.kind === 'app') dispatch(r.action, paneId)
  else if (r.kind === 'send') { const id = paneId ?? state.tabs[state.cur]?.active; if (id) void api.write(id, r.data) }
  return true
}

function theme(p: Profile) {
  const c = p.colors
  const a = c.ansi.length === 16 ? c.ansi : []
  const [black, red, green, yellow, blue, magenta, cyan, white, bBlack, bRed, bGreen, bYellow, bBlue, bMagenta, bCyan, bWhite] = a
  const alpha = p.transparency > 0
  return {
    foreground: c.foreground, background: alpha ? 'transparent' : c.background, cursor: c.cursor || c.foreground,
    selectionBackground: c.selection || undefined, selectionForeground: c.selectedText || undefined,
    cursorAccent: c.cursorText || undefined,
    black, red, green, yellow, blue, magenta, cyan, white, brightBlack: bBlack, brightRed: bRed, brightGreen: bGreen,
    brightYellow: bYellow, brightBlue: bBlue, brightMagenta: bMagenta, brightCyan: bCyan, brightWhite: bWhite,
  }
}

function makePane(id: string): Pane {
  const p = profile()
  const el = document.createElement('div')
  el.className = 'pane'
  const term = new Terminal({
    fontFamily: p.fontFamily, fontSize: p.fontSize, scrollback: p.scrollback || 10000, cursorStyle: p.cursorStyle,
    allowProposedApi: true, allowTransparency: p.transparency > 0, theme: theme(p), cursorBlink: false,
    drawBoldTextInBrightColors: p.brightBold !== false, minimumContrastRatio: p.minContrast ? 1 + p.minContrast * 20 : 1,
  })
  const fit = new FitAddon()
  const search = new SearchAddon()
  term.loadAddon(fit)
  term.loadAddon(search)
  term.loadAddon(new WebLinksAddon())
  term.loadAddon(new Unicode11Addon())
  term.unicode.activeVersion = '11'
  const pane: Pane = { term, fit, search, el, done: false }
  term.attachCustomKeyEventHandler((e) => {
    if (e.type !== 'keydown') return true
    if (pane.done) { dispatch('closePane', id); return false }
    if (handleKey(e, id)) return false
    const a = shortcut(e)
    if (a) { e.preventDefault(); e.stopPropagation(); dispatch(a, id); return false }
    return true
  })
  term.onData((d) => void api.write(id, d))
  term.onResize(({ cols, rows }) => void api.resize(id, cols, rows))
  panes.set(id, pane)
  queueMicrotask(() => {
    term.open(el)
    try { term.loadAddon(new WebglAddon()) } catch { /* canvas fallback */ }
    fit.fit()
    void api.spawn(id, p.id, term.cols, term.rows).catch((e) => term.write(`\r\n[spawn failed: ${e}]\r\n`))
  })
  return pane
}

function renderNode(n: Node): HTMLElement {
  if (n.type === 'pane') {
    const pane = panes.get(n.id) ?? makePane(n.id)
    pane.el.classList.toggle('act', state.tabs[state.cur]?.active === n.id)
    pane.el.onmousedown = () => { state.tabs[state.cur].active = n.id; paint() }
    return pane.el
  }
  const key = panesOf(n.a)[0]
  const r = ratios.get(key) ?? 0.5
  const box = document.createElement('div')
  box.className = `split ${n.dir}`
  const a = renderNode(n.a)
  const b = renderNode(n.b)
  a.style.flex = `${r} 1 0`
  b.style.flex = `${1 - r} 1 0`
  const d = document.createElement('div')
  d.className = 'div'
  d.onmousedown = (ev) => {
    ev.preventDefault()
    const rect = box.getBoundingClientRect()
    const move = (e: MouseEvent) => {
      const v = n.dir === 'v' ? (e.clientX - rect.left) / rect.width : (e.clientY - rect.top) / rect.height
      ratios.set(key, Math.min(0.9, Math.max(0.1, v)))
      paint()
    }
    const up = () => { removeEventListener('mousemove', move); removeEventListener('mouseup', up) }
    addEventListener('mousemove', move)
    addEventListener('mouseup', up)
  }
  box.append(a, d, b)
  return box
}

function paint() {
  const bar = $('tabs')
  bar.replaceChildren()
  state.tabs.forEach((t, i) => {
    const d = document.createElement('div')
    d.className = 'tab' + (i === state.cur ? ' on' : '')
    d.textContent = `${i + 1}  ${profile().name}`
    d.onclick = () => { state = goTab(state, i); paint() }
    const x = document.createElement('span')
    x.className = 'x'
    x.textContent = '×'
    x.onclick = (e) => { e.stopPropagation(); state = goTab(state, i); dispatch('closeTab') }
    d.append(x)
    bar.append(d)
  })
  const add = document.createElement('div')
  add.id = 'add'
  add.textContent = '+'
  add.onclick = () => dispatch('newTab')
  bar.append(add)
  const host = $('panes')
  host.replaceChildren()
  const t = state.tabs[state.cur]
  // Like iTerm2's "Hide tab bar when there is only one tab"; no pane frame when there is only one pane.
  document.body.classList.toggle('single', state.tabs.length <= 1)
  host.classList.toggle('multi', !!t && panesOf(t.root).length > 1)
  if (t) {
    const root = renderNode(t.root)
    root.style.flex = ''
    host.append(root)
  }
  requestAnimationFrame(() => {
    if (!t) return
    for (const id of panesOf(t.root)) panes.get(id)?.fit.fit()
    panes.get(t.active)?.term.focus()
  })
  document.documentElement.style.background = profile().transparency > 0 ? 'transparent' : profile().colors.background
}

function drop(id: string) {
  const p = panes.get(id)
  if (!p) return
  void api.kill(id)
  p.term.dispose()
  panes.delete(id)
}

function dispatch(a: Action, paneId?: string) {
  const cur = state.tabs[state.cur]
  const act = paneId ?? cur?.active
  switch (a) {
    case 'newTab': state = newTab(state); break
    case 'splitV': case 'splitH': if (cur) state = split(state, a === 'splitV' ? 'v' : 'h'); break
    case 'closePane': if (act) { drop(act); state = closePane(state, act) } break
    case 'closeTab': if (cur) { panesOf(cur.root).forEach(drop); state = closeTab(state) } break
    case 'nextTab': state = goTab(state, state.cur + 1); break
    case 'prevTab': state = goTab(state, state.cur - 1); break
    case 'focusNext': state = focusNeighbor(state, 1); break
    case 'focusPrev': state = focusNeighbor(state, -1); break
    case 'prefs': showPrefs(); return
    case 'copy': { const s = act && panes.get(act)?.term.getSelection(); if (s) void navigator.clipboard.writeText(s); else if (act) void api.write(act, '\x03'); return }
    case 'paste': if (act) void navigator.clipboard.readText().then((t) => panes.get(act)?.term.paste(t)); return
    case 'clear': { const t = act && panes.get(act)?.term; if (t) { t.clear(); if (act) void api.write(act, '\x0c') } return }
    case 'selectAll': act && panes.get(act)?.term.selectAll(); return
    case 'fontUp': case 'fontDown': case 'fontReset': {
      const base = profile().fontSize
      panes.forEach((x) => { const cur = x.term.options.fontSize ?? base; x.term.options.fontSize = a === 'fontReset' ? base : Math.max(6, cur + (a === 'fontUp' ? 1 : -1)); x.fit.fit() })
      return
    }
    case 'scrollHome': case 'scrollEnd': case 'lineUp': case 'lineDown': case 'pageUp': case 'pageDown': {
      const t = act && panes.get(act)?.term
      if (!t) return
      if (a === 'scrollHome') t.scrollToTop(); else if (a === 'scrollEnd') t.scrollToBottom()
      else if (a === 'lineUp') t.scrollLines(-1); else if (a === 'lineDown') t.scrollLines(1)
      else if (a === 'pageUp') t.scrollPages(-1); else t.scrollPages(1)
      return
    }
    case 'moveTabLeft': state = moveTab(state, -1); break
    case 'moveTabRight': state = moveTab(state, 1); break
    case 'find': { const q = prompt('Find'); if (q && act) panes.get(act)?.search.findNext(q); return }
    default: if (a.startsWith('tab')) state = goTab(state, Number(a.slice(3)))
  }
  if (!state.tabs.length) { void api.listProfiles().then(() => { state = newTab(state); paint() }); return }
  paint()
}

function showPrefs() {
  const el = $('prefs')
  el.hidden = false
  const p = profile()
  el.innerHTML = `<h3>Preferences</h3>
  <label>Profile <select id="pf">${profiles.map((x, i) => `<option value="${i}">${x.name}</option>`).join('')}</select></label>
  <label>Font family <input id="ff" size="40" value="${p.fontFamily}"></label>
  <label>Font size <input id="fs" type="number" value="${p.fontSize}"></label>
  <label>Shell <select id="sk">${['powershell', 'cmd'].map((k) => `<option ${p.shell.kind === k ? 'selected' : ''}>${k}</option>`).join('')}</select>
</label>
  <label>Import iTerm2 plist (XML, path) <input id="ip" size="50" placeholder="C:\\Users\\me\\iterm2.plist"><button id="imp">Import iTerm2 plist…</button></label>
  <button id="sv">Save</button><button id="cl">Close</button><div id="msg"></div>`
  const g = (i: string) => el.querySelector<HTMLInputElement>('#' + i)!
  g('cl').onclick = () => { el.hidden = true }
  g('sv').onclick = async () => {
    p.fontFamily = g('ff').value
    p.fontSize = Number(g('fs').value) || p.fontSize
    p.shell.kind = g('sk').value as Profile['shell']['kind']
    rebuildKeys()
    await api.saveProfiles(profiles)
    panes.forEach((x) => { x.term.options.fontFamily = p.fontFamily; x.term.options.fontSize = p.fontSize; x.fit.fit() })
    el.hidden = true
  }
  g('imp').onclick = async () => {
    try {
      profiles = await api.importITermPrefs(g('ip').value)
      rebuildKeys()
      g('msg').textContent = `Imported ${profiles.length} profile(s). New tabs use them.`
      panes.forEach((x) => { const q = profile(); x.term.options.theme = theme(q); x.term.options.fontFamily = q.fontFamily; x.term.options.fontSize = q.fontSize })
    } catch (e) { g('msg').textContent = `Import failed: ${e}` }
  }
}

addEventListener('resize', () => { const t = state.tabs[state.cur]; t && panesOf(t.root).forEach((id) => panes.get(id)?.fit.fit()) })
api.onData(({ id, data }) => panes.get(id)?.term.write(data))
api.onExit(({ id }) => {
  const p = panes.get(id)
  if (p) { p.done = true; p.term.write('\r\n[Process completed] press any key to close\r\n') }
})
addEventListener('keydown', (e) => {
  if (handleKey(e)) return
  const a = shortcut(e)
  if (a) { e.preventDefault(); dispatch(a) }
})

void api.listProfiles().then((ps) => { profiles = ps; rebuildKeys(); state = newTab(state); paint() })
