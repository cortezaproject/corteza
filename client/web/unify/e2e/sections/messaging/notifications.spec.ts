import type { Locator, Page } from '@playwright/test'
import { closeToastsInTheWay, expect, test } from '../../fixtures'

// A room's row in the list carries two menus: the bell for how loudly the
// room reaches the person, and ⋯ for what else it offers. Muting greys the
// row under a crossed bell and marks the header; a room marked unread shows a dot until it is opened again.
const STAMP = Date.now().toString(36)
const ROOM = `e2e-notify-${STAMP}`
const OTHER = `e2e-notify-other-${STAMP}`

const row = (page: Page, roomID: string) =>
  page.locator(`[data-testid="messaging-room"][data-room-id="${roomID}"]`)
const item = (page: Page, key: string) =>
  page.locator(`[data-testid="messaging-room-menu"] [data-menu-item="${key}"]`)

// Picks `key` from the menu `trigger` opens. The room list redraws its rows
// as rooms and messages arrive, which closes a menu that is open, so it is
// opened again until the pick lands.
const pick = (page: Page, trigger: Locator, key: string) =>
  expect(async () => {
    if (!(await item(page, key).isVisible())) await trigger.click({ timeout: 2000 })
    await item(page, key).click({ timeout: 2000 })
  }).toPass({ timeout: 20000 })

test.describe.serial('messaging room menus', () => {
  let roomID: string
  let otherID: string
  let meID: string

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    meID = room.members?.find((m: any) => m.role === 'owner')?.userID
    await api.system('chatMessageCreate', { roomID, body: '<p>hello</p>' })
    otherID = (await api.system('chatRoomCreate', { kind: 'room', name: OTHER })).roomID
  })

  test.afterAll(async ({ api }) => {
    // the last person out takes the room with them
    for (const id of [roomID, otherID]) {
      if (id && meID)
        await api.system('chatMemberRemove', { roomID: id, userID: meID }).catch(() => {})
    }
  })

  test('the bell mutes and unmutes the room', async ({ page }) => {
    await page.goto(`/messaging/${roomID}`)
    await expect(row(page, roomID)).toBeVisible()
    await expect(row(page, roomID).locator('[data-testid="messaging-room-muted"]')).toHaveCount(0)

    // the open room's buttons wait for the pointer, as any row's do
    await expect(row(page, roomID).locator('[data-testid="messaging-room-bell"]')).toBeHidden()
    await row(page, roomID).hover()
    await pick(
      page,
      row(page, roomID).locator('[data-testid="messaging-room-bell"]'),
      'notify-muted',
    )
    await expect(row(page, roomID).locator('[data-testid="messaging-room-muted"]')).toBeVisible()
    await expect(page.locator('[data-testid="messaging-muted"]')).toBeVisible()

    // kept by the server, not only on this screen
    await page.reload()
    const muted = row(page, roomID).locator('[data-testid="messaging-room-muted"]')
    await expect(muted).toBeVisible()

    // the details say the same, and stay a second way to it
    await page.locator('[data-testid="messaging-details"]').click()
    await expect(page.locator('[data-testid="messaging-room-notify-level"]')).toHaveText('Muted')

    await pick(page, muted, 'notify-mentions')
    await expect(row(page, roomID).locator('[data-testid="messaging-room-muted"]')).toHaveCount(0)
    await expect(page.locator('[data-testid="messaging-muted"]')).toHaveCount(0)
  })

  test('⋯ marks the room unread until it is opened again', async ({ page }) => {
    await page.goto(`/messaging/${otherID}`)
    await expect(row(page, roomID)).toBeVisible()

    await row(page, roomID).hover()
    await pick(
      page,
      row(page, roomID).locator('[data-testid="messaging-room-options"]'),
      'mark-unread',
    )
    await page.locator('[data-testid="messaging-room-title"]', { hasText: OTHER }).hover()
    await expect(
      row(page, roomID).locator('[data-testid="messaging-room-marked-unread"]'),
    ).toBeVisible()

    // Invite, for an owner, leads to the room's people
    await row(page, roomID).hover()
    await pick(page, row(page, roomID).locator('[data-testid="messaging-room-options"]'), 'invite')
    await expect(page.locator('[data-testid="messaging-room-panel"]')).toHaveAttribute(
      'data-page',
      'people',
    )
    await expect(page.locator('[data-testid="messaging-room-add"]')).toBeVisible()

    // opening it read it
    await page.locator('[data-testid="messaging-room-title"]', { hasText: OTHER }).click()
    await row(page, roomID).click()
    await page.locator('[data-testid="messaging-room-title"]', { hasText: OTHER }).click()
    await expect(
      row(page, roomID).locator('[data-testid="messaging-room-marked-unread"]'),
    ).toHaveCount(0)
  })
})
