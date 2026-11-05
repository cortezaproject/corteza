import type { Page } from '@playwright/test'
import { appReady, expect, test } from '../../fixtures'

// Contract under test: Compose's drawer folds a page's subpages behind a
// chevron at the end of its row. They start folded, except on the way to the
// open page; the chevron folds and unfolds without leaving the page, and a
// search unfolds what it finds. The namespace switcher sits on the search
// box's edge, with editing the namespace in its dropdown. The namespace made
// here is deleted in `afterAll`.

const STAMP = Date.now()
const SLUG = `e2e_fold_${STAMP}`
const NAME = `e2e fold ${STAMP}`

let namespaceID = ''
let parentID = ''
let childID = ''

const row = (page: Page, key: string) =>
  page.locator(`[data-nav-group="pages"] [data-nav-item="${key}"]`)
const chevron = (page: Page, key: string) =>
  page.locator(`[data-nav-group="pages"] [data-nav-item="${key}"] + [data-nav-part="toggle"]`)

test.beforeAll(async ({ api }) => {
  namespaceID = (
    await api.compose('namespaceCreate', { name: NAME, slug: SLUG, enabled: true, meta: {} })
  ).namespaceID
  parentID = (
    await api.compose('pageCreate', {
      namespaceID,
      title: 'Fold parent',
      visible: true,
      blocks: [],
    })
  ).pageID
  childID = (
    await api.compose('pageCreate', {
      namespaceID,
      selfID: parentID,
      title: 'Fold child',
      visible: true,
      blocks: [],
    })
  ).pageID
})

test.afterAll(async ({ api }) => {
  if (namespaceID) await api.compose('namespaceDelete', { namespaceID }).catch(() => {})
})

test('subpages start folded and the chevron unfolds them in place', async ({ page }) => {
  await page.goto(`/compose/namespace/${SLUG}/pages/${parentID}`)
  await appReady(page)
  await expect(row(page, parentID)).toHaveAttribute('aria-current', 'page', { timeout: 30000 })
  await expect(row(page, childID)).toHaveCount(0)
  await expect(chevron(page, parentID)).toHaveAttribute('aria-expanded', 'false')

  await chevron(page, parentID).click()
  await expect(row(page, childID)).toBeVisible()
  await expect(chevron(page, parentID)).toHaveAttribute('aria-expanded', 'true')
  await expect(page).toHaveURL(new RegExp(`/pages/${parentID}$`))

  await chevron(page, parentID).click()
  await expect(row(page, childID)).toHaveCount(0)
})

test('the open subpage keeps its parent unfolded, and search unfolds a match', async ({ page }) => {
  await page.goto(`/compose/namespace/${SLUG}/pages/${childID}`)
  await appReady(page)
  await expect(row(page, childID)).toHaveAttribute('aria-current', 'page', { timeout: 30000 })

  await page.goto(`/compose/namespace/${SLUG}/pages/${parentID}`)
  await appReady(page)
  await expect(row(page, childID)).toHaveCount(0, { timeout: 30000 })
  await page.locator('[data-testid="grouped-nav-search"] input').fill('child')
  await expect(row(page, childID)).toBeVisible()
})

test('the namespace switcher lines up with the search, and edits from its dropdown', async ({
  page,
}) => {
  await page.goto(`/compose/namespace/${SLUG}/pages/${parentID}`)
  await appReady(page)
  const select = page.locator('#namespace-selector')
  const search = page.locator('[data-testid="grouped-nav-search"]')
  await expect(select).toBeVisible({ timeout: 30000 })
  const edges = async () => {
    const [a, b] = [await select.boundingBox(), await search.boundingBox()]
    return Math.abs(a!.x - b!.x) <= 1 && Math.abs(a!.width - b!.width) <= 1
  }
  await expect.poll(edges).toBe(true)

  await select.click()
  await page.locator('[data-testid="namespace-edit"]').click()
  await expect(page).toHaveURL(new RegExp(`/namespaces/edit/${SLUG}`))
})
