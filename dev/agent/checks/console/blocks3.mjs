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

// The third batch of page-block companions (flows 6.10, 6.18, 6.21), end to
// end on a throwaway draft project made through the API. First with only a
// number module and an empty page, where each kind is held at its dependency
// step; then with a Deal module whose Select field has three values, deals
// in each, and a page that already holds two blocks. File uploads two files
// to a page, RecordOrganizer makes a board of three columns, Tabs wraps the
// two blocks; each is read back over the API and drawn in the namespace's
// runtime, where a card is dragged between columns.
const SP = fileURLToPath(new URL('../../.state/console-checks', import.meta.url))
const SHOTS = `${SP}/blocks3/shots`
const STATE = `${SP}/blocks3/blocks3.state.json`
const NAME = `Blocks three ${Date.now().toString(36)}`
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
const pageNow = id => {
  const p = api('GET', `/compose/namespace/${ns()}/page/${id}`)
  return { ...p, blocks: p.blocks || [] }
}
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

// The blocks of page `id` placed on its primary layout: numeric IDs, each
// placed once with a real footprint, and no two blocks the page draws
// overlapping. A hidden block — one a set of tabs draws — keeps its place
// without being drawn there, so it is left out of the overlap check.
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
  const drawn = placed.filter(x => !x.block?.meta?.hidden)
  const overlap = (a, b) =>
    a.xywh[0] < b.xywh[0] + b.xywh[2] &&
    b.xywh[0] < a.xywh[0] + a.xywh[2] &&
    a.xywh[1] < b.xywh[1] + b.xywh[3] &&
    b.xywh[1] < a.xywh[1] + a.xywh[3]
  const clash = drawn.flatMap((a, i) =>
    drawn
      .slice(i + 1)
      .filter(b => overlap(a, b))
      .map(b => [a.blockID, b.blockID]),
  )
  check(`${label}: no two drawn blocks overlap`, !clash.length, JSON.stringify(clash))
  return { page: p, placed }
}

const POST_LAYOUT = /\/page\/\d+\/layout\/\d+$/
const POST_UPLOAD = /\/page\/\d+\/attachment$/

// A one-pixel PNG, and a text file.
const PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
  'base64',
)
const FILES = [
  { name: 'gate-photo.png', mimeType: 'image/png', buffer: PNG },
  { name: 'site-rules.txt', mimeType: 'text/plain', buffer: Buffer.from('Gate code is 4711\n') },
]

drive('a draft project with only a number module and an empty page', async () => {
  const { projectID, namespaceID } = throwawayProject(NAME, 'Track deals')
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
    'File',
    'The files Overview shows',
    'Pick at least one file — a File block with no file in it is an empty panel.',
  ],
  [
    'RecordOrganizer',
    'What this needs before it will work',
    "Add a Select field with values to a module in Build › Data Layer first — its values become the board's columns.",
  ],
  [
    'Tabs',
    'What this needs before it will work',
    'Tabs needs at least two blocks on Overview to switch between. Put those blocks on the page first, then add the tabs over them.',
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
    'the three tiles open Companions',
    tiles.every(a => a === 'true'),
    JSON.stringify(tiles),
  )
  for (const [kind, heading, gate] of GATES) {
    await openBlock(page, state().overview, kind)
    await next(page)
    await forceNext(page)
    check(
      `${kind}: refused at step 2, saying what it needs`,
      (await hint(page)) === gate && (await title(page)) === heading,
      `${await title(page)} / ${await hint(page)}`,
    )
    if (kind === 'File') await shot(page, '01-file-gate')
    await close(page)
  }
})

drive('the data the blocks read: a Deal module with three stages, deals, pages', async () => {
  const deal = api('POST', `/compose/namespace/${ns()}/module/`, {
    name: 'Deal',
    handle: 'Deal',
    meta: {},
    fields: [
      { name: 'Name', label: 'Name', kind: 'String' },
      { name: 'Contact', label: 'Contact', kind: 'String' },
      { name: 'Rank', label: 'Rank', kind: 'Number' },
      {
        name: 'Stage',
        label: 'Stage',
        kind: 'Select',
        options: {
          options: [
            { value: 'new', text: 'New' },
            { value: 'won', text: 'Won' },
            { value: 'lost', text: 'Lost' },
          ],
        },
      },
    ],
  })
  check('Deal made', numeric(deal.moduleID))
  const deals = [
    ['Acme', 'Ana', 1, 'new'],
    ['Birch', 'Bo', 2, 'new'],
    ['Cobalt', 'Cy', 1, 'won'],
    ['Dune', 'Di', 1, 'lost'],
  ].map(([n, c, rank, s]) => [
    n,
    api('POST', `/compose/namespace/${ns()}/module/${deal.moduleID}/record/`, {
      values: [
        { name: 'Name', value: n },
        { name: 'Contact', value: c },
        { name: 'Rank', value: String(rank) },
        { name: 'Stage', value: s },
      ],
    }).recordID,
  ])
  check(
    'four deals',
    deals.every(([, id]) => numeric(id)),
  )
  const create = body =>
    api('POST', `/compose/namespace/${ns()}/page/`, { namespaceID: ns(), selfID: '0', ...body })
  const docs = create({ title: 'Documents', visible: true, blocks: [] })
  const pipeline = create({ title: 'Pipeline', visible: true, blocks: [] })
  const account = create({
    title: 'Account',
    visible: true,
    blocks: [
      {
        kind: 'Content',
        title: 'Intro',
        xywh: [0, 0, 48, 10],
        options: { body: '<p>Welcome to the account overview</p>' },
        style: {},
      },
      {
        kind: 'RecordList',
        title: 'All deals',
        xywh: [0, 10, 48, 30],
        options: { moduleID: String(deal.moduleID), fields: [], perPage: 20 },
        style: {},
      },
    ],
  })
  check(
    'Documents, Pipeline and Account made; Account places its two blocks',
    [docs, pipeline, account].every(p => numeric(p.pageID)) &&
      (primaryOf(account.pageID)?.blocks || []).length === 2,
  )
  save({
    deal: deal.moduleID,
    deals: Object.fromEntries(deals),
    docs: docs.pageID,
    pipeline: pipeline.pageID,
    account: account.pageID,
    intro: account.blocks[0].blockID,
    allDeals: account.blocks[1].blockID,
  })
})

drive(
  'File on Documents: two files uploaded as a gallery, a failed upload retried once',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await openBlock(page, state().docs, 'File')
    check(
      'stage line',
      (await companionAt(page)) === 'STAGE 6.10 · FILES',
      await text(page, tid('companion-stage')),
    )
    await next(page)
    await page.raw.locator(`${tid('companion-files')} input[type="file"]`).setInputFiles(FILES)
    await holds(
      page,
      () => document.querySelectorAll('[data-test-id="companion-file"]').length === 2,
    )
    const rows = await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id="companion-file"]')].map(r => [
        r.querySelector('[data-test-id="companion-file-name"]').textContent.trim(),
        r.querySelector('[data-test-id="companion-file-note"]').textContent.trim(),
        r.getAttribute('data-state'),
      ]),
    )
    check(
      'step 2: both files listed, waiting to be uploaded',
      canon(rows) ===
        canon([
          ['gate-photo.png', 'Image · 70 B', 'waiting'],
          ['site-rules.txt', 'Document · 18 B', 'waiting'],
        ]),
      JSON.stringify(rows),
    )
    await shot(page, '02-file-step2')
    await next(page)
    check(
      'step 3: a list until they are all images',
      (await shown(page, `${select('mode')} [data-pc-section="label"]`)) === 'A list of file names',
    )
    await pick(page, select('mode'), 'A gallery of previews')
    await step(page, 5)
    check(
      'review: set up with',
      (await reviewValue(page, 'setup')) === '2 files, as a gallery · “Attachments”',
      await reviewValue(page, 'setup'),
    )
    let uploads = 0
    let failed = false
    await page.raw.route(POST_UPLOAD, async route => {
      if (route.request().method() !== 'POST') return route.continue()
      if (
        !failed &&
        route.request().postDataBuffer()?.toString('latin1').includes('site-rules.txt')
      ) {
        failed = true
        return route.abort()
      }
      uploads++
      return route.continue()
    })
    await page.click(tid('companion-apply'), { settle: 0 })
    await holds(page, () => !!document.querySelector('[data-test-id="companion-hint"]'))
    check(
      'the failed upload is reported and the Companion stays open',
      (await hint(page)).includes('site-rules.txt') &&
        (await count(page, tid('companion-title'))) === 1,
      await hint(page),
    )
    check('no File block yet', !pageNow(state().docs).blocks.some(b => b.kind === 'File'))
    await step(page, 2)
    const states = await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id="companion-file"]')].map(r =>
        r.getAttribute('data-state'),
      ),
    )
    check(
      'step 2: the photo is on the page, the rules still to upload',
      canon(states) === canon(['uploaded', 'waiting']),
      JSON.stringify(states),
    )
    await step(page, 5)
    await applied(page)
    await page.raw.unroute(POST_UPLOAD)
    check('the retry uploaded only the file that failed', uploads === 2, String(uploads))
    const { page: docs } = checkLayout('Documents', state().docs)
    const files = docs.blocks.filter(b => b.kind === 'File')
    check(
      'one File block titled Attachments',
      files.length === 1 && files[0].title === 'Attachments',
    )
    const block = files[0]
    const atts = block?.options?.attachments || []
    check(
      'options: a gallery of the two uploads, names shown, downloads allowed',
      canon({ ...block?.options, attachments: atts.length }) ===
        canon({
          mode: 'gallery',
          attachments: 2,
          hideFileName: false,
          height: '',
          width: '',
          maxHeight: '',
          maxWidth: '',
          borderRadius: '',
          margin: 'auto',
          backgroundColor: '#FFFFFF00',
          magnifyOption: '',
          clickToView: true,
          enableDownload: true,
          refreshRate: 0,
          showRefresh: false,
        }),
      JSON.stringify(block?.options),
    )
    const names = atts.map(
      id => api('GET', `/compose/namespace/${ns()}/attachment/page/${id}`)?.name || '',
    )
    check(
      'the attachments are the two files, as page attachments',
      canon(names) === canon(['gate-photo.png', 'site-rules.txt']),
      JSON.stringify(names),
    )
    save({ file: block?.blockID })
  },
  { allowProblems: true },
)

drive(
  'RecordOrganizer on Pipeline: a column per stage, a record page made, a retry adding nothing twice',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await openBlock(page, state().pipeline, 'RecordOrganizer')
    await next(page)
    check(
      'step 2: Deal, and a record page to be made',
      (await checkValue(page, 'modules')) === 'Deal — one of your modules' &&
        (await checkValue(page, 'detailPage')) ===
          'No record page for Deal — its rows could be seen but not opened — will be set up with this block',
      `${await checkValue(page, 'modules')} / ${await checkValue(page, 'detailPage')}`,
    )
    await next(page)
    const mods = await optionsOf(page, select('moduleID'))
    check(
      'step 3: only a module with a Select field is pickable',
      canon(mods) ===
        canon([
          ['Tally — has no Select field with values to make columns of', true],
          ['Deal', false],
        ]),
      JSON.stringify(mods),
    )
    check(
      'step 3: columns from Stage, every value picked, cards labelled by Name',
      (await shown(page, `${select('groupField')} [data-pc-section="label"]`)) === 'Stage' &&
        /New.*Won.*Lost/.test(await text(page, field('groups-Stage'))) &&
        (await shown(page, `${select('labelField')} [data-pc-section="label"]`)) === 'Name',
      await text(page, field('groups-Stage')),
    )
    const labels = await optionsOf(page, select('labelField'))
    check(
      'step 3: only text fields label a card',
      canon(labels) ===
        canon([
          ['Name', false],
          ['Contact', false],
        ]),
      JSON.stringify(labels),
    )
    check(
      'step 3: no width picker; three columns of 16 side by side',
      (await count(page, field('w'))) === 0 &&
        (await text(page, tid('companion-fields-note'))) ===
          '3 columns side by side, 16 grid columns wide each.',
      await text(page, tid('companion-fields-note')),
    )
    await shot(page, '03-organizer-step3')
    await step(page, 4)
    check(
      'step 4: second line from Contact, order kept in Rank',
      (await switchOn(page, 'desc')) &&
        (await shown(page, `${tid('companion-switch-desc-input')} [data-pc-section="label"]`)) ===
          'Contact' &&
        (await switchOn(page, 'drag')) &&
        (await shown(page, `${tid('companion-switch-drag-input')} [data-pc-section="label"]`)) ===
          'Rank',
    )
    await step(page, 5)
    check(
      'review: three blocks side by side',
      (await reviewValue(page, 'what')) ===
        '3 RecordOrganizer blocks side by side · 16 columns × 30 rows each',
      await reviewValue(page, 'what'),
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
    const records = (api('GET', `/compose/namespace/${ns()}/page/?limit=500`).set || []).filter(
      p => String(p.moduleID) === String(state().deal),
    )
    check(
      'one record page for Deal made',
      records.length === 1,
      JSON.stringify(records.map(p => p.title)),
    )
    const { page: p, placed } = checkLayout('Pipeline', state().pipeline)
    const columns = p.blocks.filter(b => b.kind === 'RecordOrganizer')
    check(
      'three columns, titled by the stages, each once',
      canon(columns.map(b => b.title)) === canon(['New', 'Won', 'Lost']),
      JSON.stringify(columns.map(b => b.title)),
    )
    const optionsOf3 = columns.map(b => b.options)
    check(
      'options: one module, grouped by Stage, a value each',
      canon(optionsOf3) ===
        canon(
          ['new', 'won', 'lost'].map(group => ({
            moduleID: state().deal,
            labelField: 'Name',
            descriptionField: 'Contact',
            filter: '',
            positionField: 'Rank',
            groupField: 'Stage',
            group,
            refreshRate: 0,
            showRefresh: false,
            magnifyOption: '',
            displayOption: 'sameTab',
            addRecordDisplayOption: '',
          })),
        ),
      JSON.stringify(optionsOf3),
    )
    const spots = columns.map(b => placed.find(x => String(x.blockID) === String(b.blockID))?.xywh)
    check(
      'placed side by side, a third of the screen each',
      canon(spots) ===
        canon([
          [0, 0, 16, 30],
          [16, 0, 16, 30],
          [32, 0, 16, 30],
        ]),
      JSON.stringify(spots),
    )
    save({ columns: Object.fromEntries(columns.map(b => [b.options.group, b.blockID])) })
  },
  { allowProblems: true },
)

drive('Tabs on Account: the two blocks in tabs, hidden on the page', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openBlock(page, state().account, 'Tabs')
  await next(page)
  check(
    'step 2: two blocks to put in tabs',
    (await checkValue(page, 'tabbable')) === '2 blocks to put in tabs',
    await checkValue(page, 'tabbable'),
  )
  await next(page)
  const counts = await optionsOf(page, select('count'))
  check(
    'step 3: two tabs; three and four need more blocks',
    canon(counts) ===
      canon([
        ['2 tabs', false],
        ['3 tabs — the page has only 2 blocks to put in them', true],
        ['4 tabs — the page has only 2 blocks to put in them', true],
      ]),
    JSON.stringify(counts),
  )
  const second = await optionsOf(page, select('tab1'))
  check(
    'step 3: tab 2 shows All deals; Intro is in tab 1 already',
    canon(second) ===
      canon([
        ['Intro · Content — in tab 1 already', true],
        ['All deals · RecordList', false],
      ]),
    JSON.stringify(second),
  )
  check(
    'step 3: tab titles start as the block titles',
    (await page.raw.locator(`${field('title0')} input`).inputValue()) === 'Intro' &&
      (await page.raw.locator(`${field('title1')} input`).inputValue()) === 'All deals',
  )
  await fill(page, 'title1', 'Deals')
  await shot(page, '04-tabs-step3')
  await step(page, 4)
  check(
    'step 4: lazy and across the top',
    (await switchOn(page, 'lazy')) && (await switchOn(page, 'top')),
  )
  await step(page, 5)
  check(
    'review: set up with',
    (await reviewValue(page, 'setup')) === '2 tabs: “Intro”, “Deals”',
    await reviewValue(page, 'setup'),
  )
  await applied(page)
  const { page: p, placed } = checkLayout('Account', state().account)
  const tabsBlocks = p.blocks.filter(b => b.kind === 'Tabs')
  check('one Tabs block', tabsBlocks.length === 1)
  const block = tabsBlocks[0]
  const s = state()
  check(
    'options: the two blocks, lazy, tabs across the top',
    canon(block?.options) ===
      canon({
        tabs: [
          { blockID: s.intro, title: 'Intro', lazy: true },
          { blockID: s.allDeals, title: 'Deals', lazy: true },
        ],
        style: {
          appearance: 'tabs',
          alignment: 'center',
          justify: 'justify',
          orientation: 'horizontal',
          position: 'start',
        },
        magnifyOption: '',
      }),
    JSON.stringify(block?.options),
  )
  const wrapped = [s.intro, s.allDeals].map(id => p.blocks.find(b => String(b.blockID) === id))
  check(
    'the wrapped blocks are hidden on the page, and keep their place on the layout',
    wrapped.every(b => b?.meta?.hidden === true) &&
      canon(wrapped.map(b => placed.find(x => String(x.blockID) === String(b.blockID))?.xywh)) ===
        canon([
          [0, 0, 48, 10],
          [0, 10, 48, 30],
        ]),
    JSON.stringify(wrapped.map(b => b?.meta)),
  )
  check(
    'the Tabs block takes the place they leave',
    canon(placed.find(x => String(x.blockID) === String(block?.blockID))?.xywh) ===
      canon([0, 0, 48, 30]),
  )
  save({ tabs: block?.blockID })
})

// Moves the mouse from `from` to `to` in 8px steps 25ms apart, as SortableJS
// in fallback mode needs to follow a drag.
async function paced(page, from, to) {
  const steps = Math.max(1, Math.ceil(Math.hypot(to.x - from.x, to.y - from.y) / 8))
  for (let i = 1; i <= steps; i++) {
    await page.raw.mouse.move(
      from.x + ((to.x - from.x) * i) / steps,
      from.y + ((to.y - from.y) * i) / steps,
    )
    await page.raw.waitForTimeout(25)
  }
}

drive(
  'the runtime draws the files, the board and the tabs',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 1200 })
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

    await page.open(`/compose/namespace/${ns()}/pages/${s.docs}`, { settle: 0 })
    check('File: the photo drawn as a picture', await has(s.file, 'img[alt="gate-photo.png"]'))
    check(
      'File: both names shown',
      await inBlock(
        s.file,
        /gate-photo\.png[\s\S]*site-rules\.txt|site-rules\.txt[\s\S]*gate-photo\.png/,
      ),
    )
    await shot(page, '05-runtime-file')

    await page.open(`/compose/namespace/${ns()}/pages/${s.pipeline}`, { settle: 0 })
    const card = '[data-organizer-card]'
    check(
      'RecordOrganizer: two cards in New, one in Won, one in Lost',
      (await has(s.columns.new, card, 2)) &&
        (await has(s.columns.won, card, 1)) &&
        (await has(s.columns.lost, card, 1)),
    )
    const boxes = await page.raw.evaluate(
      ids => ids.map(id => document.getElementById(id)?.getBoundingClientRect()),
      [s.columns.new, s.columns.won, s.columns.lost].map(String),
    )
    check(
      'RecordOrganizer: the columns sit side by side, left to right',
      boxes.every(b => b && Math.abs(b.top - boxes[0].top) < 2) &&
        boxes[0].left < boxes[1].left &&
        boxes[1].left < boxes[2].left,
      JSON.stringify(boxes.map(b => b && [Math.round(b.left), Math.round(b.top)])),
    )
    check(
      'RecordOrganizer: a card shows its name and its contact',
      await inBlock(s.columns.won, /Cobalt[\s\S]*Cy/),
    )
    await shot(page, '06-runtime-board')
    const acme = page.raw.locator(`[id="${s.columns.new}"] ${card}`, { hasText: 'Acme' })
    const target = page.raw.locator(`[id="${s.columns.won}"] ${card}`).first()
    const a = await acme.boundingBox()
    const b = await target.boundingBox()
    const organized = page.raw
      .waitForResponse(r => /organize/.test(r.url()) && r.request().method() === 'POST', {
        timeout: 20000,
      })
      .catch(() => null)
    const from = { x: a.x + a.width / 2, y: a.y + a.height / 2 }
    await page.raw.mouse.move(from.x, from.y)
    await page.raw.mouse.down()
    const to = { x: b.x + b.width / 2, y: b.y + b.height * 0.8 }
    await paced(page, from, to)
    await page.raw.mouse.up()
    const resp = await organized
    check('RecordOrganizer: dropping the card tells the server', !!resp && resp.ok())
    const moved = api('GET', `/compose/namespace/${ns()}/module/${s.deal}/record/${s.deals.Acme}`)
    const stage = (moved?.values || []).find(v => v.name === 'Stage')?.value
    check('RecordOrganizer: Acme dragged to Won is now Won', stage === 'won', String(stage))
    check(
      'RecordOrganizer: Won shows Acme, New keeps Birch',
      (await inBlock(s.columns.won, /Acme/)) && (await has(s.columns.new, card, 1)),
    )

    await page.open(`/compose/namespace/${ns()}/pages/${s.account}`, { settle: 0 })
    check('Tabs: two tabs, Intro and Deals', await inBlock(s.tabs, /Intro[\s\S]*Deals/))
    check(
      'Tabs: the first tab shows the intro',
      await inBlock(s.tabs, /Welcome to the account overview/),
    )
    const outside = await page.raw.evaluate(
      ([tabsID, ids]) => {
        const tabs = document.getElementById(tabsID)
        return ids.flatMap(id =>
          [...document.querySelectorAll(`[id="${id}"]`)].filter(el => !tabs?.contains(el)),
        ).length
      },
      [String(s.tabs), [s.intro, s.allDeals].map(String)],
    )
    check('Tabs: the wrapped blocks are drawn only inside the tabs', outside === 0, String(outside))
    await page.raw.locator(`[id="${s.tabs}"] [role="tab"]`, { hasText: 'Deals' }).click()
    check('Tabs: the Deals tab lists the deals', await inBlock(s.tabs, /Cobalt/))
    check(
      'Tabs: the intro is no longer shown',
      await holds(
        page,
        id => !/Welcome to the account overview/.test(document.getElementById(id)?.innerText || ''),
        String(s.tabs),
      ),
    )
    await shot(page, '07-runtime-tabs')
  },
  { allowProblems: true },
)
