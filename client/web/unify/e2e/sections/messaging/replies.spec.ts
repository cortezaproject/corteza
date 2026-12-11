import type { Page } from '@playwright/test'
import { BASE_URL, appReady, closeToastsInTheWay, contextAs, expect, test } from '../../fixtures'

// Replies: the admin replies to Bo's message from its hover bar; the reply
// shows Bo's message above its text, Bo sees it calling on him, a click on
// the quote lights the original up, and once Bo deletes his message the quote
// says so.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-replies-${STAMP}@local.dev` }
const ROOM = `e2e-replies-${STAMP}`
const ORIGINAL = `Draft is up ${STAMP}`
const REPLY = `Read it ${STAMP}`

const row = (page: Page, text: string) =>
  page.locator('[data-testid="messaging-message"]', {
    has: page.locator('.message-body', { hasText: text }),
  })
const box = (page: Page) =>
  page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')

test.describe.serial('messaging replies', () => {
  let roomID: string
  let boID: string
  let meID: string

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })

    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    meID = room.members?.find((m: any) => m.role === 'owner')?.userID
    await api.system('chatMemberAdd', { roomID, userID: boID })
  })

  test.afterAll(async ({ api }) => {
    if (roomID) {
      // the last person out takes the room with them
      if (boID) await api.system('chatMemberRemove', { roomID, userID: boID }).catch(() => {})
      if (meID) await api.system('chatMemberRemove', { roomID, userID: meID }).catch(() => {})
    }
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('a reply quotes what it answers, calls on its writer, and leads back to it', async ({
    page,
    browser,
  }) => {
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    await expect(box(boPage)).toBeEnabled()
    await box(boPage).fill(ORIGINAL)
    await box(boPage).press('Enter')
    await expect(row(boPage, ORIGINAL)).toBeVisible()
    await expect(row(boPage, ORIGINAL)).not.toHaveAttribute('data-message-id', /^pending/)
    const originalID = await row(boPage, ORIGINAL).getAttribute('data-message-id')

    await page.goto(`/messaging/${roomID}`)
    await expect(row(page, ORIGINAL)).toBeVisible()
    await row(page, ORIGINAL).hover()
    await row(page, ORIGINAL).locator('[data-testid="messaging-message-reply"]').click()
    const replying = page.locator('[data-testid="messaging-replying"]')
    await expect(replying).toContainText(`Bo ${STAMP}`)
    await expect(replying).toContainText(ORIGINAL)
    // the box shows the quote a sent reply will carry: Bo's face, name and text
    const above = replying.locator('[data-testid="messaging-replying-quote"]')
    await expect(above).toContainText(`Bo ${STAMP}`)
    await expect(above).toContainText(ORIGINAL)
    await expect(above.locator('[data-user-avatar]')).toBeVisible()
    await expect(box(page)).toBeFocused()
    await box(page).fill(REPLY)
    await box(page).press('Enter')
    await expect(replying).toBeHidden()

    const quote = row(page, REPLY).locator('[data-testid="messaging-reply-quote"]')
    await expect(quote).toHaveAttribute('data-reply-to', originalID!)
    await expect(quote).toContainText(ORIGINAL)

    // Bo sees it arrive, quoting him and calling on him
    await expect(row(boPage, REPLY).locator('[data-testid="messaging-reply-quote"]')).toContainText(
      ORIGINAL,
    )
    await expect(row(boPage, REPLY)).toHaveAttribute('data-mentions-me', 'true')

    await quote.click()
    await expect(row(page, ORIGINAL)).toHaveClass(/is-flashed/)

    // Bo deletes his message; the quote says so, live
    await row(boPage, ORIGINAL).hover()
    await row(boPage, ORIGINAL).locator('[data-testid="messaging-message-delete"]').click()
    await boPage.locator('[data-testid="messaging-delete-confirm-button"]').click()
    await expect(quote).toContainText('Message deleted')
    await expect(quote).not.toContainText(ORIGINAL)
    await boContext.close()
  })
})
