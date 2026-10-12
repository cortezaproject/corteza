// A version's change log, on a throwaway draft project: a policy created and
// renamed, a module, the approval gates set and a member added appear in the
// sections they were made in, the rename with its before and after, and no
// read or lookup among them. A member with no access to the global action log
// reads it through the project.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/changelog.mjs
import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { api, suiteUser, throwawayProject, tid } from './_shared.mjs'

const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const S = {}

// One API call as `email`; the parsed body, error included.
const asUser = (email, method, path) => {
  const script = `
    source "${AGENT}common.sh"
    tok=$(server_cli auth jwt "$1" --scope profile --scope api 2>&1 | grep -Eom1 'ey[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+')
    curl -s -X "$2" -H "Authorization: Bearer $tok" "$HUMAN_API$3"`
  const raw = execFileSync('bash', ['-c', script, '_', email, method, path], { encoding: 'utf8' })
  try {
    return JSON.parse(raw)
  } catch {
    // A refusal can come back as plain text ("Error: access denied").
    return { error: { message: raw.trim() } }
  }
}

const entry = (area, action) => `[data-area="${area}"][data-action="${action}"]`

drive('a draft project with a few changes made to it', async () => {
  Object.assign(S, throwawayProject(`Change log drive ${Date.now().toString(36)}`))
  S.person = suiteUser(0)
  S.email = api('GET', `/system/users/${S.person.id}`).email
  api('POST', `/system/projects/${S.projectID}/members`, { userID: S.person.id, role: 'builder' })
  api('PUT', `/system/projects/${S.projectID}/gates`, { keys: ['comply'], quorum: 'one' })
  const policy = api('POST', `/system/projects/${S.projectID}/policies/`, {
    title: 'Draft',
    category: 'data',
    status: 'draft',
    kind: 'text',
  })
  api('PUT', `/system/projects/${S.projectID}/policies/${policy.projectPolicyID}`, {
    ...policy,
    title: 'Acceptable use',
  })
  api('POST', `/compose/namespace/${S.namespaceID}/module/`, {
    name: 'Ticket',
    handle: 'ticket',
    meta: {},
    fields: [{ name: 'title', kind: 'String', label: 'Title' }],
  })
  check('made', !!S.projectID)
})

drive('the change log lists each change where it was made', async page => {
  await page.open(`/projects/${S.projectID}/changelog/changelog`, {
    until: tid('changelog-list'),
  })
  const has = async sel => (await page.raw.locator(`${tid('changelog-list')} ${sel}`).count()) > 0

  check(
    'the policy rename, under Policies and Risk',
    await has(entry('context.policies', 'update')),
  )
  const rename = await page.text(`${tid('changelog-list')} ${entry('context.policies', 'update')}`)
  check('with its before and after', rename.includes('"title": Draft → Acceptable use'), rename)
  check('the module, under Data Layer', await has(entry('build.dataLayer', 'create')))
  check('the gates, under Approval Gates', await has(entry('setup.gates', 'updateGates')))
  check(
    'the member, under Project roles and members',
    await has(entry('setup.members', 'addMember')),
  )
  check(
    'no read or lookup among them',
    (await page.raw.locator('[data-action="lookup"], [data-action="search"]').count()) === 0,
  )
})

drive('a member reads it without the global action log', async () => {
  const own = asUser(S.email, 'GET', `/system/projects/${S.projectID}/changelog`)
  check(
    'the change log answers',
    !own.error && own.response.set.length > 0,
    JSON.stringify(own.error),
  )
  const global = asUser(S.email, 'GET', `/system/actionlog/?resourceProjectID=${S.projectID}`)
  check('the global action log does not', !!global.error, JSON.stringify(global).slice(0, 200))
})
