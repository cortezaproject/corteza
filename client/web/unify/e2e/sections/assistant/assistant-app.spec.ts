import type { Page } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'

// The Assistant is an application: its page at /assistant, the topbar's
// drawer and Home's Ask exist only while it opens for the person
// (contract: sections/assistant/assistant.intent.md, sections/home/home.intent.md).

const isAssistant = (a: any) =>
  String(a?.unify?.url || '').replace(/^\/+|\/+$/g, '') === 'assistant'

// The application list as the server sends it, with the Assistant changed.
const assistantAs = (page: Page, change: (a: any) => any) =>
  page.route(/\/api\/system\/application\/(\?.*)?$/, async route => {
    const res = await route.fetch()
    const body = await res.json()
    body.response.set = (body.response.set || []).map((a: any) => (isAssistant(a) ? change(a) : a))
    await route.fulfill({ response: res, json: body })
  })

// The person reads as having closed the setup guide, so it does not open over Home.
const setupClosed = (page: Page) =>
  page.route(/\/api\/system\/users\/\d+$/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    const at = new Date().toISOString()
    if (body.response?.meta)
      body.response.meta.onboarding = {
        wizardClosedAt: at,
        welcomeDismissedAt: at,
        checklistHiddenAt: at,
      }
    await route.fulfill({ response: res, json: body })
  })

// No question reaches a model: a run is refused before it starts.
const noRuns = (page: Page) =>
  page.route(/\/api\/system\/agents\/[^/]+\/exec(-stream)?$/, route => route.abort())

const drawerButton = (page: Page) => page.locator('header button:has(.pi-sparkles)')

test('Ask on Home opens the Assistant page with the question', async ({ page }) => {
  await setupClosed(page)
  await noRuns(page)
  await page.goto('/?stay=1')

  const ask = page.locator('#home-ask-input')
  await expect(ask).toBeVisible({ timeout: 20000 })
  await ask.fill('Which of my requests are late?')
  await ask.press('Enter')

  await expect(page).toHaveURL(/\/assistant$/, { timeout: 20000 })
  await expect(page.locator('[data-test-id="assistant"]')).toContainText(
    'Which of my requests are late?',
    { timeout: 20000 },
  )
  // The list is the sidebar's, and the page has no drawer of its own.
  await expect(page.locator('[data-test-id="assistant-list"]')).toBeVisible()
  await expect(page.locator('[data-testid="agent-list-toggle"]')).toHaveCount(0)
  await expect(drawerButton(page)).toHaveCount(0)

  // Each conversation is one line; its whole name shows on a held hover.
  const row = page
    .locator('[data-test-id="assistant-list"] [data-testid="agent-list-item"]')
    .filter({ hasText: 'Which of my requests are late?' })
  await row.hover()
  await expect(page.locator('.p-tooltip')).toContainText('Which of my requests are late?')

  // The drawer is back on any other screen.
  await page.goto('/agentic/')
  await expect(drawerButton(page)).toBeVisible({ timeout: 20000 })
})

test('the old in-page conversation link opens the Assistant page', async ({ page }) => {
  await page.goto('/?chat=1')
  await expect(page).toHaveURL(/\/assistant$/, { timeout: 20000 })
  await expect(page.locator('[data-test-id="assistant"]')).toBeVisible()
})

test('switched off, the Assistant takes its chat everywhere with it', async ({ page }) => {
  await setupClosed(page)
  await assistantAs(page, a => ({ ...a, enabled: false }))

  await page.goto('/?stay=1')
  await expect(page.locator('[data-test-id="home-today"]')).toBeVisible({ timeout: 20000 })
  await expect(page.locator('[data-test-id="home-ask"]')).toHaveCount(0)
  await expect(page.locator('[data-test-id="home-recent"]')).toHaveCount(0)
  await expect(page.locator('[data-test-id="home-now-draft"]')).toHaveCount(0)

  await page.goto('/agentic/')
  await appReady(page)
  await expect(page.locator('header').first()).toBeVisible({ timeout: 20000 })
  await expect(drawerButton(page)).toHaveCount(0)

  await page.goto('/assistant')
  await expect(page.locator('[data-test-id="assistant"]')).toHaveCount(0)
  await expect(page.getByText(/disabled/i).first()).toBeVisible({ timeout: 20000 })
})

test('without access, the Assistant is refused and its chat is gone', async ({ page }) => {
  await setupClosed(page)
  await assistantAs(page, a => ({ ...a, canAccessApplication: false }))

  await page.goto('/assistant')
  await expect(page).toHaveURL(/\/\?denied=assistant$/, { timeout: 20000 })
  await expect(page.locator('[data-test-id="home-ask"]')).toHaveCount(0)
  await expect(drawerButton(page)).toHaveCount(0)
})

test('without the Assistant, Home offers the search in its place', async ({ page }) => {
  await setupClosed(page)
  await assistantAs(page, a => ({ ...a, enabled: false }))
  await page.route(/\/api\/system\/settings\/current(\?.*)?$/, async route => {
    const res = await route.fetch()
    const body = await res.json()
    const settings = body.response || {}
    settings.ui = {
      ...(settings.ui || {}),
      topbar: { ...(settings.ui?.topbar || {}), showSearch: true },
    }
    await route.fulfill({ response: res, json: body })
  })

  await page.goto('/?stay=1')
  const box = page.locator('[data-test-id="home-search"]')
  await expect(box).toBeVisible({ timeout: 20000 })
  await box.click()
  await expect(page.locator('.p-dialog, [role="dialog"]').first()).toBeVisible()
})

test('set as Home, the Assistant opens on entry', async ({ page }) => {
  await assistantAs(page, a => ({ ...a, unify: { ...a.unify, home: true } }))
  await page.route(/\/api\/system\/users\/\d+$/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    if (body.response?.meta) body.response.meta.homeApplicationID = '0'
    await route.fulfill({ response: res, json: body })
  })

  await page.goto('/')
  // The application's own url, `assistant/`.
  await expect(page).toHaveURL(/\/assistant\/?$/, { timeout: 20000 })
  await expect(page.locator('[data-test-id="assistant"]')).toBeVisible()
})
