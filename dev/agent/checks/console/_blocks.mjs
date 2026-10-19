// What the page-block companion suites (blocks, blocks2, blocks3) share: the
// companion's controls, and — per suite, through `blocksSuite` — the state
// file, screenshots and the throwaway project's pages and layouts.
import { check } from '../../drive.mjs'
import { checkDir } from './_state.mjs'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { api, gone, holds, still, tid } from './_shared.mjs'

export const count = (page, sel) => page.raw.locator(sel).count()
export const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
export const title = page => text(page, tid('companion-title'))
export const hint = page => text(page, tid('companion-hint'))
export const numeric = id => /^[1-9]\d*$/.test(String(id || ''))

// JSON with every object's keys sorted, so stored options compare as written.
export const canon = v =>
  JSON.stringify(v, (k, x) =>
    x && typeof x === 'object' && !Array.isArray(x)
      ? Object.fromEntries(
          Object.keys(x)
            .sort()
            .map(key => [key, x[key]]),
        )
      : x,
  )

export const field = key => tid(`companion-field-${key}`)
export const select = key => `${field(key)} ${tid('companion-field-select')}`
export const fill = (page, key, value, tag = 'input') =>
  page.raw
    .locator(`${field(key)} ${tag}`)
    .first()
    .fill(value)
export const sw = key => tid(`companion-switch-${key}`)
export const switchOn = async (page, key) =>
  (await page.raw.locator(sw(key)).getAttribute('data-state')) === 'on'
export const flip = async (page, key) => {
  const was = await switchOn(page, key)
  await page.raw.locator(`${sw(key)} ${tid('companion-switch-toggle')}`).click()
  await holds(
    page,
    ([s, w]) => document.querySelector(s)?.getAttribute('data-state') === (w ? 'off' : 'on'),
    [sw(key), was],
  )
}
export const reviewValue = (page, key) =>
  text(page, `${tid(`companion-review-row-${key}`)} ${tid('companion-review-value')}`)
export const checkValue = (page, key) =>
  text(page, `${tid(`companion-check-${key}`)} ${tid('companion-check-value')}`)
export const shown = (page, sel) =>
  page.raw.evaluate(s => document.querySelector(s)?.textContent?.trim() || '', sel)
export const bodyHas = (page, ...res) =>
  holds(
    page,
    rs => rs.every(r => new RegExp(r).test(document.body.innerText)),
    res.map(r => r.source),
    20000,
  )

// The options a select offers, each with whether it can be picked; the
// overlay is closed again.
export async function optionsOf(page, sel) {
  await page.click(sel, { until: '.p-select-option' })
  const opts = await page.raw.evaluate(() =>
    [...document.querySelectorAll('.p-select-option')].map(o => [
      o.textContent.trim(),
      o.getAttribute('data-p-disabled') === 'true' || o.getAttribute('aria-disabled') === 'true',
    ]),
  )
  await page.raw.keyboard.press('Escape')
  await gone(page, '.p-select-overlay')
  return opts
}

export async function close(page) {
  await page.click(tid('companion-close'), { settle: 0 })
  await gone(page, tid('companion'))
}

// One suite's own state file, screenshots and project name, and the reads of
// its throwaway project's pages that go with them.
export function blocksSuite(dir, name) {
  const shots = `${checkDir()}/${dir}/shots`
  const file = `${checkDir()}/${dir}/${dir}.state.json`
  mkdirSync(shots, { recursive: true })

  const state = () => {
    try {
      return JSON.parse(readFileSync(file, 'utf8'))
    } catch {
      return {}
    }
  }
  const save = patch => writeFileSync(file, JSON.stringify({ ...state(), ...patch }))
  const ns = () => state().namespaceID
  const url = (pageID = '') =>
    `/projects/${state().projectID}/build/pages${pageID ? `?page=${pageID}` : ''}`
  const shot = (page, n) => page.raw.screenshot({ path: `${shots}/${n}.png` })

  const pageNow = id => {
    const p = api('GET', `/compose/namespace/${ns()}/page/${id}`)
    return { ...p, blocks: p.blocks || [] }
  }
  const pagesNow = () => api('GET', `/compose/namespace/${ns()}/page/?limit=500`).set
  const primaryOf = id =>
    (api('GET', `/compose/namespace/${ns()}/page-layout?limit=500`).set || []).find(
      l => String(l.pageID) === String(id) && l.handle === 'primary',
    )

  // Opens page `id` from its row in the page tree and the companion of `kind`
  // from its builder's palette.
  async function openBlock(page, id, kind) {
    await page.open(url(), { until: tid('pg-rows') })
    await page.click(
      `[data-test-id="page-tree-node"][data-key="${id}"] ${tid('page-tree-title')}`,
      { until: tid('pgb-palette') },
    )
    check(
      `the row opens page ${id} in the builder`,
      new URL(page.raw.url()).searchParams.get('page') === String(id),
      page.raw.url(),
    )
    await page.click(tid(`pgb-block-${kind}`), { until: tid('companion-title') })
    await still(page)
  }

  // The blocks of page `id` placed on its primary layout: numeric IDs, each
  // placed once with a real footprint, and no two blocks the page draws
  // overlapping. A hidden block — one a set of tabs draws — keeps its place
  // without being drawn there, so it is left out of the overlap check.
  function checkLayout(label, id) {
    const p = pageNow(id)
    const layout = primaryOf(id)
    const placed = (layout?.blocks || []).map(lb => ({
      ...lb,
      block: p.blocks.find(b => String(b.blockID) === String(lb.blockID)),
    }))
    check(
      `${label}: every block has a numeric ID`,
      p.blocks.every(b => numeric(b.blockID)),
    )
    check(
      `${label}: every block is placed on the primary layout once, none at [0,0,0,0]`,
      p.blocks.every(
        b =>
          placed.filter(x => String(x.blockID) === String(b.blockID)).length === 1 &&
          placed.some(
            x => String(x.blockID) === String(b.blockID) && x.xywh[2] > 0 && x.xywh[3] > 0,
          ),
      ),
      JSON.stringify(placed.map(x => [x.blockID, x.xywh])),
    )
    const drawn = placed.filter(x => !x.block?.meta?.hidden)
    const overlap = (a, b) =>
      a.xywh[0] < b.xywh[0] + b.xywh[2] &&
      b.xywh[0] < a.xywh[0] + a.xywh[2] &&
      a.xywh[1] < b.xywh[1] + b.xywh[3] &&
      b.xywh[1] < a.xywh[1] + a.xywh[3]
    const clash = drawn.flatMap((a, i) =>
      drawn
        .slice(i + 1)
        .filter(b => overlap(a, b))
        .map(b => [a.blockID, b.blockID]),
    )
    check(`${label}: no two drawn blocks overlap`, !clash.length, JSON.stringify(clash))
    return { page: p, layout, placed }
  }

  // The one block of `kind` titled `title` on page `id`, and where it is placed.
  const added = (id, kind, blockTitle) => {
    const { page: p, placed } = checkLayout(`${kind} on ${id}`, id)
    const blocks = p.blocks.filter(b => b.kind === kind && (b.title || '') === blockTitle)
    check(`one ${kind} titled “${blockTitle}”`, blocks.length === 1, JSON.stringify(blocks))
    const b = blocks[0]
    return { block: b, xywh: placed.find(x => String(x.blockID) === String(b?.blockID))?.xywh }
  }

  return {
    NAME: `${name} ${Date.now().toString(36)}`,
    state,
    save,
    ns,
    url,
    shot,
    pageNow,
    pagesNow,
    primaryOf,
    openBlock,
    checkLayout,
    added,
  }
}
