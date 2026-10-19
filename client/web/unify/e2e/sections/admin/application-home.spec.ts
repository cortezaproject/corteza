import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// Contract under test: the instance-wide home application set in the
// application editor (sections/admin/views/system/Application/Editor.intent.md)
// and the entry redirect it drives (sections/home/home.intent.md), including
// the warning when that application cannot be opened. The application is made
// through the API and removed again in `afterAll`.

const NAME = `e2e-home-app-${Date.now()}`

function homeToggle(page: Page) {
  return page
    .getByText('Home page for everyone', { exact: true })
    .locator('xpath=ancestor::div[.//input[@type="checkbox"]][1]')
    .locator('input[type="checkbox"]')
}

test.describe.serial('instance-wide home application', () => {
  test.setTimeout(120000)
  let applicationID = ''

  test.afterAll(async ({ api }) => {
    if (!applicationID) return
    const app = await api.system('applicationRead', { applicationID })
    await api.system('applicationUpdate', { ...app, unify: { ...app.unify, home: false } })
    await api.system('applicationDelete', { applicationID })
  })

  test('the editor makes an application the home page for everyone', async ({ page, api }) => {
    const created = await api.system('applicationCreate', {
      name: NAME,
      enabled: true,
      unify: { name: NAME, listed: true, url: 'taq/' },
    })
    applicationID = created.applicationID

    await page.goto(`/admin/system/applications/${applicationID}`)
    await expect(homeToggle(page)).not.toBeChecked({ timeout: 20000 })
    await homeToggle(page).check()
    await page.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(homeToggle(page)).toBeChecked()
    await expect
      .poll(async () => (await api.system('applicationRead', { applicationID })).unify.home)
      .toBe(true)

    await page.goto('/')
    await expect(page).toHaveURL(/\/taq/, { timeout: 20000 })
  })

  test('a home page that cannot be opened leaves the list, with a warning', async ({
    page,
    api,
  }) => {
    test.skip(!applicationID, 'the application was not created')
    const app = await api.system('applicationRead', { applicationID })
    await api.system('applicationUpdate', { ...app, enabled: false })

    await page.goto('/')
    await expect(
      page.getByText(`Your home page application ${NAME} could not be opened`),
    ).toBeVisible({
      timeout: 20000,
    })
    await expect(page).toHaveURL(/\/\?homeUnavailable=/)
  })
})
