import type { Page } from '@playwright/test'
import { closeToastsInTheWay, expect, test } from '../../fixtures'

// Markdown in what is written: a message typed with a code fence, a quote, a
// list and bold is drawn with them, the server keeps them, and editing it
// starts from the Markdown that was typed.
const STAMP = Date.now().toString(36)
const ROOM = `e2e-markdown-${STAMP}`

const box = (page: Page) =>
  page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
const message = (page: Page, text: string) =>
  page.locator('[data-testid="messaging-message"] .message-body', { hasText: text })

test.describe.serial('messaging markdown', () => {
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

  test('a message typed in Markdown is drawn with it, and edits from it', async ({ page }) => {
    const typed = [
      `> Release ${STAMP}?`,
      '',
      'Yes, **Thursday**. The error:',
      '',
      '```',
      'a < b',
      '```',
      '',
      '- finish `migrate`',
      '- ~~smoke tests~~',
    ].join('\n')

    await closeToastsInTheWay(page)
    await page.goto(`/messaging/${roomID}`)
    await expect(box(page)).toBeEnabled()
    await box(page).fill(typed)
    await box(page).press('Enter')

    const sent = message(page, `Release ${STAMP}?`)
    // Polled: the sent message is redrawn once the server stores it.
    await expect(sent.locator('blockquote')).toHaveText(`Release ${STAMP}?`)
    await expect(sent.locator('strong')).toHaveText('Thursday')
    await expect(sent.locator('pre code')).toHaveText('a < b')
    await expect(sent.locator('ul > li')).toHaveCount(2)
    await expect(sent.locator('li code')).toHaveText('migrate')
    await expect(sent.locator('li s')).toHaveText('smoke tests')

    await sent.hover()
    await page
      .locator('[data-testid="messaging-message"]', { hasText: `Release ${STAMP}?` })
      .locator('[data-testid="messaging-message-edit"]')
      .click()
    const edit = page.locator('[data-testid="messaging-edit"] [data-testid="mention-box-input"]')
    // the box draws line breaks as <br>, which only innerText reads
    await expect.poll(() => edit.innerText()).toBe(typed)
  })
})
