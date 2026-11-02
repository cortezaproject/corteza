// Build › Progressive web apps, end to end on a throwaway project made through
// the API. As the members themselves, by tokens the server CLI mints: a
// builder adds, edits and removes a PWA on the draft, and the four
// requirements read right (a plain store or none fails Secure by design); a
// machine client is refused; a member who only reads Build sees it and cannot
// change it; someone outside the project sees nothing; another project's
// client is refused; the published version is read-only and its new revision
// carries a copy, stores included. In the console: only sign-in clients are
// offered, a new PWA's requirements follow the pane as its stores and
// controls are filled in, it saves, an edit saves, the list view, the
// published version read-only, and remove. Deleting the project takes its PWAs.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/pwa.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { stack } from '../../stack.mjs'
import {
  api,
  deleteProject,
  draftRevision,
  gone,
  setLive,
  still,
  suiteUser,
  throwawayProject,
  tid,
} from './_shared.mjs'

const SHOTS = checkDir('pwa')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const { HUMAN_API } = stack()
const STAMP = Date.now().toString(36)

const S = {}
const pwas = id => `/system/projects/${id}/pwas/`
const url = id => `/projects/${id}/build/pwa`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const DSN = () =>
  execFileSync(
    'bash',
    [
      '-c',
      'grep ^DB_DSN= "$0" | cut -d= -f2-',
      fileURLToPath(new URL('../../../../server/.env', import.meta.url)),
    ],
    { encoding: 'utf8' },
  ).trim()
const sql = q => execFileSync('psql', [DSN(), '-tAc', q], { encoding: 'utf8' }).trim()

// A token for a person, minted by the server CLI the way token.sh mints the agent's.
const tokenOf = email => {
  const out = execFileSync(
    'bash',
    [
      '-c',
      'source "$0/common.sh" && server_cli auth jwt "$1" --scope profile --scope api 2>&1',
      AGENT,
      email,
    ],
    { encoding: 'utf8' },
  )
  return out.match(/ey[\w-]+\.[\w-]+\.[\w-]+/)?.[0] || ''
}

/** One call as `who`: { response } or { error } (the error's message). */
const as = async (who, method, path, body) => {
  const res = await fetch(`${HUMAN_API}${path}`, {
    method,
    headers: { Authorization: `Bearer ${who.token}`, 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  const raw = await res.text()
  try {
    const out = JSON.parse(raw)
    return out.error ? { error: out.error.message } : { response: out.response }
  } catch {
    return { error: raw.split('\n')[0] }
  }
}

const person = n => {
  const u = suiteUser(n)
  const email = api('GET', `/system/users/${u.id}`).email
  return { ...u, email, token: tokenOf(email) }
}

const listAs = async (who, projectID = S.projectID) =>
  (await as(who, 'GET', pwas(projectID))).response?.set || []

const req = (f, key) => (f?.requirements || []).find(r => r.key === key) || {}

const authClient = (projectID, name, extra = {}) =>
  String(
    api('POST', '/system/auth/clients/', {
      projectID,
      handle: `pwa_${STAMP}_${name.toLowerCase().replace(/\W+/g, '_')}`,
      meta: { name },
      validGrant: 'authorization_code',
      redirectURI: 'https://app.example.com/callback',
      scope: 'profile api',
      enabled: true,
      ...extra,
    }).authClientID,
  )

const SIGNIN_CONTROLS = ['https', 'csp', 'tokens', 'swscope', 'cachepd', 'wipe', 'session']
const STORES = [
  { name: 'inspections', kind: 'indexeddb', encryption: 'session' },
  { name: 'photo-cache', kind: 'cache', encryption: 'device' },
]

const full = extra => ({
  name: 'Field inspections',
  url: 'https://inspect.example.com/',
  access: 'signin',
  clientID: S.signIn,
  controls: SIGNIN_CONTROLS,
  stores: STORES,
  maintainerType: 'person',
  maintainerUserID: S.builder.id,
  sourceVersion: 'v1.4.0',
  sourceRepo: 'https://git.example.com/apps/inspect',
  sourceRef: 'v1.4.0',
  ...extra,
})

drive('members reach the PWAs by their project role', async () => {
  S.projectID = throwawayProject(`PWA drive ${STAMP}`).projectID

  const builder = person(0)
  const reader = person(1)
  const outsider = person(2)
  api('POST', `/system/projects/${S.projectID}/members`, { userID: builder.id, role: 'builder' })
  api('POST', `/system/projects/${S.projectID}/members`, {
    userID: reader.id,
    role: 'data-protection-officer',
  })
  S.builder = builder
  S.signIn = authClient(S.projectID, 'Inspector sign-in')
  S.machine = authClient(S.projectID, 'Back office sync', {
    validGrant: 'client_credentials',
    redirectURI: '',
    security: { impersonateUser: builder.id },
  })
  S.otherProject = throwawayProject(`PWA other ${STAMP}`).projectID
  S.otherClient = authClient(S.otherProject, 'Not ours')
  // The access index refreshes on its own after a membership change.
  await new Promise(r => setTimeout(r, 2500))

  const onMachine = await as(builder, 'POST', pwas(S.projectID), full({ clientID: S.machine }))
  check(
    'a machine client is refused',
    /sign in through/.test(onMachine.error || ''),
    onMachine.error,
  )

  const made = await as(
    builder,
    'POST',
    pwas(S.projectID),
    full({ stores: [...STORES, { name: 'settings', kind: 'local', encryption: 'none' }] }),
  )
  const w = made.response
  check('a builder adds a PWA on the draft', !!w?.projectPwaID, made.error)
  check(
    'a plain store fails Secure by design, by name',
    req(w, 'sec').met === false && JSON.stringify(req(w, 'sec').plain) === '["settings"]',
    JSON.stringify(w?.requirements),
  )
  check(
    'and it meets the other three',
    ['auth', 'code', 'maint'].every(k => req(w, k).met),
    JSON.stringify(w?.requirements),
  )
  check(
    'its stores are kept',
    (w?.meta?.stores || []).map(s => s.name).join() === 'inspections,photo-cache,settings',
    JSON.stringify(w?.meta?.stores),
  )
  S.id = w?.projectPwaID

  const encrypted = await as(builder, 'PUT', `${pwas(S.projectID)}${S.id}`, full())
  check(
    'with every store encrypted it meets all four',
    (encrypted.response?.requirements || []).every(r => r.met),
    encrypted.error || JSON.stringify(encrypted.response?.requirements),
  )
  const bare = await as(builder, 'PUT', `${pwas(S.projectID)}${S.id}`, full({ stores: [] }))
  check(
    'with no store declared it fails Secure by design',
    req(bare.response, 'sec').noStores === true && req(bare.response, 'sec').met === false,
    bare.error || JSON.stringify(bare.response?.requirements),
  )
  const pub = await as(builder, 'PUT', `${pwas(S.projectID)}${S.id}`, {
    name: 'Field inspections',
    access: 'public',
    clientID: S.signIn,
    controls: SIGNIN_CONTROLS,
    stores: STORES,
  })
  check(
    'made public it misses the public controls and loses what was not sent',
    JSON.stringify(req(pub.response, 'sec').missing) === '["rate","scope"]' &&
      req(pub.response, 'code').met === false &&
      req(pub.response, 'maint').met === false,
    pub.error || JSON.stringify(pub.response?.requirements),
  )
  const machineLater = await as(
    builder,
    'PUT',
    `${pwas(S.projectID)}${S.id}`,
    full({ access: 'public', clientID: S.machine }),
  )
  check(
    'a public PWA is refused a machine client too',
    /sign in through/.test(machineLater.error || ''),
    machineLater.error,
  )

  const mine = await listAs(builder)
  check(
    'the builder lists it and may change it',
    mine.length === 1 && mine[0].canUpdate === true && mine[0].canDelete === true,
    JSON.stringify(mine.map(x => [x.projectPwaID, x.canUpdate])),
  )

  const read = await listAs(reader)
  check(
    'a member who only reads Build sees it, read-only',
    read.length === 1 && read[0].canUpdate === false && read[0].canDelete === false,
    JSON.stringify(read.map(x => [x.projectPwaID, x.canUpdate])),
  )
  const readerEdit = await as(reader, 'PUT', `${pwas(S.projectID)}${S.id}`, { name: 'Reader' })
  check(
    'and cannot change it',
    /not allowed|permission/.test(readerEdit.error || ''),
    readerEdit.error,
  )
  const readerMake = await as(reader, 'POST', pwas(S.projectID), { name: 'Reader app' })
  check('nor add one', /not allowed|permission/.test(readerMake.error || ''), readerMake.error)
  const readerDrop = await as(reader, 'DELETE', `${pwas(S.projectID)}${S.id}`)
  check('nor remove it', /not allowed|permission/.test(readerDrop.error || ''), readerDrop.error)

  check('someone outside the project lists nothing', (await listAs(outsider)).length === 0)
  const peek = await as(outsider, 'GET', `${pwas(S.projectID)}${S.id}`)
  check('and cannot read it', /not allowed|permission/.test(peek.error || ''), peek.error)

  const borrowed = await as(builder, 'POST', pwas(S.projectID), {
    name: 'Borrowed client',
    clientID: S.otherClient,
  })
  check(
    "another project's client is refused",
    /project's own/.test(borrowed.error || ''),
    borrowed.error,
  )

  const extra = await as(builder, 'POST', pwas(S.projectID), { name: 'Short lived' })
  const drop = await as(builder, 'DELETE', `${pwas(S.projectID)}${extra.response?.projectPwaID}`)
  check('the builder removes one', !extra.error && !drop.error, extra.error || drop.error)
  check('and it is gone', (await listAs(builder)).length === 1)

  // Published: the version's PWAs are as published; the new revision copies them.
  setLive(S.projectID)
  const late = await as(builder, 'POST', pwas(S.projectID), { name: 'Late app' })
  check('the published version takes no new PWA', /read-only/.test(late.error || ''), late.error)
  const lateEdit = await as(builder, 'PUT', `${pwas(S.projectID)}${S.id}`, { name: 'Late edit' })
  check('nor an edit', /read-only/.test(lateEdit.error || ''), lateEdit.error)
  S.draft = draftRevision(S.projectID)
  const copied = api('GET', pwas(S.draft)).set || []
  check(
    'a new revision carries a copy of its PWAs, stores included',
    copied.length === 1 &&
      copied[0].name === 'Field inspections' &&
      copied[0].projectPwaID !== S.id &&
      copied[0].clientID === S.signIn &&
      (copied[0].meta?.stores || []).length === 2,
    JSON.stringify(copied.map(x => [x.projectPwaID, x.name, x.meta?.stores])),
  )
  S.copy = copied[0]?.projectPwaID
})

drive('the console adds, edits and removes a PWA', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(S.draft), { until: tid(`pwa-card-${S.copy}`) })
  check('the warning about Support leads', (await count(page, tid('pwa-warn'))) === 1)
  check(
    'the copied PWA reads open, missing the public controls',
    (await count(page, `${tid(`pwa-card-${S.copy}`)} ${tid('pwa-card-readiness-open')}`)) === 1 &&
      (await count(page, `${tid(`pwa-card-${S.copy}`)} ${tid('pwa-card-gate-sec-open')}`)) === 1,
  )
  check(
    'the counts say none meets all four',
    (await text(page, tid('pwa-counts'))).startsWith('0 of 1'),
  )
  check(
    'the section is no longer marked unbuilt',
    (await count(page, tid('section-unbuilt-pwa'))) === 0,
  )
  await still(page)
  await shot(page, '01-register')

  await page.click(tid('pwa-new'), { until: tid('pwa-panel') })
  check(
    'Add is off until it has a name',
    await page.raw.locator(tid('pwa-panel-submit')).isDisabled(),
  )
  check(
    'a new PWA misses all four',
    (await count(
      page,
      `${tid('pwa-gates')} [data-test-id^="pwa-gate-"][data-test-id$="-open"]`,
    )) === 4,
  )
  check('it says no store is declared', (await count(page, tid('pwa-no-stores'))) === 1)
  await page.fill(tid('pwa-name'), 'Offline case notes')
  await page.fill(tid('pwa-url'), 'https://notes.example.com/')
  await page.click(tid('pwa-store-add'), { until: tid('pwa-store-0') })
  check(
    'a store with no name keeps it from saving',
    await page.raw.locator(tid('pwa-panel-submit')).isDisabled(),
  )
  await page.fill(tid('pwa-store-0-name'), 'drafts')
  await page.click(tid('pwa-store-add'), { until: tid('pwa-store-1') })
  await page.fill(tid('pwa-store-1-name'), 'settings')
  await page.click(tid('pwa-store-1-encryption'), { until: tid('pwa-encryption-none') })
  await page.raw.locator(tid('pwa-encryption-none')).click()
  check('the plain store is flagged', (await count(page, tid('pwa-store-1-plain'))) === 1)
  for (const k of SIGNIN_CONTROLS) {
    await page.raw.locator(`${tid(`pwa-control-${k}`)} input`).click({ force: true })
  }
  check(
    'with a plain store Secure by design stays open, naming it',
    (await count(page, tid('pwa-gate-sec-open'))) === 1 &&
      (await text(page, tid('pwa-gates'))).includes('settings'),
    await text(page, tid('pwa-gates')),
  )
  await page.click(tid('pwa-store-1-remove'))
  check(
    'with it removed the controls and stores are met',
    (await count(page, tid('pwa-gate-sec-met'))) === 1,
  )

  await page.click(tid('pwa-client'), { until: tid(`pwa-client-${S.signIn}`) })
  check(
    'only clients people sign in through are offered',
    (await count(page, tid(`pwa-client-${S.machine}`))) === 0,
  )
  await page.raw.locator(tid(`pwa-client-${S.signIn}`)).click()
  check('the sign-in client meets Auth client', (await count(page, tid('pwa-gate-auth-met'))) === 1)
  await page.click(tid('pwa-maintainer-type-org'), { until: tid('pwa-maintainer-name') })
  await page.fill(tid('pwa-maintainer-name'), 'Brightline Studio')
  await page.fill(tid('pwa-source-version'), 'v0.1.0')
  await page.fill(tid('pwa-source-ref'), 'e4d92b1')
  await page.fill(tid('pwa-source-repo'), 'https://git.example.com/apps/case-notes')
  check(
    'filled in, it meets all four',
    (await count(page, tid('pwa-gates-ready'))) === 1,
    await text(page, tid('pwa-gates')),
  )
  await still(page)
  await shot(page, '02-new')
  await page.click(tid('pwa-panel-submit'))
  await page.raw.waitForURL(/panel=\d+/, { timeout: 10000 })
  check('without a discard question', !(await count(page, '.p-dialog')))
  const made = (api('GET', pwas(S.draft)).set || []).find(x => x.name === 'Offline case notes')
  S.made = made?.projectPwaID
  check(
    'it is saved on the draft with its store, meeting all four',
    made?.projectID === S.draft &&
      (made?.meta?.stores || []).map(s => `${s.name}:${s.encryption}`).join() ===
        'drafts:session' &&
      (made?.requirements || []).every(r => r.met),
    JSON.stringify(made),
  )
  await page.open(`${url(S.draft)}?panel=${S.made}`, { until: tid('pwa-panel') })
  await still(page)
  check('the pane opens clean', await page.raw.locator(tid('pwa-panel-submit')).isDisabled())
  await page.click(tid('pwa-store-0-encryption'), { until: tid('pwa-encryption-device') })
  await page.raw.locator(tid('pwa-encryption-device')).click()
  check(
    'a store edit makes it dirty',
    !(await page.raw.locator(tid('pwa-panel-submit')).isDisabled()),
  )
  await page.click(tid('pwa-panel-submit'))
  await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  check(
    'the edit saves',
    api('GET', `${pwas(S.draft)}${S.made}`).meta?.stores?.[0]?.encryption === 'device',
  )
  await page.click(tid('pwa-back'), { until: tid('pwa-register') })
  check(
    'its card reads ready',
    (await count(page, `${tid(`pwa-card-${S.made}`)} ${tid('pwa-card-readiness-ready')}`)) === 1,
  )
  check('the counts follow', (await text(page, tid('pwa-counts'))).startsWith('1 of 2'))
  await still(page)
  await shot(page, '03-cards')

  await page.click(tid('view-list'), { until: tid(`pwa-row-${S.made}`) })
  check('the list view lists both', (await count(page, tid(`pwa-row-${S.copy}`))) === 1)
  await still(page)
  await shot(page, '04-list')
  await page.click(tid('view-cards'), { until: tid(`pwa-card-${S.made}`) })

  await page.click(tid(`pwa-card-${S.made}`), { until: tid('pwa-panel') })
  await page.click(tid('panel-delete'), { until: tid('pwa-delete-confirm') })
  check(
    'remove says the auth client stays',
    (await text(page, '.p-dialog')).includes('Its auth client is left as it is'),
  )
  await page.click(tid('pwa-delete-confirm'), { until: tid('pwa-register') })
  await gone(page, tid(`pwa-card-${S.made}`))
  check('remove takes it off', (api('GET', pwas(S.draft)).set || []).length === 1)

  await page.open(url(S.projectID), { until: tid(`pwa-card-${S.id}`) })
  check('the published version offers no Add', (await count(page, tid('pwa-new'))) === 0)
  await page.click(tid(`pwa-card-${S.id}`), { until: tid('pwa-panel') })
  check(
    'and its pane is read-only',
    (await page.raw.locator(tid('pwa-name')).isDisabled()) &&
      (await count(page, tid('pwa-panel-submit'))) === 0 &&
      (await count(page, tid('pwa-store-add'))) === 0,
  )
  await still(page)
  await shot(page, '05-published')
})

drive('deleting a project takes its PWAs', async () => {
  const p = throwawayProject(`PWA delete ${STAMP}`).projectID
  api('POST', pwas(p), { name: 'Goes with the project' })
  deleteProject(p)
  check(
    'no live PWA of the deleted project is left',
    sql(`select count(*) from project_pwas where rel_project=${p} and deleted_at is null`) === '0',
  )
  // The published root goes back to a draft so the suite's clean-up can delete it.
  sql(`update projects set status='draft' where id=${S.projectID}`)
})
