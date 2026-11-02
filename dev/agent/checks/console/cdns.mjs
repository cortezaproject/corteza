// Setup › Content Delivery Networks, end to end on a throwaway project made
// through the API. As the members themselves, by tokens the server CLI mints:
// a project owner adds, edits and removes a CDN on the draft; an approval with
// no approver, a decline with no reason, a host listed twice, cdnjs listed and
// another project's AI system are refused; a builder, who only reads Setup,
// sees it and cannot change it; someone outside the project sees nothing.
// What the version's code may load from is held to the approved ones: a custom
// app, a Custom block, a Content block and a template naming an unapproved
// host are refused on save and saved once it is approved, outside a project
// nothing changes, and Used by lists what loads from it. cdnjs is on by
// default; switched off, the served app and namespace say so without a
// re-save and a template using it is refused. The published version is
// read-only and its new revision carries a copy, the cdnjs switch included.
// In the console: the cdnjs card, a new CDN filled in and saved, an edit, the
// list view, cdnjs switched off, the published version read-only, and remove.
// Deleting the project takes its CDNs.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/cdns.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { stack } from '../../stack.mjs'
import {
  api,
  deleteProject,
  draftRevision,
  gone,
  setLive,
  still,
  suiteUser,
  throwawayProject,
  tid,
} from './_shared.mjs'

const SHOTS = checkDir('cdns')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const { HUMAN_API } = stack()
const STAMP = Date.now().toString(36)

const S = {}
const cdns = id => `/system/projects/${id}/cdns/`
const url = id => `/projects/${id}/setup/cdn`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

const JSDELIVR = 'https://cdn.jsdelivr.net'
const FONTS = 'https://fonts.googleapis.com'
const CDNJS = 'https://cdnjs.cloudflare.com'
const UNAPPROVED = /is not an approved content delivery network/

const DSN = () =>
  execFileSync(
    'bash',
    [
      '-c',
      'grep ^DB_DSN= "$0" | cut -d= -f2-',
      fileURLToPath(new URL('../../../../server/.env', import.meta.url)),
    ],
    { encoding: 'utf8' },
  ).trim()
const sql = q => execFileSync('psql', [DSN(), '-tAc', q], { encoding: 'utf8' }).trim()

// A token for a person, minted by the server CLI the way token.sh mints the agent's.
const tokenOf = email => {
  const out = execFileSync(
    'bash',
    [
      '-c',
      'source "$0/common.sh" && server_cli auth jwt "$1" --scope profile --scope api 2>&1',
      AGENT,
      email,
    ],
    { encoding: 'utf8' },
  )
  return out.match(/ey[\w-]+\.[\w-]+\.[\w-]+/)?.[0] || ''
}

/** One call as `who`: { response } or { error } (the error's message). */
const as = async (who, method, path, body) => {
  const res = await fetch(`${HUMAN_API}${path}`, {
    method,
    headers: { Authorization: `Bearer ${who.token}`, 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  const raw = await res.text()
  try {
    const out = JSON.parse(raw)
    return out.error ? { error: out.error.message } : { response: out.response }
  } catch {
    return { error: raw.split('\n')[0] }
  }
}

/** One call as the dev agent: { response } or { error }. */
const tryApi = (method, path, body) => {
  try {
    return { response: api(method, path, body) }
  } catch (err) {
    return { error: err.message }
  }
}

const person = n => {
  const u = suiteUser(n)
  const email = api('GET', `/system/users/${u.id}`).email
  return { ...u, email, token: tokenOf(email) }
}

const listAs = async (who, projectID = S.projectID) =>
  (await as(who, 'GET', cdns(projectID))).response || {}

const jsdelivr = extra => ({
  name: 'jsDelivr',
  operator: 'Prospect One',
  purpose: 'Chart.js for the dashboard app',
  hosts: [JSDELIVR],
  assets: [{ name: 'chart.js', version: '4.4.1', kind: 'JavaScript', pin: 'exact version + SRI' }],
  status: 'awaiting',
  ...extra,
})

const usesOf = c =>
  (c?.usedBy || [])
    .map(u => u.kind)
    .sort()
    .join()

const appSource = origin => ({
  source: `<!doctype html><html><head><script src="${origin}/npm/chart.js@4.4.1"></script></head><body><canvas></canvas></body></html>`,
  origins: [origin],
})

const contentPage = (ns, origin, extra = {}) => ({
  title: `CDN page ${STAMP}`,
  handle: `cdn_page_${STAMP}`,
  blocks: [
    {
      kind: 'Content',
      title: 'Hero',
      xywh: [0, 0, 12, 6],
      options: { body: `<p>Hello</p><img src="${origin}/img/logo.png">` },
    },
  ],
  ...extra,
  namespaceID: ns,
})

drive('the CDNs a project version lists, and what they let its code load', async () => {
  const project = throwawayProject(`CDN drive ${STAMP}`)
  S.projectID = project.projectID
  S.ns = project.namespaceID

  const owner = person(0)
  const builder = person(1)
  const outsider = person(2)
  api('POST', `/system/projects/${S.projectID}/members`, {
    userID: owner.id,
    role: 'project-owner',
  })
  api('POST', `/system/projects/${S.projectID}/members`, { userID: builder.id, role: 'builder' })
  S.owner = owner
  const other = throwawayProject(`CDN other ${STAMP}`).projectID
  const otherAi = api('POST', `/system/projects/${other}/ai-systems/`, {
    handle: `cdn_other_${STAMP}`,
    meta: { short: 'Not ours' },
  })
  // The access index refreshes on its own after a membership change.
  await new Promise(r => setTimeout(r, 2500))

  const first = await listAs(owner)
  check(
    'cdnjs is on by default and nothing is listed',
    first.cdnjs === true && (first.set || []).length === 0,
    JSON.stringify(first),
  )

  const made = await as(owner, 'POST', cdns(S.projectID), jsdelivr())
  const c = made.response
  check(
    'a project owner adds a CDN on the draft, awaiting approval',
    !!c?.projectCdnID && c.status === 'awaiting' && c.meta?.hosts?.[0] === JSDELIVR,
    made.error,
  )
  S.id = c?.projectCdnID

  const refusals = [
    ['an approval with no approver', { status: 'approved' }, /names the project member/],
    [
      'a decline with no reason',
      { status: 'declined', approverID: owner.id },
      /says why it was declined/,
    ],
    ['cdnjs listed as a host', { name: 'cdnjs again', hosts: [CDNJS] }, /platform's default/],
    ['a host with a path', { name: 'Pathy', hosts: [`${JSDELIVR}/npm`] }, /exact https origin/],
    [
      "another project's AI system",
      {
        name: 'Borrowed AI',
        hosts: ['https://ai.example.com'],
        ai: true,
        aiSystemID: String(otherAi.projectAiSystemID),
      },
      /this project version's own/,
    ],
  ]
  for (const [what, body, re] of refusals) {
    const r = await as(
      owner,
      'POST',
      cdns(S.projectID),
      jsdelivr({ name: 'Other', hosts: ['https://x.example.com'], ...body }),
    )
    check(`${what} is refused`, re.test(r.error || ''), r.error)
  }
  const twice = await as(owner, 'POST', cdns(S.projectID), jsdelivr({ name: 'jsDelivr again' }))
  check('a host listed twice is refused', /already listed/.test(twice.error || ''), twice.error)

  check('the owner lists it and may change it', (await listAs(owner)).set?.[0]?.canUpdate === true)
  const read = (await listAs(builder)).set || []
  check(
    'a builder, who only reads Setup, sees it read-only',
    read.length === 1 && read[0].canUpdate === false && read[0].canDelete === false,
    JSON.stringify(read.map(x => [x.projectCdnID, x.canUpdate])),
  )
  const builderEdit = await as(
    builder,
    'PUT',
    `${cdns(S.projectID)}${S.id}`,
    jsdelivr({ name: 'Mine' }),
  )
  check('and cannot change it', /not allowed/.test(builderEdit.error || ''), builderEdit.error)
  const builderMake = await as(
    builder,
    'POST',
    cdns(S.projectID),
    jsdelivr({ name: 'B', hosts: ['https://b.example.com'] }),
  )
  check('nor add one', /not allowed/.test(builderMake.error || ''), builderMake.error)
  const builderSwitch = await as(builder, 'PUT', `${cdns(S.projectID)}cdnjs`, { allowed: false })
  check('nor switch cdnjs', /not allowed/.test(builderSwitch.error || ''), builderSwitch.error)

  check(
    'someone outside the project lists nothing',
    ((await listAs(outsider)).set || []).length === 0,
  )
  const peek = await as(outsider, 'GET', `${cdns(S.projectID)}${S.id}`)
  check('and cannot read it', /not allowed/.test(peek.error || ''), peek.error)

  // What the version's code may load from.
  const app = api('POST', '/system/application/', {
    projectID: S.projectID,
    name: `CDN app ${STAMP}`,
    enabled: true,
    unify: { kind: 'custom', listed: true },
  })
  S.appID = String(app.applicationID)
  const appAwaiting = tryApi('PUT', `/system/application/${S.appID}/source`, appSource(JSDELIVR))
  check(
    'a custom app loading from an awaiting CDN is refused',
    UNAPPROVED.test(appAwaiting.error || ''),
    appAwaiting.error,
  )
  const pageAwaiting = tryApi(
    'POST',
    `/compose/namespace/${S.ns}/page/`,
    contentPage(S.ns, JSDELIVR),
  )
  check('so is a Content block', UNAPPROVED.test(pageAwaiting.error || ''), pageAwaiting.error)
  const customAwaiting = tryApi('POST', `/compose/namespace/${S.ns}/page/`, {
    ...contentPage(S.ns, JSDELIVR),
    handle: `cdn_custom_${STAMP}`,
    blocks: [{ kind: 'Custom', title: 'Chart', xywh: [0, 0, 12, 6], options: appSource(JSDELIVR) }],
  })
  check('and a Custom block', UNAPPROVED.test(customAwaiting.error || ''), customAwaiting.error)

  const tpl = api('POST', '/system/template/', {
    handle: `cdn_letter_${STAMP}`,
    type: 'text/html',
    meta: { short: 'Letter' },
    template: '<p>{{ .name }}</p>',
  })
  S.templateID = String(tpl.templateID)
  sql(`update templates set rel_project=${S.projectID} where id=${S.templateID}`)
  const fontsLink = `<link rel="stylesheet" href="${FONTS}/css2?family=Inter"><p>{{ .name }}</p>`
  const tplBody = template => ({
    handle: `cdn_letter_${STAMP}`,
    type: 'text/html',
    meta: { short: 'Letter' },
    template,
  })
  const tplRefused = tryApi('PUT', `/system/template/${S.templateID}`, tplBody(fontsLink))
  check(
    'a template naming an unlisted host is refused',
    UNAPPROVED.test(tplRefused.error || ''),
    tplRefused.error,
  )

  const approved = await as(
    owner,
    'PUT',
    `${cdns(S.projectID)}${S.id}`,
    jsdelivr({ status: 'approved', approverID: owner.id }),
  )
  check(
    'approved, it records who decided and when',
    approved.response?.status === 'approved' &&
      approved.response?.meta?.approverID === owner.id &&
      !!approved.response?.meta?.decidedAt,
    approved.error,
  )
  const fonts = await as(owner, 'POST', cdns(S.projectID), {
    name: 'Google Fonts',
    hosts: [FONTS],
    status: 'approved',
    approverID: owner.id,
  })
  S.fonts = fonts.response?.projectCdnID

  const appOk = tryApi('PUT', `/system/application/${S.appID}/source`, appSource(JSDELIVR))
  check('the app saves once its CDN is approved', !appOk.error, appOk.error)
  const pageOk = tryApi('POST', `/compose/namespace/${S.ns}/page/`, contentPage(S.ns, JSDELIVR))
  S.pageID = String(pageOk.response?.pageID || '')
  check('so does the Content block', !pageOk.error, pageOk.error)
  const tplOk = tryApi('PUT', `/system/template/${S.templateID}`, tplBody(fontsLink))
  check('and the template', !tplOk.error, tplOk.error)

  const loose = api('POST', '/system/application/', {
    name: `Loose app ${STAMP}`,
    enabled: true,
    unify: { kind: 'custom' },
  })
  S.looseID = String(loose.applicationID)
  const looseSrc = tryApi(
    'PUT',
    `/system/application/${S.looseID}/source`,
    appSource('https://unpkg.com'),
  )
  check('outside a project any listed origin still saves', !looseSrc.error, looseSrc.error)
  api('DELETE', `/system/application/${S.looseID}`)

  const listed = (await listAs(owner)).set || []
  const byId = id => listed.find(x => x.projectCdnID === id)
  check(
    'Used by lists the app and the page under jsDelivr, the template under Google Fonts',
    usesOf(byId(S.id)) === 'application,page' && usesOf(byId(S.fonts)) === 'template',
    JSON.stringify(listed.map(x => [x.name, x.usedBy])),
  )

  // cdnjs, switched off, is read at serve time.
  const cdnjsTpl = `<script src="${CDNJS}/ajax/libs/dayjs/1.11.10/dayjs.min.js"></script><p>x</p>`
  check(
    'a template using cdnjs saves while it is on',
    !tryApi('PUT', `/system/template/${S.templateID}`, tplBody(cdnjsTpl)).error,
  )
  const off = await as(owner, 'PUT', `${cdns(S.projectID)}cdnjs`, { allowed: false })
  check('the owner switches cdnjs off', off.response?.cdnjs === false, off.error)
  check(
    'the served app says so without a re-save',
    api('GET', `/system/application/${S.appID}/source`).sourceMeta?.noCdnjs === true,
  )
  check('and so does its namespace', api('GET', `/compose/namespace/${S.ns}`).noCdnjs === true)
  const tplOff = tryApi('PUT', `/system/template/${S.templateID}`, tplBody(cdnjsTpl))
  check(
    'a template using cdnjs is refused once it is off',
    /cdnjs.cloudflare.com is switched off/.test(tplOff.error || ''),
    tplOff.error,
  )
  api('PUT', `/system/template/${S.templateID}`, tplBody(fontsLink))

  const extra = await as(owner, 'POST', cdns(S.projectID), {
    name: 'Short lived',
    hosts: ['https://s.example.com'],
  })
  const drop = await as(owner, 'DELETE', `${cdns(S.projectID)}${extra.response?.projectCdnID}`)
  check('the owner removes one', !extra.error && !drop.error, extra.error || drop.error)

  // Published: the version's CDNs are as published; the new revision copies them.
  setLive(S.projectID)
  const late = await as(owner, 'POST', cdns(S.projectID), {
    name: 'Late',
    hosts: ['https://l.example.com'],
  })
  check('the published version takes no new CDN', /read-only/.test(late.error || ''), late.error)
  const lateSwitch = await as(owner, 'PUT', `${cdns(S.projectID)}cdnjs`, { allowed: true })
  check('nor a cdnjs switch', /read-only/.test(lateSwitch.error || ''), lateSwitch.error)
  S.draft = draftRevision(S.projectID)
  const copied = api('GET', cdns(S.draft))
  check(
    'a new revision carries a copy of its CDNs and the cdnjs switch',
    (copied.set || []).length === 2 &&
      copied.set.every(x => ![S.id, S.fonts].includes(x.projectCdnID)) &&
      copied.cdnjs === false,
    JSON.stringify([copied.cdnjs, (copied.set || []).map(x => [x.projectCdnID, x.name])]),
  )
  S.copy = (copied.set || []).find(x => x.name === 'jsDelivr')?.projectCdnID
})

drive('the console lists, adds, edits and removes CDNs', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 900 })
  // Back on, so the switch can be thrown from the card.
  api('PUT', `${cdns(S.draft)}cdnjs`, { allowed: true })
  await page.open(url(S.draft), { until: tid(`cdn-card-${S.copy}`) })
  check(
    'the section is no longer marked unbuilt',
    (await count(page, tid('section-unbuilt-cdn'))) === 0,
  )
  check(
    'the cdnjs card leads, on',
    (await count(page, `${tid('cdn-card-cdnjs')} ${tid('cdn-cdnjs-on')}`)) === 1,
  )
  check(
    'the copied CDN reads approved',
    (await count(page, `${tid(`cdn-card-${S.copy}`)} ${tid('cdn-card-status-approved')}`)) === 1,
  )
  check(
    'the counts read 2 approved',
    (await text(page, tid('cdn-counts'))).startsWith('2 approved'),
  )
  await still(page)
  await shot(page, '01-register')

  await page.click(tid('cdn-new'), { until: tid('cdn-panel') })
  check(
    'Add is off until it has a name and a host',
    await page.raw.locator(tid('cdn-panel-submit')).isDisabled(),
  )
  await page.fill(tid('cdn-name'), 'Hugging Face')
  await page.fill(tid('cdn-operator'), 'Hugging Face, Inc.')
  await page.fill(tid('cdn-host-0-input'), 'https://cdn-lfs.huggingface.co/models')
  check(
    'a host with a path is flagged',
    (await text(page, tid('cdn-hosts'))).includes('exact https address'),
  )
  await page.fill(tid('cdn-host-0-input'), 'https://cdn-lfs.huggingface.co')
  await page.raw.locator(`${tid('cdn-ai-yes')} input`).click({ force: true })
  await page.fill(tid('cdn-ai-why'), 'A sentiment model that runs in the browser')
  await page.click(tid('cdn-asset-add'), { until: tid('cdn-asset-0') })
  await page.fill(tid('cdn-asset-0-name'), 'distilbert-sst2')
  await page.fill(tid('cdn-asset-0-pin'), 'latest')
  check('an unpinned asset is flagged', (await count(page, tid('cdn-asset-0-unpinned'))) === 1)
  await page.raw.locator(`${tid('cdn-status-declined')} input`).click({ force: true })
  check(
    'declined with no approver or reason keeps it from saving',
    await page.raw.locator(tid('cdn-panel-submit')).isDisabled(),
  )
  await page.click(tid('cdn-approver'), { until: tid(`cdn-approver-${S.owner.id}`) })
  await page.raw.locator(tid(`cdn-approver-${S.owner.id}`)).click()
  await page.fill(tid('cdn-decline-reason'), 'Unpinned model weights')
  await still(page)
  await shot(page, '02-new')
  await page.click(tid('cdn-panel-submit'))
  await page.raw.waitForURL(/panel=\d+/, { timeout: 10000 })
  check('without a discard question', !(await count(page, '.p-dialog')))
  const made = (api('GET', cdns(S.draft)).set || []).find(x => x.name === 'Hugging Face')
  S.made = made?.projectCdnID
  check(
    'it is saved on the draft, declined, as an AI system',
    made?.status === 'declined' &&
      made?.meta?.ai === true &&
      made?.meta?.approverID === S.owner.id &&
      made?.meta?.declineReason === 'Unpinned model weights',
    JSON.stringify(made),
  )

  await page.open(`${url(S.draft)}?panel=${S.made}`, { until: tid('cdn-panel') })
  await still(page)
  check('the pane opens clean', await page.raw.locator(tid('cdn-panel-submit')).isDisabled())
  await page.fill(tid('cdn-asset-0-pin'), 'sha256-abc123')
  check(
    'an asset edit makes it dirty',
    !(await page.raw.locator(tid('cdn-panel-submit')).isDisabled()),
  )
  await page.click(tid('cdn-panel-submit'))
  await page.raw.locator(`${tid('panel-status')}[data-status="saved"]`).waitFor({ timeout: 10000 })
  check(
    'the edit saves',
    api('GET', `${cdns(S.draft)}${S.made}`).meta?.assets?.[0]?.pin === 'sha256-abc123',
  )
  await page.click(tid('cdn-back'), { until: tid('cdn-register') })
  check(
    'its card reads declined, as an AI system',
    (await count(page, `${tid(`cdn-card-${S.made}`)} ${tid('cdn-card-status-declined')}`)) === 1,
  )

  await page.click(tid('cdn-cdnjs-switch'), { until: tid('cdn-cdnjs-off') })
  check(
    'cdnjs switched off says what that means',
    (await count(page, tid('cdn-cdnjs-off-note'))) === 1,
  )
  check('and the server has it off', api('GET', cdns(S.draft)).cdnjs === false)
  await still(page)
  await shot(page, '03-cards')

  await page.click(tid('view-list'), { until: tid(`cdn-row-${S.made}`) })
  check(
    'the list view lists cdnjs and the three',
    (await count(page, tid('cdn-row-cdnjs'))) === 1 &&
      (await count(page, tid(`cdn-row-${S.copy}`))) === 1,
  )
  await still(page)
  await shot(page, '04-list')
  await page.click(tid('view-cards'), { until: tid(`cdn-card-${S.made}`) })

  await page.click(tid(`cdn-card-${S.made}`), { until: tid('cdn-panel') })
  await page.click(tid('panel-delete'), { until: tid('cdn-delete-confirm') })
  await page.click(tid('cdn-delete-confirm'), { until: tid('cdn-register') })
  await gone(page, tid(`cdn-card-${S.made}`))
  check('remove takes it off', (api('GET', cdns(S.draft)).set || []).length === 2)

  await page.open(url(S.projectID), { until: tid(`cdn-card-${S.id}`) })
  check(
    'the published version offers no Add and no cdnjs switch',
    (await count(page, tid('cdn-new'))) === 0 && (await count(page, tid('cdn-cdnjs-switch'))) === 0,
  )
  await page.click(tid(`cdn-card-${S.id}`), { until: tid('cdn-panel') })
  check(
    'and its pane is read-only',
    (await page.raw.locator(tid('cdn-name')).isDisabled()) &&
      (await count(page, tid('cdn-panel-submit'))) === 0 &&
      (await count(page, tid('cdn-host-add'))) === 0,
  )
  check(
    'it shows what uses it',
    (await count(page, tid(`cdn-used-by-application-${S.appID}`))) === 1,
    await text(page, tid('cdn-used-by')),
  )
  await still(page)
  await shot(page, '05-published')
})

drive('deleting a project takes its CDNs', async () => {
  const p = throwawayProject(`CDN delete ${STAMP}`).projectID
  api('POST', cdns(p), { name: 'Goes with the project', hosts: ['https://g.example.com'] })
  deleteProject(p)
  check(
    'no live CDN of the deleted project is left',
    sql(`select count(*) from project_cdns where rel_project=${p} and deleted_at is null`) === '0',
  )
  api('DELETE', `/system/template/${S.templateID}`)
  // The published root goes back to a draft so the suite's clean-up can delete it.
  sql(`update projects set status='draft' where id=${S.projectID}`)
})
