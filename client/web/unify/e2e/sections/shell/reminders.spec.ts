import type { Page, Route } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'

// Reminders belong to the shell: on Home, far from compose, a due one drops
// into the toast deck, the profile menu's Reminders entry carries the open
// count and opens the panel, a round check moves one to Done, and a new one
// is written with a quick time; Snooze on the card and in the panel's menu
// says when the reminder comes back (client/web/unify/src/reminders/).

// The reminder popups are what this spec checks.
test.use({ closeReminders: false })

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
  const snoozed: { id: string; remindAt: string }[] = []
  await page.route(/\/api\/system\/reminder\/(\d+)\/snooze$/, (route: Route) => {
    const id = /reminder\/(\d+)\/snooze/.exec(route.request().url())![1]
    const { remindAt } = route.request().postDataJSON()
    snoozed.push({ id, remindAt })
    const reminder = held.find(r => r.reminderID === id)!
    reminder.remindAt = remindAt
    return route.fulfill(json(reminder))
  })
  return { held, created, snoozed }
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

test('reminders snooze from the deck and from the panel', async ({ page }) => {
  const { snoozed } = await serveReminders(page)
  await page.goto('/')
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)

  const card = page.locator('[data-toast="reminder"]')
  const said = page.locator('[data-toast="success"]')
  const minutesOf = (at: string) => Math.round((new Date(at).getTime() - Date.now()) / MINUTE)

  await test.step('the card snoozes for 15 minutes, its other times above the deck', async () => {
    await expect(card).toHaveCount(1)
    await expect(card.locator('[data-test-id="reminder-snooze"]')).toHaveText('Snooze 15 min')
    // The ▾ stands as tall as Done beside it.
    const heights = await Promise.all(
      ['reminder-toast-done', 'reminder-snooze-more'].map(id =>
        card.locator(`[data-test-id="${id}"]`).evaluate(el => el.getBoundingClientRect().height),
      ),
    )
    expect(Math.abs(heights[0] - heights[1])).toBeLessThan(1)
    await card.locator('[data-test-id="reminder-snooze-more"]').click()
    const hour = page.locator('[data-test-id="reminder-snooze-hour1"]')
    await expect(hour).toBeVisible()
    // The menu sits on the body, stacked above the deck.
    const layers = await hour.evaluate(el => {
      const z = (node: Element | null) => Number(node && getComputedStyle(node).zIndex)
      return {
        menu: z(el.closest('[data-pc-name="menu"]')),
        deck: z(document.querySelector('[data-toast-stack]')),
      }
    })
    expect(layers.menu).toBeGreaterThan(layers.deck)
    await page.keyboard.press('Escape')

    await card.locator('[data-test-id="reminder-snooze"]').click()
    await expect.poll(() => snoozed.length).toBe(1)
    expect(snoozed[0].id).toBe('9501')
    expect(minutesOf(snoozed[0].remindAt)).toBeGreaterThanOrEqual(14)
    expect(minutesOf(snoozed[0].remindAt)).toBeLessThanOrEqual(15)
    await expect(card).toHaveCount(0)
    await expect(said.locator('[data-toast-title]')).toContainText('Snoozed until ')
    await expect(said).toContainText('Send the Acme renewal quote')
  })

  await test.step('an open reminder snoozes from its menu in the panel', async () => {
    await page.locator('[data-test-id="dropdown-profile"]').click()
    await page.locator('[data-pc-section="itemlink"]', { hasText: 'Reminders' }).click()
    const items = page.locator(
      '.right-sidebar [data-pc-name="tabpanel"][data-p-active="true"] [data-test-id="reminder-item"]',
    )
    await expect(items).toHaveCount(2)
    await items.first().hover()
    await items.first().locator('[data-test-id="reminder-menu"]').click()
    await expect(page.locator('[data-test-id^="reminder-menu-snooze-"]')).toHaveCount(4)
    await page.locator('[data-test-id="reminder-menu-snooze-day1"]').click()
    await expect.poll(() => snoozed.length).toBe(2)
    expect(minutesOf(snoozed[1].remindAt)).toBeGreaterThanOrEqual(24 * 60 - 1)
    await expect(items.first().locator('[data-test-id="reminder-title"]')).toHaveText(
      'Review the Q4 risk register',
    )
  })
})
