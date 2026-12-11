import type { Page } from '@playwright/test'
import { BASE_URL, appReady, contextAs, expect, test } from '../../fixtures'

// Two people in a room: one pastes a link to a record into a message. To the
// writer, who may read the record, it shows as a chip with the record's name
// and module, and opens the record in the same tab. To the other, who may not
// read it, the chip says only "Record": nothing of the record reaches them.
// A link to a TAQ's builder shows as a chip with the TAQ's name.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-links-${STAMP}@local.dev` }
const ROOM = `e2e-links-${STAMP}`
const SLUG = `e2e-links-${STAMP}`
const TITLE = `Broken invoice export ${STAMP}`
const TAQ_NAME = `Nightly export ${STAMP}`

const message = (page: Page) =>
  page.locator('[data-testid="messaging-message"]', { hasText: STAMP })
const chip = (page: Page) => message(page).locator('[data-testid="messaging-link-chip"]')

test.describe.serial('messaging link chips', () => {
  let roomID: string
  let boID: string
  let roleID: string
  let namespaceID: string
  let link: string
  let automationID: string

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: 'E2E links',
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const mod = await api.compose('moduleCreate', {
      namespaceID,
      name: 'Thing',
      handle: 'thing',
      meta: {},
      fields: [{ name: 'title', kind: 'String', label: 'Title' }],
    })
    const page = await api.compose('pageCreate', {
      namespaceID,
      moduleID: mod.moduleID,
      title: 'Thing',
      handle: 'thing_record',
      visible: true,
      blocks: [],
    })
    const rec = await api.compose('recordCreate', {
      namespaceID,
      moduleID: mod.moduleID,
      values: [{ name: 'title', value: TITLE }],
    })
    link = `${BASE_URL}/compose/namespace/${SLUG}/pages/${page.pageID}/records/${rec.recordID}`

    // Bo's one role opens Messaging and nothing else, so not the record.
    const bo = await api.system('userCreate', { ...BO, userGroupID: '0' })
    boID = bo.userID
    await api.system('userSetPassword', { userID: boID, password: PASSWORD })
    const role = await api.system('roleCreate', {
      name: `E2E links ${STAMP}`,
      handle: `e2e_links_${STAMP}`,
    })
    roleID = role.roleID
    await api.system('roleMemberAdd', { roleID, userID: boID })
    const { set: apps } = await api.system('applicationList', { limit: 200 })
    const messaging = apps.find((a: any) => a.unify?.url === 'messaging/')
    const app = `corteza::system:application/${messaging.applicationID}`
    await api.system('permissionsUpdate', {
      roleID,
      rules: [
        { resource: app, operation: 'read', access: 'allow' },
        { resource: app, operation: 'access', access: 'allow' },
      ],
    })

    const taq = await api.automation('ngAutomationCreate', {
      handle: `e2e_links_${STAMP}`,
      enabled: true,
      meta: { short: TAQ_NAME },
    })
    automationID = taq.automationID

    const room = await api.system('chatRoomCreate', { kind: 'room', name: ROOM })
    roomID = room.roomID
    await api.system('chatMemberAdd', { roomID, userID: boID })
  })

  test.afterAll(async ({ api }) => {
    if (roomID) {
      const room = await api.system('chatRoomRead', { roomID }).catch(() => null)
      for (const m of [...(room?.members || [])].sort((a: any) => (a.role === 'owner' ? 1 : -1)))
        await api.system('chatMemberRemove', { roomID, userID: m.userID }).catch(() => {})
    }
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
    if (boID) await api.system('userDelete', { userID: boID }).catch(() => {})
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    if (automationID) await api.automation('ngAutomationDelete', { automationID }).catch(() => {})
  })

  test('a record link names the record only to who may read it', async ({ page, browser }) => {
    await page.goto(`/messaging/${roomID}`)
    const box = page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
    await expect(box).toBeEnabled()
    await box.fill(`the export ${STAMP}: ${link}, can you look?`)
    await box.press('Enter')

    // The writer sees the record's name, its module, and the kind's tile.
    await expect(chip(page)).toHaveClass('link-chip', { timeout: 15000 })
    await expect(chip(page)).toContainText(TITLE)
    await expect(chip(page)).toContainText('· Thing')
    await expect(chip(page)).toHaveAttribute('data-kind', 'compose:record')

    // Bo sees that it is a record, and nothing more of it.
    const boContext = await contextAs(browser, BO.email, PASSWORD)
    const boPage = await boContext.newPage()
    await boPage.goto(`${BASE_URL}/messaging/${roomID}`)
    await appReady(boPage)
    await expect(chip(boPage)).toHaveClass('link-chip link-chip-muted', { timeout: 15000 })
    await expect(chip(boPage)).toHaveText('Record')
    await expect(message(boPage)).not.toContainText(TITLE)
    await expect(message(boPage)).not.toContainText('Thing')
    await boContext.close()

    // The chip opens the record in a new tab; the conversation stays.
    const [tab] = await Promise.all([page.context().waitForEvent('page'), chip(page).click()])
    await expect(tab).toHaveURL(new RegExp(`/compose/namespace/${SLUG}/pages/\\d+/records/\\d+$`))
    await expect(page).toHaveURL(new RegExp(`/messaging/${roomID}$`))
  })

  test('a TAQ link names the TAQ', async ({ page }) => {
    await page.goto(`/messaging/${roomID}`)
    const box = page.locator('[data-testid="chat-composer-box"] [data-testid="mention-box-input"]')
    await expect(box).toBeEnabled()
    await box.fill(`the taq ${STAMP}: ${BASE_URL}/taq/builder/${automationID}`)
    await box.press('Enter')

    const taqChip = message(page)
      .filter({ hasText: 'the taq' })
      .locator('[data-testid="messaging-link-chip"]')
    await expect(taqChip).toHaveClass('link-chip', { timeout: 15000 })
    await expect(taqChip).toHaveAttribute('data-kind', 'automation:ng-automation')
    await expect(taqChip).toContainText(TAQ_NAME)
  })
})
