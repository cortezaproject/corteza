import { appReady, byTestId, expect, fillsOnHover, test, watchForCrashes } from '../../fixtures'

// Setup › Approval Gates (components/gates) shows its gates as cards or as a
// list from the header's toggle; the choice holds across a reload, and a row
// opens its gate as a card does. The project is made and removed here,
// through the API.

const STAMP = Date.now()

test.describe('Setup › Approval Gates as a list', () => {
  let projectID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_gates_${STAMP}`,
      meta: { name: `e2e gates ${STAMP}` },
    })
    projectID = project.projectID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('the gates switch to rows, stay rows after a reload and open from a row', async ({
    page,
  }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/setup/gates`)
    await appReady(page)

    const cards = page.locator('[data-test-id^="gate-card-"]')
    await expect(cards.first()).toBeVisible()
    const gates = await cards.count()

    await byTestId(page, 'view-list').click()
    const rows = byTestId(page, 'gates-table').locator('tbody tr')
    await expect(rows).toHaveCount(gates)
    await expect(cards).toHaveCount(0)

    await page.reload()
    await appReady(page)
    await expect(rows).toHaveCount(gates)

    // The section menu's other rows rest soft and fill on hover, as the list's do.
    const navRow = byTestId(page, 'section-history')
    await fillsOnHover(navRow, navRow.locator('[data-entity-part="tile"]'))

    await rows.first().click()
    await expect(page).toHaveURL(/[?&]panel=/)
    await expect(byTestId(page, 'view-list')).toHaveCount(0)
    expect(crashes).toEqual([])
  })
})
