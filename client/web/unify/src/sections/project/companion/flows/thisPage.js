import { resourceKind } from '@planetcrust/human-vue'
import { listAll } from '@/utils/listAll'
import { sortModules } from '../../config/dataLayer'
import {
  BLOCKS,
  blockLabel,
  blockSpec,
  builderEntries,
  isID,
  placedBlocks,
  primaryLayout,
  rowsDeep,
} from '../../config/pages'
import { blockFlowFor, SPECS } from './blocks'

// Flow 6.2, This page: one page designed by chaining the page-block
// companions. Pick the page, the block types it needs (suggested by what kind
// of page it is), then set each one up with its own companion, which puts the
// block on the page and comes back here. A block is only ever written by its
// own companion, so drawing writes nothing: it reports what this run added.

const BASE = 'project.console.companion.thisPage'

// What to start a page with, by its kind (`pageKind`).
export const SUGGESTIONS = {
  list: ['RecordList', 'Metric', 'Chart', 'Navigation'],
  record: ['Record', 'Comment', 'RecordRevisions', 'Automation', 'Tabs'],
  standalone: ['Metric', 'Chart', 'Content', 'Navigation', 'Progress'],
}

// How many suggestions are picked until the picks are changed.
export const DEFAULT_PICKS = 3

export const STEPS = ['page', 'types', 'setup', 'review']

const namespaceOf = project => String(project?.config?.namespaceID || '')

// The kinds with a companion, suggestions for `kind` first, the rest in
// palette order.
export const offeredKinds = kind => {
  const suggested = SUGGESTIONS[kind] || SUGGESTIONS.standalone
  const rest = BLOCKS.map(b => b.kind).filter(k => !suggested.includes(k))
  return [...suggested, ...rest].filter(k => !!blockFlowFor(k))
}

const recordPageOnly = kind => !!SPECS.find(s => s.kind === kind)?.recordPageOnly

// --- live data ---------------------------------------------------------------------

// A page as the flow reads it: what it is, the page it opens from, the module
// it is about and the blocks its primary layout places.
const entryFacts = e => ({
  pageID: String(e.page.pageID),
  title: String(e.page.title || ''),
  kind: e.kind,
  parent: e.parent,
  module: e.module,
  visible: !!e.page.visible,
  placed: e.placed,
})

// The namespace's pages, depth first as the page tree shows them.
export const entriesOf = ({ pages = [], layouts = [], modules = [] }) => {
  const names = Object.fromEntries(
    sortModules(modules).map(m => [String(m.moduleID), String(m.name || m.handle || m.moduleID)]),
  )
  return builderEntries(pages, layouts, names).map(entryFacts)
}

// The draft as it opens: the pages read fresh, the page asked for (else the
// one designed last, else the first), no picks and nothing added yet.
export const seedDraft = (live, { pageID } = {}, previous = {}) => {
  const entries = entriesOf(live)
  const has = id => isID(id) && entries.some(e => e.pageID === String(id))
  const chosen = [pageID, previous.pageID].find(has)
  return {
    pageID: chosen ? String(chosen) : entries[0]?.pageID || '',
    entries,
    picks: null,
    added: [],
  }
}

// --- reading the draft -------------------------------------------------------------

// Every value the steps, the review and the result read, resolved once.
export const resolve = draft => {
  const entries = draft.entries || []
  const page = entries.find(e => e.pageID === draft.pageID) || null
  const kind = page?.kind || 'standalone'
  const suggested = SUGGESTIONS[kind] || SUGGESTIONS.standalone
  const placed = page?.placed || []
  const onPage = new Set(placed.map(b => b.kind))
  const offered = offeredKinds(kind)
  const pickable = k => kind === 'record' || !recordPageOnly(k)
  const picks = Array.isArray(draft.picks)
    ? offered.filter(k => draft.picks.includes(k) && pickable(k))
    : suggested.filter(k => !onPage.has(k) && pickable(k)).slice(0, DEFAULT_PICKS)
  const added = (draft.added || []).filter(a => page && a.pageID === page.pageID)
  const addedOf = k => added.find(a => a.kind === k) || null
  return {
    page,
    kind,
    suggested,
    placed,
    onPage,
    offered,
    pickable,
    picks,
    added: picks.map(addedOf).filter(Boolean),
    left: picks.filter(k => !addedOf(k)),
    addedOf,
  }
}

// What a page is, in a few words: where it opens from or what it is for.
export const pageKindText = (t, page) =>
  page.kind === 'record'
    ? page.parent
      ? t(`${BASE}.page.opensFrom`, { parent: page.parent })
      : t(`${BASE}.page.opensFromRow`)
    : t(`${BASE}.page.${page.kind}`)

// "Metric — “Total Student”": an added kind with the titles of its blocks.
export const addedText = (t, a) => {
  const titles = (a.titles || []).filter(Boolean)
  return titles.length
    ? t(`${BASE}.added.titled`, { kind: a.kind, titles: titles.map(x => `“${x}”`).join(', ') })
    : t(`${BASE}.added.untitled`, { kind: a.kind })
}

// --- edits -------------------------------------------------------------------------

export const choosePage = (draft, pageID) =>
  String(pageID) === draft.pageID ? {} : { pageID: String(pageID), picks: null }

export const togglePick = (draft, kind) => {
  const { picks } = resolve(draft)
  return { picks: picks.includes(kind) ? picks.filter(k => k !== kind) : [...picks, kind] }
}

// The draft once a block companion launched from step 3 has applied: its page
// read again, and the blocks it added remembered by kind with their titles.
// `read(pageID)` gives { page, layouts } as stored now.
export const withAdded = async (draft, { flow, result }, read) => {
  const kind = flow?.blockKind
  if (!kind || !result?.ok) return draft
  const step = (result.applied || []).find(s => s.type === 'block')
  const value = step?.value || {}
  const pageID = String(value.pageID || draft.pageID)
  const ids = (Array.isArray(value.blockIDs) ? value.blockIDs : [value.blockID])
    .filter(isID)
    .map(String)
  if (!ids.length) return draft
  const picks = Array.isArray(draft.picks) ? draft.picks : resolve(draft).picks
  let entries = draft.entries || []
  let titles = []
  try {
    const { page, layouts } = await read(pageID)
    const byID = new Map((page?.blocks || []).map(b => [String(b.blockID), b]))
    titles = ids.map(id => blockLabel(byID.get(id)))
    const placed = placedBlocks(page, primaryLayout(layouts, pageID))
    entries = entries.map(e => (e.pageID === pageID ? { ...e, placed } : e))
  } catch {
    titles = []
  }
  const added = [
    ...(draft.added || []).filter(a => !(a.pageID === pageID && a.kind === kind)),
    { pageID, kind, blockIDs: ids, titles },
  ]
  return { ...draft, picks, entries, added }
}

// --- what the steps show -----------------------------------------------------------

const grid = (t, r) => {
  const lit = r.added.flatMap(a => a.blockIDs)
  const rows = rowsDeep(r.placed)
  return {
    kind: 'blockGrid',
    props: {
      label: t(`${BASE}.visual.label`, { page: r.page?.title || '' }),
      chip: [
        t(`${BASE}.visual.parts`, { count: r.placed.length }, r.placed.length),
        t(`${BASE}.visual.rows`, { count: rows }, rows),
      ].join(' · '),
      placed: r.placed,
      highlight: lit,
    },
  }
}

const pageCards = (t, draft) =>
  (draft.entries || []).map(e => {
    const n = e.placed.length
    return {
      key: e.pageID,
      label: e.title,
      note: [
        pageKindText(t, e),
        e.module ? t(`${BASE}.page.about`, { module: e.module }) : '',
        t(`${BASE}.page.partsSoFar`, { count: n }, n),
      ]
        .filter(Boolean)
        .join(' · '),
      tag: e.visible ? '' : t(`${BASE}.page.hidden`),
      tone: 'neutral',
      on: e.pageID === draft.pageID,
      locked: false,
    }
  })

const typeCards = (t, r) =>
  r.offered.map(k => {
    const here = r.onPage.has(k)
    const pickable = r.pickable(k)
    return {
      key: k,
      label: k,
      note: pickable
        ? t(`project.console.companion.blocks.kinds.${k}.says`)
        : t(`${BASE}.types.recordOnly`),
      tag: here
        ? t(`${BASE}.types.onIt`)
        : r.suggested.includes(k)
          ? t(`${BASE}.types.startHere`)
          : '',
      tone: here ? 'neutral' : 'suggested',
      on: r.picks.includes(k),
      locked: !pickable,
    }
  })

const setupRows = (t, r) =>
  r.picks.map(k => {
    const a = r.addedOf(k)
    if (a)
      return {
        key: k,
        label: k,
        value: addedText(t, a),
        note: t(`${BASE}.setup.addedNote`, { page: r.page.title }),
        ok: true,
        tag: t(`${BASE}.setup.added`),
        toggle: '',
      }
    return {
      key: k,
      label: k,
      value: t(`${BASE}.setup.notSetUp`),
      note: [
        t(`project.console.companion.blocks.kinds.${k}.says`),
        t(`${BASE}.setup.opens`, { kind: k, w: blockSpec(k).w }),
      ].join(' '),
      ok: false,
      tag: '',
      toggle: t(`${BASE}.setup.setUp`),
    }
  })

export const reviewRows = (t, r) => {
  const R = `${BASE}.review`
  const rows = rowsDeep(r.placed)
  return [
    {
      key: 'page',
      label: t(`${R}.page`),
      value: r.page ? `${r.page.title} · ${pageKindText(t, r.page)}` : t(`${R}.values.nothing`),
      step: 1,
    },
    {
      key: 'about',
      label: t(`${R}.about`),
      value: r.page?.module || t(`${R}.values.noModule`),
      step: 1,
    },
    {
      key: 'chosen',
      label: t(`${R}.chosen`),
      value: r.picks.join(' · ') || t(`${R}.values.nothing`),
      step: 2,
    },
    {
      key: 'added',
      label: t(`${R}.added`),
      value: r.added.map(a => addedText(t, a)).join(' · ') || t(`${R}.values.noneYet`),
      step: 3,
    },
    {
      key: 'left',
      label: t(`${R}.left`),
      value:
        r.left.map(k => t(`${R}.values.notPlaced`, { kind: k })).join(' · ') ||
        t(`${R}.values.nothing`),
      step: 3,
    },
    {
      key: 'depth',
      label: t(`${R}.depth`),
      value: t(`${R}.values.rows`, { count: rows }, rows),
      step: 3,
    },
  ]
}

// The gate on drawing: nothing was added in this run.
export const drawProblem = (t, r) => (r.added.length ? '' : t(`${BASE}.review.gate`))

// What the section says once drawn: what was added to the page, and what was
// left off because it was not set up.
export const resultNote = (draft, t) => {
  const r = resolve(draft)
  const n = r.added.length
  const parts = r.added.map(a => addedText(t, a)).join(', ')
  return [
    t(`${BASE}.result`, { page: r.page?.title || '', count: n, parts }, n),
    r.left.length ? t(`${BASE}.resultLeft`, { kinds: r.left.join(', ') }) : '',
  ]
    .filter(Boolean)
    .join(' ')
}

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

// One step as the shell renders it. `ctx` carries the draft, `set` to
// change it, `t`, and `launch(key, extra)` to open another flow that comes
// back here.
export const buildStep = (n, { draft, set, t, launch }) => {
  const step = STEPS[n - 1] || 'review'
  const S = `${BASE}.steps.${step}`
  const r = resolve(draft)
  const title = r.page?.title || ''
  const base = {
    title: t(`${S}.title`, { page: title }),
    blurb: t(`${S}.blurb`, { page: title }),
    why: why(t, step),
    gate: false,
  }

  if (step === 'page')
    return {
      ...base,
      kind: 'cards',
      gate: !r.page,
      gateNote: t(`${BASE}.page.gate`),
      props: { cards: pageCards(t, draft), note: r.page ? '' : t(`${BASE}.page.none`) },
      on: { toggle: id => set(choosePage(draft, id)) },
    }

  if (step === 'types')
    return {
      ...base,
      blurb: t(`${S}.${r.kind === 'record' ? 'blurbRecord' : 'blurb'}`, {
        page: title,
        module: r.page?.module || t(`${BASE}.types.oneRecord`),
      }),
      kind: 'cards',
      gate: !r.picks.length,
      gateNote: t(`${BASE}.types.gate`),
      props: { cards: typeCards(t, r) },
      on: { toggle: k => set(togglePick(draft, k)) },
    }

  if (step === 'setup')
    return {
      ...base,
      blurb: r.picks.length ? base.blurb : t(`${S}.blurbNone`),
      kind: 'checks',
      visual: grid(t, r),
      props: { rows: setupRows(t, r), empty: t(`${BASE}.setup.empty`) },
      on: {
        toggle: k => {
          const f = blockFlowFor(k)
          if (f && r.page && !r.addedOf(k)) launch?.(f.key, { pageID: r.page.pageID })
        },
      },
    }

  const problem = drawProblem(t, r)
  return {
    ...base,
    kind: 'review',
    visual: grid(t, r),
    gate: !!problem,
    gateNote: problem,
    props: {
      rows: reviewRows(t, r),
      empties: ['nothing', 'noneYet', 'noModule'].map(k => t(`${BASE}.review.values.${k}`)),
    },
    on: {},
  }
}

// --- the flow ----------------------------------------------------------------------

const read = (composeAPI, namespaceID) => async pageID => {
  const [page, layouts] = await Promise.all([
    composeAPI.pageRead({ namespaceID, pageID }),
    composeAPI.pageLayoutList({ namespaceID, pageID }).then(res => res?.set || []),
  ])
  return { page, layouts }
}

export default {
  key: '6.2',
  stage: 'build',
  section: 'pages',
  labelKey: `${BASE}.label`,
  icon: resourceKind('compose:page-layout').icon,
  hue: resourceKind('compose:page-layout').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: (draft, { t }) => resultNote(draft, t),

  // Offered on a draft version that has a data namespace.
  available: ({ project, editable }) => !!editable && isID(namespaceOf(project)),

  // Opens on `pageID` when given: the page shown in the builder, or the one
  // 6.1 led to.
  async seed({ project, composeAPI, pageID }, previous) {
    const namespaceID = namespaceOf(project)
    const listed = { namespaceID, limit: 1000 }
    const [pages, layouts, modules] = await Promise.all([
      listAll(composeAPI, 'pageList', listed).then(res => res?.set || []),
      listAll(composeAPI, 'pageLayoutListNamespace', listed).then(res => res?.set || []),
      listAll(composeAPI, 'moduleList', listed).then(res => res?.set || []),
    ])
    return seedDraft({ pages, layouts, modules }, { pageID }, previous)
  },

  build: buildStep,

  // A block companion launched from step 3 has applied.
  resume: (draft, back, { project, composeAPI }) =>
    withAdded(draft, back, read(composeAPI, namespaceOf(project))),

  // Every block was written by its own companion; nothing is left to write.
  applySteps: () => [],

  // The builder shows the page drawn.
  afterApply: (result, ctx, draft) => ctx.showPage?.(draft?.pageID),
}
