// Whether the webapp runs in the system locale's direction: right to left
// under an Arabic browser, left to right otherwise, with directional icons
// mirrored and code, flow canvases and charts kept left to right.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/rtl.mjs
//
// Each check sets its own browser locale, so the run needs no --locale. The
// profile language stays English throughout: direction must not follow it.
import { drive, check } from '../drive.mjs'

const page = p => p.raw

async function html(p) {
  return page(p).evaluate(() => ({
    dir: document.documentElement.dir,
    lang: document.documentElement.lang,
    direction: getComputedStyle(document.body).direction,
  }))
}

drive(
  'an Arabic system locale runs the page right to left',
  async p => {
    await p.open('/')
    const got = await html(p)
    check('<html dir> is rtl', got.dir === 'rtl', JSON.stringify(got))
    check('the body computes rtl', got.direction === 'rtl', JSON.stringify(got))
    check('<html lang> is the profile language', got.lang === 'en', JSON.stringify(got))
  },
  { locale: 'ar' },
)

drive(
  'an English system locale runs the page left to right',
  async p => {
    await p.open('/')
    const got = await html(p)
    check('<html dir> is ltr', got.dir === 'ltr', JSON.stringify(got))
    check('the body computes ltr', got.direction === 'ltr', JSON.stringify(got))
  },
  { locale: 'en-US' },
)

drive(
  'directional icons point the reading way',
  async p => {
    await p.open('/project')
    await page(p).waitForSelector('.pi-chevron-right', { timeout: 15000 })
    const scale = await page(p).evaluate(
      () => getComputedStyle(document.querySelector('.pi-chevron-right')).scale,
    )
    check('a chevron-right is mirrored', scale === '-1 1', `scale: ${scale}`)
    const neutral = await page(p).evaluate(() => {
      const el = document.querySelector('.pi-search, .pi-filter, .pi-plus')
      return el ? getComputedStyle(el).scale : 'missing'
    })
    check('a non-directional icon is left alone', neutral === 'none', `scale: ${neutral}`)
  },
  { locale: 'ar' },
)

drive(
  'a flow canvas stays left to right inside a right-to-left page',
  async p => {
    await p.open('/taq/builder')
    await page(p).waitForSelector('.vue-flow', { timeout: 15000 })
    const got = await page(p).evaluate(() => {
      const flow = document.querySelector('.vue-flow')
      // VueFlow's own CSS already computes ltr; the dir attribute is what
      // PrimeVue's :dir(rtl) rules and the icon mirroring match on.
      return {
        page: getComputedStyle(document.body).direction,
        flow: flow.matches(':dir(ltr)') ? 'ltr' : 'rtl',
      }
    })
    check('the page is rtl', got.page === 'rtl', JSON.stringify(got))
    check('the canvas matches :dir(ltr)', got.flow === 'ltr', JSON.stringify(got))
  },
  { locale: 'ar' },
)
