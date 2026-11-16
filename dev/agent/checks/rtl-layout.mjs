// Where the shell's side panels sit and how they resize, left to right and
// right to left: the app sidebar on the start side with the content beside it,
// the end-side sidebars and the dependency graph sized from the edge they hang
// on.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/rtl-layout.mjs
import { drive, check } from '../drive.mjs'

const PROJECT = '/projects/517251504749215745/build/permissions'

const box = (page, selector) =>
  page
    .locator(selector)
    .first()
    .evaluate(e => {
      const r = e.getBoundingClientRect()
      return { left: Math.round(r.left), right: Math.round(r.right), width: Math.round(r.width) }
    })

// Drags a handle `by` pixels toward the page's start, which widens a panel
// hanging on the end edge.
async function dragTowardStart(page, handle, by, rtl) {
  const h = await box(page, handle)
  const y = 400
  const x = Math.round((h.left + h.right) / 2)
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(rtl ? x + by : x - by, y)
  await page.mouse.up()
  await page.waitForTimeout(300)
}

for (const [locale, rtl] of [
  ['en-US', false],
  ['ar', true],
]) {
  drive(
    `the shell's side panels sit and resize from the right edges (${locale})`,
    async p => {
      const page = p.raw
      await p.open('/admin/system/users')
      await page.waitForSelector('[data-testid="app-sidebar"]')
      await page.waitForTimeout(800)
      check(
        'the page runs in the locale direction',
        (await page.evaluate(() => document.dir || document.documentElement.dir)) ===
          (rtl ? 'rtl' : 'ltr'),
      )

      const vw = await page.evaluate(() => window.innerWidth)
      const side = await box(page, '[data-testid="app-sidebar"]')
      const topbar = await box(page, 'header')
      check(
        'the app sidebar is on the start side',
        rtl ? side.right >= vw - 1 : side.left <= 1,
        JSON.stringify(side),
      )
      check(
        'the content sits beside it, not under it',
        rtl ? topbar.right <= side.left + 1 : topbar.left >= side.right - 1,
        JSON.stringify({ side, topbar }),
      )

      await page.locator('[data-test-id="app-selector"]').click()
      await page.waitForSelector('.right-sidebar .resize-handle')
      await page.waitForTimeout(600)
      const before = await box(page, '.right-sidebar')
      check(
        'the app list hangs on the end edge',
        rtl ? before.left < vw / 2 : before.right > vw / 2,
        JSON.stringify(before),
      )
      await dragTowardStart(page, '.right-sidebar .resize-handle', 120, rtl)
      const after = await box(page, '.right-sidebar')
      check(
        'dragging its handle 120px toward the start widens it by about that',
        Math.abs(after.width - before.width - 120) <= 25,
        JSON.stringify({ before: before.width, after: after.width }),
      )
      await page.keyboard.press('Escape')

      await p.open(PROJECT)
      await page
        .getByRole('button', { name: /Dependency graph/ })
        .first()
        .click()
      await page.waitForSelector('[data-test-id="dependency-graph-resize"]')
      await page.waitForTimeout(500)
      const g0 = await box(page, '[data-test-id="dependency-graph"]')
      await dragTowardStart(page, '[data-test-id="dependency-graph-resize"]', 80, rtl)
      const g1 = await box(page, '[data-test-id="dependency-graph"]')
      check(
        'dragging the dependency graph handle 80px toward the start widens it by about that',
        Math.abs(g1.width - g0.width - 80) <= 25,
        JSON.stringify({ before: g0, after: g1 }),
      )
    },
    { locale },
  )
}
