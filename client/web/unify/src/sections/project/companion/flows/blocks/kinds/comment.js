import { fieldChoices, moduleField, textField, titleText } from '../engine'

// Flow 6.8, Comment: notes people leave each other, kept as records of a
// module of their own. On a record page a Record field of that module ties
// each note to the record on screen; anywhere else every note is in one
// thread.

const K = 'project.console.companion.blocks.kinds.Comment'

// The field kinds a note's text and heading can be kept in.
export const TEXT_KINDS = ['String']

// The choice of no heading field.
export const NO_FIELD = '-'

const texts = r => fieldChoices(r.module, TEXT_KINDS)
const files = r => fieldChoices(r.module, ['File'])

// The Record fields of the module that point at the page's module.
const references = r =>
  (r.module?.fields || [])
    .filter(f => f.kind === 'Record' && r.pageModule && f.target === r.pageModule.moduleID)
    .map(f => ({ value: f.name, label: f.label }))

const kept = (choices, name) => choices.find(f => f.value === name)?.value || ''

// The content falls back to the module's first text field, the reference to
// its first Record field pointing at the page's module.
const content = r => kept(texts(r), r.a.contentField) || texts(r)[0]?.value || ''
const heading = r =>
  r.a.titleField === NO_FIELD
    ? ''
    : kept(
        texts(r).filter(f => f.value !== content(r)),
        r.a.titleField,
      )
const reference = r =>
  r.recordPage ? kept(references(r), r.a.referenceField) || references(r)[0]?.value || '' : ''
const attachment = r =>
  r.a.attach ? kept(files(r), r.a.attachmentField) || files(r)[0]?.value || '' : ''

export default {
  kind: 'Comment',
  key: '6.8',
  module: 'pick',
  moduleFits: m => m.fields.some(f => TEXT_KINDS.includes(f.kind)),
  prefers: (m, pageModule) =>
    !!pageModule && m.fields.some(f => f.kind === 'Record' && f.target === pageModule.moduleID),
  intents: [
    { key: 'notes', tag: 'common' },
    { key: 'handover' },
    { key: 'decision', tag: 'article12', seeds: { newest: false } },
  ],
  switches: [
    { key: 'newest', on: false },
    { key: 'attach', on: true },
  ],
  deps: ['modules'],
  defaults: r => ({
    title: r.t(`${K}.defaultTitle`),
    attach: files(r).length > 0,
  }),
  fields: r => [
    moduleField(r),
    {
      key: 'contentField',
      type: 'select',
      label: r.t(`${K}.fields.contentField.label`),
      value: content(r),
      options: texts(r),
      placeholder: r.t(`${K}.fields.contentField.placeholder`),
      hint: r.t(`${K}.fields.contentField.hint`),
    },
    {
      key: 'titleField',
      type: 'select',
      label: r.t(`${K}.fields.titleField.label`),
      value: heading(r) || NO_FIELD,
      options: [
        { value: NO_FIELD, label: r.t(`${K}.noHeading`) },
        ...texts(r).filter(f => f.value !== content(r)),
      ],
      hint: r.t(`${K}.fields.titleField.hint`),
    },
    ...(r.recordPage
      ? [
          {
            key: 'referenceField',
            type: 'select',
            label: r.t(`${K}.fields.referenceField.label`),
            value: reference(r),
            options: references(r),
            placeholder: r.t(`${K}.fields.referenceField.placeholder`),
            hint: r.t(`${K}.fields.referenceField.hint`, { module: r.pageModule.name }),
            error: r.problems.find(p => p.key === 'referenceField')?.text || '',
          },
        ]
      : []),
    textField(r, 'title'),
  ],
  notes: r => (r.recordPage ? [] : [r.t(`${K}.oneThread`)]),
  inputs: r => ({
    attach: {
      key: 'attachmentField',
      type: 'select',
      label: r.t(`${K}.fields.attachmentField.label`),
      value: attachment(r),
      options: files(r),
      placeholder: r.t(`${K}.fields.attachmentField.placeholder`),
      error: r.problems.find(p => p.key === 'attachmentField')?.text || '',
    },
  }),
  problems: r => {
    const out = []
    if (r.recordPage && !reference(r))
      out.push({
        key: 'referenceField',
        step: 3,
        text: r.t(`${K}.problems.reference`, {
          module: r.module.name,
          page: r.pageModule.name,
        }),
      })
    if (r.a.attach && !attachment(r))
      out.push({
        key: 'attachmentField',
        step: 4,
        text: r.t(`${K}.problems.attachment`, { module: r.module.name }),
      })
    return out
  },
  options: r => ({
    moduleID: r.module.moduleID,
    filter: '',
    titleField: heading(r),
    contentField: content(r),
    replyField: '',
    referenceField: reference(r),
    sortDirection: r.a.newest ? 'asc' : 'desc',
    refreshRate: 0,
    showRefresh: false,
    magnifyOption: '',
    attachmentField: attachment(r),
    reactionsField: '',
  }),
  summary: r =>
    r.t(r.recordPage ? `${K}.summaryRecord` : `${K}.summary`, {
      module: r.module.name,
      field: texts(r).find(f => f.value === content(r))?.label || '—',
      reference: references(r).find(f => f.value === reference(r))?.label || '—',
      title: titleText(r),
    }),
}
