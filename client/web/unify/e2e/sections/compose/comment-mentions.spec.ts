import { expect, test, type Browser, type Page } from '@playwright/test'

// A person @mentioned in a Comments block is notified, and the notification
// opens the record page at that comment.
//
// The mentioned user, the namespace and everything in it are made through the
// API and deleted again in `afterAll`.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const PASSWORD = 'E2e-Strong-Passw0rd!'
const MENTIONED = { name: `Mira ${STAMP}`, email: `e2e-mention-${STAMP}@local.dev` }

async function settled(page: Page) {
  await page.goto('/admin/system/users')
  await expect(page.locator('tbody tr').first()).toBeVisible({ timeout: 30000 })
}

async function api(page: Page, client: '$SystemAPI' | '$ComposeAPI', fn: string, args: object) {
  return page.evaluate(
    ({ client, fn, args }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties[client][fn](args),
    { client, fn, args },
  )
}

async function asAdmin<T>(browser: Browser, fn: (_page: Page) => Promise<T>): Promise<T> {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
  try {
    const page = await context.newPage()
    await settled(page)
    return await fn(page)
  } finally {
    await context.close()
  }
}

test.describe.serial('comment mentions', () => {
  let userID = ''
  let namespaceID = ''
  let slug = ''
  let pageID = ''
  let recordID = ''

  test.beforeAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      const user = await api(page, '$SystemAPI', 'userCreate', { ...MENTIONED, userGroupID: '0' })
      userID = user.userID
      await api(page, '$SystemAPI', 'userSetPassword', { userID, password: PASSWORD })
      const { set: roles } = await api(page, '$SystemAPI', 'roleList', { query: 'super-admin' })
      await api(page, '$SystemAPI', 'roleMemberAdd', { roleID: roles[0].roleID, userID })

      slug = `e2e-mentions-${STAMP}`
      const ns = await api(page, '$ComposeAPI', 'namespaceCreate', {
        name: slug,
        slug,
        enabled: true,
        meta: {},
      })
      namespaceID = ns.namespaceID

      const accounts = await api(page, '$ComposeAPI', 'moduleCreate', {
        namespaceID,
        name: 'Accounts',
        handle: 'accounts',
        meta: {},
        fields: [{ name: 'name', label: 'Name', kind: 'String' }],
      })
      const comments = await api(page, '$ComposeAPI', 'moduleCreate', {
        namespaceID,
        name: 'Comments',
        handle: 'comments',
        meta: {},
        fields: [
          {
            name: 'content',
            label: 'Content',
            kind: 'String',
            options: { useRichTextEditor: true, multiLine: true },
          },
          {
            name: 'ref',
            label: 'Account',
            kind: 'Record',
            options: { moduleID: accounts.moduleID },
          },
        ],
      })

      const recordPage = await api(page, '$ComposeAPI', 'pageCreate', {
        namespaceID,
        moduleID: accounts.moduleID,
        title: 'Account',
        handle: 'account',
        visible: true,
        blocks: [
          {
            blockID: '1',
            kind: 'Comment',
            title: 'Comments',
            xywh: [0, 0, 12, 20],
            options: {
              moduleID: comments.moduleID,
              contentField: 'content',
              referenceField: 'ref',
              mentions: true,
              mentionEmails: false,
            },
          },
        ],
      })
      pageID = recordPage.pageID

      const record = await api(page, '$ComposeAPI', 'recordCreate', {
        namespaceID,
        moduleID: accounts.moduleID,
        values: [{ name: 'name', value: 'Acme' }],
      })
      recordID = record.recordID
    })
  })

  test.afterAll(async ({ browser }) => {
    await asAdmin(browser, async page => {
      try {
        if (namespaceID) await api(page, '$ComposeAPI', 'namespaceDelete', { namespaceID })
        if (userID) await api(page, '$SystemAPI', 'userDelete', { userID })
      } catch {
        // Teardown is best-effort: an e2e- leftover is noise, not a failure.
      }
    })
  })

  test('the @ list offers the person and saving notifies them', async ({ page }) => {
    await page.goto(`/compose/namespace/${slug}/pages/${pageID}/records/${recordID}`)
    const editor = page.locator('.ProseMirror').last()
    await expect(editor).toBeVisible({ timeout: 30000 })

    await editor.click()
    await editor.pressSequentially('hello @Mira')
    const option = page.getByRole('option', { name: new RegExp(MENTIONED.name) })
    await expect(option).toBeVisible({ timeout: 10000 })
    await option.click()
    await expect(editor.locator('span.mention')).toHaveAttribute('data-id', userID)

    const notified = page.waitForResponse(
      r => r.url().includes('/compose/notification/mention') && r.request().method() === 'POST',
    )
    await page.getByRole('button', { name: 'Submit' }).click()
    const body = await (await notified).json()
    expect(body.response.notified).toEqual([userID])
  })

  test('the mentioned person sees it in the bell and lands on the comment', async ({ browser }) => {
    test.setTimeout(120000)
    const context = await browser.newContext({
      baseURL: BASE_URL,
      storageState: { cookies: [], origins: [] },
    })
    try {
      const page = await context.newPage()
      await page.goto('/')
      await expect(page.locator('input[name="email"]')).toBeVisible({ timeout: 30000 })
      await page.fill('input[name="email"]', MENTIONED.email)
      await page.fill('input[name="password"]', PASSWORD)
      await page.click('button[type="submit"]')
      await page.waitForURL(url => !url.pathname.startsWith('/auth/'))
      await page.goto(`/compose/namespace/${slug}`)

      const bell = page.getByTestId('notification-bell')
      await expect(bell).toBeVisible({ timeout: 30000 })
      await bell.click()

      const item = page.getByText(/mentioned you on Account/).first()
      await expect(item).toBeVisible({ timeout: 15000 })
      await item.click()

      await page.waitForURL(new RegExp(`/pages/${pageID}/records/${recordID}.*comment=\\d+`))
      const commentID = new URL(page.url()).searchParams.get('comment')
      await expect(page.locator(`[data-comment-id="${commentID}"]`)).toBeVisible({
        timeout: 30000,
      })
      await expect(page.locator(`[data-comment-id="${commentID}"]`)).toContainText('hello')
    } finally {
      await context.close()
    }
  })
})
