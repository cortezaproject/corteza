// Build › End-user roles, end to end on a throwaway draft project made
// through the API: the default End user role, New role, edit, holders added
// and removed, the holder list shown and hidden, list view and delete. The
// published pass shows the same project as published by rewriting its reads:
// roles are read only there, holders still change. The REST pass publishes it
// for real by setting its status in this checkout's database, and puts it
// back to draft afterwards.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/enduser-roles.mjs
import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, gone, holds, still, throwawayProject, tid } from './_shared.mjs'

const SHOTS = fileURLToPath(new URL('../../.state/console-checks/eur', import.meta.url))
mkdirSync(SHOTS, { recursive: true })
const NAME = `End-user roles drive ${Date.now().toString(36)}`
const ENV = fileURLToPath(new URL('../../../../server/.env', import.meta.url))
const DSN = readFileSync(ENV, 'utf8')
  .match(/^DB_DSN=(.*)$/m)?.[1]
  .trim()

// Two people to hold a role, by the name the directory shows.
const PEOPLE = [
  { id: '516123974453624833', name: 'KB Approver' },
  { id: '508572337109860353', name: 'test_user' },
]

const S = {}
const url = () => `/projects/${S.projectID}/build/roles`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })
const inCard = (id, part) => `${tid(`eur-card-${id}`)} ${tid(`eur-card-${part}`)}`
const tone = (page, sel) => page.raw.locator(sel).first().getAttribute('data-tone')

const rolesOf = projectID => api('GET', `/system/roles/?projectID=${projectID}`).set || []
const holdersOf = roleID => (api('GET', `/system/roles/${roleID}/members`) || []).map(String)

const cardIds = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-test-id^="eur-card-"]')]
      .map(e => e.getAttribute('data-test-id'))
      .filter(id => /^eur-card-\d+$/.test(id))
      .map(id => id.replace('eur-card-', '')),
  )

// Until the text of `sel` is `want`.
const textIs = (page, sel, want) =>
  holds(
    page,
    ([s, w]) => document.querySelector(s)?.textContent.replace(/\s+/g, ' ').trim() === w,
    [sel, want],
  )

// The project's status, set straight in this checkout's database.
const setStatus = status =>
  execFileSync('psql', [
    DSN,
    '-tAc',
    `update projects set status='${status}' where id=${S.projectID}`,
  ])

// Until the dialog has gone.
const dialogGone = page => gone(page, tid('eur-dialog'))

drive('a new project starts with the End user role', async page => {
  S.projectID = throwawayProject(NAME).projectID
  check('the project exists', !!S.projectID, S.projectID)

  const roles = rolesOf(S.projectID)
  check('one role through the API', roles.length === 1, roles.map(r => r.name).join())
  S.endUser = String(roles[0]?.roleID || '')
  check(
    'named End user with a minted handle',
    roles[0]?.name === 'End user' && roles[0]?.handle === `proj_${S.projectID}_end_user`,
    roles[0]?.handle,
  )

  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('eur-grid') })
  check('no read-only note on the draft', (await count(page, tid('read-only-note'))) === 0)
  check(
    'the lead names the next step',
    (await text(page, tid('section-lead'))).startsWith(
      'Define the access roles for this project and the people in each.',
    ),
  )
  check('one card', JSON.stringify(await cardIds(page)) === JSON.stringify([S.endUser]))
  check('name', (await text(page, inCard(S.endUser, 'name'))) === 'End user')
  check('kind', (await text(page, inCard(S.endUser, 'kind'))) === 'End-user role')
  check(
    'description',
    (await text(page, inCard(S.endUser, 'description'))) ===
      "People who use this project's application.",
  )
  check('count reads 0 members', (await text(page, inCard(S.endUser, 'count'))) === '0 members')
  check('the count pill is grey', (await tone(page, inCard(S.endUser, 'count'))) === 'neutral')
  check(
    'nobody holds it',
    (await text(page, inCard(S.endUser, 'meta'))) === 'Nobody holds this role yet',
  )
  check('counts line', (await text(page, tid('eur-counts'))) === '1 role · nobody holds one')
  check('New role on the toolbar', (await count(page, tid('eur-new'))) === 1)
  check(
    'no dashed create card',
    (await count(page, '[data-test-id="eur-grid"] .border-dashed')) === 0,
  )
  check('Cards and List toggle', (await count(page, tid('view-list'))) === 1)
  await shot(page, '01-default')
})

drive('New role offers Role 1 and creates the role the dialog names', async page => {
  await page.open(url(), { until: tid('eur-grid') })
  await page.click(tid('eur-new'), { until: tid('eur-dialog-name') })
  await still(page)
  check(
    'name is prefilled Role 1',
    (await page.raw.locator(tid('eur-dialog-name')).inputValue()) === 'Role 1',
  )
  check(
    'titled New end-user role',
    (await text(page, `${tid('eur-dialog')} .p-dialog-title`)) === 'New end-user role',
  )
  await page.raw.locator(tid('eur-dialog-name')).fill('Field agent')
  await page.raw.locator(tid('eur-dialog-description')).fill('Visits customers on site')
  await page.click(tid('eur-dialog-submit'), { settle: 0 })
  await dialogGone(page)

  const made = rolesOf(S.projectID).find(r => r.name === 'Field agent')
  S.field = String(made?.roleID || '')
  check('created through the API', !!made)
  check(
    'with a handle the server minted from the name',
    made?.handle === `proj_${S.projectID}_field_agent`,
    made?.handle,
  )
  check('and its description', made?.meta?.description === 'Visits customers on site')
  check(
    'the card lands last',
    await holds(
      page,
      want =>
        JSON.stringify(
          [...document.querySelectorAll('[data-test-id^="eur-card-"]')]
            .map(e => e.getAttribute('data-test-id'))
            .filter(id => /^eur-card-\d+$/.test(id))
            .map(id => id.replace('eur-card-', '')),
        ) === JSON.stringify(want),
      [S.endUser, S.field],
    ),
  )
  check(
    'with its description',
    (await text(page, inCard(S.field, 'description'))) === 'Visits customers on site',
  )
  check('counts line', (await text(page, tid('eur-counts'))) === '2 roles · nobody holds one')
})

drive('edit opens clean and saves a new name and description', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  await page.click(inCard(S.field, 'edit'), { until: tid('eur-dialog-name') })
  await still(page)
  check(
    'titled Edit end-user role',
    (await text(page, `${tid('eur-dialog')} .p-dialog-title`)) === 'Edit end-user role',
  )
  check(
    'opens with the saved name',
    (await page.raw.locator(tid('eur-dialog-name')).inputValue()) === 'Field agent',
  )
  check(
    'and the saved description',
    (await page.raw.locator(tid('eur-dialog-description')).inputValue()) ===
      'Visits customers on site',
  )
  await page.raw.locator(tid('eur-dialog-name')).fill('Field technician')
  await page.raw.locator(tid('eur-dialog-description')).fill('Fixes equipment on site')
  await page.click(tid('eur-dialog-submit'), { settle: 0 })
  await dialogGone(page)

  check(
    'the card shows the new name',
    await textIs(page, inCard(S.field, 'name'), 'Field technician'),
  )
  check(
    'and the new description',
    (await text(page, inCard(S.field, 'description'))) === 'Fixes equipment on site',
  )
  const saved = api('GET', `/system/roles/${S.field}`)
  check('saved name', saved.name === 'Field technician')
  check('saved description', saved.meta?.description === 'Fixes equipment on site')
  check('the handle is kept', saved.handle === `proj_${S.projectID}_field_agent`, saved.handle)
})

drive('two holders added through the search fill the count and the footer', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  check('no holder list until asked', (await count(page, tid('eur-card-holders'))) === 0)
  check(
    'the chevron offers to show who holds it',
    (await page.raw.locator(inCard(S.field, 'toggle')).getAttribute('aria-label')) ===
      'Show who holds it',
  )
  await page.click(inCard(S.field, 'toggle'), { until: tid('eur-card-holders') })
  check('nobody yet', (await text(page, tid('eur-card-nobody'))) === 'Nobody holds this role yet.')

  for (const person of PEOPLE) {
    await page.raw.locator(tid('eur-card-search')).fill(person.name)
    const add = tid(`eur-card-search-add-${person.id}`)
    await page.raw.locator(add).waitFor({ timeout: 10000 })
    await page.raw.locator(add).click()
    await page.raw.locator(tid(`eur-holder-${person.id}`)).waitFor({ timeout: 10000 })
  }

  check('count reads 2 members', await textIs(page, inCard(S.field, 'count'), '2 members'))
  check('the count pill is green', (await tone(page, inCard(S.field, 'count'))) === 'green')
  const meta = await text(page, inCard(S.field, 'meta'))
  check(
    'held by both, by name',
    meta === `Held by ${PEOPLE[0].name} and ${PEOPLE[1].name}` ||
      meta === `Held by ${PEOPLE[1].name} and ${PEOPLE[0].name}`,
    meta,
  )
  const held = holdersOf(S.field)
  check(
    'both hold it through the API',
    PEOPLE.every(p => held.includes(p.id)) && held.length === 2,
    held.join(),
  )
  check('counts line', (await text(page, tid('eur-counts'))) === '2 roles · 2 people hold one')
  await shot(page, '02-holders')
})

drive('the holder list hides, shows, and only one is open at a time', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  await page.click(inCard(S.field, 'toggle'), { until: tid('eur-card-holders') })
  check(
    'open, the chevron offers to hide it',
    (await page.raw.locator(inCard(S.field, 'toggle')).getAttribute('aria-label')) ===
      'Hide who holds it',
  )
  check(
    'aria-expanded true',
    (await page.raw.locator(inCard(S.field, 'toggle')).getAttribute('aria-expanded')) === 'true',
  )
  check(
    'both holders listed',
    (await count(page, `${tid(`eur-card-${S.field}`)} [data-test-id^="eur-holder-"]`)) >= 2,
  )
  await page.click(inCard(S.field, 'toggle'), { settle: 0 })
  await gone(page, tid('eur-card-holders'))
  check('hidden again', (await count(page, tid('eur-card-holders'))) === 0)

  await page.click(inCard(S.field, 'toggle'), { until: tid('eur-card-holders') })
  await page.click(inCard(S.endUser, 'toggle'), {
    until: `${tid(`eur-card-${S.endUser}`)} ${tid('eur-card-holders')}`,
  })
  check('one list open', (await count(page, tid('eur-card-holders'))) === 1)
  check(
    'the other card closed',
    (await count(page, `${tid(`eur-card-${S.field}`)} ${tid('eur-card-holders')}`)) === 0,
  )
})

drive('removing a holder updates the count, the footer and the server', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  await page.click(inCard(S.field, 'toggle'), { until: tid('eur-card-holders') })
  const [gone1, kept] = PEOPLE
  await page.click(tid(`eur-holder-remove-${gone1.id}`), { settle: 0 })
  await gone(page, tid(`eur-holder-${gone1.id}`))
  check('count reads 1 member', await textIs(page, inCard(S.field, 'count'), '1 member'))
  check(
    'held by the one left',
    (await text(page, inCard(S.field, 'meta'))) === `Held by ${kept.name}`,
  )
  check(
    'the server agrees',
    JSON.stringify(holdersOf(S.field)) === JSON.stringify([kept.id]),
    holdersOf(S.field).join(),
  )
})

drive('the list view shows the same roles and opens holders in a row', async page => {
  await page.open(url(), { until: tid('eur-grid') })
  await page.click(tid('view-list'), { until: tid('eur-table') })
  check(
    'a row per role',
    (await count(page, `${tid(`eur-row-${S.endUser}`)}, ${tid(`eur-row-${S.field}`)}`)) === 2,
  )
  const row = `${tid('eur-table')} tr:has(${tid(`eur-row-${S.field}`)})`
  check('row name', (await text(page, `${row} ${tid('eur-row-name')}`)) === 'Field technician')
  check('row count', (await text(page, `${row} ${tid('eur-row-count')}`)) === '1 member')
  check(
    'row footer text',
    (await text(page, `${row} ${tid('eur-row-meta')}`)) === `Held by ${PEOPLE[1].name}`,
  )
  check(
    'row edit and delete on the draft',
    (await count(page, `${row} ${tid('eur-row-edit')}, ${row} ${tid('eur-row-delete')}`)) === 2,
  )
  await page.click(`${row} ${tid('eur-row-toggle')}`, { until: tid('eur-row-holders') })
  check(
    'holders open in the row',
    (await count(page, `${tid('eur-row-holders')} ${tid(`eur-holder-${PEOPLE[1].id}`)}`)) === 1,
  )
  check('with the search on the draft', (await count(page, tid('eur-row-search'))) === 1)
  await shot(page, '03-list')
  await page.click(tid('view-cards'), { until: tid('eur-grid') })
})

drive('delete asks first, says it can be restored, and soft-deletes', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  await page.click(inCard(S.field, 'delete'), { until: tid('eur-delete-confirm') })
  const dialog = await text(page, '.p-confirmdialog')
  check(
    'names the role and where it can be restored',
    dialog.includes('Delete the role “Field technician” from this version?') &&
      dialog.includes('A deleted role can be restored from Global Admin › Roles.'),
    dialog,
  )
  await page.click(tid('eur-delete-confirm'), { settle: 0 })
  await gone(page, tid(`eur-card-${S.field}`))
  check('the card left', (await count(page, tid(`eur-card-${S.field}`))) === 0)
  const role = api('GET', `/system/roles/${S.field}`)
  check('deleted, not removed: the row reads back with deletedAt', !!role.deletedAt)
  check('the list skips it', !rolesOf(S.projectID).some(r => String(r.roleID) === S.field))
})

// Marks every copy of `projectID` in a JSON body as published.
const publish = (node, projectID) => {
  if (Array.isArray(node)) return node.forEach(n => publish(n, projectID))
  if (!node || typeof node !== 'object') return
  if (String(node.projectID) === projectID && 'status' in node) node.status = 'published'
  Object.values(node).forEach(v => publish(v, projectID))
}

drive('a published version locks its roles and keeps holders open', async page => {
  api('POST', `/system/roles/${S.endUser}/member/${PEOPLE[1].id}`)
  await page.raw.route(/\/system\/projects/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const resp = await route.fetch()
    const body = await resp.json()
    publish(body, S.projectID)
    await route.fulfill({ response: resp, json: body })
  })
  await page.open(url(), { until: tid('eur-grid') })
  check('read-only note', (await count(page, tid('read-only-note'))) === 1)
  check('no New role', (await count(page, tid('eur-new'))) === 0)
  check('no edit', (await count(page, tid('eur-card-edit'))) === 0)
  check('no delete', (await count(page, tid('eur-card-delete'))) === 0)
  check('count reads 1 member', (await text(page, inCard(S.endUser, 'count'))) === '1 member')
  await page.click(inCard(S.endUser, 'toggle'), { until: tid('eur-card-holders') })
  check('holders listed', (await count(page, tid(`eur-holder-${PEOPLE[1].id}`))) === 1)
  check(
    'holders can be removed',
    (await count(page, tid(`eur-holder-remove-${PEOPLE[1].id}`))) === 1,
  )
  check('and added', (await count(page, tid('eur-card-search'))) === 1)
  await shot(page, '04-readonly')
  await page.click(tid('view-list'), { until: tid('eur-table') })
  check(
    'no row edit or delete',
    (await count(page, `${tid('eur-row-edit')}, ${tid('eur-row-delete')}`)) === 0,
  )
  await page.click(tid('view-cards'), { until: tid('eur-grid') })
})

// A REST write's refusal, read from the error the API answers with.
const refused = (method, path, body) => {
  try {
    api(method, path, body)
    return 'accepted'
  } catch (err) {
    // api.sh exits non-zero on an API error and prints the body.
    const said = `${err.stdout || ''} ${err.message}`
    return /no longer a draft/.test(said) ? 'refused' : said
  }
}

drive('REST refuses role writes on a published version and takes holder changes', async () => {
  check('the database is reachable', !!DSN)
  setStatus('active')
  try {
    const before = api('GET', `/system/roles/${S.endUser}`)
    const results = {
      create: refused('POST', '/system/roles/', {
        projectID: S.projectID,
        name: 'Sneaked in',
        meta: {},
      }),
      update: refused('PUT', `/system/roles/${S.endUser}`, {
        name: 'Renamed',
        handle: before.handle,
        meta: before.meta,
      }),
      archive: refused('POST', `/system/roles/${S.endUser}/archive`),
      delete: refused('DELETE', `/system/roles/${S.endUser}`),
      undelete: refused('POST', `/system/roles/${S.field}/undelete`),
    }
    for (const [op, got] of Object.entries(results)) check(`${op} refused`, got === 'refused', got)
    check(
      'memberAdd accepted',
      refused('POST', `/system/roles/${S.endUser}/member/${PEOPLE[0].id}`) === 'accepted',
    )
    check(
      'memberRemove accepted',
      refused('DELETE', `/system/roles/${S.endUser}/member/${PEOPLE[1].id}`) === 'accepted',
    )

    const after = api('GET', `/system/roles/${S.endUser}`)
    check(
      'the role is unchanged',
      after.name === 'End user' && !after.deletedAt && !after.archivedAt,
    )
    check(
      'its holders changed',
      JSON.stringify(holdersOf(S.endUser)) === JSON.stringify([PEOPLE[0].id]),
      holdersOf(S.endUser).join(),
    )
    check('no role was added', !rolesOf(S.projectID).some(r => r.name === 'Sneaked in'))
  } finally {
    setStatus('draft')
  }
})
