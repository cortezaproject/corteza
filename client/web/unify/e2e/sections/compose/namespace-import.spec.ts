import type { Page } from '@playwright/test'
import { appReady, expect, shot, test, watchForCrashes } from '../../fixtures'
import type { Api } from '../../fixtures'

// Importing a namespace file under the short name of a namespace that is
// already here: the importer reviews what the file would do, updates the
// namespace in place, and removes what the file left out only when asked.
//
// The file is the export of a second namespace made through the API, so it
// carries that namespace's IDs, as a file from another instance would.

const STAMP = Date.now()
const SOURCE = `e2e_import_source_${STAMP}`
const TARGET = `e2e_import_target_${STAMP}`

const field = (name: string) => ({ name, kind: 'String', label: name })

async function namespaceWith(api: Api, slug: string, modules: Record<string, string[]>) {
  const ns = await api.compose('namespaceCreate', { name: slug, slug, enabled: true, meta: {} })
  for (const [handle, fields] of Object.entries(modules)) {
    await api.compose('moduleCreate', {
      namespaceID: ns.namespaceID,
      name: handle,
      handle,
      meta: {},
      fields: fields.map(field),
    })
  }
  return ns.namespaceID as string
}

// The namespace's export, as the bytes the importer is given
async function exported(api: Api, namespaceID: string): Promise<Buffer> {
  const b64 = await api.page.evaluate(async namespaceID => {
    const compose = (document.querySelector('#app') as any).__vue_app__.config.globalProperties
      .$ComposeAPI
    const rsp = await fetch(
      compose.baseURL + compose.namespaceExportEndpoint({ namespaceID, filename: 'release' }),
      { headers: { Authorization: `Bearer ${compose.accessTokenFn()}` } },
    )
    const bytes = new Uint8Array(await rsp.arrayBuffer())
    let bin = ''
    bytes.forEach(b => (bin += String.fromCharCode(b)))
    return btoa(bin)
  }, namespaceID)
  return Buffer.from(b64, 'base64')
}

async function held(api: Api, namespaceID: string): Promise<string[]> {
  const { set } = await api.compose('moduleList', { namespaceID })
  return set
    .flatMap((m: any) => [m.handle, ...m.fields.map((f: any) => `${m.handle}.${f.name}`)])
    .sort()
}

// Opens the importer on the namespace list and takes the file to its review
async function review(page: Page, file: Buffer, slug = TARGET) {
  await page.goto('/compose/namespaces')
  await appReady(page)
  await page.getByRole('button', { name: 'Import', exact: true }).first().click()
  await page
    .locator('input[type="file"]')
    .setInputFiles({ name: 'release.zip', mimeType: 'application/zip', buffer: file })
  await page.locator('#import-name').fill(slug)
  await page.locator('#import-slug').fill(slug)
  await page.locator('[data-test-id="namespace-import-review-button"]').click()
  await expect(page.locator('[data-test-id="namespace-import-review"]')).toBeVisible()
}

test.describe.serial('namespace import into a namespace that is already here', () => {
  let sourceID = ''
  let targetID = ''
  let file: Buffer

  test.beforeAll(async ({ api }) => {
    sourceID = await namespaceWith(api, SOURCE, { deal: ['title'], invoice: ['total'] })
    targetID = await namespaceWith(api, TARGET, {
      deal: ['title', 'old_stage'],
      legacy_notes: ['body'],
    })
    file = await exported(api, sourceID)
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    for (const namespaceID of [sourceID, targetID]) {
      if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
    }
  })

  test('the review lists what the file adds, updates and leaves out, and keeps the rest', async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await review(page, file)

    await expect(page.locator('[data-test-id="namespace-import-target"]')).toContainText(
      'is already here',
    )
    await expect(page.locator('[data-test-id="namespace-import-creates"]')).toContainText(
      `module ${TARGET}/invoice`,
    )
    await expect(page.locator('[data-test-id="namespace-import-updates"]')).toContainText(
      `module ${TARGET}/deal`,
    )
    const leftovers = page.locator('[data-test-id="namespace-import-leftovers"]')
    await expect(leftovers).toContainText(`field ${TARGET}/deal.old_stage`)
    await expect(leftovers).toContainText(`module ${TARGET}/legacy_notes`)

    await shot(page, 'namespace-import-review')

    // Reviewing wrote nothing
    expect(await held(api, targetID)).toEqual(
      ['deal', 'deal.old_stage', 'deal.title', 'legacy_notes', 'legacy_notes.body'].sort(),
    )

    await page.locator('[data-test-id="namespace-import-run"]').click()
    await expect(page.locator('[data-test-id="namespace-import-review"]')).toBeHidden({
      timeout: 30000,
    })
    await expect
      .poll(() => held(api, targetID), { timeout: 30000 })
      .toEqual(
        [
          'deal',
          'deal.old_stage',
          'deal.title',
          'invoice',
          'invoice.total',
          'legacy_notes',
          'legacy_notes.body',
        ].sort(),
      )
    expect(crashes).toEqual([])
  })

  test('ticking the removal takes out what the file does not carry', async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    await review(page, file)

    await expect(page.locator('[data-test-id="namespace-import-creates"]')).toHaveCount(0)
    await page.locator('[data-test-id="namespace-import-prune"]').click()
    await shot(page, 'namespace-import-prune')
    await page.locator('[data-test-id="namespace-import-run"]').click()

    await expect
      .poll(() => held(api, targetID), { timeout: 30000 })
      .toEqual(['deal', 'deal.title', 'invoice', 'invoice.total'].sort())
    expect(crashes).toEqual([])
  })

  test('a block naming an agent that is not here holds the import until it is let through', async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    const slug = `e2e_import_unresolved_${STAMP}`
    const withAgent = await namespaceWith(api, `${slug}_source`, {})
    let imported = ''
    try {
      await api.compose('pageCreate', {
        namespaceID: withAgent,
        title: 'Desk',
        handle: 'desk',
        blocks: [
          {
            blockID: '1',
            kind: 'AgentChat',
            title: 'Ask',
            options: { defaultAgentID: '424242424242424242' },
            xywh: [0, 0, 12, 10],
          },
        ],
      })

      await review(page, await exported(api, withAgent), slug)
      await expect(page.locator('[data-test-id="namespace-import-target"]')).toContainText(
        'makes a new namespace',
      )
      await expect(page.locator('[data-test-id="namespace-import-unresolved"]')).toContainText(
        'agent "424242424242424242"',
      )
      const run = page.locator('[data-test-id="namespace-import-run"]')
      await expect(run).toBeDisabled()

      await page.locator('[data-test-id="namespace-import-allow-unresolved"]').click()
      await expect(run).toBeEnabled()
      await run.click()

      await expect
        .poll(
          async () => {
            const { set } = await api.compose('namespaceList', { slug })
            imported = set[0]?.namespaceID || ''
            return imported
          },
          { timeout: 30000 },
        )
        .not.toBe('')
      expect(crashes).toEqual([])
    } finally {
      for (const namespaceID of [withAgent, imported]) {
        if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
      }
    }
  })
})
