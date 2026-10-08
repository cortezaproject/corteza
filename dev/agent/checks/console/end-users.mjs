// Build › End-users, end to end on a throwaway draft project made through the
// API: an existing user added to a role, a new platform user created with the
// privacy notice recorded on their behalf, roles and privacy edited, the list view, removal,
// and the published pass. Publishing is stood in for by setting the project's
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

const holdersOf = roleID => (api('GET', `/system/roles/${roleID}/members`) || []).map(String)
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
  await holds(page, () => /^\d+$/.test(new URLSearchParams(location.search).get('record') || ''))
  await page.click(tid('eu-back'), { until: tid('eu-register') })
}

// Until an edit's Save has landed, then back.
const savedThenBack = async page => {
  await page.raw.locator(`${tid('record-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  await page.click(tid('eu-back'), { until: tid('eu-register') })
}

// Back from the open person to the register, nothing changed.
const back = page => page.click(tid('eu-back'), { until: tid('eu-register') })

// Picks the end-user roles in the open person's multi-select.
async function pickRoles(page, roleIDs) {
  await page.click(tid('eu-record-roles'), { until: tid(`eu-record-role-${roleIDs[0]}`) })
  for (const id of roleIDs) await page.raw.locator(tid(`eu-record-role-${id}`)).click()
  await page.raw.locator(tid('record-title')).click()
  await still(page)
}

const chips = (page, userID) =>
  page.raw.evaluate(
    id =>
      [...document.querySelectorAll(`[data-test-id="eu-card-${id}"] [data-test-id^="eu-role-"]`)]
        .map(e => e.textContent.trim())
        .sort(),
    userID,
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
    (await text(page, tid('section-lead'))).startsWith(
      'The people who use this application, and the access role each one holds.',
    ),
  )
  check(
    'counts line',
    (await text(page, tid('eu-counts'))) === 'No end-users · no privacy notice published',
  )
  check('New user on the toolbar', (await count(page, tid('eu-new'))) === 1)
  check('Cards and List toggle', (await count(page, tid('view-list'))) === 1)
})

drive('an existing user is added to a role', async page => {
  await page.open(url(), { until: tid('eu-new') })
  await page.click(tid('eu-new'), { until: tid('eu-record-search') })
  await still(page)
  const pane = await text(page, tid('eu-record'))
  check(
    'titled and explained',
    pane.includes('Add a user to the project') &&
      pane.includes(
        'Add an existing platform user or create a brand-new one, then assign the end-user roles they should hold.',
      ),
    pane,
  )
  check(
    'Add is off until someone and a role are picked',
    await page.raw.locator(tid('eu-record-submit')).isDisabled(),
  )
  check(
    'with no notice published there is nothing to record',
    (await text(page, tid('eu-record-privacy-none'))).startsWith(
      'No privacy notice is published yet.',
    ) && !(await count(page, '#eu-privacy')),
  )

  await pickUser(page, tid('eu-record-search'), KB.name)
  await page.raw.locator(tid('eu-record-picked')).waitFor({ timeout: 10000 })
  await pickRoles(page, [S.endUser])
  await shot(page, '01-add-existing')
  await page.click(tid('eu-record-submit'), { settle: 0 })
  await addedThenBack(page)

  await page.raw.locator(tid(`eu-card-${KB.id}`)).waitFor({ timeout: 10000 })
  check('the card names them', (await text(page, inCard(KB.id, 'name'))) === KB.name)
  check(
    'with the role chip',
    JSON.stringify(await chips(page, KB.id)) === JSON.stringify(['End user']),
  )
  check(
    'and no privacy notice',
    (await text(page, inCard(KB.id, 'privacy-text'))) === 'No privacy notice published yet',
  )
  check('they hold the role through the API', holdersOf(S.endUser).includes(KB.id))
})

drive('a new platform user is created with the privacy notice accepted', async page => {
  api('PUT', `/system/projects/${S.projectID}/privacy-notice/draft`, {
    title: 'Privacy notice',
    body: 'We keep your name and email.',
  })
  api('POST', `/system/projects/${S.projectID}/privacy-notice/publish`)
  await page.open(url(), { until: tid('eu-new') })
  await page.click(tid('eu-new'), { until: tid('eu-record-tab-new') })
  await still(page)
  await page.click(tid('eu-record-tab-new'), { until: tid('eu-record-name') })
  await page.raw.locator(tid('eu-record-name')).fill(NEW.name)
  await page.raw.locator(tid('eu-record-email')).fill('not-an-email')
  check(
    'a malformed email is named',
    (await text(page, tid('eu-record'))).includes('Enter an email address such as'),
  )
  await page.raw.locator(tid('eu-record-email')).fill(NEW.email)
  await pickRoles(page, [S.field])
  check(
    'recording on their behalf names the version',
    (await text(page, tid('eu-record-privacy-hint'))).startsWith(
      'Only for an acceptance of version 1 given outside the application',
    ),
  )
  await page.raw.locator('#eu-privacy').click()
  check('and is on', await page.raw.locator('#eu-privacy').isChecked())
  await page.raw.locator(tid('eu-record-privacy-note')).fill('Signed paper copy')
  await still(page)
  await shot(page, '02-add-new')
  await page.click(tid('eu-record-submit'), { settle: 0 })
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
  check('holding the role', holdersOf(S.field).includes(S.newUser))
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
      `Accepted v1 on ${await dayOf(page, notice?.acceptedAt)}`,
  )
  check(
    'counts line',
    (await text(page, tid('eu-counts'))) === '2 end-users · 1 accepted the current notice (v1)',
  )
  await shot(page, '03-cards')
})

drive('edit opens clean and saves roles and the privacy notice', async page => {
  await page.open(url(), { until: tid(`eu-card-${KB.id}`) })
  await page.click(inCard(KB.id, 'name'), { until: tid('eu-record-roles') })
  await still(page)
  check('titled by the user', (await text(page, tid('record-title'))) === KB.name)
  check(
    'the section under them',
    (await text(page, tid('record-subtitle'))).startsWith('End-users · '),
  )
  check('the section header steps aside', (await count(page, tid('pane-header'))) === 0)
  check(
    'Save is off until something changes',
    await page.raw.locator(tid('eu-record-submit')).isDisabled(),
  )
  check('the held role is picked', (await text(page, tid('eu-record-roles'))).includes('End user'))
  await pickRoles(page, [S.field])
  await page.raw.locator('#eu-privacy').click()
  await page.click(tid('eu-record-submit'), { settle: 0 })
  await savedThenBack(page)

  check(
    'both chips',
    await holds(
      page,
      id =>
        document.querySelectorAll(`[data-test-id="eu-card-${id}"] [data-test-id^="eu-role-"]`)
          .length === 2,
      KB.id,
    ),
  )
  check(
    'holds both through the API',
    holdersOf(S.endUser).includes(KB.id) && holdersOf(S.field).includes(KB.id),
  )
  const notice = noticesOf(S.projectID).find(n => String(n.userID) === KB.id)
  check('the notice is recorded', !!notice?.acceptedAt)
  check(
    'and shown',
    await textIs(
      page,
      inCard(KB.id, 'privacy-text'),
      `Accepted v1 on ${await dayOf(page, notice?.acceptedAt)}`,
    ),
  )

  await page.click(inCard(KB.id, 'name'), { until: tid('eu-record-roles') })
  await still(page)
  check(
    'reopened, it says they accepted and nothing is left to record',
    (await text(page, tid('eu-record-privacy-accepted'))).startsWith('Accepted v1 on') &&
      !(await count(page, '#eu-privacy')),
  )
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
    (await text(page, `${row} ${tid('eu-row-privacy')}`)).startsWith('Accepted v1 on'),
  )
  check(
    'no row edit or remove: the row opens the user',
    (await count(page, `${row} ${tid('eu-row-edit')}, ${row} ${tid('eu-row-remove')}`)) === 0,
  )
  await shot(page, '04-list')
  await page.click(tid('view-cards'), { until: tid('eu-grid') })
})

drive('remove, from the open user, asks first and takes every role away', async page => {
  await page.open(url(), { until: tid(`eu-card-${S.newUser}`) })
  check('no remove on the card', (await count(page, inCard(S.newUser, 'remove'))) === 0)
  await page.click(inCard(S.newUser, 'name'), { until: tid('record-delete') })
  await page.click(tid('record-delete'), { until: tid('eu-remove-confirm') })
  const dialog = await text(page, '.p-confirmdialog')
  check(
    'names the user and what is kept',
    dialog.includes(`Remove “${NEW.name}” from every end-user role of this project?`) &&
      dialog.includes('They keep their platform account'),
    dialog,
  )
  await page.click(tid('eu-remove-confirm'), { until: tid('eu-register') })
  await gone(page, tid(`eu-card-${S.newUser}`))
  check('back on the register', (await count(page, tid('eu-record-roles'))) === 0)
  check('the card left', (await count(page, tid(`eu-card-${S.newUser}`))) === 0)
  check(
    'no role holds them',
    !holdersOf(S.field).includes(S.newUser) && !holdersOf(S.endUser).includes(S.newUser),
  )
  check('the account stays', !api('GET', `/system/users/${S.newUser}`).deletedAt)
})

drive('on the published version a user is added and the draft has them too', async page => {
  check('the database is reachable', !!DSN)
  setStatus('active')
  const draft = api('POST', `/system/projects/${S.projectID}/revision`)
  S.draft = String(draft.projectID)
  deleteAfter(S.draft)
  check('a draft branched from it', !!S.draft && draft.status === 'draft', draft.status)
  S.draftEndUser = String(roleIn(S.draft, 'end_user')?.roleID || '')
  check(
    'the draft starts with the live holders',
    holdersOf(S.draftEndUser).includes(KB.id),
    holdersOf(S.draftEndUser).join(),
  )

  await page.open(url(), { until: tid('eu-new') })
  check(
    'no read-only note: end-users are shared by every version',
    (await count(page, tid('read-only-note'))) === 0,
  )
  check('New user is still offered', (await count(page, tid('eu-new'))) === 1)
  await page.click(inCard(KB.id, 'name'), { until: tid('eu-record-roles') })
  check('a card opens the user to edit', (await count(page, tid('eu-record-submit'))) === 1)
  await back(page)

  await page.click(tid('eu-new'), { until: tid('eu-record-search') })
  await still(page)
  await pickUser(page, tid('eu-record-search'), TU.name)
  await pickRoles(page, [S.endUser])
  await page.click(tid('eu-record-submit'), { settle: 0 })
  await addedThenBack(page)
  await page.raw.locator(tid(`eu-card-${TU.id}`)).waitFor({ timeout: 10000 })

  check('the live role holds them', holdersOf(S.endUser).includes(TU.id))
  check('the draft role holds them too', holdersOf(S.draftEndUser).includes(TU.id))
  check(
    'a session for them reads both roles',
    (api('GET', `/system/roles/?memberID=${TU.id}&limit=500`).set || [])
      .map(r => String(r.roleID))
      .filter(id => id === S.endUser || id === S.draftEndUser).length === 2,
  )
  await shot(page, '05-published')

  await page.open(url(S.draft), { until: tid(`eu-card-${TU.id}`) })
  check(
    'the draft lists them',
    JSON.stringify(await chips(page, TU.id)) === JSON.stringify(['End user']),
  )

  await page.open(`/projects/${S.projectID}/build/roles`, {
    until: tid(`eur-card-${S.endUser}`),
  })
  await page.click(`${tid(`eur-card-${S.endUser}`)} ${tid('eur-card-name')}`, {
    until: tid('eur-record-holders'),
  })
  check(
    'End-user roles offers the search on the live version',
    (await count(page, tid('eur-record-search'))) === 1,
  )
  check('and removing a holder', (await count(page, tid(`eur-holder-remove-${TU.id}`))) === 1)
  await page.click(tid(`eur-holder-remove-${TU.id}`), { settle: 0 })
  await gone(page, tid(`eur-holder-${TU.id}`))
  check(
    'removed there, gone from the draft too',
    !holdersOf(S.endUser).includes(TU.id) && !holdersOf(S.draftEndUser).includes(TU.id),
  )
})

drive('put the project back to draft and remove the new user', async () => {
  setStatus('draft')
  if (S.newUser) api('DELETE', `/system/users/${S.newUser}`)
  check(
    'the new user is deleted',
    !S.newUser || !!api('GET', `/system/users/${S.newUser}`).deletedAt,
  )
})
