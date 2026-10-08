import { expect, test, type Page } from '@playwright/test'

// A custom application renders inside the two-frame sandbox at /app/:id
// (contract: sections/app/app.intent.md). The spec makes the two custom
// applications it opens, listed in the app menu, and removes them after.

const BASE_URL = process.env.E2E_BASE_URL || 'http://localhost:5173'
const STORAGE_STATE = 'e2e/.auth/state.json'
const STAMP = Date.now()
const SOURCE = (n: string) => `<title>${n}</title><p id="hello">hello from ${n}</p>`

const apps: string[] = []

async function system(page: Page, fn: string, args: Record<string, unknown>) {
  await page.waitForFunction(() => (document.querySelector('#app') as any)?.__vue_app__)
  return page.evaluate(
    ({ fn, args }) =>
      (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$SystemAPI[fn](
        args,
      ),
    { fn, args },
  )
}

test.beforeAll(async ({ browser }) => {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
  try {
    const page = await context.newPage()
    await page.goto('/')
    for (const n of ['first', 'second']) {
      const name = `e2e-app-${n}-${STAMP}`
      const created = await system(page, 'applicationCreate', {
        name,
        enabled: true,
        unify: { name, listed: true, url: '', kind: 'custom' },
      })
      // The menu opens an app by its URL; a custom one lives at app/<its ID>.
      await system(page, 'applicationUpdate', {
        applicationID: created.applicationID,
        name,
        enabled: true,
        unify: { name, listed: true, url: `app/${created.applicationID}`, kind: 'custom' },
      })
      await system(page, 'applicationSourceSet', {
        applicationID: created.applicationID,
        source: SOURCE(name),
      })
      apps.push(created.applicationID)
    }
  } finally {
    await context.close()
  }
})

test.afterAll(async ({ browser }) => {
  const context = await browser.newContext({ baseURL: BASE_URL, storageState: STORAGE_STATE })
  try {
    const page = await context.newPage()
    await page.goto('/')
    for (const applicationID of apps) {
      await system(page, 'applicationDelete', { applicationID }).catch(() => {})
    }
  } finally {
    await context.close()
  }
})

const firstCustomAppHref = async () => `/app/${apps[0]}`

test('a custom application renders inside the sandbox', async ({ page }) => {
  const href = await firstCustomAppHref()

  await page.goto(href!)

  const outer = page.frameLocator('iframe[srcdoc]').first()
  const inner = outer.frameLocator('iframe[sandbox^="allow-scripts"]').first()
  await expect(inner.locator('body')).toBeVisible()

  // The outer document is what pins the inner one in place.
  const outerSrcdoc = await page.locator('iframe[srcdoc]').first().getAttribute('srcdoc')
  expect(outerSrcdoc).toContain(`content="frame-src 'none'"`)
  expect(outerSrcdoc).toContain(`connect-src 'none'`)
})

test('the app cannot reach the network', async ({ page }) => {
  const href = await firstCustomAppHref()

  const refusals: string[] = []
  page.on('console', m => {
    if (/Content Security Policy/.test(m.text())) refusals.push(m.text())
  })

  await page.goto(href!)
  const inner = page
    .frameLocator('iframe[srcdoc]')
    .first()
    .frameLocator('iframe[sandbox^="allow-scripts"]')
    .first()
  await expect(inner.locator('body')).toBeVisible()

  await inner.locator('body').evaluate(() => fetch('http://127.0.0.1:9/leak').catch(() => {}))
  await expect.poll(() => refusals.length).toBeGreaterThan(0)
  expect(refusals.join('\n')).toContain(`connect-src 'none'`)
})

test('an application that is not a custom one is refused', async ({ page }) => {
  await page.goto('/app/999')
  await expect(page).toHaveURL(/\/\?denied=app$/)
})

test('going from one custom application straight to another shows the second', async ({ page }) => {
  await page.goto('/')
  const [first, second] = apps.map(id => `/app/${id}`)
  const tile = page.locator(`a[href="${first}"]`).first()
  // The app list arrives after the shell; give it the time a slow stack needs.
  await tile.waitFor({ timeout: 10000 })

  // The app menu is a router push from one app to the other: the view is not
  // remounted in between, so the second has to load under it.
  await tile.click()
  await expect(page.locator('iframe[srcdoc]')).toBeVisible()
  const firstTitle = await page.locator('#topbar-title').innerText()

  await page.locator('[data-test-id="app-selector"]').click()
  await page.locator(`a[href="${second}"]`).last().click()

  await expect(page).toHaveURL(new RegExp(second!.replace(/\//g, '\\/') + '$'))
  await expect(page.locator('#topbar-title')).not.toHaveText(firstTitle)
  await expect(page.locator('iframe[srcdoc]')).toBeVisible()
})
