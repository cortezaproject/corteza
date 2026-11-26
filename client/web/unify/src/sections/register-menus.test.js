import { describe, it, expect } from 'vitest'
import { fileURLToPath } from 'node:url'
import { dirname } from 'node:path'
import { vueSources } from './control-gates.js'

// Every register item has a ⋮ menu (AGENTS.md, "A card's top right is its
// status"): its own actions, then Permissions and Delete. A view drawing a
// list of clickable item cards gives each card `items` (or a `menu` slot), and
// its List view gives each row the same menu.

const SECTIONS = dirname(fileURLToPath(import.meta.url))
const sources = vueSources(SECTIONS)

// Card screens that are not registers of items one keeps, deletes or grants
// on, each with why.
const NOT_ITEMS = {
  'project/components/approvals/ApprovalsInbox.vue': 'requests waiting for a decision',
  'project/components/compliance/ComplianceOverview.vue': 'a summary of regimes',
  'project/components/connections/ConnectorSetup.vue': 'connectors to pick from',
  'project/components/desk/DeskRequests.vue': 'service requests, worked in the Desk',
  'project/components/gates/GateRegister.vue': 'a stage gate, signed off, not deleted',
  'project/components/mcpHistory/McpHistory.vue': 'a log of sessions',
  'project/components/comply/SubmissionList.vue': 'generated submissions, kept as filed',
}

// Registers that do not have their menu yet. The list only shrinks.
const PENDING = [
  'project/components/agents/AgentRegister.vue',
  'project/components/aiSystems/AiSystemRegister.vue',
  'project/components/authClients/AuthClientRegister.vue',
  'project/components/cdns/CdnRegister.vue',
  'project/components/chatbots/ChatbotRegister.vue',
  'project/components/dataLayer/DataLayerRegister.vue',
  'project/components/dpia/DpiaRegister.vue',
  'project/components/endUserRoles/EndUserRoleRegister.vue',
  'project/components/externalForms/ExternalFormRegister.vue',
  'project/components/knowledgeBases/KnowledgeBaseRegister.vue',
  'project/components/policies/PolicyRegister.vue',
  'project/components/pwa/PwaRegister.vue',
  'project/components/risk/RiskScenarioRegister.vue',
  'project/components/roles/RoleRegister.vue',
  'project/components/sensitiveData/SensitiveDataRegister.vue',
  'project/components/userGroups/UserGroupRegister.vue',
]

// The opening tag of each clickable card drawn for every item of a list.
const itemCards = text =>
  [...text.matchAll(/<CCard\b[\s\S]*?<\/CCard>/g)]
    .map(m => m[0])
    .filter(block => {
      const open = block.slice(0, block.indexOf('>'))
      return /\bv-for=/.test(open) && /\bclickable\b/.test(open)
    })

const hasMenu = block => /:items=/.test(block.slice(0, block.indexOf('>'))) || /#menu\b/.test(block)

// A List view row's menu: the shared CItemMenu or a ⋮ button in a column, or
// the resource list's own row actions.
const rowsHaveMenu = text =>
  !/<DataTable\b|<CResourceList\b/.test(text) ||
  /action-items=/.test(text) ||
  /<Column\b(?:(?!<\/Column>)[\s\S])*?(CItemMenu|ProjectMenu|pi-ellipsis-v)/.test(text)

const registers = sources.filter(s => !s.name.includes('.test.') && itemCards(s.text).length)
const checked = registers.filter(s => !NOT_ITEMS[s.name] && !PENDING.includes(s.name))

describe('register item menus', () => {
  it('finds the registers', () => {
    expect(registers.length).toBeGreaterThan(20)
  })

  it.each(checked.map(s => [s.name, s.text]))('%s gives each item card a ⋮', (name, text) => {
    for (const block of itemCards(text)) expect(hasMenu(block), name).toBe(true)
  })

  it.each(checked.map(s => [s.name, s.text]))('%s gives each list row a ⋮', (name, text) => {
    expect(rowsHaveMenu(text), name).toBe(true)
  })

  it('keeps the exceptions current', () => {
    const names = registers.map(s => s.name)
    for (const name of [...Object.keys(NOT_ITEMS), ...PENDING]) expect(names, name).toContain(name)
    const done = registers.filter(
      s => PENDING.includes(s.name) && itemCards(s.text).every(hasMenu) && rowsHaveMenu(s.text),
    )
    expect(
      done.map(s => s.name),
      'has its menu now; take it off PENDING',
    ).toEqual([])
  })
})
