import type { Page } from '@playwright/test'
import { BASE_URL, appReady, contextAs, expect, test } from '../../fixtures'

// Two people in a room: one attaches a picture and a PDF with the paperclip and
// sends them with a caption; the other sees the picture and the file arrive,
// opens the picture at full size and downloads the PDF, byte for byte. Each
// file is fetched with the reader's sign-in, so the page holds it as a blob.
// When the message is deleted, its files go with it.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-attachments-${STAMP}@local.dev` }
const ROOM = `e2e-attachments-${STAMP}`
const CAPTION = `Banner and notes ${STAMP}`

// a 120 × 80 PNG the server makes a preview of
const PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAHgAAABQCAIAAABd+SbeAAAA7UlEQVR4nO3csQ2CABBAUTWM4DiswkSMwSaEcaypnUCMhd9E3muvufxcfdd9nS983+3XC5yF0BGhI0JHhI4IHRE6InRE6MhwPH4sW7PHf7hP46uRi44IHRE6InRE6IjQEaEjQkeEjggdEToidEToiNARoSNCR4SOCB0ROiJ0ROiI0BGhI0JHhI4IHRE6InRE6IjQEaEjQkeEjggdEToidEToiNARoSNCR4SOCB0ROiJ0ROiI0BGhI0JHhI4IHRE6InRE6IjQEaEjQkeEjggdEToidOTNE9iDr6Z8xEVHhI4IHRE6InRE6IjQEaEjT0jiBpQ3Zo2NAAAAAElFTkSuQmCC',
  'base64',
)
const PDF = Buffer.from(`%PDF-1.4\n% release notes ${STAMP}\n%%EOF\n`)

const message = (page: Page) =>
  page.locator('[data-testid="messaging-message"]', { hasText: CAPTION })
const picture = (page: Page) =>
  message(page).locator('[data-testid="messaging-attachment-picture"][data-name="banner.png"]')
const file = (page: Page) =>
  message(page).locator('[data-testid="messaging-attachment-file"][data-name="release-notes.pdf"]')

test.describe.serial('messaging attachments', () => {
  let roomID: string
  let boID: string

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
      for (const m of room?.members || []) {
        if (m.userID !== boID) continue
        await api.system('chatMemberRemove', { roomID, userID: boID }).catch(() => {})
      }
      const owner = room?.members?.find((m: any) => m.role === 'owner')
      if (owner)
        await api.system('chatMemberRemove', { roomID, userID: owner.userID }).catch(() => {})
    }
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
  })

  test('files sent in a room reach its people, and go with a deleted message', async ({
    page,
    browser,
  }) => {
    await page.goto(`/messaging/${roomID}`)
    await expect(page.locator('[data-testid="chat-composer-attach"]')).toBeVisible()

    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    await expect(boPage.locator('[data-testid="chat-composer-attach"]')).toBeVisible()

    // The admin picks two files through the paperclip's picker.
    await page.locator('[data-testid="chat-composer-file-input"]').setInputFiles([
      { name: 'banner.png', mimeType: 'image/png', buffer: PNG },
      { name: 'release-notes.pdf', mimeType: 'application/pdf', buffer: PDF },
    ])
    const tray = page.locator('[data-testid="chat-composer-file"]')
    await expect(tray).toHaveCount(2)
    await expect(page.locator('[data-testid="chat-composer-send"]')).toBeEnabled({ timeout: 15000 })

    await page
      .locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
      .fill(CAPTION)
    await page
      .locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
      .press('Enter')
    await expect(tray).toHaveCount(0)

    // Both screens show the picture and the file chip; Bo's arrives live.
    for (const p of [page, boPage]) {
      await expect(picture(p).locator('img')).toBeVisible({ timeout: 15000 })
      await expect(picture(p).locator('img')).toHaveAttribute('src', /^blob:/)
      await expect(file(p)).toContainText('release-notes.pdf')
      await expect(file(p)).toContainText('PDF')
    }
    const loaded = await picture(boPage)
      .locator('img')
      .evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth > 0)
    expect(loaded).toBe(true)

    // Bo opens the picture at full size.
    await picture(boPage).click()
    const full = boPage.locator('[data-testid="messaging-attachment-full"] img')
    await expect(full).toBeVisible()
    await expect(full).toHaveAttribute('src', /^blob:/)
    await boPage.keyboard.press('Escape')
    await expect(full).toBeHidden()

    // Bo opens the PDF in a preview: the browser's own viewer, in a frame.
    await file(boPage).locator('[data-testid="messaging-attachment-open"]').click()
    const pdf = boPage.locator('[data-testid="messaging-attachment-pdf"]')
    await expect(pdf).toBeVisible()
    await expect(pdf).toHaveAttribute('src', /^blob:/)
    await boPage.keyboard.press('Escape')
    await expect(pdf).toBeHidden()

    // Bo downloads the PDF under its own name, byte for byte.
    const [download] = await Promise.all([
      boPage.waitForEvent('download'),
      file(boPage).locator('[data-testid="messaging-attachment-download"]').click(),
    ])
    expect(download.suggestedFilename()).toBe('release-notes.pdf')
    const stream = await download.createReadStream()
    const chunks: Buffer[] = []
    for await (const c of stream) chunks.push(Buffer.from(c))
    expect(Buffer.concat(chunks).equals(PDF)).toBe(true)

    // The admin deletes the message: Bo's screen keeps its place, without files.
    await message(page).hover()
    await message(page).locator('[data-testid="messaging-message-delete"]').click()
    await page.locator('[data-testid="messaging-delete-confirm-button"]').click()
    const deletedRow = boPage.locator('[data-testid="messaging-message-deleted"]')
    await expect(deletedRow).toBeVisible({ timeout: 10000 })
    await expect(boPage.locator('[data-testid="messaging-attachment-picture"]')).toHaveCount(0)
    await expect(boPage.locator('[data-testid="messaging-attachment-file"]')).toHaveCount(0)

    await boContext.close()
  })
})
