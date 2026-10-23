import { byTestId, contextAs, expect, test } from '../../fixtures'

// Two people on the same record: while one writes a comment, the other sees
// "<name> is typing" under the composer; it goes when the writer clears the
// box, posts, or stops typing for a few seconds.
//
// The second user, the namespace and everything in it are made through the
// API and deleted again in `afterAll`.

const STAMP = Date.now()
const PASSWORD = 'E2e-Strong-Passw0rd!'
const BO = { name: `Bo ${STAMP}`, email: `e2e-typing-bo-${STAMP}@local.dev` }

type Page = import('@playwright/test').Page

test.describe.serial('comment typing', () => {
  let userID = ''
  let namespaceID = ''
  let slug = ''
  let recordPath = ''
  let bo: Page

  // The composer of the page's Comments block, and the line under it.
  const typingLine = (p: Page) => byTestId(p, 'typing-line')
  const typingText = (p: Page) => typingLine(p).locator('[data-typing-part="text"]')
  const composer = (p: Page) => p.locator('section:has([data-test-id="typing-line"]) .ProseMirror')

  // Opens the record page. A fresh context's first load detours through the
  // auth callback and can land on the home page instead, so it goes again
  // until the comment block is there.
  async function open(p: Page) {
    await expect(async () => {
      if (!p.url().includes(recordPath)) await p.goto(recordPath)
      await expect(composer(p)).toBeVisible({ timeout: 10000 })
    }).toPass({ timeout: 60000 })
  }

  test.beforeAll(async ({ api, browser }) => {
    const user = await api.system('userCreate', { ...BO, userGroupID: '0' })
    userID = user.userID
    await api.system('userSetPassword', { userID, password: PASSWORD })
    const { set: roles } = await api.system('roleList', { query: 'super-admin' })
    await api.system('roleMemberAdd', { roleID: roles[0].roleID, userID })

    slug = `e2e-typing-${STAMP}`
    const ns = await api.compose('namespaceCreate', { name: slug, slug, enabled: true, meta: {} })
    namespaceID = ns.namespaceID

    const accounts = await api.compose('moduleCreate', {
      namespaceID,
      name: 'Accounts',
      handle: 'accounts',
      meta: {},
      fields: [{ name: 'name', label: 'Name', kind: 'String' }],
    })
    const comments = await api.compose('moduleCreate', {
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
        { name: 'ref', label: 'Account', kind: 'Record', options: { moduleID: accounts.moduleID } },
      ],
    })
    const page = await api.compose('pageCreate', {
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
          options: { moduleID: comments.moduleID, contentField: 'content', referenceField: 'ref' },
        },
      ],
    })
    const record = await api.compose('recordCreate', {
      namespaceID,
      moduleID: accounts.moduleID,
      values: [{ name: 'name', value: 'Acme' }],
    })
    recordPath = `/compose/namespace/${slug}/pages/${page.pageID}/records/${record.recordID}`

    bo = await (await contextAs(browser, BO.email, PASSWORD)).newPage()
  })

  test.afterAll(async ({ api }) => {
    await bo?.context().close()
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    if (userID) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('the other person sees who is typing until the box is cleared or posted', async ({
    page,
  }) => {
    await open(page)
    await open(bo)
    // Both are on the record before anyone types.
    await expect(byTestId(page, 'presence-pill')).toBeVisible({ timeout: 10000 })

    await composer(bo).click()
    await composer(bo).pressSequentially('Looking at it')
    await expect(typingText(page)).toHaveText(`${BO.name} is typing`, { timeout: 10000 })
    await expect(typingText(bo)).toHaveCount(0)

    // Cleared: gone at once, not after the hold.
    await composer(bo).press('ControlOrMeta+a')
    await composer(bo).press('Backspace')
    await expect(typingText(page)).toHaveCount(0, { timeout: 3000 })

    // Typing again, then posting: gone, and the comment arrives.
    await composer(bo).pressSequentially('Fixed in the callback')
    await expect(typingText(page)).toHaveText(`${BO.name} is typing`, { timeout: 10000 })
    await bo.getByRole('button', { name: 'Submit' }).click()
    await expect(typingText(page)).toHaveCount(0, { timeout: 3000 })
    await expect(page.getByText('Fixed in the callback')).toBeVisible({ timeout: 15000 })
  })

  test('a pause in the typing clears the line', async ({ page }) => {
    await open(page)
    await open(bo)
    await expect(byTestId(page, 'presence-pill')).toBeVisible({ timeout: 10000 })

    await composer(bo).click()
    await composer(bo).pressSequentially('Half a thought')
    await expect(typingText(page)).toHaveText(`${BO.name} is typing`, { timeout: 10000 })
    // The writer's tab says it stopped after a few idle seconds.
    await expect(typingText(page)).toHaveCount(0, { timeout: 10000 })
  })
})
