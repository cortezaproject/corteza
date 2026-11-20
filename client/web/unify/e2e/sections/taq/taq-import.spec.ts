import type { Page } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'
import type { Api } from '../../fixtures'

// The TAQ list exports a TAQ outside a project through the export dialog,
// which downloads a bundle, and imports that bundle through the import
// dialog. Imported again with "Add a copy", the TAQ is added next to the one
// that is here, under <handle>_copy, with its trigger.

const STAMP = Date.now()
const HANDLE = `e2e_taq_transfer_${STAMP}`
const NAME = `E2E TAQ transfer ${STAMP}`

const tid = (id: string) => `[data-test-id="${id}"]`

async function byHandle(api: Api, handle: string) {
  const { set } = await api.automation('ngAutomationList', { query: handle, disabled: 1 })
  return (set || []).filter((a: any) => a.handle === handle)
}

// Opens the TAQ list narrowed to the TAQ made here
async function openList(page: Page) {
  await page.goto('/taq')
  await appReady(page)
  await page.locator('[data-toolbar-part="actions"] input').fill(NAME)
  await expect(page.getByRole('row').filter({ hasText: NAME })).toHaveCount(1, { timeout: 15000 })
}

test.describe.serial('TAQ export and import', () => {
  let file = ''
  let taqID = ''

  test.beforeAll(async ({ api }) => {
    const created = await api.automation('ngAutomationCreate', {
      handle: HANDLE,
      meta: { short: NAME, description: '' },
      enabled: true,
      triggers: [
        {
          triggerID: '1',
          handle: 'trigger_1',
          meta: { short: 'Manual' },
          enabled: true,
          resourceType: 'compose:record',
          eventType: 'onManual',
          constraints: [],
        },
      ],
      steps: [
        { stepID: '2', handle: 'step_2', kind: 'termination', ref: 'termination', arguments: [] },
      ],
      paths: [{ parentID: '1', childID: '2' }],
    })
    taqID = created.automationID
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    for (const handle of [HANDLE, `${HANDLE}_copy`]) {
      for (const a of await byHandle(api, handle).catch(() => [])) {
        await api.automation('ngAutomationDelete', { automationID: a.automationID }).catch(() => {})
      }
    }
  })

  test('Export in the row menu opens the export dialog, which downloads the bundle', async ({
    page,
  }, testInfo) => {
    await openList(page)
    await page.getByRole('row').filter({ hasText: NAME }).locator('.row-action-btn').click()
    await page.getByRole('menuitem', { name: 'Export' }).click()

    const dialog = page.locator(tid('export-dialog'))
    await expect(dialog.locator(`[data-part="hold"][data-handle="${HANDLE}"]`)).toBeVisible()
    await expect(dialog.locator(`${tid('export-depth')} [data-choice]`)).toHaveCount(2)
    await expect(dialog.locator(tid('export-secrets'))).toBeVisible()
    await expect(page.locator(tid('export-submit'))).toBeEnabled()
    await page.screenshot({ path: testInfo.outputPath('taq-export-dialog.png') })

    const download = page.waitForEvent('download')
    await page.locator(tid('export-submit')).click()
    const bundle = await download
    expect(bundle.suggestedFilename()).toMatch(/\.zip$/)
    file = testInfo.outputPath('taq.zip')
    await bundle.saveAs(file)
  })

  test('the builder exports the TAQ that is open in it', async ({ page }, testInfo) => {
    await page.goto(`/taq/builder/${taqID}`)
    await page.locator(tid('taq-export')).click()

    const dialog = page.locator(tid('export-dialog'))
    await expect(dialog.locator(`[data-part="hold"][data-handle="${HANDLE}"]`)).toBeVisible()
    await expect(dialog.locator(tid('export-unsaved'))).toHaveCount(0)
    await expect(page.locator(tid('export-submit'))).toBeEnabled()
    await page.screenshot({ path: testInfo.outputPath('taq-builder-export.png') })
  })

  test('the bundle comes back in as a copy next to the TAQ that is here', async ({
    page,
    api,
  }, testInfo) => {
    expect(file).not.toBe('')
    await openList(page)
    await page.locator(tid('button-import-taq')).click()
    await page.locator(`${tid('import-dialog')} input[type="file"]`).setInputFiles(file)

    const item = (handle: string) =>
      page.locator(`${tid('import-items')} [data-part="item"][data-handle="${handle}"]`)
    await expect(item(HANDLE)).toContainText('Update')
    await page.locator(`${tid('import-on-existing')} [data-choice="copy"]`).click()
    await expect(item(`${HANDLE}_copy`)).toContainText('Add a copy')
    await expect(
      page.locator(`${tid('import-on-existing')} [data-choice="copy"] input`),
    ).toBeChecked()
    // the chosen card's colour settles before the picture is taken
    await page.waitForTimeout(300)
    await page.screenshot({ path: testInfo.outputPath('taq-import-plan.png') })

    await page.locator(tid('import-apply')).click()
    await expect(page.locator(tid('import-result-copy'))).toContainText('1 added as a copy', {
      timeout: 30000,
    })

    const copies = await byHandle(api, `${HANDLE}_copy`)
    expect(copies).toHaveLength(1)
    expect(copies[0].triggers).toHaveLength(1)
    expect(await byHandle(api, HANDLE)).toHaveLength(1)
  })
})
