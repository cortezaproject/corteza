import type { Page } from '@playwright/test'
import { BASE_URL, appReady, closeToastsInTheWay, contextAs, expect, test } from '../../fixtures'

// Read receipts: when Bo opens a room, his face shows at the end of the last
// message he has read for whoever has the room open, without reloading. With
// receipts hidden for the instance, no face shows anywhere.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-receipts-${STAMP}@local.dev` }
const ROOM = `e2e-receipts-${STAMP}`
const TEXT = `Plan is ready ${STAMP}`
const HIDDEN = 'messaging.read-receipts-hidden'

const message = (page: Page) => page.locator('[data-testid="messaging-message"]', { hasText: TEXT })
const receipts = (page: Page) => page.locator('[data-testid="messaging-read-receipts"]')

test.describe.serial('messaging read receipts', () => {
  let roomID: string
  let boID: string
  let meID: string
  let was: unknown = false

  test.beforeEach(({ page }) => closeToastsInTheWay(page))

  test.beforeAll(async ({ api }) => {
    const settings = await api.system('settingsList', {})
    was = (settings || []).find((s: any) => s.name === HIDDEN)?.value ?? false
    await api.system('settingsUpdate', { values: [{ name: HIDDEN, value: false }] })

    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID: boID })

    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    meID = room.members?.find((m: any) => m.role === 'owner')?.userID
    await api.system('chatMemberAdd', { roomID, userID: boID })
    await api.system('chatMessageCreate', { roomID, body: `<p>${TEXT}</p>` })
  })

  test.afterAll(async ({ api }) => {
    await api.system('settingsUpdate', { values: [{ name: HIDDEN, value: was }] }).catch(() => {})
    if (roomID) {
      // the last person out takes the room with them
      if (boID) await api.system('chatMemberRemove', { roomID, userID: boID }).catch(() => {})
      if (meID) await api.system('chatMemberRemove', { roomID, userID: meID }).catch(() => {})
    }
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test("Bo's face arrives at the message he read, live", async ({ page, browser }) => {
    await page.goto(`/messaging/${roomID}`)
    await expect(message(page)).toBeVisible()
    await expect(receipts(page)).toHaveCount(0)

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    await expect(message(boPage)).toBeVisible()

    const mark = message(page).locator('[data-testid="messaging-read-receipts"]')
    await expect(mark).toHaveAttribute('data-readers', boID)
    await expect(mark).toHaveAttribute('aria-label', `Seen by Bo ${STAMP}`)

    // pressed, the faces list who saw it and when
    await mark.click()
    const seen = page.locator(`[data-testid="messaging-seen-person"][data-user="${boID}"]`)
    await expect(seen).toContainText(`Bo ${STAMP}`)
    await expect(seen.locator('[data-testid="messaging-seen-time"]')).toHaveText(/\d/)
    await page.keyboard.press('Escape')
    await expect(page.locator('[data-testid="messaging-seen"]')).toHaveCount(0)
    // Bo sees the author's, never his own
    await expect(
      message(boPage).locator('[data-testid="messaging-read-receipts"]'),
    ).toHaveAttribute('data-readers', meID)
    await boContext.close()
  })

  test('hidden for the instance, no face shows', async ({ page, api }) => {
    await api.system('settingsUpdate', { values: [{ name: HIDDEN, value: true }] })
    await page.goto(`/messaging/${roomID}`)
    await expect(message(page)).toBeVisible()
    await expect(receipts(page)).toHaveCount(0)
  })
})
