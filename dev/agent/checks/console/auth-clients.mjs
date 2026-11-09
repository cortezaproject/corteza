// Build › Auth clients, end to end on a throwaway project made through the
// API. As the members themselves, by tokens the server CLI mints: a builder
// makes, edits and deletes a project client on the draft and on the published
// version; a member who only reads Build sees it and cannot change it; someone
// outside the project sees nothing; a client naming a role, a group or a user
// the project may not use is refused. In the console: the platform's shared
// client leads the register and does not open, a new client's secret shows
// once, an edit saves, Regenerate asks first and shows the new secret once,
// the list view, and delete.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/auth-clients.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { stack } from '../../stack.mjs'
import {
  api,
  draftRevision,
  gone,
  pick,
  setLive,
  still,
  suiteUser,
  throwawayProject,
  tid,
} from './_shared.mjs'

const SHOTS = checkDir('auth-clients')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const { HUMAN_API } = stack()
const STAMP = Date.now().toString(36)

const S = {}
const url = (id = S.projectID) => `/projects/${id}/build/clients`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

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
  (await as(who, 'GET', `/system/auth/clients/?projectID=${projectID}`)).response?.set || []

const client = (name, extra = {}) => ({
  projectID: S.projectID,
  handle: `ac_${STAMP}_${name.toLowerCase().replace(/\W+/g, '_')}`,
  meta: { name },
  validGrant: 'authorization_code',
  redirectURI: 'https://forms.example.com/callback',
  scope: 'profile api',
  enabled: true,
  ...extra,
})

drive('members reach the project clients by their project role', async () => {
  S.projectID = throwawayProject(`Auth clients drive ${STAMP}`).projectID
  S.role = String(
    (api('GET', `/system/roles/?projectID=${S.projectID}`).set || []).find(
      r => r.handle === `proj_${S.projectID}_end_user`,
    )?.roleID || '',
  )
  check('the End user role exists', !!S.role)

  const builder = person(0)
  const reader = person(1)
  const outsider = person(2)
  const endUser = person(3)
  api('POST', `/system/projects/${S.projectID}/members`, { userID: builder.id, role: 'builder' })
  api('POST', `/system/projects/${S.projectID}/members`, {
    userID: reader.id,
    role: 'data-protection-officer',
  })
  api('POST', `/system/roles/${S.role}/member/${endUser.id}`)
  // The access index refreshes on its own after a membership change.
  await new Promise(r => setTimeout(r, 2500))

  const made = await as(builder, 'POST', '/system/auth/clients/', {
    ...client('Builder form'),
    security: { permittedRoles: [S.role] },
  })
  check('a builder makes a client on the draft', !!made.response?.authClientID, made.error)
  check('its secret comes back once, on create', (made.response?.secret || '').length > 20)
  const id = made.response?.authClientID

  const seen = await listAs(builder)
  check(
    'the builder lists it, without its secret, and may change it',
    seen.length === 1 && !seen[0].secret && seen[0].canUpdateAuthClient === true,
    JSON.stringify(seen.map(c => [c.authClientID, c.canUpdateAuthClient])),
  )

  const off = await as(builder, 'PUT', `/system/auth/clients/${id}`, {
    ...client('Builder form'),
    clientID: id,
    enabled: false,
    security: { permittedRoles: [S.role] },
    updatedAt: made.response.createdAt,
  })
  check('the builder disables it', off.response?.enabled === false, off.error)

  const read = await listAs(reader)
  check(
    'a member who only reads Build sees it, read-only',
    read.length === 1 && read[0].canUpdateAuthClient === false,
    JSON.stringify(read),
  )
  const readerEdit = await as(reader, 'PUT', `/system/auth/clients/${id}`, {
    ...client('Reader edit'),
    clientID: id,
  })
  check(
    'and cannot change it',
    /not allowed to update/.test(readerEdit.error || ''),
    readerEdit.error,
  )
  const readerMake = await as(reader, 'POST', '/system/auth/clients/', client('Reader form'))
  check('nor make one', /not allowed to create/.test(readerMake.error || ''), readerMake.error)

  check('someone outside the project lists nothing', (await listAs(outsider)).length === 0)
  const peek = await as(outsider, 'GET', `/system/auth/clients/${id}`)
  check('and cannot read it', /not allowed to read/.test(peek.error || ''), peek.error)

  const otherRole = await as(builder, 'POST', '/system/auth/clients/', {
    ...client('Outside role'),
    security: { permittedRoles: [String(api('GET', '/system/roles/?query=admin').set[0].roleID)] },
  })
  check(
    "a role outside the project's end-user roles is refused",
    /only the project's own end-user roles/.test(otherRole.error || ''),
    otherRole.error,
  )
  // A group that is neither the default sign-up group (the platform client's)
  // nor one of the project's.
  const signUp = String(
    (api('GET', '/system/auth/clients/?handle=human-webapp').set || [])[0]?.security?.userGroup ||
      '',
  )
  S.group = String(
    (api('GET', '/system/user-groups/?limit=100').set || []).find(
      g => String(g.userGroupID) !== signUp && (!g.projectID || g.projectID === '0'),
    )?.userGroupID || '',
  )
  check('an outside group to try', !!S.group && !!signUp, `${S.group} / ${signUp}`)
  const otherGroup = await as(builder, 'POST', '/system/auth/clients/', {
    ...client('Outside group'),
    security: { userGroup: S.group },
  })
  check(
    'a user group the project may not use is refused',
    /default sign-up group/.test(otherGroup.error || ''),
    otherGroup.error,
  )
  const actsAs = await as(builder, 'POST', '/system/auth/clients/', {
    ...client('Server'),
    validGrant: 'client_credentials',
    redirectURI: '',
    security: { impersonateUser: endUser.id },
  })
  check(
    'acting as an end-user still takes the impersonate permission on them',
    /not allowed to impersonate/.test(actsAs.error || ''),
    actsAs.error,
  )
  let outsideUser = ''
  try {
    api('POST', '/system/auth/clients/', {
      ...client('Server outside'),
      validGrant: 'client_credentials',
      redirectURI: '',
      security: { impersonateUser: outsider.id },
    })
  } catch (err) {
    outsideUser = err.message
  }
  check(
    "and even an admin's client acts only as the project's people",
    /act only as one of the project's end-users or members/.test(outsideUser),
    outsideUser,
  )

  const del = await as(builder, 'DELETE', `/system/auth/clients/${id}`)
  check('the builder deletes it', !del.error, del.error)
  check('and it is gone', (await listAs(builder)).length === 0)

  // Published: the client is the chain's, edited on the live version too.
  setLive(S.projectID)
  S.draft = draftRevision(S.projectID)
  await new Promise(r => setTimeout(r, 2500))
  const live = await as(builder, 'POST', '/system/auth/clients/', client('Live form'))
  check('on the published version the builder makes one too', !!live.response, live.error)
  check(
    'it is on the chain root, so the draft lists it',
    live.response?.projectID === S.projectID &&
      (await listAs(builder, S.draft)).some(c => c.authClientID === live.response?.authClientID),
  )
  S.liveClient = live.response?.authClientID
})

drive('the console makes, edits and deletes a client, its secret shown once', async page => {
  if (S.liveClient) api('DELETE', `/system/auth/clients/${S.liveClient}`)
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await page.open(url(S.draft), { until: tid('ac-shared') })
  check(
    'the shared client leads the register',
    (await text(page, tid('ac-shared'))).includes('@Human web app'),
  )
  check(
    'and does not open',
    (await page.raw.locator(tid('ac-shared')).evaluate(e => e.tagName)) === 'ARTICLE',
  )
  check('an empty register says so', (await count(page, tid('ac-empty'))) === 1)
  await shot(page, '01-empty')

  await page.click(tid('ac-new'), { until: tid('ac-panel') })
  check(
    'Create is off until the form is ready',
    await page.raw.locator(tid('ac-panel-submit')).isDisabled(),
  )
  await page.fill(tid('ac-name'), 'Intake form')
  await page.fill(tid('ac-redirect'), 'https://forms.example.com/callback')
  await page.click(tid('ac-permittedRoles'), { until: '.p-multiselect-option' })
  await page.raw.locator('.p-multiselect-option').first().click()
  await page.raw.locator(tid('panel-title')).click()
  await still(page)
  await shot(page, '02-new')
  await page.click(tid('ac-panel-submit'), { until: tid('ac-secret') })
  const first = await text(page, tid('ac-secret-value'))
  check(
    "the new client's pane opens with its secret on top",
    first.length > 20 && (await count(page, `${tid('ac-panel')} ${tid('ac-secret')}`)) === 1,
  )
  check('without a discard question', !(await count(page, '.p-dialog')))
  const made = (api('GET', `/system/auth/clients/?projectID=${S.projectID}`).set || [])[0]
  S.id = made?.authClientID
  check("the client is the chain root's", made?.projectID === S.projectID)
  check('with the role picked', (made?.security?.permittedRoles || []).length === 1)
  await shot(page, '03-secret')
  await page.click(tid('ac-secret-dismiss'))
  await gone(page, tid('ac-secret'))
  await page.open(`${url(S.draft)}?panel=${S.id}`, { until: tid('ac-panel') })
  await still(page)
  check('a reload never shows it again', (await count(page, tid('ac-secret'))) === 0)
  check('the pane opens clean', await page.raw.locator(tid('ac-panel-submit')).isDisabled())
  await page.raw.locator(`${tid('ac-enabled')} input`).click({ force: true })
  await page.click(tid('ac-panel-submit'))
  await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  check('the edit saves', api('GET', `/system/auth/clients/${S.id}`).enabled === false)

  await page.click(tid('ac-regenerate'), { until: tid('ac-regenerate-confirm') })
  await shot(page, '04-regenerate-confirm')
  await page.click(tid('ac-regenerate-confirm'), { until: tid('ac-secret') })
  const second = await text(page, tid('ac-secret-value'))
  check('Regenerate asks, then shows a new secret once', second.length > 20 && second !== first)
  await shot(page, '05-regenerated')
  await page.click(tid('ac-back'), { until: tid('ac-register') })
  check('going back drops the secret', (await count(page, tid('ac-secret'))) === 0)
  check(
    'the card reads disabled',
    (await count(page, `${tid(`ac-card-${S.id}`)} ${tid('ac-card-status-disabled')}`)) === 1,
  )
  await shot(page, '06-cards')

  await page.click(tid('view-list'), { until: tid(`ac-row-${S.id}`) })
  check(
    'the list view lists the shared client and this one',
    (await count(page, tid('ac-row-shared'))) === 1,
  )
  await shot(page, '07-list')
  await page.click(tid('view-cards'), { until: tid(`ac-card-${S.id}`) })

  await page.click(tid(`ac-card-${S.id}`), { until: tid('ac-panel') })
  await page.click(tid('panel-delete'), { until: tid('ac-delete-confirm') })
  await page.click(tid('ac-delete-confirm'), { until: tid('ac-register') })
  await gone(page, tid(`ac-card-${S.id}`))
  check(
    'delete takes it off',
    !(api('GET', `/system/auth/clients/?projectID=${S.projectID}`).set || []).length,
  )
})

drive('clean up', async () => {
  const left = api('GET', `/system/auth/clients/?projectID=${S.projectID}&deleted=2`).set || []
  // Deleted clients stay as soft-deleted rows; nothing a run makes is left live.
  check(
    'no live client is left',
    left.every(c => c.deletedAt),
  )
  if (S.projectID) {
    const dsn = execFileSync(
      'bash',
      [
        '-c',
        'grep ^DB_DSN= "$0" | cut -d= -f2-',
        fileURLToPath(new URL('../../../../server/.env', import.meta.url)),
      ],
      { encoding: 'utf8' },
    ).trim()
    execFileSync('psql', [
      dsn,
      '-tAc',
      `update projects set status='draft' where id=${S.projectID}`,
    ])
  }
})
