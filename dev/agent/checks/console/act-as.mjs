// Acting as an end-user from Build › End-users, end to end on a throwaway draft
// project made through the API: a Tickets page, the default End user role
// allowed into the namespace, an end-user holding it and a published privacy
// notice they have not accepted. The admin picks Act as from the end-user's
// three-dot menu, which
// opens a new tab on the project's namespace as them, under the impersonation
// banner, held at the notice. Accept lets them in for that tab, a reload
// included, without recording an acceptance; ending it closes the tab.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/act-as.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { after, check, drive } from '../../drive.mjs'
import { api, deleteAfter, tid } from './_shared.mjs'

const SHOTS = checkDir('act-as')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))

const STAMP = Date.now().toString(36)
const HANDLE = `aa${STAMP}`
const S = {}
const madeUsers = []

const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })
const usersURL = () => `/projects/${S.projectID}/build/users`
const inCard = (id, part) => `${tid(`eu-card-${id}`)} ${tid(`eu-card-${part}`)}`
const acceptances = () => api('GET', `/system/projects/${S.projectID}/privacy-notices`).set || []

const allow = (component, rules) =>
  api('PATCH', `/${component}/permissions/${S.roleID}/rules`, {
    rules: rules.map(([resource, operation]) => ({ resource, operation, access: 'allow' })),
  })

drive('a draft project with a page, an end-user and a published notice', async () => {
  const project = api('POST', '/system/projects', {
    status: 'draft',
    handle: HANDLE,
    meta: { short: `Act as drive ${STAMP}`, icon: 'pi pi-folder', color: 'blue' },
  })
  S.projectID = String(project.projectID)
  deleteAfter(S.projectID)
  const ns = (S.namespaceID = String(project.config.namespaceID))

  const mod = api('POST', `/compose/namespace/${ns}/module/`, {
    name: 'Tickets',
    handle: 'tickets',
    meta: {},
    fields: [{ name: 'title', kind: 'String', label: 'Title' }],
  })
  S.moduleID = String(mod.moduleID)

  const spec = `${SHOTS}/pages.json`
  writeFileSync(
    spec,
    JSON.stringify({
      pages: [
        {
          handle: 'tickets_list',
          title: 'Ticket desk',
          visible: true,
          weight: 0,
          blocks: [
            {
              kind: 'RecordList',
              title: 'All tickets',
              xywh: [0, 0, 48, 40],
              options: { module: 'tickets', fields: [] },
            },
          ],
        },
      ],
    }),
  )
  execFileSync('python3', [`${AGENT}pagebuild.py`, HANDLE, spec], { encoding: 'utf8' })
  S.pageID = String(api('GET', `/compose/namespace/${ns}/page/?limit=10`).set[0].pageID)

  S.roleID = String(api('GET', `/system/roles/?projectID=${S.projectID}`).set[0].roleID)
  S.userID = String(
    api('POST', `/system/projects/${S.projectID}/end-users`, {
      projectID: S.projectID,
      name: `Ada Actas ${STAMP}`,
      email: `aa-${STAMP}@example.test`,
      roleIDs: [S.roleID],
    }).userID,
  )
  madeUsers.push(S.userID)

  const entry = api('GET', '/system/application/?limit=100').set.find(
    a => a.unify?.url === 'compose/',
  )
  allow('system', [
    [`corteza::system:application/${entry.applicationID}`, 'read'],
    [`corteza::system:application/${entry.applicationID}`, 'access'],
  ])
  const m = S.moduleID
  allow('compose', [
    ['corteza::compose/', 'namespaces.search'],
    [`corteza::compose:namespace/${ns}`, 'read'],
    [`corteza::compose:namespace/${ns}`, 'pages.search'],
    [`corteza::compose:namespace/${ns}`, 'modules.search'],
    [`corteza::compose:module/${ns}/${m}`, 'read'],
    [`corteza::compose:module/${ns}/${m}`, 'records.search'],
    [`corteza::compose:page/${ns}/${S.pageID}`, 'read'],
    [`corteza::compose:page-layout/${ns}/${S.pageID}/*`, 'read'],
  ])

  api('PUT', `/system/projects/${S.projectID}/privacy-notice/draft`, {
    title: 'Ticket desk privacy notice',
    body: 'We keep your name and email to answer your tickets.',
  })
  api('POST', `/system/projects/${S.projectID}/privacy-notice/publish`)

  check(
    'project, page, role, end-user and notice',
    Object.values(S).every(Boolean) &&
      !!api('GET', `/system/projects/${S.projectID}/privacy-notice`).current,
    JSON.stringify(S),
  )
})

drive(
  'Act as opens the namespace as the end-user, and Accept lets them in unrecorded',
  async page => {
    await page.raw.setViewportSize({ width: 1440, height: 900 })
    await page.open(usersURL(), { until: inCard(S.userID, 'menu') })
    check(
      'the card has no Act as button of its own',
      (await page.raw.locator(inCard(S.userID, 'act-as')).count()) === 0,
    )

    await page.raw.locator(inCard(S.userID, 'menu')).click()
    await page.raw.locator(tid('eu-menu-actAs')).waitFor({ timeout: 10000 })
    check(
      'the menu stays on the register, without opening the end-user',
      !new URL(page.raw.url()).searchParams.get('panel'),
    )
    await page.raw.locator(tid('eu-menu-actAs')).click()
    const dialog = page.raw.getByRole('alertdialog')
    await dialog.waitFor({ timeout: 10000 })
    check(
      'the confirm names the end-user',
      (await dialog.innerText()).includes(`Open a new tab as Ada Actas ${STAMP}?`),
    )

    const [tab] = await Promise.all([
      page.raw.context().waitForEvent('page'),
      dialog.getByRole('button', { name: 'Impersonate', exact: true }).click(),
    ])
    const banner = tab.locator('[data-testid="impersonation-banner"]')
    await banner.waitFor({ timeout: 30000 })
    check(
      'the banner names the end-user',
      /Acting as[\s\S]*Ada Actas/i.test(await banner.innerText()) &&
        (await banner.innerText()).includes(`Ada Actas ${STAMP}`),
    )
    // Wide enough that the sentence no longer fills the row.
    await tab.setViewportSize({ width: 2400, height: 900 })
    const bannerBox = await banner.boundingBox()
    const endBox = await tab.locator('[data-testid="impersonation-end"]').boundingBox()
    const gap = bannerBox.x + bannerBox.width - (endBox.x + endBox.width)
    check(
      'End impersonation sits at the right of the banner',
      gap < 32,
      `${Math.round(gap)}px from the edge`,
    )
    await tab.setViewportSize({ width: 1440, height: 900 })

    await tab.locator(tid('privacy-gate')).waitFor({ timeout: 30000 })
    check(
      'the tab is on the project namespace',
      new URL(tab.url()).pathname.includes(`/compose/namespace/${S.namespaceID}`),
      tab.url(),
    )
    check(
      'the gate says only they can accept',
      (await tab.locator(tid('privacy-gate-impersonating')).count()) === 1,
    )
    await tab.screenshot({ path: `${SHOTS}/gate.png` })
    await banner.screenshot({ path: `${SHOTS}/banner.png` })

    // the gate unmounts while it re-checks, so wait for the app itself
    const inApp = () =>
      tab
        .getByText('All tickets')
        .first()
        .waitFor({ timeout: 15000 })
        .then(async () => (await tab.locator(tid('privacy-gate')).count()) === 0)
        .catch(() => false)

    await tab.locator(tid('privacy-gate-accept')).click()
    check('Accept lets them into the app', await inApp())
    check(
      'without recording an acceptance',
      !acceptances().some(a => String(a.userID) === S.userID && a.accepted),
      JSON.stringify(acceptances()),
    )
    await tab.screenshot({ path: `${SHOTS}/in.png` })

    await tab.reload()
    await tab.locator('[data-testid="impersonation-banner"]').waitFor({ timeout: 30000 })
    check('a reload keeps them in', await inApp())

    await Promise.all([
      tab.waitForEvent('close'),
      tab.locator('[data-testid="impersonation-end"]').click(),
    ])
    check('ending closes the tab', tab.isClosed())
    check(
      'no acceptance was recorded for them',
      !acceptances().some(a => String(a.userID) === S.userID && a.accepted),
      JSON.stringify(acceptances()),
    )
    await shot(page, 'after')
  },
)

drive('the list view offers Act as in the row menu too', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(usersURL(), { until: tid('view-list') })
  await page.raw.locator(tid('view-list')).click()
  const menu = page.raw.locator(tid('eu-row-menu'))
  await menu.first().waitFor({ timeout: 10000 })
  check('one menu per end-user row', (await menu.count()) === 1)
  check('no Act as column', (await page.raw.locator(tid('eu-row-act-as')).count()) === 0)

  await menu.first().click()
  await page.raw.locator(tid('eu-menu-actAs')).click()
  const dialog = page.raw.getByRole('alertdialog')
  await dialog.waitFor({ timeout: 10000 })
  check(
    'it confirms acting as that end-user',
    (await dialog.innerText()).includes(`Open a new tab as Ada Actas ${STAMP}?`),
  )
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await page.raw.locator(tid('view-cards')).click()
})

after('delete the end-user', async () => {
  if (process.env.DRIVE_KEEP) return
  for (const id of madeUsers) api('DELETE', `/system/users/${id}`)
  check(
    'the end-user is deleted',
    madeUsers.every(id => !!api('GET', `/system/users/${id}`).deletedAt),
  )
})
