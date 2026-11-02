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
import {
  api,
  draftRevision,
  gone,
  publishSigned,
  setLive,
  still,
  throwawayProject,
  tid,
} from './console/_shared.mjs'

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

drive("publishing a draft moves the live records' values of removed options", async () => {
  const live = throwawayProject(`Option moves ${Date.now().toString(36)}`)
  const options = [
    { value: 'open', text: 'Open' },
    { value: 'hold', text: 'On hold' },
    { value: 'spam', text: 'Spam' },
  ]
  const mod = api('POST', `/compose/namespace/${live.namespaceID}/module/`, {
    name: 'Ticket',
    handle: 'ticket',
    meta: {},
    fields: [{ name: 'status', label: 'Status', kind: 'Select', options: { options } }],
  })
  for (const value of ['hold', 'spam', 'open'])
    api('POST', `/compose/namespace/${live.namespaceID}/module/${mod.moduleID}/record/`, {
      values: [{ name: 'status', value }],
    })
  setLive(live.projectID)
  const draftID = draftRevision(live.projectID)
  const ns = api('GET', `/system/projects/${draftID}`).config.namespaceID
  const dm = api('GET', `/compose/namespace/${ns}/module/?handle=ticket`).set[0]
  const status = dm.fields.find(f => f.name === 'status')
  status.options = {
    ...status.options,
    options: [options[0]],
    optionMoves: { hold: 'open', spam: '' },
  }
  api('POST', `/compose/namespace/${ns}/module/${dm.moduleID}`, {
    ...dm,
    confirmConsequences: true,
  })

  let published = ''
  try {
    publishSigned(draftID)
  } catch (e) {
    published = e.message.slice(0, 300)
  }
  check('the draft publishes', !published, published)

  const records = api('GET', `/compose/namespace/${ns}/module/${dm.moduleID}/record/?limit=10`).set
  const statuses = records
    .map(r => (r.values || []).find(v => v.name === 'status')?.value ?? '')
    .sort()
  check('held options moved, spam cleared', statuses.join(',') === ',open,open', statuses.join(','))
  const field = api('GET', `/compose/namespace/${ns}/module/${dm.moduleID}`).fields[0]
  check('the live field keeps no moves', !field.options.optionMoves, JSON.stringify(field.options))
})

drive('removing options the records hold asks where their values go', async page => {
  const p = throwawayProject(`Option consequences ${Date.now().toString(36)}`)
  const ns = api('GET', `/compose/namespace/${p.namespaceID}`)
  const mod = api('POST', `/compose/namespace/${p.namespaceID}/module/`, {
    name: 'Ticket',
    handle: 'ticket',
    meta: {},
    fields: [
      {
        name: 'status',
        label: 'Status',
        kind: 'Select',
        options: {
          options: [
            { value: 'open', text: 'Open' },
            { value: 'hold', text: 'On hold' },
            { value: 'spam', text: 'Spam' },
          ],
        },
      },
    ],
  })
  const account = api('POST', `/compose/namespace/${p.namespaceID}/module/`, {
    name: 'Account',
    handle: 'account',
    meta: {},
    fields: [{ name: 'name', label: 'Name', kind: 'String' }],
  })
  api('POST', `/compose/namespace/${p.namespaceID}/module/${mod.moduleID}`, {
    ...mod,
    fields: [
      ...mod.fields,
      {
        name: 'customer',
        label: 'Customer',
        kind: 'Record',
        options: { moduleID: account.moduleID },
      },
    ],
  })
  for (const value of ['hold', 'spam', 'open'])
    api('POST', `/compose/namespace/${p.namespaceID}/module/${mod.moduleID}/record/`, {
      values: [{ name: 'status', value }],
    })

  await page.open(`/compose/namespace/${ns.slug}/admin/modules/${mod.moduleID}/edit`, {
    until: '[data-drag-item]',
  })
  await still(page)

  const configure = async name => {
    const at = (await rowNames(page)).indexOf(name)
    await page.raw.locator('[data-drag-item]').nth(at).locator('button:has(.pi-cog)').click()
    const dialog = page.raw.locator('.p-dialog').last()
    await dialog.getByRole('tab', { name: /Select|Record/ }).click()
    await still(page)
    return dialog
  }

  const link = await configure('customer')
  check(
    "a saved link field's module is locked",
    await link
      .locator('.p-select')
      .first()
      .evaluate(e => e.matches('.p-disabled, [data-p-disabled="true"]')),
  )
  check(
    'and says why',
    squash(await link.innerText()).includes(
      'so the module a saved field links to cannot be changed',
    ),
  )
  await link.locator('.p-dialog-footer button').first().click()
  await gone(page, '.p-dialog')

  const configurator = await configure('status')
  for (const value of ['spam', 'hold']) {
    const rows = configurator.locator('[data-drag-item]')
    const values = await rows.evaluateAll(rs => rs.map(r => r.querySelector('input')?.value))
    await rows.nth(values.indexOf(value)).locator('button:has(.pi-trash)').click()
    await still(page)
  }
  await configurator.locator('.p-dialog-footer button').last().click()
  await still(page)

  await saveAsks(page)
  check(
    'each removed option the records hold is listed',
    (await page.raw.locator(tid('consequences-change-status-hold')).count()) === 1 &&
      (await page.raw.locator(tid('consequences-change-status-spam')).count()) === 1,
  )
  const holdIn = s => `${tid('consequences-change-status-hold')} ${tid(s)}`
  const spamIn = s => `${tid('consequences-change-status-spam')} ${tid(s)}`
  const records = squash(await page.text(holdIn('consequences-records')))
  check('its record is counted', records.startsWith('One record here'), records)
  await page.raw.locator(`${holdIn('consequences-keepOption')} input`).check()
  await page.raw.locator(`${spamIn('consequences-clear')} input`).check()
  await confirmSaves(page, 'the save keeping one option and clearing the other')

  const stored = api(
    'GET',
    `/compose/namespace/${p.namespaceID}/module/${mod.moduleID}`,
  ).fields.find(f => f.name === 'status')
  check(
    'the kept option stays, the cleared one goes',
    stored.options.options.map(o => o.value).join(',') === 'open,hold',
    JSON.stringify(stored.options.options),
  )
  check('the module keeps no moves', !stored.options.optionMoves, JSON.stringify(stored.options))
  const statuses = api(
    'GET',
    `/compose/namespace/${p.namespaceID}/module/${mod.moduleID}/record/?limit=10`,
  )
    .set.map(r => (r.values || []).find(v => v.name === 'status')?.value ?? '')
    .sort()
  check('the spam record is cleared', statuses.join(',') === ',hold,open', statuses.join(','))
})

drive('fixing uses takes a dropped field out of the lists naming it', async page => {
  const p = throwawayProject(`Fix uses ${Date.now().toString(36)}`)
  const ns = api('GET', `/compose/namespace/${p.namespaceID}`)
  const mod = api('POST', `/compose/namespace/${p.namespaceID}/module/`, {
    name: 'Invoice',
    handle: 'invoice',
    meta: {},
    fields: ['amount', 'note'].map(name => ({ name, label: name, kind: 'String' })),
  })
  const list = api('POST', `/compose/namespace/${p.namespaceID}/page/`, {
    title: 'Invoices',
    blocks: [
      {
        kind: 'RecordList',
        title: 'Invoices',
        options: { moduleID: mod.moduleID, fields: ['amount', 'note'] },
        xywh: [0, 0, 48, 24],
      },
    ],
  })
  const chart = api('POST', `/compose/namespace/${p.namespaceID}/chart/`, {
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

  await page.open(`/compose/namespace/${ns.slug}/admin/modules/${mod.moduleID}/edit`, {
    until: '[data-drag-item]',
  })
  await still(page)
  await removeRow(page, 'amount')
  await saveAsks(page)

  const states = async () =>
    (await page.raw.locator(inConsequences('consequences-use')).allInnerTexts()).map(squash)
  check(
    'it offers to fix the one list',
    squash(
      await page.raw
        .locator(`${consequences} [data-checkbox]:has(${tid('consequences-fix')})`)
        .innerText(),
    ) === 'Remove the dropped field from the list that names it',
  )
  const hrefs = Object.fromEntries(
    await page.raw
      .locator(inConsequences('consequences-use-link'))
      .evaluateAll(aa => aa.map(a => [a.textContent.trim(), a.getAttribute('href')])),
  )
  check(
    'the page links to its console screen, the chart to its editor',
    hrefs.Invoices?.endsWith(`/projects/${p.projectID}/build/pages?page=${list.pageID}`) &&
      hrefs.Revenue?.endsWith(`/namespace/${ns.slug}/admin/charts/${chart.chartID}/edit`),
    JSON.stringify(hrefs),
  )
  const [tab] = await Promise.all([
    page.raw.context().waitForEvent('page'),
    page.raw
      .locator(inConsequences('consequences-use-link'))
      .filter({ hasText: 'Revenue' })
      .click(),
  ])
  // A new tab signs in through the auth callback first, which navigates more
  // than once on its way to the link.
  const lands = /\/admin\/charts\/\d+\/edit$/
  for (let waited = 0; waited < 60000 && !lands.test(tab.url()); waited += 500) {
    await new Promise(r => setTimeout(r, 500))
  }
  check(
    'the link opens a new tab',
    tab.url().endsWith(`/admin/charts/${chart.chartID}/edit`),
    tab.url(),
  )
  await tab.close()
  check('the dialog stays open', (await page.raw.locator(consequences).count()) === 1)

  await page.raw.locator(`${inConsequences('consequences-fix')} input`).check()
  await still(page)
  const after = await states()
  check(
    'the page is fixed for you, the chart is not',
    after.some(u => u.includes('Invoices') && u.endsWith('Fixed for you')) &&
      after.some(u => u.includes('Revenue') && u.endsWith('Fix by hand')),
    after.join(' | '),
  )
  await confirmSaves(page, 'the save fixing uses', 2)

  const fields = api('GET', `/compose/namespace/${p.namespaceID}/page/${list.pageID}`).blocks[0]
    .options.fields
  check(
    'the page no longer lists the field',
    JSON.stringify(fields.map(f => f.name ?? f)) === '["note"]',
    JSON.stringify(fields),
  )
  const metric = api('GET', `/compose/namespace/${p.namespaceID}/chart/${chart.chartID}`).config
    .reports[0].metrics[0].field
  check('the chart keeps its metric to fix by hand', metric === 'amount', metric)

  await page.open(`/compose/namespace/${ns.slug}/admin/modules`, { until: 'text=Invoice' })
  const row = page.raw.locator('tr, [role="row"], li').filter({ hasText: 'Invoice' }).last()
  await row.locator('button:has(.pi-ellipsis-v), button:has(.pi-ellipsis-h)').first().click()
  await page.raw.getByRole('menuitem', { name: 'Delete' }).click()
  await page.raw.locator(consequences).waitFor({ timeout: 10000 })
  await still(page)
  const listHrefs = await page.raw
    .locator(inConsequences('consequences-use-link'))
    .evaluateAll(aa => aa.map(a => a.getAttribute('href')))
  check(
    "the module list's delete links the page too",
    listHrefs.some(h => h.endsWith(`/projects/${p.projectID}/build/pages?page=${list.pageID}`)),
    JSON.stringify(listHrefs),
  )
  await page.raw.locator(inConsequences('consequences-discard')).click()
  await gone(page, consequences)
})
