import type { Page } from '@playwright/test'
import { byTestId, expect, test } from '../../fixtures'

// Contract under test: the drawers of the agent, chatbot, TAQ and workflow
// sections list their items under the kind's heading with a count, each row
// the icon and colour picked in its editor, else the kind's icon in the
// concern's hue; list headers take the section's hue. What is made here is
// deleted in `afterAll`.

const STAMP = Date.now()

let workflowID = ''
let automationID = ''
let plainTaqID = ''
let chatbotID = ''
let agentID = ''

const open = (page: Page, section: string) =>
  page.addInitScript(
    s => localStorage.setItem('ui.sidebar.expanded', JSON.stringify({ [s]: true })),
    section,
  )
const row = (page: Page, key: string) => page.locator(`[data-grouped-nav] [data-nav-item="${key}"]`)
const tile = (page: Page, key: string) => row(page, key).locator('[data-entity-part="tile"]')

test.beforeAll(async ({ api }) => {
  // The e2e administrator, whom a workflow must name as its owner.
  const me = await api.page.evaluate(
    () =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$Auth?.user
        ?.userID,
  )
  workflowID = (
    await api.automation('workflowCreate', {
      handle: `e2e_drawer_wf_${STAMP}`,
      meta: { name: `E2E drawer workflow ${STAMP}` },
      runAs: '0',
      ownedBy: me,
    })
  ).workflowID
  automationID = (
    await api.automation('ngAutomationCreate', {
      handle: `e2e_drawer_taq_${STAMP}`,
      meta: { short: `E2E drawer TAQ ${STAMP}`, icon: { type: 'brand', value: 'github' } },
    })
  ).automationID
  plainTaqID = (
    await api.automation('ngAutomationCreate', {
      handle: `e2e_drawer_plain_${STAMP}`,
      meta: { short: `E2E drawer plain TAQ ${STAMP}` },
    })
  ).automationID
  // The agent editor's Save validates a provider and a model.
  const { set: providers } = await api.system('llmProviderList', {})
  const provider = providers.find((p: any) => p.status === 'active') ?? providers[0]
  agentID = (
    await api.system('agentCreate', {
      meta: { short: `E2E drawer agent ${STAMP}`, description: '' },
      behavior: { systemPrompt: 'Answer briefly.' },
      execution: {
        model: { llmProviderID: provider.llmProviderID, model: 'mistral-small-latest' },
      },
    })
  ).agentID
  chatbotID = (
    await api.system('chatbotCreate', {
      name: `E2E drawer chatbot ${STAMP}`,
      handle: `e2e_drawer_cb_${STAMP}`,
    })
  ).chatbotID
})

test.afterAll(async ({ api }) => {
  if (workflowID) await api.automation('workflowDelete', { workflowID }).catch(() => {})
  if (automationID) await api.automation('ngAutomationDelete', { automationID }).catch(() => {})
  if (plainTaqID) {
    await api.automation('ngAutomationDelete', { automationID: plainTaqID }).catch(() => {})
  }
  if (chatbotID) await api.system('chatbotDelete', { chatbotID }).catch(() => {})
  if (agentID) await api.system('agentDelete', { agentID }).catch(() => {})
})

test('a disabled workflow without an icon is its kind in orange; one picked shows after Save', async ({
  page,
  api,
}) => {
  await open(page, 'workflow')
  await page.goto(`/workflow/${workflowID}/edit`)
  await expect(row(page, workflowID)).toHaveAttribute('aria-current', 'page', { timeout: 30000 })
  await expect(tile(page, workflowID)).toHaveClass(/bg-orange-500/)
  const group = page.locator('[data-nav-group="items"]')
  await expect(group.locator('[data-nav-part="heading"]')).toContainText('Workflows')

  await byTestId(page, 'button-configure-workflow').click()
  const dialog = page.getByRole('dialog')
  await dialog.locator('[data-test-id="item-icon-bell"]').click()
  await dialog.locator('[data-test-id="item-color-teal"]').click()
  await dialog.locator('[data-test-id="button-save-workflow"]').click()

  await expect(tile(page, workflowID)).toHaveClass(/bg-teal-600/)
  await expect(tile(page, workflowID).locator('i')).toHaveClass(/pi-bell/)
  const saved = await api.automation('workflowRead', { workflowID })
  expect(saved.meta).toMatchObject({ icon: 'pi pi-bell', color: 'teal' })
})

test('a TAQ keeps its logo when only its colour changes, and takes a preset picked', async ({
  page,
  api,
}) => {
  await open(page, 'taq')
  await page.goto(`/taq/builder/${automationID}`)
  await expect(row(page, automationID)).toHaveAttribute('aria-current', 'page', {
    timeout: 30000,
  })
  await expect(tile(page, automationID).locator('img')).toHaveAttribute(
    'src',
    /simpleicons.*github/,
  )

  const settings = async () => {
    await page.locator('#topbar-title').getByText(`E2E drawer TAQ ${STAMP}`).click()
    return page.getByRole('dialog')
  }

  // Apply saves the settings; no Save is needed.
  let dialog = await settings()
  await dialog.locator('[data-test-id="item-color-amber"]').click()
  await dialog.getByRole('button', { name: 'Apply', exact: true }).click()
  await expect
    .poll(async () => (await api.automation('ngAutomationRead', { automationID })).meta)
    .toMatchObject({ color: 'amber', icon: { type: 'brand', value: 'github' } })

  dialog = await settings()
  await dialog.locator('[data-test-id="item-icon-bell"]').click()
  await dialog.getByRole('button', { name: 'Apply', exact: true }).click()
  await expect(tile(page, automationID).locator('i')).toHaveClass(/pi-bell/)
  await expect(page.locator('[data-topbar-part="tile"] i')).toHaveClass(/pi-bell/)
  await expect(tile(page, automationID)).toHaveClass(/bg-amber-/)
  const saved = await api.automation('ngAutomationRead', { automationID })
  expect(saved.meta.icon).toEqual({ type: 'name', value: 'pi pi-bell' })
})

test('a TAQ without an icon of its own shows its first letter; All TAQs carries the TAQ icon in orange', async ({
  page,
}) => {
  await open(page, 'taq')
  await page.goto(`/taq/builder/${plainTaqID}`)
  await expect(row(page, plainTaqID)).toHaveAttribute('aria-current', 'page', { timeout: 30000 })
  await expect(tile(page, plainTaqID)).toHaveClass(/bg-orange-500/)
  await expect(tile(page, plainTaqID).locator('[data-nav-part="letter"]')).toHaveText('E')
  await expect(page.locator('#topbar-title')).toContainText(`E2E drawer plain TAQ ${STAMP}`)
  const topbar = page.locator('#topbar-title [data-topbar-part="tile"]')
  await expect(topbar).toHaveClass(/bg-orange-500/)
  await expect(topbar.locator('[data-topbar-part="letter"]')).toHaveText('E')
  await expect(tile(page, 'all').locator('i')).toHaveClass(/pi-bolt/)
  await expect(tile(page, 'all')).toHaveClass(/bg-orange-/)
})

test('a chatbot picks its icon in General; the drawer and the server keep it', async ({
  page,
  api,
}) => {
  await open(page, 'chatbot')
  await page.goto(`/chatbot/${chatbotID}/edit`)
  await expect(row(page, chatbotID)).toHaveAttribute('aria-current', 'page', { timeout: 30000 })
  await expect(tile(page, chatbotID)).toHaveClass(/bg-violet-600/)
  await page.locator('[data-test-id="item-icon-comments"]').click()
  await page.getByRole('button', { name: 'Save', exact: true }).click()
  await expect(tile(page, chatbotID).locator('i')).toHaveClass(/pi-comments/)
  const saved = await api.system('chatbotRead', { chatbotID })
  expect(saved.icon).toBe('pi pi-comments')
})

test('an agent picks its icon and colour beside its name; the drawer and the server keep them', async ({
  page,
  api,
}) => {
  await open(page, 'agentic')
  await page.goto(`/agentic/${agentID}/edit`)
  await expect(row(page, agentID)).toHaveAttribute('aria-current', 'page', { timeout: 30000 })
  await expect(tile(page, agentID)).toHaveClass(/bg-violet-600/)

  const picker = page.locator('[data-testid="agent-tile"]')
  await picker.locator('[data-test-id="item-icon-briefcase"]').click()
  await picker.locator('[data-test-id="item-color-rose"]').click()
  await page.getByRole('button', { name: 'Save', exact: true }).click()

  await expect(tile(page, agentID)).toHaveClass(/bg-rose-[67]00/)
  await expect(tile(page, agentID).locator('i')).toHaveClass(/pi-briefcase/)
  // The topbar draws the same tile before the agent's name.
  const topbar = page.locator('#topbar-title [data-topbar-part="tile"]')
  await expect(topbar).toHaveClass(/bg-rose-[67]00/)
  await expect(topbar.locator('i')).toHaveClass(/pi-briefcase/)
  const saved = await api.system('agentRead', { agentID })
  expect(saved.meta).toMatchObject({ icon: 'pi pi-briefcase', color: 'rose' })
})

test('the list headers take their section hue', async ({ page }) => {
  const header = () => page.locator('[data-page-header] [data-page-part="icon"]')
  await page.goto('/agentic')
  await expect(header()).toHaveClass(/bg-violet-600/, { timeout: 30000 })
  await page.goto('/workflow/list')
  await expect(header()).toHaveClass(/bg-orange-500/, { timeout: 30000 })
})
