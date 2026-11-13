// A save that fails says so beside Save with a Retry, on every project editor
// that saves by hand: CDN, PWA, auth client, external form, risk framework,
// end-user role, user group, end-user, privacy notice and role. Retry stores the change
// once the server answers again.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/save-errors.mjs
//
// One throwaway draft project made through the API, its items made through
// this checkout's MCP server and its API, deleted after the run.
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { after, check, drive } from '../../drive.mjs'
import { api, throwawayProject, tid } from './_shared.mjs'

const MCP = fileURLToPath(new URL('../../mcp.py', import.meta.url))
const STAMP = Date.now().toString(36)
let madeCount = 0
const fresh = what => `${what} ${STAMP} ${++madeCount}`

let project = null
const projectID = () => (project ||= throwawayProject(`Save errors ${STAMP}`)).projectID
const at = rest => `/projects/${projectID()}/${rest}`

const call = (tool, args) =>
  JSON.parse(
    execFileSync('python3', [MCP, 'call', tool, JSON.stringify(args)], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    }),
  )

const idIn = (value, keys) => {
  if (!value || typeof value !== 'object') return ''
  for (const k of keys) if (value[k]) return String(value[k])
  for (const v of Object.values(value)) {
    const found = idIn(v, keys)
    if (found) return found
  }
  return ''
}

// Every write to the API fails while armed; reads go through.
const WRITES = /\/system\//
const failWrites = page =>
  page.raw.route(WRITES, route =>
    route.request().method() === 'GET'
      ? route.continue()
      : route.fulfill({
          status: 500,
          contentType: 'application/json',
          json: { error: { message: 'Injected failure' } },
        }),
  )
const letWrites = page => page.raw.unroute(WRITES)

const statusIs = (page, status) =>
  page.raw
    .locator(`${tid('panel-status')}[data-status="${status}"]`)
    .waitFor({ timeout: 10000 })
    .then(() => true)
    .catch(() => false)

// Opens the editor, changes it, fails a Save, then retries with the server
// answering again.
async function failThenRetry(page, kind) {
  await page.open(kind.path(), { until: tid(kind.ready) })
  if (kind.before) await kind.before(page)
  await kind.change(page)
  await failWrites(page)
  await page.raw.locator(tid(kind.save)).click()
  check('the failure shows beside Save', await statusIs(page, 'error'))
  check('with a Retry', (await page.raw.locator(tid('panel-retry')).count()) === 1)
  await letWrites(page)
  await page.raw.locator(tid('panel-retry')).click()
  check('Retry saves it', await statusIs(page, 'saved'))
}

// People the run made, deleted once it is over.
const madeUsers = []

// A person holding the project's End user role, and a second role to give
// them in the pane.
const endUser = () => {
  const roles = api('GET', `/system/roles/?projectID=${projectID()}`).set || []
  const held = roles.find(r => r.handle === `proj_${projectID()}_end_user`)
  const extra = api('POST', '/system/roles/', {
    projectID: projectID(),
    name: fresh('Field agent'),
    meta: {},
  })
  const { userID } = api('POST', `/system/projects/${projectID()}/end-users`, {
    projectID: projectID(),
    name: fresh('Casey'),
    email: `save-errors-${STAMP}-${madeCount}@example.test`,
    roleIDs: [String(held.roleID)],
  })
  madeUsers.push(String(userID))
  return { userID: String(userID), extra: String(extra.roleID) }
}

const rename = field => page => page.fill(tid(field), fresh('Renamed'))

const KINDS = [
  {
    name: 'CDN',
    path: () => {
      const id = idIn(
        call('system_project_cdn_create', {
          projectID: projectID(),
          name: fresh('CDN'),
          hosts: [`https://cdn${STAMP}${madeCount}.example.com`],
        }),
        ['cdnID', 'projectCdnID', 'id'],
      )
      return at(`setup/cdn?panel=${id}`)
    },
    ready: 'cdn-name',
    change: rename('cdn-name'),
    save: 'cdn-panel-submit',
  },
  {
    name: 'PWA',
    path: () => {
      const id = idIn(
        call('system_project_pwa_create', { projectID: projectID(), name: fresh('PWA') }),
        ['pwaID', 'projectPwaID', 'id'],
      )
      return at(`build/pwa?panel=${id}`)
    },
    ready: 'pwa-name',
    change: rename('pwa-name'),
    save: 'pwa-panel-submit',
  },
  {
    name: 'Auth client',
    path: () => {
      const id = idIn(
        call('system_project_auth_client_create', {
          projectID: projectID(),
          name: fresh('Client'),
          redirectURI: 'https://forms.example.com/callback',
        }),
        ['authClientID', 'clientID', 'id'],
      )
      return at(`build/clients?panel=${id}`)
    },
    ready: 'ac-name',
    change: rename('ac-name'),
    save: 'ac-panel-submit',
  },
  {
    name: 'External form',
    path: () => {
      const id = idIn(
        call('system_project_external_form_create', {
          projectID: projectID(),
          name: fresh('Form'),
        }),
        ['externalFormID', 'projectExternalFormID', 'id'],
      )
      return at(`build/externalForms?panel=${id}`)
    },
    ready: 'ef-name',
    change: rename('ef-name'),
    save: 'ef-panel-submit',
  },
  {
    name: 'Risk framework',
    path: () => {
      const handle = `fw_${STAMP}_${madeCount + 1}`
      call('system_project_risk_framework_create', {
        projectID: projectID(),
        handle,
        name: fresh('Framework'),
      })
      return at(`context/riskScenarios?frameworkPanel=${handle}`)
    },
    ready: 'fw-name',
    change: rename('fw-name'),
    save: 'fw-save',
  },
  {
    name: 'New end-user role',
    path: () => at('build/roles?panel=new'),
    ready: 'eur-panel-name',
    change: rename('eur-panel-name'),
    save: 'eur-panel-submit',
  },
  {
    name: 'New user group',
    path: () => at('build/userGroups?panel=new'),
    ready: 'ug-panel-name',
    change: rename('ug-panel-name'),
    save: 'ug-panel-submit',
  },
  {
    name: 'End-user',
    path: () => {
      const { userID, extra } = endUser()
      KINDS.find(k => k.name === 'End-user').extra = extra
      return at(`build/users?panel=${userID}`)
    },
    ready: 'eu-panel-roles',
    change: async page => {
      const { extra } = KINDS.find(k => k.name === 'End-user')
      await page.click(tid('eu-panel-roles'), { until: tid(`eu-panel-role-${extra}`) })
      await page.raw.locator(tid(`eu-panel-role-${extra}`)).click()
      await page.raw.keyboard.press('Escape')
    },
    save: 'eu-panel-submit',
  },
  {
    name: 'Privacy notice',
    path: () => at('context/privacyNotice?notice=edit'),
    ready: 'pn-editor-title',
    change: rename('pn-editor-title'),
    save: 'pn-editor-save',
  },
  {
    name: 'Role',
    path: () => at('setup/members?panel=builder'),
    ready: 'role-panel',
    change: page => page.click(tid('companion-cell-build-grant')),
    save: 'role-panel-save',
  },
]

for (const kind of KINDS) {
  // The injected 500 is a network error the run would otherwise fail on.
  drive(
    `${kind.name}: a failed save says so beside Save, and Retry saves it`,
    page => failThenRetry(page, kind),
    { allowProblems: true },
  )
}

after('delete the people the run made', () => {
  if (process.env.DRIVE_KEEP) return
  for (const id of madeUsers) api('DELETE', `/system/users/${id}`)
  check(
    'the people are deleted',
    madeUsers.every(id => !!api('GET', `/system/users/${id}`).deletedAt),
  )
})
