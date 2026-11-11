// Build › Data Layer's module editor, saving after someone else saved the
// module: the save is refused and the save-conflict dialog offers to keep
// editing, overwrite or reload, for a module never updated before (stamped by
// its createdAt) and one that was.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/datalayer-conflict.mjs
//
// The modules live in throwaway draft projects made through the API and
// deleted after the run.
import { check, drive } from '../../drive.mjs'
import { api, gone, still, throwawayProject, tid } from './_shared.mjs'

const dialog = tid('save-conflict-dialog')
const moduleURL = (ns, id) => `/compose/namespace/${ns}/module/${id}`
const stored = (ns, id) => api('GET', moduleURL(ns, id))

// A throwaway module, updated once through the API first when `updated`.
function makeModule(updated) {
  const p = throwawayProject(`Stale module ${Date.now().toString(36)}`)
  const mod = api('POST', `/compose/namespace/${p.namespaceID}/module/`, {
    name: 'Invoice',
    handle: 'invoice',
    meta: {},
    fields: [{ name: 'amount', label: 'Amount', kind: 'String' }],
  })
  if (updated) {
    api('POST', moduleURL(p.namespaceID, mod.moduleID), {
      ...stored(p.namespaceID, mod.moduleID),
      name: 'Invoice v2',
    })
  }
  return { ...p, moduleID: String(mod.moduleID) }
}

// Someone else renames the module through the API. A pause first: stamps
// compare to the millisecond, and a save in the same one would not be newer.
async function theyRename(m, name) {
  await new Promise(r => setTimeout(r, 1100))
  api('POST', moduleURL(m.namespaceID, m.moduleID), {
    ...stored(m.namespaceID, m.moduleID),
    name,
  })
}

// Opens the module's editor on its basics tab and types a name there.
async function openAndRename(page, m, name) {
  await page.open(`/projects/${m.projectID}/build/dataLayer?panel=${m.moduleID}`, {
    until: tid('panel-head'),
  })
  await page.click(tid('dl-tab-basics'), { until: tid('dl-module-name') })
  await theyRename(m, 'Invoice (theirs)')
  await page.fill(`input${tid('dl-module-name')}, ${tid('dl-module-name')} input`, name)
}

// Presses Save and waits for the module write it sets off.
async function pressSave(page) {
  const resp = page.raw
    .waitForResponse(
      r => r.request().method() === 'POST' && /\/namespace\/\d+\/module\/\d+$/.test(r.url()),
      { timeout: 10000 },
    )
    .catch(() => null)
  await page.click(`${tid('panel-head')} ${tid('panel-save')}`)
  const r = await resp
  await still(page)
  return r
}

const nameField = page =>
  page.raw
    .locator(`input${tid('dl-module-name')}, ${tid('dl-module-name')} input`)
    .first()
    .inputValue()

for (const updated of [false, true]) {
  const which = updated ? 'updated before' : 'never updated'

  drive(`a stale save of a module ${which} opens the conflict dialog`, async page => {
    const m = makeModule(updated)
    await openAndRename(page, m, 'Invoice (mine)')
    const r = await pressSave(page)
    check('the save carried a stamp', !!JSON.parse(r?.request().postData() || '{}').updatedAt)
    await page.raw
      .locator(dialog)
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    check('the conflict dialog opened', (await page.raw.locator(dialog).count()) === 1)
    check('their save stands', stored(m.namespaceID, m.moduleID).name === 'Invoice (theirs)')

    await page.click(tid('save-conflict-keep'))
    await gone(page, dialog)
    check('keep editing keeps the edit', (await nameField(page)) === 'Invoice (mine)')

    await pressSave(page)
    await page.raw
      .locator(dialog)
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    await page.click(tid('save-conflict-overwrite'))
    await gone(page, dialog)
    await still(page)
    check('overwrite stores mine', stored(m.namespaceID, m.moduleID).name === 'Invoice (mine)')
    check(
      'and the header says saved',
      (await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).count()) === 1,
    )
  })

  drive(`reload after a stale save of a module ${which} shows theirs`, async page => {
    const m = makeModule(updated)
    await openAndRename(page, m, 'Invoice (mine)')
    await pressSave(page)
    await page.raw
      .locator(dialog)
      .waitFor({ timeout: 10000 })
      .catch(() => {})
    await page.click(tid('save-conflict-reload'))
    await gone(page, dialog)
    await still(page)
    check('the editor shows theirs', (await nameField(page)) === 'Invoice (theirs)')
    check(
      'with nothing left to save',
      !(await page.raw.locator(`${tid('panel-head')} ${tid('panel-save')}`).isEnabled()),
    )

    // The reloaded module saves cleanly: its stamp is the stored one now.
    await page.fill(
      `input${tid('dl-module-name')}, ${tid('dl-module-name')} input`,
      'Invoice (again)',
    )
    await pressSave(page)
    check('no second conflict', (await page.raw.locator(dialog).count()) === 0)
    check('the next save lands', stored(m.namespaceID, m.moduleID).name === 'Invoice (again)')
  })
}
