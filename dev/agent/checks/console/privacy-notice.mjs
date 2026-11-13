// The project privacy notice, end to end on a throwaway draft project made
// through the API: a Tickets module with two records, a list page, the
// default End user role allowed into the namespace and the page, and an
// end-user holding it. An admin writes and publishes v1 in Policies and
// Risk › Privacy Notice, which Govern shows too and Build › End-users no
// longer does; the end-user opens the namespace, is held at the notice, declines, then
// accepts and reaches the records; the admin sees "Acknowledged v1". Publishing
// v2 asks the end-user again. An acceptance of v3 recorded on their behalf
// lets them straight in, and a builder is never asked. The notice is written
// in Markdown and shown formatted, with any HTML that would run removed; a
// custom app of the project waits behind the notice the same way.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/privacy-notice.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { after, check, drive } from '../../drive.mjs'
import { stack } from '../../stack.mjs'
import { api, deleteAfter, gone, holds, still, tid } from './_shared.mjs'

const SHOTS = checkDir('pn')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const { HUMAN_API, HUMAN_WEBAPP } = stack()

const STAMP = Date.now().toString(36)
const HANDLE = `pn${STAMP}`
const PASSWORD = `Pn-Passw0rd!${STAMP}`
const NOTICE = {
  title: 'Ticket desk privacy notice',
  v1: [
    '## What we keep',
    '',
    'We keep your **name** and email to answer your tickets.',
    '',
    '- We delete them a year after your last ticket.',
    '- You can ask for a copy at any time.',
  ].join('\n'),
  v2: 'We keep your name, email and phone number to answer your tickets.\n\nWe delete them a year after your last ticket.',
  v3: 'We keep your name, email and phone number to answer your tickets.\n\nWe delete them six months after your last ticket.',
}
const S = {}
const madeUsers = []

const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png`, fullPage: true })
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const usersURL = () => `/projects/${S.projectID}/build/users`
const noticeURL = (stage = 'context') => `/projects/${S.projectID}/${stage}/privacyNotice`
const openUsers = page => page.open(usersURL(), { until: tid(`eu-card-${S.userID}`) })
const appURL = () => `${HUMAN_WEBAPP}/compose/namespace/${HANDLE}/pages/${S.pageID}`
const inCard = (id, part) => `${tid(`eu-card-${id}`)} ${tid(`eu-card-${part}`)}`
// Whether the end-user's card footer is one line: no detail under it, and the
// privacy text no taller than one line of its own.
const oneLineFooter = page =>
  page.raw.$eval(inCard(S.userID, 'privacy'), el => {
    const t = el.querySelector('[data-test-id="eu-card-privacy-text"]')
    const lh = parseFloat(getComputedStyle(t).lineHeight)
    return !el.querySelector('[data-test-id="eu-card-privacy-detail"]') && t.offsetHeight < lh * 1.5
  })

const acceptances = () => api('GET', `/system/projects/${S.projectID}/privacy-notices`).set || []
const notice = () => api('GET', `/system/projects/${S.projectID}/privacy-notice`)

// "03 Oct 2026" as the console formats a day.
const dayOf = (page, iso) =>
  page.raw.evaluate(
    at =>
      new Date(at).toLocaleDateString('en', { day: '2-digit', month: 'short', year: 'numeric' }),
    iso,
  )

const textIs = (page, sel, want) =>
  holds(
    page,
    ([s, w]) => document.querySelector(s)?.textContent.replace(/\s+/g, ' ').trim() === w,
    [sel, want],
  )

// A token for the end-user, minted by the server CLI the way token.sh mints
// the agent's.
const userToken = () => {
  const out = execFileSync(
    'bash',
    [
      '-c',
      'source "$0/common.sh" && server_cli auth jwt "$1" --scope profile --scope api 2>&1',
      AGENT,
      S.email,
    ],
    { encoding: 'utf8' },
  )
  return out.match(/ey[\w-]+\.[\w-]+\.[\w-]+/)?.[0] || ''
}

/** One call as the end-user: the response, or the error message. */
const asUser = async (method, path, body) => {
  const res = await fetch(`${HUMAN_API}${path}`, {
    method,
    headers: { Authorization: `Bearer ${S.token}`, 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  const text = await res.text()
  try {
    const out = JSON.parse(text)
    return out.error ? { error: out.error.message } : { response: out.response }
  } catch {
    return { error: text.split('\n')[0] }
  }
}

const allow = (component, rules) =>
  api('PATCH', `/${component}/permissions/${S.roleID}/rules`, {
    rules: rules.map(([resource, operation]) => ({ resource, operation, access: 'allow' })),
  })

// The end-user's browser, signed in once and kept for the suite.
async function endUserPage(page) {
  if (S.userPage) return S.userPage
  S.userContext = await page.raw
    .context()
    .browser()
    .newContext({ viewport: { width: 1440, height: 900 } })
  const p = await S.userContext.newPage()
  await p.goto(appURL())
  await p.waitForURL(/\/auth\//, { timeout: 20000 })
  await p.locator('input[name="email"]').waitFor({ timeout: 30000 })
  await p.fill('input[name="email"]', S.email)
  if (!(await p.locator('input[name="password"]').count())) await p.click('button[type="submit"]')
  await p.fill('input[name="password"]', PASSWORD)
  await p.click('button[type="submit"]')
  await p.waitForURL(u => !u.href.includes('/auth/'), { timeout: 20000 })
  S.userPage = p
  return p
}

// Opens the app as the end-user and waits for the notice or the records.
async function openAsEndUser(page) {
  const p = await endUserPage(page)
  if (!p.url().includes(`/pages/${S.pageID}`)) await p.goto(appURL())
  else await p.reload()
  await p
    .waitForFunction(
      () =>
        !!document.querySelector('[data-test-id="privacy-gate"]') ||
        document.body.innerText.includes('Badge expired'),
      null,
      { timeout: 20000 },
    )
    .catch(() => {})
  return p
}

const gated = p =>
  p
    .locator(tid('privacy-gate'))
    .count()
    .then(n => n > 0)
const recordsShown = p =>
  p.evaluate(
    () =>
      document.body.innerText.includes('Badge expired') &&
      document.body.innerText.includes('Printer jammed'),
  )

// The Markdown a formatted editor holds, and replacing it as someone typing would.
const editorMarkdown = (page, sel) =>
  page.raw.evaluate(s => document.querySelector(s).editor.getMarkdown(), sel)
const setEditorMarkdown = (page, sel, md) =>
  page.raw.evaluate(
    ([s, m]) =>
      document.querySelector(s).editor.commands.setContent(m, { contentType: 'markdown' }),
    [sel, md],
  )

async function publishInConsole(page, body, { fresh }) {
  await page.open(noticeURL(), { until: tid('pn-panel') })
  await page.click(tid('pn-edit'), { until: tid('pn-editor-title') })
  await still(page)
  check(
    'the draft opens in the pane',
    new URL(page.raw.url()).searchParams.get('notice') === 'edit' &&
      (await page.raw.locator(tid('pane-header')).count()) === 0,
  )
  if (fresh) {
    check(
      'a new notice saves once it has a title',
      await page.raw.locator(tid('pn-editor-save')).isDisabled(),
    )
    await page.raw.locator(tid('pn-editor-title')).fill(NOTICE.title)
  } else {
    check(
      'the editor opens clean on the current text',
      (await editorMarkdown(page, tid('pn-editor-body'))) === notice().current.body &&
        (await page.raw.locator(tid('pn-editor-save')).isDisabled()),
    )
  }
  await setEditorMarkdown(page, tid('pn-editor-body'), body)
  check(
    'Publish waits for the draft to be saved',
    (await page.raw.locator(tid('pn-publish')).count()) === 0,
  )
  await page.click(tid('pn-editor-save'), { settle: 0 })
  await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  await page.click(tid('pn-publish'), { until: tid('pn-publish-confirm') })
  await page.click(tid('pn-publish-confirm'), { settle: 0 })
  await page.raw.locator(tid('pn-publish')).waitFor({ state: 'detached', timeout: 10000 })
  await page.click(tid('pn-back'), { until: tid('pn-panel') })
  await gone(page, tid('pn-draft'))
}

// The options of a register's status switch, as their text reads, All left out.
const filterOptions = async (page, prefix) => {
  await page.raw.locator(tid(`${prefix}-filter-status-all`)).waitFor({ timeout: 10000 })
  return (
    await page.raw
      .locator(`[data-test-id^="${prefix}-filter-status-"]:not([data-test-id$="-all"])`)
      .allInnerTexts()
  ).map(t => t.replace(/\s+/g, ' ').trim())
}

drive('a draft project with records, a page and an end-user allowed into it', async () => {
  const project = api('POST', '/system/projects', {
    status: 'draft',
    handle: HANDLE,
    meta: { short: `Privacy notice drive ${STAMP}`, icon: 'pi pi-folder', color: 'blue' },
  })
  S.projectID = String(project.projectID)
  deleteAfter(S.projectID)
  const ns = (S.namespaceID = String(project.config.namespaceID))

  const mod = api('POST', `/compose/namespace/${ns}/module/`, {
    name: 'Tickets',
    handle: 'tickets',
    meta: {},
    fields: [{ name: 'title', kind: 'String', label: 'Title' }],
  })
  S.moduleID = String(mod.moduleID)
  for (const title of ['Printer jammed', 'Badge expired']) {
    api('POST', `/compose/namespace/${ns}/module/${S.moduleID}/record/`, {
      values: [{ name: 'title', value: title }],
    })
  }

  const spec = `${SHOTS}/pages.json`
  writeFileSync(
    spec,
    JSON.stringify({
      pages: [
        {
          handle: 'tickets_list',
          title: 'Ticket desk',
          visible: true,
          weight: 0,
          blocks: [
            {
              kind: 'RecordList',
              title: 'All tickets',
              xywh: [0, 0, 48, 40],
              options: { module: 'tickets', fields: [] },
            },
          ],
        },
      ],
    }),
  )
  execFileSync('python3', [`${AGENT}pagebuild.py`, HANDLE, spec], { encoding: 'utf8' })
  S.pageID = String(api('GET', `/compose/namespace/${ns}/page/?limit=10`).set[0].pageID)

  S.roleID = String(api('GET', `/system/roles/?projectID=${S.projectID}`).set[0].roleID)
  S.email = `pn-${STAMP}@example.test`
  S.userID = String(
    api('POST', `/system/projects/${S.projectID}/end-users`, {
      projectID: S.projectID,
      name: 'Pat Privacy',
      email: S.email,
      roleIDs: [S.roleID],
    }).userID,
  )
  madeUsers.push(S.userID)
  api('POST', `/system/users/${S.userID}/password`, { password: PASSWORD })
  S.token = userToken()

  const apps = api('GET', '/system/application/?limit=100').set
  const entry = apps.find(a => a.unify?.url === 'compose/')
  allow('system', [
    [`corteza::system:application/${entry.applicationID}`, 'read'],
    [`corteza::system:application/${entry.applicationID}`, 'access'],
  ])
  const m = S.moduleID
  allow('compose', [
    ['corteza::compose/', 'namespaces.search'],
    [`corteza::compose:namespace/${ns}`, 'read'],
    [`corteza::compose:namespace/${ns}`, 'pages.search'],
    [`corteza::compose:namespace/${ns}`, 'modules.search'],
    [`corteza::compose:namespace/${ns}`, 'charts.search'],
    [`corteza::compose:module/${ns}/${m}`, 'read'],
    [`corteza::compose:module/${ns}/${m}`, 'records.search'],
    [`corteza::compose:record/${ns}/${m}/*`, 'read'],
    [`corteza::compose:module-field/${ns}/${m}/*`, 'record.value.read'],
    [`corteza::compose:page/${ns}/${S.pageID}`, 'read'],
    [`corteza::compose:page-layout/${ns}/${S.pageID}/*`, 'read'],
  ])

  check(
    'project, module, page, role, end-user and token',
    Object.values(S).every(Boolean),
    JSON.stringify(S),
  )
  const gate = await asUser('GET', `/system/projects/${S.projectID}/privacy-notice/self`)
  check(
    'with no notice published the end-user is not asked',
    gate.response?.endUser === true && gate.response?.required === false,
    JSON.stringify(gate),
  )
})

drive('the admin writes and publishes v1 from Policies and Risk', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  await openUsers(page)
  await still(page)
  check('End-users holds no notice panel', (await page.raw.locator(tid('pn-panel')).count()) === 0)
  check(
    'the person reads as no notice published',
    await textIs(page, inCard(S.userID, 'privacy-text'), 'No privacy notice published yet'),
  )
  check(
    'no filter while nothing is published',
    (await page.raw.locator(tid('eu-filter')).count()) === 0,
  )

  await page.open(noticeURL(), { until: tid('pn-panel') })
  check(
    'the panel says there is no notice yet',
    (await text(page, tid('pn-none'))).startsWith('No privacy notice yet.'),
  )

  await publishInConsole(page, NOTICE.v1, { fresh: true })
  check(
    'the panel shows v1 as current',
    await textIs(page, tid('pn-current-version'), 'Current · v1'),
  )
  check('with its title', (await text(page, tid('pn-current-title'))) === NOTICE.title)
  check(
    'and who published it',
    (await text(page, tid('pn-current-meta'))).startsWith('Published ') &&
      (await text(page, tid('pn-current-meta'))).includes(' by '),
  )
  const n = notice()
  check(
    'the server holds v1 as current with no draft',
    n.current?.number === 1 && !n.draft && n.current.body === NOTICE.v1,
    JSON.stringify(n),
  )
  await page.open(noticeURL('govern'), { until: tid('pn-current-version') })
  check(
    'Govern shows the same notice',
    (await textIs(page, tid('pn-current-version'), 'Current · v1')) &&
      (await text(page, tid('pn-current-title'))) === NOTICE.title,
  )
  await openUsers(page)
  check(
    'the end-user has to accept it',
    await textIs(
      page,
      inCard(S.userID, 'privacy-text'),
      "Hasn't acknowledged the current notice (v1)",
    ),
  )
  check(
    'the filter offers who still has to accept',
    (await filterOptions(page, 'eu')).includes('Needs to read and acknowledge the current notice'),
  )
  await shot(page, '01-published-v1')
})

drive(
  'the end-user is held at the notice, declines, then accepts and reaches the app',
  async page => {
    const p = await openAsEndUser(page)
    check('the notice holds the app back', await gated(p))
    check('no records behind it', !(await recordsShown(p)))
    check(
      'it names the notice and its version',
      (await p.locator(tid('privacy-gate-title')).innerText()).trim() === NOTICE.title &&
        (await p.locator(tid('privacy-gate-version')).innerText()).startsWith(
          'Version 1 · published ',
        ),
    )
    check(
      'and shows its text',
      (await p.locator(tid('privacy-gate-body')).innerText()).includes(
        'We delete them a year after',
      ),
    )
    const body = p.locator(tid('privacy-gate-body'))
    check(
      'the Markdown is shown formatted',
      (await body.locator('h2').count()) === 1 &&
        (await body.locator('strong').innerText()) === 'name' &&
        (await body.locator('li').count()) === 2,
    )
    await p.screenshot({ path: `${SHOTS}/02-gate.png` })

    await p.locator(tid('privacy-gate-decline')).click()
    await p.locator(tid('privacy-gate-declined')).waitFor({ timeout: 10000 })
    check(
      'declining explains and keeps them out',
      (await p.locator(tid('privacy-gate')).innerText()).includes('stays closed for now') &&
        !(await recordsShown(p)),
    )
    await p.screenshot({ path: `${SHOTS}/03-declined.png` })
    await p.locator(tid('privacy-gate-read-again')).click()
    await p.locator(tid('privacy-gate-accept')).waitFor({ timeout: 10000 })

    await p.locator(tid('privacy-gate-accept')).click()
    const listed = await p
      .waitForFunction(() => document.body.innerText.includes('Badge expired'), null, {
        timeout: 20000,
      })
      .then(
        () => true,
        () => false,
      )
    check('accepting opens the app on the records', listed && (await recordsShown(p)))
    check('the notice is gone', !(await gated(p)))

    const mine = acceptances().find(a => String(a.userID) === S.userID)
    check(
      'recorded as theirs, for v1',
      mine?.method === 'self' &&
        String(mine?.versionID) === String(notice().current.projectPrivacyNoticeVersionID) &&
        String(mine?.recordedBy) === S.userID,
      JSON.stringify(mine),
    )
    S.v1At = mine?.acceptedAt

    await openAsEndUser(page)
    check('a reload goes straight to the app', !(await gated(p)) && (await recordsShown(p)))
  },
)

drive('the admin sees the acceptance and the filter drops Needs to accept', async page => {
  await page.open(usersURL(), { until: tid(`eu-card-${S.userID}`) })
  check(
    'Acknowledged v1 on the day',
    await textIs(
      page,
      inCard(S.userID, 'privacy-text'),
      `Acknowledged v1 on ${await dayOf(page, S.v1At)}`,
    ),
  )
  check('one line on the card', (await oneLineFooter(page)) === true)
  await page.click(inCard(S.userID, 'name'), { until: tid('eu-panel-privacy-detail') })
  check(
    'the panel says they accepted it themselves',
    (await text(page, tid('eu-panel-privacy-detail'))) ===
      'Acknowledged by themselves in the application',
  )
  await page.click(tid('eu-back'), { until: tid('eu-register') })
  const options = await filterOptions(page, 'eu')
  check(
    'the filter no longer offers Needs to accept: nobody does',
    !options.some(o => o.startsWith('Needs to read and acknowledge')) &&
      options.includes('Acknowledged the current notice'),
    options.join(' | '),
  )
  await shot(page, '04-accepted-v1')
  await page.open(noticeURL(), { until: tid('pn-current-accepted') })
  check(
    'the notice counts it',
    (await text(page, tid('pn-current-accepted'))) === '1 of 1 end-user acknowledged it',
  )
})

drive('publishing v2 asks the end-user again', async page => {
  await publishInConsole(page, NOTICE.v2, { fresh: false })
  check('v2 is current', await textIs(page, tid('pn-current-version'), 'Current · v2'))
  await openUsers(page)
  check(
    'the end-user has to accept it',
    await textIs(
      page,
      inCard(S.userID, 'privacy-text'),
      "Hasn't acknowledged the current notice (v2)",
    ),
  )
  check('still one line on the card', (await oneLineFooter(page)) === true)
  await page.click(inCard(S.userID, 'name'), { until: tid('eu-panel-privacy-last') })
  check(
    'the panel says what they accepted before',
    (await text(page, tid('eu-panel-privacy-last'))) ===
      `Last acknowledged v1 on ${await dayOf(page, S.v1At)}`,
  )
  await shot(page, '05-published-v2')
  await page.click(tid('eu-back'), { until: tid('eu-register') })

  const stale = await asUser('POST', `/system/projects/${S.projectID}/privacy-notice/self/accept`, {
    versionID: String(notice().versions.find(v => v.number === 1).projectPrivacyNoticeVersionID),
  })
  check(
    'accepting v1 now is refused',
    /current privacy notice version/.test(stale.error || ''),
    JSON.stringify(stale),
  )

  const p = await openAsEndUser(page)
  check('the notice holds the app back again', (await gated(p)) && !(await recordsShown(p)))
  check(
    'showing version 2',
    (await p.locator(tid('privacy-gate-version')).innerText()).startsWith('Version 2 · ') &&
      (await p.locator(tid('privacy-gate-body')).innerText()).includes('phone number'),
  )
  await p.locator(tid('privacy-gate-accept')).click()
  await p
    .waitForFunction(() => document.body.innerText.includes('Badge expired'), null, {
      timeout: 20000,
    })
    .catch(() => {})
  check('accepting v2 opens the app', await recordsShown(p))
  check(
    'both acceptances are on record',
    acceptances().filter(a => String(a.userID) === S.userID).length === 2,
  )
})

drive('an acceptance of v3 recorded on their behalf lets them straight in', async page => {
  api('PUT', `/system/projects/${S.projectID}/privacy-notice/draft`, {
    title: NOTICE.title,
    body: NOTICE.v3,
  })
  api('POST', `/system/projects/${S.projectID}/privacy-notice/publish`)
  check('v3 is current', notice().current?.number === 3)

  await page.open(usersURL(), { until: tid(`eu-card-${S.userID}`) })
  check(
    'the end-user has to accept v3',
    await textIs(
      page,
      inCard(S.userID, 'privacy-text'),
      "Hasn't acknowledged the current notice (v3)",
    ),
  )
  await page.click(inCard(S.userID, 'name'), { until: tid('eu-panel-privacy-box') })
  await still(page)
  check(
    'the end-user offers to record it on their behalf, for v3',
    (await text(page, tid('eu-panel-privacy-box')))
      .toLowerCase()
      .includes('record acknowledgement on their behalf') &&
      (await text(page, tid('eu-panel-privacy'))).includes(
        'Only for an acknowledgement of version 3 given outside the application',
      ),
  )
  check(
    'and opens clean',
    !(await page.raw.locator(`${tid('eu-panel-privacy')} input`).isChecked()) &&
      (await page.raw.locator(tid('eu-panel-submit')).isDisabled()),
  )
  await page.raw.locator(tid('eu-panel-privacy')).click()
  await page.raw.locator(tid('eu-panel-privacy-note')).fill('signed paper copy')
  await shot(page, '06-record-on-behalf')
  await page.click(tid('eu-panel-submit'), { settle: 0 })
  await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  await page.click(tid('eu-back'), { until: tid('eu-register') })

  const v3 = notice().current.projectPrivacyNoticeVersionID
  const rec = acceptances().find(
    a => String(a.userID) === S.userID && String(a.versionID) === String(v3),
  )
  check(
    'recorded for v3 by the admin, with the note',
    rec?.method === 'recorded' &&
      rec?.note === 'signed paper copy' &&
      String(rec?.recordedBy) !== S.userID,
    JSON.stringify(rec),
  )
  check(
    'the card says so',
    await textIs(
      page,
      inCard(S.userID, 'privacy-text'),
      `Acknowledged v3 on ${await dayOf(page, rec?.acceptedAt)}`,
    ),
  )
  check('one line on the card, however it was given', (await oneLineFooter(page)) === true)
  await page.click(inCard(S.userID, 'name'), { until: tid('eu-panel-privacy-accepted') })
  check(
    'the panel says who recorded it, and how',
    /^Recorded on their behalf by .+ · signed paper copy$/.test(
      await text(page, tid('eu-panel-privacy-detail')),
    ),
    await text(page, tid('eu-panel-privacy-detail')),
  )
  check(
    'reopened, the end-user states the acceptance instead of offering it',
    (await page.raw.locator(tid('eu-panel-privacy')).count()) === 0,
  )
  await page.click(tid('eu-back'), { until: tid('eu-register') })

  const p = await openAsEndUser(page)
  check('the end-user goes straight to the app', !(await gated(p)) && (await recordsShown(p)))

  await page.open(noticeURL(), { until: tid('pn-history') })
  await page.click(tid('pn-history'), { until: tid('pn-history-dialog') })
  check(
    'the history opens in the pane',
    new URL(page.raw.url()).searchParams.get('notice') === 'history',
  )
  const listed = await page.raw.$$eval('[data-test-id^="pn-history-v"]', els =>
    els.map(e => e.dataset.testId.replace('pn-history-', '')),
  )
  check(
    'the history lists every version, newest first',
    listed.join() === 'v3,v2,v1',
    listed.join(),
  )
  await shot(page, '07-history')
  await page.click(`${tid('pn-history-v1')} button`, { until: tid('pn-read-body') })
  check(
    'a version reads in the pane under its own title',
    (await page.text(tid('panel-subtitle'))).startsWith('Version 1 · Published'),
    await page.text(tid('panel-subtitle')),
  )
  await page.click(tid('pn-back'), { until: tid('pn-panel') })
})

drive('a builder opening the app is never asked', async page => {
  const self = api('GET', `/system/projects/${S.projectID}/privacy-notice/self`)
  check(
    'the admin is not an end-user',
    self.endUser === false && self.required === false,
    JSON.stringify(self),
  )
  await page.raw.goto(appURL())
  await page.raw
    .waitForFunction(() => document.body.innerText.includes('Badge expired'), null, {
      timeout: 20000,
    })
    .catch(() => {})
  check(
    'the app opens with no notice',
    (await page.raw.locator(tid('privacy-gate')).count()) === 0 &&
      (await page.raw.evaluate(() => document.body.innerText.includes('Printer jammed'))),
  )
})

// A project tool call through the MCP server, as the agent.
const mcp = (tool, args) => {
  try {
    return JSON.parse(
      execFileSync('python3', [`${AGENT}mcp.py`, 'call', tool, JSON.stringify(args)], {
        encoding: 'utf8',
        stdio: ['ignore', 'pipe', 'pipe'],
      }),
    )
  } catch (err) {
    return { error: `${err.stdout || ''} ${err.message}` }
  }
}

const APP_SOURCE = '<!doctype html><html><body><h1>Ticket board</h1></body></html>'

const frameShows = async (p, text) => {
  for (let i = 0; i < 40; i++) {
    for (const f of p.frames()) {
      if (await f.evaluate(t => document.body?.innerText.includes(t), text).catch(() => false)) {
        return true
      }
    }
    await p.waitForTimeout(250)
  }
  return false
}

drive('a custom app of the project waits behind the notice too', async page => {
  const made = mcp('system_project_application_create', {
    projectID: S.projectID,
    name: `Ticket board ${STAMP}`,
    enabled: true,
    unify: JSON.stringify({ listed: true }),
  })
  S.appID = String(made.applicationID || '')
  const stored = mcp('system_project_application_source_set', {
    projectID: S.projectID,
    application: S.appID,
    source: APP_SOURCE,
    modules: JSON.stringify(['tickets']),
  })
  check('a custom app of the project', !!S.appID && !!stored.hash, JSON.stringify([made, stored]))
  allow('system', [
    [`corteza::system:application/${S.appID}`, 'read'],
    [`corteza::system:application/${S.appID}`, 'access'],
  ])
  api('PUT', `/system/projects/${S.projectID}/privacy-notice/draft`, {
    title: NOTICE.title,
    body: `${NOTICE.v3}\n\nThe ticket board shows your open tickets.`,
  })
  api('POST', `/system/projects/${S.projectID}/privacy-notice/publish`)

  const p = await endUserPage(page)
  await p.goto(`${HUMAN_WEBAPP}/app/${S.appID}`)
  await p
    .locator(tid('privacy-gate'))
    .waitFor({ timeout: 20000 })
    .catch(() => {})
  check('the app waits behind v4', await gated(p))
  check('nothing of the app is loaded', (await p.locator('iframe').count()) === 0)
  await p.locator(tid('privacy-gate-accept')).click()
  await gone({ raw: p }, tid('privacy-gate')).catch(() => {})
  check('accepting opens the app', !(await gated(p)) && (await frameShows(p, 'Ticket board')))
  await p.screenshot({ path: `${SHOTS}/08-custom-app.png` })
})

// Publishes the next version through the API; its number.
const publishNext = text => {
  api('PUT', `/system/projects/${S.projectID}/privacy-notice/draft`, {
    title: NOTICE.title,
    body: text,
  })
  api('POST', `/system/projects/${S.projectID}/privacy-notice/publish`)
  return notice().current.number
}

drive(
  'a record refused once a newer version is published, and the pane asks again for it',
  async page => {
    publishNext(`${NOTICE.v3}\n\nWe also keep your phone number.`)
    const recorded = () =>
      acceptances().filter(a => String(a.userID) === S.userID && a.method === 'recorded').length
    const before = recorded()
    await page.open(usersURL(), { until: tid(`eu-card-${S.userID}`) })
    await page.click(inCard(S.userID, 'name'), { until: tid('eu-panel-privacy-box') })
    await still(page)
    await page.raw.locator(tid('eu-panel-privacy')).click()
    await page.raw.locator(tid('eu-panel-privacy-note')).fill('signed paper copy')
    const newer = publishNext(`${NOTICE.v3}\n\nWe also keep your address.`)
    await page.click(tid('eu-panel-submit'), { settle: 0 })
    await page.raw
      .locator(`${tid('panel-status')}[data-status="error"]`)
      .waitFor({ timeout: 10000 })
    check('nothing is recorded', recorded() === before)
    check(
      `the record is unticked and offered for version ${newer}`,
      !(await page.raw.locator(`${tid('eu-panel-privacy')} input`).isChecked()) &&
        (await text(page, tid('eu-panel-privacy'))).includes(`version ${newer}`),
      await text(page, tid('eu-panel-privacy')),
    )
  },
  { allowProblems: true },
)

after('close the end-user browser and delete the end-user', async () => {
  await S.userContext?.close()
  if (process.env.DRIVE_KEEP) return
  if (S.appID) api('DELETE', `/system/application/${S.appID}`)
  for (const id of madeUsers) api('DELETE', `/system/users/${id}`)
  check(
    'the end-user is deleted',
    madeUsers.every(id => !!api('GET', `/system/users/${id}`).deletedAt),
  )
})
