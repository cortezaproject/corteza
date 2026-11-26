import type { Page } from '@playwright/test'
import { appReady, byTestId, expect, test } from '../../fixtures'
import { menuItem } from './_menu'
import { removeProject } from './_members'

// Every register item's ⋮ (useItemMenu, CCard `items`): on a draft, the e2e
// administrator opens an item's Permissions from its card, then deletes it
// from the same menu, and the item is gone after a reload. One item of each
// kind is made here through the API.

const STAMP = Date.now()

// Opens a register; a sign-in that lands on Home is sent on to it again.
const openRegister = async (page: Page, path: string) => {
  await page.goto(path)
  await appReady(page)
  if (!page.url().includes(path)) await page.goto(path)
}

test.describe.serial('register item menus', () => {
  let projectID = ''
  const ids: Record<string, string> = {}

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_menus_${STAMP}`,
      meta: { name: `e2e item menus ${STAMP}` },
    })
    projectID = project.projectID
    const p = { projectID }

    ids.module = (
      await api.compose('moduleCreate', {
        namespaceID: project.config.namespaceID,
        name: 'Ticket',
        handle: 'ticket',
        fields: [{ name: 'subject', kind: 'String' }],
        meta: {},
      })
    ).moduleID
    ids.agent = (
      await api.system('agentCreate', {
        ...p,
        handle: `menu_agent_${STAMP}`,
        meta: { short: 'Menu agent' },
      })
    ).agentID
    ids.chatbot = (
      await api.system('chatbotCreate', { ...p, handle: `menu_bot_${STAMP}`, name: 'Menu bot' })
    ).chatbotID
    ids.aiSystem = (
      await api.system('projectAiSystemCreate', { ...p, name: 'Spare assistant' })
    ).projectAiSystemID
    const parent = await api.system('projectAiSystemCreate', { ...p, name: 'Scenario parent' })
    ids.scenario = (
      await api.system('projectFriaScenarioCreate', {
        ...p,
        aiSystemIDs: [parent.projectAiSystemID],
        title: 'Spare scenario',
        severity: 'low',
      })
    ).projectFriaScenarioID
    ids.dpia = (await api.system('projectDpiaCreate', { ...p, name: 'Spare DPIA' })).projectDpiaID
    ids.knowledge = (
      await api.system('projectKnowledgeRegisterCreate', { ...p, name: 'Spare knowledge' })
    ).projectKnowledgeRegisterID
    ids.policy = (
      await api.system('projectPolicyCreate', {
        ...p,
        title: 'Spare policy',
        category: 'use-conduct',
        status: 'draft',
        kind: 'text',
      })
    ).projectPolicyID
    ids.sensitive = (
      await api.system('projectSensitiveDataCreate', {
        ...p,
        name: 'Spare data',
        category: 'personal',
        level: 'internal',
      })
    ).projectSensitiveDataID
    ids.cdn = (
      await api.system('projectCdnCreate', {
        ...p,
        name: 'Spare CDN',
        hosts: ['https://cdn.example.com'],
      })
    ).projectCdnID
    ids.form = (
      await api.system('projectExternalFormCreate', {
        ...p,
        name: 'Spare form',
        url: 'https://forms.example.com',
      })
    ).projectExternalFormID
    ids.pwa = (
      await api.system('projectPwaCreate', {
        ...p,
        name: 'Spare PWA',
        url: 'https://app.example.com',
      })
    ).projectPwaID
    ids.role = (await api.system('roleCreate', { ...p, name: 'Spare role', meta: {} })).roleID
    ids.group = (
      await api.system('userGroupCreate', {
        ...p,
        handle: `menu_group_${STAMP}`,
        meta: { short: 'Spare group' },
      })
    ).userGroupID
    ids.client = (
      await api.system('authClientCreate', {
        ...p,
        handle: `menu_client_${STAMP}`,
        meta: { name: 'Spare client' },
        validGrant: 'authorization_code',
        redirectURI: 'https://app.example.com/callback',
        enabled: true,
      })
    ).authClientID
  })

  test.afterAll(async ({ api }) => {
    await removeProject(api, projectID, [])
  })

  const REGISTERS = [
    { name: 'a module', path: 'build/dataLayer', card: 'dl-card', id: 'module', title: 'Ticket' },
    { name: 'an agent', path: 'build/agents', card: 'ag-card', id: 'agent', title: 'Menu agent' },
    {
      name: 'a chatbot',
      path: 'build/chatbots',
      card: 'cb-card',
      id: 'chatbot',
      title: 'Menu bot',
    },
    {
      name: 'an external form',
      path: 'build/externalForms',
      card: 'ef-card',
      id: 'form',
      title: 'Spare form',
    },
    { name: 'a PWA', path: 'build/pwa', card: 'pwa-card', id: 'pwa', title: 'Spare PWA' },
    {
      name: 'an end-user role',
      path: 'build/roles',
      card: 'eur-card',
      id: 'role',
      title: 'Spare role',
    },
    {
      name: 'a user group',
      path: 'build/userGroups',
      card: 'ug-card',
      id: 'group',
      title: 'Spare group',
    },
    {
      name: 'an auth client',
      path: 'build/clients',
      card: 'ac-card',
      id: 'client',
      title: 'Spare client',
    },
    {
      name: 'a policy',
      path: 'context/policies',
      card: 'policy-card',
      id: 'policy',
      title: 'Spare policy',
    },
    {
      name: 'a sensitive data entry',
      path: 'context/sensitiveData',
      card: 'sdr-card',
      id: 'sensitive',
      title: 'Spare data',
    },
    {
      name: 'a risk scenario',
      path: 'context/riskScenarios',
      card: 'risk-card',
      id: 'scenario',
      title: 'Spare scenario',
    },
    { name: 'a CDN', path: 'setup/cdn', card: 'cdn-card', id: 'cdn', title: 'Spare CDN' },
    {
      name: 'an AI system',
      path: 'govern/aiSystems',
      card: 'ais-card',
      id: 'aiSystem',
      title: 'Spare assistant',
    },
    {
      name: 'a knowledge base',
      path: 'govern/knowledgeBases',
      card: 'kr-card',
      id: 'knowledge',
      title: 'Spare knowledge',
    },
    { name: 'a DPIA', path: 'govern/dpia', card: 'dpia-card', id: 'dpia', title: 'Spare DPIA' },
  ]

  for (const r of REGISTERS) {
    test(`${r.name} opens Permissions and is deleted from its ⋮`, async ({ page }) => {
      await openRegister(page, `/projects/${projectID}/${r.path}`)
      const card = byTestId(page, `${r.card}-${ids[r.id]}`)
      await expect(card).toBeVisible()

      await menuItem(page, card, 'permissions')
      await expect(page.getByRole('dialog')).toContainText(r.title)
      await page.keyboard.press('Escape')
      await expect(page.getByRole('dialog')).toHaveCount(0)

      await menuItem(page, card, 'delete')
      await expect(page.locator('.p-confirmdialog')).toContainText(r.title)
      await page.locator('.p-confirmdialog-accept-button').click()
      await expect(card).toHaveCount(0)

      await openRegister(page, `/projects/${projectID}/${r.path}`)
      await page.waitForLoadState('networkidle')
      await expect(card).toHaveCount(0)
    })
  }
})
