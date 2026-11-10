import { appReady, byTestId, expect, fillsOnHover, test, watchForCrashes } from '../../fixtures'

// Setup › Approval Gates (components/gates) shows its gates as cards or as a
// list from the header's toggle; the choice holds across a reload, and a row
// opens its gate where a card does: its stage's Sign-off. A link naming a gate
// in Setup's `panel` query lands there too. A stage's Sign-off holds its own
// gate and a row per gate on one of its sections, which opens that section,
// and the stage's menu lists it under its own heading with the gates' state.
// The project is made and removed here, through the API.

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
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/setup/signoff$`))
    await expect(byTestId(page, 'gate-head-setup')).toBeVisible()
    expect(crashes).toEqual([])
  })

  test("a stage's Sign-off holds its gate and opens its sections' gates", async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    await api.system('projectUpdateGates', {
      projectID,
      keys: ['build', 'build.dataLayer'],
      quorum: 'all',
    })

    await page.goto(`/projects/${projectID}/setup/gates?panel=build`)
    await appReady(page)
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/build/signoff$`))
    await expect(byTestId(page, 'gate-head-build')).toBeVisible()
    await expect(byTestId(page, 'gate-raise-build')).toBeVisible()

    await expect(byTestId(page, 'nav-group-signoff')).toBeVisible()
    await expect(byTestId(page, 'section-mark-signoff')).toHaveAttribute(
      'data-state',
      'not-requested',
    )

    const row = byTestId(page, 'signoff-section-build.dataLayer')
    await expect(row).toHaveAttribute('data-state', 'not-requested')
    await row.click()
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/build/dataLayer$`))

    await page.goto(`/projects/${projectID}/govern/signoff`)
    await appReady(page)
    await expect(byTestId(page, 'signoff-none')).toBeVisible()
    await expect(byTestId(page, 'section-signoff')).toHaveCount(0)
    expect(crashes).toEqual([])
  })
})
