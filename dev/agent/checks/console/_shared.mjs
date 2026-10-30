// What the console suites share: this checkout's API, the throwaway project a
// suite works in, and the waits that stand in for a fixed sleep. Not a suite:
// run.mjs skips files that start with an underscore.
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { after, check } from '../../drive.mjs'

const API = fileURLToPath(new URL('../../api.sh', import.meta.url))
const MCP = fileURLToPath(new URL('../../mcp.py', import.meta.url))
const ENV = fileURLToPath(new URL('../../../../server/.env', import.meta.url))
const AGENT = fileURLToPath(new URL('../../', import.meta.url))

export const tid = id => `[data-test-id="${id}"]`

/** One call to this checkout's API, as the dev agent; throws on an API error. */
export function api(method, path, body) {
  const args = ['--json', method, path]
  if (body) args.push('-H', 'Content-Type: application/json', '-d', JSON.stringify(body))
  // api.sh exits non-zero on a refusal it found in the body (an error, an
  // automation issue); the body is what says why, so it goes in the error.
  let raw
  try {
    raw = execFileSync(API, args, { encoding: 'utf8' })
  } catch (err) {
    const body = String(err.stdout || '').trim()
    const why = (() => {
      try {
        const d = JSON.parse(body)
        return JSON.stringify(d.error || d.response?.issues || d).slice(0, 600)
      } catch {
        return `${body} ${String(err.stderr || '').trim()}`.trim().slice(0, 600)
      }
    })()
    throw new Error(`${method} ${path}: api.sh exited ${err.status} — ${why}`)
  }
  const out = JSON.parse(raw)
  if (out.error) throw new Error(`${method} ${path}: ${JSON.stringify(out.error)}`)
  return out.response
}

// Projects this process made, deleted once the suite has run.
const made = []

/** A draft project made the way the landing's New project dialog makes it
 *  (stores/console.js create), read back, and deleted after the suite. */
export function throwawayProject(name, description = '') {
  const { projectID } = api('POST', '/system/projects', {
    status: 'draft',
    meta: { short: name, description, icon: 'pi pi-folder', color: 'blue' },
  })
  made.push(String(projectID))
  const project = api('GET', `/system/projects/${projectID}`)
  return { projectID: String(projectID), namespaceID: String(project.config?.namespaceID || '') }
}

/** One call to a project tool of this checkout's MCP server; its result. */
export const mcp = (tool, args) =>
  JSON.parse(
    execFileSync('python3', [MCP, '--group', 'project', 'call', tool, JSON.stringify(args)], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    }),
  )

/** A published (active) project: a throwaway draft set live straight in this
 *  checkout's database, read only in the console, deleted after the suite. */
export function liveProject(name) {
  const p = throwawayProject(name)
  setLive(p.projectID)
  return p
}

/** Sets a project live straight in this checkout's database. */
export function setLive(projectID) {
  const dsn = readFileSync(ENV, 'utf8')
    .match(/^DB_DSN=(.*)$/m)?.[1]
    .trim()
  execFileSync('psql', [dsn, '-tAc', `update projects set status='active' where id=${projectID}`])
}

/** One call to this checkout's API as the user with `email`, through a token
 *  minted for them; throws on an API error. */
export function asUser(email, method, path, body) {
  const script = `
    source "${AGENT}common.sh"
    tok=$(server_cli auth jwt "$1" --scope profile --scope api 2>&1 | grep -Eom1 'ey[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+')
    curl -s -X "$2" -H "Authorization: Bearer $tok" -H 'Content-Type: application/json' "$HUMAN_API$3" -d "$4"`
  const raw = execFileSync(
    'bash',
    ['-c', script, '_', email, method, path, JSON.stringify(body || {})],
    {
      encoding: 'utf8',
    },
  )
  const out = JSON.parse(raw)
  if (out.error) throw new Error(`${method} ${path} as ${email}: ${JSON.stringify(out.error)}`)
  return out.response
}

/** Publishes a draft through its one comply gate, requested by the dev agent
 *  and signed by suite user `n` made a Governance owner of the project. */
export function publishSigned(projectID, n = 0) {
  const person = suiteUser(n)
  const email = api('GET', `/system/users/${person.id}`).email
  api('POST', `/system/projects/${projectID}/members`, {
    userID: person.id,
    role: 'governance-owner',
  })
  api('PUT', `/system/projects/${projectID}/gates`, { keys: ['comply'], quorum: 'one' })
  api('POST', `/system/projects/${projectID}/gates/requests`, { gate: 'comply', note: 'Ready' })
  const r = api('GET', `/system/projects/${projectID}/gates`).gates.find(
    g => g.key === 'comply',
  ).request
  asUser(email, 'POST', `/system/projects/${projectID}/gates/requests/${r.id}/sign`, {
    note: 'Reviewed',
  })
  return api('POST', `/system/projects/${projectID}/publish`, { confirm: true })
}

/** A draft revision branched off a live project, deleted after the suite. */
export function draftRevision(projectID) {
  const { projectID: id } = api('POST', `/system/projects/${projectID}/revision`)
  made.push(String(id))
  return String(id)
}

/** Deletes a project the suite made some other way (through the UI) after the suite. */
export const deleteAfter = projectID => made.push(String(projectID))

// What a project owns as rows of its own, each list with the flags that keep
// disabled TAQs, workflows and triggers (and sub-workflows) and archived roles
// in it. Deleting the project takes them all; after the suite none is left.
const LEFTOVERS = [
  ['/system/chatbots/', 'chatbotID'],
  ['/system/agents/', 'agentID'],
  ['/system/knowledge-bases/', 'knowledgeBaseID'],
  ['/automation/ng-automation/', 'automationID', '&disabled=1'],
  ['/automation/triggers/', 'triggerID', '&disabled=1'],
  ['/automation/workflows/', 'workflowID', '&disabled=1&subWorkflow=1'],
  ['/system/roles/', 'roleID', '&archived=1'],
]

const leftovers = projectID =>
  LEFTOVERS.flatMap(([list, key, more = '']) =>
    (api('GET', `${list}?projectID=${projectID}&limit=500${more}`).set || []).map(
      row => `${list}${row[key]}`,
    ),
  )

// People the suite makes for itself, so no check depends on who happens to be
// in the database; deleted with the projects after the suite.
const people = []

/** The suite's `n`-th plain person (0-based), made on first use, as
 *  { id, name }. The name is unique to this run, so a picker search finds
 *  exactly them. */
export function suiteUser(n = 0) {
  while (people.length <= n) {
    const stamp = `${Date.now().toString(36)}${people.length}`
    const u = api('POST', '/system/users/', {
      email: `drive-${stamp}@local.dev`,
      name: `Drive person ${stamp}`,
      handle: `drive_person_${stamp}`,
    })
    people.push({ id: String(u.userID), name: u.name })
  }
  return people[n]
}

/** Deletes a project, which takes everything it owns with it. */
export function deleteProject(projectID) {
  api('DELETE', `/system/projects/${projectID}`)
}

// DRIVE_KEEP=1 keeps the project, for --only runs against what a full run left.
after('delete the throwaway project', () => {
  for (const { id } of process.env.DRIVE_KEEP ? [] : people) api('DELETE', `/system/users/${id}`)
  for (const id of made) {
    if (process.env.DRIVE_KEEP) {
      console.log(`   kept project ${id} (DRIVE_KEEP)`)
      continue
    }
    deleteProject(id)
    const left = leftovers(id)
    check(
      `project ${id} and its chatbots, agents, knowledge bases, TAQs, workflows and roles deleted`,
      !!api('GET', `/system/projects/${id}`).deletedAt && !left.length,
      left.join(' '),
    )
  }
})

/** Until no finite CSS animation or transition is running: a dialog's entry
 *  or exit, a popover fading, a tooltip appearing. Spinners loop forever and
 *  do not count. */
export const still = page =>
  page.raw.waitForFunction(
    () =>
      document
        .getAnimations()
        .every(a => a.playState !== 'running' || a.effect?.getTiming().iterations === Infinity),
    null,
    { timeout: 10000 },
  )

/** Until `fn(arg)` holds in the page, or `timeout` passes. It never throws:
 *  the check that follows reads the value and reports a miss. */
export const holds = (page, fn, arg, timeout = 10000) =>
  page.raw.waitForFunction(fn, arg, { timeout }).then(
    () => true,
    () => false,
  )

/** Until the input or textarea `sel` holds `value`. */
export const valueIs = (page, sel, value) =>
  holds(
    page,
    ([s, v]) => {
      const e = document.querySelector(s)
      return !!e && e.value === v
    },
    [sel, value],
  )

/** Until `sel` has left the page, or the render timeout passes. */
export const gone = (page, sel) =>
  page.raw
    .locator(sel)
    .first()
    .waitFor({ state: 'detached', timeout: 10000 })
    .catch(() => {})

/** Saves the open item when its header's Save is on, then waits until
 *  nothing is in flight. */
export async function saved(page) {
  const save = page.raw.locator(
    '[data-test-id="panel-head"] [data-test-id="panel-save"]:not([disabled])',
  )
  // Save turns off once a save is under way, so a miss here is not a failure.
  if (await save.count()) await save.click({ timeout: 2000 }).catch(() => {})
  await page.raw
    .locator('[data-test-id="panel-status"][data-status="saving"]')
    .waitFor({ state: 'detached', timeout: 10000 })
}

// --- companion ---------------------------------------------------------------

const currentStep = () =>
  document
    .querySelector('[data-test-id^="companion-step-"][data-state="current"]')
    ?.getAttribute('data-test-id')

/** Clicks the companion launcher in `scope` and waits out the dialog's entry. */
export async function openCompanion(page, scope = '') {
  await page.click(`${scope} ${tid('companion-open')}`.trim(), { until: tid('companion-title') })
  await still(page)
}

/** Jumps the rail to step `n`. */
export const step = (page, n) =>
  page.click(tid(`companion-step-${n}`), {
    until: `${tid(`companion-step-${n}`)}[data-state="current"]`,
  })

/** Clicks `sel` and waits for the rail to move to another step. */
export async function moves(page, sel, opts = {}) {
  const from = await page.raw.evaluate(currentStep)
  await page.click(sel, { ...opts, settle: 0 })
  await page.raw.waitForFunction(
    f =>
      document
        .querySelector('[data-test-id^="companion-step-"][data-state="current"]')
        ?.getAttribute('data-test-id') !== f,
    from,
    { timeout: 10000 },
  )
}

/** Continue to the next step. */
export const next = page => moves(page, tid('companion-continue'))

/** Continue past the gate on purpose, and wait for the hint that refuses it. */
export async function forceNext(page) {
  const before = await page.raw
    .locator(tid('companion-hint'))
    .textContent({ timeout: 100 })
    .catch(() => null)
  await page.raw.locator(tid('companion-continue')).click({ force: true })
  await holds(
    page,
    ([sel, b]) => {
      const e = document.querySelector(sel)
      return !!e && e.textContent !== b
    },
    [tid('companion-hint'), before],
  )
}

/** Closes the companion by the button `id` and waits until the dialog has left. */
export async function closeBy(page, id) {
  await page.click(tid(id), { settle: 0 })
  await page.raw
    .locator(tid('companion'))
    .waitFor({ state: 'detached', timeout: 10000 })
    .catch(() => {})
}

/** Applies from the review step: the dialog leaves and the banner is up. */
export async function applied(page) {
  await page.click(tid('companion-apply'), { settle: 0 })
  await page.raw.locator(tid('companion-title')).waitFor({ state: 'detached', timeout: 20000 })
  await page.raw.locator(tid('companion-banner')).waitFor({ timeout: 10000 })
}

/** Adds `text` through the companion's add row `id` (inside `scope`), which
 *  clears its input once the row has taken it. */
export async function addRow(page, id, text, scope = '') {
  const input = `${scope} ${tid(`${id}-input`)}`.trim()
  await page.raw.locator(input).fill(text)
  await page.raw.locator(`${scope} ${tid(id)}`.trim()).click()
  await valueIs(page, input, '')
}

/** Picks `label` in the PrimeVue select `sel` and waits for its overlay to go. */
/** Picks a person in the user picker (CInputUser) inside `scope`: opens it,
 *  searches for `query` and takes the first match. */
export async function pickUser(page, scope, query) {
  const select = page.raw.locator(`${scope} .p-select`)
  const filter = page.raw.locator('.p-select-overlay .p-select-filter')
  // A click while a dialog or step is still moving can land before the picker
  // listens; open it again until its search shows.
  for (let i = 0; i < 3 && !(await filter.isVisible()); i++) {
    await still(page)
    await select.scrollIntoViewIfNeeded()
    await select.click()
    await filter.waitFor({ timeout: 3000 }).catch(() => {})
  }
  await filter.waitFor({ timeout: 3000 })
  await filter.fill(query)
  const option = page.raw.locator('.p-select-option', { hasText: query }).first()
  await option.waitFor({ timeout: 10000 })
  await option.click()
  await page.raw
    .locator('.p-select-overlay')
    .waitFor({ state: 'detached', timeout: 5000 })
    .catch(() => {})
}

/** True while the user picker inside `scope` holds nobody (shows its placeholder). */
export const pickerEmpty = async (page, scope) =>
  (await page.raw.locator(`${scope} .p-select-label.p-placeholder`).count()) === 1

export async function pick(page, sel, label) {
  await page.click(sel, { until: '.p-select-option' })
  await page.raw.locator('.p-select-option', { hasText: label }).first().click()
  await page.raw
    .locator('.p-select-overlay')
    .waitFor({ state: 'detached', timeout: 5000 })
    .catch(() => {})
}

/** Which Companion is open, as "STAGE <key> · <NAME>": the stage line and
 *  the heading without its "Companion", upper-cased as the stage line shows. */
export const companionAt = async page => {
  const stage = (await page.text(tid('companion-stage'))).toUpperCase()
  const name = (await page.text(tid('companion-heading')))
    .replace(/\s*Companion$/, '')
    .toUpperCase()
  return `${stage} · ${name}`
}

/** Makes an item through a register's New dialog: opens it from `newSel`,
 *  fills what is given, presses Create and follows the tab it opens until
 *  its address matches `pattern`. The dialog's prefilled name and the tab's
 *  address come back. */
export async function newInTab(page, newSel, dialog, { name, description } = {}, pattern = /./) {
  const field = part => page.raw.locator(`[data-test-id="${dialog}-${part}"]`)
  await page.click(newSel, { until: `[data-test-id="${dialog}-name"]` })
  const defaultName = await field('name').inputValue()
  if (name != null) await field('name').fill(name)
  if (description != null) await field('description').fill(description)
  const popup = page.raw.context().waitForEvent('page', { timeout: 8000 })
  await field('create').click()
  const tab = await popup
  const seen = [tab.url()]
  tab.on('framenavigated', f => f === tab.mainFrame() && seen.push(f.url()))
  await tab.waitForURL(pattern, { timeout: 20000 }).catch(() => {})
  seen.push(tab.url())
  await tab.close()
  // The tab passes through sign-in on its way, so the address it had when it
  // matched is the one that counts.
  const url = seen.find(u => pattern.test(u)) || seen[seen.length - 1]
  await field('name')
    .waitFor({ state: 'detached', timeout: 10000 })
    .catch(() => {})
  return { defaultName, url }
}

/** New module or New page from `newSel`: it opens in the pane, and back
 *  returns to the overview (`until`). */
export async function newThenBack(page, newSel, back, until) {
  await page.click(newSel, { until: '[data-test-id="panel-head"]' })
  await page.click(`[data-test-id="${back}"]`, { until })
}
