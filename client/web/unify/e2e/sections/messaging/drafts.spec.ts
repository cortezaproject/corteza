import type { Page } from '@playwright/test'
import { appReady, closeToastsInTheWay, expect, test } from '../../fixtures'

// Drafts: what is typed in one room and not sent stays with that room. The
// next room opens with an empty box, the first gets its text back, a reload
// keeps it, and sending lets it go.
const STAMP = Date.now().toString(36)
const FIRST = `e2e-drafts-a-${STAMP}`
const SECOND = `e2e-drafts-b-${STAMP}`
const DRAFT = `half a thought ${STAMP}`

const box = (page: Page) =>
  page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
const roomRow = (page: Page, name: string) =>
  page.locator('[data-testid="messaging-room"]', { hasText: name })

test.describe.serial('messaging drafts', () => {
  const rooms: string[] = []

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    for (const name of [FIRST, SECOND]) {
      const room = await api.system('chatRoomCreate', { kind: 'room', name })
      rooms.push(room.roomID)
    }
  })

  test.afterAll(async ({ api }) => {
    for (const roomID of rooms) {
      const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
      const owner = room?.members?.find((m: any) => m.role === 'owner')
      if (owner)
        await api.system('chatMemberRemove', { roomID, userID: owner.userID }).catch(() => {})
    }
  })

  test('a draft stays with its room, through a reload, until it is sent', async ({ page }) => {
    await page.goto(`/messaging/${rooms[0]}`)
    await appReady(page)
    await expect(box(page)).toBeEnabled()
    await box(page).fill(DRAFT)

    await roomRow(page, SECOND).click()
    await expect(page).toHaveURL(new RegExp(`/messaging/${rooms[1]}$`))
    await expect(box(page)).toBeEnabled()
    await expect(box(page)).toHaveText('')

    await roomRow(page, FIRST).click()
    await expect(box(page)).toHaveText(DRAFT)

    await page.reload()
    await appReady(page)
    await expect(box(page)).toHaveText(DRAFT)

    await box(page).press('Enter')
    await expect(
      page.locator('[data-testid="messaging-message"]', { hasText: DRAFT }),
    ).toBeVisible()
    await expect(box(page)).toHaveText('')
    await page.reload()
    await appReady(page)
    await expect(box(page)).toBeEnabled()
    await expect(box(page)).toHaveText('')
  })
})
