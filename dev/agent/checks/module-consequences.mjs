// Compose admin's module editor asks what a save that drops fields, or a
// delete, would cost before doing it: the records holding values, every page
// and chart using what goes, a field kept instead of dropped, and a second ask
// before breaking what uses it.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/module-consequences.mjs
//
// The module lives in a throwaway draft project made through the API and
// deleted after the run.
import { check, drive } from '../drive.mjs'
import { api, gone, still, throwawayProject, tid } from './console/_shared.mjs'

const consequences = tid('consequences-dialog')
const inConsequences = id => `${consequences} ${tid(id)}`
const squash = s => s.replace(/\s+/g, ' ').trim()

// The field names the editor's rows hold, in order.
const rowNames = page =>
  page.raw.evaluate(() =>
    [...document.querySelectorAll('[data-drag-item]')].map(r => r.querySelector('input')?.value),
  )

// Removes a saved field's row, through the remove confirm it asks.
async function removeRow(page, name) {
  const at = (await rowNames(page)).indexOf(name)
  await page.raw.locator('[data-drag-item]').nth(at).locator('button:has(.pi-trash)').click()
  await page.raw.locator('.p-confirmdialog-accept-button').click()
  await gone(page, '.p-confirmdialog')
  await still(page)
}

// Presses Save, which opens the consequences dialog.
async function saveAsks(page) {
  await page.raw.locator('button[type="submit"]').click()
  await page.raw.locator(consequences).waitFor({ timeout: 10000 })
  await still(page)
}

// Confirms in the dialog and waits for the module write it sets off.
async function confirmSaves(page, what, clicks = 1) {
  const resp = page.raw
    .waitForResponse(
      r => r.request().method() === 'POST' && /\/namespace\/\d+\/module\/\d+$/.test(r.url()),
      { timeout: 10000 },
    )
    .catch(() => null)
  for (let i = 0; i < clicks; i++) {
    await page.raw.locator(inConsequences('consequences-confirm')).click()
    await still(page)
  }
  const r = await resp
  check(`${what} reached the server`, !!r && r.ok(), r ? `HTTP ${r.status()}` : 'no request')
  await gone(page, consequences)
}

drive('the module editor asks what dropping fields and deleting cost', async page => {
  const p = throwawayProject(`Module consequences ${Date.now().toString(36)}`)
  const ns = api('GET', `/compose/namespace/${p.namespaceID}`)
  const mod = api('POST', `/compose/namespace/${p.namespaceID}/module/`, {
    name: 'Invoice',
    handle: 'invoice',
    meta: {},
    fields: ['amount', 'note', 'spare'].map(name => ({ name, label: name, kind: 'String' })),
  })
  api('POST', `/compose/namespace/${p.namespaceID}/module/${mod.moduleID}/record/`, {
    values: [{ name: 'amount', value: '120.00' }],
  })
  api('POST', `/compose/namespace/${p.namespaceID}/page/`, {
    title: 'Invoices',
    blocks: [
      {
        kind: 'RecordList',
        title: 'Invoices',
        options: { moduleID: mod.moduleID, fields: ['amount'] },
        xywh: [0, 0, 48, 24],
      },
    ],
  })
  api('POST', `/compose/namespace/${p.namespaceID}/chart/`, {
    name: 'Revenue',
    config: {
      reports: [
        {
          moduleID: mod.moduleID,
          metrics: [{ field: 'amount', aggregate: 'SUM' }],
          dimensions: [{ field: 'note' }],
        },
      ],
    },
  })
  const stored = () =>
    api('GET', `/compose/namespace/${p.namespaceID}/module/${mod.moduleID}`).fields.map(f => f.name)

  await page.open(`/compose/namespace/${ns.slug}/admin/modules/${mod.moduleID}/edit`, {
    until: '[data-drag-item]',
  })
  await still(page)

  await removeRow(page, 'amount')
  await removeRow(page, 'spare')
  await saveAsks(page)
  check(
    'the used field is listed',
    (await page.raw.locator(tid('consequences-change-amount')).count()) === 1,
  )
  check(
    'the field nothing uses and without values is not',
    (await page.raw.locator(tid('consequences-change-spare')).count()) === 0,
  )
  const records = squash(await page.text(inConsequences('consequences-records')))
  check('its record holding a value is counted', records.startsWith('One record here'), records)

  await page.raw.locator(`${inConsequences('consequences-keep')} input`).check()
  const label = squash(await page.text(inConsequences('consequences-confirm')))
  check('keeping it saves without breaking anything', label === 'Save', label)
  await confirmSaves(page, 'the save keeping the field')
  check('the kept field is back in the editor', (await rowNames(page)).includes('amount'))
  check(
    'the save kept it and dropped the other',
    stored().join(',') === 'amount,note',
    stored().join(','),
  )

  await removeRow(page, 'amount')
  await saveAsks(page)
  await page.raw.locator(`${inConsequences('consequences-drop')} input`).check()
  const anyway = squash(await page.text(inConsequences('consequences-confirm')))
  check('dropping a used field saves anyway', anyway === 'Save anyway', anyway)
  await confirmSaves(page, 'the save dropping the used field', 2)
  check('the save dropped it', stored().join(',') === 'note', stored().join(','))

  await page.raw.locator(tid('module-delete')).click()
  await page.raw.locator(consequences).waitFor({ timeout: 10000 })
  await still(page)
  const uses = (await page.raw.locator(inConsequences('consequences-use')).allInnerTexts()).map(
    squash,
  )
  check(
    'the delete names the page',
    uses.some(u => u.includes('Invoices')),
    uses.join(' | '),
  )
  check(
    'the delete names the chart',
    uses.some(u => u.includes('Revenue')),
    uses.join(' | '),
  )
  await page.raw.locator(inConsequences('consequences-discard')).click()
  await gone(page, consequences)
  const after = api('GET', `/compose/namespace/${p.namespaceID}/module/${mod.moduleID}`)
  check('Discard keeps the module', !after.deletedAt)
})
