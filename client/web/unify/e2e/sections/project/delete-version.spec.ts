import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'
import { publishThroughOneGate, removeProject } from './_members'

// Deleting a version from the topbar's More options menu (MoreMenu): a draft
// goes and the version it was made from opens; a project's only version
// takes the project; the live version of a chain with a draft offers none.
//
// One live project and one draft-only project are made through the API and
// removed at the end.
const STAMP = Date.now()
const NAME = `e2e Delete version ${STAMP}`
const ONLY = `e2e Delete only version ${STAMP}`
const MEMBER = `e2e-delete-version-${STAMP}@local.dev`
const PASSWORD = `Delete-${STAMP}!A1`

test.describe.serial('Deleting a version', () => {
  let liveID = ''
  let onlyID = ''
  const draftIDs: string[] = []
  const userIDs: string[] = []

  // A first load can end on the home page; go again until the section shows.
  const open = async (page: Page, id: string) => {
    const path = `/projects/${id}/build/dataLayer`
    await expect(async () => {
      if (!page.url().includes(path)) await page.goto(path)
      await expect(byTestId(page, 'version-picker')).toBeVisible({ timeout: 10000 })
      await expect(byTestId(page, 'topbar-more')).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api, browser }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_delver_${STAMP}`,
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
    const only = await api.system('projectCreate', {
      handle: `e2e_delonly_${STAMP}`,
      status: 'draft',
      meta: { short: ONLY },
    })
    onlyID = only.projectID
  })

  test.afterAll(async ({ api }) => {
    for (const projectID of draftIDs)
      await api.system('projectDelete', { projectID }).catch(() => {})
    await api.system('projectDelete', { projectID: onlyID }).catch(() => {})
    await removeProject(api, liveID, userIDs)
  })

  test('a draft is deleted and the live version opens', async ({ page, api }) => {
    const draft = await api.system('projectCreateRevision', { projectID: liveID })
    draftIDs.push(draft.projectID)

    await open(page, draft.projectID)
    await byTestId(page, 'topbar-more').click()
    await expect(byTestId(page, 'topbar-more-delete')).toHaveText('Delete v2')
    await byTestId(page, 'topbar-more-delete').click()

    await expect(page.locator('.p-confirmdialog')).toContainText(`Delete draft v2 of "${NAME}"`)
    await expect(page.locator('.p-confirmdialog')).toContainText('v1 opens next')
    await page.locator('.p-confirmdialog-accept-button').click()

    await expect(page.locator('[data-toast="success"]')).toContainText('Version v2 is deleted')
    await expect(page).toHaveURL(new RegExp(`/projects/${liveID}/build/dataLayer`))
    await expect(byTestId(page, 'topbar-version')).toHaveText('v1')
    await byTestId(page, 'version-picker').click()
    await expect(byTestId(page, 'version-v1')).toBeVisible()
    await expect(byTestId(page, 'version-v2')).toHaveCount(0)

    const gone = await api.system('projectRead', { projectID: draft.projectID })
    expect(gone.deletedAt).toBeTruthy()
  })

  test('the live version of a chain with a draft offers no delete', async ({ page, api }) => {
    const draft = await api.system('projectCreateRevision', { projectID: liveID })
    draftIDs.push(draft.projectID)

    await open(page, liveID)
    await byTestId(page, 'topbar-more').click()
    await expect(byTestId(page, 'topbar-more-export')).toBeVisible()
    await expect(byTestId(page, 'topbar-more-delete')).toHaveCount(0)
  })

  test("a project's only version deletes the project", async ({ page, api }) => {
    await open(page, onlyID)
    await byTestId(page, 'topbar-more').click()
    await expect(byTestId(page, 'topbar-more-delete')).toHaveText('Delete project')
    await byTestId(page, 'topbar-more-delete').click()

    await expect(page.locator('.p-confirmdialog')).toContainText(
      `v1 is the only version of "${ONLY}", so the whole project is deleted`,
    )
    await page.locator('.p-confirmdialog-accept-button').click()

    await expect(page.locator('[data-toast="success"]')).toContainText(
      `Project "${ONLY}" is deleted`,
    )
    await expect(page).toHaveURL(/\/projects\/?$/)

    const gone = await api.system('projectRead', { projectID: onlyID })
    expect(gone.deletedAt).toBeTruthy()
  })
})
