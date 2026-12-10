import { appReady, expect, test, watchForCrashes } from '../../fixtures'

// A page block is drawn as the console's panel: its own icon tile only when it
// has one, and an Appearance (Card, Card without border, Outline, None) picked
// in the block's General tab. Everything is created here and removed again in
// `afterAll`.

const STAMP = Date.now()
const SLUG = `e2e_block_card_${STAMP}`

test.describe('page block card', () => {
  let namespaceID = ''
  let pageID = ''

  test.beforeAll(async ({ api }) => {
    const ns = await api.compose('namespaceCreate', {
      name: SLUG,
      slug: SLUG,
      enabled: true,
      meta: {},
    })
    namespaceID = ns.namespaceID
    const pg = await api.compose('pageCreate', {
      namespaceID,
      title: 'Dashboard',
      handle: 'dashboard',
      visible: true,
      blocks: [
        {
          kind: 'Content',
          title: 'Notes',
          xywh: [0, 0, 24, 12],
          options: { body: '<p>Saved body</p>' },
          style: { wrap: { kind: 'card' } },
        },
      ],
    })
    pageID = pg.pageID
  })

  test.afterAll(async ({ api }) => {
    if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
  })

  test('an icon and an appearance picked in the builder are drawn and stored', async ({
    page,
    api,
  }) => {
    const crashes = watchForCrashes(page)
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.goto(`/compose/namespace/${SLUG}/admin/pages/${pageID}/builder`)
    await appReady(page)

    const canvasBlock = page.locator('.builder-grid-item .page-block')
    await expect(canvasBlock.locator('[data-block-part="title"]')).toHaveText('Notes')
    await expect(canvasBlock.locator('[data-block-part="icon"]')).toHaveCount(0)

    await page
      .locator('button[title]')
      .filter({ has: page.locator('.pi-pencil') })
      .first()
      .click()
    const dialog = page.locator('[role=dialog]').first()
    await dialog.getByRole('tab', { name: 'General' }).click()

    // The colour waits for an icon.
    await expect(dialog.locator('[data-test-id="block-color-teal"]')).toBeDisabled()
    await dialog.locator('[data-test-id="block-icon-chart-bar"]').click()
    await dialog.locator('[data-test-id="block-color-teal"]').click()
    await dialog.locator('[data-test-id="block-appearance-outline"]').click()
    await expect(dialog.locator('[data-test-id="block-appearance-outline"]')).toHaveAttribute(
      'aria-checked',
      'true',
    )

    // The preview draws the unsaved choice.
    await page.locator('[data-test-id="block-preview-show"]').click()
    const preview = page.locator('[data-test-id="block-preview"] .page-block')
    await expect(preview).toHaveAttribute('data-appearance', 'outline')
    await expect(preview.locator('[data-block-part="icon"] .pi-chart-bar')).toBeVisible()

    await dialog.getByRole('button', { name: 'Save', exact: true }).click()
    await expect(canvasBlock.locator('[data-block-part="icon"] .pi-chart-bar')).toBeVisible()
    await expect(canvasBlock).toHaveAttribute('data-appearance', 'outline')

    await expect(dialog).toHaveCount(0)
    await page
      .getByTestId('editor-actions')
      .getByRole('button', { name: 'Save', exact: true })
      .click()
    await expect
      .poll(async () => {
        const stored = await api.compose('pageRead', { namespaceID, pageID })
        const block = stored.blocks?.[0]
        return [block?.meta?.icon, block?.meta?.color, block?.style?.wrap?.kind]
      })
      .toEqual(['pi pi-chart-bar', 'teal', 'outline'])

    // The page itself draws the stored block.
    await page.goto(`/compose/namespace/${SLUG}/pages/${pageID}`)
    await appReady(page)
    const viewBlock = page.locator('.page-block').filter({ hasText: 'Notes' })
    await expect(viewBlock).toHaveAttribute('data-appearance', 'outline')
    await expect(viewBlock.locator('[data-block-part="icon"] .pi-chart-bar')).toBeVisible()

    expect(crashes).toEqual([])
  })
})
