import { appReady, byTestId, expect, test, watchForCrashes } from '../../fixtures'

// A project record's icon and colour, picked in its register's panel, is saved
// through its REST update and drawn on its card in place of the register's
// own tile: policies, sensitive data, risk scenarios, DPIA processes, AI
// systems, runtime enforcements, monitoring rules and knowledge register
// entries.
//
// Setup/teardown are hooks through the API, not tests, so cleanup survives a
// failing test.

const STAMP = Date.now()

type Kind = {
  name: string
  section: string
  prefix: string
  api: string
  idKey: string
  create: Record<string, unknown>
}

const KINDS: Kind[] = [
  {
    name: 'policy',
    section: 'context/policies',
    prefix: 'policy',
    api: 'ProjectPolicy',
    idKey: 'projectPolicyID',
    create: {
      title: `E2E policy ${STAMP}`,
      category: 'use-conduct',
      status: 'draft',
      kind: 'text',
    },
  },
  {
    name: 'sensitive data entry',
    section: 'context/sensitiveData',
    prefix: 'sdr',
    api: 'ProjectSensitiveData',
    idKey: 'projectSensitiveDataID',
    create: { name: `E2E data ${STAMP}`, status: 'draft' },
  },
  {
    name: 'risk scenario',
    section: 'context/riskScenarios',
    prefix: 'risk',
    api: 'ProjectFriaScenario',
    idKey: 'projectFriaScenarioID',
    create: { title: `E2E scenario ${STAMP}`, kind: 'harm' },
  },
  {
    name: 'DPIA process',
    section: 'govern/dpia',
    prefix: 'dpia',
    api: 'ProjectDpia',
    idKey: 'projectDpiaID',
    create: { name: `E2E dpia ${STAMP}` },
  },
  {
    name: 'AI system',
    section: 'govern/aiSystems',
    prefix: 'ais',
    api: 'ProjectAiSystem',
    idKey: 'projectAiSystemID',
    create: { name: `E2E ai system ${STAMP}` },
  },
  {
    name: 'runtime enforcement',
    section: 'govern/runtimeEnforcement',
    prefix: 'rte',
    api: 'ProjectRuntimeEnforcement',
    idKey: 'projectRuntimeEnforcementID',
    create: { title: `E2E enforcement ${STAMP}`, status: 'draft' },
  },
  {
    name: 'monitoring rule',
    section: 'govern/monitoringRules',
    prefix: 'mr',
    api: 'ProjectMonitoringRule',
    idKey: 'projectMonitoringRuleID',
    create: { name: `E2E rule ${STAMP}`, status: 'draft' },
  },
  {
    name: 'knowledge register entry',
    section: 'govern/knowledgeBases',
    prefix: 'kr',
    api: 'ProjectKnowledgeRegister',
    idKey: 'projectKnowledgeRegisterID',
    create: { name: `E2E knowledge ${STAMP}`, status: 'draft' },
  },
]

test.describe('icons picked on project records', () => {
  let projectID = ''
  const ids: Record<string, string> = {}

  test.beforeAll(async ({ api }) => {
    const project = await api.system('projectCreate', {
      handle: `e2e_icons_records_${STAMP}`,
      meta: { name: `e2e icons records ${STAMP}` },
    })
    projectID = project.projectID
    for (const k of KINDS) {
      const made = await api.system(`${k.api.charAt(0).toLowerCase()}${k.api.slice(1)}Create`, {
        projectID,
        ...k.create,
      })
      ids[k.api] = String(made[k.idKey])
    }
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  })

  for (const k of KINDS) {
    test(`a ${k.name}'s icon is picked in its panel and drawn on its card`, async ({
      page,
      api,
    }) => {
      const crashes = watchForCrashes(page)
      const id = ids[k.api]
      const method = `${k.api.charAt(0).toLowerCase()}${k.api.slice(1)}Read`
      await page.goto(`/projects/${projectID}/${k.section}`)
      await appReady(page)
      await byTestId(page, `${k.prefix}-card-${id}`).click()
      await byTestId(page, `${k.prefix}-icon-shield`).click()
      await byTestId(page, `${k.prefix}-color-teal`).click()
      await byTestId(page, 'panel-save').click()
      await expect
        .poll(async () => (await api.system(method, { projectID, [k.idKey]: id })).meta, {
          timeout: 15000,
        })
        .toMatchObject({ icon: 'pi pi-shield', color: 'teal' })

      await byTestId(page, 'panel-back').click()
      const tile = byTestId(page, `${k.prefix}-card-${id}`).locator('[data-icon-tile]').first()
      await expect(tile).toHaveClass(/(^| )bg-teal-100( |$)/, { timeout: 30000 })
      await expect(tile.locator('i')).toHaveClass(/pi-shield/)
      expect(crashes).toEqual([])
    })
  }
})
