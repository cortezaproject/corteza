// Build › End-users, end to end on a throwaway draft project made through the
// API: an existing user added with no access, a new platform user created with
// the privacy notice recorded on their behalf, roles shown read-only as their
// user group gives them or as held directly, the group picked and the privacy
// notice saved, the list view, the three-dot menu suspending and unsuspending
// an account and removing from the project, and the published pass. Publishing is stood in for by setting the project's
// status to active in this checkout's database and branching a draft from it
// through the API; the status goes back to draft at the end so both versions
// can be deleted.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/end-users.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import {
  api,
  deleteAfter,
  gone,
  holds,
  pickUser,
  still,
  throwawayProject,
  tid,
  suiteUser,
} from './_shared.mjs'

const SHOTS = checkDir('eu')
mkdirSync(SHOTS, { recursive: true })
const STAMP = Date.now().toString(36)
const NAME = `End-users drive ${STAMP}`
const ENV = fileURLToPath(new URL('../../../../server/.env', import.meta.url))
const DSN = readFileSync(ENV, 'utf8')
  .match(/^DB_DSN=(.*)$/m)?.[1]
  .trim()

// Existing platform users, by the name the directory shows.
const KB = suiteUser(1)
const TU = suiteUser()
const NEW = { name: `Drive User ${STAMP}`, email: `drive-${STAMP}@example.com` }

const S = {}
const url = (id = S.projectID) => `/projects/${id}/build/users`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })
const inCard = (id, part) => `${tid(`eu-card-${id}`)} ${tid(`eu-card-${part}`)}`
const toggle = tid('eu-panel-privacy')
const toggleInput = `${toggle} input`
const LEAD = `${tid('pane-header')} [data-page-part="description"]`

// The keys of the items the open three-dot menu offers.
const menuItems = page =>
  page.raw.$$eval('[data-test-id^="eu-menu-"]', els =>
    els.map(e => e.dataset.testId.replace('eu-menu-', '')),
  )
const openMenu = async (page, id) => {
  await page.raw.locator(inCard(id, 'menu')).click()
  await page.raw.locator('[data-test-id^="eu-menu-"]').first().waitFor({ timeout: 10000 })
}
const suspendedAt = id => api('GET', `/system/users/${id}`).suspendedAt || null

const holdersOf = roleID => (api('GET', `/system/roles/${roleID}/members`) || []).map(String)
const addedTo = projectID =>
  (api('GET', `/system/projects/${projectID}/end-users`).set || []).map(r => String(r.userID))
const groupOf = userID => String(api('GET', `/system/users/${userID}`).userGroupID || '')
const noticesOf = projectID => api('GET', `/system/projects/${projectID}/privacy-notices`).set || []
const roleIn = (projectID, suffix) =>
  (api('GET', `/system/roles/?projectID=${projectID}`).set || []).find(
    r => r.handle === `proj_${projectID}_${suffix}`,
  )

const setStatus = status =>
  execFileSync('psql', [
    DSN,
    '-tAc',
    `update projects set status='${status}' where id=${S.projectID}`,
  ])

// "01 Oct 2026" as the page formats a day.
const dayOf = (page, iso) =>
  page.raw.evaluate(
    at =>
      new Date(at).toLocaleDateString('en', { day: '2-digit', month: 'short', year: 'numeric' }),
    iso,
  )

const textIs = (page, sel, want) =>
  holds(
    page,
    ([s, w]) => document.querySelector(s)?.textContent.replace(/\s+/g, ' ').trim() === w,
    [sel, want],
  )

// Until an added person's own record replaces `new` in the pane, then back.
const addedThenBack = async page => {
  await holds(page, () => /^\d+$/.test(new URLSearchParams(location.search).get('panel') || ''))
  await page.click(tid('eu-back'), { until: tid('eu-register') })
}

// Until an edit's Save has landed, then back.
const savedThenBack = async page => {
  await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  await page.click(tid('eu-back'), { until: tid('eu-register') })
}

// Back from the open person to the register, nothing changed.
const back = page => page.click(tid('eu-back'), { until: tid('eu-register') })

const chips = (page, userID) =>
  page.raw.evaluate(
    id =>
      [...document.querySelectorAll(`[data-test-id="eu-card-${id}"] [data-test-id^="eu-role-"]`)]
        .map(e => e.textContent.trim())
        .sort(),
    userID,
  )

// The role names the open person's Roles list shows, each with its source.
const heldRoles = page =>
  page.raw.$$eval('[data-test-id^="eu-panel-role-"]', els =>
    els
      .filter(e => /^eu-panel-role-\d+$/.test(e.dataset.testId))
      .map(e => [...e.children].map(c => c.textContent.replace(/\s+/g, ' ').trim()).join(' ')),
  )

drive('an empty project offers New user', async page => {
  S.projectID = throwawayProject(NAME).projectID
  S.endUser = String(roleIn(S.projectID, 'end_user')?.roleID || '')
  check('the End user role exists', !!S.endUser)
  S.field = String(
    api('POST', '/system/roles/', { projectID: S.projectID, name: 'Field agent', meta: {} }).roleID,
  )
  check('a second role', !!S.field)

  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(), { until: tid('eu-empty') })
  check(
    'the lead',
    (await text(page, LEAD)).startsWith(
      'The people who use this application and the user group each one is in.',
    ),
  )
  check(
    'the empty register says roles come through a group',
    (await text(page, tid('eu-empty'))).includes('put them in a user group'),
  )
  check(
    'counts line',
    (await text(page, tid('eu-counts'))) === 'No end-users · no privacy notice published',
  )
  check('New user on the toolbar', (await count(page, tid('eu-new'))) === 1)
  check('Cards and List toggle', (await count(page, tid('view-list'))) === 1)
})

drive('an existing user is added with no access', async page => {
  await page.open(url(), { until: tid('eu-new') })
  await page.click(tid('eu-new'), { until: tid('eu-panel-search') })
  await still(page)
  const pane = await text(page, tid('eu-panel'))
  check('titled', pane.includes('Add a user to the project'), pane)
  check('no roles to pick', (await count(page, tid('eu-panel-roles'))) === 0)
  check('no group to pick', (await count(page, tid('eu-panel-group'))) === 0)
  check(
    'Add is off until someone is picked',
    await page.raw.locator(tid('eu-panel-submit')).isDisabled(),
  )
  check(
    'with no notice published there is nothing to record',
    (await text(page, tid('eu-panel-privacy-none'))).startsWith(
      'No privacy notice is published yet.',
    ) && !(await count(page, toggle)),
  )

  await pickUser(page, tid('eu-panel-search'), KB.name)
  await page.raw.locator(tid('eu-panel-picked')).waitFor({ timeout: 10000 })
  check(
    'Add is on once someone is picked',
    !(await page.raw.locator(tid('eu-panel-submit')).isDisabled()),
  )
  await shot(page, '01-add-existing')
  await page.click(tid('eu-panel-submit'), { settle: 0 })
  await addedThenBack(page)

  await page.raw.locator(tid(`eu-card-${KB.id}`)).waitFor({ timeout: 10000 })
  check('the card names them', (await text(page, inCard(KB.id, 'name'))) === KB.name)
  check('with no role chip', (await chips(page, KB.id)).length === 0)
  check(
    'and no privacy notice',
    (await text(page, inCard(KB.id, 'privacy-text'))) === 'No privacy notice published yet',
  )
  check('the project lists them through the API', addedTo(S.projectID).includes(KB.id))
  check(
    'and no role holds them',
    !holdersOf(S.endUser).includes(KB.id) && !holdersOf(S.field).includes(KB.id),
  )
})

drive('a new platform user is created with the privacy notice acknowledged', async page => {
  api('PUT', `/system/projects/${S.projectID}/privacy-notice/draft`, {
    title: 'Privacy notice',
    body: 'We keep your name and email.',
  })
  api('POST', `/system/projects/${S.projectID}/privacy-notice/publish`)
  await page.open(url(), { until: tid('eu-new') })
  await page.click(tid('eu-new'), { until: tid('eu-panel-tab-new') })
  await still(page)
  await page.click(tid('eu-panel-tab-new'), { until: tid('eu-panel-name') })
  await page.raw.locator(tid('eu-panel-name')).fill(NEW.name)
  await page.raw.locator(tid('eu-panel-email')).fill('not-an-email')
  check(
    'a malformed email is named',
    (await text(page, tid('eu-panel'))).includes('Enter an email address such as'),
  )
  await page.raw.locator(tid('eu-panel-email')).fill(NEW.email)
  check(
    'recording on their behalf names the version',
    (await text(page, toggle)).includes(
      'Only for an acknowledgement of version 1 given outside the application',
    ),
  )
  await page.raw.locator(toggle).click()
  check('and is on', await page.raw.locator(toggleInput).isChecked())
  await page.raw.locator(tid('eu-panel-privacy-note')).fill('Signed paper copy')
  await still(page)
  await shot(page, '02-add-new')
  await page.click(tid('eu-panel-submit'), { settle: 0 })
  await addedThenBack(page)

  const made = (api('GET', `/system/users/?email=${encodeURIComponent(NEW.email)}`).set || [])[0]
  S.newUser = String(made?.userID || '')
  check('the platform user exists', !!S.newUser && made?.name === NEW.name, made?.name)

  const client = (api('GET', '/system/auth/clients/?limit=100').set || []).find(
    c => c.handle === 'human-webapp',
  )
  const group = String(client?.security?.userGroup || '')
  check(
    'in the default sign-up group',
    !!group && String(made?.userGroupID) === group,
    `${made?.userGroupID} vs ${group}`,
  )
  check('added to the project', addedTo(S.projectID).includes(S.newUser))
  check('holding no role', !holdersOf(S.field).includes(S.newUser))
  const notice = noticesOf(S.projectID).find(n => String(n.userID) === S.newUser)
  check(
    'the notice is recorded on their behalf, with the note',
    !!notice?.acceptedAt && notice.method === 'recorded' && notice.note === 'Signed paper copy',
    JSON.stringify(notice),
  )

  await page.raw.locator(tid(`eu-card-${S.newUser}`)).waitFor({ timeout: 10000 })
  check('the card names them', (await text(page, inCard(S.newUser, 'name'))) === NEW.name)
  check('with the email', (await text(page, inCard(S.newUser, 'email'))) === NEW.email)
  check(
    'the version and date show',
    (await text(page, inCard(S.newUser, 'privacy-text'))) ===
      `Acknowledged v1 on ${await dayOf(page, notice?.acceptedAt)}`,
  )
  check(
    'counts line',
    (await text(page, tid('eu-counts'))) === '2 end-users · 1 acknowledged the current notice (v1)',
  )
  await shot(page, '03-cards')
})

drive('roles show read-only, from the group or held directly', async page => {
  const g = api('POST', '/system/user-groups/', {
    projectID: S.projectID,
    meta: { short: `Front desk ${STAMP}`, description: '' },
  })
  S.group = String(g?.userGroupID || '')
  check('a project group', !!S.group)
  api('POST', `/system/roles/${S.endUser}/member-g/${S.group}`)
  api('POST', `/system/roles/${S.field}/member/${S.newUser}`)

  await page.open(url(), { until: tid(`eu-card-${KB.id}`) })
  await page.click(inCard(KB.id, 'name'), { until: tid('eu-panel-roles') })
  await still(page)
  check('titled by the user', (await text(page, tid('panel-title'))) === KB.name)
  check('the section header steps aside', (await count(page, tid('pane-header'))) === 0)
  check(
    'Save is off until something changes',
    await page.raw.locator(tid('eu-panel-submit')).isDisabled(),
  )
  check('no role picker', (await count(page, `${tid('eu-panel-roles')} input`)) === 0)
  check(
    'with no role, it says where roles come from',
    (await text(page, tid('eu-panel-roles-hint'))) ===
      'No roles. A person gets roles from the user group they are in.',
  )
  check('the pane still offers removing them', (await count(page, tid('panel-delete'))) === 1)

  await page.click(tid('eu-panel-group'), { until: '.p-select-option' })
  await page.raw.locator('.p-select-option', { hasText: `Front desk ${STAMP}` }).click()
  await holds(page, () => document.querySelectorAll('[data-test-id^="eu-panel-role-"]').length > 0)
  check('the group takes them on the spot', groupOf(KB.id) === S.group)
  const roles = await heldRoles(page)
  check(
    'the group gives them End user, tagged with the group',
    roles.length === 1 && roles[0] === `End user from Front desk ${STAMP}`,
    roles.join(' | '),
  )
  await shot(page, '04-from-group')

  await page.raw.locator(toggle).click()
  await page.click(tid('eu-panel-submit'), { settle: 0 })
  await savedThenBack(page)
  const notice = noticesOf(S.projectID).find(n => String(n.userID) === KB.id)
  check('the notice is recorded', !!notice?.acceptedAt)
  check(
    'and shown',
    await textIs(
      page,
      inCard(KB.id, 'privacy-text'),
      `Acknowledged v1 on ${await dayOf(page, notice?.acceptedAt)}`,
    ),
  )
  check(
    'the card shows the group and its role',
    JSON.stringify(await chips(page, KB.id)) === JSON.stringify(['End user']) &&
      (await count(page, `${tid(`eu-card-${KB.id}`)} ${tid(`eu-group-${S.group}`)}`)) === 1,
  )

  await page.click(inCard(S.newUser, 'name'), { until: tid('eu-panel-roles') })
  await still(page)
  const direct = await heldRoles(page)
  check(
    'a role held directly says so',
    direct.length === 1 && direct[0] === 'Field agent held directly',
    direct.join(' | '),
  )
  check(
    'and how it is taken away',
    (await text(page, tid('eu-panel-roles-hint'))).includes(
      'Roles held directly are taken away only by removing the person from the project.',
    ),
  )
  check(
    'reopened, nothing is left to record',
    (await text(page, tid('eu-panel-privacy-accepted'))).startsWith('Acknowledged v1 on') &&
      !(await count(page, toggle)),
  )
  await shot(page, '05-held-directly')
  await back(page)
})

drive('the list view shows the same people', async page => {
  await page.open(url(), { until: tid('eu-grid') })
  await page.click(tid('view-list'), { until: tid('eu-table') })
  const row = `${tid('eu-table')} tr:has(${tid(`eu-row-${S.newUser}`)})`
  check('row name', (await text(page, `${row} ${tid('eu-row-name')}`)) === NEW.name)
  check('row email', (await text(page, `${row} ${tid('eu-row-email')}`)) === NEW.email)
  check('row roles', (await text(page, `${row} ${tid('eu-row-roles')}`)) === 'Field agent')
  check(
    'row privacy',
    (await text(page, `${row} ${tid('eu-row-privacy')}`)).startsWith('Acknowledged v1 on'),
  )
  check(
    'one three-dot menu, no separate edit, remove or act as: the row opens the user',
    (await count(page, `${row} ${tid('eu-row-menu')}`)) === 1 &&
      (await count(
        page,
        `${row} ${tid('eu-row-edit')}, ${row} ${tid('eu-row-remove')}, ${row} ${tid('eu-row-act-as')}`,
      )) === 0,
  )
  await shot(page, '06-list')
  await page.click(tid('view-cards'), { until: tid('eu-grid') })
})

drive('the menu suspends an account, marks it, and unsuspends it', async page => {
  await page.open(url(), { until: inCard(S.newUser, 'menu') })
  check('no Act as button on the card', (await count(page, inCard(S.newUser, 'act-as'))) === 0)
  await openMenu(page, S.newUser)
  const items = await menuItems(page)
  check(
    'it offers suspending and removing, in that order',
    items.filter(k => k !== 'actAs').join() === 'suspend,remove',
    items.join(),
  )
  check('the menu leaves the user closed', !new URL(page.raw.url()).searchParams.get('panel'))
  await page.click(tid('eu-menu-suspend'), { until: tid('eu-suspend-confirm') })
  const dialog = await text(page, '.p-confirmdialog')
  check(
    'the confirm says it is the whole account',
    dialog.includes(`${NEW.name} will not be able to sign in anywhere in @Human`),
    dialog,
  )
  await page.click(tid('eu-suspend-confirm'), { until: inCard(S.newUser, 'suspended') })
  check(
    'the card says Suspended',
    (await text(page, inCard(S.newUser, 'suspended'))) === 'Suspended',
  )
  check('the account is suspended', !!suspendedAt(S.newUser))
  await shot(page, '05-suspended')

  await openMenu(page, S.newUser)
  check(
    'suspended, it offers unsuspending and removing, never acting as them',
    (await menuItems(page)).join() === 'unsuspend,remove',
    (await menuItems(page)).join(),
  )
  await page.raw.locator(tid('eu-menu-unsuspend')).click()
  await gone(page, inCard(S.newUser, 'suspended'))
  check('the pill left', (await count(page, inCard(S.newUser, 'suspended'))) === 0)
  check('the account is active again', !suspendedAt(S.newUser))
})

drive(
  'remove, from the menu, asks first and takes the record, the roles and the group',
  async page => {
    await page.open(url(), { until: inCard(KB.id, 'menu') })
    await openMenu(page, KB.id)
    await page.click(tid('eu-menu-remove'), { until: tid('eu-remove-confirm') })
    const dialog = await text(page, '.p-confirmdialog')
    check(
      'names the user and what is kept',
      dialog.includes(`Remove “${KB.name}” from this project?`) &&
        dialog.includes('They keep their platform account'),
      dialog,
    )
    await page.click(tid('eu-remove-confirm'), { until: tid('eu-register') })
    await gone(page, tid(`eu-card-${KB.id}`))
    check('the card left', (await count(page, tid(`eu-card-${KB.id}`))) === 0)
    check('off the project', !addedTo(S.projectID).includes(KB.id))
    check('out of the project group', groupOf(KB.id) !== S.group)
    check('the account stays', !api('GET', `/system/users/${KB.id}`).deletedAt)

    await openMenu(page, S.newUser)
    await page.click(tid('eu-menu-remove'), { until: tid('eu-remove-confirm') })
    await page.click(tid('eu-remove-confirm'), { until: tid('eu-register') })
    await gone(page, tid(`eu-card-${S.newUser}`))
    check('a role held directly is taken too', !holdersOf(S.field).includes(S.newUser))
  },
)

drive('on the published version a user is added and the draft has them too', async page => {
  check('the database is reachable', !!DSN)
  setStatus('active')
  const draft = api('POST', `/system/projects/${S.projectID}/revision`)
  S.draft = String(draft.projectID)
  deleteAfter(S.draft)
  check('a draft branched from it', !!S.draft && draft.status === 'draft', draft.status)

  await page.open(url(), { until: tid('eu-new') })
  check(
    'no read-only note: end-users are shared by every version',
    (await count(page, tid('read-only-note'))) === 0,
  )
  await page.click(tid('eu-new'), { until: tid('eu-panel-search') })
  await still(page)
  await pickUser(page, tid('eu-panel-search'), TU.name)
  await page.click(tid('eu-panel-submit'), { settle: 0 })
  await addedThenBack(page)
  await page.raw.locator(tid(`eu-card-${TU.id}`)).waitFor({ timeout: 10000 })

  check('added on the live version', addedTo(S.projectID).includes(TU.id))
  check('the draft has them too', addedTo(S.draft).includes(TU.id))
  await shot(page, '07-published')

  await page.open(url(S.draft), { until: tid(`eu-card-${TU.id}`) })
  check('the draft lists them', (await count(page, tid(`eu-card-${TU.id}`))) === 1)

  await page.open(`/projects/${S.projectID}/build/roles`, {
    until: tid(`eur-card-${S.endUser}`),
  })
  await page.click(`${tid(`eur-card-${S.endUser}`)} ${tid('eur-card-name')}`, {
    until: tid('eur-panel-holders'),
  })
  check('Roles offers no person search', (await count(page, tid('eur-panel-search'))) === 0)
  check('nor a group search', (await count(page, tid('eur-panel-group-search'))) === 0)
  check(
    'nor removing a holder',
    (await count(
      page,
      '[data-test-id^="eur-holder-remove-"], [data-test-id^="eur-group-remove-"]',
    )) === 0,
  )
  check('the group holding it shows', (await count(page, tid(`eur-group-${S.group}`))) === 1)
  check(
    'and where holders are changed',
    (await text(page, tid('eur-panel-holders-hint'))).startsWith(
      'People get this role through a user group.',
    ),
  )
  await page.click(tid('eur-panel-go-groups'), { until: tid('pane-header') })
  check(
    'the link opens User groups',
    new URL(page.raw.url()).pathname.endsWith('/build/userGroups'),
    page.raw.url(),
  )
})

drive('put the project back to draft and remove what was made', async () => {
  setStatus('draft')
  if (S.group) api('DELETE', `/system/user-groups/${S.group}`)
  if (S.newUser) api('DELETE', `/system/users/${S.newUser}`)
  check(
    'the new user is deleted',
    !S.newUser || !!api('GET', `/system/users/${S.newUser}`).deletedAt,
  )
})
