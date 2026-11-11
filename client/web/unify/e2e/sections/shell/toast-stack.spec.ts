import type { Page } from '@playwright/test'
import { appReady, clientsOn, expect, test } from '../../fixtures'

// Toasts, workflow prompts, arriving notifications and due reminders share one
// deck of cards over the top bar: the newest in front, a repeat counted on one card, a
// prompt ahead of messages, the deck fanned out while hovered
// (lib/vue/src/components/toast/CToastStack.vue).

const openHome = async (page: Page) => {
  // The person's own due reminders would join the deck; this spec counts cards.
  await page.route(/\/api\/system\/reminder\/(\?.*)?$/, route =>
    route.fulfill({ json: { response: { filter: {}, set: [] } } }),
  )
  await page.goto('/')
  await expect(page.getByTestId('app-topbar')).toBeVisible({ timeout: 30_000 })
  await appReady(page)
}

const toast = (page: Page, kind: string, message: string) =>
  page.evaluate(
    ({ kind, message }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$toast[kind](
        message,
      ),
    { kind, message },
  )

test('toasts stack as one deck at top centre and fan out on hover', async ({ page }) => {
  await openHome(page)
  const stack = page.locator('[data-toast-stack]')

  await toast(page, 'toastInfo', 'Export started')
  await toast(page, 'toastDanger', 'Could not save the record')
  await toast(page, 'toastSuccess', 'Record saved')
  await toast(page, 'toastSuccess', 'Record saved')

  await test.step('a repeat is one card with its count', async () => {
    await expect(page.locator('[data-toast]')).toHaveCount(3)
    await expect(page.locator('[data-toast="success"] [data-toast-count]')).toHaveText('×2')
  })

  await test.step('the deck sits centred 8px from the top, over the top bar', async () => {
    const box = (await stack.boundingBox())!
    const width = page.viewportSize()!.width
    expect(Math.abs(box.x + box.width / 2 - width / 2)).toBeLessThan(2)
    expect(Math.abs(box.y - 8)).toBeLessThanOrEqual(1)
  })

  const cardTops = () =>
    page
      .locator('[data-toast-slot]')
      .evaluateAll(els => els.map(el => el.getBoundingClientRect().top))

  await test.step('folded, the cards lie on top of each other', async () => {
    await expect(stack).not.toHaveAttribute('data-expanded')
    const [front, second] = await cardTops()
    expect(second - front).toBeLessThan(20)
  })

  await test.step('hovered, they fan out into a list', async () => {
    await page.locator('[data-toast]').first().hover()
    await expect(stack).toHaveAttribute('data-expanded', 'true')
    await expect
      .poll(async () => {
        const [front, second] = await cardTops()
        return second - front
      })
      .toBeGreaterThan(40)
  })

  await test.step('a closed card leaves the deck', async () => {
    await page.locator('[data-toast="success"] [data-toast-close]').click()
    await expect(page.locator('[data-toast]')).toHaveCount(2)
  })
})

test('a workflow prompt is a card ahead of the messages', async ({ page }) => {
  await openHome(page)
  await toast(page, 'toastSuccess', 'Record saved')
  await page.evaluate(() => {
    const app = (document.querySelector('#app') as any).__vue_app__
    const v = (value: string) => ({ '@value': value, '@type': 'String' })
    app.config.globalProperties.$pinia._s.get('wfPrompts').newPrompt(
      {
        ref: 'alert',
        sessionID: '1',
        stateID: '2',
        payload: { title: v('Approve the discount?'), message: v('Quote approval asks you.') },
      },
      'unify',
    )
  })

  const first = page.locator('[data-toast]').first()
  await expect(first).toHaveAttribute('data-toast-prompt', '')
  await expect(first).toHaveAttribute('data-toast', 'info')
  await expect(first.locator('[data-toast-title]')).toHaveText('Approve the discount?')
  await expect(first).toContainText('Quote approval asks you.')
  await expect(first.getByRole('button', { name: 'Ok' })).toBeVisible()
})

test('an arriving notification pops with Open, which opens it', async ({ page }) => {
  await openHome(page)
  const { system } = clientsOn(page)
  const recipient = await page.evaluate(
    () =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$Auth.user.userID,
  )
  const title = `Toast check ${Date.now()}`

  const created: any = await system('notificationCreate', {
    kind: 'simple',
    recipient,
    config: { simple: { title, description: 'Sent by the toast stack spec' } },
  })

  const card = page.locator('[data-toast="notification"]', { hasText: title })
  await expect(card).toBeVisible({ timeout: 15_000 })
  await card.locator('[data-toast-action]').click()

  await expect(card).toHaveCount(0)
  await expect(page.getByText(title).first()).toBeVisible()

  await system('notificationDelete', { notificationID: created.notificationID })
})
