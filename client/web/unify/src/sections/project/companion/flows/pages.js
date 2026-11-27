import { resourceKind } from '@planetcrust/human-vue'
import { sortModules } from '../../config/dataLayer'
import { isID, isRecordPage, leadingListModuleID, sortPages } from '../../config/pages'
import { listAll } from '@/utils/listAll'

// Flow 6.1, Page map: the application's name and purpose, the Data Layer
// modules people work with, a list page and a record page for each, and the
// page people land on. Applying creates the pages that are not there yet,
// each with its first block placed, and puts the landing page first.

const BASE = 'project.console.companion.pages'

// Where people land: a new dashboard page, the first subject's list page,
// or a new welcome page.
export const LANDINGS = ['dashboard', 'list', 'content']

// The modifier a chart dimension takes to group by a field's own values.
export const CHART_NO_GROUPING = '(no grouping / buckets)'

// Block positions on the 48-column grid, as [x, y, w, h].
export const PLACES = {
  list: [0, 0, 48, 30],
  record: [0, 0, 48, 30],
  summary: [0, 0, 48, 20],
  dashboardList: [0, 20, 48, 30],
  dashboardChart: [0, 20, 24, 30],
  dashboardListBesideChart: [24, 20, 24, 30],
  welcome: [0, 0, 48, 20],
}

const folded = text =>
  String(text || '')
    .trim()
    .toLowerCase()

const sameText = (a, b) => folded(a) === folded(b)

// --- live data ---------------------------------------------------------------------

const firstSelect = module => {
  const f = (module?.fields || []).find(f => !f.isSystem && f.kind === 'Select')
  return f ? { name: f.name, label: String(f.label || f.name) } : null
}

// A page as the flow reads it.
export const pageFacts = p => ({
  pageID: String(p.pageID),
  title: String(p.title || ''),
  selfID: isID(p.selfID) ? String(p.selfID) : '0',
  moduleID: isRecordPage(p) ? String(p.moduleID) : '',
  visible: !!p.visible,
  weight: Number(p.weight) || 0,
  lead: leadingListModuleID(p),
})

// The live data a draft is offered from: the namespace's modules in creation
// order, each with its first Select field, and its pages in menu order.
export const liveOf = ({ modules = [], pages = [] }) => ({
  modules: sortModules(modules).map(m => ({
    moduleID: String(m.moduleID),
    name: String(m.name || m.handle || m.moduleID),
    select: firstSelect(m),
  })),
  pages: sortPages(pages).map(pageFacts),
})

// The draft as it opens: the modules and pages read fresh; the earlier
// name, purpose, ticks, skips and landing kept where the modules still
// exist. `undefined` name or purpose follows the project's.
export const seedDraft = (live, previous = {}, project = {}) => {
  const data = liveOf(live)
  const ids = new Set(data.modules.map(m => m.moduleID))
  const keep = list => (Array.isArray(list) ? list.filter(id => ids.has(id)) : undefined)
  return {
    name: previous.name,
    purpose: previous.purpose,
    picked: keep(previous.picked),
    skip: keep(previous.skip) || [],
    landing: LANDINGS.includes(previous.landing) ? previous.landing : 'dashboard',
    projectName: String(project?.meta?.short || '').trim(),
    projectPurpose: String(project?.meta?.description || '').trim(),
    ...data,
  }
}

// --- reading the draft -------------------------------------------------------------

// A module's list page: a page that is not a record page, leading with a list
// of the module or titled as it.
export const listPageOf = (pages, module) =>
  (pages || []).find(
    p => !p.moduleID && (p.lead === module.moduleID || sameText(p.title, module.name)),
  ) || null

export const recordPageOf = (pages, module) =>
  (pages || []).find(p => p.moduleID === module.moduleID) || null

export const pageTitled = (pages, title) =>
  (pages || []).find(p => !p.moduleID && sameText(p.title, title)) || null

export const titles = (t, name) => ({
  record: module => t(`${BASE}.titles.record`, { module: module.name }),
  list: module => module.name,
  allOf: module => t(`${BASE}.titles.allOf`, { module: module.name }),
  dashboard: t(`${BASE}.titles.dashboard`, { name }),
  welcome: t(`${BASE}.titles.welcome`),
})

// Every value the steps, the review and the apply read, resolved once.
export const resolve = (draft, t) => {
  const modules = draft.modules || []
  const pages = draft.pages || []
  const name = draft.name !== undefined ? String(draft.name).trim() : draft.projectName || ''
  const purpose =
    draft.purpose !== undefined ? String(draft.purpose).trim() : draft.projectPurpose || ''
  const pickedIDs = draft.picked || modules.map(m => m.moduleID)
  const skip = new Set(draft.skip || [])
  const picked = modules.filter(m => pickedIDs.includes(m.moduleID))
  const T = titles(t, name)
  const screens = picked.map(m => ({
    module: m,
    skipped: skip.has(m.moduleID),
    list: listPageOf(pages, m),
    record: recordPageOf(pages, m),
  }))
  const mapped = screens.filter(s => !s.skipped)
  const landing = LANDINGS.includes(draft.landing) ? draft.landing : 'dashboard'
  const first = mapped[0] || null
  const landingTitle =
    landing === 'dashboard' ? T.dashboard : landing === 'content' ? T.welcome : ''
  return {
    name,
    rawName: draft.name !== undefined ? String(draft.name) : draft.projectName || '',
    purpose,
    rawPurpose: draft.purpose !== undefined ? String(draft.purpose) : draft.projectPurpose || '',
    modules,
    pages,
    picked,
    screens,
    mapped,
    landing,
    first,
    landingTitle,
    landingPage: landingTitle ? pageTitled(pages, landingTitle) : null,
    chart: landing === 'dashboard' && first?.module.select ? first.module : null,
    titles: T,
  }
}

// The pages applying creates, in order: a list and a record page for each
// mapped subject that lacks them, then a landing page that is not there yet.
export const createdPages = r => {
  const out = []
  for (const s of r.mapped) {
    if (!s.list) out.push({ kind: 'list', module: s.module, title: r.titles.list(s.module) })
    if (!s.record) out.push({ kind: 'record', module: s.module, title: r.titles.record(s.module) })
  }
  if (r.landingTitle && !r.landingPage)
    out.push({ kind: r.landing, module: null, title: r.landingTitle })
  return out
}

// Why the landing cannot be drawn: `noSubjects` when a dashboard or a list
// page needs a subject with screens and none has; empty when it can.
export const landingProblem = r => (r.landing !== 'content' && !r.mapped.length ? 'noSubjects' : '')

// --- payloads ----------------------------------------------------------------------

const block = (kind, title, xywh, options) => ({ kind, title, xywh: [...xywh], options, style: {} })

const listBlock = (title, moduleID, xywh) =>
  block('RecordList', title, xywh, { moduleID: String(moduleID), fields: [], perPage: 20 })

// A list page: visible and top level, with a RecordList of the module.
export const listPagePayload = ({ namespaceID, module, title, blockTitle }) => ({
  namespaceID: String(namespaceID),
  selfID: '0',
  title,
  visible: true,
  blocks: [listBlock(blockTitle, module.moduleID, PLACES.list)],
})

// A record page: hidden, under its list page, the module set on the page
// and a Record block naming none.
export const recordPagePayload = ({ namespaceID, module, selfID, title, blockTitle }) => ({
  namespaceID: String(namespaceID),
  selfID: isID(selfID) ? String(selfID) : '0',
  moduleID: String(module.moduleID),
  title,
  visible: false,
  blocks: [block('Record', blockTitle, PLACES.record, {})],
})

// A doughnut of a module's records counted by a Select field's values.
export const chartPayload = ({ namespaceID, module, name }) => ({
  namespaceID: String(namespaceID),
  name,
  config: {
    reports: [
      {
        moduleID: String(module.moduleID),
        filter: '',
        dimensions: [{ field: module.select.name, modifier: CHART_NO_GROUPING, conditions: {} }],
        metrics: [{ field: 'count', type: 'doughnut' }],
      },
    ],
  },
})

// A dashboard: a Metric block with a count per subject across the top, and
// under it the first subject's list — beside its chart when there is one.
export const dashboardPayload = ({ namespaceID, title, summary, tiles, list, chart }) => ({
  namespaceID: String(namespaceID),
  selfID: '0',
  title,
  visible: true,
  blocks: [
    block('Metric', summary, PLACES.summary, {
      metrics: tiles.map(tile => ({
        label: tile.label,
        moduleID: String(tile.moduleID),
        metricField: 'count',
        operation: '',
        filter: '',
      })),
    }),
    ...(chart
      ? [
          block('Chart', chart.title, PLACES.dashboardChart, { chartID: String(chart.chartID) }),
          listBlock(list.title, list.moduleID, PLACES.dashboardListBesideChart),
        ]
      : [listBlock(list.title, list.moduleID, PLACES.dashboardList)]),
  ],
})

const escapeHtml = text =>
  String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')

// The welcome text: what the application is for, then the list pages people
// find things on, by name.
export const welcomeBody = ({ intro, listsLead, lists }) =>
  [
    `<p>${escapeHtml(intro)}</p>`,
    lists.length
      ? `<p>${escapeHtml(listsLead)}</p><ul>${lists.map(l => `<li>${escapeHtml(l)}</li>`).join('')}</ul>`
      : '',
  ].join('')

export const welcomePayload = ({ namespaceID, title, blockTitle, body }) => ({
  namespaceID: String(namespaceID),
  selfID: '0',
  title,
  visible: true,
  blocks: [block('Content', blockTitle, PLACES.welcome, { body })],
})

// The top-level pages' order: `landingID` first, then the pages that were
// there in their order, then the ones `made` (IDs, in creation order).
export const landingOrder = (pages, landingID, made = []) => {
  const fresh = made.map(String)
  const top = sortPages(pages)
    .filter(p => !isID(p.selfID))
    .map(p => String(p.pageID))
  const ids = [...top.filter(id => !fresh.includes(id)), ...fresh.filter(id => top.includes(id))]
  const id = String(landingID || '')
  return ids.includes(id) ? [id, ...ids.filter(x => x !== id)] : ids
}

// --- what the steps show -----------------------------------------------------------

// The planned page tree: the landing page, then each mapped subject's list
// with its record page under it, each tagged New, Hidden or Exists.
export const treeRows = (t, r) => {
  const T = `${BASE}.tree`
  const rows = []
  if (r.landingTitle)
    rows.push({
      key: 'landing',
      name: r.landingPage?.title || r.landingTitle,
      tag: t(`${T}.${r.landingPage ? 'exists' : 'new'}`),
      tone: r.landingPage ? 'teal' : 'purple',
      note: t(`${T}.${r.landing === 'dashboard' ? 'dashboardNote' : 'contentNote'}`),
      depth: 0,
      isNew: !r.landingPage,
    })
  r.mapped.forEach((s, i) => {
    const lands = r.landing === 'list' && i === 0
    rows.push({
      key: `list:${s.module.moduleID}`,
      name: s.list?.title || r.titles.list(s.module),
      tag: t(`${T}.${s.list ? 'exists' : 'new'}`),
      tone: s.list ? 'teal' : 'purple',
      note: [t(`${T}.listNote`, { module: s.module.name }), lands ? t(`${T}.landsHere`) : '']
        .filter(Boolean)
        .join(' · '),
      depth: 0,
      isNew: !s.list,
    })
    rows.push({
      key: `record:${s.module.moduleID}`,
      name: s.record?.title || r.titles.record(s.module),
      tag: t(`${T}.${s.record ? 'exists' : 'hidden'}`),
      tone: s.record ? 'teal' : 'neutral',
      note: t(`${T}.recordNote`, { module: s.module.name }),
      depth: 1,
      isNew: !s.record,
    })
  })
  return rows
}

const treeVisual = (t, r) => {
  const rows = treeRows(t, r)
  return {
    kind: 'pageTree',
    props: {
      label: t(`${BASE}.tree.label`, { name: r.name || t(`${BASE}.tree.unnamed`) }),
      chip: [
        t(`${BASE}.tree.pages`, { count: rows.length }, rows.length),
        t(`${BASE}.tree.pairs`, { count: r.mapped.length }, r.mapped.length),
      ].join(' · '),
      rows,
      empty: t(`${BASE}.tree.empty`),
    },
  }
}

const screensRow = (t, s) => {
  const S = `${BASE}.screens`
  const m = s.module.name
  if (s.skipped)
    return {
      key: s.module.moduleID,
      label: m,
      value: t(`${S}.none`),
      note: t(`${S}.noneNote`),
      ok: false,
      toggle: t(`${S}.give`),
    }
  const both = !!s.list && !!s.record
  return {
    key: s.module.moduleID,
    label: m,
    value: t(`${S}.pair`, { module: m }),
    note: both
      ? t(`${S}.bothExist`)
      : s.list
        ? t(`${S}.listExists`, { module: m })
        : s.record
          ? t(`${S}.recordExists`)
          : t(`${S}.pairNote`),
    ok: true,
    tag: s.list || s.record ? t(`${S}.exists`) : '',
    toggle: both ? '' : t(`${S}.leave`),
  }
}

const landingLabel = (t, landing) => t(`${BASE}.landing.options.${landing}`)

export const reviewRows = (t, r) => {
  const R = `${BASE}.review`
  const made = createdPages(r)
  const count = kind => made.filter(p => p.kind === kind).length
  const lists = count('list')
  const records = count('record')
  const landingNew = made.some(p => LANDINGS.includes(p.kind))
  const parts = [
    lists ? t(`${R}.values.lists`, { count: lists }, lists) : '',
    records ? t(`${R}.values.records`, { count: records }, records) : '',
    landingNew ? t(`${R}.values.landingPage`) : '',
  ].filter(Boolean)
  return [
    { key: 'name', label: t(`${R}.name`), value: r.name || t(`${R}.values.unnamed`), step: 1 },
    {
      key: 'purpose',
      label: t(`${R}.purpose`),
      value: r.purpose || t(`${R}.values.notStated`),
      step: 1,
    },
    {
      key: 'subjects',
      label: t(`${R}.subjects`),
      value: r.picked.map(m => m.name).join(' · ') || t(`${R}.values.nothing`),
      step: 2,
    },
    {
      key: 'screens',
      label: t(`${R}.screens`),
      value: made.length
        ? t(`${R}.values.screens`, { count: made.length, parts: parts.join(', ') }, made.length)
        : t(`${R}.values.noScreens`),
      step: 3,
    },
    { key: 'landing', label: t(`${R}.landing`), value: landingLabel(t, r.landing), step: 4 },
  ]
}

// --- edits -------------------------------------------------------------------------

const pickedOf = draft => draft.picked || (draft.modules || []).map(m => m.moduleID)

export const toggleModule = (draft, id) => {
  const picked = pickedOf(draft)
  return { picked: picked.includes(id) ? picked.filter(x => x !== id) : [...picked, id] }
}

export const toggleSkip = (draft, id) => {
  const skip = draft.skip || []
  return { skip: skip.includes(id) ? skip.filter(x => x !== id) : [...skip, id] }
}

// The draft after a partial apply: every page a step created or found joins
// the draft's pages, so the review shows it as there.
export const rebaseDraft = (draft, result) => {
  const found = (result?.applied || [])
    .map(s => s.value)
    .filter(v => v && isID(v.pageID))
    .map(pageFacts)
  if (!found.length) return draft
  const ids = new Set(found.map(p => p.pageID))
  return { ...draft, pages: [...(draft.pages || []).filter(p => !ids.has(p.pageID)), ...found] }
}

// --- steps -------------------------------------------------------------------------

export const STEPS = ['application', 'subjects', 'screens', 'landing', 'review']

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

// One step as the shell renders it. `ctx` carries the draft, `set` to
// change it and `t`.
export const buildStep = (n, { draft, set, t }) => {
  const step = STEPS[n - 1] || 'review'
  const text = key => t(`${BASE}.steps.${step}.${key}`)
  const base = { title: text('title'), blurb: text('blurb'), why: why(t, step), gate: false }
  const r = resolve(draft, t)

  if (step === 'application') {
    const A = `${BASE}.application`
    return {
      ...base,
      kind: 'fields',
      gate: !r.name,
      gateNote: t(`${A}.nameRequired`),
      props: {
        fields: [
          {
            key: 'name',
            type: 'text',
            label: t(`${A}.name.label`),
            value: r.rawName,
            placeholder: t(`${A}.name.placeholder`),
            hint: t(`${A}.name.hint`),
            error: r.name ? '' : t(`${A}.nameRequired`),
          },
          {
            key: 'purpose',
            type: 'textarea',
            wide: true,
            label: t(`${A}.purpose.label`),
            value: r.rawPurpose,
            placeholder: t(`${A}.purpose.placeholder`),
            hint: t(`${A}.purpose.hint`),
          },
        ],
      },
      on: { change: (key, value) => set({ [key]: value ?? '' }) },
    }
  }

  if (step === 'subjects') {
    const S = `${BASE}.subjects`
    const none = !r.modules.length
    return {
      ...base,
      blurb: none ? t(`${S}.noneBlurb`) : base.blurb,
      kind: 'cards',
      visual: treeVisual(t, r),
      gate: none,
      gateNote: t(`${S}.gate`),
      props: {
        cards: r.modules.map(m => ({
          key: m.moduleID,
          label: m.name,
          note: t(`${S}.have`),
          tag: t(`${S}.tag`),
          tone: 'neutral',
          on: r.picked.includes(m),
          locked: false,
        })),
        note: none ? t(`${S}.none`) : '',
      },
      on: { toggle: id => set(toggleModule(draft, id)) },
    }
  }

  if (step === 'screens')
    return {
      ...base,
      kind: 'checks',
      visual: treeVisual(t, r),
      props: {
        rows: r.screens.map(s => screensRow(t, s)),
        empty: t(`${BASE}.screens.empty`),
      },
      on: { toggle: id => set(toggleSkip(draft, id)) },
    }

  if (step === 'landing') {
    const L = `${BASE}.landing`
    const problem = landingProblem(r)
    return {
      ...base,
      kind: 'fields',
      visual: treeVisual(t, r),
      gate: !!problem,
      gateNote: problem ? t(`${L}.problems.${problem}`) : '',
      props: {
        fields: [
          {
            key: 'landing',
            type: 'select',
            label: t(`${L}.label`),
            value: r.landing,
            options: LANDINGS.map(value => ({ value, label: landingLabel(t, value) })),
            hint: t(`${L}.hint`),
            error: problem ? t(`${L}.problems.${problem}`) : '',
          },
        ],
        notes: [t(`${L}.notes.${r.landing}`, { name: r.name, module: r.first?.module.name || '' })],
      },
      on: { change: (key, value) => set({ [key]: value }) },
    }
  }

  return {
    ...base,
    kind: 'review',
    visual: treeVisual(t, r),
    gate: !r.name || !!landingProblem(r),
    gateNote: !r.name
      ? t(`${BASE}.application.nameRequired`)
      : t(`${BASE}.landing.problems.noSubjects`),
    props: {
      rows: reviewRows(t, r),
      empties: ['unnamed', 'notStated', 'nothing', 'noScreens'].map(k =>
        t(`${BASE}.review.values.${k}`),
      ),
    },
    on: {},
  }
}

// --- apply -------------------------------------------------------------------------

const namespaceOf = project => String(project?.config?.namespaceID || '')

const hasNamespace = project => isID(namespaceOf(project))

// Apply steps for the shell to run in order. Each step looks at the pages as
// they are when it runs — read once, then kept up to date with what the
// steps make — and finds a page that is already there rather than making a
// second. Each page step's value is the page it made or found.
export const applySteps = (draft, { project, composeAPI, t }) => {
  const namespaceID = namespaceOf(project)
  const r = resolve(draft, t)
  const A = `${BASE}.apply`
  let fresh = null
  const current = async () => {
    if (!fresh)
      fresh = listAll(composeAPI, 'pageList', { namespaceID, limit: 1000 }).then(res =>
        (res?.set || []).map(p => ({ raw: p, facts: pageFacts(p) })),
      )
    return fresh
  }
  const remember = async page => {
    const list = await current()
    list.push({ raw: page, facts: pageFacts(page) })
    return page
  }
  const find = async match => (await current()).find(p => match(p.facts))?.raw || null
  const made = {}
  const create = async (key, payload) =>
    (made[key] = await remember(await composeAPI.pageCreate(payload)))
  const facts = () => current().then(list => list.map(p => p.facts))

  const steps = []
  for (const s of r.mapped) {
    const m = s.module
    const listKey = `list:${m.moduleID}`
    if (!s.list)
      steps.push({
        type: 'list',
        key: listKey,
        label: t(`${A}.list`, { title: r.titles.list(m) }),
        run: async () =>
          (made[listKey] = await find(p => !!listPageOf([p], m))) ||
          create(
            listKey,
            listPagePayload({
              namespaceID,
              module: m,
              title: r.titles.list(m),
              blockTitle: r.titles.allOf(m),
            }),
          ),
      })
    if (!s.record)
      steps.push({
        type: 'record',
        key: `record:${m.moduleID}`,
        label: t(`${A}.record`, { title: r.titles.record(m) }),
        run: async () => {
          const there = await find(p => p.moduleID === m.moduleID)
          if (there) return there
          const parent = made[listKey] || listPageOf(await facts(), m)
          return create(
            `record:${m.moduleID}`,
            recordPagePayload({
              namespaceID,
              module: m,
              selfID: parent?.pageID,
              title: r.titles.record(m),
              blockTitle: m.name,
            }),
          )
        },
      })
  }

  const landingThere = () => find(p => !p.moduleID && sameText(p.title, r.landingTitle))

  if (r.landing === 'dashboard' && !r.landingPage && r.first) {
    const first = r.first.module
    let chart = null
    if (r.chart) {
      const chartName = t(`${BASE}.titles.chart`, { module: first.name, field: first.select.label })
      steps.push({
        type: 'chart',
        key: 'chart',
        label: t(`${A}.chart`, { name: chartName }),
        run: async () => {
          const { set = [] } =
            (await listAll(composeAPI, 'chartList', { namespaceID, limit: 1000 })) || {}
          chart =
            (set || []).find(c => sameText(c.name, chartName)) ||
            (await composeAPI.chartCreate(
              chartPayload({ namespaceID, module: first, name: chartName }),
            ))
          return chart
        },
      })
    }
    steps.push({
      type: 'landing',
      key: 'landing',
      label: t(`${A}.landing`, { title: r.landingTitle }),
      run: async () =>
        (made.landing = await landingThere()) ||
        create(
          'landing',
          dashboardPayload({
            namespaceID,
            title: r.landingTitle,
            summary: t(`${BASE}.titles.summary`),
            tiles: r.mapped.map(s => ({
              label: t(`${BASE}.titles.total`, { module: s.module.name }),
              moduleID: s.module.moduleID,
            })),
            list: { moduleID: first.moduleID, title: r.titles.allOf(first) },
            chart: chart
              ? {
                  chartID: chart.chartID,
                  title: t(`${BASE}.titles.chart`, {
                    module: first.name,
                    field: first.select.label,
                  }),
                }
              : null,
          }),
        ),
    })
  }

  if (r.landing === 'content' && !r.landingPage)
    steps.push({
      type: 'landing',
      key: 'landing',
      label: t(`${A}.landing`, { title: r.landingTitle }),
      run: async () =>
        (made.landing = await landingThere()) ||
        create(
          'landing',
          welcomePayload({
            namespaceID,
            title: r.landingTitle,
            blockTitle: r.name,
            body: welcomeBody({
              intro: r.purpose || t(`${BASE}.welcome.intro`, { name: r.name }),
              listsLead: t(`${BASE}.welcome.lists`),
              lists: r.mapped.map(s => s.list?.title || r.titles.list(s.module)),
            }),
          }),
        ),
    })

  steps.push({
    type: 'reorder',
    key: 'reorder',
    label: t(`${A}.reorder`),
    run: async () => {
      const pages = await facts()
      const landing =
        r.landing === 'list'
          ? made[`list:${r.first?.module.moduleID}`] ||
            (r.first ? listPageOf(pages, r.first.module) : null)
          : made.landing || r.landingPage || (await landingThere())
      const order = landingOrder(
        pages,
        landing?.pageID,
        Object.values(made).map(p => p.pageID),
      )
      if (order.length) await composeAPI.pageReorder({ namespaceID, selfID: '0', pageIDs: order })
      return { order, landingID: isID(landing?.pageID) ? String(landing.pageID) : '' }
    },
  })

  return steps
}

// The page to design next once applied (`applied`: each step's { type,
// value }): the landing page, else the first page a step made or found.
export const designTarget = (applied = []) => {
  const landing = applied.find(s => s.type === 'reorder')?.value?.landingID
  if (isID(landing)) return String(landing)
  const first = applied.find(s => s.type !== 'reorder' && isID(s.value?.pageID))
  return first ? String(first.value.pageID) : ''
}

export default {
  key: '6.1',
  stage: 'build',
  section: 'pages',
  icon: resourceKind('compose:page').icon,
  hue: resourceKind('compose:page').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: `${BASE}.result`,

  // Offered on a draft version that has a data namespace.
  available: ({ project, editable }) => !!editable && hasNamespace(project),

  async seed({ project, composeAPI }, previous) {
    const namespaceID = namespaceOf(project)
    const [modules, pages] = await Promise.all([
      listAll(composeAPI, 'moduleList', { namespaceID, limit: 1000 }).then(res => res?.set || []),
      listAll(composeAPI, 'pageList', { namespaceID, limit: 1000 }).then(res => res?.set || []),
    ])
    return seedDraft({ modules, pages }, previous, project)
  },

  build: buildStep,

  rebase: (draft, ctx, result) => rebaseDraft(draft, result),

  applySteps,
}
