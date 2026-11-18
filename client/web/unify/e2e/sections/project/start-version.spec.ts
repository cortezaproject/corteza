import type { Page } from '@playwright/test'
import { appReady, byTestId, contextAs, expect, test } from '../../fixtures'
import { publishThroughOneGate, removeProject } from './_members'

// Starting the next version (VersionLockNotice, VersionPicker): a live project
// with no draft offers "Start draft vN" on its lock band and in the version
// picker to whoever may revise it. Starting opens the draft on the section
// shown, and from then on the band opens that draft instead.
//
// One live project is made through the API and removed, with the draft
// started here, at the end.
const STAMP = Date.now()
const NAME = `e2e Start version ${STAMP}`
const MEMBER = `e2e-start-version-${STAMP}@local.dev`
const PASSWORD = `Start-${STAMP}!A1`

test.describe.serial('Starting a new version', () => {
  let liveID = ''
  let draftID = ''
  const userIDs: string[] = []

  // A first load can end on the home page; go again until the section shows.
  const open = async (page: Page, id: string) => {
    const path = `/projects/${id}/build/dataLayer`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'version-picker')).toBeVisible({ timeout: 10000 })
      await expect(byTestId(page, 'topbar-version')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api, browser }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_startver_${STAMP}`,
      meta: { short: NAME },
    })
    liveID = project.projectID
    await publishThroughOneGate(
      api,
      browser,
      liveID,
      { email: MEMBER, password: PASSWORD },
      userIDs,
    )
  })

  test.afterAll(async ({ api }) => {
    if (draftID) await api.system('projectDelete', { projectID: draftID }).catch(() => {})
    await removeProject(api, liveID, userIDs)
  })

  test('a member who may not revise is offered no new version', async ({ browser }) => {
    const context = await contextAs(browser, MEMBER, PASSWORD)
    try {
      const page = await context.newPage()
      await page.goto(`/projects/${liveID}/build/dataLayer`)
      await appReady(page)
      await open(page, liveID)

      await expect(byTestId(page, 'read-only-note')).toContainText('v1 is live')
      await expect(byTestId(page, 'read-only-start-draft')).toHaveCount(0)
      await byTestId(page, 'version-picker').click()
      await expect(byTestId(page, 'version-v1')).toBeVisible()
      await expect(byTestId(page, 'version-start')).toHaveCount(0)
    } finally {
      await context.close()
    }
  })

  test('the lock band and the version picker both offer the next draft', async ({ page }) => {
    await open(page, liveID)
    await expect(byTestId(page, 'read-only-start-draft')).toHaveText('Start draft v2')
    await expect(byTestId(page, 'read-only-open-draft')).toHaveCount(0)

    await byTestId(page, 'version-picker').click()
    await expect(byTestId(page, 'version-start')).toHaveText('Start draft v2')
  })

  test('a refused start says so and stays on the live version', async ({ page, api }) => {
    await open(page, liveID)
    await page.route('**/system/projects/*/revision', route =>
      route.fulfill({ json: { error: { message: 'e2e refusal' } } }),
    )
    await byTestId(page, 'version-picker').click()
    await byTestId(page, 'version-start').click()

    await expect(page.locator('[data-toast="error"]')).toContainText(
      'The new draft version could not be started',
    )
    expect(page.url()).toContain(`/projects/${liveID}/`)
    await expect(byTestId(page, 'read-only-start-draft')).toBeEnabled()
    const chain = await api.system('projectListRevisions', { projectID: liveID })
    expect(chain.set).toHaveLength(1)
  })

  test('starting it opens draft v2 on the same section', async ({ page, api }) => {
    await open(page, liveID)
    await byTestId(page, 'read-only-start-draft').click()

    await page.waitForURL(url => !url.pathname.includes(liveID), { timeout: 30000 })
    expect(page.url()).toMatch(/\/projects\/\d+\/build\/dataLayer/)
    draftID = page.url().match(/\/projects\/(\d+)\//)![1]
    await expect(byTestId(page, 'topbar-version')).toHaveText('v2')
    await expect(page.locator('[data-toast="success"]')).toContainText('Draft v2 is started')
    await expect(byTestId(page, 'read-only-note')).toHaveCount(0)

    const draft = await api.system('projectRead', { projectID: draftID })
    expect(draft.status).toBe('draft')
    expect(draft.parentRevisionID).toBe(liveID)
  })

  test('with a draft open, the live version opens it and starts no other', async ({ page }) => {
    await open(page, liveID)
    await expect(byTestId(page, 'read-only-open-draft')).toHaveText('Open draft v2')
    await expect(byTestId(page, 'read-only-start-draft')).toHaveCount(0)

    await byTestId(page, 'version-picker').click()
    await expect(byTestId(page, 'version-v2')).toBeVisible()
    await expect(byTestId(page, 'version-start')).toHaveCount(0)
  })
})
