import { appReady, byTestId, expect, test, watchForCrashes } from '../../fixtures'

// A sensitive data card carries its status top right and its level among the
// chips, bottom left.

const STAMP = Date.now()

test.describe('sensitive data card', () => {
  let projectID = ''
  let entryID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_sdr_card_${STAMP}`,
      meta: { name: `e2e sdr card ${STAMP}` },
    })
    projectID = project.projectID
    const made = await api.system('projectSensitiveDataCreate', {
      projectID,
      name: `E2E data ${STAMP}`,
      status: 'draft',
      level: 'confidential',
    })
    entryID = String(made.projectSensitiveDataID)
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  test('status sits top right, the level among the chips', async ({ page }) => {
    const crashes = watchForCrashes(page)
    await page.goto(`/projects/${projectID}/context/sensitiveData`)
    await appReady(page)
    const card = byTestId(page, `sdr-card-${entryID}`)
    const chips = card.locator('[data-card-part="chips"]')
    await expect(card.locator('[data-test-id="sdr-card-status"]')).toHaveText('Draft')
    await expect(chips.locator('[data-test-id="sdr-card-status"]')).toHaveCount(0)
    await expect(chips.locator('[data-test-id="sdr-card-level"]')).toHaveText('Confidential')
    await expect(card.locator('[data-card-part="footer"]').getByText('Draft')).toHaveCount(0)
    expect(crashes).toEqual([])
  })
})
