import { check, drive } from '../../drive.mjs'
import { fileURLToPath } from 'node:url'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  api,
  applied,
  forceNext,
  gone,
  holds,
  next,
  pick,
  step,
  still,
  throwawayProject,
  companionAt,
} from './_shared.mjs'

// The second batch of page-block companions (flows 6.3 to 6.8, 6.11, 6.14),
// end to end on a throwaway draft project made through the API. First with
// only a number module and one page, where every kind is held at its
// dependency step; then with modules of every field kind the kinds read,
// records, pages, an active and a switched-off agent, a chatbot and a TAQ
// with a manual trigger. Each block is added through the Page builder's
// palette, read back over the API, and drawn in the namespace's runtime.
const SP = fileURLToPath(new URL('../../.state/console-checks', import.meta.url))
const SHOTS = `${SP}/blocks2/shots`
const STATE = `${SP}/blocks2/blocks2.state.json`
const NAME = `Blocks two ${Date.now().toString(36)}`
mkdirSync(SHOTS, { recursive: true })

const tid = id => `[data-test-id="${id}"]`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const safeState = () => {
  try {
    return JSON.parse(readFileSync(STATE, 'utf8'))
  } catch {
    return {}
  }
}
const state = () => safeState()
const save = patch => writeFileSync(STATE, JSON.stringify({ ...safeState(), ...patch }))
const url = (pageID = '') =>
  `/projects/${state().projectID}/build/pages${pageID ? `?page=${pageID}` : ''}`
const title = page => text(page, tid('companion-title'))
const hint = page => text(page, tid('companion-hint'))
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const ns = () => state().namespaceID
const numeric = id => /^[1-9]\d*$/.test(String(id || ''))
const canon = v =>
  JSON.stringify(v, (k, x) =>
    x && typeof x === 'object' && !Array.isArray(x)
      ? Object.fromEntries(
          Object.keys(x)
            .sort()
            .map(key => [key, x[key]]),
        )
      : x,
  )
const pageNow = id => api('GET', `/compose/namespace/${ns()}/page/${id}`)
const primaryOf = id =>
  (api('GET', `/compose/namespace/${ns()}/page-layout?limit=500`).set || []).find(
    l => String(l.pageID) === String(id) && l.handle === 'primary',
  )
const field = key => tid(`companion-field-${key}`)
const select = key => `${field(key)} ${tid('companion-field-select')}`
const fill = (page, key, value) =>
  page.raw
    .locator(`${field(key)} input`)
    .first()
    .fill(value)
const sw = key => tid(`companion-switch-${key}`)
const switchOn = async (page, key) =>
  (await page.raw.locator(sw(key)).getAttribute('data-state')) === 'on'
const flip = async (page, key) => {
  const was = await switchOn(page, key)
  await page.raw.locator(`${sw(key)} ${tid('companion-switch-toggle')}`).click()
  await holds(
    page,
    ([s, w]) => document.querySelector(s)?.getAttribute('data-state') === (w ? 'off' : 'on'),
    [sw(key), was],
  )
}
const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)
const checkValue = (page, key) =>
  text(page, `${tid(`companion-check-${key}`)} ${tid('companion-check-value')}`)
const shown = (page, sel) =>
  page.raw.evaluate(s => document.querySelector(s)?.textContent?.trim() || '', sel)

// The options a select offers, each with whether it can be picked; the
// overlay is closed again.
async function optionsOf(page, sel) {
  await page.click(sel, { until: '.p-select-option' })
  const opts = await page.raw.evaluate(() =>
    [...document.querySelectorAll('.p-select-option')].map(o => [
      o.textContent.trim(),
      o.getAttribute('data-p-disabled') === 'true' || o.getAttribute('aria-disabled') === 'true',
    ]),
  )
  await page.raw.keyboard.press('Escape')
  await gone(page, '.p-select-overlay')
  return opts
}

// Opens page `id` from its row in the page tree and the companion of `kind`
// from its builder's palette.
async function openBlock(page, id, kind) {
  await page.open(url(), { until: tid('pg-rows') })
  await page.click(`[data-test-id="page-tree-node"][data-key="${id}"] ${tid('page-tree-title')}`, {
    until: tid('pgb-palette'),
  })
  await page.click(tid(`pgb-block-${kind}`), { until: tid('companion-title') })
  await still(page)
}

async function close(page) {
  await page.click(tid('companion-close'), { settle: 0 })
  await gone(page, tid('companion'))
}

// The blocks of page `id` placed on its primary layout: numeric IDs, a real
// footprint, no two overlapping.
function checkLayout(label, id) {
  const p = pageNow(id)
  const layout = primaryOf(id)
  const placed = (layout?.blocks || []).map(lb => ({
    ...lb,
    block: p.blocks.find(b => String(b.blockID) === String(lb.blockID)),
  }))
  check(
    `${label}: every block has a numeric ID`,
    p.blocks.every(b => numeric(b.blockID)),
  )
  check(
    `${label}: every block is placed on the primary layout once, none at [0,0,0,0]`,
    p.blocks.every(
      b =>
        placed.filter(x => String(x.blockID) === String(b.blockID)).length === 1 &&
        placed.some(x => String(x.blockID) === String(b.blockID) && x.xywh[2] > 0 && x.xywh[3] > 0),
    ),
    JSON.stringify(placed.map(x => [x.blockID, x.xywh])),
  )
  const overlap = (a, b) =>
    a.xywh[0] < b.xywh[0] + b.xywh[2] &&
    b.xywh[0] < a.xywh[0] + a.xywh[2] &&
    a.xywh[1] < b.xywh[1] + b.xywh[3] &&
    b.xywh[1] < a.xywh[1] + a.xywh[3]
  const clash = placed.flatMap((a, i) =>
    placed
      .slice(i + 1)
      .filter(b => overlap(a, b))
      .map(b => [a.blockID, b.blockID]),
  )
  check(`${label}: no two blocks overlap`, !clash.length, JSON.stringify(clash))
  return { page: p, placed }
}

// The one block of `kind` titled `title` on page `id`, checked as Human's own
// required options name it.
const added = (id, kind, title) => {
  const { page: p, placed } = checkLayout(`${kind} on ${id}`, id)
  const blocks = p.blocks.filter(b => b.kind === kind && (b.title || '') === title)
  check(`one ${kind} titled “${title}”`, blocks.length === 1, JSON.stringify(blocks))
  const b = blocks[0]
  return { block: b, xywh: placed.find(x => String(x.blockID) === String(b?.blockID))?.xywh }
}

// Steps through a flow to its review on whatever the answers default to.
async function toReview(page) {
  await step(page, 5)
  check('the review opens ungated', (await count(page, tid('companion-hint'))) === 0)
}

drive('a draft project with only a number module and one page', async () => {
  const { projectID, namespaceID } = throwawayProject(NAME, 'Plan site visits')
  check('the project exists, with a namespace', !!projectID && numeric(namespaceID))
  save({ projectID, namespaceID })
  const tally = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Tally',
    handle: 'Tally',
    meta: {},
    fields: [{ name: 'Count', label: 'Count', kind: 'Number' }],
  })
  const overview = api('POST', `/compose/namespace/${ns()}/page/`, {
    namespaceID: ns(),
    selfID: '0',
    title: 'Overview',
    visible: true,
    blocks: [],
  })
  check('a module and a page', numeric(tally.moduleID) && numeric(overview.pageID))
  save({ tally: tally.moduleID, overview: overview.pageID })
})

const GATES = [
  [
    'AgentChat',
    'Make an agent in Build › Agents and switch it on first — this block cannot make one.',
  ],
  [
    'Automation',
    'Give an automation a manual trigger and switch it on in Build › Automations first — this block cannot make one.',
  ],
  [
    'Calendar',
    'Add a date field to a module in Build › Data Layer first — the calendar places records by one.',
  ],
  [
    'Chart',
    'Add a Select field to a module in Build › Data Layer so a chart can count by it, or make a chart in the Compose chart builder first.',
  ],
  ['ChatbotInbox', 'Make a chatbot in Build › Chatbots first — this block cannot make one.'],
  [
    'Comment',
    'Add a module with a text field in Build › Data Layer first — each note is kept as one of its records.',
  ],
  [
    'Geometry',
    'Add a Geometry field to a module in Build › Data Layer first — the map places records by one.',
  ],
  [
    'Navigation',
    'A bar needs at least two pages to link between. Add pages in Build › Pages first.',
  ],
]

drive('each kind is held at step 2 while what it needs is missing', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(state().overview), { until: tid('pgb-palette') })
  const tiles = await page.raw.evaluate(
    kinds =>
      kinds.map(k =>
        document.querySelector(`[data-test-id="pgb-block-${k}"]`)?.getAttribute('data-actionable'),
      ),
    GATES.map(([k]) => k),
  )
  check(
    'the eight tiles open Companions',
    tiles.every(a => a === 'true'),
    JSON.stringify(tiles),
  )
  for (const [kind, gate] of GATES) {
    await openBlock(page, state().overview, kind)
    await next(page)
    await forceNext(page)
    check(
      `${kind}: refused at step 2, pointing where to make it`,
      (await hint(page)) === gate && (await title(page)) === 'What this needs before it will work',
      await hint(page),
    )
    if (kind === 'AgentChat') await shot(page, '01-agentchat-gate')
    if (kind === 'Calendar') await shot(page, '02-calendar-gate')
    await close(page)
  }
})

drive('the data the blocks read: modules, records, pages, agents, a chatbot, TAQs', async () => {
  const site = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Site',
    handle: 'Site',
    meta: {},
    fields: [
      { name: 'Name', label: 'Name', kind: 'String' },
      { name: 'Where', label: 'Where', kind: 'Geometry' },
      { name: 'Starts', label: 'Starts', kind: 'DateTime' },
      { name: 'Ends', label: 'Ends', kind: 'DateTime' },
      {
        name: 'Status',
        label: 'Status',
        kind: 'Select',
        options: {
          options: [
            { value: 'Open', text: 'Open' },
            { value: 'Closed', text: 'Closed' },
          ],
        },
      },
    ],
  })
  const noteModule = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Note',
    handle: 'Note',
    meta: {},
    fields: [
      { name: 'Body', label: 'Body', kind: 'String' },
      { name: 'Site', label: 'Site', kind: 'Record', options: { moduleID: String(site.moduleID) } },
      { name: 'Files', label: 'Files', kind: 'File' },
    ],
  })
  check('Site and Note made', numeric(site.moduleID) && numeric(noteModule.moduleID))
  const now = new Date()
  const day = d => new Date(now.getFullYear(), now.getMonth(), d, 10).toISOString()
  const sites = [
    ['Harbour', 46.05, 14.5, 'Open', 10],
    ['Mill', 46.36, 15.11, 'Closed', 12],
    ['Ridge', 45.55, 13.73, 'Open', 14],
  ].map(
    ([n, lat, lng, s, d]) =>
      api('POST', `/compose/namespace/${ns()}/module/${site.moduleID}/record/`, {
        values: [
          { name: 'Name', value: n },
          { name: 'Where', value: JSON.stringify({ coordinates: [lat, lng] }) },
          { name: 'Starts', value: day(d) },
          { name: 'Ends', value: day(d + 1) },
          { name: 'Status', value: s },
        ],
      }).recordID,
  )
  api('POST', `/compose/namespace/${ns()}/module/${noteModule.moduleID}/record/`, {
    values: [
      { name: 'Body', value: 'Gate code is 4711' },
      { name: 'Site', value: sites[0] },
    ],
  })
  const create = body =>
    api('POST', `/compose/namespace/${ns()}/page/`, { namespaceID: ns(), ...body })
  const list = create({
    selfID: '0',
    title: 'Sites',
    visible: true,
    blocks: [
      {
        kind: 'RecordList',
        title: 'All sites',
        xywh: [0, 0, 48, 30],
        options: { moduleID: String(site.moduleID), fields: [], perPage: 20 },
        style: {},
      },
    ],
  })
  const details = create({
    selfID: String(list.pageID),
    moduleID: String(site.moduleID),
    title: 'Site Details',
    visible: false,
    blocks: [{ kind: 'Record', title: 'Site', xywh: [0, 0, 48, 30], options: {}, style: {} }],
  })
  const planning = create({
    selfID: state().overview,
    title: 'Planning',
    visible: true,
    blocks: [],
  })
  check(
    'Sites, Site Details and Planning made',
    [list, details, planning].every(p => numeric(p.pageID)),
  )
  const projectID = state().projectID
  const agent = api('POST', '/system/agents', {
    projectID,
    handle: `site-helper-${Date.now().toString(36)}`,
    status: 'active',
    meta: { short: 'Site helper' },
    execution: { model: { model: 'mistral-small-latest' } },
  })
  const sleepy = api('POST', '/system/agents', {
    projectID,
    handle: `sleepy-${Date.now().toString(36)}`,
    status: 'inactive',
    meta: { short: 'Sleepy' },
  })
  const bot = api('POST', '/system/chatbots', {
    projectID,
    handle: `front-${Date.now().toString(36)}`,
    name: 'Front desk',
    enabled: true,
  })
  const taq = (short, enabled) =>
    api('POST', '/automation/ng-automation/', {
      projectID,
      handle: `${short.toLowerCase().replace(/\W+/g, '-')}-${Date.now().toString(36)}`,
      meta: { short },
      enabled,
      triggers: [
        {
          triggerID: '1',
          handle: 'trigger_1',
          eventType: 'onManual',
          resourceType: 'compose',
          enabled: true,
          meta: { short: 'Manual' },
        },
      ],
      steps: [
        {
          stepID: '2',
          handle: 'step_2',
          kind: 'termination',
          ref: 'termination',
          meta: { short: 'End' },
        },
      ],
      paths: [{ parentID: '1', childID: '2' }],
    })
  const close = taq('Close site', true)
  const voided = taq('Void site', false)
  check(
    'two agents, a chatbot and two TAQs of the project',
    [agent.agentID, sleepy.agentID, bot.chatbotID, close.automationID, voided.automationID].every(
      numeric,
    ),
  )
  save({
    site: site.moduleID,
    note: noteModule.moduleID,
    sites,
    list: list.pageID,
    listBlock: list.blocks[0].blockID,
    details: details.pageID,
    planning: planning.pageID,
    agent: agent.agentID,
    bot: bot.chatbotID,
    taq: close.automationID,
  })
})

drive('AgentChat on Overview binds the active agent', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().overview, 'AgentChat')
  check(
    'stage line',
    (await companionAt(page)) === 'STAGE 6.3 · AGENT CHAT',
    await text(page, tid('companion-stage')),
  )
  await next(page)
  check(
    'step 2: one agent can answer',
    (await checkValue(page, 'agents')) === 'One of your agents can answer',
  )
  await next(page)
  const opts = await optionsOf(page, select('agentID'))
  check(
    'step 3: the switched-off agent is listed, not pickable',
    canon(opts) ===
      canon([
        ['Site helper', false],
        ['Sleepy — switched off', true],
      ]),
    JSON.stringify(opts),
  )
  await shot(page, '03-agentchat-step3')
  await toReview(page)
  check('review: answered by', (await reviewValue(page, 'setup')) === 'Answered by Site helper')
  await applied(page)
  const { block } = added(state().overview, 'AgentChat', 'Site helper assistant')
  check(
    'options',
    canon(block?.options) ===
      canon({ allowedAgentIDs: [state().agent], defaultAgentID: state().agent, autoResume: true }),
    JSON.stringify(block?.options),
  )
  save({ agentChat: block?.blockID })
})

drive('Automation on Overview: a danger button that runs Close site', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().overview, 'Automation')
  await next(page)
  check(
    'step 2: one automation can run',
    (await checkValue(page, 'automations')) === 'One automation can be run from a button',
  )
  await next(page)
  const opts = await optionsOf(page, select('target'))
  check(
    'step 3: the switched-off TAQ is listed, not pickable',
    canon(opts) ===
      canon([
        ['Close site', false],
        ['Void site — switched off', true],
      ]),
    JSON.stringify(opts),
  )
  check(
    'step 3: workflows are named as left out',
    (await text(page, tid('companion-fields-note'))).startsWith(
      'Workflows do not belong to a project',
    ),
  )
  await fill(page, 'label', 'Close the site')
  await step(page, 4)
  await flip(page, 'danger')
  await toReview(page)
  await applied(page)
  const { block } = added(state().overview, 'Automation', '')
  check(
    'options: one danger button running the TAQ by its trigger',
    canon(block?.options) ===
      canon({
        buttons: [
          {
            label: 'Close the site',
            variant: 'danger',
            enabled: true,
            automationID: state().taq,
            triggerHandle: 'trigger_1',
            resourceType: 'compose',
            scriptType: 'taq',
          },
        ],
        sealed: false,
        magnifyOption: '',
      }),
    JSON.stringify(block?.options),
  )
  save({ automation: block?.blockID })
})

drive('Calendar on Overview: Site by its start and end, a month', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().overview, 'Calendar')
  await next(page)
  check(
    'step 2: the module with dates',
    (await checkValue(page, 'modules')) === 'Site — one of your modules',
  )
  await next(page)
  const mods = await optionsOf(page, select('moduleID'))
  check(
    'step 3: modules without a date field are not pickable',
    canon(mods) ===
      canon([
        ['Tally — has no date field', true],
        ['Site', false],
        ['Note — has no date field', true],
      ]),
    JSON.stringify(mods),
  )
  check(
    'start defaults to Starts',
    (await shown(page, `${select('startField')} [data-pc-section="label"]`)) === 'Starts',
  )
  const ends = await optionsOf(page, select('endField'))
  check(
    'end offers None and the other date field',
    canon(ends) ===
      canon([
        ['None', false],
        ['Ends', false],
      ]),
  )
  await pick(page, select('endField'), 'Ends')
  await shot(page, '04-calendar-step3')
  await toReview(page)
  check(
    'review: set up with',
    (await reviewValue(page, 'setup')) === 'Site placed by Starts · Month view · “Site calendar”',
    await reviewValue(page, 'setup'),
  )
  await applied(page)
  const { block } = added(state().overview, 'Calendar', 'Site calendar')
  check(
    'options',
    canon(block?.options) ===
      canon({
        defaultView: 'dayGridMonth',
        feeds: [
          {
            resource: 'compose:record',
            startField: 'Starts',
            endField: 'Ends',
            titleField: 'Name',
            allDay: false,
            options: { moduleID: state().site, color: '#09344E', prefilter: '' },
          },
        ],
        header: {
          hide: false,
          hidePrevNext: false,
          hideToday: false,
          hideTitle: false,
          views: ['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth'],
        },
        locale: 'en-gb',
        refreshRate: 0,
        showRefresh: false,
        magnifyOption: '',
        eventDisplayOption: 'sameTab',
      }),
    JSON.stringify(block?.options),
  )
  save({ calendar: block?.blockID })
})

drive('Geometry on Overview: Site placed by Where', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().overview, 'Geometry')
  await step(page, 3)
  check(
    'placed by Where',
    (await shown(page, `${select('geometryField')} [data-pc-section="label"]`)) === 'Where',
  )
  await step(page, 4)
  await flip(page, 'marker')
  await forceNext(page)
  check(
    'pins and areas both off is refused',
    (await hint(page)) ===
      'With neither pins nor an area the map draws nothing at all. Switch one of them on.',
    await hint(page),
  )
  await flip(page, 'marker')
  await toReview(page)
  await applied(page)
  const { block } = added(state().overview, 'Geometry', 'Site on a map')
  const feed = block?.options?.feeds?.[0]
  check(
    'options: a record feed of Where, the module inside it',
    canon(feed) ===
      canon({
        resource: 'compose:record',
        titleField: 'Name',
        geometryField: 'Where',
        displayMarker: true,
        displayPolygon: false,
        options: { moduleID: state().site, color: '#09344E', prefilter: '' },
      }) && block.options.hideGeoSearch === false,
    JSON.stringify(block?.options),
  )
  save({ geometry: block?.blockID })
})

drive('ChatbotInbox on Overview: every conversation of Front desk', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().overview, 'ChatbotInbox')
  await next(page)
  check('step 2: one chatbot', (await checkValue(page, 'chatbots')) === 'One chatbot')
  await next(page)
  await pick(page, select('status'), 'Every conversation, closed ones too')
  await toReview(page)
  await applied(page)
  const { block } = added(state().overview, 'ChatbotInbox', 'Front desk inbox')
  check(
    'options',
    canon(block?.options) ===
      canon({
        chatbotIDs: [state().bot],
        statusFilter: ['handoff_requested', 'handoff_active', 'active', 'closed'],
        refreshRate: 5,
        showRefresh: false,
        autoOpenFirst: true,
        showFilter: true,
      }),
    JSON.stringify(block?.options),
  )
  save({ inbox: block?.blockID })
})

drive('Navigation on Overview: the project name, then the top-level pages', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().overview, 'Navigation')
  await next(page)
  check('step 2: pages to link', (await checkValue(page, 'pages')) === '3 pages to link to')
  await next(page)
  check(
    'brand defaults to the project name',
    (await page.raw.locator(`${field('brand')} input`).inputValue()) === NAME,
  )
  await step(page, 4)
  await flip(page, 'dropdown')
  await toReview(page)
  await shot(page, '05-navigation-review')
  await applied(page)
  const { block } = added(state().overview, 'Navigation', '')
  const items = block?.options?.navigationItems || []
  // The top-level pages in menu order: by weight, then by creation.
  const menu = (api('GET', `/compose/namespace/${ns()}/page/?limit=500`).set || [])
    .filter(p => [state().list, state().overview].includes(String(p.pageID)))
    .sort(
      (a, b) =>
        (Number(a.weight) || 0) - (Number(b.weight) || 0) ||
        String(a.pageID).length - String(b.pageID).length ||
        (String(a.pageID) < String(b.pageID) ? -1 : 1),
    )
    .map(p => ['compose', p.title, String(p.pageID), String(p.pageID) === state().overview])
  check(
    'items: the name, then Sites and Overview in menu order, Overview opening Planning as a dropdown',
    canon(
      items.map(i => [
        i.type,
        i.options.item.label,
        i.options.item.pageID,
        i.options.item.displaySubPages,
      ]),
    ) === canon([['text-section', NAME, '', false], ...menu]),
    JSON.stringify(items),
  )
  check(
    'every item is written whole, opening in the same tab',
    items.every(i => i.options.enabled === true && i.options.item.target === 'sameTab'),
  )
  check(
    'display',
    canon(block?.options?.display) ===
      canon({ appearance: 'tabs', alignment: 'left', justify: 'none' }),
  )
  save({ navigation: block?.blockID })
})

const POST_LAYOUT = /\/page\/\d+\/layout\/\d+$/

drive(
  'Chart on Sites: a new chart set up with it, a retry after a failure making nothing twice',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await openBlock(page, state().list, 'Chart')
    await next(page)
    check(
      'step 2: a new chart, set up with the block',
      (await checkValue(page, 'chart')) ===
        'A new chart, “Site by Status” — will be set up with this block',
      await checkValue(page, 'chart'),
    )
    await shot(page, '06-chart-step2')
    await next(page)
    const mods = await optionsOf(page, select('moduleID'))
    check(
      'step 3: only a module with a Select field is pickable',
      mods
        .filter(([, off]) => !off)
        .map(([l]) => l)
        .join() === 'Site',
      JSON.stringify(mods),
    )
    await toReview(page)
    check(
      'review: set up with it',
      (await reviewValue(page, 'made')) === 'the chart “Site by Status”',
      await reviewValue(page, 'made'),
    )
    let failed = false
    await page.raw.route(POST_LAYOUT, async route => {
      if (route.request().method() !== 'POST' || failed) return route.continue()
      failed = true
      return route.abort()
    })
    await page.click(tid('companion-apply'), { settle: 0 })
    await holds(page, () => !!document.querySelector('[data-test-id="companion-hint"]'))
    check(
      'the failure is reported and the Companion stays open',
      (await hint(page)).includes('Stopped at') &&
        (await count(page, tid('companion-title'))) === 1,
      await hint(page),
    )
    await page.raw.unroute(POST_LAYOUT)
    await applied(page)
    const charts = api('GET', `/compose/namespace/${ns()}/chart/?limit=500`).set || []
    check(
      'one chart made',
      charts.length === 1 && charts[0].name === 'Site by Status',
      JSON.stringify(charts.map(c => c.name)),
    )
    const report = charts[0]?.config?.reports?.[0]
    check(
      'it counts Site by Status as a doughnut',
      String(report?.moduleID) === state().site &&
        report?.dimensions?.[0]?.field === 'Status' &&
        report?.metrics?.[0]?.field === 'count' &&
        report?.metrics?.[0]?.type === 'doughnut',
      JSON.stringify(report),
    )
    const { block } = added(state().list, 'Chart', 'Site by Status')
    check(
      'options: the chart, segments opening the list of sites on this page',
      canon(block?.options) ===
        canon({
          chartID: String(charts[0]?.chartID),
          refreshRate: 0,
          showRefresh: false,
          magnifyOption: '',
          liveFilterEnabled: false,
          drillDown: {
            enabled: true,
            blockID: String(state().listBlock),
            recordListOptions: { fields: [] },
          },
        }),
      JSON.stringify(block?.options),
    )
    save({ chartID: String(charts[0]?.chartID), chart: block?.blockID })
  },
  { allowProblems: true },
)

drive('Chart on Overview picks the chart made, its segments opening a window', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().overview, 'Chart')
  await next(page)
  check(
    'step 2: one of your charts',
    (await checkValue(page, 'chart')) === '“Site by Status” — one of your charts',
  )
  await next(page)
  check(
    'a note says segments open in a window',
    (await text(page, tid('companion-fields-note'))).startsWith(
      "There is no list of the chart's records on this page",
    ),
  )
  await toReview(page)
  await applied(page)
  const { block } = added(state().overview, 'Chart', 'Site by Status')
  check(
    'the chart picked; no list to drill into',
    block?.options?.chartID === state().chartID && block?.options?.drillDown?.blockID === '',
    JSON.stringify(block?.options),
  )
  check(
    'no second chart made',
    (api('GET', `/compose/namespace/${ns()}/chart/?limit=500`).set || []).length === 1,
  )
  save({ chart2: block?.blockID })
})

drive('Comment on Site Details: notes in Note, tied to the site, newest first', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().details, 'Comment')
  await next(page)
  await next(page)
  check(
    'notes kept in Note',
    (await shown(page, `${select('moduleID')} [data-pc-section="label"]`)) === 'Note',
  )
  check(
    'tied by Site',
    (await shown(page, `${select('referenceField')} [data-pc-section="label"]`)) === 'Site',
  )
  const texts = await optionsOf(page, select('contentField'))
  check(
    'only text fields hold the note',
    canon(texts) === canon([['Body', false]]),
    JSON.stringify(texts),
  )
  await shot(page, '07-comment-step3')
  await step(page, 4)
  check(
    'attachments on, kept in Files',
    (await switchOn(page, 'attach')) &&
      (await shown(page, `${tid('companion-switch-attach-input')} [data-pc-section="label"]`)) ===
        'Files',
  )
  await flip(page, 'newest')
  await toReview(page)
  await applied(page)
  const { block } = added(state().details, 'Comment', 'Notes')
  check(
    'options: newest first is ascending',
    canon(block?.options) ===
      canon({
        moduleID: state().note,
        filter: '',
        titleField: '',
        contentField: 'Body',
        replyField: '',
        referenceField: 'Site',
        sortDirection: 'asc',
        refreshRate: 0,
        showRefresh: false,
        magnifyOption: '',
        attachmentField: 'Files',
        reactionsField: '',
      }),
    JSON.stringify(block?.options),
  )
  save({ comment: block?.blockID })
})

drive(
  'the runtime draws every block with what it was given',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 2200 })
    const s = state()
    const inBlock = (id, re) =>
      holds(
        page,
        ([i, r]) => new RegExp(r).test(document.getElementById(i)?.innerText || ''),
        [String(id), re.source],
        20000,
      )
    const has = (id, sel, n = 1) =>
      holds(
        page,
        ([i, q, k]) => (document.getElementById(i)?.querySelectorAll(q).length || 0) >= k,
        [String(id), sel, n],
        20000,
      )
    await page.open(`/compose/namespace/${ns()}/pages/${s.overview}`, { settle: 0 })
    check('AgentChat: the panel names Site helper', await inBlock(s.agentChat, /Site helper/))
    check('Calendar: the three visits this month', await has(s.calendar, '.fc-event', 3))
    check('Geometry: a pin for each site', await has(s.geometry, '.leaflet-marker-icon', 3))
    check('ChatbotInbox: the inbox is drawn', await inBlock(s.inbox, /Inbox/i))
    check('Chart: drawn on a canvas', await has(s.chart2, 'canvas'))
    check(
      'Navigation: the name, a link to Sites, Overview as a dropdown',
      (await inBlock(s.navigation, new RegExp(`${NAME}[\\s\\S]*Overview[\\s\\S]*Sites`))) &&
        (await has(s.navigation, `button`)) &&
        (await has(s.navigation, `a[href*="/pages/${s.list}"]`)),
    )
    const button = page.raw.locator(`[id="${s.automation}"] button`, { hasText: 'Close the site' })
    await button.waitFor({ timeout: 20000 }).catch(() => {})
    const before = (api('GET', `/automation/ng-automation/${s.taq}/executions`) || []).length
    const exec = page.raw
      .waitForResponse(r => r.url().includes(`/ng-automation/${s.taq}/exec`), { timeout: 20000 })
      .catch(() => null)
    await button.click().catch(() => {})
    const resp = await exec
    const body = resp ? await resp.json().catch(() => ({})) : {}
    check(
      'Automation: the button runs Close site',
      !!resp && resp.ok() && !body.error,
      JSON.stringify(body).slice(0, 300),
    )
    const after = (api('GET', `/automation/ng-automation/${s.taq}/executions`) || []).length
    check('Automation: one execution more', after === before + 1, `${before} → ${after}`)
    await shot(page, '10-runtime-overview')
    await page.open(`/compose/namespace/${ns()}/pages/${s.list}`, { settle: 0 })
    check('Chart on Sites: drawn on a canvas', await has(s.chart, 'canvas'))
    await page.open(`/compose/namespace/${ns()}/pages/${s.details}/records/${s.sites[0]}`, {
      settle: 0,
    })
    check('Comment: the note on Harbour', await inBlock(s.comment, /Gate code is 4711/))
    await shot(page, '11-runtime-comment')
    await page.open(`/compose/namespace/${ns()}/pages/${s.details}/records/${s.sites[1]}`, {
      settle: 0,
    })
    await has(s.comment, 'textarea, [contenteditable], input')
    check(
      'Comment: Mill has a thread of its own',
      !(await page.raw.evaluate(
        id => /Gate code/.test(document.getElementById(id)?.innerText || ''),
        String(s.comment),
      )),
    )
  },
  { allowProblems: true },
)
