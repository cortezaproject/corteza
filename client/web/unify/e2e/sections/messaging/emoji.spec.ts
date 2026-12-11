import type { Page } from '@playwright/test'
import { closeToastsInTheWay, expect, test } from '../../fixtures'

// Emoji in what is written: ":word" suggests emoji and Enter puts one in, the
// smiley button puts one in at the caret, and a message of nothing but one to
// three emoji is drawn large while one with words stays text-sized.
const STAMP = Date.now().toString(36)
const ROOM = `e2e-emoji-${STAMP}`

const box = (page: Page) =>
  page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
const message = (page: Page, text: string) =>
  page.locator('[data-testid="messaging-message"] .message-body', { hasText: text })

test.describe.serial('messaging emoji', () => {
  let roomID: string
  let meID: string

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

  test('a :word picks an emoji, and an emoji alone is drawn large', async ({ page }) => {
    await closeToastsInTheWay(page)
    await page.goto(`/messaging/${roomID}`)
    await expect(box(page)).toBeEnabled()

    await box(page).click()
    await box(page).pressSequentially(':thumbsu')
    const first = page.locator('[data-testid="chat-emoji-option"]').first()
    await expect(first).toHaveAttribute('data-emoji', '👍')
    await box(page).press('Enter')
    await expect(box(page)).toHaveText('👍 ')
    await box(page).press('Enter')

    const big = message(page, '👍')
    await expect(big).toHaveClass(/is-emoji-only/)
    const size = (sel: string) =>
      page
        .locator(sel)
        .first()
        .evaluate(el => parseFloat(getComputedStyle(el).fontSize))
    // Polled: the sent message is redrawn once the server stores it.
    const text = await size('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
    await expect.poll(() => size('.message-body.is-emoji-only')).toBeGreaterThanOrEqual(2 * text)
  })

  test('the smiley button puts an emoji in at the caret', async ({ page }) => {
    await closeToastsInTheWay(page)
    await page.goto(`/messaging/${roomID}`)
    await expect(box(page)).toBeEnabled()

    await box(page).fill(`Ship it ${STAMP}`)
    await box(page).press('End')
    await page.locator('[data-testid="chat-composer-emoji"]').click()
    const picker = page.locator('[data-testid="chat-composer-emoji-picker"]')
    await picker.locator('.c-emoji-picker-search-input').fill('tada')
    await picker.locator('.epi[data-emoji="tada"]').first().click()
    await expect(picker).toBeHidden()
    await expect(box(page)).toHaveText(`Ship it ${STAMP}🎉`)
    await expect(box(page)).toBeFocused()
    await box(page).press('Enter')

    const sent = message(page, `Ship it ${STAMP}`)
    await expect(sent).toContainText('🎉')
    await expect(sent).not.toHaveClass(/is-emoji-only/)
  })
})
