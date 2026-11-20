import { BASE_URL, closeToastsInTheWay, contextAs, expect, splashGone, test } from '../../fixtures'

type Page = import('@playwright/test').Page
const testId = (page: Page, id: string) => page.locator(`[data-testid="${id}"]`)

// An agent's Usage view: the token totals, the chart and the two tables for
// someone who can edit the agent, and no view at all for someone who can only
// read it.
const STAMP = Date.now().toString(36)
const PASSWORD = 'E2e-Strong-Passw0rd!'
const READER = { name: `Reader ${STAMP}`, email: `e2e-usage-reader-${STAMP}@local.dev` }

test.describe.serial('agent usage', () => {
  let agentID: string
  let userID: string
  let roleID: string

  test.beforeAll(async ({ api }) => {
    const { set: providers } = await api.system('llmProviderList', {})
    const provider = providers.find((p: any) => p.status === 'active') ?? providers[0]
    expect(provider, 'the dev stack needs an LLM provider').toBeTruthy()

    const agent = await api.system('agentCreate', {
      handle: `e2e_usage_${STAMP}`,
      meta: { short: `E2E usage ${STAMP}`, description: '' },
      behavior: { systemPrompt: 'Answer briefly.' },
      execution: {
        model: { llmProviderID: provider.llmProviderID, model: 'mistral-small-latest' },
      },
    })
    agentID = agent.agentID

    const user = await api.system('userCreate', { ...READER, userGroupID: '0' })
    userID = user.userID
    await api.system('userSetPassword', { userID, password: PASSWORD })

    const role = await api.system('roleCreate', {
      name: `E2E usage reader ${STAMP}`,
      handle: `e2e_usage_reader_${STAMP}`,
    })
    roleID = role.roleID
    await api.system('roleMemberAdd', { roleID, userID })
    // The section is entered through its registry application; the agent is
    // only read.
    const { set: apps } = await api.system('applicationList', { limit: 200 })
    const agentic = apps.find((a: any) => a.unify?.url === 'agentic/')
    expect(agentic, 'the Agentic registry application').toBeTruthy()
    const app = `corteza::system:application/${agentic.applicationID}`
    await api.system('permissionsUpdate', {
      roleID,
      rules: [
        { resource: app, operation: 'read', access: 'allow' },
        { resource: app, operation: 'access', access: 'allow' },
        { resource: `corteza::system:agent/${agentID}`, operation: 'read', access: 'allow' },
      ],
    })
  })

  test.afterAll(async ({ api }) => {
    if (agentID) await api.system('agentDelete', { agentID }).catch(() => {})
    if (roleID) await api.system('roleDelete', { roleID }).catch(() => {})
    if (userID) await api.system('userDelete', { userID }).catch(() => {})
  })

  test('an editor sees the totals, the chart and the tables', async ({ page }) => {
    await closeToastsInTheWay(page)
    await page.goto(`${BASE_URL}/agentic/${agentID}/edit`)
    const view = page.locator('[data-editor-sections-view="usage"]')
    await expect(view).toBeVisible({ timeout: 30000 })
    await splashGone(page)
    await view.click()

    await expect(testId(page, 'token-usage-totals')).toBeVisible()
    await expect(testId(page, 'token-usage-calls')).toHaveText('0')
    await expect(testId(page, 'token-usage-models')).toBeVisible()
    await expect(testId(page, 'token-usage-conversations')).toBeVisible()
  })

  test('a reader is not offered the view', async ({ browser }) => {
    const reader = await (await contextAs(browser, READER.email, PASSWORD)).newPage()
    await reader.goto(`${BASE_URL}/agentic/${agentID}/edit`)
    await expect(reader.locator('[data-editor-sections-view="history"]')).toBeVisible({
      timeout: 30000,
    })
    await expect(reader.locator('[data-editor-sections-view="usage"]')).toHaveCount(0)
  })
})
