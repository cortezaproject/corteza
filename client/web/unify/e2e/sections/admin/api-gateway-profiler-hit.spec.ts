import { expect, needs, test } from '../../fixtures'

// Contract under test: sections/admin/views/system/ApiGateway/Profiler — a
// profiled request opened from its route's list shows its method and URL, its
// headers and its body, opens its route, and copies as a cURL command.
//
// The route is created with the profiler on it and deleted afterwards, with
// its recorded requests purged. Where the profiler is off (APIGW_PROFILER_ENABLED)
// no request is recorded and the spec skips.

const STAMP = Date.now()
const ENDPOINT = `/e2e-hit-${STAMP}`
const BODY = { orderID: `E2E-${STAMP}`, items: [{ sku: 'MUG-01', qty: 2 }] }

let routeID = ''
let recorded = false

test.describe('profiler hit detail', () => {
  test.beforeAll(async ({ api }) => {
    const route = await api.system('apigwRouteCreate', {
      endpoint: ENDPOINT,
      method: 'POST',
      enabled: true,
      meta: { debug: false, async: false },
    })
    routeID = route.routeID
    await api.system('apigwFilterCreate', {
      routeID,
      ref: 'profiler',
      kind: 'prefilter',
      enabled: true,
      weight: '0',
      params: {},
    })

    const origin = await api.page.evaluate(
      () =>
        new URL(
          (document.querySelector('#app') as any).__vue_app__.config.globalProperties.$SystemAPI
            .baseURL,
          location.href,
        ).origin,
    )

    // The gateway picks a new route up shortly after it is saved.
    for (let i = 0; i < 20 && !recorded; i++) {
      const res = await api.page.request.post(`${origin}/api/gateway${ENDPOINT}?src=e2e`, {
        headers: { 'X-E2e-Source': 'webshop', 'Content-Type': 'application/json' },
        data: BODY,
      })
      if (res.status() !== 404) {
        const { set } = await api.system('apigwProfilerRoute', { routeID: btoa(ENDPOINT) })
        recorded = (set || []).length > 0
      }
      if (!recorded) await api.page.waitForTimeout(500)
    }
  })

  test.afterAll(async ({ api }) => {
    if (!routeID) return
    await api.system('apigwProfilerPurge', { routeID }).catch(() => {})
    await api.system('apigwRouteDelete', { routeID }).catch(() => {})
  })

  test('shows the request, its headers and its body, and replays it', async ({ page }) => {
    needs(recorded ? '' : 'the profiler records nothing on this stack')

    await page.goto(`/admin/system/api-gateway/profiler/${btoa(ENDPOINT)}`)
    await page.locator('tbody tr').first().click({ timeout: 30000 })

    const request = page.locator('[data-testid="profiler-hit-request"]')
    await expect(request).toContainText(`/api/gateway${ENDPOINT}?src=e2e`)
    await expect(request).toContainText('POST')
    await expect(page.locator('[data-testid="profiler-hit-headers"]')).toContainText(
      /X-E2e-Source\s*webshop/,
    )
    await expect(page.locator('[data-testid="profiler-hit-body"] .cm-content')).toContainText(
      `"orderID": "E2E-${STAMP}"`,
    )

    await page.evaluate(() => {
      ;(window as any).__copied = []
      navigator.clipboard.writeText = async (s: string) => {
        ;(window as any).__copied.push(s)
      }
    })
    await page.locator('[data-testid="profiler-hit-curl"]').click()
    await expect(page.getByText('Copied the request as a cURL command')).toBeVisible()
    const [curl] = await page.evaluate(() => (window as any).__copied as string[])
    expect(curl).toMatch(new RegExp(`^curl -X POST 'http[^']*/api/gateway${ENDPOINT}\\?src=e2e'`))
    expect(curl).toContain(`-H 'X-E2e-Source: webshop'`)
    expect(curl).toContain(`"orderID":"E2E-${STAMP}"`)

    // The route opens in a new tab; the hit stays where it is.
    const hitURL = page.url()
    const [tab] = await Promise.all([
      page.context().waitForEvent('page'),
      page.locator('[data-testid="profiler-hit-route"]').click(),
    ])
    await expect(tab).toHaveURL(new RegExp(`/admin/system/api-gateway/${routeID}`))
    expect(page.url()).toBe(hitURL)
    await tab.close()
  })
})
