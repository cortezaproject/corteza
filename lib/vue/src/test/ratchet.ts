import type { Source } from './dialogFooters'

// A ratchet over the source tree: a rule names something the UI no longer
// builds by hand and the block to use instead. Today's offenders are recorded
// per file in an allowlist that may only shrink — a new offence fails, and so
// does an allowlisted count the file no longer reaches, until it is lowered.

export interface Rule {
  id: string
  /** What is banned, as a reader would name it. */
  what: string
  /** The block or idiom to use instead. */
  use: string
  /** Line numbers of every offence in one source. */
  find: (text: string) => number[]
  /** Files that are the sanctioned wrapper and may use the banned thing. */
  wrappers?: string[]
}

/** Per rule id, per file, the number of offences tolerated. */
export type Allowlist = Record<string, Record<string, number>>

export interface Ratchet {
  /** Offences beyond the allowlist: `file:line, line` with what to use. */
  added: string[]
  /** Allowlisted counts the file no longer reaches: `file: allowed → found`. */
  stale: string[]
}

const lineAt = (text: string, idx: number) => text.slice(0, idx).split('\n').length

// The template block with its comments blanked, offsets preserved so line
// numbers still point into the file.
function template(text: string): { body: string; from: number } {
  const from = text.indexOf('<template')
  const to = text.lastIndexOf('</template>')
  if (from < 0 || to < from) return { body: '', from: 0 }
  const body = text.slice(from, to).replace(/<!--[\s\S]*?-->/g, c => c.replace(/[^\n]/g, ' '))
  return { body, from }
}

/** Offences are opening tags of any of these components in the template. */
export function tag(...names: string[]): Rule['find'] {
  const re = new RegExp(`<(?:${names.join('|')})(?=[\\s/>])`, 'g')
  return text => {
    const { body, from } = template(text)
    return [...body.matchAll(re)].map(m => lineAt(text, from + m.index!))
  }
}

/** Offences are this utility class in any attribute value of the template. */
export function classToken(token: string): Rule['find'] {
  const attr = /\s[:@#\w.-]+="([^"]*)"/g
  return text => {
    const { body, from } = template(text)
    const lines: number[] = []
    for (const m of body.matchAll(attr)) {
      const words = m[1].split(/[\s'`[\]{},:?()]+/)
      if (words.includes(token)) lines.push(lineAt(text, from + m.index!))
    }
    return lines
  }
}

export function offences(sources: Source[], rule: Rule): Record<string, number[]> {
  const found: Record<string, number[]> = {}
  for (const s of sources) {
    if (rule.wrappers?.some(w => s.name === w || s.name.endsWith(`/${w}`))) continue
    const lines = rule.find(s.text)
    if (lines.length) found[s.name] = lines
  }
  return found
}

export function check(sources: Source[], rule: Rule, allow: Allowlist): Ratchet {
  const found = offences(sources, rule)
  const allowed = allow[rule.id] ?? {}
  const added = Object.entries(found)
    .filter(([name, lines]) => lines.length > (allowed[name] ?? 0))
    .map(([name, lines]) => `${name}:${lines.join(', ')} — use ${rule.use}`)
  const stale = Object.entries(allowed)
    .filter(([name, n]) => (found[name]?.length ?? 0) < n)
    .map(([name, n]) => `${name}: allowed ${n} → found ${found[name]?.length ?? 0}; lower it`)
  return { added: added.sort(), stale: stale.sort() }
}
