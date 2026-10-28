// Descriptions and notes written in Markdown show formatted outside projects:
// a role's description as one line in the role list, inline formatting only,
// and a reminder's notes in full in its toast. A description written before
// it was Markdown shows as written, opens without making the editor dirty,
// and an edit keeps it while storing what was added as Markdown. HTML that
// would run is removed everywhere; tags typed as text show as text.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/descriptions.mjs
import { after, check, drive } from '../drive.mjs'
import { api, tid } from './console/_shared.mjs'

const S = {}
const stamp = Date.now().toString(36)

const XSS = '<img src="x" onerror="window.__mdXss = 1">'

const MARKDOWN = `Reads **every** \`audit log\`; see [Policy](https://example.test/p)\n\n- one\n- two\n\nSend to <email> ${XSS}`

// Text written before it was Markdown: a line break and characters that mean
// something in HTML.
const PLAIN = 'Routes tickets by topic.\nFees < 50 & VAT > 0 stay with billing.'

const NOTES = `Call **Ana** about:\n\n- the invoice\n- the contract\n\nSend to <email> ${XSS}`

const role = (name, handle, description) =>
  String(api('POST', '/system/roles/', { name, handle, meta: { description } }).roleID)

const ran = page => page.raw.evaluate(() => !!window.__mdXss)

drive('two roles and a due reminder', async () => {
  S.mdName = `Mdauditor ${stamp}`
  S.plainName = `Mdrouter ${stamp}`
  S.mdRole = role(S.mdName, `md_auditor_${stamp}`, MARKDOWN)
  S.plainRole = role(S.plainName, `md_router_${stamp}`, PLAIN)
  S.userID = String(
    api('GET', '/system/users/?email=agent@local.dev').set.find(u => u.email === 'agent@local.dev')
      .userID,
  )
  S.reminderID = String(
    api('POST', '/system/reminder/', {
      resource: 'compose:namespace',
      assignedTo: S.userID,
      payload: { title: `Md reminder ${stamp}`, notes: NOTES },
      remindAt: new Date(Date.now() - 60000).toISOString(),
    }).reminderID,
  )
  check('made', Object.values(S).every(Boolean), JSON.stringify(S))
})

drive('a role list row shows the description as one formatted line', async page => {
  await page.open(`/admin/system/roles?query=${stamp}`, { until: `text=${S.plainName}` })
  const row = page.raw.locator('tr', { hasText: S.mdName })
  const count = async sel => row.locator(sel).count()
  const got = {
    strong: await count('strong'),
    code: await count('code'),
    a: await count('a[href="https://example.test/p"][target="_blank"]'),
    blocks: await count('ul, ol, li, h1, h2, p, br'),
    img: await count('img'),
    text: (await row.innerText()).replace(/\s+/g, ' '),
  }
  check(
    'bold, code and the link show; the list runs into the line',
    got.strong === 1 && got.code === 1 && got.a === 1 && got.blocks === 0 && got.text.includes('one two'),
    JSON.stringify(got),
  )
  check(
    'a tag typed as text shows as text, and nothing ran',
    got.text.includes('Send to <email>') && got.img === 0 && !(await ran(page)),
    JSON.stringify(got.text),
  )
  const plain = (await page.raw.locator('tr', { hasText: S.plainName }).innerText()).replace(/\s+/g, ' ')
  check(
    'plain text written before shows as written',
    plain.includes('Routes tickets by topic. Fees < 50 & VAT > 0 stay with billing.'),
    JSON.stringify(plain),
  )
})

drive('a plain description opens clean and an edit is stored as Markdown', async page => {
  await page.open(`/admin/system/roles/${S.plainRole}`, { until: '#description' })
  await page.raw.waitForTimeout(3000)
  const shown = await page.raw.locator('#description').innerText()
  check(
    'the editor shows the line break and characters as written',
    shown.includes('Routes tickets by topic.\nFees < 50 & VAT > 0 stay with billing.'),
    JSON.stringify(shown),
  )
  check(
    'opening it stored nothing',
    api('GET', `/system/roles/${S.plainRole}`).meta?.description === PLAIN,
  )

  // Leaving at once asks nothing when nothing changed: neither the leave
  // dialog nor a native confirm.
  page.clearDialog()
  await page.raw.locator('[data-testid="editor-back"]').first().click()
  await page.raw.waitForTimeout(2000)
  check(
    'leaving asks nothing',
    (await page.raw.locator(tid('leave-keep')).count()) === 0 && !page.dialog(),
    page.dialog() || page.raw.url(),
  )

  // The editor takes focus a frame after it is asked to, and keys typed
  // before that are lost.
  await page.open(`/admin/system/roles/${S.plainRole}`, { until: '#description' })
  await page.raw.evaluate(() => document.querySelector('#description').editor.commands.focus('end'))
  await page.raw.waitForFunction(() => {
    const el = document.querySelector('#description')
    const { state } = el.editor
    return document.activeElement === el && state.selection.from === state.doc.content.size - 1
  })
  await page.raw.keyboard.press('Enter')
  await page.raw.locator(tid('markdown-toolbar-bold')).click()
  await page.raw.keyboard.type('typed bold')
  await page.raw.locator('button[type="submit"]').click()
  let stored = ''
  for (let i = 0; i < 20 && !stored.includes('typed bold'); i++) {
    await page.raw.waitForTimeout(500)
    stored = api('GET', `/system/roles/${S.plainRole}`).meta?.description || ''
  }
  check(
    'the text before is kept and the addition is Markdown',
    stored === `${PLAIN}\n\n**typed bold**`,
    JSON.stringify(stored),
  )
})

drive("a due reminder's notes show formatted in its toast", async page => {
  await page.open('/compose/namespaces', { until: tid('reminder-notes') })
  const notes = page.raw.locator(tid('reminder-notes')).filter({ hasText: 'Ana' })
  const got = {
    strong: await notes.locator('strong').count(),
    li: await notes.locator('li').count(),
    img: await notes.locator('img').count(),
    text: await notes.innerText(),
  }
  check(
    'bold and the list show, a typed tag is text, nothing ran',
    got.strong === 1 && got.li === 2 && got.img === 0 && got.text.includes('Send to <email>') && !(await ran(page)),
    JSON.stringify(got),
  )
})

after('delete the roles and the reminder', () => {
  for (const id of [S.mdRole, S.plainRole].filter(Boolean)) api('DELETE', `/system/roles/${id}`)
  if (S.reminderID) api('DELETE', `/system/reminder/${S.reminderID}`)
  check('deleted', true)
})
