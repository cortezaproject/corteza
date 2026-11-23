import type { Page } from '@playwright/test'
import { closeToastsInTheWay, expect, test } from '../../fixtures'

// A person's own notification choice for a room: muting it from its details
// greys it in the list under a crossed bell and marks its header, and the
// list's right-click menu takes the mute back.
const STAMP = Date.now().toString(36)
const ROOM = `e2e-notify-${STAMP}`

const row = (page: Page, roomID: string) =>
  page.locator(`[data-testid="messaging-room"][data-room-id="${roomID}"]`)

test.describe.serial('messaging room notifications', () => {
  let roomID: string
  let meID: string

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    meID = room.members?.find((m: any) => m.role === 'owner')?.userID
  })

  test.afterAll(async ({ api }) => {
    // the last person out takes the room with them
    if (roomID && meID)
      await api.system('chatMemberRemove', { roomID, userID: meID }).catch(() => {})
  })

  test('muting from the details marks the room, and the list unmutes it', async ({ page }) => {
    await page.goto(`/messaging/${roomID}`)
    await expect(row(page, roomID)).toBeVisible()
    await expect(row(page, roomID).locator('[data-testid="messaging-room-muted"]')).toHaveCount(0)

    await page.locator('[data-testid="messaging-details"]').click()
    const level = page.locator('[data-testid="messaging-room-notify-level"]')
    await expect(level).toHaveText('Mentions and replies')
    await page.locator('[data-testid="messaging-room-row-notifications"]').click()
    await page.locator('[data-testid="messaging-room-notifications"] [data-choice="muted"]').click()

    await expect(row(page, roomID).locator('[data-testid="messaging-room-muted"]')).toBeVisible()
    await expect(page.locator('[data-testid="messaging-muted"]')).toBeVisible()

    // kept by the server, not only on this screen
    await page.reload()
    await expect(row(page, roomID).locator('[data-testid="messaging-room-muted"]')).toBeVisible()

    await row(page, roomID).click({ button: 'right' })
    await page.getByRole('menuitem', { name: 'Unmute' }).click()
    await expect(row(page, roomID).locator('[data-testid="messaging-room-muted"]')).toHaveCount(0)
    await expect(page.locator('[data-testid="messaging-muted"]')).toHaveCount(0)
  })
})
