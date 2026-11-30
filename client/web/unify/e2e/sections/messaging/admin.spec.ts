import type { Page } from '@playwright/test'
import { BASE_URL, appReady, byTestId, contextAs, expect, openRowMenu, test } from '../../fixtures'

// Admin › Messaging: whoever may read the settings sees Settings alone, and
// once granted "Manage every room" the Overview, Rooms and Files too. A room
// deleted there leaves its people's lists at once, is listed under Deleted and
// comes back with Restore. A file deleted there shows its people that an
// administrator removed it, and a room's History opens the event log at it.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-msgadmin-${STAMP}@local.dev` }
const ROOM = `E2E admin room ${STAMP}`
const FILE = `admin-${STAMP}.png`
const PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=',
  'base64',
)

const roomRow = (page: Page) => page.locator('[data-testid="messaging-room"]', { hasText: ROOM })
const listRow = (page: Page, text: string) => page.locator('tbody tr', { hasText: text })

async function search(page: Page, text: string) {
  await page.getByPlaceholder(/^Search/).fill(text)
  await expect(listRow(page, text)).toHaveCount(1, { timeout: 15000 })
}

test.describe.serial('messaging administration', () => {
  let boID: string
  let roleID: string
  let roomID: string

  test.beforeAll(async ({ api }) => {
    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const role = await api.system('roleCreate', {
      name: `E2E messaging admin ${STAMP}`,
      handle: `e2e_msgadmin_${STAMP}`,
    })
    roleID = role.roleID
    await api.system('roleMemberAdd', { roleID, userID: boID })
    const { set: apps } = await api.system('applicationList', { limit: 200 })
    const rules = ['admin/', 'messaging/'].flatMap(url => {
      const app = apps.find((a: any) => a.unify?.url === url)
      const resource = `corteza::system:application/${app.applicationID}`
      return ['read', 'access'].map(operation => ({ resource, operation, access: 'allow' }))
    })
    await api.system('permissionsUpdate', {
      roleID,
      rules: [
        ...rules,
        { resource: 'corteza::system/', operation: 'settings.read', access: 'allow' },
      ],
    })

    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    await api.system('chatMemberAdd', { roomID, userID: boID })
  })

  test.afterAll(async ({ api }) => {
    if (roomID) {
      await api.system('chatAdminRoomDelete', { roomID }).catch(() => {})
      await api.system('chatAdminRoomPurge', { roomID }).catch(() => {})
    }
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('the settings alone, then every part once managing every room is granted', async ({
    browser,
    api,
  }) => {
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/admin/system/messaging`)
    await appReady(boPage)
    await expect(boPage).toHaveURL(/\/admin\/system\/messaging\/settings$/, { timeout: 30000 })
    await expect(boPage.locator('[data-testid="admin-messaging"]')).toBeVisible()
    // One part is no choice: no tab bar at all.
    await expect(byTestId(boPage, 'admin-messaging-tab-settings')).toHaveCount(0)
    await expect(byTestId(boPage, 'admin-messaging-tab-rooms')).toHaveCount(0)

    await api.system('permissionsUpdate', {
      roleID,
      rules: [
        { resource: 'corteza::system/', operation: 'messaging-rooms.manage', access: 'allow' },
      ],
    })
    await boPage.goto(`${BASE_URL}/admin/system/messaging`)
    await appReady(boPage)
    await expect(boPage).toHaveURL(/\/admin\/system\/messaging\/overview$/, { timeout: 30000 })
    for (const tab of ['overview', 'rooms', 'files', 'settings']) {
      await expect(byTestId(boPage, `admin-messaging-tab-${tab}`)).toBeVisible()
    }
    await expect(boPage.locator('[data-testid="admin-messaging-stat-rooms"]')).toBeVisible()
    await boContext.close()
  })

  test('a deleted room leaves its people at once, is listed as deleted and comes back', async ({
    page,
    browser,
  }) => {
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging`)
    await appReady(boPage)
    await expect(roomRow(boPage)).toBeVisible({ timeout: 30000 })

    await page.goto('/admin/system/messaging/rooms')
    await search(page, ROOM)
    await (await openRowMenu(page, listRow(page, ROOM), 'Delete')).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText(ROOM)
    await dialog.getByRole('button', { name: 'Delete' }).click()
    await expect(listRow(page, ROOM)).toHaveCount(0, { timeout: 15000 })

    // Bo's list drops it while Bo looks at it.
    await expect(roomRow(boPage)).toHaveCount(0, { timeout: 15000 })

    await page.locator('[data-testid="admin-messaging-rooms-filter"]').click()
    await page.locator('#admin-messaging-filter-status').click()
    await page.getByRole('option', { name: 'Deleted', exact: true }).click()
    await page.keyboard.press('Escape')
    const deleted = listRow(page, ROOM)
    await expect(deleted).toHaveCount(1, { timeout: 15000 })
    await expect(deleted.locator('[data-testid="admin-messaging-room-status"]')).toHaveText(
      'Deleted',
    )

    await (await openRowMenu(page, deleted, 'Restore')).click()
    await expect(listRow(page, ROOM)).toHaveCount(0, { timeout: 15000 })
    await boPage.reload()
    await appReady(boPage)
    await expect(roomRow(boPage)).toBeVisible({ timeout: 30000 })
    await boContext.close()
  })

  test("a deleted file shows the room's people it was removed; History opens the event log", async ({
    page,
    browser,
  }) => {
    await page.goto(`/messaging/${roomID}`)
    await page
      .locator('[data-testid="chat-composer-file-input"]')
      .setInputFiles([{ name: FILE, mimeType: 'image/png', buffer: PNG }])
    await expect(page.locator('[data-testid="chat-composer-send"]')).toBeEnabled({ timeout: 15000 })
    await page.locator('[data-testid="chat-composer-send"]').click()

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    const picture = boPage.locator('[data-testid="messaging-attachment-picture"]')
    await expect(picture).toBeVisible({ timeout: 30000 })

    // Managers see the file's kind, never its name, and find it by its room.
    await page.goto('/admin/system/messaging/files')
    await search(page, ROOM)
    const fileRow = listRow(page, ROOM)
    await expect(fileRow.locator('[data-testid="admin-messaging-file-kind"]')).toHaveText(
      'PNG image',
    )
    await expect(page.locator('tbody')).not.toContainText(FILE)
    await (await openRowMenu(page, fileRow, 'Delete')).click()
    const dialog = page.getByRole('alertdialog')
    await expect(dialog).toContainText(`PNG image`)
    await expect(dialog).toContainText(ROOM)
    await expect(dialog).not.toContainText(FILE)
    await dialog.getByRole('button', { name: 'Delete' }).click()
    await expect(listRow(page, ROOM)).toHaveCount(0, { timeout: 15000 })

    // Bo's message keeps the file's name and says an administrator removed it.
    const removed = boPage.locator('[data-testid="messaging-attachment-removed"]')
    await expect(removed).toBeVisible({ timeout: 15000 })
    await expect(removed).toContainText(FILE)
    await expect(removed).toContainText('Removed by an administrator')
    await expect(picture).toHaveCount(0)
    await boContext.close()

    await page.goto('/admin/system/messaging/rooms')
    await search(page, ROOM)
    await (await openRowMenu(page, listRow(page, ROOM), 'History')).click()
    const resource = `corteza::system:chat-room/${roomID}`
    await expect
      .poll(() => {
        const url = new URL(page.url())
        return `${url.pathname} ${url.searchParams.get('resource')}`
      })
      .toBe(`/admin/system/event-log ${resource}`)
    await expect(page.locator('tbody tr').first()).toBeVisible({ timeout: 30000 })
    await expect(page.locator('tbody')).toContainText(/file/i)
  })
})
