import type { Page } from '@playwright/test'
import { appReady, byTestId, clientsOn, expect, test } from '../../fixtures'

// The bell's drawer: a row per thing a notification is about, in its source's
// icon, with how long ago it came, under the day it came; the Source filter
// in its popover with a chip and Reset beneath
// (lib/vue/src/components/notifications/).

const openHome = async (page: Page) => {
  await page.goto('/')
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)
}

const me = (page: Page) =>
  page.evaluate(
    () =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$Auth.user.userID,
  )

test('rows wear their source, fold repeats and filter by source', async ({ page }) => {
  await openHome(page)
  const { system } = clientsOn(page)
  const recipient = await me(page)
  const run = Date.now()
  const mention = `Drawer mention ${run}`
  const request = `Drawer request ${run}`

  const create = (title: string, source: string, link = '') =>
    system('notificationCreate', {
      kind: 'simple',
      source,
      recipient,
      config: { simple: { title, description: 'Sent by the drawer spec', link } },
    }) as Promise<{ notificationID: string }>

  const created = [
    await create(request, 'request', `/desk/incidents?panel=${run}`),
    await create(request, 'request', `/desk/incidents?panel=${run}`),
    await create(mention, 'mention'),
  ]

  try {
    await page.getByTestId('notification-bell').click()
    const drawer = page.locator('.right-sidebar')
    const row = (title: string) =>
      drawer.locator('[data-notification-row]', {
        has: page.locator('[data-notification-title]', { hasText: title }),
      })

    // A mention wears the @, came just now, and sits under Today.
    await expect(row(mention)).toHaveAttribute('data-source', 'mention')
    await expect(row(mention).locator('[data-notification-icon] .pi-at')).toBeVisible()
    await expect(row(mention).locator('[data-notification-when]')).toHaveText(
      /^(Now|1 minute ago)$/,
    )
    await expect(row(mention).locator('[data-notification-meta]')).toHaveText('Mention')
    await expect(row(mention)).toHaveAttribute('data-unread', 'true')
    await expect(
      drawer.locator('[data-notification-day="today"]').locator('[data-notification-row]', {
        hasText: mention,
      }),
    ).toHaveCount(1)

    // Two about one request are one row, counted.
    await expect(row(request)).toHaveCount(1)
    await expect(row(request).locator('[data-notification-count]')).toHaveText('×2')
    await expect(row(request).locator('[data-notification-icon] .pi-ticket')).toBeVisible()

    // The Source filter leaves only mentions, its chip says so, Reset brings all back.
    await byTestId(page, 'notifications-filter').click()
    await byTestId(page, 'notifications-filter-panel').getByText('Mention', { exact: true }).click()
    await page.keyboard.press('Escape')
    await expect(byTestId(page, 'notifications-chip-source')).toContainText('Mention')
    await expect(row(mention)).toBeVisible()
    await expect(row(request)).toHaveCount(0)
    await byTestId(page, 'notifications-reset').click()
    await expect(row(request)).toBeVisible()

    // Opening the row's menu offers both notifications at once.
    await row(request).hover()
    await row(request).locator('[data-test-id="notification-menu"]').click()
    await expect(page.getByRole('menuitem', { name: 'Mark all 2 as read' })).toBeVisible()
    await page.getByRole('menuitem', { name: 'Mark all 2 as read' }).click()
    await expect(row(request)).not.toHaveAttribute('data-unread', 'true')
  } finally {
    for (const n of created) {
      await system('notificationDelete', { notificationID: n.notificationID }).catch(() => {})
    }
  }
})

test('an arriving notification’s toast wears its source', async ({ page }) => {
  await page.route(/\/api\/system\/reminder\/(\?.*)?$/, route =>
    route.fulfill({ json: { response: { filter: {}, set: [] } } }),
  )
  await openHome(page)
  const { system } = clientsOn(page)
  const title = `Toast source ${Date.now()}`
  const created: any = await system('notificationCreate', {
    kind: 'simple',
    source: 'automation',
    recipient: await me(page),
    config: { simple: { title, description: 'Sent by the drawer spec' } },
  })

  try {
    const card = page.locator('[data-toast="notification"]', { hasText: title })
    await expect(card).toBeVisible({ timeout: 15_000 })
    await expect(card.locator('.pi-sitemap')).toBeVisible()
  } finally {
    await system('notificationDelete', { notificationID: created.notificationID })
  }
})
