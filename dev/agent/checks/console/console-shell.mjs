import { check, drive, expectPath } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import {
  deleteAfter,
  draftRevision,
  gone,
  holds,
  liveProject,
  mcp,
  saved,
  still,
  throwawayProject,
} from './_shared.mjs'

const P = '/projects'
const SP = checkDir()
mkdirSync(SP, { recursive: true })
const STATE = `${SP}/console-shell.state.json`
const ACTIVE = liveProject(`Live ${Date.now().toString(36)}`).projectID
const count = (page, sel) => page.raw.locator(sel).count()
const visible = (page, sel) => page.raw.locator(sel).first().isVisible()
const state = () => JSON.parse(readFileSync(STATE, 'utf8'))
const NAME = `Console drive ${Date.now().toString(36)}`

drive('landing lists every chain head and the members', async page => {
  await page.open(P, { until: '[data-test-id="project-grid"]' })
  await page.click('[data-test-id="scope-all"]')
  const cards = await count(page, '[data-test-id="project-grid"] > div')
  check('all scope shows cards', cards > 0, `${cards} cards`)
  check(
    'the live project card is there',
    await visible(page, `[data-test-id="project-card-${ACTIVE}"]`),
  )
  check(
    'the live project reads Live v1',
    (
      await page.text(
        `[data-test-id="project-card-${ACTIVE}"] [data-test-id="project-card-status"]`,
      )
    ).trim() === 'Live v1',
  )
  await page.click('[data-test-id="landing-tab-members"]', {
    until: '[data-test-id="members-table"]',
  })
  check(
    'members table has rows',
    (await count(page, '[data-test-id="members-table"] tbody tr')) > 0,
  )
})

drive('a new project is created on the backend and opens on Setup as v1 draft', async page => {
  await page.open(P, { until: '[data-test-id="landing-add"]' })
  await page.click('[data-test-id="landing-add"]', { until: '[data-test-id="summary-name"]' })
  const m = page.path().match(/^\/projects\/(\d+)\/setup\/summary$/)
  check('lands on /projects/<id>/setup/summary', !!m, `at ${page.path()}`)
  if (m) {
    writeFileSync(STATE, JSON.stringify({ projectID: m[1], name: NAME }))
    deleteAfter(m[1])
  }
  await page.fill('[data-test-id="summary-name"]', NAME)
  await page.fill('[data-test-id="summary-description"]', 'Created by the console drive suite')
  await page.click('[data-test-id="summary-save"]', {
    until: '[data-test-id="panel-status"][data-status="saved"]',
  })
  check(
    'fresh project is v1 draft',
    (await page.text('[data-test-id="topbar-version"]')).includes('v1 · Draft'),
  )
  check(
    'no read-only note on a draft',
    (await count(page, '[data-test-id="read-only-note"]')) === 0,
  )
})

drive('the new project persists, and edit renames it', async page => {
  const { projectID } = state()
  await page.open(P, { until: `[data-test-id="project-card-${projectID}"]` })
  await page.click('[data-test-id="scope-mine"]')
  check(
    'creator sees it under My projects',
    await visible(page, `[data-test-id="project-card-${projectID}"]`),
  )
  await page.click(`[data-test-id="project-edit-${projectID}"]`, {
    until: '[data-test-id="project-name"]',
  })
  await page.fill('[data-test-id="project-name"]', `${NAME} renamed`)
  await page.click('[data-test-id="project-submit"]', { settle: 0 })
  await gone(page, '[data-test-id="project-name"]')
  await page.open(P, { until: `[data-test-id="project-card-${projectID}"]` })
  check(
    'rename survives a reload',
    (await page.text(`[data-test-id="project-card-${projectID}"]`)).includes(`${NAME} renamed`),
  )
})

drive('stage and section clicks route the pane', async page => {
  const { projectID } = state()
  const base = `${P}/${projectID}`
  await page.open(`${base}/setup/members`, { until: '[data-test-id="stage-bar"]' })
  await page.click('[data-test-id="stage-govern"]', {
    until: '[data-test-id="section-residualRisk"]',
  })
  expectPath(page, `${base}/govern/sensitiveData`)
  await page.click('[data-test-id="section-residualRisk"]')
  expectPath(page, `${base}/govern/residualRisk`)
  check(
    'pane shows the section',
    (await page.text('[data-test-id="section-pane"] h2')) === 'Residual Risk',
  )
  await page.click('[data-test-id="stage-publish"]')
  expectPath(page, `${base}/publish`)
  await page.click('[data-test-id="stage-setup"]')
  expectPath(page, `${base}/setup/members`)
})

const navKeys = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id="section-nav"] [data-test-id^="section-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => !id.startsWith('section-count-') && id !== 'section-nav')
      .map(id => id.replace('section-', '')),
  )

drive('v4 nav: Setup lists ten sections in order with no Repository', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/setup/members`, { until: '[data-test-id="section-history"]' })
  const keys = await navKeys(page)
  const want = [
    'members',
    'gates',
    'auth',
    'encryption',
    'aiProviders',
    'infraProviders',
    'clients',
    'cdn',
    'connections',
    'history',
  ]
  check('setup nav in v4 order', JSON.stringify(keys) === JSON.stringify(want), keys.join())
  check(
    'no Repository in the nav',
    !(await page.text('[data-test-id="section-nav"]')).includes('Repository'),
  )
  check(
    'CDN reads Content Delivery Networks',
    (await page.text('[data-test-id="section-cdn"]')).includes('Content Delivery Networks'),
  )
  await page.click('[data-test-id="section-cdn"]', { until: '[data-test-id="section-pane"] h2' })
  check(
    'CDN pane titled',
    (await page.text('[data-test-id="section-pane"] h2')) === 'Content Delivery Networks',
  )
  check(
    'CDN placeholder carries its lead',
    (await page.text('[data-test-id="section-pane"]')).includes('content security policy'),
  )
  await page.click('[data-test-id="section-history"]')
  check(
    'MCP sessions pane titled',
    (await page.text('[data-test-id="section-pane"] h2')) === 'MCP sessions',
  )
  check(
    'History lead names the MCP server',
    (await page.text('[data-test-id="section-pane"]')).includes('@Human MCP server'),
  )
  await page.open(`${P}/${projectID}/setup/repository`, {
    until: '[data-test-id="section-members"]',
  })
  expectPath(page, `${P}/${projectID}/setup/members`)
})

drive('nav: Build opens on Data Layer and lists the design order', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/setup/members`, { until: '[data-test-id="stage-build"]' })
  await page.click('[data-test-id="stage-build"]', { until: '[data-test-id="section-dataLayer"]' })
  expectPath(page, `${P}/${projectID}/build/dataLayer`)
  const keys = await navKeys(page)
  const want = [
    'dataLayer',
    'connections',
    'automations',
    'agents',
    'roles',
    'permissions',
    'users',
    'pages',
    'customApp',
    'chatbots',
    'externalForms',
    'pwa',
    'other',
    'guide',
  ]
  check('build nav in design order', JSON.stringify(keys) === JSON.stringify(want), keys.join())
})

drive('nav: Govern lists the design order', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/govern/sensitiveData`, { until: '[data-test-id="section-dpia"]' })
  const keys = await navKeys(page)
  const want = [
    'sensitiveData',
    'dpia',
    'knowledgeBases',
    'aiSystems',
    'riskScenarios',
    'runtimeEnforcement',
    'monitoringRules',
    'residualRisk',
  ]
  check('govern nav in design order', JSON.stringify(keys) === JSON.stringify(want), keys.join())
  await page.click('[data-test-id="section-dpia"]')
  expectPath(page, `${P}/${projectID}/govern/dpia`)
  check('DPIA pane titled', (await page.text('[data-test-id="section-pane"] h2')) === 'DPIA')
  check(
    'DPIA placeholder carries its lead',
    (await page.text('[data-test-id="section-pane"]')).includes('Art. 35'),
  )
})

drive('an active project reads read-only and offers the change log', async page => {
  await page.open(`${P}/${ACTIVE}/build/pages`, { until: '[data-test-id="read-only-note"]' })
  check(
    'topbar names v1 as current',
    (await page.text('[data-test-id="topbar-version"]')).includes('v1 · Live'),
  )
  check('publish gone', (await count(page, '[data-test-id="stage-publish"]')) === 0)
  check('change log offered', await visible(page, '[data-test-id="stage-changelog"]'))
  await page.click('[data-test-id="version-picker"]', { until: `[data-test-id="version-v1"]` })
  check('picker lists the chain', (await count(page, '[data-test-id^="version-v"]')) >= 1)
})

// A draft holding one policy, one sensitive data entry and one risk scenario.
const DRAFT = throwawayProject(`Draft only ${Date.now().toString(36)}`).projectID
mcp('system_project_policy_create', {
  projectID: DRAFT,
  title: 'Acceptable use',
  category: 'use-conduct',
})
mcp('system_project_sensitive_data_create', {
  projectID: DRAFT,
  name: 'Contact details',
  category: 'personal',
  level: 'internal',
})
mcp('system_project_risk_scenario_create', {
  projectID: DRAFT,
  title: 'Wrong denial',
  severity: 'high',
})

drive('the topbar holds exactly Operations, Versions and View', async page => {
  await page.open(`${P}/${DRAFT}/setup/members`, { until: '[data-test-id="topbar-modes"]' })
  const ids = await page.raw.evaluate(() =>
    [...document.querySelectorAll('#topbar-title [data-test-id], #topbar-tools [data-test-id]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id =>
        /^(topbar-(operations|view|namespace|ask|ai|dashboard)|version-picker)$/.test(id),
      ),
  )
  check(
    'three topbar actions',
    JSON.stringify(ids.sort()) ===
      JSON.stringify(['topbar-operations', 'topbar-view', 'version-picker']),
    ids.join(','),
  )
  check(
    'version button names the open version',
    /^v\d+ · Draft$/.test((await page.text('[data-test-id="version-picker"]')).trim()),
    await page.text('[data-test-id="version-picker"]'),
  )
  check('button reads View', (await page.text('[data-test-id="topbar-view"]')).trim() === 'View')
  check(
    'no Companion or upload in the topbar',
    (await page.raw
      .locator('#topbar-title, #topbar-tools')
      .getByText(/Companion|Upload PDF/)
      .count()) === 0,
  )
})

drive(
  'the View menu lists Namespace, which opens the compose namespace in a new tab',
  async page => {
    await page.open(`${P}/${DRAFT}/setup/members`, { until: '[data-test-id="topbar-view"]' })
    check(
      'menu closed at rest',
      (await count(page, '[data-test-id="topbar-view-namespace"]')) === 0,
    )
    await page.click('[data-test-id="topbar-view"]', {
      until: '[data-test-id="topbar-view-namespace"]',
    })
    check('menu holds only Namespace', (await count(page, '[data-test-id^="topbar-view-"]')) === 1)
    check(
      'item reads Namespace',
      (await page.text('[data-test-id="topbar-view-namespace"]')).trim() === 'Namespace',
    )
    const item = page.raw.locator('[data-test-id="topbar-view-namespace"]')
    const href = await item.getAttribute('href')
    check(
      'namespace opens the compose namespace by id',
      /^\/compose\/namespace\/\d+$/.test(href || ''),
      href,
    )
    check('namespace opens a new tab', (await item.getAttribute('target')) === '_blank')
    await page.raw.screenshot({ path: `${SP}/view-menu.png`, fullPage: false })
    // A fresh tab cannot finish the login handshake in the harness, so the
    // check reads the document the tab first asked for.
    const navs = []
    const onRequest = r => r.isNavigationRequest() && navs.push(r.url())
    page.raw.context().on('request', onRequest)
    const [tab] = await Promise.all([
      page.raw.context().waitForEvent('page', { timeout: 10000 }),
      item.click(),
    ])
    await tab.waitForLoadState('domcontentloaded').catch(() => {})
    page.raw.context().off('request', onRequest)
    check(
      'click opens a new tab on the namespace',
      navs.some(u => new URL(u).pathname === href),
      navs.join(' '),
    )
    check(
      'the console stays where it was',
      page.path() === `${P}/${DRAFT}/setup/members`,
      page.path(),
    )
    await tab.close()
  },
)

drive('an active project lands on Operations with no stage bar', async page => {
  await page.open(`${P}/${ACTIVE}`, { until: '[data-test-id="section-overview"]' })
  expectPath(page, `${P}/${ACTIVE}/operations/overview`)
  check('no stage bar in operations', (await count(page, '[data-test-id="stage-bar"]')) === 0)
  check(
    'no read-only note in operations',
    (await count(page, '[data-test-id="read-only-note"]')) === 0,
  )
  check(
    'insights group shown',
    (await page.text('[data-test-id="section-nav"]')).toLowerCase().includes('insights'),
  )
  await page.click('[data-test-id="version-picker"]', { until: '[data-test-id="stage-bar"]' })
  expectPath(page, `${P}/${ACTIVE}/setup/members`)
  await page.click('[data-test-id="topbar-operations"]', {
    until: '[data-test-id="section-overview"]',
  })
  expectPath(page, `${P}/${ACTIVE}/operations/overview`)
})

// A live v1 with a v2 draft branched off it, under a long name.
const CHAIN_NAME = `Neighbourhood library access and lending programme ${Date.now().toString(36)}`
const CHAIN_LIVE = liveProject(CHAIN_NAME).projectID
const CHAIN_DRAFT = draftRevision(CHAIN_LIVE)

drive('the topbar names the open version, and Operations opens the live one', async page => {
  await page.open(`${P}/${CHAIN_DRAFT}/setup/members`, { until: '[data-test-id="stage-bar"]' })
  const lines = await page.raw.locator('[data-test-id="topbar-project-name"]').evaluate(el => {
    const lh = parseFloat(getComputedStyle(el).lineHeight)
    return Math.round(el.getBoundingClientRect().height / lh)
  })
  check('a long name sits on one line', lines === 1, `${lines} lines`)
  check(
    'the version is named only in its button',
    (await count(page, '[data-test-id="topbar-version"]')) === 1 &&
      (await count(page, '[data-test-id="version-picker"] [data-test-id="topbar-version"]')) === 1,
  )
  check(
    'button names the draft',
    (await page.text('[data-test-id="topbar-version"]')).trim() === 'v2 · Draft',
    await page.text('[data-test-id="topbar-version"]'),
  )
  await page.click('[data-test-id="topbar-operations"]', {
    until: '[data-test-id="section-overview"]',
  })
  expectPath(page, `${P}/${CHAIN_LIVE}/operations/overview`)
  check(
    'button names the live version',
    (await page.text('[data-test-id="topbar-version"]')).trim() === 'v1 · Live',
    await page.text('[data-test-id="topbar-version"]'),
  )
  await page.click('[data-test-id="version-picker"]', { until: '[data-test-id="stage-bar"]' })
  expectPath(page, `${P}/${CHAIN_DRAFT}/setup/members`)
  await page.click('[data-test-id="version-picker"]', { until: '[data-test-id="version-v1"]' })
  await page.click('[data-test-id="version-v1"]', {
    until: `[data-test-id="topbar-version"]:has-text("v1 · Live")`,
  })
  expectPath(page, `${P}/${CHAIN_LIVE}/setup/members`)
  check(
    'picking v1 renames the button',
    (await page.text('[data-test-id="topbar-version"]')).trim() === 'v1 · Live',
  )
  check(
    'members stay editable on the live version',
    (await page.raw.locator('[data-test-id="read-only-note"]').count()) === 0,
  )
  await page.open(`${P}/${CHAIN_LIVE}/context/policies`, {
    until: '[data-test-id="read-only-note"]',
  })
  check(
    'a section a draft defines is read-only there',
    (await page.raw.locator('[data-test-id="read-only-note"]').count()) === 1,
  )
})

drive('a draft-only project lands on Setup, and Operations opens the draft', async page => {
  await page.open(`${P}/${DRAFT}`, { until: '[data-test-id="stage-bar"]' })
  expectPath(page, `${P}/${DRAFT}/setup/members`)
  check(
    'operations enabled without a live version',
    await page.raw.locator('[data-test-id="topbar-operations"]').isEnabled(),
  )
  await page.click('[data-test-id="topbar-operations"]', {
    until: '[data-test-id="section-overview"]',
  })
  expectPath(page, `${P}/${DRAFT}/operations/overview`)
  check(
    'pill names the draft',
    /^v\d+ · Draft$/.test((await page.text('[data-test-id="topbar-version"]')).trim()),
    await page.text('[data-test-id="topbar-version"]'),
  )
  check(
    "no stage bar on the draft's operations",
    (await count(page, '[data-test-id="stage-bar"]')) === 0,
  )
  check(
    'manage sections listed',
    (await page.text('[data-test-id="section-nav"]')).includes('CATEGORIES'),
  )
  await page.click('[data-test-id="version-picker"]', { until: '[data-test-id="stage-bar"]' })
  expectPath(page, `${P}/${DRAFT}/setup/members`)
})

drive('a never-published new project opens Operations on its draft', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/setup/members`, {
    until: '[data-test-id="topbar-operations"]',
  })
  await page.click('[data-test-id="topbar-operations"]', {
    until: '[data-test-id="section-overview"]',
  })
  expectPath(page, `${P}/${projectID}/operations/overview`)
  check(
    'pill reads v1 · Draft',
    (await page.text('[data-test-id="topbar-version"]')).trim() === 'v1 · Draft',
  )
})

const recordId = page => new URL(page.raw.url()).searchParams.get('panel')

// Runs `act`, presses the header's Save when it is on, and waits for the
// register write that sets off (create or update).
const writes = async (page, act, path, what = 'a write') => {
  let seen = true
  const resp = page.raw
    .waitForResponse(
      r => ['POST', 'PUT'].includes(r.request().method()) && r.url().includes(path),
      { timeout: 10000 },
    )
    .catch(() => (seen = false))
  await act()
  const save = page.raw.locator(
    '[data-test-id="panel-header"] [data-test-id="panel-save"]:not([disabled])',
  )
  if (await save.count()) await save.click()
  await resp
  if (!seen) check(`${what} reached the server`, false, path)
  await saved(page)
}
const blur = (page, sel) => page.raw.locator(sel).blur()
// Types into a formatted text field the way a person does, so a line starting
// "1. " becomes a numbered list rather than literal text.
const typeInto = async (page, sel, text) => {
  await page.raw.locator(sel).click()
  await page.raw.keyboard.press('Control+A')
  await page.raw.keyboard.press('Delete')
  await page.raw.keyboard.type(text)
}
// Saves the open item when it has a change, and waits until it reads Saved.
const settled = async page => {
  await saved(page)
  await page.raw
    .locator('[data-test-id="panel-status"][data-status="saved"]')
    .waitFor({ timeout: 10000 })
}
const newId = async page => {
  await page.raw.waitForFunction(() => /panel=\d+/.test(location.search), null, { timeout: 10000 })
  return recordId(page)
}

// Register toolbar filters: open the Filter popover, choose an option of one
// filter, and close it again.
const OPTION = '.p-select-option, .p-multiselect-option'
const openFilters = async (page, prefix) => {
  if (!(await visible(page, `[data-test-id="${prefix}-filter-panel"]`))) {
    await page.click(`[data-test-id="${prefix}-filter"]`, {
      until: `[data-test-id="${prefix}-filter-panel"]`,
    })
  }
}
const closeFilters = async (page, prefix) => {
  await page.raw.keyboard.press('Escape')
  if (await visible(page, `[data-test-id="${prefix}-filter-panel"]`))
    await page.raw.mouse.click(2, 600)
  await page.raw
    .locator(`[data-test-id="${prefix}-filter-panel"]`)
    .waitFor({ state: 'hidden', timeout: 5000 })
  await still(page)
}
const filterOptions = async (page, prefix, key) => {
  await openFilters(page, prefix)
  await page.click(`[data-test-id="${prefix}-filter-${key}"]`, { until: OPTION })
  const texts = (await page.raw.locator(OPTION).allTextContents()).map(x =>
    x.replace(/\s+/g, ' ').trim(),
  )
  await closeFilters(page, prefix)
  return texts
}
const pickFilter = async (page, prefix, key, hasText) => {
  await openFilters(page, prefix)
  await page.click(`[data-test-id="${prefix}-filter-${key}"]`, { until: OPTION })
  await page.click(OPTION, hasText ? { hasText } : { nth: 0 })
  await closeFilters(page, prefix)
}
const chips = (page, prefix) => count(page, `[data-test-id^="${prefix}-chip-"]`)
const removeChip = (page, prefix, key) =>
  page.click(`[data-test-id="${prefix}-chip-${key}"] .p-chip-remove-icon`)

drive('a policy saves on Save, and only Save version adds a revision', async page => {
  const { projectID } = state()
  const url = `${P}/${projectID}/context/policies`
  await page.open(url, { until: '[data-test-id="policy-empty"], [data-test-id="policy-grid"]' })
  check(
    'register renders',
    (await count(page, '[data-test-id="policy-empty"], [data-test-id="policy-grid"]')) === 1,
  )
  await page.click('[data-test-id="policy-new"]', { until: '[data-test-id="policy-title"]' })
  check('record opens as ?panel=new', recordId(page) === 'new')
  check(
    'Save waits for a change',
    await page.raw.locator('[data-test-id="panel-save"]').isDisabled(),
  )
  await typeInto(
    page,
    '[data-test-id="policy-body"]',
    '1. Scope\nEvery automated decision is reviewable.',
  )
  await blur(page, '[data-test-id="policy-body"]')
  // A write that is not made shows nothing to wait for; this is the window it had.
  await page.raw.waitForTimeout(800)
  check(
    'nothing can be saved before it has a title',
    recordId(page) === 'new' &&
      (await count(page, '[data-test-id="panel-status"]')) === 0 &&
      (await page.raw.locator('[data-test-id="panel-save"]').isDisabled()),
  )
  await page.fill('[data-test-id="policy-title"]', 'Human Oversight Policy')
  await writes(
    page,
    () => blur(page, '[data-test-id="policy-title"]'),
    `/projects/${projectID}/policies/`,
    'the create',
  )
  const id = await newId(page)
  check('Save creates it and puts its id in the url', /^\d+$/.test(id || ''), `panel=${id}`)
  writeFileSync(STATE, JSON.stringify({ ...state(), policyID: id }))
  await settled(page)
  check(
    'header reads Saved with the time',
    /^Saved \d{1,2}:\d{2}/.test((await page.text('[data-test-id="panel-status"]')).trim()),
    await page.text('[data-test-id="panel-status"]'),
  )
  await page.click('[data-test-id="policy-owner"]', { until: '.p-select-option' })
  await writes(
    page,
    () => page.click('.p-select-option', { nth: 0 }),
    `/policies/${id}`,
    'the owner change',
  )
  await typeInto(
    page,
    '[data-test-id="policy-body"]',
    '1. Scope\nEvery automated decision is reviewable.\nReview\nA reviewer confirms each rejection.',
  )
  await writes(
    page,
    () => blur(page, '[data-test-id="policy-body"]'),
    `/policies/${id}`,
    'the body blur',
  )
  await settled(page)

  await page.open(`${url}?panel=${id}`, { until: '[data-test-id="policy-history"]' })
  check(
    'title persisted',
    (await page.raw.locator('[data-test-id="policy-title"]').inputValue()) ===
      'Human Oversight Policy',
  )
  check(
    'body persisted',
    (await page.raw.locator('[data-test-id="policy-body"]').innerText()).includes('Review'),
  )
  check('owner persisted', !(await page.text('[data-test-id="policy-owner"]')).includes('No owner'))
  check(
    'creation wrote the one 0.1 entry',
    (await count(page, '[data-test-id="policy-history"] li')) === 1 &&
      (await page.text('[data-test-id="policy-history"] li')).includes('Rev 0.1'),
  )

  check(
    'no status or version input',
    (await count(page, '#policy-status, [data-test-id="policy-app-version"]')) === 0,
  )
  check(
    'the header names no format or status',
    (await count(page, '[data-test-id="policy-status"]')) === 0 &&
      !/\b(Text|Draft)\b/.test(await page.text('[data-test-id="policy-panel"] > :first-child')),
  )
  await page.fill('[data-test-id="policy-title"]', 'Human Oversight Policy (EU)')
  await writes(
    page,
    () => blur(page, '[data-test-id="policy-title"]'),
    `/policies/${id}`,
    'the title blur',
  )
  await settled(page)
  await page.open(`${url}?panel=${id}`, { until: '[data-test-id="policy-history"]' })
  check(
    'title edit persisted',
    (await page.raw.locator('[data-test-id="policy-title"]').inputValue()) ===
      'Human Oversight Policy (EU)',
  )
  check(
    'a plain save added no revision',
    (await count(page, '[data-test-id="policy-history"] li')) === 1,
  )

  await page.click('[data-test-id="policy-save-version"]', {
    until: '[data-test-id="policy-version-note"]',
  })
  check(
    'note defaults to Updated',
    (await page.raw.locator('[data-test-id="policy-version-note"]').inputValue()) === 'Updated',
  )
  check(
    'the form names the next revision',
    (await page.text('[data-test-id="policy-version-form"]')).includes('Rev 0.2'),
  )
  await page.fill('[data-test-id="policy-version-note"]', 'Reviewed with legal')
  await writes(
    page,
    () => page.click('[data-test-id="policy-version-confirm"]'),
    `/policies/${id}`,
    'the version save',
  )
  await settled(page)
  await page.open(`${url}?panel=${id}`, { until: '[data-test-id="policy-history"]' })
  check(
    'Save version added exactly one revision',
    (await count(page, '[data-test-id="policy-history"] li')) === 2,
  )
  const top = await page.text('[data-test-id="policy-history"] li')
  check(
    'newest revision is 0.2 with the note',
    top.includes('Rev 0.2') && top.includes('Reviewed with legal'),
    top,
  )

  await page.click('[data-test-id="panel-back"]', { until: `[data-test-id="policy-card-${id}"]` })
  check(
    'card names no format, status or version',
    !/\b(Text|Draft)\b/.test(await page.text(`[data-test-id="policy-card-${id}"]`)),
  )
  check('policies offer no filter', (await count(page, '[data-test-id="policy-filter"]')) === 0)
  check(
    'header counts policies',
    /^\d+ polic(y|ies)$/.test((await page.text('[data-test-id="policy-counts"]')).trim()),
  )
  check(
    'no category chips or status select',
    (await count(
      page,
      '[data-test-id="policy-category"], [data-test-id="policy-status-filter"]',
    )) === 0,
  )
})

drive('a register entry with two locations saves and survives a reload', async page => {
  const { projectID } = state()
  const url = `${P}/${projectID}/context/sensitiveData`
  const path = `/projects/${projectID}/sensitive-data/`
  await page.open(url, { until: '[data-test-id="sdr-empty"], [data-test-id="sdr-grid"]' })
  await page.click('[data-test-id="sdr-new"]', { until: '[data-test-id="sdr-name"]' })
  check(
    'Save waits for a change',
    await page.raw.locator('[data-test-id="panel-save"]').isDisabled(),
  )
  await page.fill('[data-test-id="sdr-name"]', 'Customer email address')
  await writes(page, () => blur(page, '[data-test-id="sdr-name"]'), path, 'the create')
  const id = await newId(page)
  check('the name blur creates the entry', /^\d+$/.test(id || ''), `panel=${id}`)
  writeFileSync(STATE, JSON.stringify({ ...state(), sensitiveDataID: id }))
  await page.fill('[data-test-id="sdr-subject"]', 'Customers')
  await page.click('[data-test-id="sdr-level"]', { until: '.p-select-option' })
  await page.click('.p-select-option', { hasText: 'Restricted' })
  await page.click('[data-test-id="sdr-add-location"]', {
    until: '[data-test-id="sdr-location-0-place"]',
  })
  await page.fill('[data-test-id="sdr-location-0-place"]', 'Contact module')
  await page.fill('[data-test-id="sdr-location-0-field"]', 'contact.email')
  await page.click('[data-test-id="sdr-add-location"]', {
    until: '[data-test-id="sdr-location-1-place"]',
  })
  await page.click('[data-test-id="sdr-location-1-kind"]', { until: '.p-select-option' })
  await page.click('.p-select-option', { hasText: 'Prompt' })
  await page.fill('[data-test-id="sdr-location-1-place"]', 'Support agent')
  await page.fill('[data-test-id="sdr-roles-input"]', 'Support lead')
  await page.raw.keyboard.press('Enter')
  await page.fill('[data-test-id="sdr-retention"]', '24 months after last contact')
  await page.click('[data-test-id="sdr-mark-reviewed"]')
  await settled(page)
  await page.open(`${url}?panel=${id}`, { until: '[data-test-id="sdr-location-1"]' })
  check(
    'name persisted',
    (await page.raw.locator('[data-test-id="sdr-name"]').inputValue()) === 'Customer email address',
  )
  check(
    'subject persisted',
    (await page.raw.locator('[data-test-id="sdr-subject"]').inputValue()) === 'Customers',
  )
  check(
    'retention persisted',
    (await page.raw.locator('[data-test-id="sdr-retention"]').inputValue()) ===
      '24 months after last contact',
  )
  check(
    'first location field persisted',
    (await page.raw.locator('[data-test-id="sdr-location-0-field"]').inputValue()) ===
      'contact.email',
  )
  check(
    'two locations persisted',
    (await count(page, '[data-test-id^="sdr-location-"][data-test-id$="-place"]')) === 2,
  )
  check(
    'second location is a prompt',
    (await page.text('[data-test-id="sdr-location-1"]')).includes('Prompt · Support agent'),
  )
  check(
    'role tag persisted',
    (await page.text('[data-test-id="sdr-roles"]')).includes('Support lead'),
  )
  check(
    'review date persisted',
    !(await page.text('[data-test-id="sdr-reviewed"]')).includes('Never'),
  )
  await page.click('[data-test-id="panel-back"]', { until: `[data-test-id="sdr-card-${id}"]` })
  check(
    'card counts two locations',
    (
      await page.text(`[data-test-id="sdr-card-${id}"] [data-test-id="sdr-card-locations"]`)
    ).includes('2 locations'),
  )
  check(
    'card level is Restricted',
    (await page.text(`[data-test-id="sdr-card-${id}"] [data-test-id="sdr-card-level"]`)) ===
      'Restricted',
  )
  check(
    'explainer is one box of three parts',
    (await count(page, '[data-test-id="sdr-explainer"] > div')) === 3,
  )
  const levels = await filterOptions(page, 'sdr', 'level')
  check(
    'level options carry counts',
    levels.some(x => /^Restricted\s*\d+$/.test(x)),
    levels.join(','),
  )
  await pickFilter(page, 'sdr', 'level', 'Confidential')
  check('confidential level hides it', (await count(page, `[data-test-id="sdr-card-${id}"]`)) === 0)
  await pickFilter(page, 'sdr', 'level', 'Restricted')
  check('restricted level shows it', (await count(page, `[data-test-id="sdr-card-${id}"]`)) === 1)
  check(
    'one level chip',
    (await chips(page, 'sdr')) === 1 &&
      (await page.text('[data-test-id="sdr-chip-level"]')).includes('Restricted'),
  )
})

drive("the category select shows each option's icon, in the record and the filter", async page => {
  const { projectID, sensitiveDataID: id } = state()
  const url = `${P}/${projectID}/context/sensitiveData`
  await page.open(`${url}?panel=${id}`, { until: '[data-test-id="sdr-category"]' })
  check(
    'the chosen category shows its icon',
    (await count(page, '[data-test-id="sdr-category"] .pi-user')) === 1,
  )
  await page.click('[data-test-id="sdr-category"]', { until: '.p-select-option' })
  check(
    'Personal data shows its icon in the list',
    (await page.raw
      .locator('.p-select-option', { hasText: 'Personal data' })
      .locator('.pi-user')
      .count()) === 1,
  )
  check(
    'every category option has an icon',
    (await page.raw.locator('.p-select-option [data-test-id="option-icon"]').count()) ===
      (await count(page, '.p-select-option')),
  )
  await page.raw.keyboard.press('Escape')
  await page.click('[data-test-id="sdr-location-0-kind"]', { until: '.p-select-option' })
  check(
    'location kinds show their icons',
    (await page.raw
      .locator('.p-select-option', { hasText: 'Database field' })
      .locator('.pi-database')
      .count()) === 1,
  )
  await page.raw.keyboard.press('Escape')
  await page.click('[data-test-id="panel-back"]', { until: `[data-test-id="sdr-card-${id}"]` })
  await openFilters(page, 'sdr')
  await page.click('[data-test-id="sdr-filter-category"]', { until: OPTION })
  check(
    'the category filter shows Personal data with its icon',
    (await page.raw.locator(OPTION, { hasText: 'Personal data' }).locator('.pi-user').count()) ===
      1,
  )
})

drive(
  'a refused save says so and saves on Retry',
  async page => {
    const { projectID, sensitiveDataID: id } = state()
    await page.open(`${P}/${projectID}/context/sensitiveData?panel=${id}`, {
      until: '[data-test-id="sdr-source"]',
    })
    const refuse = r =>
      r.request().method() === 'PUT'
        ? r.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify({ error: { message: 'Refused by the drive suite' } }),
          })
        : r.continue()
    await page.raw.route(`**/projects/${projectID}/sensitive-data/${id}`, refuse)
    await page.fill('[data-test-id="sdr-source"]', 'CRM import')
    await page.click('[data-test-id="panel-save"]')
    await page.raw
      .locator('[data-test-id="panel-status"][data-status="error"]')
      .waitFor({ timeout: 10000 })
    check(
      "header reads Couldn't save — Retry",
      /Couldn't save\s*—\s*Retry/.test(
        (await page.text('[data-test-id="panel-status"]')).replace(/\s+/g, ' '),
      ),
      await page.text('[data-test-id="panel-status"]'),
    )
    await page.raw.unroute(`**/projects/${projectID}/sensitive-data/${id}`)
    await writes(
      page,
      () => page.click('[data-test-id="panel-retry"]'),
      `/sensitive-data/${id}`,
      'the retry',
    )
    await settled(page)
    await page.open(`${P}/${projectID}/context/sensitiveData?panel=${id}`, {
      until: '[data-test-id="sdr-source"]',
    })
    check(
      'the retried edit persisted',
      (await page.raw.locator('[data-test-id="sdr-source"]').inputValue()) === 'CRM import',
    )
  },
  { allowProblems: true },
)

for (const [section, prefix] of [
  ['policies', 'policy'],
  ['sensitiveData', 'sdr'],
  ['riskScenarios', 'risk'],
]) {
  drive(
    `${section}: Cards/List toggles, is remembered, and a list row opens the record`,
    async page => {
      const url = `${P}/${DRAFT}/context/${section}`
      await page.open(url, { until: `[data-test-id="${prefix}-grid"]` })
      check('cards by default', (await count(page, `[data-test-id="${prefix}-table"]`)) === 0)
      await page.click('[data-test-id="view-list"]', { until: `[data-test-id="${prefix}-table"]` })
      check('list replaces the cards', (await count(page, `[data-test-id="${prefix}-grid"]`)) === 0)
      const rows = await count(page, `[data-test-id^="${prefix}-row-"]`)
      check('list has a row per record', rows > 0, `${rows} rows`)
      await page.open(url, { until: `[data-test-id="${prefix}-table"]` })
      check('list is remembered across a reload', true)
      const rowId = (
        await page.raw
          .locator(`[data-test-id^="${prefix}-row-"]`)
          .first()
          .getAttribute('data-test-id')
      ).replace(`${prefix}-row-`, '')
      await page.click(`[data-test-id="${prefix}-row-${rowId}"]`, {
        until: '[data-test-id="panel-back"]',
      })
      check('row opens its record', new URL(page.raw.url()).searchParams.get('panel') === rowId)
      check('toggle hidden on a record', (await count(page, '[data-test-id="view-list"]')) === 0)
      await page.click('[data-test-id="panel-back"]', {
        until: `[data-test-id="${prefix}-table"]`,
      })
      await page.click('[data-test-id="view-cards"]', { until: `[data-test-id="${prefix}-grid"]` })
      check('back to cards', (await count(page, `[data-test-id="${prefix}-table"]`)) === 0)
    },
  )
}

const REGISTERS = [
  ['policies', 'policy', ['policy-new'], []], // policies have the search only
  ['sensitiveData', 'sdr', ['sdr-new'], ['category', 'level']],
  ['riskScenarios', 'risk', ['risk-add'], ['kind', 'severity']],
]

for (const [section, prefix, create, [first, second]] of REGISTERS) {
  drive(
    `${section}: the toolbar has New on the left and the search last on the right`,
    async page => {
      await page.open(`${P}/${DRAFT}/context/${section}`, {
        until: `[data-test-id="${prefix}-grid"]`,
      })
      for (const id of create)
        check(
          `${id} sits in the toolbar's left group`,
          (await count(
            page,
            `[data-test-id="${prefix}-toolbar-actions"] [data-test-id="${id}"]`,
          )) === 1,
        )
      const tools = await page.raw
        .locator(`[data-test-id="${prefix}-toolbar-tools"] > *`)
        .evaluateAll(els =>
          els.map(
            e =>
              e.getAttribute('data-test-id') ||
              e.querySelector('[data-test-id]')?.getAttribute('data-test-id'),
          ),
        )
      check(
        'right group is Filter, if any, then search',
        JSON.stringify(tools) ===
          JSON.stringify([...(first ? [`${prefix}-filter`] : []), `${prefix}-search`]),
        tools.join(','),
      )
      const box = sel => page.raw.locator(sel).first().boundingBox()
      const [bar, add, search] = [
        // The row inside the toolbar: in the pane the toolbar carries padding.
        await box(`[data-test-id="${prefix}-toolbar"] > div`),
        await box(`[data-test-id="${create[0]}"]`),
        await box(`[data-test-id="${prefix}-search"]`),
      ]
      check('New starts the bar', Math.abs(add.x - bar.x) < 2, `${add.x} vs ${bar.x}`)
      check(
        'search ends the bar',
        Math.abs(search.x + search.width - (bar.x + bar.width)) < 2,
        `${search.x + search.width} vs ${bar.x + bar.width}`,
      )
      check(
        'no dashed create card',
        (await count(
          page,
          `[data-test-id$="create-card"], [data-test-id="${prefix}-grid"] .border-dashed`,
        )) === 0,
      )
      await page.click('[data-test-id="view-list"]', { until: `[data-test-id="${prefix}-table"]` })
      check(
        'the list view keeps the same toolbar',
        (await count(
          page,
          `[data-test-id="${prefix}-toolbar-actions"] [data-test-id="${create[0]}"]`,
        )) === 1 && (await count(page, `[data-test-id="${prefix}-search"]`)) === 1,
      )
      await page.click('[data-test-id="view-cards"]', { until: `[data-test-id="${prefix}-grid"]` })
    },
  )

  if (first)
    drive(
      `${section}: a popover filter shows a chip, the chip clears it, Reset clears all`,
      async page => {
        await page.open(`${P}/${DRAFT}/context/${section}`, {
          until: `[data-test-id="${prefix}-grid"]`,
        })
        const all = (await page.text(`[data-test-id="${prefix}-shown"]`)).trim()
        check(
          'no chips or Reset to start',
          (await chips(page, prefix)) === 0 &&
            (await count(page, `[data-test-id="${prefix}-reset"]`)) === 0,
        )
        await pickFilter(page, prefix, first)
        check(
          'the filter shows a chip',
          (await chips(page, prefix)) === 1 &&
            (await visible(page, `[data-test-id="${prefix}-chip-${first}"]`)),
        )
        await removeChip(page, prefix, first)
        check(
          'removing the chip clears the filter',
          (await chips(page, prefix)) === 0 &&
            (await page.text(`[data-test-id="${prefix}-shown"]`)).trim() === all,
        )
        await pickFilter(page, prefix, first)
        if (second) await pickFilter(page, prefix, second)
        check('a chip per filter', (await chips(page, prefix)) === (second ? 2 : 1))
        await page.click(`[data-test-id="${prefix}-reset"]`)
        check(
          'Reset clears all',
          (await chips(page, prefix)) === 0 &&
            (await page.text(`[data-test-id="${prefix}-shown"]`)).trim() === all,
          await page.text(`[data-test-id="${prefix}-shown"]`),
        )
      },
    )
}

const FW = 'biodiversity-framework'

drive(
  'a custom framework is built and a harm and a benefit scenario written against it',
  async page => {
    const { projectID } = state()
    const url = `${P}/${projectID}/context/riskScenarios`
    await page.open(url, { until: '[data-test-id="framework-tab-rights"]' })
    check(
      'built-in framework tab shown',
      (await page.text('[data-test-id="framework-tab-rights"]')).includes('Fundamental Rights'),
    )
    await page.click('[data-test-id="framework-new"]', { until: '[data-test-id="fw-name"]' })
    check(
      'a new framework opens in the pane',
      new URL(page.raw.url()).searchParams.get('frameworkPanel') === 'new' &&
        (await page.text('[data-test-id="panel-title"]')).trim() === 'New scenario framework' &&
        (await count(page, '[data-test-id="pane-header"]')) === 0,
    )
    await page.fill('[data-test-id="fw-name"]', 'Biodiversity Framework')
    check(
      'handle follows the name',
      (await page.raw.locator('[data-test-id="fw-handle"]').inputValue()) === FW,
    )
    await page.fill('[data-test-id="fw-short"]', 'Biodiversity')
    await page.fill(
      '[data-test-id="fw-values"]',
      'Land | Habitat integrity | GBF Target 1\nWater | River flow',
    )
    await page.fill('[data-test-id="fw-parties"]', 'Local communities\nLandowners')
    await page.fill(
      '[data-test-id="fw-groups"]',
      'Indigenous peoples — free, prior and informed consent applies',
    )
    await page.fill(
      '[data-test-id="fw-triggersHarm"]',
      'Under-mapped habitat — survey gaps\nStale imagery',
    )
    await page.fill('[data-test-id="fw-vectorsHarm"]', 'Scale — one error repeated across regions')
    await page.fill(
      '[data-test-id="fw-triggersBenefit"]',
      'Weekly detection — clearance caught early',
    )
    await page.fill('[data-test-id="fw-vectorsBenefit"]', 'Early detection')
    check(
      'a new framework starts on the sitemap with no colour',
      (await page.raw.locator('[data-test-id="fw-icon-sitemap"]').getAttribute('aria-pressed')) ===
        'true' &&
        (await page.raw.locator('[data-test-id="fw-color-none"]').getAttribute('aria-pressed')) ===
          'true',
    )
    await page.click('[data-test-id="fw-icon-sun"]')
    await page.click('[data-test-id="fw-color-emerald"]')
    await page.click('[data-test-id="fw-save"]')
    await holds(page, fw => new URLSearchParams(location.search).get('frameworkPanel') === fw, FW)
    check(
      'saved, the pane moves onto it',
      (await page.text('[data-test-id="panel-title"]')).trim() === 'Biodiversity Framework',
    )
    await page.click('[data-test-id="fw-back"]', { until: `[data-test-id="framework-tab-${FW}"]` })
    check('new framework is selected', new URL(page.raw.url()).searchParams.get('framework') === FW)
    check(
      'the tab carries the chosen icon in its colour',
      (await count(
        page,
        `[data-test-id="framework-tab-${FW}"] [data-test-id="framework-tab-icon"].bg-emerald-600 .pi-sun`,
      )) === 1,
    )
    await page.click('[data-test-id="risk-add"]', { until: '[data-test-id="risk-add-harm"]' })
    check(
      'the new-scenario menu offers both kinds with their icons',
      (await count(page, '[data-test-id="risk-add-harm"] .pi-exclamation-triangle')) === 1 &&
        (await count(page, '[data-test-id="risk-add-benefit"] .pi-arrow-up-right')) === 1,
    )
    await page.raw.keyboard.press('Escape')

    const path = `/projects/${projectID}/fria-scenarios/`
    await page.click('[data-test-id="risk-add"]', { until: '[data-test-id="risk-add-harm"]' })
    await page.click('[data-test-id="risk-add-harm"]', { until: '[data-test-id="risk-title"]' })
    check(
      'Save waits for a change',
      await page.raw.locator('[data-test-id="panel-save"]').isDisabled(),
    )
    await page.fill('[data-test-id="risk-title"]', 'Under-mapped habitat scored low-risk')
    await writes(page, () => blur(page, '[data-test-id="risk-title"]'), path, 'the create')
    const harm = await newId(page)
    check('Save creates the harm scenario', /^\d+$/.test(harm || ''), `panel=${harm}`)
    await page.fill(
      '[data-test-id="risk-description"]',
      'Survey gaps lead the model to clear land that holds rare habitat.',
    )
    await page.click('[data-test-id="risk-severity-high"]')
    await page.click('[data-test-id="risk-triggers-option"]', { hasText: 'Under-mapped habitat' })
    await page.click('[data-test-id="risk-parties-option"]', { hasText: 'Local communities' })
    await page.click('[data-test-id="risk-values-option"]', { hasText: 'Habitat integrity' })
    await settled(page)

    await page.click('[data-test-id="panel-back"]', {
      until: `[data-test-id="risk-card-${harm}"]`,
    })
    await page.click('[data-test-id="risk-add"]', { until: '[data-test-id="risk-add-benefit"]' })
    await page.click('[data-test-id="risk-add-benefit"]', { until: '[data-test-id="risk-title"]' })
    check(
      'benefit offers the benefit enablers',
      (await page.text('[data-test-id="risk-triggers"]')).includes('Weekly detection'),
    )
    check(
      'benefit severity reads as magnitude',
      (await page.text('[data-test-id="risk-severity-pick"]')).includes('Transformative'),
    )
    await page.fill('[data-test-id="risk-title"]', 'Weekly clearance detection')
    await writes(
      page,
      () => page.click('[data-test-id="risk-severity-medium"]'),
      path,
      'the create',
    )
    const benefit = await newId(page)
    check('benefit scenario created', /^\d+$/.test(benefit || ''), `panel=${benefit}`)
    await page.click('[data-test-id="risk-triggers-option"]', { hasText: 'Weekly detection' })
    await settled(page)
    await page.raw
      .locator('[data-test-id="risk-description"]')
      .fill('Weekly imagery catches clearance early.')
    // Left through browser history unsaved: the pane asks first and stays.
    const before = page.raw.url()
    await page.raw.goBack()
    await page.raw.locator('[data-test-id="panel-discard-confirm"]').waitFor({ timeout: 10000 })
    await page.raw.locator('[data-test-id="panel-keep-editing"]').click()
    check('keep editing stays on the scenario', recordId(page) === benefit, page.raw.url())
    check('the URL did not move', page.raw.url() === before, page.raw.url())
    await writes(
      page,
      () => page.raw.locator('[data-test-id="panel-save"]').click(),
      `/fria-scenarios/${benefit}`,
      'the description save',
    )
    await page.raw.goBack()
    writeFileSync(STATE, JSON.stringify({ ...state(), harmID: harm, benefitID: benefit }))

    await page.open(`${url}?framework=${FW}`, { until: `[data-test-id="risk-card-${benefit}"]` })
    check(
      'both scenarios listed after reload',
      (await count(page, '[data-test-id="risk-grid"] > button')) === 2,
    )
    check(
      'framework tab counts two',
      (await page.text(`[data-test-id="framework-tab-${FW}"]`)).includes('2'),
    )
    check(
      'icon and colour persisted',
      (await count(
        page,
        `[data-test-id="framework-tab-${FW}"] [data-test-id="framework-tab-icon"].bg-emerald-600 .pi-sun`,
      )) === 1,
    )
    check(
      'the rights tab keeps the shield',
      (await count(page, '[data-test-id="framework-tab-rights"] .pi-shield')) === 1,
    )
    await openFilters(page, 'risk')
    await page.click('[data-test-id="risk-filter-kind"]', { until: OPTION })
    check(
      'kind options carry the kind icons',
      (await page.raw
        .locator(OPTION, { hasText: 'Harm' })
        .locator('.pi-exclamation-triangle')
        .count()) === 1 &&
        (await page.raw
          .locator(OPTION, { hasText: 'Benefit' })
          .locator('.pi-arrow-up-right')
          .count()) === 1,
    )
    await closeFilters(page, 'risk')
    check(
      "severity options are the ones present, in each kind's words",
      JSON.stringify(await filterOptions(page, 'risk', 'severity')) ===
        JSON.stringify(['High', 'Moderate']),
    )
    check(
      'card meta counts parties and commitments',
      (
        await page.text(`[data-test-id="risk-card-${harm}"] [data-test-id="risk-card-meta"]`)
      ).includes('1 party · 1 commitment'),
    )
    await pickFilter(page, 'risk', 'severity', 'Moderate')
    check(
      'benefit severity filters to the benefit',
      (await count(page, '[data-test-id="risk-grid"] > button')) === 1,
    )
    await removeChip(page, 'risk', 'severity')
    await pickFilter(page, 'risk', 'kind', 'Harm')
    check(
      'harm filter leaves one',
      (await count(page, '[data-test-id="risk-grid"] > button')) === 1,
    )
    await page.open(`${url}?framework=${FW}&panel=${harm}`, {
      until: '[data-test-id="risk-triggers"]',
    })
    check(
      'trigger selection persisted',
      (await page.raw
        .locator('[data-test-id="risk-triggers-option"][aria-pressed="true"]')
        .count()) === 1,
    )
    check(
      'value selection persisted',
      (await page.text('[data-test-id="risk-values"] [aria-pressed="true"]')).includes(
        'Habitat integrity',
      ),
    )
    check(
      'severity persisted',
      (await page.raw
        .locator('[data-test-id="risk-severity-high"]')
        .getAttribute('aria-pressed')) === 'true',
    )
    check(
      'description persisted',
      (await page.raw.locator('[data-test-id="risk-description"]').innerText()).startsWith(
        'Survey gaps',
      ),
    )
    await page.open(`${url}?framework=${FW}&panel=${benefit}`, {
      until: '[data-test-id="risk-description"]',
    })
    check(
      'the description kept on Keep editing and saved on Save was written',
      (await page.raw.locator('[data-test-id="risk-description"]').innerText()).trim() ===
        'Weekly imagery catches clearance early.',
    )
  },
)

drive('Govern shows the same risk register', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/govern/riskScenarios?framework=${FW}`, {
    until: '[data-test-id="risk-grid"]',
  })
  check(
    'govern lists the two scenarios',
    (await count(page, '[data-test-id="risk-grid"] > button')) === 2,
  )
  await page.click('[data-test-id="framework-tab-rights"]')
  await page.click('[data-test-id="risk-add"]', { until: '[data-test-id="risk-add-harm"]' })
  await page.click('[data-test-id="risk-add-harm"]', { until: '[data-test-id="risk-values"]' })
  check(
    'built-in framework offers the Charter rights',
    (await page.text('[data-test-id="risk-values"]')).includes('Human Dignity'),
  )
})

drive('the framework editor explains its line formats', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/context/riskScenarios`, {
    until: '[data-test-id="framework-new"]',
  })
  await page.click('[data-test-id="framework-new"]', { until: '[data-test-id="fw-values"]' })
  check(
    'values hint keeps its pipes',
    (await page.text('[data-test-id="framework-panel"]')).includes(
      'chapter | commitment | reference',
    ),
  )
})

drive('a non-draft version offers no writes in Policies and Risk', async page => {
  const base = `${P}/${ACTIVE}/context`
  await page.open(`${base}/policies`, {
    until: '[data-test-id="policy-empty"], [data-test-id="policy-grid"]',
  })
  check('read-only note shown', await visible(page, '[data-test-id="read-only-note"]'))
  check('no new policy', (await count(page, '[data-test-id="policy-new"]')) === 0)
  await page.open(`${base}/policies?panel=new`, { until: '[data-test-id="policy-title"]' })
  check(
    'policy fields disabled',
    await page.raw.locator('[data-test-id="policy-title"]').isDisabled(),
  )
  check(
    'no save status on a non-draft',
    (await count(page, '[data-test-id="panel-status"]')) === 0,
  )
  check(
    'no save version on a non-draft',
    (await count(page, '[data-test-id="policy-save-version"]')) === 0,
  )
  await page.open(`${base}/sensitiveData`, {
    until: '[data-test-id="sdr-empty"], [data-test-id="sdr-grid"]',
  })
  check('no new register entry', (await count(page, '[data-test-id="sdr-new"]')) === 0)
  await page.open(`${base}/sensitiveData?panel=new`, { until: '[data-test-id="sdr-name"]' })
  check('entry fields disabled', await page.raw.locator('[data-test-id="sdr-name"]').isDisabled())
  check('no add location', (await count(page, '[data-test-id="sdr-add-location"]')) === 0)
  await page.open(`${base}/riskScenarios`, { until: '[data-test-id="framework-tab-rights"]' })
  check('no new framework', (await count(page, '[data-test-id="framework-new"]')) === 0)
  check('no add scenario', (await count(page, '[data-test-id="risk-add"]')) === 0)
})

drive('manage uses the grouped nav', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/manage`, { until: '[data-test-id="section-count-incidents"]' })
  expectPath(page, `${P}/${projectID}/manage/overview`)
  check(
    'incidents counts zero on a new project',
    (await page.text('[data-test-id="section-count-incidents"]')) === '0',
  )
  check(
    'categories heading shown',
    (await page.text('[data-test-id="section-nav"]')).includes('CATEGORIES'),
  )
})

drive('unknown stage falls back to setup', async page => {
  const { projectID } = state()
  await page.open(`${P}/${projectID}/bogus/nothing`, { until: '[data-test-id="stage-bar"]' })
  expectPath(page, `${P}/${projectID}/setup/members`)
})

drive(
  'an unknown project says so',
  async page => {
    await page.open(`${P}/1/setup/members`, { until: 'text=This project does not exist' })
    check('not-found shown', (await page.text('body')).includes('This project does not exist'))
  },
  { allowProblems: true },
)

drive('global admin leaves for the admin section', async page => {
  await page.open(P, { until: '[data-test-id="landing-global-admin"]' })
  await page.click('[data-test-id="landing-global-admin"]', { settle: 0 })
  await page.raw
    .waitForURL(u => u.pathname.startsWith('/admin'), { timeout: 20000 })
    .catch(() => {})
  check('lands in /admin', page.path().startsWith('/admin'), `at ${page.path()}`)
})

drive('the registry url /project reaches the landing', async page => {
  await page.open('/project', { until: '[data-test-id="project-grid"]' })
  expectPath(page, '/projects')
})
