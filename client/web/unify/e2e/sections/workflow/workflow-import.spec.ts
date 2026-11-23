import type { Page } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'
import type { Api } from '../../fixtures'

// The workflow list exports workflows through the export dialog, which
// downloads a bundle, and imports a file through the import dialog, which
// plans it before anything is written: one choice for the whole file says
// whether a workflow that is already here is updated, left or added again as
// a copy. A JSON file the browser used to write still imports.

const STAMP = Date.now()
const UPDATED = `e2e_wf_updated_${STAMP}`
const COPIED = `e2e_wf_copied_${STAMP}`
const LEGACY = `e2e_wf_legacy_${STAMP}`

const steps = [{ stepID: '1', kind: 'termination' }]
const tid = (id: string) => `[data-test-id="${id}"]`

async function workflowWithTrigger(api: Api, handle: string) {
  const wf = await api.automation('workflowCreate', {
    handle,
    meta: { name: handle },
    enabled: true,
    runAs: '0',
    ownedBy: '0',
    steps,
    paths: [],
  })
  await api.automation('triggerCreate', {
    workflowID: wf.workflowID,
    workflowStepID: '1',
    resourceType: 'system',
    eventType: 'onManual',
    enabled: true,
    ownedBy: wf.ownedBy,
  })
  return wf.workflowID as string
}

// The export of the workflows, as the text the importer is given
const exported = (api: Api, workflowIDs: string[]) =>
  api.page.evaluate(async workflowIDs => {
    const automation = (document.querySelector('#app') as any).__vue_app__.config.globalProperties
      .$AutomationAPI
    const rsp = await fetch(
      automation.baseURL +
        automation.workflowExportEndpoint({ filename: 'release' }) +
        `?workflowID=${workflowIDs.join(',')}`,
      { headers: { Authorization: `Bearer ${automation.accessTokenFn()}` } },
    )
    return rsp.text()
  }, workflowIDs)

async function byHandle(api: Api, handle: string) {
  const { set } = await api.automation('workflowList', { query: handle, disabled: 1 })
  return set.filter((w: any) => w.handle === handle)
}

async function triggersOf(api: Api, workflowID: string) {
  const { set } = await api.automation('triggerList', { workflowID: [workflowID], disabled: 1 })
  return set
}

// The Workflow application, which the section is entered through
async function workflowApp(api: Api) {
  const { set } = await api.system('applicationList', { limit: 1000 })
  return set.find((a: any) => a.unify?.url === 'workflow/')
}

async function openImporter(page: Page, name: string, mimeType: string, text: string) {
  await page.goto('/workflow/list')
  await appReady(page)
  await page.locator(tid('button-import-workflow')).click()
  await page
    .locator(`${tid('import-dialog')} input[type="file"]`)
    .setInputFiles({ name, mimeType, buffer: Buffer.from(text) })
}

const item = (page: Page, handle: string) =>
  page.locator(`${tid('import-items')} [data-part="item"][data-handle="${handle}"]`)

test.describe.serial('workflow export and import', () => {
  let updatedID = ''
  let copiedID = ''
  let file = ''
  let switchedOn = ''
  const made: string[] = []

  test.beforeAll(async ({ api }) => {
    // An instance with the Workflow application switched off shows the
    // section as disabled; it is switched on for the run and back after.
    const app = await workflowApp(api)
    if (app && !app.enabled) {
      await api.system('applicationUpdate', { ...app, enabled: true })
      switchedOn = app.applicationID
    }

    updatedID = await workflowWithTrigger(api, UPDATED)
    copiedID = await workflowWithTrigger(api, COPIED)
    file = await exported(api, [updatedID, copiedID])
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    for (const handle of [UPDATED, COPIED, `${UPDATED}_copy`, `${COPIED}_copy`, LEGACY]) {
      for (const w of await byHandle(api, handle).catch(() => [])) made.push(w.workflowID)
    }
    for (const workflowID of made) {
      await api.automation('workflowDelete', { workflowID }).catch(() => {})
    }
    if (switchedOn) {
      const app = await api.system('applicationRead', { applicationID: switchedOn })
      await api.system('applicationUpdate', { ...app, enabled: false })
    }
  })

  test('the export is a file of workflows and their triggers by handle', async () => {
    expect(file).toContain(`handle: ${UPDATED}`)
    expect(file).toContain(`handle: ${COPIED}`)
    expect(file).toContain(`workflowID: ${UPDATED}`)
  })

  test('the Export button opens the export dialog, which downloads the bundle', async ({
    page,
  }) => {
    await page.goto('/workflow/list')
    await appReady(page)
    await page.locator(tid('button-export-workflow')).first().click()

    const dialog = page.locator(tid('export-dialog'))
    await expect(dialog.locator('[data-part="hold"]').first()).toBeVisible()
    await expect(page.locator(tid('export-submit'))).toBeEnabled()

    // the dialog opens the bundle's address, and the download lands on the page
    const download = page.waitForEvent('download')
    await page.locator(tid('export-submit')).click()
    expect((await download).suggestedFilename()).toMatch(/^workflow-.+\.zip$/)
  })

  test('the whole file updates what is here, then comes in again as copies', async ({
    page,
    api,
  }) => {
    await openImporter(page, 'release.yaml', 'application/yaml', file)
    await expect(item(page, UPDATED)).toContainText('Update')
    await expect(item(page, COPIED)).toContainText('Update')
    await page.locator(tid('import-apply')).click()
    await expect(page.locator(tid('import-result-update'))).toContainText('2 updated', {
      timeout: 30000,
    })

    expect(await byHandle(api, UPDATED)).toHaveLength(1)
    expect(await triggersOf(api, updatedID)).toHaveLength(1)
    expect(await triggersOf(api, copiedID)).toHaveLength(1)

    await openImporter(page, 'release.yaml', 'application/yaml', file)
    await page.locator(`${tid('import-on-existing')} [data-choice="copy"]`).click()
    await expect(item(page, `${COPIED}_copy`)).toContainText('Add a copy')
    await page.locator(tid('import-apply')).click()
    await expect(page.locator(tid('import-result-copy'))).toContainText('2 added as a copy', {
      timeout: 30000,
    })

    const copies = await byHandle(api, `${COPIED}_copy`)
    expect(copies).toHaveLength(1)
    expect(await triggersOf(api, copies[0].workflowID)).toHaveLength(1)
    expect(await triggersOf(api, copiedID)).toHaveLength(1)
    expect(await byHandle(api, COPIED)).toHaveLength(1)
  })

  test('a JSON file from before still imports', async ({ page, api }) => {
    const legacy = JSON.stringify({
      workflows: [{ handle: LEGACY, enabled: true, meta: { name: LEGACY }, steps, paths: [] }],
    })
    await openImporter(page, 'old.json', 'application/json', legacy)
    await expect(page.locator('[data-toast="success"]')).toBeVisible()
    await expect(page.locator(tid('import-dialog'))).toBeHidden()
    expect(await byHandle(api, LEGACY)).toHaveLength(1)
  })

  test('the editor exports and has no import of its own', async ({ page }) => {
    await page.goto(`/workflow/${updatedID}/edit`)
    await appReady(page)
    await page.locator(tid('button-workflow-menu')).click()
    await page.getByRole('menuitem', { name: 'Export' }).click()
    await expect(page.locator(tid('export-dialog'))).toBeVisible()
    await expect(page.locator(tid('export-submit'))).toBeEnabled()
    await page.locator(tid('export-cancel')).click()
    await page.locator(tid('button-configure-workflow')).click()
    await expect(page.locator(tid('button-import-workflow'))).toHaveCount(0)
  })
})
