import type { Locator, Page } from '@playwright/test'
import { expect, needs, shot, test, type Api } from '../../fixtures'

// Contract under test:
// - views/automation/Script/Index.vue: each script row shows its last run (the
//   status pill and how long ago), read from one page of recent runs, and a row
//   opens the script's page.
// - views/automation/Script/View.vue: the script page names the script, lists
//   its runs, opens a run's log in the console, and runs or tests the script:
//   a test answers with its run, shown in the console straight away, and a test
//   on a record shows the record as the script left it, with nothing saved.
//
// The scripts are the fixture extension's `agent-sandbox` set (dev/fixtures/
// corredor) against the seeded `agent-contact` module: `TaskEveryMinute.js`
// runs on an interval, so it always has runs and is offered only Test, and
// `ContactActivate.js` is a manual record script that marks a contact active.
//
// What each group would have caught:
// - last run: a run list read per script name that never matched the inventory
//   (the runs carry the full `/server-scripts/…:default` name), leaving every
//   row with no run.
// - open: a script name put into the path unencoded, which splits on its
//   slashes and matches no route.
// - system test: a console fed from the stored run only, which is written after
//   the response, so a test showed nothing until the table caught up.
// - record test: a test that posted no record and ran on an empty one, or one
//   whose returned record was saved.

const HEARTBEAT = 'Task: heartbeat (server, interval)'
const HEARTBEAT_NAME = '/server-scripts/agent-sandbox/TaskEveryMinute.js:default'
const ACTIVATE = 'Activate contact (server)'
const ACTIVATE_NAME = '/server-scripts/agent-sandbox/ContactActivate.js:default'
const SLUG = 'agent-sandbox'

const scriptPath = (name: string) => `/admin/automation/scripts/${encodeURIComponent(name)}`

function scriptRow(page: Page, label: string): Locator {
  return page.locator('tbody tr').filter({ hasText: label })
}

const byTest = (scope: Page | Locator, id: string) => scope.locator(`[data-test-id="${id}"]`)

/** Why the page cannot be asserted on, empty when it can. */
async function gate(api: Api): Promise<string> {
  const inventory = await api.system('automationList', {})
  if (inventory?.enabled === false || inventory?.connected === false) {
    return 'Corredor is off or unreachable on this stack — bring it up with dev/agent/worktree.sh up'
  }
  const set: { name?: string }[] = inventory?.set || []
  for (const name of [HEARTBEAT_NAME, ACTIVATE_NAME]) {
    if (!set.some(script => script.name === name)) {
      return `${name} is not deployed on this stack — the dev/fixtures/corredor extension is missing`
    }
  }
  // The heartbeat first runs a minute after the stack starts.
  let runs: unknown[] = []
  for (let waited = 0; waited < 90 && !runs.length; waited += 3) {
    runs = (await api.system('automationRuns', { script: HEARTBEAT_NAME, limit: 1 })).set || []
    if (!runs.length) await api.page.waitForTimeout(3000)
  }
  if (!runs.length) {
    return 'the heartbeat script has not run yet on this stack — wait a minute for its interval'
  }
  return ''
}

/** Picks an option of a PrimeVue Select by its text, typed into its filter. */
async function pickOption(page: Page, picker: Locator, text: string) {
  const combobox = picker.getByRole('combobox')
  await expect(combobox).not.toHaveAttribute('aria-disabled', 'true')
  await combobox.click()
  const filter = page.locator('.p-select-overlay input.p-select-filter')
  await expect(filter).toBeVisible()
  await filter.fill(text)
  await page.getByRole('option', { name: text }).first().click()
  await expect(filter).toBeHidden()
}

test.describe.serial('the Corredor script page', () => {
  // A first visit compiles the admin section in vite before it renders
  test.describe.configure({ timeout: 90000 })

  let unavailable = ''
  let contact = { namespaceID: '', moduleID: '', recordID: '' }
  let contactName = ''
  let moduleName = ''

  test.beforeAll(async ({ api }) => {
    test.setTimeout(150000)
    unavailable = await gate(api)
    if (unavailable) return

    const { set: namespaces } = await api.compose('namespaceList', { slug: SLUG })
    const namespaceID = namespaces[0]?.namespaceID
    const { set: modules } = namespaceID
      ? await api.compose('moduleList', { namespaceID, handle: 'agent-contact' })
      : { set: [] }
    const moduleID = modules[0]?.moduleID
    moduleName = modules[0]?.name || ''
    const { set: leads } = moduleID
      ? await api.compose('recordList', {
          namespaceID,
          moduleID,
          query: "status = 'lead'",
          limit: 1,
        })
      : { set: [] }
    if (!leads.length) {
      unavailable =
        'no agent-contact record has status lead on this stack — reseed agent-sandbox with dev/agent/seed.sh agent-sandbox'
      return
    }

    contact = { namespaceID, moduleID, recordID: leads[0].recordID }
    contactName = leads[0].values.find((v: any) => v.name === 'name')?.value || ''
    if (!contactName) unavailable = 'the lead this spec picked has no name to pick it by'
  })

  test('the list shows each script’s last run and opens a script', async ({ page }) => {
    needs(unavailable)

    await page.goto('/admin/automation/scripts')
    const row = scriptRow(page, HEARTBEAT)
    await expect(row).toHaveCount(1, { timeout: 30000 })

    // The interval script runs every minute, so it always has a last run.
    const lastRun = byTest(row, 'script-last-run')
    await expect(lastRun).toBeVisible({ timeout: 20000 })
    await expect(lastRun).toContainText(/Completed|Failed|Aborted/)
    await expect(lastRun).toContainText(/ago|now/)
    await shot(page, 'script-list')

    await row.getByRole('link', { name: HEARTBEAT }).click()
    // One encoded segment, however the router spells the colon
    await page.waitForURL(
      url => decodeURIComponent(url.pathname) === `/admin/automation/scripts/${HEARTBEAT_NAME}`,
      { timeout: 20000 },
    )

    const header = byTest(page, 'script-header')
    await expect(header.getByRole('heading', { name: HEARTBEAT })).toBeVisible()
    const details = byTest(page, 'script-details')
    await expect(details.getByText(HEARTBEAT_NAME)).toBeVisible()
    await expect(details.getByText('run as agent@local.dev', { exact: true })).toBeVisible()

    // Its runs are listed, and one opens in the console.
    const runs = byTest(page, 'script-runs').locator('tbody tr')
    await expect(runs.first()).toContainText(/Scheduled|Test/, { timeout: 20000 })
    await runs.first().click()
    await expect(byTest(page, 'script-run-console')).toBeVisible()
    await expect(page).toHaveURL(/[?&]run=\d+/)
  })

  test('testing a system script shows its log lines at once', async ({ page }) => {
    needs(unavailable)

    await page.goto(scriptPath(HEARTBEAT_NAME))
    const panel = byTest(page, 'script-run-panel')
    await expect(panel).toBeVisible({ timeout: 30000 })

    // No manual trigger: Test is the only mode, and the system the default target.
    const mode = byTest(panel, 'script-run-mode')
    await expect(mode.getByRole('radio')).toHaveCount(1)
    await expect(mode.getByRole('radio', { name: 'Test' })).toBeVisible()

    await page.locator('#script-run-event').click()
    await page.getByRole('option', { name: 'onInterval', exact: true }).click()

    const tested = page.waitForResponse(r => r.url().includes('/system/automation/test'))
    await byTest(panel, 'script-run-submit').click()
    expect((await tested).ok()).toBe(true)

    const log = byTest(page, 'script-run-console')
    await expect(log).toBeVisible()
    await expect(byTest(log, 'script-run-logs')).toContainText('heartbeat task')
    await expect(log.getByText('Completed', { exact: true })).toBeVisible()
    await expect(log.getByText('Test', { exact: true })).toBeVisible()

    // The stored run takes the console's place once the table holds it.
    await expect(page).toHaveURL(/[?&]run=\d+/, { timeout: 20000 })
    await shot(page, 'script-page-system-test')
  })

  test('testing ContactActivate on a contact returns it active and saves nothing', async ({
    page,
    api,
  }) => {
    needs(unavailable)

    await page.goto(scriptPath(ACTIVATE_NAME))
    const panel = byTest(page, 'script-run-panel')
    await expect(panel).toBeVisible({ timeout: 30000 })

    // A manual record trigger offers Run as well as Test.
    const mode = byTest(panel, 'script-run-mode')
    await expect(mode.getByRole('radio', { name: 'Run' })).toBeVisible()
    await mode.getByRole('radio', { name: 'Test' }).click()
    await byTest(panel, 'script-run-target').getByRole('radio', { name: 'A record' }).click()

    // The trigger's namespace and module constraints start the pickers there.
    await expect(byTest(panel, 'script-run-namespace')).toContainText('Agent Sandbox', {
      timeout: 20000,
    })
    await expect(byTest(panel, 'script-run-module')).toContainText(moduleName, { timeout: 20000 })
    await pickOption(page, byTest(panel, 'script-run-record'), contactName)

    const tested = page.waitForResponse(r => /\/record\/\d+\/test/.test(r.url()))
    await byTest(panel, 'script-run-submit').click()
    expect((await tested).ok()).toBe(true)

    const returned = byTest(panel, 'script-run-returned')
    await expect(returned).toBeVisible()
    await expect(returned.getByText(/Nothing was saved/)).toBeVisible()
    await expect(byTest(returned, 'script-run-value-status')).toContainText('active')
    await expect(byTest(returned, 'script-run-value-name')).toContainText(contactName)

    await expect(byTest(page, 'script-run-console')).toBeVisible()
    await expect(
      byTest(page, 'script-run-console').getByText('Completed', { exact: true }),
    ).toBeVisible()
    await shot(page, 'script-page-record-test')

    // Nothing was saved: the contact is still a lead.
    const stored = await api.compose('recordRead', contact)
    expect(stored.values.find((v: any) => v.name === 'status')?.value).toBe('lead')
  })
})
