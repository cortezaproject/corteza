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
  /** File kinds the rule reads; templates only (`.vue`) by default. */
  exts?: string[]
  /** Files the rule does not read, by name. */
  skip?: RegExp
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

/** Offences are attribute values of the template holding every one of these
 *  utility classes. */
export function classToken(...tokens: string[]): Rule['find'] {
  const attr = /\s[:@#\w.-]+="([^"]*)"/g
  return text => {
    const { body, from } = template(text)
    const lines: number[] = []
    for (const m of body.matchAll(attr)) {
      const words = m[1].split(/[\s'`[\]{},:?()]+/)
      if (tokens.every(t => words.includes(t))) lines.push(lineAt(text, from + m.index!))
    }
    return lines
  }
}

/** Offences are class attributes of the template holding a utility class this
 *  pattern matches whole (variants such as `md:` and a leading `!` aside), and
 *  lines of a style block matching `css` or applying such a class. A style line
 *  marked `rtl:ignore` is exempt. */
export function classOrStyle(cls: RegExp, css: RegExp): Rule['find'] {
  const attr = /\s([:@#\w.-]+)="([^"]*)"/g
  const whole = new RegExp(`^!?(?:${cls.source})$`)
  const words = (v: string) => v.split(/[\s'`{},:?()]+/)
  return text => {
    const { body, from } = template(text)
    const lines = new Set<number>()
    for (const m of body.matchAll(attr)) {
      if (!/class|^:?pt$/i.test(m[1])) continue
      if (words(m[2]).some(w => whole.test(w))) lines.add(lineAt(text, from + m.index!))
    }
    for (const block of text.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)) {
      const start = block.index! + block[0].indexOf('>') + 1
      let at = start
      for (const line of block[1].split('\n')) {
        const apply =
          /@apply\s/.test(line) && words(line).some(w => whole.test(w.replace(/;$/, '')))
        if (!line.includes('rtl:ignore') && (css.test(line) || apply)) lines.add(lineAt(text, at))
        at += line.length + 1
      }
    }
    return [...lines].sort((x, y) => x - y)
  }
}

/** Offences are matches of this pattern anywhere in the file, script included. */
export function pattern(re: RegExp): Rule['find'] {
  const global = new RegExp(re.source, re.flags.includes('g') ? re.flags : `${re.flags}g`)
  return text => [...text.matchAll(global)].map(m => lineAt(text, m.index!))
}

export function offences(sources: Source[], rule: Rule): Record<string, number[]> {
  const found: Record<string, number[]> = {}
  const exts = rule.exts ?? ['.vue']
  for (const s of sources) {
    if (!exts.some(e => s.name.endsWith(e))) continue
    if (rule.wrappers?.some(w => s.name === w || s.name.endsWith(`/${w}`))) continue
    if (rule.skip?.test(s.name)) continue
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
