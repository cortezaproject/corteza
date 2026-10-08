import { moduleField, textField } from '../engine'

// Flow 6.15, Progress: how many records a module holds against a fixed
// ceiling, with a warning colour from a number on.

const K = 'project.console.companion.blocks.kinds.Progress'

const number = text => {
  const s = String(text ?? '').trim()
  return s && Number.isFinite(Number(s)) ? Number(s) : null
}

const ceiling = r => number(r.a.max)

// Where the warning starts by default: 80% of the ceiling.
export const warnDefault = max => (max > 0 ? Math.round(max * 0.8 * 100) / 100 : '')

// The warning's number: the one typed, else the default for the ceiling.
const warnAt = r => number(r.a.warn === undefined ? warnDefault(ceiling(r)) : r.a.warn)

export default {
  kind: 'Progress',
  key: '6.15',
  module: 'pick',
  intents: [
    { key: 'allowance', tag: 'common' },
    { key: 'target' },
    { key: 'threshold', seeds: { threshold: true } },
  ],
  switches: [
    { key: 'threshold', on: true },
    { key: 'relative', on: true },
  ],
  deps: ['modules'],
  defaults: r => ({
    title: r.module ? r.t(`${K}.defaultTitle`, { module: r.module.name }) : '',
    max: '100',
  }),
  fields: r => [moduleField(r), textField(r, 'title'), textField(r, 'max')],
  inputs: r => ({
    threshold: {
      key: 'warn',
      type: 'text',
      label: r.t(`${K}.fields.warn.label`),
      value: r.a.warn !== undefined ? String(r.a.warn) : String(warnDefault(ceiling(r))),
      placeholder: r.t(`${K}.fields.warn.placeholder`),
      error: r.problems.find(p => p.key === 'warn')?.text || '',
    },
  }),
  problems: r => {
    const out = []
    const max = ceiling(r)
    const badMax = max === null || max <= 0
    if (badMax) out.push({ key: 'max', step: 3, text: r.t(`${K}.problems.max`) })
    // A warning left to its default follows the ceiling, so only the ceiling is wrong.
    if (r.a.threshold && warnAt(r) === null && !(badMax && r.a.warn === undefined))
      out.push({ key: 'warn', step: 4, text: r.t(`${K}.problems.warn`) })
    return out
  },
  options: r => ({
    value: { default: 0, moduleID: r.module.moduleID, filter: '', field: 'count', operation: '' },
    minValue: { default: 0, moduleID: '', filter: '', field: '', operation: '' },
    maxValue: { default: ceiling(r) ?? 0, moduleID: '', filter: '', field: '', operation: '' },
    display: {
      showValue: true,
      showRelative: !!r.a.relative,
      showProgress: false,
      variant: 'success',
      thresholds:
        r.a.threshold && warnAt(r) !== null ? [{ value: warnAt(r), variant: 'warning' }] : [],
    },
    refreshRate: 0,
    showRefresh: false,
  }),
  summary: r =>
    r.t(`${K}.summary`, {
      module: r.module.name,
      max: ceiling(r) ?? '—',
      warn: r.a.threshold && warnAt(r) !== null ? r.t(`${K}.warnsAt`, { value: warnAt(r) }) : '',
    }),
}
