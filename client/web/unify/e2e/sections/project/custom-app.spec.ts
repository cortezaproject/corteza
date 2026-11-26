import {
  appFrame,
  appReady,
  byTestId,
  clientsOn,
  expect,
  signIn,
  SIGNED_OUT,
  test,
} from '../../fixtures'
import { menuItem } from './_menu'

// Build › Custom apps (sections/project/components/customApps): a builder of
// a project, who is no administrator, creates a custom app in the draft,
// writes its page in the console, opens it, opens it again from the top bar's
// Apps menu in a new tab, and disables and enables it; on the
// published version the app is read only.
//
// The project, the builder and the app are made and removed here, through the
// API as the e2e administrator; the builder signs in through the login form.

const STAMP = Date.now()
const BUILDER = `e2e-ca-builder-${STAMP}@local.dev`
const PASSWORD = `Builder-${STAMP}!A1`
const NAME = `Team board ${STAMP}`
const MARK = `mark-${STAMP}`

test.describe.serial('a custom app built in a project', () => {
  test.use({ storageState: SIGNED_OUT })

  let projectID = ''
  let userID = ''
  let applicationID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_ca_${STAMP}`,
      meta: { name: `e2e custom app ${STAMP}` },
    })
    projectID = project.projectID

    const groups = await api.system('userGroupList', { limit: 1 })
    const user = await api.system('userCreate', {
      email: BUILDER,
      name: `e2e builder ${STAMP}`,
      userGroupID: groups.set[0].userGroupID,
    })
    userID = user.userID
    await api.system('userSetPassword', { userID, password: PASSWORD })
    await api.system('projectAddMember', { projectID, userID, role: 'builder' })
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e- leftover is noise, not a failure.
    if (applicationID) await api.system('applicationDelete', { applicationID }).catch(() => {})
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
    if (userID) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('a builder creates an app in the draft and writes its page', async ({ page, api }) => {
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/build/customApp`)
    await appReady(page)

    await byTestId(page, 'ca-new').first().click()
    await expect(byTestId(page, 'ca-panel')).toBeVisible()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    applicationID = new URL(page.url()).searchParams.get('panel') || ''

    const editor = page.locator('#customSource .cm-content')
    await editor.waitFor({ timeout: 20000 })
    // An app just opened has nothing to save.
    await page.waitForLoadState('networkidle')
    await expect(byTestId(page, 'ca-save')).toBeDisabled()

    await byTestId(page, 'ca-name').fill(NAME)
    await editor.click()
    await page.keyboard.type(`<p id="mark">${MARK}</p>`)
    await byTestId(page, 'ca-save').click()

    await expect(byTestId(page, 'panel-status')).toHaveAttribute('data-status', 'saved')
    const stored = await api.system('applicationSourceRead', { applicationID })
    expect(stored.source).toContain(MARK)
    const app = await api.system('applicationRead', { applicationID })
    expect(app.projectID).toBe(projectID)
    expect(app.unify.name).toBe(NAME)
    expect(app.unify.url).toBe(`app/${applicationID}`)

    await byTestId(page, 'panel-back').click()
    await expect(byTestId(page, `ca-card-${applicationID}`)).toContainText(NAME)
  })

  test('the app opens at its own address for a member', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/app/${applicationID}`)
    await appReady(page)

    await expect(appFrame(page).locator('#mark')).toHaveText(MARK)
  })

  test("the top bar's Apps menu opens the app in a new tab", async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/setup`)
    await appReady(page)

    await expect(byTestId(page, 'topbar-view')).toContainText('Apps')
    await byTestId(page, 'topbar-view').click()
    await expect(byTestId(page, 'topbar-view-namespace')).toHaveAttribute('target', '_blank')
    await expect(byTestId(page, `topbar-view-app-${applicationID}`)).toContainText(NAME)
    const [tab] = await Promise.all([
      page.context().waitForEvent('page'),
      byTestId(page, `topbar-view-app-${applicationID}`).click(),
    ])

    await expect(tab).toHaveURL(new RegExp(`/app/${applicationID}$`))
    await expect(page).toHaveURL(new RegExp(`/projects/${projectID}/setup`))
    await appReady(tab)
    await expect(appFrame(tab).locator('#mark')).toHaveText(MARK)
  })

  test('a builder disables the app and enables it again', async ({ page, api }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/build/customApp`)
    await appReady(page)
    const card = byTestId(page, `ca-card-${applicationID}`)
    await expect(card).toBeVisible()
    await expect(byTestId(page, 'ca-link')).toHaveCount(0)

    await menuItem(page, card, 'toggle')
    await expect(card.locator('[data-test-id="ca-card-status"]')).toHaveText('Disabled')
    expect((await api.system('applicationRead', { applicationID })).enabled).toBe(false)

    await menuItem(page, card, 'toggle')
    await expect(card.locator('[data-test-id="ca-card-status"]')).toHaveText('Enabled')
    expect((await api.system('applicationRead', { applicationID })).enabled).toBe(true)
  })

  test("a builder deletes an app from its card's ⋮ once confirmed", async ({ page, api }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/build/customApp`)
    await appReady(page)

    await byTestId(page, 'ca-new').first().click()
    await expect(page).toHaveURL(/[?&]panel=\d+/)
    const spareID = new URL(page.url()).searchParams.get('panel') || ''
    await byTestId(page, 'panel-back').click()
    const spare = byTestId(page, `ca-card-${spareID}`)
    await menuItem(page, spare, 'delete')
    await page.locator('.p-confirmdialog-accept-button').click()
    await expect(spare).toHaveCount(0)
    await expect(byTestId(page, `ca-card-${applicationID}`)).toBeVisible()
    expect((await api.system('applicationRead', { applicationID: spareID })).deletedAt).toBeTruthy()
  })

  test('the list shows the app as a row that opens its editor', async ({ page }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/build/customApp`)
    await appReady(page)
    await byTestId(page, 'view-list').click()

    const row = byTestId(page, `ca-row-${applicationID}`)
    await expect(row).toContainText(NAME)
    await expect(byTestId(page, 'ca-table').locator('[data-test-id="ca-row-status"]')).toHaveText(
      'Enabled',
    )
    await expect(byTestId(page, 'ca-grid')).toHaveCount(0)

    // The row's ⋮ acts on the app without opening it.
    const status = byTestId(page, 'ca-table').locator('[data-test-id="ca-row-status"]')
    const line = byTestId(page, 'ca-table').locator('tbody tr', { has: row })
    await menuItem(page, line, 'toggle')
    await expect(status).toHaveText('Disabled')
    await expect(page).not.toHaveURL(/[?&]panel=/)
    await menuItem(page, line, 'toggle')
    await expect(status).toHaveText('Enabled')

    await row.click()
    await expect(page).toHaveURL(new RegExp(`[?&]panel=${applicationID}`))
  })

  test('on the published version the app is read only', async ({ page, api }) => {
    test.skip(!applicationID, 'the application was not created')
    await signIn(page.context(), BUILDER, PASSWORD)
    await page.goto(`/projects/${projectID}/build/customApp`)
    await appReady(page)
    await expect(byTestId(page, `ca-card-${applicationID}`)).toBeVisible()

    // The draft needs only the conformity gate, signed once. The builder asks
    // for it and an administrator signs it: nobody signs their own request.
    await api.system('projectUpdateGates', { projectID, keys: ['comply'], quorum: 'one' })
    const raised = await clientsOn(page).system('projectRaiseGateRequest', {
      projectID,
      gate: 'comply',
      note: 'Ready to go live',
    })
    const request = raised.gates.find((g: any) => g.key === 'comply').request
    await api.system('projectSignGateRequest', {
      projectID,
      requestID: request.id,
      note: 'Reviewed',
    })
    await api.system('projectPublish', { projectID, confirm: true })

    await page.reload()
    await expect(byTestId(page, `ca-card-${applicationID}`)).toBeVisible()
    await expect(byTestId(page, 'ca-new')).toHaveCount(0)
    // The ⋮ keeps Open app and leaves out Enable or Disable and Delete.
    const live = byTestId(page, `ca-card-${applicationID}`)
    await live.hover()
    await byTestId(page, `ca-menu-${applicationID}`).click()
    await expect(byTestId(page, `ca-menu-${applicationID}-open`)).toBeVisible()
    await expect(byTestId(page, `ca-menu-${applicationID}-toggle`)).toHaveCount(0)
    await expect(byTestId(page, `ca-menu-${applicationID}-delete`)).toHaveCount(0)
    await page.mouse.click(5, 5)

    await byTestId(page, `ca-card-${applicationID}`).click()
    await expect(byTestId(page, 'ca-panel')).toBeVisible()
    await expect(byTestId(page, 'ca-save')).toHaveCount(0)
    await expect(byTestId(page, 'ca-name')).toBeDisabled()
    await expect(page.locator('#customSource .cm-content')).toHaveAttribute(
      'contenteditable',
      'false',
    )
  })
})
