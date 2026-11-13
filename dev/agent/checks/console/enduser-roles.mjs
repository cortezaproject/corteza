// Build › Roles, end to end on a throwaway draft project made through the
// API: the default End user role, New role, the role pane with its edit, its
// holders shown read-only (a user group and people holding it directly, given
// through the API) and delete, and list view. The published pass shows the
// same project as published by rewriting its reads: roles are read only
// there. The REST pass publishes it for real by setting its status in this
// checkout's database, and puts it back to draft afterwards.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/enduser-roles.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, gone, holds, still, throwawayProject, tid, suiteUser } from './_shared.mjs'

const SHOTS = checkDir('eur')
mkdirSync(SHOTS, { recursive: true })
const STAMP = Date.now().toString(36)
const NAME = `Roles drive ${STAMP}`
const ENV = fileURLToPath(new URL('../../../../server/.env', import.meta.url))
const DSN = readFileSync(ENV, 'utf8')
  .match(/^DB_DSN=(.*)$/m)?.[1]
  .trim()

// Two people to hold a role, by the name the directory shows.
const PEOPLE = [suiteUser(0), suiteUser(1)]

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

// Until the open role's last Save has landed.
const savedNow = page =>
  page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })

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
    'the lead',
    (await text(page, `${tid('pane-header')} [data-page-part="description"]`)).startsWith(
      'The access roles for this project and who holds each.',
    ),
  )
  check('one card', JSON.stringify(await cardIds(page)) === JSON.stringify([S.endUser]))
  check('name', (await text(page, inCard(S.endUser, 'name'))) === 'End user')
  check('kind', (await text(page, inCard(S.endUser, 'kind'))) === 'Role')
  check(
    'description',
    (await text(page, inCard(S.endUser, 'description'))) ===
      "People who use this project's application.",
  )
  check('count reads 0 members', (await text(page, inCard(S.endUser, 'count'))) === '0 members')
  check('the count chip is plain', (await tone(page, inCard(S.endUser, 'count'))) === 'plain')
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

drive('New role opens in the pane, offers Role 1 and creates the role it names', async page => {
  await page.open(url(), { until: tid('eur-grid') })
  await page.click(tid('eur-new'), { until: tid('eur-panel-name') })
  await still(page)
  check('new is in the URL', new URL(page.raw.url()).searchParams.get('panel') === 'new')
  check('the section header steps aside', (await count(page, tid('pane-header'))) === 0)
  check(
    'name is prefilled Role 1',
    (await page.raw.locator(tid('eur-panel-name')).inputValue()) === 'Role 1',
  )
  check('titled New role', (await text(page, tid('panel-title'))) === 'New role')
  await page.raw.locator(tid('eur-panel-name')).fill('Field agent')
  await page.raw.locator(tid('eur-panel-description')).fill('Visits customers on site')
  await page.click(tid('eur-panel-submit'), { settle: 0 })
  await holds(page, () => /^\d+$/.test(new URLSearchParams(location.search).get('panel') || ''))
  check(
    'the pane moves onto the new role',
    (await text(page, tid('panel-title'))) === 'Field agent',
  )
  await backToRegister(page)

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

// Opens role `id` in the pane from its card.
const openRole = (page, id) => page.click(inCard(id, 'name'), { until: tid('eur-panel-name') })

// Back from the open role to the register.
const backToRegister = page => page.click(tid('eur-back'), { until: tid('eur-register') })

drive('a card opens its role, and carries no edit, delete or expand control', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  for (const part of ['edit', 'delete', 'toggle'])
    check(`no card ${part}`, (await count(page, `[data-test-id="eur-card-${part}"]`)) === 0)
  check('no holder list on the card', (await count(page, tid('eur-card-holders'))) === 0)
  await openRole(page, S.field)
  check('the pane lists who holds it', (await count(page, tid('eur-panel-holders'))) === 1)
  await backToRegister(page)
})

drive('edit opens clean and saves a new name and description', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  await openRole(page, S.field)
  await still(page)
  check('titled by the role', (await text(page, tid('panel-title'))) === 'Field agent')
  check(
    'its description under it',
    (await text(page, tid('panel-subtitle'))) === 'Visits customers on site',
  )
  check(
    'opens with the saved name',
    (await page.raw.locator(tid('eur-panel-name')).inputValue()) === 'Field agent',
  )
  check(
    'and the saved description',
    (await page.raw.locator(tid('eur-panel-description')).innerText()).trim() ===
      'Visits customers on site',
  )
  await page.raw.locator(tid('eur-panel-name')).fill('Field technician')
  await page.raw.locator(tid('eur-panel-description')).fill('Fixes equipment on site')
  await page.click(tid('eur-panel-submit'), { settle: 0 })
  await savedNow(page)
  check(
    'the header takes the new name',
    (await text(page, tid('panel-title'))) === 'Field technician',
  )
  await backToRegister(page)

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

drive('holders show read-only, a group first, and say where they are changed', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  await openRole(page, S.field)
  check('nobody yet', (await text(page, tid('eur-panel-nobody'))) === 'Nobody holds this role yet.')
  check('no person search', (await count(page, tid('eur-panel-search'))) === 0)
  check('no group search', (await count(page, tid('eur-panel-group-search'))) === 0)
  check(
    'it says holders come through a group',
    (await text(page, tid('eur-panel-holders-hint'))) ===
      'People get this role through a user group. Open User groups',
  )
  await backToRegister(page)

  const g = api('POST', '/system/user-groups/', {
    projectID: S.projectID,
    meta: { short: `Field crew ${STAMP}`, description: '' },
  })
  S.group = String(g?.userGroupID || '')
  check('a project group', !!S.group)
  api('POST', `/system/roles/${S.field}/member-g/${S.group}`)
  api('POST', `/system/user-groups/${S.group}/member/${PEOPLE[0].id}`)
  api('POST', `/system/roles/${S.field}/member/${PEOPLE[1].id}`)

  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  check('count reads 2 members', await textIs(page, inCard(S.field, 'count'), '2 members'))
  check('the count chip is green', (await tone(page, inCard(S.field, 'count'))) === 'green')
  const meta = await text(page, inCard(S.field, 'meta'))
  check(
    'held by the group first, then the person',
    meta === `Held by Field crew ${STAMP} and ${PEOPLE[1].name}`,
    meta,
  )
  check('counts line', (await text(page, tid('eur-counts'))) === '2 roles · 2 people hold one')

  await openRole(page, S.field)
  check('the group is listed', (await count(page, tid(`eur-group-${S.group}`))) === 1)
  check('the person is listed', (await count(page, tid(`eur-holder-${PEOPLE[1].id}`))) === 1)
  check(
    'nothing can be removed',
    (await count(
      page,
      '[data-test-id^="eur-holder-remove-"], [data-test-id^="eur-group-remove-"]',
    )) === 0,
  )
  await shot(page, '02-holders')
  await page.click(tid('eur-panel-go-groups'), { until: tid('pane-header') })
  check(
    'the link opens User groups',
    new URL(page.raw.url()).pathname.endsWith('/build/userGroups'),
    page.raw.url(),
  )
})

drive('the list view shows the same roles and a row opens the role', async page => {
  await page.open(url(), { until: tid('eur-grid') })
  await page.click(tid('view-list'), { until: tid('eur-table') })
  check(
    'a row per role',
    (await count(page, `${tid(`eur-row-${S.endUser}`)}, ${tid(`eur-row-${S.field}`)}`)) === 2,
  )
  const row = `${tid('eur-table')} tr:has(${tid(`eur-row-${S.field}`)})`
  check('row name', (await text(page, `${row} ${tid('eur-row-name')}`)) === 'Field technician')
  check('row count', (await text(page, `${row} ${tid('eur-row-count')}`)) === '2 members')
  check(
    'row footer text',
    (await text(page, `${row} ${tid('eur-row-meta')}`)) ===
      `Held by Field crew ${STAMP} and ${PEOPLE[1].name}`,
  )
  check(
    'no row edit, delete or expand',
    (await count(
      page,
      `${tid('eur-row-edit')}, ${tid('eur-row-delete')}, ${tid('eur-row-toggle')}`,
    )) === 0,
  )
  await page.click(`${row} ${tid('eur-row-name')}`, { until: tid('eur-panel-name') })
  check(
    'the row opens the role with its holders',
    (await count(page, `${tid('eur-panel-holders')} ${tid(`eur-holder-${PEOPLE[1].id}`)}`)) === 1,
  )
  await shot(page, '03-list')
  await backToRegister(page)
  await page.click(tid('view-cards'), { until: tid('eur-grid') })
})

drive('delete asks first, says it can be restored, and soft-deletes', async page => {
  await page.open(url(), { until: tid(`eur-card-${S.field}`) })
  await openRole(page, S.field)
  await page.click(tid('panel-delete'), { until: tid('eur-delete-confirm') })
  const dialog = await text(page, '.p-confirmdialog')
  check(
    'names the role and where it can be restored',
    dialog.includes('Delete the role “Field technician” from this version?') &&
      dialog.includes('A deleted role can be restored from Global Admin › Roles.'),
    dialog,
  )
  await page.click(tid('eur-delete-confirm'), { until: tid('eur-register') })
  await gone(page, tid(`eur-card-${S.field}`))
  check('back on the register', (await count(page, tid('eur-panel-name'))) === 0)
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

drive('a published version locks its roles and lists their holders', async page => {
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
  check('count reads 1 member', (await text(page, inCard(S.endUser, 'count'))) === '1 member')
  await openRole(page, S.endUser)
  check('the name is locked', await page.raw.locator(tid('eur-panel-name')).isDisabled())
  check('no Save', (await count(page, tid('eur-panel-submit'))) === 0)
  check('no Delete', (await count(page, tid('panel-delete'))) === 0)
  check('holders listed', (await count(page, tid(`eur-holder-${PEOPLE[1].id}`))) === 1)
  check(
    'read-only, as on the draft',
    (await count(page, `${tid('eur-panel-search')}, [data-test-id^="eur-holder-remove-"]`)) === 0,
  )
  await shot(page, '04-readonly')
  await backToRegister(page)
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

drive('remove the project group', async () => {
  if (!S.group) return
  api('DELETE', `/system/user-groups/${S.group}/member/${PEOPLE[0].id}`)
  api('DELETE', `/system/user-groups/${S.group}`)
  check(
    'the group is gone from the project',
    !(api('GET', `/system/user-groups/?projectID=${S.projectID}`).set || []).some(
      g => String(g.userGroupID) === S.group,
    ),
  )
})
