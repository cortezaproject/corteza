import type { Locator, Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// A private conversation's ⋯ closes it: the row leaves the list, a toast says
// how it comes back, and a message in it brings it back without a reload.
const STAMP = Date.now().toString(36)
const BO = { name: `Bo close ${STAMP}`, email: `e2e-close-${STAMP}@local.dev` }

const row = (page: Page, roomID: string) =>
  page.locator(`[data-testid="messaging-room"][data-room-id="${roomID}"]`)
const item = (page: Page, key: string) =>
  page.locator(`[data-testid="messaging-room-menu"] [data-menu-item="${key}"]`)

// Picks `key` from the menu `trigger` opens, opening it again when the list
// redraws under it.
const pick = (page: Page, trigger: Locator, key: string) =>
  expect(async () => {
    if (!(await item(page, key).isVisible())) await trigger.click({ timeout: 2000 })
    await item(page, key).click({ timeout: 2000 })
  }).toPass({ timeout: 20000 })

test.describe.serial('closing a private conversation', () => {
  let roomID: string
  let boID: string

  // no closeToastsInTheWay: the toast closing leaves is what is checked
  test.beforeAll(async ({ api }) => {
    boID = (await api.system('userCreate', { ...BO, userGroupID: '0' })).userID
    const dm = await api.system('chatRoomCreate', { kind: 'direct', userID: [boID] })
    roomID = dm.roomID
    await api.system('chatMessageCreate', { roomID, body: '<p>hello Bo</p>' })
  })

  test.afterAll(async ({ api }) => {
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('⋯ closes it until someone writes in it', async ({ page, api }) => {
    await page.goto(`/messaging/${roomID}`)
    await expect(row(page, roomID)).toBeVisible()

    await row(page, roomID).hover()
    await expect(async () => {
      if (!(await item(page, 'close').isVisible()))
        await row(page, roomID)
          .locator('[data-testid="messaging-room-options"]')
          .click({ timeout: 2000 })
      await expect(item(page, 'leave')).toHaveCount(0)
      await expect(item(page, 'close')).toBeVisible({ timeout: 2000 })
    }).toPass({ timeout: 20000 })
    await pick(page, row(page, roomID).locator('[data-testid="messaging-room-options"]'), 'close')

    await expect(row(page, roomID)).toHaveCount(0)
    const toast = page.locator('[data-toast="success"]', { hasText: 'Conversation closed' })
    await expect(toast).toBeVisible()
    await expect(toast).toContainText('when someone writes in it')
    await expect(page).toHaveURL(/\/messaging\/?$/)

    // kept by the server, not only on this screen
    await page.reload()
    await expect(page.locator('[data-testid="messaging-room"]').first()).toBeVisible()
    await expect(row(page, roomID)).toHaveCount(0)

    // a message brings it back, live
    await api.system('chatMessageCreate', { roomID, body: '<p>back again</p>' })
    await expect(row(page, roomID)).toBeVisible()
  })
})
