import { readFileSync } from 'node:fs'
import type { Page } from '@playwright/test'
import { appReady, expect, shot, test, watchForCrashes } from '../../fixtures'
import type { Api } from '../../fixtures'

// Importing a file into a namespace that is already here: the import dialog
// plans what the file would do before anything is written, updates the
// namespace in place, and deletes what the file no longer holds only when
// asked. A reference nothing holds stops the import until it is let through.
// The namespace's own Export opens the export dialog and downloads a bundle.
//
// The file is envoy YAML naming the namespace and its modules by handle, as a
// file written on another instance carries no IDs from this one.

const STAMP = Date.now()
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

// A namespace with modules, as the YAML an export writes
const yamlOf = (slug: string, modules: Record<string, string[]>) =>
  [
    'namespace:',
    `  ${slug}:`,
    `    name: ${slug}`,
    '    enabled: true',
    '    modules:',
    ...Object.entries(modules).flatMap(([handle, fields]) => [
      `      ${handle}:`,
      `        name: ${handle}`,
      '        fields:',
      ...fields.flatMap(f => [`          ${f}:`, `            title: ${f}`]),
    ]),
  ].join('\n')

async function held(api: Api, namespaceID: string): Promise<string[]> {
  const { set } = await api.compose('moduleList', { namespaceID })
  return set
    .flatMap((m: any) => [m.handle, ...m.fields.map((f: any) => `${m.handle}.${f.name}`)])
    .sort()
}

const tid = (id: string) => `[data-test-id="${id}"]`
const item = (page: Page, handle: string) =>
  page.locator(`${tid('import-items')} [data-part="item"][data-handle="${handle}"]`)

// Opens the import dialog on the namespace list and takes the file to its plan
async function plan(page: Page, text: string) {
  await page.goto('/compose/namespaces')
  await appReady(page)
  await page.locator(tid('namespace-import')).first().click()
  await page.locator(`${tid('import-dialog')} input[type="file"]`).setInputFiles({
    name: 'release.yaml',
    mimeType: 'application/yaml',
    buffer: Buffer.from(text),
  })
  await expect(page.locator(tid('import-plan-step'))).toBeVisible()
}

test.describe.serial('namespace import into a namespace that is already here', () => {
  let targetID = ''
  let bundle = Buffer.alloc(0)
  const file = yamlOf(TARGET, { deal: ['title'], invoice: ['total'] })

  test.beforeAll(async ({ api }) => {
    targetID = await namespaceWith(api, TARGET, {
      deal: ['title', 'old_stage'],
      legacy_notes: ['body'],
    })
  })

  test.afterAll(async ({ api }) => {
    // Best-effort: an e2e leftover is noise, not a failure.
    if (targetID) await api.compose('namespaceDelete', { namespaceID: targetID }).catch(() => {})
  })

  test('the plan lists what the file adds and updates, and keeps the rest', async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await plan(page, file)

    await expect(item(page, TARGET)).toContainText('Update')
    await expect(item(page, `${TARGET}/invoice`)).toContainText('Create')
    await expect(item(page, `${TARGET}/deal`)).toContainText('Update')
    const leftovers = page.locator(tid('import-leftovers'))
    await expect(leftovers).toContainText(`field ${TARGET}/deal.old_stage`)
    await expect(leftovers).toContainText(`module ${TARGET}/legacy_notes`)
    await expect(
      page.locator(`${tid('import-leftovers')} input[type="checkbox"]`),
    ).not.toBeChecked()

    await shot(page, 'namespace-import-plan')

    // Planning wrote nothing
    expect(await held(api, targetID)).toEqual(
      ['deal', 'deal.old_stage', 'deal.title', 'legacy_notes', 'legacy_notes.body'].sort(),
    )

    await page.locator(tid('import-apply')).click()
    await expect(page.locator(tid('import-result-step'))).toBeVisible({ timeout: 30000 })
    await expect(page.locator(tid('import-result-create'))).toContainText('1 created')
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

  test('ticking the removal deletes what the file does not hold', async ({ page, api }) => {
    const crashes = watchForCrashes(page)
    await plan(page, file)

    await expect(item(page, `${TARGET}/invoice`)).toContainText('Update')
    await page.locator(`${tid('import-prune')}`).click()
    await expect(page.locator(`${tid('import-leftovers')} input[type="checkbox"]`)).toBeChecked()
    await shot(page, 'namespace-import-prune')
    await page.locator(tid('import-apply')).click()
    await expect(page.locator(tid('import-result-step'))).toBeVisible({ timeout: 30000 })

    await expect
      .poll(() => held(api, targetID), { timeout: 30000 })
      .toEqual(['deal', 'deal.title', 'invoice', 'invoice.total'].sort())
    expect(crashes).toEqual([])
  })

  test('closing the dialog discards the import and writes nothing', async ({ page, api }) => {
    const discarded = page.waitForRequest(
      r => r.method() === 'DELETE' && /\/system\/import\/\d+$/.test(r.url()),
    )
    await plan(page, yamlOf(TARGET, { deal: ['title', 'added_later'] }))
    await page.locator(tid('import-cancel')).click()
    await discarded
    await expect(page.locator(tid('import-dialog'))).toBeHidden()
    expect(await held(api, targetID)).toEqual(['deal', 'deal.title', 'invoice', 'invoice.total'])
  })

  test("the namespace's Export downloads a bundle of what the plan lists", async ({ page }) => {
    await page.goto('/compose/namespaces')
    await appReady(page)
    await page.locator(tid('namespace-view-cards')).click()
    // A popup menu closes on a scroll of the list, and the scroll that brings
    // its button into view lands a frame after the click: scroll first.
    const menuButton = page.locator(
      `${tid(`namespace-card-${targetID}`)} ${tid('namespace-card-menu')}`,
    )
    await menuButton.scrollIntoViewIfNeeded()
    await page.evaluate(
      () => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))),
    )
    await menuButton.click()
    await page.locator('.p-menu-item', { hasText: 'Export' }).first().click()

    const dialog = page.locator(tid('export-dialog'))
    await expect(dialog.locator('[data-part="hold"]')).toHaveCount(3)
    await expect(
      dialog.locator(`[data-part="hold"][data-handle="${TARGET}/invoice"]`),
    ).toBeVisible()
    await expect(
      dialog.locator(`[data-part="hold"][data-handle="${TARGET}"] input[type="checkbox"]`),
    ).toBeDisabled()

    // the dialog opens the bundle's address, and the download lands on the page
    const download = page.waitForEvent('download')
    await page.locator(tid('export-submit')).click()
    expect((await download).suggestedFilename()).toMatch(/^namespace-.+\.zip$/)
    await expect(dialog).toBeHidden()
    bundle = readFileSync(await (await download).path())
  })

  test('a bundle of the whole namespace lists what is here beyond it, and removes it when asked', async ({
    page,
    api,
  }) => {
    expect(bundle.length).toBeGreaterThan(0)
    const crashes = watchForCrashes(page)
    await api.compose('moduleCreate', {
      namespaceID: targetID,
      name: 'added_after',
      handle: 'added_after',
      meta: {},
      fields: [field('body')],
    })

    await page.goto('/compose/namespaces')
    await appReady(page)
    await page.locator(tid('namespace-import')).first().click()
    await page.locator(`${tid('import-dialog')} input[type="file"]`).setInputFiles({
      name: 'release.zip',
      mimeType: 'application/zip',
      buffer: bundle,
    })
    await expect(page.locator(tid('import-plan-step'))).toBeVisible()

    const leftovers = page.locator(tid('import-leftovers'))
    await expect(leftovers).toContainText(`module ${TARGET}/added_after`)
    await page.locator(tid('import-prune')).click()
    await shot(page, 'namespace-import-bundle-prune')
    await page.locator(tid('import-apply')).click()
    await expect(page.locator(tid('import-result-step'))).toBeVisible({ timeout: 30000 })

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
    let imported = ''
    try {
      await plan(
        page,
        [
          'namespace:',
          `  ${slug}:`,
          `    name: ${slug}`,
          '    enabled: true',
          '    pages:',
          '      desk:',
          '        title: Desk',
          '        blocks:',
          '          - kind: AgentChat',
          '            title: Ask',
          '            options:',
          '              defaultAgentID: "424242424242424242"',
          '            xywh: [0, 0, 12, 10]',
        ].join('\n'),
      )

      await expect(page.locator(tid('import-refusals'))).toContainText('agent "424242424242424242"')
      const run = page.locator(tid('import-apply'))
      await expect(run).toBeDisabled()

      await page.locator(`${tid('import-unresolved')} ${tid('import-allow-unresolved')}`).click()
      await expect(item(page, slug)).toContainText('Create')
      await expect(run).toBeEnabled()
      await run.click()
      await expect(page.locator(tid('import-result-step'))).toBeVisible({ timeout: 30000 })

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
      if (imported) await api.compose('namespaceDelete', { namespaceID: imported }).catch(() => {})
    }
  })
})

// A namespace without a slug is found by its name, and the import waits until
// the person says whether it is the same one
test.describe.serial('a namespace without a slug, matched by name', () => {
  const NAME = `E2E Validation ${STAMP}`
  let hereID = ''

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: NAME,
      slug: '',
      enabled: true,
      meta: {},
    })
    hereID = ns.namespaceID
    await api.compose('moduleCreate', {
      namespaceID: hereID,
      name: 'Check',
      handle: 'check',
      meta: {},
      fields: [field('title')],
    })
  })

  test.afterAll(async ({ api }) => {
    if (hereID) await api.compose('namespaceDelete', { namespaceID: hereID }).catch(() => {})
  })

  test('asks whether it is the same one, and leaving it keeps the one here', async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    // the file another instance wrote names it by that instance's ID
    await plan(
      page,
      [
        'namespace:',
        '  - id: 9123456789012345',
        `    name: ${NAME}`,
        '    enabled: true',
        '    meta: { subtitle: From the file }',
        '    module:',
        '      - handle: check',
        '        name: Check',
        '        namespaceID: "9123456789012345"',
      ].join('\n'),
    )

    const notice = page.locator(tid('import-name-matches'))
    await expect(notice).toContainText('1 resource matched by name')
    const choice = page.locator(tid('import-name-match-namespace'))
    await expect(choice).toBeVisible()
    await expect(choice.locator('[aria-checked="true"]')).toHaveCount(0)
    await expect(page.locator(tid('import-name-match-pending'))).toBeVisible()
    await expect(page.locator(tid('import-apply'))).toBeDisabled()
    await shot(page, 'namespace-import-name-match')

    await choice.getByText('Leave it').click()
    await expect(notice).toBeHidden()
    await expect(page.locator(tid('import-apply'))).toBeEnabled()
    await page.locator(tid('import-apply')).click()
    await expect(page.locator(tid('import-result-step'))).toBeVisible({ timeout: 30000 })

    const { set } = await api.compose('namespaceList', { query: NAME })
    const named = set.filter((ns: any) => ns.name === NAME)
    expect(named.map((ns: any) => ns.namespaceID)).toEqual([hereID])
    expect(named[0].meta?.subtitle || '').toBe('')
    expect(await held(api, hereID)).toEqual(['check', 'check.title'])
    expect(crashes).toEqual([])
  })
})
