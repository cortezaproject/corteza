import { appFrame, expect, test } from '../../fixtures'

// A custom application renders inside the two-frame sandbox at /app/:id
// (contract: sections/app/app.intent.md). The spec makes the two custom
// applications it opens, listed in the app menu, and removes them after.

const STAMP = Date.now()
const SOURCE = (n: string) => `<title>${n}</title><p id="hello">hello from ${n}</p>`

const apps: string[] = []

test.beforeAll(async ({ api }) => {
  for (const n of ['first', 'second']) {
    const name = `e2e-app-${n}-${STAMP}`
    const created = await api.system('applicationCreate', {
      name,
      enabled: true,
      unify: { name, listed: true, url: '', kind: 'custom' },
    })
    // The menu opens an app by its URL; a custom one lives at app/<its ID>.
    await api.system('applicationUpdate', {
      applicationID: created.applicationID,
      name,
      enabled: true,
      unify: { name, listed: true, url: `app/${created.applicationID}`, kind: 'custom' },
    })
    await api.system('applicationSourceSet', {
      applicationID: created.applicationID,
      source: SOURCE(name),
    })
    apps.push(created.applicationID)
  }
})

test.afterAll(async ({ api }) => {
  for (const applicationID of apps) {
    await api.system('applicationDelete', { applicationID }).catch(() => {})
  }
})

test('a custom application renders inside the sandbox and cannot reach the network', async ({
  page,
}) => {
  const refusals: string[] = []
  page.on('console', m => {
    if (/Content Security Policy/.test(m.text())) refusals.push(m.text())
  })

  await page.goto(`/app/${apps[0]}`)
  const inner = appFrame(page)
  await expect(inner.locator('body')).toBeVisible()

  // The outer document is what pins the inner one in place.
  const outerSrcdoc = await page.locator('iframe[srcdoc]').first().getAttribute('srcdoc')
  expect(outerSrcdoc).toContain(`content="frame-src 'none'"`)
  expect(outerSrcdoc).toContain(`connect-src 'none'`)

  await inner.locator('body').evaluate(() => fetch('http://127.0.0.1:9/leak').catch(() => {}))
  await expect.poll(() => refusals.length).toBeGreaterThan(0)
  expect(refusals.join('\n')).toContain(`connect-src 'none'`)
})

// The refusal lands on the home page, whose app list is where the second
// half starts.
test('an application that is not a custom one is refused, and going from one custom application straight to another shows the second', async ({
  page,
}) => {
  await page.goto('/app/999')
  await expect(page).toHaveURL(/\/\?denied=app$/)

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

// A page that declares full screen opens without the topbar, its frame at the
// top of the window; switched off again, the topbar is back.
test('a custom application declared full screen opens without the topbar', async ({
  page,
  api,
}) => {
  const applicationID = apps[1]
  const declare = (fullscreen: boolean) =>
    api.system('applicationSourceSet', {
      applicationID,
      source: SOURCE(`e2e-app-second-${STAMP}`),
      fullscreen,
    })

  await declare(true)
  try {
    await page.goto(`/app/${applicationID}`)
    await expect(appFrame(page).locator('#hello')).toBeVisible()
    await expect(page.locator('#topbar-title')).toHaveCount(0)
    const box = await page.locator('iframe[srcdoc]').first().boundingBox()
    expect(box?.y).toBe(0)
  } finally {
    await declare(false)
  }

  await page.reload()
  await expect(appFrame(page).locator('#hello')).toBeVisible()
  await expect(page.locator('#topbar-title')).toBeVisible()
})
