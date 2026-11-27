import { compose } from '@planetcrust/human-js'
import { sortModules } from '../../../config/dataLayer'
import {
  blockSpec,
  isID,
  placedBlocks,
  primaryLayout,
  sortPages,
  visibilityPayload,
} from '../../../config/pages'
import { pageFacts } from '../pages'
import { DEPS } from './deps'
import { listAll } from '@/utils/listAll'

// The page-block companions (flows 6.3 to 6.21): one flow per block kind, made
// by `blockFlow` from that kind's spec. Every flow asks what the block is for,
// checks what it depends on, takes its details and size, its behaviour
// switches, and adds it to the page it was opened for — written into the
// page, then placed on the page's primary layout.
//
// A spec is
//   kind, key            the block kind and the flow number
//   module               'pick' (a module of the namespace, picked on the
//                        details step), 'page' (the record page's own) or none
//   moduleFits(m)        whether a module can be picked; the others are
//                        offered disabled, with `moduleWhy` saying why
//   prefers(m, pageModule) the module picked until one is chosen, when one
//                        fits
//   load(ctx)            what else the flow reads when it opens (agents,
//                        chatbots, charts, automations), kept as `live`
//   recordPageOnly       whether the block only works on a record page
//   intents              [{ key, tag, seeds }] what it can be for; the ticked
//                        ones' `seeds` are the answers they start from
//   switches             [{ key, on, recordPageOnly, offered(r), params(r) }]
//                        behaviour, with defaults; `offered` says when it is
//                        shown, `params` what its label and note name
//   deps                 keys of DEPS it depends on, in order
//   defaults(r)          answers derived from the live data
//   height(r)            the rows it starts with, when its content decides
//   fields(r)            the details step's inputs (FieldsKind entries)
//   inputs(r)            inputs shown under a switch that is on, by switch key
//   problems(r)          [{ key, step, text }] what keeps it from working
//   title(r)             the block's title; else the `title` answer
//   options(r, made)     the block's options; `made` holds what its
//                        dependency steps made, by key
//   summary(r)           the review's "set up with" line
//   placeTop(r)          whether it goes above every other block
//   cellTitle(r)         what the preview names it when it has no title
//   parts(r, made)       [{ title, w, options }] when it is several blocks of
//                        the kind side by side, added and placed together
//   fixedWidth           whether the parts size themselves (no width picker)
//   hides(r)             IDs of the page's blocks it hides, drawn only inside
//                        it; they keep their place but are left out of placing
//   needs(r, change)     { kind, props, on } shown on the dependency step in
//                        place of the checks
//   what(r)              the review's "what it is" line
//
// `r` is the draft resolved: { spec, t, draft, page, recordPage, pageModule,
// module, modules, pages, live, a (the answers, defaults applied), deps,
// title, options, parts, hides, problems, issues, blocked, top }.

export const BASE = 'project.console.companion.blocks'

export const STEPS = ['purpose', 'needs', 'details', 'behaviour', 'review']

export const WIDTHS = [12, 24, 36, 48]
export const HEIGHTS = [20, 30, 40]

const kindKey = (spec, key) => `${BASE}.kinds.${spec.kind}.${key}`

const folded = text =>
  String(text || '')
    .trim()
    .toLowerCase()

export const sameText = (a, b) => folded(a) === folded(b)

export const namespaceOf = project => String(project?.config?.namespaceID || '')

// --- live data ---------------------------------------------------------------------

// A field as the flows read it; `target` is the module a Record field points
// at, `dateOnly` whether a DateTime field holds a date without a time.
const fieldFacts = f => ({
  name: String(f.name),
  label: String(f.label || f.name),
  kind: String(f.kind || ''),
  ...(f.kind === 'Record'
    ? { target: isID(f.options?.moduleID) ? String(f.options.moduleID) : '' }
    : {}),
  ...(f.kind === 'DateTime' ? { dateOnly: !!f.options?.onlyDate } : {}),
  ...(f.kind === 'Select' ? { values: selectValues(f.options?.options) } : {}),
})

// A Select field's values as { value, text }; stored either as strings or as
// objects.
const selectValues = options =>
  (Array.isArray(options) ? options : [])
    .map(o =>
      typeof o === 'string'
        ? { value: o, text: o }
        : { value: String(o?.value ?? ''), text: String(o?.text || o?.value || '') },
    )
    .filter(o => o.value)

// A module as the flows read it: its name, whether its records keep revisions,
// and its own fields.
export const moduleFacts = m => ({
  moduleID: String(m.moduleID),
  name: String(m.name || m.handle || m.moduleID),
  revisions: !!m.config?.recordRevisions?.enabled,
  fields: (m.fields || []).filter(f => !f.isSystem).map(fieldFacts),
})

// A chart as the flows read it: its name and the module its first report reads.
export const chartFacts = c => {
  const moduleID = c.config?.reports?.[0]?.moduleID
  return {
    chartID: String(c.chartID),
    name: String(c.name || c.handle || c.chartID),
    moduleID: isID(moduleID) ? String(moduleID) : '',
  }
}

// The RecordList blocks a page holds, with the module each lists.
const listBlocks = page =>
  (page.blocks || [])
    .filter(b => b.kind === 'RecordList' && isID(b.blockID))
    .map(b => ({
      blockID: String(b.blockID),
      title: String(b.title || ''),
      moduleID: isID(b.options?.moduleID) ? String(b.options.moduleID) : '',
    }))

// The module a block reads: its own, a metric's, else none.
const blockModuleID = b => {
  const id = b.options?.moduleID || b.options?.metrics?.[0]?.moduleID || ''
  return isID(id) ? String(id) : ''
}

// The page's blocks as kind and module, to tell when another of the same is
// added.
const existingBlocks = page =>
  (page.blocks || []).map(b => ({ kind: String(b.kind), moduleID: blockModuleID(b) }))

// The blocks the page's Tabs blocks hold in their tabs.
const tabbedIDs = page =>
  (page.blocks || [])
    .filter(b => b.kind === 'Tabs')
    .flatMap(b => (b.options?.tabs || []).map(x => String(x.blockID || '')))
    .filter(isID)

// The blocks an apply added, as `made` remembers them: one, or a kind's parts.
const madeIDs = made =>
  Array.isArray(made?.blockIDs)
    ? made.blockIDs.map(String)
    : made?.blockID
      ? [String(made.blockID)]
      : []

// The draft as it opens on `page`: what its primary layout places, the
// blocks it holds, the namespace's modules and pages, what else the kind
// reads (`live`), and the answers given earlier for the same page. Blocks an
// earlier apply added but did not get to place are remembered, so applying
// again places them instead of adding others.
export const seedDraft = (
  { page, layouts = [], modules = [], pages = [], live = {} },
  previous,
) => {
  const layout = primaryLayout(layouts, page.pageID)
  const same = !!previous && String(previous.pageID) === String(page.pageID)
  const ids = (page.blocks || []).map(b => String(b.blockID))
  const pending = same ? madeIDs(previous.made).filter(id => ids.includes(id)) : []
  const unplaced = pending.some(id => !(layout?.blocks || []).some(b => String(b.blockID) === id))
  const made = !unplaced
    ? {}
    : Array.isArray(previous.made.blockIDs)
      ? { blockIDs: pending }
      : { blockID: pending[0] }
  return {
    pageID: String(page.pageID),
    page: pageFacts(page),
    layout: layout ? { pageLayoutID: String(layout.pageLayoutID), handle: layout.handle } : null,
    placed: placedBlocks(page, layout),
    lists: listBlocks(page),
    existing: existingBlocks(page),
    tabbed: tabbedIDs(page),
    seen: ids,
    modules: sortModules(modules).map(moduleFacts),
    pages: sortPages(pages).map(pageFacts),
    live,
    answers: same ? { ...(previous.answers || {}) } : {},
    made,
  }
}

// --- reading the draft -------------------------------------------------------------

const defined = o => Object.fromEntries(Object.entries(o || {}).filter(([, v]) => v !== undefined))

export const switchOffered = (s, r) =>
  (!s.recordPageOnly || r.recordPage) && (!s.offered || !!s.offered(r))

// The heights a block can take: the fixed ones, and the one its content
// asks for.
export const heightsOf = r =>
  [...new Set([...HEIGHTS, ...(r.fit ? [r.fit] : [])])].sort((a, b) => a - b)

// Whether the page already has a block of this kind reading the same module;
// a block of a record page's own module may leave its module unnamed.
export const duplicateOf = r =>
  !!r.module &&
  (r.draft.existing || []).some(
    b =>
      b.kind === r.spec.kind &&
      (b.moduleID || (r.spec.module === 'page' ? r.page.moduleID : '')) === r.module.moduleID,
  )

// The issues @Human's own block class finds in `options`; empty when the block
// would render.
export const blockIssues = (kind, options) =>
  compose.PageBlockMaker({ kind, options: JSON.parse(JSON.stringify(options || {})) }).validate()

// Every value the steps, the review and the apply read, resolved once.
export const resolve = (draft, spec, t) => {
  const ans = draft.answers || {}
  const page = draft.page || { title: '' }
  const modules = draft.modules || []
  const recordPage = isID(page.moduleID)
  const pageModule = recordPage ? modules.find(m => m.moduleID === page.moduleID) || null : null
  const lead = page.lead ? modules.find(m => m.moduleID === page.lead) : null
  const fits = m => !!m && (!spec.moduleFits || spec.moduleFits(m))
  const pickable = modules.filter(fits)
  const preferred = spec.prefers ? pickable.find(m => spec.prefers(m, pageModule)) : null
  const module =
    spec.module === 'pick'
      ? pickable.find(m => m.moduleID === ans.moduleID) ||
        preferred ||
        [pageModule, lead].find(fits) ||
        pickable[0] ||
        null
      : pageModule
  const keys = spec.intents.map(i => i.key)
  const intents = Array.isArray(ans.intents)
    ? ans.intents.filter(k => keys.includes(k))
    : [spec.intents[0].key]
  const size = blockSpec(spec.kind)
  const r = {
    spec,
    t,
    draft,
    page,
    recordPage,
    pageModule,
    module,
    modules,
    pages: draft.pages || [],
    live: draft.live || {},
  }
  const switches = spec.switches || []
  const seeds = Object.assign(
    {},
    ...spec.intents.filter(i => intents.includes(i.key)).map(i => i.seeds || {}),
  )
  const off = Object.fromEntries(
    switches.filter(s => !switchOffered(s, r)).map(s => [s.key, false]),
  )
  r.a = {
    ...Object.fromEntries(switches.map(s => [s.key, s.on])),
    ...(spec.defaults?.(r) || {}),
    ...seeds,
    ...defined(ans),
    ...off,
    intents,
    moduleID: module?.moduleID || '',
    w: WIDTHS.includes(Number(ans.w)) ? Number(ans.w) : size.w,
    h: size.h,
    stage: ans.stage || {},
  }
  r.fit = spec.height?.(r) || 0
  r.a.h = heightsOf(r).includes(Number(ans.h)) ? Number(ans.h) : r.fit || size.h
  r.deps = (spec.deps || []).map(key => DEPS[key].check(r, t))
  r.blocked = r.deps.filter(d => d.blocks && !d.ok)
  r.title = spec.title ? spec.title(r) : String(r.a.title || '').trim()
  r.options = r.blocked.length ? {} : spec.options(r, {})
  r.parts = r.blocked.length ? [] : partsOf(r, {})
  r.hides = r.blocked.length ? [] : (spec.hides?.(r) || []).map(String)
  r.problems = r.blocked.length ? [] : spec.problems?.(r) || []
  r.issues = r.blocked.length ? [] : blockIssues(spec.kind, r.options)
  r.top = !!spec.placeTop?.(r)
  r.duplicate = duplicateOf(r)
  return r
}

// The blocks an apply adds: the kind's parts, else the one block.
export const partsOf = (r, made) =>
  r.spec.parts
    ? r.spec.parts(r, made)
    : [{ title: r.title, w: r.a.w, options: r.spec.options(r, made) }]

// What keeps the block from being added: a dependency it cannot do without,
// then what its own answers leave wrong, then what @Human's block class still
// finds. Empty when it can be added.
export const gateOf = (r, step = 0) => {
  if (r.blocked.length) return r.blocked[0].gate || r.blocked[0].value
  const p = r.problems.find(x => !step || x.step === step)
  if (p) return p.text
  if (!step && r.issues.length)
    return r.t(`${BASE}.invalid`, { what: r.issues.map(i => r.t(i.labelKey)).join(', ') })
  return ''
}

// --- placement ---------------------------------------------------------------------

const xywhOf = b => {
  const [x = 0, y = 0, w = 0, h = 0] = (b?.xywh || []).map(n => Number(n) || 0)
  return [x, y, w, h]
}

// How many rows a layout's blocks reach down to.
export const layoutDepth = blocks =>
  (blocks || []).reduce((m, b) => {
    const [, y, , h] = xywhOf(b)
    return Math.max(m, y + h)
  }, 0)

// Where a block w×h goes: the top left when `top`; else beside the blocks of
// the bottom row when it fits there without overlapping anything, else at the
// left of a new row under every block.
export const placement = (blocks, w, h, top) => {
  if (top) return [0, 0, w, h]
  const cells = (blocks || []).map(xywhOf).filter(([, , cw, ch]) => cw && ch)
  if (!cells.length) return [0, 0, w, h]
  const depth = layoutDepth(blocks)
  const rowY = Math.min(...cells.filter(([, y, , ch]) => y + ch === depth).map(([, y]) => y))
  const x = Math.max(...cells.filter(([, y]) => y === rowY).map(([cx, , cw]) => cx + cw))
  const clear = cells.every(
    ([cx, cy, cw, ch]) => cx + cw <= x || cx >= x + w || cy + ch <= rowY || cy >= rowY + h,
  )
  return x + w <= 48 && clear ? [x, rowY, w, h] : [0, depth, w, h]
}

// Where blocks of `sizes` ([w, h] each) go: one block as `placement` puts
// it; several side by side from the left of a new row under every block (or
// at the top), wrapping onto another row when the next does not fit.
export const placeParts = (blocks, sizes, top) => {
  if (sizes.length === 1) return [placement(blocks, sizes[0][0], sizes[0][1], top)]
  let [x, y, rowH] = [0, top ? 0 : layoutDepth(blocks), 0]
  return sizes.map(([w, h]) => {
    if (x && x + w > 48) [x, y, rowH] = [0, y + rowH, 0]
    const spot = [x, y, w, h]
    x += w
    rowH = Math.max(rowH, h)
    return spot
  })
}

// The layout with `entries` ({ blockID, xywh }) placed. At the top, every
// other block moves down by their height, keeping its arrangement.
export const layoutWithBlocks = (layout, entries, top) => {
  const shift = top ? layoutDepth(entries) : 0
  const others = (layout.blocks || []).map(b => {
    if (!shift) return b
    const [x, y, w, h] = xywhOf(b)
    return { ...b, xywh: [x, y + shift, w, h] }
  })
  const added = entries.map(e => ({ blockID: String(e.blockID), xywh: [...e.xywh] }))
  return {
    ...layout,
    namespaceID: String(layout.namespaceID),
    pageID: String(layout.pageID),
    pageLayoutID: String(layout.pageLayoutID),
    blocks: top ? [...added, ...others] : [...others, ...added],
  }
}

// The layout with `blockID` placed at `xywh`.
export const layoutWithBlock = (layout, blockID, xywh, top) =>
  layoutWithBlocks(layout, [{ blockID, xywh }], top)

// The update that adds `blocks` to `page`: the whole page sent back as read,
// with the blocks at the end of its blocks under new IDs, and the blocks of
// `hides` marked hidden.
export const pageWithBlocks = (page, blocks, hides = []) => ({
  ...visibilityPayload(page, page.visible),
  blocks: [
    ...(page.blocks || []).map(b =>
      hides.includes(String(b.blockID)) ? { ...b, meta: { ...(b.meta || {}), hidden: true } } : b,
    ),
    ...blocks.map(({ kind, title, xywh, options }) => ({
      blockID: '0',
      kind,
      title,
      xywh: [...xywh],
      options,
      style: {},
      meta: {},
    })),
  ],
})

// The update that adds `block` to `page`.
export const pageWithBlock = (page, block) => pageWithBlocks(page, [block])

// A block of `kind` titled `title` the page did not have when the flow
// opened — what an earlier, failed apply added.
export const addedEarlier = (blocks, { seen = [], kind, title, blockID = '' }) =>
  (blocks || []).find(b => blockID && String(b.blockID) === String(blockID)) ||
  (blocks || []).find(
    b => !seen.includes(String(b.blockID)) && b.kind === kind && sameText(b.title, title),
  ) ||
  null

// For each of several parts, the block an earlier apply added for it: one of
// `ids` or one the page did not have, of `kind` and titled as the part, each
// block found for one part only; null where none was added.
export const partsAddedEarlier = (blocks, { seen = [], ids = [], kind, parts }) => {
  const taken = new Set()
  return parts.map(p => {
    const b = (blocks || []).find(x => {
      const id = String(x.blockID)
      return (
        !taken.has(id) &&
        (ids.includes(id) || !seen.includes(id)) &&
        x.kind === kind &&
        sameText(x.title, p.title)
      )
    })
    if (b) taken.add(String(b.blockID))
    return b || null
  })
}

// --- what the steps show -----------------------------------------------------------

const widthName = (t, w) => t(`${BASE}.widths.${w}`)

// The page to scale with the block on it, the block lit and the rest muted;
// on the review, named for the page and counted in parts and rows. Blocks it
// hides are left out; several parts are drawn side by side.
export const gridVisual = (r, review = false) => {
  const { t, a } = r
  const kept = (r.draft.placed || []).filter(b => !r.hides.includes(String(b.blockID)))
  const parts = r.parts.length > 1 ? r.parts : [{ title: r.title, w: a.w }]
  const spots =
    parts.length > 1
      ? placeParts(
          r.top ? [] : toLayout(kept),
          parts.map(p => [p.w, a.h]),
          r.top,
        )
      : [r.top ? [0, 0, a.w, a.h] : [0, layoutDepth(toLayout(kept)), a.w, a.h]]
  const shift = r.top ? layoutDepth(spots.map(xywh => ({ xywh }))) : 0
  const placed = kept.map(b => (shift ? { ...b, y: b.y + shift } : b))
  const cells = parts.map((p, i) => {
    const [x, y, w, h] = spots[i]
    return {
      blockID: i ? `new-${i + 1}` : 'new',
      kind: r.spec.kind,
      title: p.title || r.spec.cellTitle?.(r) || '',
      x,
      y,
      w,
      h,
    }
  })
  const all = [...placed, ...cells]
  const rows = layoutDepth(toLayout(all))
  return {
    kind: 'blockGrid',
    props: {
      label: t(`${BASE}.visual.${review ? 'withIt' : 'label'}`, {
        page: r.page.title,
        kind: r.spec.kind,
      }),
      chip: review
        ? [
            t(`${BASE}.visual.parts`, { count: all.length }, all.length),
            t(`${BASE}.visual.rows`, { count: rows }),
          ].join(' · ')
        : [widthName(t, a.w), t(`${BASE}.visual.rows`, { count: a.h })].join(' · '),
      placed: all,
      highlight: cells.length > 1 ? cells.map(c => c.blockID) : 'new',
    },
  }
}

const toLayout = placed => (placed || []).map(b => ({ xywh: [b.x, b.y, b.w, b.h] }))

const TAGS = { common: 'suggested', highRisk: 'red', article12: 'amber' }

const intentCards = r =>
  r.spec.intents.map(i => ({
    key: i.key,
    label: r.t(kindKey(r.spec, `intents.${i.key}.label`)),
    note: r.t(kindKey(r.spec, `intents.${i.key}.note`)),
    tag: i.tag ? r.t(`${BASE}.tags.${i.tag}`) : '',
    tone: TAGS[i.tag] || 'neutral',
    on: r.a.intents.includes(i.key),
    locked: false,
  }))

const D = `${BASE}.deps`

const checkRows = r => {
  const { t } = r
  if (!r.deps.length)
    return [
      {
        key: 'external',
        label: t(`${D}.external.label`),
        value: t(`${D}.external.value`),
        note: t(`${D}.external.note`),
        ok: true,
      },
      {
        key: 'own',
        label: t(`${D}.own.label`),
        value: t(`${D}.own.value`),
        note: t(`${D}.own.note`, { kind: r.spec.kind }),
        ok: true,
      },
    ]
  return r.deps.map(d => ({
    key: d.key,
    label: d.label,
    value: d.ok
      ? d.value
      : d.canCreate
        ? t(`${D}.${d.staged ? 'willCreate' : 'leftForYou'}`, { value: d.value })
        : d.value,
    note: [d.why, d.ok || d.canCreate || !d.where ? '' : t(`${D}.cannotCreate`, { where: d.where })]
      .filter(Boolean)
      .join(' '),
    ok: d.ok || !!d.staged,
    tag: '',
    toggle: d.ok || !d.canCreate ? '' : t(`${D}.${d.staged ? 'dontCreate' : 'create'}`),
  }))
}

const sizeFields = r => {
  const { t, a } = r
  const size = blockSpec(r.spec.kind)
  return [
    ...(r.spec.fixedWidth ? [] : [widthField(r, size)]),
    {
      key: 'h',
      type: 'select',
      label: t(`${BASE}.size.height`),
      value: a.h,
      options: heightsOf(r).map(value => ({
        value,
        label: HEIGHTS.includes(value)
          ? t(`${BASE}.size.heights.${value}`)
          : t(`${BASE}.size.heights.fit`, { h: value }),
      })),
      hint: r.fit
        ? t(`${BASE}.size.heightFitHint`, { kind: r.spec.kind, h: r.fit })
        : t(`${BASE}.size.heightHint`, { kind: r.spec.kind, h: size.h }),
    },
  ]
}

const widthField = ({ t, a, spec }, size) => ({
  key: 'w',
  type: 'select',
  label: t(`${BASE}.size.width`),
  value: a.w,
  options: WIDTHS.map(value => ({ value, label: t(`${BASE}.size.widths.${value}`) })),
  hint: t(`${BASE}.size.widthHint`, { kind: spec.kind, w: size.w }),
})

// The module picker of a block that reads a module of its own choosing; a
// module the kind cannot read is offered disabled, saying why.
export const moduleField = r => ({
  key: 'moduleID',
  type: 'select',
  label: r.t(kindKey(r.spec, 'fields.moduleID.label')),
  value: r.module?.moduleID || '',
  options: r.modules.map(m =>
    !r.spec.moduleFits || r.spec.moduleFits(m)
      ? { value: m.moduleID, label: m.name }
      : {
          value: m.moduleID,
          label: r.t(kindKey(r.spec, 'moduleWhy'), { module: m.name }),
          disabled: true,
        },
  ),
  placeholder: r.t(`${BASE}.fields.noModules`),
  hint: r.t(kindKey(r.spec, 'fields.moduleID.hint')),
  error: r.module ? '' : r.t(`${D}.modules.gate`),
})

// A text input of the kind, its error the first problem it has.
export const textField = (r, key, extra = {}) => ({
  key,
  type: 'text',
  label: r.t(kindKey(r.spec, `fields.${key}.label`)),
  value: r.a[key] ?? '',
  placeholder: r.t(kindKey(r.spec, `fields.${key}.placeholder`)),
  hint: r.t(kindKey(r.spec, `fields.${key}.hint`)),
  error: r.problems.find(p => p.key === key)?.text || '',
  ...extra,
})

// A choice of the kind's own values, labelled from its copy.
export const choiceField = (r, key, values, extra = {}) => ({
  key,
  type: 'select',
  label: r.t(kindKey(r.spec, `fields.${key}.label`)),
  value: r.a[key],
  options: values.map(value => ({
    value,
    label: r.t(kindKey(r.spec, `fields.${key}.options.${value}`)),
  })),
  hint: r.t(kindKey(r.spec, `fields.${key}.hint`)),
  error: r.problems.find(p => p.key === key)?.text || '',
  ...extra,
})

// The block's title as the review names it.
export const titleText = r =>
  r.title ? r.t(`${BASE}.titled`, { title: r.title }) : r.t(`${BASE}.untitled`)

// A pick of `module`'s fields of `kinds` (every kind when empty).
export const fieldChoices = (module, kinds = []) =>
  (module?.fields || [])
    .filter(f => !kinds.length || kinds.includes(f.kind))
    .map(f => ({ value: f.name, label: f.label }))

const switchRows = r => {
  const inputs = r.spec.inputs?.(r) || {}
  return (r.spec.switches || [])
    .filter(s => switchOffered(s, r))
    .map(s => ({
      key: s.key,
      label: r.t(kindKey(r.spec, `switches.${s.key}.label`), s.params?.(r)),
      note: r.t(kindKey(r.spec, `switches.${s.key}.note`), s.params?.(r)),
      tag: s.on ? r.t(`${BASE}.switches.defaultOn`) : '',
      on: !!r.a[s.key],
      input: r.a[s.key] ? inputs[s.key] || null : null,
    }))
}

const intentLabels = r =>
  r.a.intents.map(k => r.t(kindKey(r.spec, `intents.${k}.label`))).join(' · ')

export const reviewRows = r => {
  const { t, a } = r
  const R = `${BASE}.review`
  const missing = r.deps.filter(d => !d.ok)
  const made = missing.filter(d => d.staged)
  const left = missing.filter(d => !d.staged)
  const on = (r.spec.switches || []).filter(s => switchOffered(s, r) && a[s.key])
  return [
    {
      key: 'what',
      label: t(`${R}.what`),
      value: r.spec.what
        ? r.spec.what(r)
        : t(`${R}.values.what`, { kind: r.spec.kind, w: a.w, h: a.h }),
      step: 3,
    },
    { key: 'page', label: t(`${R}.page`), value: r.page.title, step: 1 },
    {
      key: 'intents',
      label: t(`${R}.intents`),
      value: intentLabels(r) || t(`${R}.values.notStated`),
      step: 1,
    },
    {
      key: 'setup',
      label: t(`${R}.setup`),
      value: r.blocked.length ? t(`${R}.values.cannot`) : r.spec.summary(r),
      step: 3,
    },
    {
      key: 'can',
      label: t(`${R}.can`),
      value:
        on.map(s => t(kindKey(r.spec, `switches.${s.key}.label`), s.params?.(r))).join(' · ') ||
        t(`${R}.values.readOnly`),
      step: 4,
    },
    {
      key: 'made',
      label: t(`${R}.made`),
      value: made.length
        ? made.map(d => d.made).join(' · ')
        : missing.length || !r.deps.length
          ? t(`${R}.values.nothing`)
          : t(`${R}.values.allThere`),
      step: 2,
    },
    {
      key: 'outstanding',
      label: t(`${R}.outstanding`),
      value:
        [...r.blocked.filter(d => !d.canCreate), ...left.filter(d => !d.blocks)]
          .map(d => (d.where ? `${d.label} (${d.where})` : d.label))
          .join(' · ') || t(`${R}.values.nothing`),
      step: 2,
    },
  ]
}

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

const answer = (draft, set, changes) => set({ answers: { ...(draft.answers || {}), ...changes } })

const toggled = (list, key) => (list.includes(key) ? list.filter(k => k !== key) : [...list, key])

// One step of `spec`'s flow as the shell renders it.
export const buildStep =
  spec =>
  (n, { draft, set, t }) => {
    const step = STEPS[n - 1] || 'review'
    const r = resolve(draft, spec, t)
    const S = `${BASE}.steps.${step}`
    const base = {
      title: t(`${S}.title`, { page: r.page.title, kind: spec.kind }),
      blurb: t(`${S}.blurb`, { kind: spec.kind, page: r.page.title }),
      why: why(t, step),
      visual: gridVisual(r),
      gate: false,
    }

    if (step === 'purpose')
      return {
        ...base,
        blurb: [t(kindKey(spec, 'says')), t(`${S}.blurb`, { kind: spec.kind })].join(' '),
        kind: 'cards',
        props: { cards: intentCards(r), note: t(kindKey(spec, 'purpose')) },
        on: { toggle: key => answer(draft, set, { intents: toggled(r.a.intents, key) }) },
      }

    if (step === 'needs') {
      const note = gateOf({ ...r, problems: [], issues: [] })
      if (spec.needs)
        return {
          ...base,
          gate: !!note,
          gateNote: note,
          ...spec.needs(r, changes => answer(draft, set, changes)),
        }
      return {
        ...base,
        title: t(`${S}.${r.deps.length ? 'title' : 'titleNone'}`, { page: r.page.title }),
        blurb: t(`${S}.${r.deps.length ? 'blurb' : 'blurbNone'}`),
        kind: 'checks',
        gate: !!note,
        gateNote: note,
        props: { rows: checkRows(r) },
        on: {
          toggle: key => {
            const d = r.deps.find(x => x.key === key)
            if (d?.canCreate) answer(draft, set, { stage: { ...r.a.stage, [key]: !d.staged } })
          },
        },
      }
    }

    if (step === 'details') {
      const note = gateOf(r, 3)
      return {
        ...base,
        kind: 'fields',
        gate: !!note,
        gateNote: note,
        props: {
          fields: [...(r.blocked.length ? [] : spec.fields(r)), ...sizeFields(r)],
          notes: r.blocked.length
            ? [r.blocked[0].value]
            : [
                ...(r.duplicate
                  ? [t(`${BASE}.duplicate`, { kind: spec.kind, module: r.module.name })]
                  : []),
                ...(spec.notes?.(r) || []),
              ],
        },
        on: { change: (key, value) => answer(draft, set, { [key]: value }) },
      }
    }

    if (step === 'behaviour') {
      const note = gateOf(r, 4)
      return {
        ...base,
        kind: 'switches',
        gate: !!note,
        gateNote: note,
        props: { switches: switchRows(r), note: t(`${BASE}.switches.note`) },
        on: {
          toggle: key => answer(draft, set, { [key]: !r.a[key] }),
          change: (key, value) => answer(draft, set, { [key]: value }),
        },
      }
    }

    const note = gateOf(r)
    return {
      ...base,
      visual: gridVisual(r, true),
      kind: 'review',
      gate: !!note,
      gateNote: note,
      props: {
        rows: reviewRows(r),
        empties: ['notStated', 'nothing', 'readOnly', 'cannot'].map(k =>
          t(`${BASE}.review.values.${k}`),
        ),
      },
      on: {},
    }
  }

// --- apply -------------------------------------------------------------------------

// Apply steps for the shell to run in order: what the block depends on and
// is set up with it, then the block written into the page, then placed on
// the page's primary layout. A kind of several parts writes them all in one
// page update and places them in one layout update. The block step first
// looks for the blocks an earlier apply added, and the layout step for the
// blocks already placed, so a retry adds nothing twice.
export const applySteps = spec => (draft, ctx) => {
  const { project, composeAPI, t } = ctx
  const namespaceID = namespaceOf(project)
  const pageID = draft.pageID
  const r = resolve(draft, spec, t)
  const A = `${BASE}.apply`
  const made = {}
  const depSteps = (spec.deps || [])
    .flatMap(key => DEPS[key].steps?.(r, { ...ctx, namespaceID, draft }) || [])
    .map(s => ({ ...s, run: async () => (made[s.key] = await s.run()) }))

  const several = !!spec.parts
  let blockIDs = madeIDs(draft.made)
  const outside = blocks => (blocks || []).filter(b => !r.hides.includes(String(b.blockID)))
  const primary = async () => {
    const { set = [] } = (await composeAPI.pageLayoutList({ namespaceID, pageID })) || {}
    const layout = primaryLayout(set || [], pageID)
    if (!layout) throw new Error(t(`${A}.noLayout`, { page: r.page.title }))
    return layout
  }

  return [
    ...depSteps,
    {
      type: 'block',
      key: 'block',
      label: several
        ? t(
            `${A}.blocks`,
            { kind: spec.kind, page: r.page.title, count: r.parts.length },
            r.parts.length,
          )
        : t(`${A}.block`, { kind: spec.kind, page: r.page.title }),
      run: async () => {
        const page = await composeAPI.pageRead({ namespaceID, pageID })
        const parts = partsOf(r, made)
        const there = several
          ? partsAddedEarlier(page.blocks, {
              seen: draft.seen,
              ids: blockIDs,
              kind: spec.kind,
              parts,
            })
          : [
              addedEarlier(page.blocks, {
                seen: draft.seen,
                kind: spec.kind,
                title: r.title,
                blockID: blockIDs[0] || '',
              }),
            ]
        const done = value => {
          blockIDs = there.map(b => String(b.blockID))
          return several
            ? { pageID, blockIDs, ...value }
            : { pageID, blockID: blockIDs[0], ...value }
        }
        if (there.every(Boolean)) return done({ found: true })
        const missing = parts.filter((p, i) => !there[i])
        const layout = await primary()
        const spots = placeParts(
          outside(layout.blocks),
          missing.map(p => [p.w, r.a.h]),
          r.top,
        )
        const saved = await composeAPI.pageUpdate(
          pageWithBlocks(
            page,
            missing.map((p, i) => ({
              kind: spec.kind,
              title: p.title,
              xywh: spots[i],
              options: p.options,
            })),
            r.hides,
          ),
        )
        const from = (page.blocks || []).length
        const added = (saved?.blocks || []).slice(from, from + missing.length)
        if (
          added.length !== missing.length ||
          added.some(b => !isID(b?.blockID) || b.kind !== spec.kind)
        )
          throw new Error(t(`${A}.noBlockID`))
        let next = 0
        there.forEach((b, i) => {
          if (!b) there[i] = added[next++]
        })
        return done({})
      },
    },
    {
      type: 'layout',
      key: 'layout',
      label: t(`${A}.layout`, { page: r.page.title }),
      run: async () => {
        const layout = await primary()
        const on = new Set((layout.blocks || []).map(b => String(b.blockID)))
        const parts = several ? r.parts : [{ w: r.a.w }]
        const missing = blockIDs
          .map((blockID, i) => ({ blockID, w: parts[i]?.w || r.a.w }))
          .filter(x => !on.has(x.blockID))
        if (!missing.length) return layout
        const spots = placeParts(
          outside(layout.blocks),
          missing.map(x => [x.w, r.a.h]),
          r.top,
        )
        return composeAPI.pageLayoutUpdate(
          layoutWithBlocks(
            layout,
            missing.map((x, i) => ({ blockID: x.blockID, xywh: spots[i] })),
            r.top,
          ),
        )
      },
    },
  ]
}

// The draft after a partial apply: the blocks an apply added are remembered,
// the files it uploaded keep their attachments, and the pages and modules
// its dependency steps made or changed join the draft, so the steps show
// them as there.
export const rebaseDraft = (draft, result) => {
  const next = { ...draft, made: { ...(draft.made || {}) } }
  for (const s of result?.applied || []) {
    const v = s.value
    if (!v) continue
    if (s.type === 'block' && Array.isArray(v.blockIDs)) next.made = { blockIDs: v.blockIDs }
    else if (s.type === 'block' && isID(v.blockID)) next.made.blockID = String(v.blockID)
    if (s.type === 'attachment' && isID(v.attachmentID)) {
      const files = (next.answers?.files || []).map(f =>
        f.key === s.fileKey ? { ...f, attachmentID: String(v.attachmentID) } : f,
      )
      next.answers = { ...(next.answers || {}), files }
    }
    if (s.type === 'page' && isID(v.pageID)) {
      const p = pageFacts(v)
      next.pages = [...(next.pages || []).filter(x => x.pageID !== p.pageID), p]
    }
    if (s.type === 'module' && isID(v.moduleID)) {
      const m = moduleFacts(v)
      next.modules = (next.modules || []).map(x => (x.moduleID === m.moduleID ? m : x))
    }
    if (s.type === 'chart' && isID(v.chartID)) {
      const c = chartFacts(v)
      const charts = (next.live?.charts || []).filter(x => x.chartID !== c.chartID)
      next.live = { ...(next.live || {}), charts: [...charts, c] }
    }
  }
  return next
}

// What the section says once the block is on: "<kind> added to <page>", and
// what was set up with it.
export const resultNote = (spec, draft, t) => {
  const r = resolve(draft, spec, t)
  const made = r.deps.filter(d => !d.ok && d.staged).map(d => d.made)
  return made.length
    ? t(`${BASE}.resultMade`, { kind: spec.kind, page: r.page.title, made: made.join(', ') })
    : t(`${BASE}.result`, { kind: spec.kind, page: r.page.title })
}

// The flow for one block kind.
export const blockFlow = spec => ({
  key: spec.key,
  stage: 'build',
  section: 'pages',
  label: spec.kind,
  labelKey: `project.console.blockKinds.${spec.kind}`,
  blockKind: spec.kind,
  icon: blockSpec(spec.kind).icon,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: (draft, { t }) => resultNote(spec, draft, t),

  // Offered on a draft version that has a data namespace, for a page of it.
  available: ({ project, editable }) => !!editable && isID(namespaceOf(project)),

  // Opens on `pageID`, the page picked in the Page builder.
  async seed(ctx, previous) {
    const { project, composeAPI, pageID } = ctx
    const namespaceID = namespaceOf(project)
    const id = String(pageID || previous?.pageID || '')
    const [page, layouts, modules, pages, live] = await Promise.all([
      composeAPI.pageRead({ namespaceID, pageID: id }),
      composeAPI.pageLayoutList({ namespaceID, pageID: id }).then(res => res?.set || []),
      listAll(composeAPI, 'moduleList', { namespaceID, limit: 1000 }).then(res => res?.set || []),
      listAll(composeAPI, 'pageList', { namespaceID, limit: 1000 }).then(res => res?.set || []),
      spec.load ? spec.load({ ...ctx, namespaceID }) : {},
    ])
    return seedDraft({ page, layouts, modules, pages, live }, previous)
  },

  build: buildStep(spec),

  rebase: (draft, ctx, result) => rebaseDraft(draft, result),

  applySteps: applySteps(spec),
})
