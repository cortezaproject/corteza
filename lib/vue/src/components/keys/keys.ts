// Keyboard keys as hints name them: "Ctrl+Enter" is one combination, and a
// sentence writes each combination in square brackets, "[Enter] to save".

export type KeySymbol =
  | 'enter'
  | 'esc'
  | 'tab'
  | 'shift'
  | 'backspace'
  | 'delete'
  | 'cmd'
  | 'option'
  | 'up'
  | 'down'
  | 'left'
  | 'right'

interface KeyDef {
  /** Locale key under general.keys, and the English word when it is missing. */
  name: string
  word: string
  symbol?: KeySymbol
  /** An arrow shows its symbol alone; the word is for screen readers. */
  symbolOnly?: boolean
  /** What a Mac keyboard calls the key. */
  mac?: { name: string; word: string; symbol: KeySymbol }
}

const KEYS: Record<string, KeyDef> = {
  enter: { name: 'enter', word: 'Enter', symbol: 'enter' },
  return: { name: 'enter', word: 'Enter', symbol: 'enter' },
  esc: { name: 'esc', word: 'Esc', symbol: 'esc' },
  escape: { name: 'esc', word: 'Esc', symbol: 'esc' },
  tab: { name: 'tab', word: 'Tab', symbol: 'tab' },
  shift: { name: 'shift', word: 'Shift', symbol: 'shift' },
  backspace: { name: 'backspace', word: 'Backspace', symbol: 'backspace' },
  delete: { name: 'delete', word: 'Delete', symbol: 'delete' },
  space: { name: 'space', word: 'Space' },
  ctrl: { name: 'ctrl', word: 'Ctrl', mac: { name: 'cmd', word: 'Cmd', symbol: 'cmd' } },
  alt: { name: 'alt', word: 'Alt', mac: { name: 'option', word: 'Option', symbol: 'option' } },
  up: { name: 'up', word: 'Up', symbol: 'up', symbolOnly: true },
  down: { name: 'down', word: 'Down', symbol: 'down', symbolOnly: true },
  left: { name: 'left', word: 'Left', symbol: 'left', symbolOnly: true },
  right: { name: 'right', word: 'Right', symbol: 'right', symbolOnly: true },
  '↑': { name: 'up', word: 'Up', symbol: 'up', symbolOnly: true },
  '↓': { name: 'down', word: 'Down', symbol: 'down', symbolOnly: true },
  '←': { name: 'left', word: 'Left', symbol: 'left', symbolOnly: true },
  '→': { name: 'right', word: 'Right', symbol: 'right', symbolOnly: true },
}

/** One key as drawn: the locale key of its name, its English word, its symbol. */
export interface Key {
  name?: string
  word: string
  symbol?: KeySymbol
  symbolOnly?: boolean
}

/** The keys of one combination, "Ctrl+Shift+Z", as a keyboard of this kind shows them. */
export function parseKeys(combo: string, mac: boolean): Key[] {
  return combo
    .split(/\+(?!$)/)
    .map(k => k.trim())
    .filter(Boolean)
    .map(k => {
      const def = KEYS[k.toLowerCase()]
      if (!def) return { word: k.length === 1 ? k.toUpperCase() : k }
      if (mac && def.mac) return { ...def.mac }
      return { name: def.name, word: def.word, symbol: def.symbol, symbolOnly: def.symbolOnly }
    })
}

/** A sentence split into its text and its bracketed key combinations. */
export function splitKeys(text: string): { text?: string; keys?: string }[] {
  return text
    .split(/(\[[^\]\n]+\])/)
    .filter(Boolean)
    .map(part => (/^\[[^\]\n]+\]$/.test(part) ? { keys: part.slice(1, -1) } : { text: part }))
}

/** A sentence with its key brackets taken out, for a screen reader or a title. */
export const keysAsText = (text: string) => text.replace(/\[([^\]\n]+)\]/g, '$1')

/** Whether this browser runs on a Mac keyboard: Cmd and Option, not Ctrl and Alt. */
export const isMac = () =>
  typeof navigator !== 'undefined' && /mac|iphone|ipad/i.test(navigator.platform || '')
