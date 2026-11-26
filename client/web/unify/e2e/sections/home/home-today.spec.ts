import type { Page } from '@playwright/test'
import { expect, test } from '../../fixtures'

// Today on Home: the sentence about the day, the one thing first (Now), the
// rest in Home's order (Then), what changed while the person was away, and
// the Ask box beside the work or in its place when nothing waits
// (contract: sections/home/home.intent.md). Every read Today makes answers
// with a fixed set, and the browser's clock stands at ten in the morning, so
// the order does not depend on the database or the hour.

const NOW = new Date()
NOW.setHours(10, 0, 0, 0)
const at = (h: number) => new Date(NOW.getTime() + h * 3600 * 1000).toISOString()

// The person reads as having closed the setup guide, whatever the database
// holds, so the guide does not open over the page.
const setupClosed = (page: Page) =>
  page.route(/\/api\/system\/users\/\d+$/, async route => {
    if (route.request().method() !== 'GET') return route.continue()
    const res = await route.fetch()
    const body = await res.json()
    const closed = new Date().toISOString()
    if (body.response?.meta)
      body.response.meta.onboarding = {
        wizardClosedAt: closed,
        welcomeDismissedAt: closed,
        checklistHiddenAt: closed,
      }
    await route.fulfill({ response: res, json: body })
  })

// The id of the person a request's bearer token speaks for.
const userOf = (auth = '') => {
  const payload = auth.replace(/^Bearer\s+/i, '').split('.')[1] || ''
  try {
    return String(JSON.parse(Buffer.from(payload, 'base64url').toString()).sub || '')
  } catch {
    return ''
  }
}

const json = (response: unknown) => ({ json: { response } })

type Data = {
  open?: unknown[]
  resolved?: unknown[]
  approvals?: unknown[]
  reminders?: unknown[]
  notifications?: unknown[]
}

type Call = { method: string; path: string; body: any }

// Answers Today's reads with the given sets, and its writes with what they
// would return; gives back the desk-list URLs read and every write made.
const todayData = async (page: Page, data: Data) => {
  const deskReads: string[] = []
  const calls: Call[] = []
  const record = (route: any) => {
    const req = route.request()
    calls.push({
      method: req.method(),
      path: new URL(req.url()).pathname.replace(/^\/api\/system/, ''),
      body: req.postDataJSON(),
    })
  }
  await page.route(/\/api\/system\/project-requests\/(\?.*)?$/, route => {
    const url = route.request().url()
    deskReads.push(url)
    return route.fulfill(
      json({
        filter: {},
        set: url.includes('resolvedAfter') ? data.resolved || [] : data.open || [],
      }),
    )
  })
  await page.route(/\/api\/system\/project-requests\/approvals(\?.*)?$/, route =>
    route.fulfill(json({ set: data.approvals || [] })),
  )
  await page.route(/\/api\/system\/projects\/9100\/roles(\?.*)?$/, route =>
    route.fulfill(
      json({
        set: [
          { role: 'governance-owner', userIDs: [userOf(route.request().headers().authorization)] },
        ],
      }),
    ),
  )
  await page.route(/\/api\/system\/projects\/9100\/requests\/\d+\/messages/, route => {
    if (route.request().method() === 'POST') {
      record(route)
      return route.fulfill(json({ messageID: '9602', body: route.request().postDataJSON().body }))
    }
    return route.fulfill(
      json([
        {
          messageID: '9601',
          body: 'All shortlisted candidates vanished after the import.',
          createdAt: at(-5),
          createdBy: '1',
        },
      ]),
    )
  })
  await page.route(/\/api\/system\/projects\/9100\/requests\/\d+$/, route => {
    record(route)
    return route.fulfill(json({ ...route.request().postDataJSON(), requestID: '9001' }))
  })
  await page.route(/\/api\/system\/projects\/9101\/gates$/, route =>
    route.fulfill(json({ settings: { evidence: 'required' }, requests: [] })),
  )
  await page.route(/\/api\/system\/projects\/9101\/gates\/requests\/\d+\/sign$/, route => {
    record(route)
    return route.fulfill(json({ settings: {}, requests: [] }))
  })
  await page.route(/\/api\/system\/reminder\/\d+\/(dismiss|snooze)$/, route => {
    record(route)
    return route.fulfill(json({ reminderID: '9401' }))
  })
  await page.route(/\/api\/system\/agents\/(\?.*)?$/, route =>
    route.fulfill(
      json({
        filter: {},
        set: [
          {
            agentID: '9700',
            handle: 'assistant',
            status: 'active',
            meta: { system: true, offer: { everyone: true } },
          },
        ],
      }),
    ),
  )
  await page.route(/\/api\/system\/agents\/9700\/exec$/, route => {
    record(route)
    return route.fulfill(
      json({ output: 'Check the import log first.', status: 'completed', conversationID: '9800' }),
    )
  })
  await page.route(/\/api\/system\/users\/\?/, route =>
    route.fulfill(json({ filter: {}, set: [{ userID: '1', name: 'Maja Kovač' }] })),
  )
  await page.route(/\/api\/system\/reminder\/(\?.*)?$/, route =>
    route.fulfill(json({ filter: {}, set: data.reminders || [] })),
  )
  await page.route(/\/api\/system\/notification\/(\?.*)?$/, route =>
    route.fulfill(json({ filter: {}, set: data.notifications || [] })),
  )
  return { deskReads, calls }
}

const request = (
  id: string,
  ref: string,
  type: string,
  left: number,
  priority: string,
  status = 'assigned',
) => ({
  requestID: id,
  projectID: '9100',
  ref,
  type,
  title: `${ref} title`,
  status,
  priority,
  meta: { slaPolicy: 'standard', respondMins: 0, resolveMins: 480 },
  respondBy: '',
  resolveBy: at(left),
  respondedAt: at(-6),
})

const note = (id: string, title: string, link: string, hoursAgo: number) => ({
  notificationID: id,
  kind: 'simple',
  createdAt: at(-hoursAgo),
  config: { simple: { title, link } },
})

const busyDay: Data = {
  open: [
    request('9002', 'FR-9002', 'feature_request', 30, 'high'),
    request('9001', 'INC-9001', 'incident', -2, 'low'),
    request('9003', 'TSK-9003', 'task', 6, 'normal'),
    request('9004', 'INC-9004', 'incident', 20, 'normal', 'waiting_customer'),
  ],
  resolved: [
    { ...request('9005', 'INC-9005', 'incident', 4, 'normal', 'resolved'), resolvedAt: at(-1) },
  ],
  approvals: [
    {
      id: '9301',
      versionID: '9101',
      projectID: '9100',
      gate: 'comply',
      state: 'open',
      note: 'Ready for sign-off',
      requestedBy: '1',
      requestedAt: at(-20),
      signatories: ['governance-owner'],
      signatures: [],
    },
  ],
  reminders: [{ reminderID: '9401', remindAt: at(-1), payload: { title: 'Call the supplier' } }],
  notifications: [
    note('9501', 'INC-9001 · status changed', '/desk/incidents?panel=9001', 1),
    note('9502', 'INC-9001 · assigned to you', '/desk/incidents?panel=9001', 2),
    note('9503', 'FR-9002 · new comment', '/desk/features?panel=9002', 3),
  ],
}

const byTestId = (page: Page, id: string) => page.locator(`[data-test-id="${id}"]`)

test('today says what waits, puts the late request first and opens it', async ({ page }) => {
  await page.clock.setSystemTime(NOW)
  await setupClosed(page)
  await todayData(page, busyDay)
  await page.goto('/?stay=1')

  await expect(byTestId(page, 'home-today')).toBeVisible({ timeout: 20000 })
  await expect(byTestId(page, 'home-logo')).toHaveCount(0)

  // The sentence: late work, who waits on the person, what is due today.
  await expect(byTestId(page, 'home-greeting')).toContainText(
    'One request is late, Maja is waiting for your signature, and two things are due today.',
  )
  // The day line: the late request, what is due today and what was done.
  const pin = (state: string) =>
    page.locator(`[data-test-id="home-today-pin"][data-state="${state}"]`)
  await expect(pin('late')).toHaveCount(1)
  await expect(pin('due')).toHaveCount(2)
  await expect(pin('done')).toHaveCount(1)
  await expect(pin('late')).toHaveAttribute('aria-label', 'INC-9001, late')
  // A dot and its label answer each other's hover.
  const tskDot = page.locator('[data-test-id="home-today-pin"][aria-label^="TSK-9003"]')
  const tskLabel = byTestId(page, 'home-today-pin-label').filter({ hasText: 'TSK-9003' })
  await tskLabel.hover()
  await expect(tskDot).toHaveClass(/scale-125/)
  await page.mouse.move(0, 0)
  await expect(tskDot).not.toHaveClass(/scale-125/)
  await tskDot.hover()
  await expect(tskLabel).toHaveClass(/underline/)
  await page.mouse.move(0, 0)

  // Now: the breached request, with its latest message.
  // Under the title: the kind, the reference, then the rest.
  await expect(byTestId(page, 'home-now-title')).toHaveText('INC-9001 title')
  await expect(byTestId(page, 'home-now-kind')).toHaveText(/^Incident\s*·\s*INC-9001 · Assigned/)
  await expect(byTestId(page, 'home-now-sla-9001-state')).toContainText('Breached')
  await expect(byTestId(page, 'home-now')).not.toContainText('Past its deadline')
  await expect(byTestId(page, 'home-now-latest')).toContainText(
    'All shortlisted candidates vanished',
  )

  // Then: the approval, what is due today by time, the rest; the request
  // waiting on its customer folded under them.
  const then = byTestId(page, 'home-then-item')
  await expect(then).toHaveCount(4)
  await expect(then.nth(0)).toContainText('Ready for sign-off')
  await expect(then.nth(0)).toContainText('Asked by Maja')
  await expect(then.nth(1)).toContainText('Call the supplier')
  await expect(then.nth(2)).toContainText('TSK-9003')
  await expect(then.nth(3)).toContainText('FR-9002')
  await expect(byTestId(page, 'home-then-waiting')).toContainText('One waiting on others')
  await expect(byTestId(page, 'home-then-waiting')).not.toContainText('INC-9004')
  await byTestId(page, 'home-then-waiting-toggle').click()
  // Unfolded, they are the same rows as above, the kind and status under the
  // title.
  const waitingRow = byTestId(page, 'home-then-waiting-item')
  await expect(waitingRow).toHaveCount(1)
  await expect(waitingRow).toContainText('INC-9004')
  await expect(waitingRow).toContainText(/Incident\s*·\s*INC-9004/)

  // The Ask box names what waits.
  await expect(byTestId(page, 'home-ask-suggestion').first()).toContainText('Summarise INC-9001')

  // The Ask box spans the page, between the day line and the work.
  const ask = (await byTestId(page, 'home-ask').boundingBox())!
  const nowCard = (await byTestId(page, 'home-now').boundingBox())!
  const dayLine = (await byTestId(page, 'home-today-line').boundingBox())!
  expect(ask.width).toBeGreaterThan(nowCard.width + 200)
  expect(ask.y).toBeGreaterThan(dayLine.y + dayLine.height)
  expect(ask.y + ask.height).toBeLessThanOrEqual(nowCard.y)

  // Updates about one thing are one row.
  const updates = byTestId(page, 'notifications-digest-item')
  await expect(updates).toHaveCount(2)
  await expect(updates.nth(0).locator('[data-notification-count]')).toHaveText('×2')
  await expect(byTestId(page, 'home-since-label')).toHaveText(/since this morning/i)

  // The sentence's late part opens the request in its Service Desk section.
  await byTestId(page, 'home-today-part-late').click()
  await expect(page).toHaveURL(/\/desk\/incidents\?panel=9001/)
})

test("with nothing waiting, the question takes the work's place", async ({ page }) => {
  await page.clock.setSystemTime(NOW)
  await setupClosed(page)
  await todayData(page, { resolved: busyDay.resolved })
  await page.goto('/?stay=1')

  await expect(byTestId(page, 'home-today')).toBeVisible({ timeout: 20000 })
  await expect(byTestId(page, 'home-greeting')).toContainText("You're clear")
  await expect(byTestId(page, 'home-today-nothing')).toHaveText('One thing done today.')
  await expect(byTestId(page, 'home-now')).toHaveCount(0)
  await expect(byTestId(page, 'home-then')).toHaveCount(0)
  await expect(byTestId(page, 'home-ask')).toHaveCount(1)
  await expect(page.locator('#home-ask-input')).toHaveAttribute('rows', '4')
})

test('without the Service Desk, Today reads no requests', async ({ page }) => {
  await page.clock.setSystemTime(NOW)
  await setupClosed(page)
  await page.route(/\/api\/system\/application\/(\?.*)?$/, async route => {
    const res = await route.fetch()
    const body = await res.json()
    body.response.set = (body.response.set || []).filter(
      (a: any) => String(a.unify?.url || '').replace(/^\/+|\/+$/g, '') !== 'desk',
    )
    await route.fulfill({ response: res, json: body })
  })
  const { deskReads } = await todayData(page, {
    ...busyDay,
    reminders: [],
  })
  await page.goto('/?stay=1')

  await expect(byTestId(page, 'home-today')).toBeVisible({ timeout: 20000 })
  await expect(byTestId(page, 'home-today-nothing')).toHaveText('Nothing is waiting on you.')
  await expect(byTestId(page, 'home-now')).toHaveCount(0)
  expect(deskReads).toHaveLength(0)
})

test('the Now card acts in place and puts things off', async ({ page }) => {
  await page.clock.setSystemTime(NOW)
  await setupClosed(page)
  const { calls } = await todayData(page, {
    ...busyDay,
    open: [
      request('9001', 'INC-9001', 'incident', -2, 'low', 'new'),
      ...(busyDay.open as any[]).filter(r => r.requestID !== '9001'),
    ],
  })
  await page.goto('/?stay=1')
  await expect(byTestId(page, 'home-now-title')).toContainText('INC-9001 title', {
    timeout: 20000,
  })
  const last = (path: RegExp) => calls.filter(c => path.test(c.path)).at(-1)

  // @Human drafts the note from the request; the person posts it.
  await byTestId(page, 'home-now-draft').click()
  await expect(byTestId(page, 'home-now-note')).toHaveValue('Check the import log first.')
  expect(last(/\/agents\/9700\/exec$/)?.body.input).toContain('INC-9001')
  await byTestId(page, 'home-now-post').click()
  await expect(page.locator('[data-toast]', { hasText: 'Note posted' })).toBeVisible()
  expect(last(/\/messages$/)).toMatchObject({
    method: 'POST',
    path: '/projects/9100/requests/9001/messages',
    body: { body: 'Check the import log first.' },
  })

  // A new request is started from here: saved as listed, In progress.
  await byTestId(page, 'home-now-start').click()
  await expect(page.locator('[data-toast]', { hasText: 'Work started' })).toBeVisible()
  expect(last(/\/requests\/9001$/)).toMatchObject({
    method: 'PUT',
    body: { status: 'in_progress', title: 'INC-9001 title' },
  })

  // Not now: the next thing comes up, the request goes to the end of Then.
  await byTestId(page, 'home-now-later').click()
  await expect(byTestId(page, 'home-now-title')).toHaveText('Ready for sign-off')
  await expect(byTestId(page, 'home-now-kind')).toContainText('Asked by Maja')
  await expect(byTestId(page, 'home-then-item').last()).toContainText('INC-9001')

  // A gate asking for evidence signs only with a note.
  await expect(byTestId(page, 'home-now-sign')).toBeDisabled()
  await byTestId(page, 'home-now-sign-note').fill('Checked the export')
  await byTestId(page, 'home-now-sign').click()
  await expect(page.locator('[data-toast]', { hasText: 'Signed' })).toBeVisible()
  expect(last(/\/sign$/)).toMatchObject({
    path: '/projects/9101/gates/requests/9301/sign',
    body: { note: 'Checked the export' },
  })

  // A reminder is done, or moved to tomorrow morning.
  await byTestId(page, 'home-now-later').click()
  await expect(byTestId(page, 'home-now-title')).toHaveText('Call the supplier')
  await byTestId(page, 'home-now-done').click()
  await expect.poll(() => last(/\/dismiss$/)?.path).toBe('/reminder/9401/dismiss')
  await byTestId(page, 'home-now-snooze-tomorrow').click()
  const tomorrow = new Date(NOW)
  tomorrow.setDate(tomorrow.getDate() + 1)
  tomorrow.setHours(9, 0, 0, 0)
  await expect.poll(() => last(/\/snooze$/)?.body.remindAt).toBe(tomorrow.toISOString())

  // What was put off stays put off for the browser session.
  await page.reload()
  await expect(byTestId(page, 'home-now-title')).toHaveText('Call the supplier', {
    timeout: 20000,
  })
})
