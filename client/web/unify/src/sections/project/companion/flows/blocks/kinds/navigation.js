import { choiceField, textField } from '../engine'
import { isWebAddress } from './iframe'

// Flow 6.14, Navigation: a bar of links to the application's pages, with the
// project's name at its start. Record pages are reached by opening a row, so
// they are never linked.

const K = 'project.console.companion.blocks.kinds.Navigation'

export const ITEM_SETS = ['visible', 'lists', 'picked']

// The pages a bar can link to: every page that is not a record page, in menu
// order.
const linkable = r => r.pages.filter(p => !p.moduleID)

// Whether `p` has pages under it a dropdown would list: @Human lists the
// pages under it that are not record pages.
const hasChildren = (r, p) => r.pages.some(c => c.selfID === p.pageID && !c.moduleID)

const set = r => (ITEM_SETS.includes(r.a.items) ? r.a.items : 'lists')

const picked = r => {
  const chosen = Array.isArray(r.a.pageIDs) ? r.a.pageIDs : []
  return linkable(r).filter(p => chosen.includes(p.pageID))
}

// The pages linked, in menu order. With the dropdown on, a page whose parent
// is linked too is reached through the parent's dropdown instead.
export const linkedPages = r => {
  const pages =
    set(r) === 'visible'
      ? linkable(r).filter(p => p.visible)
      : set(r) === 'lists'
        ? linkable(r).filter(p => p.visible && p.selfID === '0')
        : picked(r)
  if (!r.a.dropdown) return pages
  const ids = new Set(pages.map(p => p.pageID))
  return pages.filter(p => !ids.has(p.selfID))
}

const brand = r => String(r.a.brand ?? '').trim()

const link = r => ({
  label: String(r.a.linkLabel || '').trim(),
  url: String(r.a.linkUrl || '').trim(),
})

const linksOut = r => r.a.intents.includes('external')

// One navigation item, every option written: a page, the brand's text, or an
// address elsewhere.
const item = (type, fields) => ({
  type,
  options: {
    enabled: true,
    textColor: '',
    backgroundColor: '',
    item: {
      label: '',
      url: '',
      target: 'sameTab',
      delimiter: false,
      pageID: '',
      pageLayoutID: '',
      moduleID: '',
      displaySubPages: false,
      align: 'bottom',
      dropdown: { items: [] },
      ...fields,
    },
  },
})

export const navigationItems = r => [
  ...(brand(r) ? [item('text-section', { label: brand(r) })] : []),
  ...linkedPages(r).map(p =>
    item('compose', {
      label: p.title,
      pageID: p.pageID,
      displaySubPages: !!r.a.dropdown && hasChildren(r, p),
    }),
  ),
  ...(linksOut(r) && isWebAddress(link(r).url)
    ? [item('url', { label: link(r).label || link(r).url, url: link(r).url, target: 'newTab' })]
    : []),
]

export default {
  kind: 'Navigation',
  key: '6.14',
  intents: [
    { key: 'menu', tag: 'common' },
    { key: 'group', seeds: { dropdown: true } },
    { key: 'external' },
  ],
  switches: [{ key: 'dropdown', on: false }],
  deps: ['pages'],
  load: ({ project }) => ({ projectName: String(project?.meta?.short || '').trim() }),
  defaults: r => ({ brand: r.live.projectName || '', items: 'lists', pageIDs: [] }),
  fields: r => [
    textField(r, 'brand'),
    choiceField(r, 'items', ITEM_SETS, { value: set(r) }),
    ...(set(r) === 'picked'
      ? [
          {
            key: 'pageIDs',
            type: 'multiselect',
            wide: true,
            label: r.t(`${K}.fields.pageIDs.label`),
            value: picked(r).map(p => p.pageID),
            options: linkable(r).map(p => ({ value: p.pageID, label: p.title })),
            placeholder: r.t(`${K}.fields.pageIDs.placeholder`),
            hint: r.t(`${K}.fields.pageIDs.hint`),
            error: r.problems.find(p => p.key === 'pageIDs')?.text || '',
          },
        ]
      : []),
    ...(linksOut(r) ? [textField(r, 'linkUrl', { wide: true }), textField(r, 'linkLabel')] : []),
  ],
  notes: r => [r.t(`${K}.brandNote`)],
  problems: r => {
    const out = []
    if (!linkedPages(r).length)
      out.push({ key: 'pageIDs', step: 3, text: r.t(`${K}.problems.${set(r)}`) })
    if (linksOut(r) && !isWebAddress(link(r).url))
      out.push({ key: 'linkUrl', step: 3, text: r.t(`${K}.problems.address`) })
    return out
  },
  title: () => '',
  cellTitle: r => brand(r),
  options: r => ({
    display: { appearance: 'tabs', alignment: 'left', justify: 'none' },
    navigationItems: navigationItems(r),
    magnifyOption: '',
  }),
  summary: r => {
    const n = linkedPages(r).length
    return r.t(`${K}.summary`, { count: n, brand: brand(r) || '—' }, n)
  },
}
