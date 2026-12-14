import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CKeys from './CKeys.vue'
import CKeysText from './CKeysText.vue'
import { keysAsText, parseKeys, splitKeys } from './keys'

const caps = (w: ReturnType<typeof mount>) =>
  w.findAll('kbd').map(k => ({
    text: k.text(),
    symbol: k.find('svg').exists() ? k.find('svg').attributes('data-symbol') : null,
  }))

describe('CKeys', () => {
  it('draws a keycap per key, a named key with its symbol beside its name', () => {
    const w = mount(CKeys, { props: { keys: 'Shift+Enter', mac: false } })
    expect(caps(w)).toEqual([
      { text: 'Shift', symbol: 'shift' },
      { text: 'Enter', symbol: 'enter' },
    ])
  })

  it('draws Esc and Delete as words alone, as their keycaps print them', () => {
    const w = mount(CKeys, { props: { keys: 'Esc+Delete+Backspace', mac: false } })
    expect(caps(w)).toEqual([
      { text: 'Esc', symbol: null },
      { text: 'Delete', symbol: null },
      { text: 'Backspace', symbol: 'backspace' },
    ])
  })

  it('names Ctrl and Alt as a Mac does, with their symbols', () => {
    const w = mount(CKeys, { props: { keys: 'Ctrl+Alt+K', mac: true } })
    expect(caps(w)).toEqual([
      { text: 'Cmd', symbol: 'cmd' },
      { text: 'Option', symbol: 'option' },
      { text: 'K', symbol: null },
    ])
  })

  it('keeps Ctrl a word elsewhere, and a letter as it is', () => {
    const w = mount(CKeys, { props: { keys: 'Ctrl+k', mac: false } })
    expect(caps(w)).toEqual([
      { text: 'Ctrl', symbol: null },
      { text: 'K', symbol: null },
    ])
  })

  it('shows an arrow as its symbol, naming it only for a screen reader', () => {
    const w = mount(CKeys, { props: { keys: '↑', mac: false } })
    const cap = w.find('kbd')
    expect(cap.find('svg').attributes('data-symbol')).toBe('up')
    expect(cap.find('.sr-only').text()).toBe('Up')
  })
})

describe('CKeysText', () => {
  it('draws each bracketed combination as keycaps inside the sentence', () => {
    const w = mount(CKeysText, { props: { text: '[Enter] to save · [Esc] to cancel', mac: false } })
    expect(w.findAll('[data-testid="keys"]')).toHaveLength(2)
    expect(w.text().replace(/\s+/g, ' ')).toBe('Enter to save · Esc to cancel')
  })

  it('keeps the punctuation after a combination on its line', () => {
    const w = mount(CKeysText, { props: { text: 'Opens it with [Ctrl+K].', mac: false } })
    const held = w.find('.whitespace-nowrap')
    expect(held.findAll('kbd')).toHaveLength(2)
    expect(held.element.textContent!.trim()).toMatch(/K\.$/)
  })
})

describe('keys', () => {
  it('splits a combination on its plus signs, a plus key included', () => {
    expect(parseKeys('Ctrl++', false).map(k => k.word)).toEqual(['Ctrl', '+'])
    expect(parseKeys('Shift+?', false).map(k => k.word)).toEqual(['Shift', '?'])
  })

  it('splits a sentence into text and key combinations', () => {
    expect(splitKeys('Press [Tab] to change')).toEqual([
      { text: 'Press ' },
      { keys: 'Tab' },
      { text: ' to change' },
    ])
  })

  it('takes the brackets out for a screen reader', () => {
    expect(keysAsText('Press [Enter] to try again.')).toBe('Press Enter to try again.')
  })
})
