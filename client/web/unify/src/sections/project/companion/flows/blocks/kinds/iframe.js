import { fieldChoices, textField } from '../engine'

// Flow 6.12, IFrame: a page of another site shown inside this one, from a
// fixed address or, on a record page, from a field of the record.

const K = 'project.console.companion.blocks.kinds.IFrame'

// The field kinds an address can be read from.
export const ADDRESS_KINDS = ['Url', 'String']

export const isWebAddress = text => {
  try {
    const u = new URL(String(text || '').trim())
    return (u.protocol === 'http:' || u.protocol === 'https:') && !!u.hostname
  } catch {
    return false
  }
}

const src = r => String(r.a.src || '').trim()

export default {
  kind: 'IFrame',
  key: '6.12',
  intents: [
    { key: 'embed', tag: 'common' },
    { key: 'dashboard' },
    { key: 'fromRecord', tag: 'recordContext', seeds: { fromfield: true } },
  ],
  switches: [
    { key: 'fromfield', on: false, recordPageOnly: true },
    { key: 'refresh', on: true },
  ],
  deps: [],
  defaults: () => ({ src: '', title: '', srcField: '' }),
  fields: r => [textField(r, 'src', { wide: true }), textField(r, 'title')],
  notes: r => [r.t(`${K}.framing`)],
  inputs: r => ({
    fromfield: {
      key: 'srcField',
      type: 'select',
      label: r.t(`${K}.fields.srcField.label`),
      value: r.a.srcField,
      options: fieldChoices(r.pageModule, ADDRESS_KINDS),
      placeholder: r.t(`${K}.fields.srcField.placeholder`),
      error: r.problems.find(p => p.key === 'srcField')?.text || '',
    },
  }),
  problems: r => {
    const out = []
    const fromField = r.recordPage && r.a.fromfield
    if (!src(r) && !fromField) out.push({ key: 'src', step: 3, text: r.t(`${K}.problems.src`) })
    else if (src(r) && !isWebAddress(src(r)))
      out.push({ key: 'src', step: 3, text: r.t(`${K}.problems.address`) })
    if (fromField && !fieldChoices(r.pageModule, ADDRESS_KINDS).some(f => f.value === r.a.srcField))
      out.push({
        key: 'srcField',
        step: 4,
        text: fieldChoices(r.pageModule, ADDRESS_KINDS).length
          ? r.t(`${K}.problems.srcField`)
          : r.t(`${K}.problems.noAddressFields`, { module: r.pageModule?.name || '' }),
      })
    return out
  },
  options: r => ({
    src: isWebAddress(src(r)) ? src(r) : '',
    srcField: r.recordPage && r.a.fromfield ? String(r.a.srcField || '') : '',
    refreshRate: 0,
    showRefresh: !!r.a.refresh,
  }),
  summary: r =>
    r.recordPage && r.a.fromfield
      ? r.t(`${K}.summaryField`, { field: r.a.srcField || '—', src: src(r) || '—' })
      : r.t(`${K}.summary`, { src: src(r) || '—' }),
}
