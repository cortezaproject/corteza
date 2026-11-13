// Someone else saves first: CDN, PWA, auth client, external form, risk
// framework, page details, end-user role and privacy notice each open the
// conflict dialog on Save instead of failing or overwriting. Overwrite keeps
// the open change (CDN, end-user role, privacy notice), Reload shows the stored
// one (PWA).
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/save-conflicts.mjs
//
// One throwaway draft project made through the API, its items made and
// changed through this checkout's MCP server, deleted after the run.
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { suiteUser, throwawayProject, tid } from './_shared.mjs'

const MCP = fileURLToPath(new URL('../../mcp.py', import.meta.url))
const STAMP = Date.now().toString(36)
// A new name each time one is asked for, so two items never clash.
let madeCount = 0
const fresh = what => `${what} ${STAMP} ${++madeCount}`

let project = null
const projectID = () => (project ||= throwawayProject(`Save conflicts ${STAMP}`)).projectID

// One tool call of this checkout's MCP server; its result. mcp.py prints a
// refusal as text, which does not parse.
const call = (tool, args) =>
  JSON.parse(
    execFileSync('python3', [MCP, 'call', tool, JSON.stringify(args)], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    }),
  )

// The first value under one of `keys`, however deep.
const idIn = (value, keys) => {
  if (!value || typeof value !== 'object') return ''
  for (const k of keys) if (value[k]) return String(value[k])
  for (const v of Object.values(value)) {
    const found = idIn(v, keys)
    if (found) return found
  }
  return ''
}

const dialog = tid('save-conflict-dialog')
const opens = page =>
  page.raw
    .locator(dialog)
    .waitFor({ timeout: 10000 })
    .then(() => true)
    .catch(() => false)

// Opens `path`, types a new name into `field`, has the item renamed behind
// the screen's back by `theirs()`, then saves.
async function saveOverTheirs(page, { path, field, save, theirs }) {
  await page.open(path, { until: tid(field) })
  await page.fill(tid(field), `Mine ${STAMP}`)
  theirs()
  await page.raw.locator(tid(save)).click()
  return opens(page)
}

const KINDS = [
  {
    name: 'CDN',
    make: () =>
      idIn(
        call('system_project_cdn_create', {
          projectID: projectID(),
          name: fresh('CDN'),
          hosts: [`https://cdn${madeCount}.example.com`],
        }),
        ['cdnID', 'projectCdnID', 'id'],
      ),
    path: id => `/projects/${projectID()}/setup/cdn?panel=${id}`,
    field: 'cdn-name',
    save: 'cdn-panel-submit',
    rename: (id, name) =>
      call('system_project_cdn_update', { projectID: projectID(), cdnID: id, name }),
  },
  {
    name: 'PWA',
    make: () =>
      idIn(call('system_project_pwa_create', { projectID: projectID(), name: fresh('PWA') }), [
        'pwaID',
        'projectPwaID',
        'id',
      ]),
    path: id => `/projects/${projectID()}/build/pwa?panel=${id}`,
    field: 'pwa-name',
    save: 'pwa-panel-submit',
    rename: (id, name) =>
      call('system_project_pwa_update', { projectID: projectID(), pwaID: id, name }),
  },
  {
    name: 'Auth client',
    make: () =>
      idIn(
        call('system_project_auth_client_create', {
          projectID: projectID(),
          name: fresh('Client'),
          redirectURI: 'https://forms.example.com/callback',
        }),
        ['authClientID', 'clientID', 'id'],
      ),
    path: id => `/projects/${projectID()}/build/clients?panel=${id}`,
    field: 'ac-name',
    save: 'ac-panel-submit',
    rename: (id, name) =>
      call('system_project_auth_client_update', { projectID: projectID(), authClient: id, name }),
  },
  {
    name: 'External form',
    make: () =>
      idIn(
        call('system_project_external_form_create', {
          projectID: projectID(),
          name: fresh('Form'),
        }),
        ['externalFormID', 'projectExternalFormID', 'id'],
      ),
    path: id => `/projects/${projectID()}/build/externalForms?panel=${id}`,
    field: 'ef-name',
    save: 'ef-panel-submit',
    rename: (id, name) =>
      call('system_project_external_form_update', {
        projectID: projectID(),
        externalFormID: id,
        name,
      }),
  },
  {
    name: 'Risk framework',
    make: () => {
      const handle = `fw_${STAMP}_${madeCount + 1}`
      const id = idIn(
        call('system_project_risk_framework_create', {
          projectID: projectID(),
          handle,
          name: fresh('Framework'),
        }),
        ['riskFrameworkID', 'projectRiskFrameworkID', 'id'],
      )
      return { id, handle }
    },
    path: ({ handle }) => `/projects/${projectID()}/context/riskScenarios?frameworkPanel=${handle}`,
    field: 'fw-name',
    save: 'fw-save',
    rename: ({ id }, name) =>
      call('system_project_risk_framework_update', {
        projectID: projectID(),
        riskFrameworkID: id,
        name,
      }),
  },
  {
    name: 'Page details',
    make: () =>
      idIn(call('system_project_page_create', { projectID: projectID(), title: fresh('Page') }), [
        'pageID',
        'id',
      ]),
    path: id => `/projects/${projectID()}/build/pages?page=${id}`,
    field: 'pgb-page-title',
    save: 'panel-save',
    rename: (id, title) =>
      call('system_project_page_update', { projectID: projectID(), page: id, title }),
  },
  {
    name: 'End-user role',
    make: () =>
      idIn(call('system_project_role_create', { projectID: projectID(), name: fresh('Role') }), [
        'roleID',
        'id',
      ]),
    path: id => `/projects/${projectID()}/build/roles?panel=${id}`,
    field: 'eur-panel-name',
    save: 'eur-panel-submit',
    rename: (id, name) =>
      call('system_project_role_update', { projectID: projectID(), role: id, name }),
    stored: () => call('system_project_role_lookup', { projectID: projectID() }),
  },
  {
    name: 'Privacy notice',
    make: () => {
      call('system_project_end_user_notice_update', {
        projectID: projectID(),
        title: fresh('Notice'),
        body: 'We keep your email.',
      })
      return projectID()
    },
    path: () => `/projects/${projectID()}/context/privacyNotice?notice=edit`,
    field: 'pn-editor-title',
    save: 'pn-editor-save',
    rename: (_, title) =>
      call('system_project_end_user_notice_update', {
        projectID: projectID(),
        title,
        body: 'We keep your email.',
      }),
    stored: () => call('system_project_end_user_notice_lookup', { projectID: projectID() }),
  },
]

const made = {}

for (const kind of KINDS) {
  drive(`${kind.name}: saving over someone else's change opens the conflict dialog`, async page => {
    const item = (made[kind.name] = kind.make())
    const opened = await saveOverTheirs(page, {
      path: kind.path(item),
      field: kind.field,
      save: kind.save,
      theirs: () => kind.rename(item, `Theirs ${STAMP}`),
    })
    check('the conflict dialog opens', opened)
    if (opened) await page.raw.locator(tid('save-conflict-keep')).click()
  })
}

drive('CDN: Overwrite stores the open change', async page => {
  const kind = KINDS[0]
  const id = made.CDN
  await page.open(kind.path(id), { until: tid(kind.field) })
  await page.fill(tid(kind.field), `Overwrite ${STAMP}`)
  kind.rename(id, `Theirs again ${STAMP}`)
  await page.raw.locator(tid(kind.save)).click()
  check('the conflict dialog opens', await opens(page))
  await page.raw.locator(tid('save-conflict-overwrite')).click()
  await page.raw
    .locator(dialog)
    .waitFor({ state: 'detached', timeout: 10000 })
    .catch(() => {})
  const stored = call('system_project_cdn_lookup', { projectID: projectID() })
  check('the stored name is the open one', JSON.stringify(stored).includes(`Overwrite ${STAMP}`))
})

for (const name of ['End-user role', 'Privacy notice'])
  drive(`${name}: Overwrite stores the open change`, async page => {
    const kind = KINDS.find(k => k.name === name)
    const id = made[kind.name]
    await page.open(kind.path(id), { until: tid(kind.field) })
    await page.fill(tid(kind.field), `Overwrite ${STAMP}`)
    kind.rename(id, `Theirs again ${STAMP}`)
    await page.raw.locator(tid(kind.save)).click()
    check('the conflict dialog opens', await opens(page))
    await page.raw.locator(tid('save-conflict-overwrite')).click()
    await page.raw
      .locator(dialog)
      .waitFor({ state: 'detached', timeout: 10000 })
      .catch(() => {})
    check(
      'the stored name is the open one',
      JSON.stringify(kind.stored()).includes(`Overwrite ${STAMP}`),
    )
  })

drive('PWA: Reload shows the stored change', async page => {
  const kind = KINDS[1]
  const id = made.PWA
  await page.open(kind.path(id), { until: tid(kind.field) })
  await page.fill(tid(kind.field), `Discarded ${STAMP}`)
  kind.rename(id, `Stored ${STAMP}`)
  await page.raw.locator(tid(kind.save)).click()
  check('the conflict dialog opens', await opens(page))
  await page.raw.locator(tid('save-conflict-reload')).click()
  const shown = await page.raw
    .waitForFunction(
      ([sel, want]) => document.querySelector(sel)?.value === want,
      [`input${tid(kind.field)}, ${tid(kind.field)} input`, `Stored ${STAMP}`],
      { timeout: 10000 },
    )
    .then(() => true)
    .catch(() => false)
  check('the name field shows the stored name', shown)
})

for (const kind of [KINDS[0], KINDS[5], ...KINDS.filter(k => k.name === 'Privacy notice')]) {
  drive(`${kind.name}: two saves in a row both store, with no conflict`, async page => {
    const item = kind.make()
    await page.open(kind.path(item), { until: tid(kind.field) })
    for (const n of [1, 2]) {
      await page.fill(tid(kind.field), `Twice ${n} ${STAMP}`)
      await page.raw.locator(tid(kind.save)).click()
      await page.raw.waitForTimeout(1500)
      check(`save ${n} opens no conflict`, !(await page.raw.locator(dialog).isVisible()))
    }
    const stored = kind.stored
      ? kind.stored()
      : kind.name === 'CDN'
        ? call('system_project_cdn_lookup', { projectID: projectID() })
        : call('system_project_page_lookup', { projectID: projectID() })
    check('the second name is stored', JSON.stringify(stored).includes(`Twice 2 ${STAMP}`))
  })
}

// --- the role matrix ---------------------------------------------------------

const roleURL = () => `/projects/${projectID()}/setup/members?panel=builder`
const cell = name => tid(`companion-cell-${name}`)
const builderMatrix = () => {
  const out = call('system_project_member_role_lookup', { projectID: projectID() })
  const roles = idIn(out, ['set']) ? out.set : out.roles || out
  return (Array.isArray(roles) ? roles : []).find(r => r.role === 'builder')?.capabilities || {}
}
const setBuilderMatrix = capabilities =>
  call('system_project_member_role_update', {
    projectID: projectID(),
    role: 'builder',
    capabilities: JSON.stringify(capabilities),
  })
const toggleGrant = async page => {
  const before = await page.raw.locator(cell('build-grant')).getAttribute('data-state')
  await page.raw.locator(cell('build-grant')).click()
  await page.raw.waitForFunction(
    ([sel, was]) => document.querySelector(sel)?.getAttribute('data-state') !== was,
    [cell('build-grant'), before],
    { timeout: 10000 },
  )
}
const savedRole = page =>
  page.raw
    .locator(`${tid('panel-status')}[data-status="saved"]`)
    .waitFor({ timeout: 10000 })
    .then(() => true)
    .catch(() => false)

drive(
  "Role matrix: saving over someone else's opens the conflict dialog; Overwrite stores mine",
  async page => {
    await page.open(roleURL(), { until: cell('build-grant') })
    await toggleGrant(page)
    setBuilderMatrix({ build: ['read', 'edit'], context: ['read'] })
    await page.raw.locator(tid('role-panel-save')).click()
    check('the conflict dialog opens', await opens(page))
    await page.raw.locator(tid('save-conflict-overwrite')).click()
    await page.raw
      .locator(dialog)
      .waitFor({ state: 'detached', timeout: 10000 })
      .catch(() => {})
    const stored = builderMatrix()
    check(
      'the stored matrix is the open one',
      (stored.build || []).includes('grant'),
      JSON.stringify(stored),
    )
  },
)

drive('Role matrix: a holder given the role meanwhile is no conflict', async page => {
  await page.open(roleURL(), { until: cell('build-grant') })
  await toggleGrant(page)
  call('system_project_member_add', {
    projectID: projectID(),
    role: 'builder',
    user: suiteUser().id,
  })
  await page.raw.locator(tid('role-panel-save')).click()
  check('it saves', await savedRole(page))
  check('no conflict dialog', !(await page.raw.locator(dialog).isVisible()))
})

drive('Role matrix: two saves in a row both store, with no conflict', async page => {
  await page.open(roleURL(), { until: cell('build-grant') })
  for (const n of [1, 2]) {
    await toggleGrant(page)
    await page.raw.locator(tid('role-panel-save')).click()
    check(`save ${n} stores`, await savedRole(page))
    check(`save ${n} opens no conflict`, !(await page.raw.locator(dialog).isVisible()))
  }
})
