// Setup › Infrastructure Providers, self-hosting and failover per entry, on a
// throwaway project made through the API. As the members themselves, by
// tokens the server CLI mints: a project owner declares an entry self-hosted
// with a failover target, which is kept trimmed; an overlong one is refused;
// an entry saved without either reads as managed with none declared; a
// builder, who only reads Setup, may not change it. In the console: a
// production entry with no failover is flagged, Self-hosted and a failover
// typed into its field save and survive a reload, a backups-only entry is
// never flagged, and the published version reads them as a line. A new
// revision carries both.
//
// Run: node dev/agent/drive.mjs dev/agent/checks/console/infra-providers.mjs
import { execFileSync } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { check, drive } from '../../drive.mjs'
import { stack } from '../../stack.mjs'
import { api, draftRevision, setLive, still, suiteUser, throwawayProject, tid } from './_shared.mjs'

const SHOTS = checkDir('infra-providers')
mkdirSync(SHOTS, { recursive: true })
const AGENT = fileURLToPath(new URL('../../', import.meta.url))
const { HUMAN_API } = stack()
const STAMP = Date.now().toString(36)

const S = {}
const infra = id => `/system/projects/${id}/infrastructure`
const url = id => `/projects/${id}/setup/infraProviders`
const count = (page, sel) => page.raw.locator(sel).count()
const text = async (page, sel) => (await page.text(sel)).replace(/\s+/g, ' ').trim()
const shot = (page, name) => page.raw.screenshot({ path: `${SHOTS}/${name}.png` })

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

const person = n => {
  const u = suiteUser(n)
  const email = api('GET', `/system/users/${u.id}`).email
  return { ...u, email, token: tokenOf(email) }
}

drive('members declare how each entry is hosted and fails over', async () => {
  S.projectID = throwawayProject(`Infra drive ${STAMP}`).projectID
  const owner = person(0)
  const builder = person(1)
  api('POST', `/system/projects/${S.projectID}/members`, {
    userID: owner.id,
    role: 'project-owner',
  })
  api('POST', `/system/projects/${S.projectID}/members`, { userID: builder.id, role: 'builder' })
  // The access index refreshes on its own after a membership change.
  await new Promise(r => setTimeout(r, 2500))

  const set = await as(owner, 'PUT', infra(S.projectID), {
    entries: [
      {
        name: 'Hetzner — Nuremberg',
        production: true,
        selfHosted: true,
        failover: ' Falkenstein ',
      },
      { name: 'AWS — eu-central-1', production: true },
      { name: 'OVHcloud — Roubaix', production: false },
    ],
    backup: true,
    backupAt: [],
  })
  const [hetzner, aws, ovh] = set.response?.entries || []
  check(
    'a project owner declares an entry self-hosted with its failover, trimmed',
    hetzner?.selfHosted === true && hetzner?.failover === 'Falkenstein',
    set.error || JSON.stringify(hetzner),
  )
  check(
    'an entry sent without either reads as managed with none declared',
    aws?.selfHosted === false && !aws?.failover,
    JSON.stringify(aws),
  )
  Object.assign(S, { hetzner: hetzner?.id, aws: aws?.id, ovh: ovh?.id })

  const long = await as(owner, 'PUT', infra(S.projectID), {
    entries: [{ name: 'Scaleway', failover: 'x'.repeat(201) }],
  })
  check(
    'an overlong failover target is refused',
    /failover target of at most 200/.test(long.error || ''),
    long.error,
  )

  const read = await as(builder, 'GET', infra(S.projectID))
  check('a builder reads it', read.response?.entries?.[0]?.failover === 'Falkenstein', read.error)
  const builderSet = await as(builder, 'PUT', infra(S.projectID), { entries: [] })
  check('and may not change it', /not allowed/.test(builderSet.error || ''), builderSet.error)
})

drive('the console flags a missing failover and saves what is declared', async page => {
  await page.raw.setViewportSize({ width: 1440, height: 1000 })
  await page.open(url(S.projectID), { until: tid(`ip-entry-${S.aws}`) })
  check(
    'a production entry with no failover is flagged',
    (await count(page, tid(`ip-no-failover-${S.aws}`))) === 1,
  )
  check(
    'one that declares it is not',
    (await count(page, tid(`ip-no-failover-${S.hetzner}`))) === 0,
  )
  check('nor is a backups-only entry', (await count(page, tid(`ip-no-failover-${S.ovh}`))) === 0)
  await still(page)
  await shot(page, '01-flagged')

  await page.click(`${tid(`ip-hosting-${S.aws}`)} ${tid('ip-hosting-self')}`)
  await page.raw
    .locator(`${tid(`ip-hosting-${S.aws}`)} ${tid('ip-hosting-self')}[aria-checked="true"]`)
    .waitFor({ timeout: 10000 })
  await page.fill(tid(`ip-failover-${S.aws}`), 'eu-west-1')
  await page.raw.locator(tid(`ip-failover-${S.aws}`)).press('Enter')
  await page.raw
    .locator(tid(`ip-no-failover-${S.aws}`))
    .waitFor({ state: 'detached', timeout: 10000 })
  const saved = api('GET', infra(S.projectID)).entries.find(e => e.id === S.aws)
  check(
    'Self-hosted and the typed failover are saved',
    saved?.selfHosted === true && saved?.failover === 'eu-west-1',
    JSON.stringify(saved),
  )

  await page.open(url(S.projectID), { until: tid(`ip-entry-${S.aws}`) })
  check(
    'and survive a reload',
    (await page.raw.locator(tid(`ip-failover-${S.aws}`)).inputValue()) === 'eu-west-1' &&
      (await count(
        page,
        `${tid(`ip-hosting-${S.aws}`)} ${tid('ip-hosting-self')}[aria-checked="true"]`,
      )) === 1,
  )
  check('the flag is gone', (await count(page, tid(`ip-no-failover-${S.aws}`))) === 0)
  await still(page)
  await shot(page, '02-declared')

  // Published: read as a line; the new revision carries both.
  setLive(S.projectID)
  await page.open(url(S.projectID), { until: tid(`ip-entry-${S.aws}`) })
  check(
    'the published version reads how it is hosted and fails over',
    (await count(page, tid(`ip-failover-${S.aws}`))) === 0 &&
      (await text(page, tid(`ip-continuity-${S.aws}`))) === 'Self-hosted · failover: eu-west-1' &&
      (await text(page, tid(`ip-continuity-${S.ovh}`))) === 'Managed · failover: none declared',
  )
  await still(page)
  await shot(page, '03-published')

  const draft = draftRevision(S.projectID)
  const copied = api('GET', infra(draft)).entries || []
  check(
    'a new revision carries both',
    copied.some(e => e.name === 'AWS — eu-central-1' && e.selfHosted && e.failover === 'eu-west-1'),
    JSON.stringify(copied),
  )
  // The published root goes back to a draft so the suite's clean-up can delete it.
  sql(`update projects set status='draft' where id=${S.projectID}`)
})
