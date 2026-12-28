import { describe, expect, it } from 'vitest'
import { closePane, closeTab, focusNeighbor, goTab, newTab, panesOf, shortcut, split, type State } from './state'

const empty: State = { tabs: [], cur: 0 }

describe('state', () => {
  it('creates tabs and splits', () => {
    let s = newTab(empty, 'a')
    s = split(s, 'v', 'b')
    expect(panesOf(s.tabs[0].root)).toEqual(['a', 'b'])
    expect(s.tabs[0].active).toBe('b')
  })
  it('collapses a split when a pane closes', () => {
    let s = split(newTab(empty, 'a'), 'h', 'b')
    s = closePane(s, 'b')
    expect(s.tabs[0].root).toEqual({ type: 'pane', id: 'a' })
    expect(s.tabs[0].active).toBe('a')
  })
  it('removes the tab with its last pane', () => {
    let s = newTab(newTab(empty, 'a'), 'b')
    s = closePane(s, 'b')
    expect(s.tabs.length).toBe(1)
    expect(s.cur).toBe(0)
    expect(closePane(s, 'a').tabs.length).toBe(0)
  })
  it('closes a whole tab and cycles', () => {
    let s = split(newTab(newTab(empty, 'a'), 'b'), 'v', 'c')
    s = closeTab(s)
    expect(s.tabs.length).toBe(1)
    expect(goTab(s, -1).cur).toBe(0)
  })
  it('moves focus between panes', () => {
    const s = focusNeighbor(split(newTab(empty, 'a'), 'v', 'b'), 1)
    expect(s.tabs[0].active).toBe('a')
  })
  it('maps shortcuts', () => {
    const k = (key: string, o = {}) => shortcut({ ctrlKey: false, shiftKey: false, altKey: false, key, ...o })
    expect(k('T', { ctrlKey: true, shiftKey: true })).toBe('newTab')
    expect(k('Tab', { ctrlKey: true })).toBe('nextTab')
    expect(k('Tab', { ctrlKey: true, shiftKey: true })).toBe('prevTab')
    expect(k('3', { altKey: true })).toBe('tab2')
    expect(k(',', { ctrlKey: true })).toBe('prefs')
    expect(k('a')).toBeNull()
  })
})
