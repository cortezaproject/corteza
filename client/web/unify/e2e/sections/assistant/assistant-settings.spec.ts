import type { Page } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'

// Where an agent is offered (its offer's notIn), what Home's Ask and the
// Assistant start with, whether people pick another, and the instance's
// switch (contract: sections/assistant/assistant.intent.md). The settings and
// the extra agents are served to this page only; nothing instance-wide is
// written.

const GUIDE = '900000000000000001'
const HOME_HELPER = '900000000000000002'

const fakeAgent = (agentID: string, handle: string, short: string, offer: any) => ({
  agentID,
  handle,
  status: 'active',
  canRunAgent: true,
  meta: { short, offer },
})

// The agent list as the server sends it, with a Guide offered in both places
// and a home helper offered on Home only.
const withAgents = (page: Page) =>
  page.route(/\/api\/system\/agents\/(\?.*)?$/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    body.response.set = [
      ...(body.response.set || []),
      fakeAgent(GUIDE, 'e2e_guide', 'E2E guide', { everyone: true }),
      fakeAgent(HOME_HELPER, 'e2e_home_helper', 'E2E home helper', {
        everyone: true,
        notIn: ['assistant'],
      }),
    ]
    await route.fulfill({ response: res, json: body })
  })

// The instance's assistant settings as this page reads them.
const assistantSettings = (page: Page, assistant: any) =>
  page.route(/\/api\/system\/settings\/current(\?.*)?$/, async route => {
    const res = await route.fetch()
    const body = await res.json()
    body.response.assistant = { disabled: false, home: {}, chat: {}, ...assistant }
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

// No question reaches a model; the agent each run was asked of is kept.
const runsOn = (page: Page) => {
  const asked: string[] = []
  page.route(/\/api\/system\/agents\/([^/]+)\/exec(-stream)?$/, route => {
    asked.push(
      route
        .request()
        .url()
        .match(/agents\/([^/]+)\/exec/)![1],
    )
    return route.abort()
  })
  return asked
}

const drawerButton = (page: Page) => page.locator('header button:has(.pi-sparkles)')
const chip = (page: Page) => page.locator('[data-test-id="home-ask-agent"]')

async function askOnHome(page: Page, question: string) {
  const ask = page.locator('#home-ask-input')
  await ask.fill(question)
  await ask.press('Enter')
  await expect(page).toHaveURL(/\/assistant$/, { timeout: 20000 })
}

test('an agent offered on Home only is picked beside Ask, and New chat leaves it out', async ({
  page,
}) => {
  await setupClosed(page)
  await withAgents(page)
  await assistantSettings(page, {})
  const asked = runsOn(page)

  await page.goto('/?stay=1')
  await expect(chip(page)).toContainText('@Human Assistant', { timeout: 20000 })
  // The menu redraws when the agent list is read again on boot; the pick is
  // made again until it lands.
  const menu = page.locator('[data-test-id="home-ask-agent-menu"]')
  await expect(async () => {
    await page.keyboard.press('Escape')
    await chip(page).click()
    await expect(menu).toContainText('E2E guide', { timeout: 2000 })
    await menu.getByText('E2E home helper').click({ timeout: 2000 })
    await expect(chip(page)).toContainText('E2E home helper', { timeout: 2000 })
  }).toPass({ timeout: 20000 })

  await askOnHome(page, 'What is on today?')
  await expect.poll(() => asked).toContain(HOME_HELPER)

  // New chat offers the agents offered in the Assistant, the one it starts
  // with first and marked.
  await page.locator('[data-test-id="assistant-list"] [data-testid="agent-list-new"]').click()
  const agents = page.locator('[data-testid="agent-list-agent-menu"]')
  await expect(agents).toContainText('E2E guide')
  await expect(agents).not.toContainText('E2E home helper')
  await expect(agents.locator('li').first()).toContainText('@Human Assistant')
  await expect(
    agents.locator('li').first().locator('[data-testid="agent-list-agent-default"]'),
  ).toBeVisible()
})

test("each place starts with the instance's agent; with picking off there is no choice", async ({
  page,
}) => {
  await setupClosed(page)
  await withAgents(page)
  await assistantSettings(page, {
    home: { agentID: GUIDE, pickDisabled: true },
    chat: { agentID: GUIDE, pickDisabled: true },
  })
  const asked = runsOn(page)

  await page.goto('/?stay=1')
  await expect(page.locator('#home-ask-input')).toBeVisible({ timeout: 20000 })
  await expect(chip(page)).toHaveCount(0)
  await askOnHome(page, 'Where do I start?')
  await expect.poll(() => asked).toContain(GUIDE)

  // New chat goes straight to the agent the Assistant starts with.
  await page.locator('[data-test-id="assistant-list"] [data-testid="agent-list-new"]').click()
  await expect(page.locator('[data-testid="agent-list-agent-menu"]')).toBeHidden()
  await expect(page.locator('#topbar-title')).toContainText('E2E guide')
})

test('with picking on, Home starts with the chosen agent and still offers the others', async ({
  page,
}) => {
  await setupClosed(page)
  await withAgents(page)
  await assistantSettings(page, { home: { agentID: HOME_HELPER } })

  await page.goto('/?stay=1')
  await expect(chip(page)).toContainText('E2E home helper', { timeout: 20000 })
  await chip(page).click()
  await expect(page.locator('[data-test-id="home-ask-agent-menu"]')).toContainText(
    '@Human Assistant',
  )
})

test('switched off, the assistant leaves Home, the top bar and its page', async ({ page }) => {
  await setupClosed(page)
  await assistantSettings(page, { disabled: true })

  await page.goto('/?stay=1')
  await expect(page.locator('[data-test-id="home-today"]')).toBeVisible({ timeout: 20000 })
  await expect(page.locator('[data-test-id="home-ask"]')).toHaveCount(0)

  await page.goto('/agentic/')
  await appReady(page)
  await expect(page.locator('header').first()).toBeVisible({ timeout: 20000 })
  await expect(drawerButton(page)).toHaveCount(0)

  await page.goto('/assistant')
  await expect(page).toHaveURL(/\/\?denied=assistant$/, { timeout: 20000 })
})

test('Admin › Assistant sits under LLM providers and lists each place its own agents', async ({
  page,
}) => {
  await withAgents(page)
  await page.goto('/admin/system/assistant')
  await expect(page.locator('[data-testid="admin-assistant"]')).toBeVisible({ timeout: 20000 })

  const ai = page.locator(
    '[data-grouped-nav] [data-nav-item="llmProviders"], [data-grouped-nav] [data-nav-item="assistant"], [data-grouped-nav] [data-nav-item="mcpHistory"]',
  )
  await expect(ai).toHaveText([/LLM providers/, /Assistant/, /MCP History/])

  await page.locator('[data-testid="admin-assistant-home-agent"]').click()
  const options = page.locator('.p-select-overlay [role="option"]')
  await expect(options).toContainText(['E2E home helper'])
  await page.keyboard.press('Escape')

  await expect(page.locator('.p-select-overlay')).toHaveCount(0)
  await page.locator('[data-testid="admin-assistant-chat-agent"]').click()
  await expect(page.locator('.p-select-overlay')).toContainText('E2E guide')
  await expect(page.locator('.p-select-overlay')).not.toContainText('E2E home helper')
  await page.keyboard.press('Escape')

  // Opened, it has nothing to save.
  await expect(page.locator('[data-testid="admin-assistant-save"]')).toBeDisabled()
})
