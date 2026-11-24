import { tabbable } from '../deps'

// Flow 6.21, Tabs: blocks already on the page, grouped into switchable tabs.
// @Human finds a tab's block among the blocks the page's layout places, so the
// wrapped blocks stay on the layout where they are, marked hidden so the page
// draws them only inside the tabs.

const K = 'project.console.companion.blocks.kinds.Tabs'

export const COUNTS = [2, 3, 4]

const nameOf = b => b.title || b.kind

// How many tabs: the number picked, else three, never more than there are
// blocks to put in them.
export const tabCount = r => {
  const most = Math.min(tabbable(r).length, COUNTS[COUNTS.length - 1])
  const n = COUNTS.includes(Number(r.a.count)) ? Number(r.a.count) : 3
  return Math.max(Math.min(n, most), COUNTS[0])
}

// The block of each tab, in tab order: the one picked for it while no
// earlier tab has it, else the first block no earlier tab has.
export const tabBlocks = r => {
  const all = tabbable(r)
  const used = []
  for (let i = 0; i < tabCount(r); i++) {
    const free = all.filter(b => !used.includes(b.blockID))
    const b = free.find(x => x.blockID === String(r.a[`tab${i}`] || '')) || free[0]
    if (!b) break
    used.push(b.blockID)
  }
  return used.map(id => all.find(b => b.blockID === id))
}

// A tab's title: as typed, else its block's title, else its kind.
const tabTitle = (r, i, b) => String(r.a[`title${i}`] ?? '').trim() || nameOf(b)

export const tabList = r =>
  tabBlocks(r).map((b, i) => ({ blockID: b.blockID, title: tabTitle(r, i, b), lazy: !!r.a.lazy }))

export default {
  kind: 'Tabs',
  key: '6.21',
  intents: [
    { key: 'crowded', tag: 'common' },
    { key: 'heavy', seeds: { lazy: true } },
    { key: 'audit' },
  ],
  switches: [
    { key: 'lazy', on: true },
    { key: 'top', on: true },
  ],
  deps: ['tabbable'],
  fields: r => {
    const blocks = tabBlocks(r)
    const all = tabbable(r)
    return [
      {
        key: 'count',
        type: 'select',
        label: r.t(`${K}.fields.count.label`),
        value: tabCount(r),
        options: COUNTS.map(n =>
          n <= all.length
            ? { value: n, label: r.t(`${K}.fields.count.options`, { count: n }) }
            : {
                value: n,
                label: r.t(`${K}.fields.count.tooMany`, { tabs: n, have: all.length }, all.length),
                disabled: true,
              },
        ),
        hint: r.t(`${K}.fields.count.hint`),
      },
      ...blocks.flatMap((b, i) => [
        {
          key: `tab${i}`,
          type: 'select',
          label: r.t(`${K}.fields.tab.label`, { n: i + 1 }),
          value: b.blockID,
          options: all.map(x => {
            const other = blocks.findIndex((y, j) => j !== i && y.blockID === x.blockID)
            const label = r.t(`${K}.blockChoice`, { name: nameOf(x), kind: x.kind })
            return other < 0
              ? { value: x.blockID, label }
              : {
                  value: x.blockID,
                  label: r.t(`${K}.inTab`, { block: label, n: other + 1 }),
                  disabled: true,
                }
          }),
          hint: r.t(`${K}.fields.tab.hint`),
        },
        {
          key: `title${i}`,
          type: 'text',
          label: r.t(`${K}.fields.title.label`, { n: i + 1 }),
          value: r.a[`title${i}`] ?? nameOf(b),
          placeholder: nameOf(b),
          hint: r.t(`${K}.fields.title.hint`),
        },
      ]),
    ]
  },
  notes: r => [r.t(`${K}.hiddenNote`)],
  title: () => '',
  cellTitle: r =>
    tabList(r)
      .map(x => x.title)
      .join(' · '),
  // The wrapped blocks: hidden on the page, drawn only inside the tabs.
  hides: r => tabBlocks(r).map(b => b.blockID),
  options: r => ({
    tabs: tabList(r),
    style: {
      appearance: 'tabs',
      alignment: 'center',
      justify: 'justify',
      orientation: r.a.top ? 'horizontal' : 'vertical',
      position: 'start',
    },
    magnifyOption: '',
  }),
  summary: r => {
    const tabs = tabList(r)
    return r.t(
      `${K}.summary`,
      { count: tabs.length, tabs: tabs.map(x => `“${x.title}”`).join(', ') },
      tabs.length,
    )
  },
}
