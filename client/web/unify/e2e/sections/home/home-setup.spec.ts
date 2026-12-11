import type { Page, Route } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// The first-run setup guide on Home: with an AI provider and outgoing email
// missing and the guide never closed, it opens by itself over the checklist,
// walks the steps the administrator may do, and closing it leaves the
// checklist with a way back in (contract: sections/home/home.intent.md).
// The instance facts and the administrator's own record are answered from the
// real responses with the setup undone, and saves of that record are answered
// without reaching the server, so the run neither depends on nor changes the
// instance.

const json = (route: Route, body: unknown) =>
  route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(body) })

// A response still being read when a test ends is let go, not thrown.
test.afterEach(({ page }) => page.unrouteAll({ behavior: 'ignoreErrors' }))

async function freshSetup(page: Page) {
  const saved: any[] = []

  await page.route(/\/api\/system\/llm-providers\/(\?.*)?$/, route =>
    route.request().method() === 'GET'
      ? json(route, { response: { filter: {}, set: [] } })
      : route.continue(),
  )

  await page.route(/\/api\/system\/settings\/(\?.*)?$/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    const set = Array.isArray(body.response) ? body.response : body.response?.set || []
    const kept = set.filter((s: any) => s.name !== 'smtp.servers')
    await json(route, {
      ...body,
      response: Array.isArray(body.response) ? kept : { ...body.response, set: kept },
    })
  })

  await page.route(/\/api\/system\/users\/\d+$/, async route => {
    const method = route.request().method()
    if (method === 'PATCH') {
      const ops = route.request().postDataJSON()
      saved.push(...ops.map((op: any) => op.path))
      return json(route, { response: {} })
    }
    if (method !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    if (body.response?.meta) delete body.response.meta.onboarding
    await json(route, body)
  })

  return saved
}

test('the setup guide opens for an administrator with essential steps open', async ({ page }) => {
  const saved = await freshSetup(page)

  await page.goto('/?stay=1')

  const firstStep = byTestId(page, 'home-wizard-nav-welcome')
  await expect(firstStep).toBeVisible({ timeout: 30000 })
  for (const key of ['aiProvider', 'email', 'signup', 'team', 'project'])
    await expect(byTestId(page, `home-wizard-nav-${key}`)).toBeVisible()

  // Welcome, then the first open step: its action is the footer's one primary
  // button, waiting for the key, with Skip beside it.
  await byTestId(page, 'home-wizard-next').click()
  await expect(byTestId(page, 'home-wizard-step-aiProvider')).toBeVisible()
  await expect(byTestId(page, 'home-wizard-action')).toHaveText('Connect and continue')
  await expect(byTestId(page, 'home-wizard-action')).toBeDisabled()
  await expect(byTestId(page, 'home-wizard-skip')).toHaveText('Skip for now')
  await expect(byTestId(page, 'home-wizard-step-aiProvider').getByRole('button')).toHaveCount(0)

  // Skip moves on; the email step carries the same fields as Administration ›
  // Email, and its Save is the footer's, in view however long the form.
  await byTestId(page, 'home-wizard-skip').click()
  await expect(byTestId(page, 'home-wizard-step-email')).toBeVisible()
  await expect(byTestId(page, 'home-wizard-action')).toHaveText('Save and continue')
  await expect(byTestId(page, 'home-wizard-action')).toBeDisabled()
  await expect(byTestId(page, 'home-wizard-action')).toBeInViewport()

  // Finishing later records the guide as closed and leaves the checklist.
  await byTestId(page, 'home-wizard-later').click()
  await expect(firstStep).toBeHidden()
  await expect.poll(() => saved).toContain('/meta/onboarding/wizardClosedAt')
  await expect(byTestId(page, 'home-setup-checklist')).toBeVisible()
  await expect(byTestId(page, 'home-setup-step-email')).toBeVisible()

  // Until setup is finished or the checklist hidden, the checklist is the page,
  // under a greeting and a line of welcome.
  await expect(byTestId(page, 'home-setup-lead')).toBeVisible()
  // The instance's logo sits centred over the greeting.
  const logo = await byTestId(page, 'home-logo').boundingBox()
  const greeting = await byTestId(page, 'home-greeting').boundingBox()
  expect(logo && greeting && logo.y + logo.height <= greeting.y).toBe(true)
  expect(Math.abs(logo!.x + logo!.width / 2 - (greeting!.x + greeting!.width / 2))).toBeLessThan(2)
  await expect(byTestId(page, 'home-ask')).toHaveCount(0)
  await expect(byTestId(page, 'home-today')).toHaveCount(0)

  // The checklist opens the guide again, and a step's action opens it there.
  await byTestId(page, 'home-setup-open-guide').click()
  await expect(byTestId(page, 'home-wizard-step-welcome')).toBeVisible()
  await byTestId(page, 'home-wizard-later').click()
  await byTestId(page, 'home-setup-step-email').getByRole('button').click()
  await expect(byTestId(page, 'home-wizard-step-email')).toBeVisible()
  await expect(page).toHaveURL(/\/\?stay=1$/)

  // Hiding the checklist, after confirming, leaves the setup reminder, whose
  // Continue setup brings the checklist back and opens the guide.
  await byTestId(page, 'home-wizard-later').click()
  await byTestId(page, 'home-setup-hide').click()
  await page.getByRole('button', { name: 'Hide the checklist' }).click()
  await expect(byTestId(page, 'home-setup-reminder')).toBeVisible()
  await expect(byTestId(page, 'home-ask')).toBeVisible()
  await expect(byTestId(page, 'home-today')).toBeVisible()
  await byTestId(page, 'home-setup-reminder-continue').click()
  await expect(byTestId(page, 'home-wizard-step-aiProvider')).toBeVisible()
  await byTestId(page, 'home-wizard-later').click()
  await expect(byTestId(page, 'home-setup-checklist')).toBeVisible()
  await expect(byTestId(page, 'home-ask')).toHaveCount(0)

  // Hidden again, the rest of the page is back. The Ask box: two suggestions, and every preset in the menu beside them,
  // the open email step's among them.
  await byTestId(page, 'home-setup-hide').click()
  await page.getByRole('button', { name: 'Hide the checklist' }).click()
  await expect(byTestId(page, 'home-ask-suggestion')).toHaveCount(2)
  await byTestId(page, 'home-ask-more').click()
  await expect(page.getByRole('menuitem', { name: 'Help me set up outgoing email' })).toBeVisible()
  await page.keyboard.press('Escape')

  // Asking opens the Assistant's page on the question, and Back returns; the
  // run itself is refused here, so no model is called and nothing is stored.
  await page.route(/\/api\/system\/agents\/\d+\/exec/, route =>
    route.fulfill({ status: 503, json: { error: { message: 'stubbed' } } }),
  )
  const input = page.locator('#home-ask-input')
  await input.fill('Hello from the home page')
  await input.press('Enter')
  await expect(page).toHaveURL(/\/assistant$/)
  await expect(byTestId(page, 'assistant')).toContainText('Hello from the home page')
  // Back is Home again, mounted afresh: this spec's user reads as new on
  // every load (freshSetup), so what Home shows from here is not asserted.
  await page.goBack()
  await expect(page).toHaveURL(/\/\?stay=1$/)
})
