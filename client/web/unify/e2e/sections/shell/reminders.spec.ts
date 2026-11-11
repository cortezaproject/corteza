import type { Page, Route } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'

// Reminders belong to the shell: on Home, far from compose, a due one drops
// into the toast deck, the profile menu's Reminders entry carries the open
// count and opens the panel, a round check moves one to Done, and a new one
// is written with a quick time (client/web/unify/src/reminders/).

const MINUTE = 6e4
const iso = (ms: number) => new Date(Date.now() + ms).toISOString()

type Reminder = {
  reminderID: string
  assignedTo: string
  resource: string
  remindAt?: string
  dismissedAt?: string
  payload: Record<string, unknown>
}

const json = (body: unknown) => ({
  status: 200,
  contentType: 'application/json',
  body: JSON.stringify({ response: body }),
})

async function serveReminders(page: Page) {
  const held: Reminder[] = [
    {
      reminderID: '9501',
      assignedTo: '1',
      resource: 'system:user:1',
      remindAt: iso(-2 * MINUTE),
      payload: { title: 'Send the Acme renewal quote', notes: 'Use the **3-year** pricing.' },
    },
    {
      reminderID: '9502',
      assignedTo: '1',
      resource: 'system:user:1',
      remindAt: iso(120 * MINUTE),
      payload: { title: 'Review the Q4 risk register' },
    },
  ]
  const created: Record<string, any>[] = []

  await page.route(/\/api\/system\/reminder\/(\?.*)?$/, (route: Route) => {
    if (route.request().method() === 'POST') {
      const body = route.request().postDataJSON()
      created.push(body)
      held.push({ ...body, reminderID: '9503' })
      return route.fulfill(json({ ...body, reminderID: '9503' }))
    }
    return route.fulfill(json({ filter: {}, set: held }))
  })
  await page.route(/\/api\/system\/reminder\/(\d+)\/dismiss$/, (route: Route) => {
    const id = /reminder\/(\d+)\/dismiss/.exec(route.request().url())![1]
    const reminder = held.find(r => r.reminderID === id)!
    reminder.dismissedAt = new Date().toISOString()
    return route.fulfill(json(reminder))
  })
  return { held, created }
}

test('reminders fire, list and get written on Home', async ({ page }) => {
  const { created } = await serveReminders(page)
  await page.goto('/')
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)

  await test.step('a due reminder drops into the deck on Home', async () => {
    const card = page.locator('[data-toast="reminder"]')
    await expect(card).toHaveCount(1)
    await expect(card.locator('[data-toast-title]')).toHaveText('Send the Acme renewal quote')
    await card.locator('[data-toast-close]').click()
    await expect(card).toHaveCount(0)
  })

  const panel = page.locator('.right-sidebar')
  const items = panel.locator(
    '[data-pc-name="tabpanel"][data-p-active="true"] [data-test-id="reminder-item"]',
  )

  await test.step('the profile menu shows Reminders with its open count', async () => {
    await page.locator('[data-test-id="dropdown-profile"]').click()
    const entry = page.locator('[data-pc-section="itemlink"]', { hasText: 'Reminders' })
    await expect(entry.locator('[data-profile-item-badge]')).toHaveText('2')
    await entry.click()
    await expect(items).toHaveCount(2)
    await expect(items.first()).toHaveAttribute('data-reminder-due', 'true')
    await expect(items.first().locator('[data-test-id="reminder-time"]')).toContainText('Due ')
    await expect(page.locator('[data-test-id="reminder-tab-upcoming"]')).toContainText('2')
  })

  await test.step('the round check moves a reminder to Done', async () => {
    await items.first().locator('[data-test-id="reminder-done"]').click()
    await expect(items).toHaveCount(1)
    await expect(items.first().locator('[data-test-id="reminder-title"]')).toHaveText(
      'Review the Q4 risk register',
    )
    await page.locator('[data-test-id="reminder-tab-done"]').click()
    await expect(items).toHaveCount(1)
    await expect(items.first().locator('[data-test-id="reminder-title"]')).toHaveText(
      'Send the Acme renewal quote',
    )
    await page.locator('[data-test-id="reminder-tab-upcoming"]').click()
  })

  await test.step('a new one is written with a quick time, as the person’s own', async () => {
    await panel.locator('[data-test-id="button-add-reminder"]').click()
    await expect(panel.locator('[data-test-id="reminder-form-title"]')).toHaveText('New reminder')
    await panel.locator('[data-test-id="input-title"]').fill('Call Maja back')
    const before = Date.now()
    await panel.locator('[data-test-id="reminder-quick-hour1"]').click()
    await panel.locator('[data-test-id="button-save"]').click()
    await expect.poll(() => created.length).toBe(1)
    expect(created[0].resource).toMatch(/^system:user:\d+$/)
    expect(created[0].payload.title).toBe('Call Maja back')
    const at = new Date(created[0].remindAt).getTime()
    expect(at - before).toBeGreaterThan(55 * MINUTE)
    expect(at - before).toBeLessThan(65 * MINUTE)
  })
})
