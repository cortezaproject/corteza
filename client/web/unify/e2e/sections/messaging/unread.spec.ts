import type { Page } from '@playwright/test'
import { BASE_URL, appReady, closeToastsInTheWay, contextAs, expect, test } from '../../fixtures'

// Unread: the admin has read a room up to their own message; Bo then writes a
// long run. The admin opens the room at the New line, Bo's first message in
// view and his last below it, and the box ready to type in.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-unread-${STAMP}@local.dev` }
const ROOM = `e2e-unread-${STAMP}`
const COUNT = 30
const line = (i: number) => `update ${i} of ${COUNT} ${STAMP}`

const message = (page: Page, text: string) =>
  page.locator('[data-testid="messaging-message"]', { hasText: text })
const box = (page: Page) =>
  page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')

test.describe.serial('messaging unread', () => {
  let roomID: string
  let boID: string

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })

    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    await api.system('chatMemberAdd', { roomID, userID: boID })
  })

  test.afterAll(async ({ api }) => {
    if (roomID) {
      const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
      if (room?.members?.some((m: any) => m.userID === boID))
        await api.system('chatMemberRemove', { roomID, userID: boID }).catch(() => {})
      const owner = room?.members?.find((m: any) => m.role === 'owner')
      if (owner)
        await api.system('chatMemberRemove', { roomID, userID: owner.userID }).catch(() => {})
    }
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('a room opens at its first unread message, under the New line', async ({
    page,
    browser,
  }) => {
    test.setTimeout(120000)
    // The admin writes first, so the room is read up to there.
    await page.goto(`/messaging/${roomID}`)
    await appReady(page)
    await expect(box(page)).toBeEnabled()
    await box(page).fill(`kick-off ${STAMP}`)
    await box(page).press('Enter')
    await expect(message(page, `kick-off ${STAMP}`)).toBeVisible()
    await page.goto('/')
    await appReady(page)

    // Bo writes a run longer than the screen.
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    await expect(box(boPage)).toBeEnabled()
    for (let i = 1; i <= COUNT; i++) {
      await box(boPage).fill(line(i))
      await box(boPage).press('Enter')
    }
    await expect(message(boPage, line(COUNT))).toBeVisible()
    await boContext.close()

    await page.goto(`/messaging/${roomID}`)
    await appReady(page)
    const newLine = page.locator('[data-testid="messaging-new-line"]')
    await expect(newLine).toHaveCount(1)
    await expect(newLine).toBeInViewport()
    await expect(message(page, line(1))).toBeInViewport()
    await expect(message(page, line(COUNT))).not.toBeInViewport()
    await expect(box(page)).toBeFocused()
  })
})
