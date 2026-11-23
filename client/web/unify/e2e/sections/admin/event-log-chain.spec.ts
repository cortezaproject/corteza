import { byTestId, expect, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/ActionLog — a row names
// the resource it acted on (a record by its module); expanding it shows its
// details and the trace it belongs to in the order it happened, each entry
// saying what caused it and keeping its depth, the event itself marked, all
// within the table's view; picking a resource type offers only the actions logged for it
// and shows as a chip; a picked user's chip names them, though no event does.
//
// The chain is a record create that sets off a TAQ, and the TAQ's update of
// that record: create → TAQ exec → update. A chain that lost the parent link
// puts every entry at depth 0, with no cause.
//
// Everything is created in a namespace of its own and removed in `afterAll`.

const STAMP = Date.now()
const SLUG = `e2e_event_log_${STAMP}`
const TAQ = `e2e_event_log_stamp_${STAMP}`
const MODULE = `e2e-note-${STAMP}`
const USER = `e2e Event log user ${STAMP}`

test.describe.serial('the event log', () => {
  let namespaceID = ''
  let automationID = ''
  let recordID = ''
  let userID = ''

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: SLUG,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const mod = await api.compose('moduleCreate', {
      namespaceID,
      name: MODULE,
      handle: 'e2e_note',
      meta: {},
      fields: [
        { name: 'body', kind: 'String', label: 'Body' },
        { name: 'stamp', kind: 'String', label: 'Stamp' },
      ],
    })

    const taq = await api.automation('ngAutomationCreate', {
      handle: TAQ,
      enabled: true,
      meta: { short: TAQ },
      scope: {},
      runAs: '0',
      triggers: [
        {
          triggerID: '1001',
          handle: 'onNoteCreated',
          enabled: true,
          meta: { short: 'Note created' },
          resourceType: 'compose:record',
          eventType: 'afterCreate',
          constraints: [
            { name: 'namespace', values: [{ '@type': 'ID', '@value': namespaceID }] },
            { name: 'module', values: [{ '@type': 'ID', '@value': mod.moduleID }] },
          ],
        },
      ],
      steps: [
        {
          stepID: '1',
          handle: 'stamp',
          meta: { short: 'Stamp the note' },
          kind: 'function',
          ref: 'composeRecordsUpdate',
          arguments: [
            { argumentName: 'namespace', value: namespaceID, type: 'ID' },
            { argumentName: 'module', value: mod.moduleID, type: 'ID' },
            { argumentName: 'record', expr: 'record.recordID', type: 'ID' },
            { argumentName: 'values', expr: '{"stamp": "seen"}', type: 'KV' },
          ],
          results: [{ argumentName: 'record', type: 'ComposeRecord' }],
        },
      ],
      paths: [{ parentID: '1001', childID: '1', meta: {} }],
    })
    automationID = taq.automationID

    const record = await api.compose('recordCreate', {
      namespaceID,
      moduleID: mod.moduleID,
      values: [{ name: 'body', value: 'hello' }],
    })
    recordID = record.recordID

    // The TAQ's update lands after the create returns.
    await expect
      .poll(
        async () => {
          const { set } = await api.system('actionlogList', {
            resource: `corteza::compose:record/${namespaceID}/${mod.moduleID}/${recordID}`,
            action: 'update',
            limit: 5,
          })
          return set?.length ?? 0
        },
        { timeout: 30000 },
      )
      .toBeGreaterThan(0)
  })

  test.afterAll(async ({ api }) => {
    // Teardown is best effort; the names carry the e2e prefix.
    if (automationID) await api.automation('ngAutomationDelete', { automationID }).catch(() => {})
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    if (userID) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('draws a TAQ write under the record create that set it off', async ({ page }) => {
    test.skip(!recordID, 'the record could not be created')

    await page.goto('/admin/system/event-log')
    const row = byTestId(page, 'event-cell')
      .filter({ hasText: 'Record update' })
      .filter({ has: byTestId(page, 'event-resource').filter({ hasText: MODULE }) })
      .first()
      .locator('xpath=ancestor::tr')
    await expect(row).toBeVisible({ timeout: 30000 })
    await row.locator('button').first().click()

    await expect(byTestId(page, 'event-details')).toBeVisible()
    await expect(byTestId(page, 'event-changes')).toContainText('stamp')

    // The open panel fits the table's view; it never widens the table.
    const scroller = page.locator('.p-datatable-table-container')
    await expect
      .poll(() => scroller.evaluate(el => el.scrollWidth - el.clientWidth), { timeout: 30000 })
      .toBeLessThanOrEqual(1)

    const entries = byTestId(page, 'chain-entry')
    await expect(entries.first()).toBeVisible({ timeout: 30000 })

    const create = entries.filter({ has: page.getByText('Record create', { exact: true }) })
    await expect(create).toHaveCount(1)
    await expect(create).toHaveAttribute('data-depth', '0')

    const exec = entries.filter({ hasText: TAQ })
    await expect(exec.first()).toHaveAttribute('data-depth', '1')
    await expect(exec.first()).toContainText('caused by Record create')

    const update = entries.filter({ hasText: 'This event' })
    await expect(update).toHaveCount(1)
    await expect(update).toContainText('Record update')
    await expect(update).toHaveAttribute('data-depth', '2')
    await expect(update).toContainText('caused by TAQ run and wait')
  })

  test('narrows the actions to a picked resource type, shown as a chip', async ({ page }) => {
    await page.goto('/admin/system/event-log')
    await expect(byTestId(page, 'event-cell').first()).toBeVisible({ timeout: 30000 })

    await byTestId(page, 'filter-open').click()
    await byTestId(page, 'filter-resource').click()
    await page.getByRole('option', { name: 'Record', exact: true }).click()

    await byTestId(page, 'filter-action').click()
    const options = page.getByRole('option')
    await expect(options.filter({ hasText: /^Update$/ })).toHaveCount(1)
    await expect(options.filter({ hasText: /^Authenticate$/ })).toHaveCount(0)
    await options.filter({ hasText: /^Update$/ }).click()

    const chips = byTestId(page, 'active-filters')
    await expect(chips).toContainText('Record')
    await expect(chips).toContainText('Update')

    const events = byTestId(page, 'event-cell')
    await expect(events.first()).toContainText('Record update')
    for (const text of await events.allInnerTexts()) expect(text).toContain('Record update')
  })

  test('names a picked user in the chip, though no event names them', async ({ page, api }) => {
    const user = await api.system('userCreate', {
      name: USER,
      email: `e2e-eventlog-${STAMP}@local.dev`,
      userGroupID: '0',
    })
    userID = user.userID

    await page.goto('/admin/system/event-log')
    await expect(byTestId(page, 'event-cell').first()).toBeVisible({ timeout: 30000 })

    await byTestId(page, 'filter-open').click()
    await byTestId(page, 'filter-menu').getByRole('combobox').first().click()
    await page.locator('.p-select-overlay input').fill(USER)
    await page.getByRole('option').filter({ hasText: USER }).click()

    const chips = byTestId(page, 'active-filters')
    await expect(chips).toContainText(USER)
    await expect(chips).not.toContainText(userID)
  })

  test('pages back and forth ten events at a time', async ({ page }) => {
    await page.goto('/admin/system/event-log')
    const rows = page.locator('table tbody tr')
    const pager = page.locator('[data-testid="pager-bar"]')
    const count = pager.locator('[data-testid="pager-count"]')
    await expect(rows.first()).toBeVisible()

    await pager.locator('[data-testid="pager-per-page"]').click()
    await page.getByRole('option', { name: '10', exact: true }).click()
    await expect(count).toHaveText('1 – 10')
    await expect(rows).toHaveCount(10)
    const top = (await rows.first().textContent())!

    await pager.locator('[data-testid="pager-next"]').click()
    await expect(count).toHaveText(/^11 – /)
    await expect(pager.locator('[data-testid="pager-prev"]')).toBeEnabled()

    await pager.locator('[data-testid="pager-prev"]').click()
    await expect(count).toHaveText('1 – 10')
    await expect(rows.first()).toHaveText(top)
  })
})
