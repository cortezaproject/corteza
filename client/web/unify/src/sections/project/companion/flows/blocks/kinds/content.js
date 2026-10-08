import { textField, titleText } from '../engine'

// Flow 6.9, Content: a panel of text written here, as paragraphs or as a list.

const K = 'project.console.companion.blocks.kinds.Content'

const escapeHtml = text =>
  String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')

export const lines = text =>
  String(text || '')
    .split('\n')
    .map(l => l.trim())
    .filter(Boolean)

// The panel's HTML: one list item per line as a list, else one paragraph per
// line; empty when nothing is written.
export const contentBody = (text, bullets) => {
  const ls = lines(text).map(escapeHtml)
  if (!ls.length) return ''
  return bullets
    ? `<ul>${ls.map(l => `<li>${l}</li>`).join('')}</ul>`
    : ls.map(l => `<p>${l}</p>`).join('')
}

export default {
  kind: 'Content',
  key: '6.9',
  intents: [
    { key: 'explain', tag: 'common' },
    { key: 'rule' },
    { key: 'divide', seeds: { bullets: false } },
  ],
  switches: [
    { key: 'bullets', on: true },
    { key: 'top', on: true },
  ],
  deps: [],
  defaults: () => ({ title: '', body: '' }),
  fields: r => [textField(r, 'title'), textField(r, 'body', { type: 'textarea', wide: true })],
  problems: r =>
    lines(r.a.body).length ? [] : [{ key: 'body', step: 3, text: r.t(`${K}.problems.body`) }],
  options: r => ({ body: contentBody(r.a.body, r.a.bullets) }),
  summary: r => {
    const n = lines(r.a.body).length
    return r.t(`${K}.summary`, { title: titleText(r), count: n }, n)
  },
  placeTop: r => !!r.a.top,
}
