import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'

// The one dialog footer, read off the source: every action in a Dialog's own
// #footer (or CDialog's) is a small button, no Dialog overrides the footer's padding (the
// theme's .p-dialog-footer rule owns it), and every confirm prompt asks for
// small accept and reject buttons. Shared by the lib/vue and unify sweeps.

export interface Source {
  name: string
  text: string
}

export interface Violation {
  name: string
  line: number
  what: string
}

const ACTIONS = /<(Button|SplitButton|CInputDelete)\b((?:[^>"']|"[^"]*"|'[^']*')*?)\/?>/g
const TAG = /<!--[\s\S]*?-->|<(\/?)([A-Za-z][\w.-]*)((?:[^>"']|"[^"]*"|'[^']*')*?)(\/?)>/g
const VOID = new Set(['input', 'br', 'img', 'hr', 'meta', 'link', 'col', 'area', 'source', 'wbr'])

export function sources(root: string, exts: string[]): Source[] {
  const walk = (dir: string): string[] =>
    readdirSync(dir).flatMap(entry => {
      const path = join(dir, entry)
      if (entry === 'node_modules') return []
      if (statSync(path).isDirectory()) return walk(path)
      return exts.some(e => path.endsWith(e)) && !/\.test\.[jt]s$/.test(path) ? [path] : []
    })

  return walk(root).map(path => ({ name: relative(root, path), text: readFileSync(path, 'utf8') }))
}

const lineAt = (text: string, idx: number) => text.slice(0, idx).split('\n').length

interface Open {
  name: string
  attrs: string
  start: number
}

// Every <Dialog> or <CDialog> element with the body of its own #footer slot, if it has one.
// A #footer nested deeper (a Card's, a DataTable's) belongs to that component.
export function dialogs(text: string) {
  const from = text.indexOf('<template')
  const to = text.lastIndexOf('</template>')
  const found: { attrs: string; start: number; footer?: { body: string; start: number } }[] = []
  if (from < 0) return found

  const stack: (Open & { entry?: (typeof found)[number]; footerOf?: (typeof found)[number] })[] = []
  TAG.lastIndex = from

  for (let m = TAG.exec(text); m && m.index < to; m = TAG.exec(text)) {
    if (m[0].startsWith('<!--')) continue
    const [, close, name, attrs, selfClosing] = m

    if (close) {
      while (stack.length) {
        const top = stack.pop()!
        if (top.footerOf)
          top.footerOf.footer = { body: text.slice(top.start, m.index), start: top.start }
        if (top.name === name) break
      }
      continue
    }

    const entry = name === 'Dialog' || name === 'CDialog' ? { attrs, start: m.index } : undefined
    if (entry) found.push(entry)
    if (selfClosing || VOID.has(name.toLowerCase())) continue

    const owner = [...stack].reverse().find(t => t.name !== 'template')
    const footerOf =
      name === 'template' && /#footer\b/.test(attrs) && owner?.entry ? owner.entry : undefined
    stack.push({ name, attrs, start: m.index + m[0].length, entry, footerOf })
  }

  return found
}

export function footerViolations(src: Source): Violation[] {
  const out: Violation[] = []

  for (const d of dialogs(src.text)) {
    if (/\bfooter\s*:/.test(d.attrs) || /\bpt:footer\b/.test(d.attrs)) {
      out.push({
        name: src.name,
        line: lineAt(src.text, d.start),
        what: 'Dialog overrides its footer padding',
      })
    }
    if (!d.footer) continue

    for (const a of d.footer.body.matchAll(ACTIONS)) {
      if (!/(^|\s)size="small"/.test(a[2])) {
        const line = lineAt(src.text, d.footer.start + a.index!)
        out.push({ name: src.name, line, what: `<${a[1]}> in a dialog footer is not size="small"` })
      }
    }
  }

  return out
}

// The object literal opening at `open`, braces balanced.
function literalAt(text: string, open: number) {
  let depth = 0
  for (let i = open; i < text.length; i++) {
    if (text[i] === '{') depth++
    else if (text[i] === '}' && --depth === 0) return text.slice(open, i + 1)
  }
  return text.slice(open)
}

export function confirmViolations(src: Source): Violation[] {
  const out: Violation[] = []

  for (const m of src.text.matchAll(/\bconfirm\.require\(\s*\{/g)) {
    const call = literalAt(src.text, m.index! + m[0].length - 1)
    for (const key of ['acceptProps', 'rejectProps']) {
      const at = call.search(new RegExp(`\\b${key}\\s*:\\s*\\{`))
      const props = at < 0 ? '' : literalAt(call, call.indexOf('{', at))
      if (!/\bsize\s*:\s*'small'/.test(props)) {
        out.push({
          name: src.name,
          line: lineAt(src.text, m.index!),
          what: `confirm ${key} is not size: 'small'`,
        })
      }
    }
  }

  return out
}

export const describeViolation = (v: Violation) => `${v.name}:${v.line} — ${v.what}`
