import { describe, expect, it } from 'vitest'
import {
  externalFormPayload,
  externalFormSnapshot,
  formProblems,
  readinessOf,
  requiredControls,
  requirementCounts,
  requirementsOf,
  toExternalForm,
  toForm,
} from './externalForms'

const formChanged = (form, saved) => externalFormSnapshot(form) !== externalFormSnapshot(saved)

const RAW = {
  projectExternalFormID: '11',
  projectID: '7',
  name: 'Benefit change',
  url: 'https://forms.example.com/benefit',
  access: 'signin',
  clientID: '30',
  meta: {
    description: 'Citizens report a change',
    controls: ['https', 'session'],
    maintainer: { type: 'org', name: 'Acme', contact: 'ops@acme.test' },
    source: { version: 'v2', repo: 'https://git.example.com/f', ref: 'abc', note: '' },
  },
  requirements: [
    { key: 'auth', met: true },
    { key: 'sec', met: false, missing: ['validate'] },
    { key: 'code', met: true },
    { key: 'maint', met: true },
  ],
  canUpdate: true,
}

const CLIENTS = [
  { id: '30', grant: 'authorization_code' },
  { id: '31', grant: 'client_credentials' },
]

const byKey = reqs => Object.fromEntries(reqs.map(r => [r.key, r]))

describe('toExternalForm', () => {
  it('reads the server payload', () => {
    const f = toExternalForm(RAW)
    expect(f).toMatchObject({
      id: '11',
      clientID: '30',
      access: 'signin',
      maintainer: { type: 'org', name: 'Acme', userID: '' },
      canUpdate: true,
      canDelete: false,
    })
    expect(f.requirements[1].missing).toEqual(['validate'])
  })

  it('reads no client as none', () => {
    expect(toExternalForm({ ...RAW, clientID: '0' }).clientID).toBe('')
  })
})

describe('requiredControls', () => {
  it('lists the controls of each access', () => {
    expect(requiredControls('public')).toEqual([
      'https',
      'validate',
      'nostore',
      'csp',
      'bot',
      'rate',
      'scope',
    ])
    expect(requiredControls('signin')).toEqual(['https', 'validate', 'nostore', 'csp', 'session'])
  })
})

describe('requirementsOf', () => {
  const ready = {
    ...toForm(null),
    access: 'public',
    clientID: '31',
    controls: requiredControls('public'),
    maintainer: { type: 'ai', userID: '', name: 'Claude Code', contact: '' },
    source: { version: 'v1', repo: 'https://git.example.com/f', ref: 'abc', note: '' },
  }

  it('meets all four for a public form on any client', () => {
    expect(requirementsOf(ready, CLIENTS).every(r => r.met)).toBe(true)
  })

  it('needs a sign-in client for a sign-in form', () => {
    const f = { ...ready, access: 'signin', controls: requiredControls('signin') }
    expect(byKey(requirementsOf(f, CLIENTS)).auth).toMatchObject({ met: false, reason: 'machine' })
    expect(byKey(requirementsOf({ ...f, clientID: '30' }, CLIENTS)).auth.met).toBe(true)
  })

  it('names what is missing', () => {
    const got = byKey(requirementsOf({ ...toForm(null), clientID: '99' }, CLIENTS))
    expect(got.auth).toMatchObject({ met: false, reason: 'missing' })
    expect(got.sec.missing).toEqual(requiredControls('public'))
    expect(got.code.met).toBe(false)
    expect(got.maint.met).toBe(false)
  })

  it('needs a picked person, or a name for the others', () => {
    const person = { ...ready, maintainer: { type: 'person', userID: '', name: 'X', contact: '' } }
    expect(byKey(requirementsOf(person, CLIENTS)).maint.met).toBe(false)
    person.maintainer.userID = '5'
    expect(byKey(requirementsOf(person, CLIENTS)).maint.met).toBe(true)
  })

  it('needs the version, repository and ref of the source', () => {
    const f = { ...ready, source: { ...ready.source, ref: ' ' } }
    expect(byKey(requirementsOf(f, CLIENTS)).code.met).toBe(false)
  })
})

describe('the form', () => {
  it('opens clean from a saved form', () => {
    const f = toExternalForm(RAW)
    expect(formChanged(toForm(f), toForm(f))).toBe(false)
  })

  it('sees a change in a control, the maintainer or the source', () => {
    const saved = toForm(toExternalForm(RAW))
    expect(formChanged({ ...saved, controls: ['session', 'https'] }, saved)).toBe(false)
    expect(formChanged({ ...saved, controls: ['https'] }, saved)).toBe(true)
    expect(formChanged({ ...saved, maintainer: { ...saved.maintainer, name: 'B' } }, saved)).toBe(
      true,
    )
    expect(formChanged({ ...saved, source: { ...saved.source, ref: 'def' } }, saved)).toBe(true)
  })

  it('needs a name and a web address', () => {
    expect(formProblems(toForm(null))).toEqual(['name'])
    const f = toForm(null)
    f.name = 'X'
    f.url = 'forms/1'
    f.source.repo = 'git@host:f'
    expect(formProblems(f)).toEqual(['url'])
  })
})

describe('externalFormPayload', () => {
  it('sends only the controls the access lists, and the maintainer its type uses', () => {
    const form = toForm(toExternalForm(RAW))
    form.access = 'public'
    form.controls = ['https', 'session', 'bot']
    form.maintainer = { type: 'person', userID: '5', name: 'stale', contact: '' }
    const p = externalFormPayload(form, { projectID: 7, externalForm: toExternalForm(RAW) })
    expect(p).toMatchObject({
      projectID: '7',
      projectExternalFormID: '11',
      access: 'public',
      controls: ['https', 'bot'],
      maintainerType: 'person',
      maintainerUserID: '5',
      maintainerName: '',
    })
  })

  it('sends no client as zero on create', () => {
    const p = externalFormPayload({ ...toForm(null), name: 'X' }, { projectID: '7' })
    expect(p.clientID).toBe('0')
    expect(p.projectExternalFormID).toBeUndefined()
  })
})

describe('requirementCounts', () => {
  it('counts each requirement and all four', () => {
    const open = toExternalForm(RAW)
    const ready = toExternalForm({
      ...RAW,
      requirements: RAW.requirements.map(r => ({ ...r, met: true })),
    })
    expect(requirementCounts([open, ready])).toEqual({ all: 1, auth: 2, sec: 1, code: 2, maint: 2 })
    expect(readinessOf(open)).toBe('open')
    expect(readinessOf(ready)).toBe('ready')
  })
})
