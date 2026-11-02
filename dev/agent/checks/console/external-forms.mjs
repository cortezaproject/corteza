// Build › External Forms, end to end on a throwaway project made through the
// API. As the members themselves, by tokens the server CLI mints: a builder
// adds, edits and removes a form on the draft, and the four requirements read
// right (a sign-in form on a machine client fails Auth client); a member who
// only reads Build sees it and cannot change it; someone outside the project
// sees nothing; another project's client is refused; the published version is
// read-only and its new revision carries a copy. In the console: a new form's
// requirements follow the pane as it is filled in, it saves, an edit saves,
// the list view, the published version read-only, and remove. Deleting the
// project takes its forms.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/external-forms.mjs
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

const SHOTS = checkDir('external-forms')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const { HUMAN_API } = stack()
const STAMP = Date.now().toString(36)

const S = {}
const forms = id => `/system/projects/${id}/external-forms/`
const url = id => `/projects/${id}/build/externalForms`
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
  (await as(who, 'GET', forms(projectID))).response?.set || []

const req = (f, key) => (f?.requirements || []).find(r => r.key === key) || {}

const authClient = (projectID, name, extra = {}) =>
  String(
    api('POST', '/system/auth/clients/', {
      projectID,
      handle: `ef_${STAMP}_${name.toLowerCase().replace(/\W+/g, '_')}`,
      meta: { name },
      validGrant: 'authorization_code',
      redirectURI: 'https://forms.example.com/callback',
      scope: 'profile api',
      enabled: true,
      ...extra,
    }).authClientID,
  )

const SIGNIN_CONTROLS = ['https', 'validate', 'nostore', 'csp', 'session']

drive('members reach the forms by their project role', async () => {
  S.projectID = throwawayProject(`External forms drive ${STAMP}`).projectID

  const builder = person(0)
  const reader = person(1)
  const outsider = person(2)
  api('POST', `/system/projects/${S.projectID}/members`, { userID: builder.id, role: 'builder' })
  api('POST', `/system/projects/${S.projectID}/members`, {
    userID: reader.id,
    role: 'data-protection-officer',
  })
  S.builder = builder
  S.signIn = authClient(S.projectID, 'Citizen portal')
  S.machine = authClient(S.projectID, 'Back office sync', {
    validGrant: 'client_credentials',
    redirectURI: '',
    security: { impersonateUser: builder.id },
  })
  S.otherProject = throwawayProject(`External forms other ${STAMP}`).projectID
  S.otherClient = authClient(S.otherProject, 'Not ours')
  // The access index refreshes on its own after a membership change.
  await new Promise(r => setTimeout(r, 2500))

  const made = await as(builder, 'POST', forms(S.projectID), {
    name: 'Benefit change',
    url: 'https://forms.example.com/benefit',
    access: 'signin',
    clientID: S.machine,
    controls: SIGNIN_CONTROLS,
    maintainerType: 'person',
    maintainerUserID: builder.id,
    sourceVersion: 'v2.1.0',
    sourceRepo: 'https://git.example.com/forms/benefit',
    sourceRef: 'v2.1.0',
  })
  const f = made.response
  check('a builder adds a form on the draft', !!f?.projectExternalFormID, made.error)
  check(
    'a sign-in form on a machine client fails Auth client',
    req(f, 'auth').met === false && req(f, 'auth').reason === 'machine',
    JSON.stringify(f?.requirements),
  )
  check(
    'and meets the other three',
    ['sec', 'code', 'maint'].every(k => req(f, k).met),
    JSON.stringify(f?.requirements),
  )
  S.id = f?.projectExternalFormID

  const moved = await as(builder, 'PUT', `${forms(S.projectID)}${S.id}`, {
    name: 'Benefit change',
    url: 'https://forms.example.com/benefit',
    access: 'signin',
    clientID: S.signIn,
    controls: SIGNIN_CONTROLS,
    maintainerType: 'person',
    maintainerUserID: builder.id,
    sourceVersion: 'v2.1.0',
    sourceRepo: 'https://git.example.com/forms/benefit',
    sourceRef: 'v2.1.0',
  })
  check(
    'on the sign-in client it meets all four',
    (moved.response?.requirements || []).every(r => r.met),
    moved.error || JSON.stringify(moved.response?.requirements),
  )
  const pub = await as(builder, 'PUT', `${forms(S.projectID)}${S.id}`, {
    name: 'Benefit change',
    access: 'public',
    clientID: S.signIn,
    controls: SIGNIN_CONTROLS,
  })
  check(
    'made public it misses the public controls and loses what was not sent',
    JSON.stringify(req(pub.response, 'sec').missing) === '["bot","rate","scope"]' &&
      req(pub.response, 'code').met === false &&
      req(pub.response, 'maint').met === false,
    pub.error || JSON.stringify(pub.response?.requirements),
  )

  const mine = await listAs(builder)
  check(
    'the builder lists it and may change it',
    mine.length === 1 && mine[0].canUpdate === true && mine[0].canDelete === true,
    JSON.stringify(mine.map(x => [x.projectExternalFormID, x.canUpdate])),
  )

  const read = await listAs(reader)
  check(
    'a member who only reads Build sees it, read-only',
    read.length === 1 && read[0].canUpdate === false && read[0].canDelete === false,
    JSON.stringify(read.map(x => [x.projectExternalFormID, x.canUpdate])),
  )
  const readerEdit = await as(reader, 'PUT', `${forms(S.projectID)}${S.id}`, { name: 'Reader' })
  check('and cannot change it', /not allowed/.test(readerEdit.error || ''), readerEdit.error)
  const readerMake = await as(reader, 'POST', forms(S.projectID), { name: 'Reader form' })
  check('nor add one', /not allowed/.test(readerMake.error || ''), readerMake.error)
  const readerDrop = await as(reader, 'DELETE', `${forms(S.projectID)}${S.id}`)
  check('nor remove it', /not allowed/.test(readerDrop.error || ''), readerDrop.error)

  check('someone outside the project lists nothing', (await listAs(outsider)).length === 0)
  const peek = await as(outsider, 'GET', `${forms(S.projectID)}${S.id}`)
  check('and cannot read it', /not allowed/.test(peek.error || ''), peek.error)

  const borrowed = await as(builder, 'POST', forms(S.projectID), {
    name: 'Borrowed client',
    clientID: S.otherClient,
  })
  check(
    "another project's client is refused",
    /one of the project's own/.test(borrowed.error || ''),
    borrowed.error,
  )

  const extra = await as(builder, 'POST', forms(S.projectID), { name: 'Short lived' })
  const drop = await as(
    builder,
    'DELETE',
    `${forms(S.projectID)}${extra.response?.projectExternalFormID}`,
  )
  check('the builder removes one', !extra.error && !drop.error, extra.error || drop.error)
  check('and it is gone', (await listAs(builder)).length === 1)

  // Published: the version's forms are as published; the new revision copies them.
  setLive(S.projectID)
  const late = await as(builder, 'POST', forms(S.projectID), { name: 'Late form' })
  check('the published version takes no new form', /read-only/.test(late.error || ''), late.error)
  const lateEdit = await as(builder, 'PUT', `${forms(S.projectID)}${S.id}`, { name: 'Late edit' })
  check('nor an edit', /read-only/.test(lateEdit.error || ''), lateEdit.error)
  S.draft = draftRevision(S.projectID)
  const copied = api('GET', forms(S.draft)).set || []
  check(
    'a new revision carries a copy of its forms',
    copied.length === 1 &&
      copied[0].name === 'Benefit change' &&
      copied[0].projectExternalFormID !== S.id &&
      copied[0].clientID === S.signIn,
    JSON.stringify(copied.map(x => [x.projectExternalFormID, x.name])),
  )
  S.copy = copied[0]?.projectExternalFormID
})

drive('the console adds, edits and removes a form', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(S.draft), { until: tid(`ef-card-${S.copy}`) })
  check('the warning about Support leads', (await count(page, tid('ef-warn'))) === 1)
  check(
    'the copied form reads open, missing the public controls',
    (await count(page, `${tid(`ef-card-${S.copy}`)} ${tid('ef-card-readiness-open')}`)) === 1 &&
      (await count(page, `${tid(`ef-card-${S.copy}`)} ${tid('ef-card-gate-sec-open')}`)) === 1,
  )
  check('the counts say none meets all four', (await text(page, tid('ef-counts'))).startsWith('0 of 1'))
  await still(page)
  await shot(page, '01-register')

  await page.click(tid('ef-new'), { until: tid('ef-panel') })
  check(
    'Add is off until it has a name',
    await page.raw.locator(tid('ef-panel-submit')).isDisabled(),
  )
  check('a new form misses all four', (await count(page, `${tid('ef-gates')} [data-test-id$="-open"]`)) === 5)
  await page.fill(tid('ef-name'), 'Supplier registration')
  await page.fill(tid('ef-url'), 'https://acme.example.com/suppliers')
  for (const k of ['https', 'validate', 'nostore', 'csp', 'bot', 'rate', 'scope']) {
    await page.raw.locator(`${tid(`ef-control-${k}`)} input`).click({ force: true })
  }
  check('the controls a public form needs are met', (await count(page, tid('ef-gate-sec-met'))) === 1)
  await page.raw.locator(`${tid('ef-access-signin')} input`).click({ force: true })
  check(
    'made sign-in it needs the session control instead',
    (await count(page, tid('ef-gate-sec-open'))) === 1 &&
      (await count(page, tid('ef-control-bot'))) === 0 &&
      (await count(page, tid('ef-control-session'))) === 1,
  )
  await page.raw.locator(`${tid('ef-access-public')} input`).click({ force: true })
  await page.click(tid('ef-client'), { until: tid(`ef-client-${S.machine}`) })
  await page.raw.locator(tid(`ef-client-${S.machine}`)).click()
  check('a public form may use a machine client', (await count(page, tid('ef-gate-auth-met'))) === 1)
  await page.click(tid('ef-maintainer-type-org'), { until: tid('ef-maintainer-name') })
  await page.fill(tid('ef-maintainer-name'), 'Brightline Studio')
  await page.fill(tid('ef-source-version'), 'v0.3.0')
  await page.fill(tid('ef-source-ref'), '3f2a9c1')
  await page.fill(tid('ef-source-repo'), 'https://git.example.com/forms/suppliers')
  check(
    'filled in, it meets all four',
    (await count(page, tid('ef-gates-ready'))) === 1,
    await text(page, tid('ef-gates')),
  )
  await still(page)
  await shot(page, '02-new')
  await page.click(tid('ef-panel-submit'))
  await page.raw.waitForURL(/panel=\d+/, { timeout: 10000 })
  check('without a discard question', !(await count(page, '.p-dialog')))
  const made = (api('GET', forms(S.draft)).set || []).find(x => x.name === 'Supplier registration')
  S.made = made?.projectExternalFormID
  check(
    'it is saved on the draft, meeting all four',
    made?.projectID === S.draft && (made?.requirements || []).every(r => r.met),
    JSON.stringify(made),
  )
  await page.open(`${url(S.draft)}?panel=${S.made}`, { until: tid('ef-panel') })
  await still(page)
  check('the pane opens clean', await page.raw.locator(tid('ef-panel-submit')).isDisabled())
  await page.fill(tid('ef-source-version'), 'v0.4.0')
  await page.click(tid('ef-panel-submit'))
  await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  check(
    'the edit saves',
    api('GET', `${forms(S.draft)}${S.made}`).meta?.source?.version === 'v0.4.0',
  )
  await page.click(tid('ef-back'), { until: tid('ef-register') })
  check(
    'its card reads ready',
    (await count(page, `${tid(`ef-card-${S.made}`)} ${tid('ef-card-readiness-ready')}`)) === 1,
  )
  check('the counts follow', (await text(page, tid('ef-counts'))).startsWith('1 of 2'))
  await still(page)
  await shot(page, '03-cards')

  await page.click(tid('view-list'), { until: tid(`ef-row-${S.made}`) })
  check('the list view lists both', (await count(page, tid(`ef-row-${S.copy}`))) === 1)
  await still(page)
  await shot(page, '04-list')
  await page.click(tid('view-cards'), { until: tid(`ef-card-${S.made}`) })

  await page.click(tid(`ef-card-${S.made}`), { until: tid('ef-panel') })
  await page.click(tid('panel-delete'), { until: tid('ef-delete-confirm') })
  check(
    'remove says the auth client stays',
    (await text(page, '.p-dialog')).includes('Its auth client is left as it is'),
  )
  await page.click(tid('ef-delete-confirm'), { until: tid('ef-register') })
  await gone(page, tid(`ef-card-${S.made}`))
  check('remove takes it off', (api('GET', forms(S.draft)).set || []).length === 1)

  await page.open(url(S.projectID), { until: tid(`ef-card-${S.id}`) })
  check('the published version offers no Add', (await count(page, tid('ef-new'))) === 0)
  await page.click(tid(`ef-card-${S.id}`), { until: tid('ef-panel') })
  check(
    'and its pane is read-only',
    (await page.raw.locator(tid('ef-name')).isDisabled()) &&
      (await count(page, tid('ef-panel-submit'))) === 0,
  )
  await still(page)
  await shot(page, '05-published')
})

drive('deleting a project takes its forms', async () => {
  const p = throwawayProject(`External forms delete ${STAMP}`).projectID
  api('POST', forms(p), { name: 'Goes with the project' })
  deleteProject(p)
  check(
    'no live form of the deleted project is left',
    sql(`select count(*) from project_external_forms where rel_project=${p} and deleted_at is null`) ===
      '0',
  )
  // The published root goes back to a draft so the suite's clean-up can delete it.
  sql(`update projects set status='draft' where id=${S.projectID}`)
})
