import { appReady, byTestId, expect, test, watchForCrashes } from '../../fixtures'

// A project register shows its items 20 at a time once it holds more than 20,
// under a pager pinned to the bottom of the pane. Cards and List page the same
// way, and a search runs over every item and starts again from page 1.

const STAMP = Date.now()
const ENTRIES = 25

test.describe('register pager', () => {
  let projectID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_pager_${STAMP}`,
      meta: { name: `e2e pager ${STAMP}` },
    })
    projectID = project.projectID
    for (let n = 1; n <= ENTRIES; n++) {
      await api.system('projectSensitiveDataCreate', {
        projectID,
        name: `Entry ${String(n).padStart(2, '0')}`,
        status: 'draft',
        level: 'internal',
      })
    }
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('cards page in 20s under a sticky pager', async ({ page }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/context/sensitiveData`)
    await appReady(page)

    const pager = byTestId(page, 'sdr-pager')
    const count = pager.locator('[data-testid="pager-count"]')
    const named = (name: string) => byTestId(page, 'sdr-grid').getByText(name, { exact: true })

    await expect(count).toHaveText('1 – 20 of 25')
    await expect(pager).toHaveCSS('position', 'sticky')
    await expect(named('Entry 20')).toBeVisible()
    await expect(named('Entry 21')).toHaveCount(0)

    await pager.locator('[data-testid="pager-next"]').click()
    await expect(count).toHaveText('21 – 25 of 25')
    await expect(named('Entry 21')).toBeVisible()
    await expect(named('Entry 01')).toHaveCount(0)
    await expect(pager.locator('[data-testid="pager-next"]')).toBeDisabled()

    // A search runs over every entry and starts again from page 1.
    await byTestId(page, 'sdr-search').locator('input').fill('Entry')
    await expect(count).toHaveText('1 – 20 of 25')
    await expect(named('Entry 01')).toBeVisible()

    // Twenty or fewer matches need no pager.
    await byTestId(page, 'sdr-search').locator('input').fill('Entry 2')
    await expect(named('Entry 25')).toBeVisible()
    await expect(pager).toHaveCount(0)
    expect(crashes).toEqual([])
  })

  test('the list pages the same way, and a larger page shows them all', async ({ page }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/context/sensitiveData`)
    await appReady(page)
    await byTestId(page, 'view-list').click()

    const pager = byTestId(page, 'sdr-pager')
    const rows = byTestId(page, 'sdr-table').locator('tbody tr')
    await expect(pager.locator('[data-testid="pager-count"]')).toHaveText('1 – 20 of 25')
    await expect(rows).toHaveCount(20)

    await pager.locator('[data-testid="pager-next"]').click()
    await expect(rows).toHaveCount(5)

    await pager.locator('[data-testid="pager-per-page"]').click()
    await page.getByRole('option', { name: '50', exact: true }).click()
    await expect(pager.locator('[data-testid="pager-count"]')).toHaveText('1 – 25 of 25')
    await expect(rows).toHaveCount(25)
    expect(crashes).toEqual([])
  })
})
