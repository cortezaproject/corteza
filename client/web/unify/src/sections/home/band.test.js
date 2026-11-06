import { describe, expect, it } from 'vitest'
import { homeBand, setupSteps, welcomeStarters } from './band'

const fresh = { aiProviders: 0, smtp: false, signupOpen: true, users: 1, projects: 0 }
const ready = { aiProviders: 1, smtp: true, signupOpen: false, users: 3, projects: 2 }
const all = () => true
const none = () => false
const only =
  (...ops) =>
  op =>
    ops.includes(op)

const band = (can, instance, onboarding = {}, hasApps = true, extra = {}) =>
  homeBand({ steps: setupSteps({ can, instance, onboarding }), onboarding, hasApps, ...extra })

describe('setupSteps', () => {
  it('lists only the steps the person may do', () => {
    expect(setupSteps({ can: only('user.create'), instance: fresh }).map(s => s.key)).toEqual([
      'team',
    ])
    expect(setupSteps({ can: none, instance: fresh })).toEqual([])
  })

  it('reads each step as done from the instance', () => {
    const done = s => Object.fromEntries(s.map(x => [x.key, x.done]))
    expect(done(setupSteps({ can: all, instance: fresh }))).toEqual({
      aiProvider: false,
      email: false,
      signup: false,
      team: false,
      project: false,
    })
    expect(Object.values(done(setupSteps({ can: all, instance: ready })))).toEqual([
      true,
      true,
      true,
      true,
      true,
    ])
  })

  it('counts open sign-up as decided once an administrator chose to keep it', () => {
    const signup = instance =>
      setupSteps({ can: all, instance: { ...ready, ...instance } }).find(s => s.key === 'signup')
    expect(signup({ signupOpen: true }).done).toBe(false)
    expect(signup({ signupOpen: true, signupDecided: true }).done).toBe(true)
  })

  it('leaves out a step whose fact could not be read', () => {
    const steps = setupSteps({ can: all, instance: { ...fresh, smtp: undefined } })
    expect(steps.map(s => s.key)).not.toContain('email')
  })
})

describe('homeBand', () => {
  it('opens the wizard for whoever can set up a new instance', () => {
    expect(band(all, fresh)).toBe('wizard')
    expect(band(only('llm-provider.create'), fresh)).toBe('wizard')
  })

  it('keeps what is open as a checklist once the wizard is closed', () => {
    expect(band(all, fresh, { wizardClosedAt: 'x' })).toBe('checklist')
    expect(band(all, { ...ready, projects: 0 }, { wizardClosedAt: 'x' })).toBe('checklist')
  })

  it('shows the banner when an essential step is open and the checklist hidden', () => {
    const closed = { wizardClosedAt: 'x', checklistHiddenAt: 'x', welcomeDismissedAt: 'x' }
    expect(band(all, { ...ready, smtp: false }, closed)).toBe('needsSetup')
    expect(
      band(all, { ...ready, smtp: false }, closed, true, { setupHiddenThisSession: true }),
    ).toBe('none')
  })

  it('brings the checklist back once it is shown after it was hidden', () => {
    const hidden = { wizardClosedAt: 'x', checklistHiddenAt: '2026-11-06T10:00:00Z' }
    const open = { ...ready, smtp: false }
    expect(band(all, open, { ...hidden, checklistShownAt: '2026-11-06T11:00:00Z' })).toBe(
      'checklist',
    )
    expect(band(all, open, { ...hidden, checklistShownAt: '2026-11-06T09:00:00Z' })).toBe(
      'needsSetup',
    )
  })

  it('never shows setup to someone who may do none of it', () => {
    expect(band(none, fresh)).toBe('welcome')
    expect(band(only('project.create'), fresh)).toBe('welcome')
  })

  it('does not open the wizard for steps that are not essential', () => {
    expect(band(all, { ...ready, users: 1, projects: 0 })).toBe('welcome')
  })

  it('welcomes once, and says so when there is nothing to open', () => {
    expect(band(none, fresh, {}, false)).toBe('welcomeNoAccess')
    expect(band(none, fresh, { welcomeDismissedAt: 'x' })).toBe('none')
    expect(band(all, ready, { welcomeDismissedAt: 'x' })).toBe('none')
  })
})

describe('welcomeStarters', () => {
  const app = (url, name = url) => ({ name, unify: { url } })
  const apps = [app('admin/'), app('taq/'), app('desk/'), app('project/'), app('compose/')]

  it('puts what is waiting first, then projects and the desk, then the rest in order', () => {
    const out = welcomeStarters({ apps, openable: () => true, unread: 3, canAsk: true })
    expect(out.map(s => (s.kind === 'app' ? s.app.unify.url : s.kind))).toEqual([
      'attention',
      'project/',
      'desk/',
      'ask',
    ])
  })

  it('skips what the person cannot open', () => {
    const out = welcomeStarters({ apps, openable: a => a.unify.url !== 'project/' })
    expect(out.map(s => s.app.unify.url)).toEqual(['desk/', 'admin/', 'taq/', 'compose/'])
  })
})
