import { check, drive } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync } from 'node:fs'
import {
  applied,
  gone,
  openCompanion as open,
  pickerEmpty,
  pickUser,
  step,
  throwawayProject,
  suiteUser,
} from './_shared.mjs'

// Setup › Project roles and members, end to end on a throwaway project.
const SP = checkDir()
mkdirSync(SP, { recursive: true })
// ROLES_PROJECT, or a throwaway project made on first use.
let project = process.env.ROLES_PROJECT
const path = () => {
  project ||= throwawayProject(`Roles drive ${Date.now().toString(36)}`).projectID
  return `/projects/${project}/setup/members`
}
const { id: USER, name: USER_NAME } = suiteUser()
const ROLES = [
  'organisation-owner',
  'project-owner',
  'builder',
  'governance-owner',
  'executive-authority',
  'data-protection-officer',
]
const tid = id => `[data-test-id="${id}"]`
const count = (page, sel) => page.raw.locator(sel).count()
// A role card's member count, from its avatar stack; a role nobody holds has none.
const memberCount = async (page, role) =>
  (await count(page, tid(`role-holders-${role}`)))
    ? (await page.text(`${tid(`role-holders-${role}`)} [data-avatar-part="label"]`)).trim()
    : '0 members'
// A stage chip as "<Stage> <caps>": its name, then the abbreviation of each
// capability icon it shows, or its words (None) when it shows none.
const ABBR = { read: 'R', edit: 'E', request: 'RA', grant: 'GA' }
const chip = async (page, role, stage) => {
  const sel = tid(`role-chip-${role}-${stage}`)
  await page.raw.locator(sel).first().waitFor()
  return page.raw
    .locator(sel)
    .first()
    .evaluate((el, abbr) => {
      // Every capability draws a tag; the held ones are on.
      const held = el.querySelectorAll('[data-test-id^="role-chip-cap-"][data-state="on"]')
      const caps = [...held].map(
        i => abbr[i.getAttribute('data-test-id').replace('role-chip-cap-', '')],
      )
      const label = el.querySelector('.font-semibold')?.textContent.trim() || ''
      const words = caps.length ? caps : ['None']
      const more = el.querySelector('[data-test-id="role-chip-overrides"]')?.textContent.trim()
      return [label, ...words, ...(more ? [more] : [])].join(' ').replace(/\s+/g, ' ')
    }, ABBR)
}
const cellIs = (cell, state) => `${tid(`companion-cell-${cell}`)}[data-state="${state}"]`
const state = (page, area, cap) =>
  page.raw.locator(tid(`companion-cell-${area}-${cap}`)).getAttribute('data-state')

// The companion on the Builder's matrix (step 4) or its people (step 3).
const openCompanion = async (page, n) => {
  await open(page)
  await step(page, n)
  if (n === 4)
    await page.click(tid('companion-perm-tab-builder'), {
      until: `${tid('companion-perm-tab-builder')}[aria-selected="true"]`,
    })
}

// Applies from the review step and waits until the companion has closed.
const apply = async page => {
  await step(page, 5)
  await applied(page)
}

drive('the page lists the six roles in order with their default chips', async page => {
  await page.open(path(), { until: tid('roles-card') })
  const order = await page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="role-row-"]')].map(e =>
      e.getAttribute('data-test-id').replace('role-row-', ''),
    ),
  )
  check(
    'six rows in the fixed order',
    JSON.stringify(order) === JSON.stringify(ROLES),
    order.join(),
  )
  check('Builder Setup chip reads R', (await chip(page, 'builder', 'setup')) === 'Setup R')
  check(
    'Builder Policies and Risk chip reads R E RA',
    (await chip(page, 'builder', 'context')) === 'Policies and Risk R E RA',
  )
  check(
    'Builder Build chip reads R E RA',
    (await chip(page, 'builder', 'build')) === 'Build R E RA',
  )
  check(
    'organisation owner notes Global Admin',
    (await count(page, tid('role-implicit-organisation-owner'))) === 1,
  )
  check('no role has an Edit button', (await count(page, '[data-test-id^="role-edit-"]')) === 0)
  check(
    'counts line reads roles · members',
    /6 roles · \d+ members?/.test(await page.text(tid('roles-counts'))),
  )
  check('one Companion button', (await count(page, tid('companion-open'))) === 1)
  await page.raw.screenshot({ path: `${SP}/roles-page.png`, fullPage: false })
})

drive('v4: roles render as a card grid, each a Standard role', async page => {
  await page.open(path(), { until: tid('roles-card') })
  const grid = page.raw.locator(tid('roles-card'))
  const display = await grid.evaluate(e => getComputedStyle(e).display)
  check('roles container is a grid', display === 'grid', display)
  const cols = await grid.evaluate(e => getComputedStyle(e).gridTemplateColumns.split(' ').length)
  check('more than one column at desktop width', cols > 1, `${cols} columns`)
  check(
    'every role card sits directly in the grid',
    await page.raw.evaluate(() =>
      [...document.querySelectorAll('[data-test-id^="role-row-"]')].every(
        e => e.parentElement.getAttribute('data-test-id') === 'roles-card',
      ),
    ),
  )
  for (const r of ROLES.filter(r => r !== 'organisation-owner'))
    check(
      `${r} reads Standard role`,
      (await page.text(tid(`role-kind-${r}`))).trim() === 'Standard role',
    )
  check(
    'organisation-owner reads Managed in Global Admin instead',
    (await page.text(tid('role-implicit-organisation-owner'))).trim() ===
      'Managed in Global Admin' && (await count(page, tid('role-kind-organisation-owner'))) === 0,
  )
  const legend = await page.raw.locator(tid('roles-legend')).boundingBox()
  const counts = await page.raw.locator(tid('roles-counts')).boundingBox()
  check(
    'the counts sit with the lead, above the legend',
    !!legend && !!counts && counts.y + counts.height <= legend.y,
  )
  const box = await grid.boundingBox()
  check('legend row sits above the grid', !!legend && !!box && legend.y + legend.height <= box.y)
  await page.raw.screenshot({ path: `${SP}/roles-grid.png`, fullPage: false })
})

drive('a holder is added and removed through the Companion', async page => {
  await page.open(path(), { until: tid('companion-open') })
  const before = await memberCount(page, 'builder')
  await openCompanion(page, 3)
  await pickUser(page, tid('companion-search-builder'), USER_NAME)
  await page.raw.locator(tid(`companion-holder-remove-builder-${USER}`)).waitFor()
  check(
    'holder pill shows in the Companion',
    (await count(page, tid(`companion-holder-remove-builder-${USER}`))) === 1,
  )
  check('the picker is empty again', await pickerEmpty(page, tid('companion-search-builder')))
  await page.raw.screenshot({ path: `${SP}/roles-companion-people.png`, fullPage: false })
  await apply(page)
  check('row count moved', (await memberCount(page, 'builder')) !== before, before)

  await openCompanion(page, 3)
  await page.click(tid(`companion-holder-remove-builder-${USER}`), { settle: 0 })
  await gone(page, tid(`companion-holder-remove-builder-${USER}`))
  check(
    'holder pill gone',
    (await count(page, tid(`companion-holder-remove-builder-${USER}`))) === 0,
  )
  await apply(page)
  check('row count back', (await memberCount(page, 'builder')) === before)
})

drive('a matrix cell saves, survives a reload and marks the role customised', async page => {
  await page.open(path(), { until: tid('companion-open') })
  await openCompanion(page, 4)
  check('cell off at first', (await state(page, 'build', 'grant')) === 'off')
  await page.click(tid('companion-cell-build-grant'), { until: cellIs('build-grant', 'own') })
  check('cell on', (await state(page, 'build', 'grant')) === 'own')
  await apply(page)
  check('Companion closed', (await count(page, tid('companion'))) === 0)
  await page.open(path(), { until: tid('role-chip-builder-build') })
  check(
    'Build reads Full after reload',
    (await chip(page, 'builder', 'build')) === 'Build R E RA GA',
  )
  check('Customised shows', (await count(page, tid('role-customised-builder'))) === 1)
})

drive('a section override shows +1 on its stage chip', async page => {
  await page.open(path(), { until: tid('companion-open') })
  await openCompanion(page, 4)
  await page.click(tid('companion-expand-build'), {
    until: tid('companion-cell-build.dataLayer-edit'),
  })
  check('section inherits first', (await state(page, 'build.dataLayer', 'edit')) === 'inherited')
  await page.click(tid('companion-cell-build.dataLayer-edit'), {
    until: cellIs('build.dataLayer-edit', 'off'),
  })
  check('toggled cell is off', (await state(page, 'build.dataLayer', 'edit')) === 'off')
  check(
    'rest of the section became its own rule',
    (await state(page, 'build.dataLayer', 'read')) === 'own',
  )
  check(
    'stage note counts one own rule',
    /\d+ sections · 1 with its own rule/.test(await page.raw.locator(tid('companion')).innerText()),
  )
  check(
    'Reset offered on the section',
    (await count(page, tid('companion-section-reset-build.dataLayer'))) === 1,
  )
  await page.raw.screenshot({ path: `${SP}/roles-matrix.png`, fullPage: false })
  await apply(page)
  const text = await chip(page, 'builder', 'build')
  check('Build chip carries +1', /\+1$/.test(text), text)
  await page.raw.locator(tid('role-row-builder')).scrollIntoViewIfNeeded()
  await page.raw.screenshot({ path: `${SP}/roles-customised.png`, fullPage: false })
})

drive('putting the defaults back restores the chips', async page => {
  await page.open(path(), { until: tid('companion-open') })
  await openCompanion(page, 4)
  await page.click(tid('companion-expand-build'), {
    until: tid('companion-section-reset-build.dataLayer'),
  })
  await page.click(tid('companion-section-reset-build.dataLayer'), {
    until: cellIs('build.dataLayer-read', 'inherited'),
  })
  check('section inherits again', (await state(page, 'build.dataLayer', 'read')) === 'inherited')
  await page.click(tid('companion-cell-build-grant'), { until: cellIs('build-grant', 'off') })
  check('build grant off again', (await state(page, 'build', 'grant')) === 'off')
  await apply(page)
  await page.open(path(), { until: tid('role-chip-builder-build') })
  check('Build back to R E RA', (await chip(page, 'builder', 'build')) === 'Build R E RA')
  check('Customised gone', (await count(page, tid('role-customised-builder'))) === 0)
})

drive('a role card opens in the pane; Save keeps changes, back asks first', async page => {
  await page.open(path(), { until: tid('role-row-builder') })
  const before = await memberCount(page, 'builder')
  const openPanel = () => page.click(tid('role-row-builder'), { until: tid('role-panel') })
  const back = () => page.click(tid('role-panel-close'), { until: tid('role-register') })
  const saved = () =>
    page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })

  await openPanel()
  check('the role is in the URL', new URL(page.raw.url()).searchParams.get('panel') === 'builder')
  check('the register is gone', (await count(page, tid('role-register'))) === 0)
  check('the header names the role', (await page.text(tid('panel-title'))).trim() === 'Builder')
  check('the section header steps aside', (await count(page, tid('pane-header'))) === 0)
  check(
    'the matrix is there',
    (await count(page, `${tid('role-panel')} ${tid('companion-matrix')}`)) === 1,
  )
  check('Save waits for a change', await page.raw.locator(tid('role-panel-save')).isDisabled())

  await page.click(tid('companion-cell-build-grant'), { until: cellIs('build-grant', 'own') })
  await page.click(tid('role-panel-close'), { until: tid('leave-discard') })
  await page.click(tid('leave-discard'), { until: tid('role-register') })
  check('discarding keeps the chip', (await chip(page, 'builder', 'build')) === 'Build R E RA')

  await openPanel()
  check('reopened clean', (await state(page, 'build', 'grant')) === 'off')
  await pickUser(page, tid('role-panel-add'), USER_NAME)
  await page.raw.locator(tid(`role-panel-remove-${USER}`)).waitFor()
  await page.click(tid('companion-cell-build-grant'), { until: cellIs('build-grant', 'own') })
  await page.click(tid('role-panel-save'))
  await saved()
  check('saved: still on the role', (await count(page, tid('role-panel'))) === 1)
  await back()
  check('saved: the card counts the holder', (await memberCount(page, 'builder')) !== before)
  check('saved: Build chip gains GA', (await chip(page, 'builder', 'build')) === 'Build R E RA GA')

  await openPanel()
  await page.click(tid(`role-panel-remove-${USER}`), { settle: 0 })
  await gone(page, tid(`role-panel-remove-${USER}`))
  await page.click(tid('companion-cell-build-grant'), { until: cellIs('build-grant', 'off') })
  await page.click(tid('role-panel-save'))
  await saved()
  await back()
  check('back to the holders it had', (await memberCount(page, 'builder')) === before)
  check('and to R E RA', (await chip(page, 'builder', 'build')) === 'Build R E RA')
})
