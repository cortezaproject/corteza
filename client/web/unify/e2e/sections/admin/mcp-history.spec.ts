import { appReady, byTestId, clientsOn, expect, signIn, SIGNED_OUT, test } from '../../fixtures'
import { mcpEndpoint, mcpSession } from '../project/_mcp'

// Admin › AI › MCP History (sections/admin/views/system/McpHistory): every MCP
// session in the organisation, a row each with the projects it called into —
// "Organisation" for a call naming none — opening to its calls, each naming
// its project; the Article 12 reference opens the admin event log filtered to
// the session's trace, whose entries link back to the session. Only who reads
// the event log finds it.
//
// The session is a real one, spoken over streamable HTTP MCP with the e2e
// administrator's token: a project lookup naming no project, then a label
// written into a project made here. A user with no admin rights is made for
// the refusal. Both are removed in `afterAll`.
const STAMP = Date.now()
const CLIENT = `e2e-admin-mcp-${STAMP}`
const LABEL = `MCP admin e2e ${STAMP}`
const NOBODY = `e2e-mcp-nobody-${STAMP}@local.dev`
const PASSWORD = `Nobody-${STAMP}!A1`

test.describe.serial('Admin › AI › MCP History', () => {
  let projectID = ''
  let userID = ''

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_admin_mcp_${STAMP}`,
      meta: { name: `e2e admin MCP ${STAMP}` },
    })
    projectID = project.projectID

    const { mcp, token } = await mcpEndpoint(api)
    await mcpSession(mcp, token, CLIENT, [
      ['system_project_lookup', {}],
      ['system_project_label_create', { projectID, name: LABEL, color: 'teal' }],
    ])

    const groups = await api.system('userGroupList', { limit: 1 })
    const user = await api.system('userCreate', {
      email: NOBODY,
      name: NOBODY.split('@')[0],
      userGroupID: groups.set[0].userGroupID,
    })
    userID = user.userID
    await api.system('userSetPassword', { userID, password: PASSWORD })
  })

  test.afterAll(async ({ api }) => {
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
    if (userID) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('lists the session with the projects it called into', async ({ page }) => {
    await page.goto('/admin/system/mcp-history')
    await expect(page.locator('a[href="/admin/system/mcp-history"]').first()).toBeVisible()

    const row = page.locator('tr', { hasText: CLIENT })
    await expect(row).toBeVisible({ timeout: 20000 })
    await expect(row.locator('[data-test-id="mcp-row-projects"]')).toContainText('Organisation')
    await expect(row.locator('[data-test-id="mcp-row-status-applied"]')).toHaveText('Applied')
    await expect(row).toContainText('system_project_lookup → system_project_label_create')
  })

  test('opens the session, then its trace in the event log in a new tab, and back', async ({
    page,
  }) => {
    await page.goto('/admin/system/mcp-history')
    await page.locator('tr', { hasText: CLIENT }).click()

    await expect(page).toHaveURL(/\/admin\/system\/mcp-history\/\d+$/)
    const sessionURL = page.url()
    const where = byTestId(page, 'mcp-call-project')
    await expect(where.nth(0)).toHaveText('in Organisation')
    await expect(byTestId(page, 'mcp-call-write')).toContainText(LABEL)

    const [log] = await Promise.all([
      page.context().waitForEvent('page'),
      byTestId(page, 'mcp-fact-article12-link').click(),
    ])
    await expect(log).toHaveURL(/\/admin\/system\/event-log\?trace=\d+/)
    expect(page.url()).toBe(sessionURL)
    await appReady(log)
    await expect(byTestId(log, 'active-filters')).toContainText('MCP session')

    const back = byTestId(log, 'actor-mcp-session').first()
    await expect(back).toBeVisible({ timeout: 20000 })
    const [session] = await Promise.all([log.context().waitForEvent('page'), back.click()])
    await expect(session).toHaveURL(sessionURL)
    expect(log.url()).toMatch(/\/admin\/system\/event-log\?trace=\d+/)
  })

  test.describe('as a user who cannot read the event log', () => {
    test.use({ storageState: SIGNED_OUT })

    test('neither finds it nor reads it', async ({ page }) => {
      await signIn(page.context(), NOBODY, PASSWORD)
      await page.goto('/')
      await appReady(page)
      await expect(page.locator('a[href="/admin/system/mcp-history"]')).toHaveCount(0)

      const refused = await clientsOn(page)
        .system('mcpSessionList', {})
        .then(
          () => 'read',
          () => 'refused',
        )
      expect(refused).toBe('refused')
    })
  })
})
