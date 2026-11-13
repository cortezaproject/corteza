import { byTestId, expect as baseExpect, shot, test, type Api } from '../../fixtures'
import { removeProject } from './_members'

// The nav's own section rows: not their counts, sign-off marks and unbuilt
// tags, nor the Sign-off a gated stage lists after them.
const SECTIONS =
  '[data-test-id^="section-"]:not([data-test-id^="section-count"]):not([data-test-id^="section-mark-"]):not([data-test-id^="section-unbuilt-"]):not([data-test-id="section-signoff"])'

// The steps wait on a shared dev stack, often under a peer's build.
const expect = baseExpect.configure({ timeout: 20000 })

type Page = import('@playwright/test').Page

// The event log (sections/project/components/eventLog): the last entry of
// Manage's sidebar and of the Service Desk's, listing what was recorded
// against the version. A record created in the project's data layer shows
// under Build › Data layer, and a refused sign-off request as a failure, with
// the totals counting both; picking only failures leaves the failure. The
// desk asks for a project before it shows one's log, then shows the same
// entries.
//
// The project is made and removed here through the API as the e2e
// administrator, who also makes the record and the refused request.

const STAMP = Date.now()

test.describe.serial('the event log', () => {
  test.describe.configure({ timeout: 180000 })

  let projectID = ''
  let namespaceID = ''
  let moduleID = ''

  // A first load can end on the home page; go again until `marker` shows.
  const open = async (page: Page, path: string, marker: string) => {
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, marker)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  const recordEntry = (page: Page) =>
    page.locator('[data-kind="compose:record"][data-action="create"]')
  const failedEntry = (page: Page) =>
    page.locator('[data-failed="true"][data-action="raiseGateRequest"]')

  test.beforeAll(async ({ api }: { api: Api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_eventlog_${STAMP}`,
      meta: { name: `e2e Event log ${STAMP}` },
    })
    projectID = project.projectID
    namespaceID = project.config.namespaceID

    const module = await api.compose('moduleCreate', {
      namespaceID: project.config.namespaceID,
      name: 'Ticket',
      handle: 'ticket',
      fields: [{ name: 'title', kind: 'String' }],
      meta: {},
    })
    moduleID = module.moduleID
    await api.compose('recordCreate', {
      namespaceID: project.config.namespaceID,
      moduleID: module.moduleID,
      values: [{ name: 'title', value: 'Printer on fire' }],
    })
    await baseExpect(
      api.system('projectRaiseGateRequest', { projectID, gate: 'nope', note: 'e2e' }),
    ).rejects.toThrow()

    // A colour picked for the project, for the change log to word.
    await api.system('projectUpdate', {
      projectID,
      handle: project.handle,
      config: project.config,
      meta: { ...project.meta, color: 'purple' },
    })
  })

  test.afterAll(async ({ api }: { api: Api }) => {
    await removeProject(api, projectID, [])
  })

  test("Manage's last entry lists records and failures, with their totals", async ({ page }) => {
    await open(page, `/projects/${projectID}/manage/eventLog`, 'event-log-list')

    const nav = await byTestId(page, 'section-nav')
      .locator(SECTIONS)
      .evaluateAll(els => els.map(el => el.getAttribute('data-test-id')))
    expect(nav.at(-1)).toBe('section-eventLog')

    await expect(recordEntry(page)).toHaveCount(1)
    await expect(recordEntry(page)).toContainText('Record created')
    await expect(recordEntry(page).locator('[data-test-id="event-log-by"]')).toContainText('by')
    await expect(recordEntry(page)).toContainText('Build › Data Layer')
    await expect(failedEntry(page)).toHaveCount(1)
    await expect(failedEntry(page).locator('[data-test-id="event-log-failed-pill"]')).toBeVisible()
    await expect(failedEntry(page)).toContainText('this version does not carry that gate')

    await expect(
      byTestId(page, 'event-log-stat-errors').locator('[data-test-id="stat-value"]'),
    ).toHaveText('1')
    const events = Number(
      await byTestId(page, 'event-log-stat-events')
        .locator('[data-test-id="stat-value"]')
        .innerText(),
    )
    expect(events).toBeGreaterThanOrEqual(4)
    await shot(page, 'event-log-manage')

    await byTestId(page, 'event-log-filter').click()
    await byTestId(page, 'event-log-filter-outcome-failed').locator('label').click()
    await expect(recordEntry(page)).toHaveCount(0)
    await expect(failedEntry(page)).toHaveCount(1)
    await expect(
      byTestId(page, 'event-log-stat-events').locator('[data-test-id="stat-value"]'),
    ).toHaveText('1')
  })

  test('an opened row shows its cause and effect', async ({ page }) => {
    await open(page, `/projects/${projectID}/manage/eventLog`, 'event-log-list')

    await recordEntry(page).locator('[data-test-id^="event-log-toggle-"]').click()
    const chain = recordEntry(page).locator('[data-test-id^="event-log-chain-"]')
    const focus = chain.locator('[data-test-id="chain-entry"]').filter({ hasText: 'This event' })
    await expect(focus).toHaveCount(1)
    await expect(focus).toContainText('Record created')
  })

  // The change log shows the same rows: the module under Build › Data Layer,
  // the project's colour under Setup, each by its author with an avatar, the
  // changed key in words behind the chevron.
  test('the change log shows its changes in the event log rows', async ({ page }) => {
    await open(page, `/projects/${projectID}/changelog`, 'changelog-list')
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/changelog$`))

    const module = page.locator('[data-kind="compose:module"][data-action="create"]')
    await expect(module).toHaveAttribute('data-area', 'build.dataLayer')
    await expect(
      module.locator('[data-test-id="changelog-by"] [data-avatar-part="person"]'),
    ).toBeVisible()

    const colour = page.locator('[data-kind="system:project"][data-action="update"]').first()
    await expect(colour).toHaveAttribute('data-area', 'setup')
    await colour.locator('[data-test-id^="changelog-toggle-"]').click()
    await expect(colour.locator('[data-test-id^="changelog-changes-"]')).toContainText('Colour')
    await shot(page, 'changelog-rows')
  })

  test('the Service Desk asks for a project, then shows its log', async ({ page }) => {
    await open(page, '/desk/eventLog', 'desk-event-log-pick')
    const nav = await byTestId(page, 'section-nav')
      .locator(SECTIONS)
      .evaluateAll(els => els.map(el => el.getAttribute('data-test-id')))
    expect(nav.at(-1)).toBe('section-eventLog')

    await open(page, `/desk/eventLog?project=${projectID}`, 'event-log-list')
    await expect(recordEntry(page)).toHaveCount(1)
    await expect(failedEntry(page)).toHaveCount(1)
    await shot(page, 'event-log-desk')
  })

  // Last, as its records would add to the counts above: ten a page, Next
  // shows older events, Previous the same first page again.
  test('pages back and forth through the log', async ({ page, api }) => {
    for (let i = 0; i < 11; i++) {
      await api.compose('recordCreate', {
        namespaceID,
        moduleID,
        values: [{ name: 'title', value: `Paged ${i}` }],
      })
    }
    await open(page, `/projects/${projectID}/manage/eventLog`, 'event-log-list')

    const rows = byTestId(page, 'event-log-list').locator('li')
    const pager = byTestId(page, 'event-log-pager')
    const count = pager.locator('[data-testid="pager-count"]')
    const idOf = async (n: number) =>
      BigInt((await rows.nth(n).getAttribute('data-test-id'))!.split('-entry-')[1])

    await pager.locator('[data-testid="pager-per-page"]').click()
    await page.getByRole('option', { name: '10', exact: true }).click()
    await expect(rows).toHaveCount(10)
    await expect(count).toHaveText('1 – 10')
    const top = await rows.first().getAttribute('data-test-id')
    const bottom = await idOf(9)

    await pager.locator('[data-testid="pager-next"]').click()
    await expect(count).toHaveText(/^11 – /)
    await expect(rows.first()).not.toHaveAttribute('data-test-id', top!)
    expect(await idOf(0)).toBeLessThan(bottom)
    await shot(page, 'event-log-pager')

    await pager.locator('[data-testid="pager-prev"]').click()
    await expect(count).toHaveText('1 – 10')
    await expect(rows.first()).toHaveAttribute('data-test-id', top!)
  })
})
