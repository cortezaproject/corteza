import { describe, expect, it } from 'vitest'
import {
  pwaSnapshot,
  formProblems,
  pwaPayload,
  readinessOf,
  requiredControls,
  requirementsOf,
  toForm,
  toPwa,
} from './pwa'

const formChanged = (form, saved) => pwaSnapshot(form) !== pwaSnapshot(saved)

const RAW = {
  projectPwaID: '21',
  projectID: '7',
  name: 'Field inspections',
  url: 'https://inspect.example.com',
  access: 'signin',
  clientID: '30',
  meta: {
    controls: ['https', 'csp'],
    stores: [
      { name: 'inspections', kind: 'indexeddb', encryption: 'session' },
      { name: 'settings', kind: 'local', encryption: 'none' },
    ],
    maintainer: { type: 'ai', name: 'Claude Code' },
    source: { version: 'v1', repo: 'https://git.example.com/p', ref: 'abc' },
  },
  requirements: [
    { key: 'auth', met: true },
    { key: 'sec', met: false, plain: ['settings'], missing: ['tokens'] },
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

const ready = () => ({
  ...toForm(null),
  clientID: '30',
  controls: requiredControls('signin'),
  stores: [{ name: 'drafts', kind: 'indexeddb', encryption: 'device' }],
  maintainer: { type: 'org', userID: '', name: 'Brightline', contact: '' },
  source: { version: 'v1', repo: 'https://git.example.com/p', ref: 'abc', note: '' },
})

describe('toPwa', () => {
  it('reads the server payload, its stores and plain ones', () => {
    const w = toPwa(RAW)
    expect(w).toMatchObject({ id: '21', access: 'signin', clientID: '30', canDelete: false })
    expect(w.stores[1]).toEqual({ name: 'settings', kind: 'local', encryption: 'none' })
    expect(w.requirements[1].plain).toEqual(['settings'])
  })
})

describe('requiredControls', () => {
  it('lists the controls of each access', () => {
    expect(requiredControls('signin')).toEqual([
      'https',
      'csp',
      'tokens',
      'swscope',
      'cachepd',
      'wipe',
      'session',
    ])
    expect(requiredControls('public')).toEqual([
      'https',
      'csp',
      'tokens',
      'swscope',
      'cachepd',
      'rate',
      'scope',
    ])
  })
})

describe('requirementsOf', () => {
  it('meets all four when ready', () => {
    expect(requirementsOf(ready(), CLIENTS).every(r => r.met)).toBe(true)
  })

  it('needs a client people sign in through, even when public', () => {
    const f = { ...ready(), access: 'public', controls: requiredControls('public'), clientID: '31' }
    expect(byKey(requirementsOf(f, CLIENTS)).auth).toMatchObject({ met: false, reason: 'machine' })
  })

  it('fails secure by design on a plain store, or none', () => {
    const plain = { ...ready(), stores: [{ name: 'settings', kind: 'local', encryption: 'none' }] }
    expect(byKey(requirementsOf(plain, CLIENTS)).sec).toMatchObject({
      met: false,
      plain: ['settings'],
    })
    const none = { ...ready(), stores: [] }
    expect(byKey(requirementsOf(none, CLIENTS)).sec).toMatchObject({ met: false, noStores: true })
  })

  it('names the missing controls', () => {
    const f = { ...ready(), controls: ['https'] }
    expect(byKey(requirementsOf(f, CLIENTS)).sec.missing).toEqual([
      'csp',
      'tokens',
      'swscope',
      'cachepd',
      'wipe',
      'session',
    ])
  })
})

describe('the form', () => {
  it('opens clean from a saved PWA', () => {
    const w = toPwa(RAW)
    expect(formChanged(toForm(w), toForm(w))).toBe(false)
  })

  it('sees a store changed, added or removed', () => {
    const saved = toForm(toPwa(RAW))
    const enc = toForm(toPwa(RAW))
    enc.stores[1].encryption = 'device'
    expect(formChanged(enc, saved)).toBe(true)
    expect(formChanged({ ...saved, stores: saved.stores.slice(0, 1) }, saved)).toBe(true)
  })

  it('needs a name, a web address and named stores', () => {
    const f = {
      ...toForm(null),
      name: 'X',
      url: 'app',
      stores: [{ name: ' ', kind: 'opfs', encryption: 'none' }],
    }
    expect(formProblems(f)).toEqual(['url', 'stores'])
    expect(formProblems(toForm(null))).toEqual(['name'])
  })
})

describe('pwaPayload', () => {
  it('sends the stores and only the controls the access lists', () => {
    const form = toForm(toPwa(RAW))
    form.access = 'public'
    form.controls = ['https', 'wipe', 'rate']
    const p = pwaPayload(form, { projectID: 7, pwa: toPwa(RAW) })
    expect(p).toMatchObject({
      projectID: '7',
      projectPwaID: '21',
      access: 'public',
      controls: ['https', 'rate'],
      maintainerType: 'ai',
      maintainerName: 'Claude Code',
    })
    expect(p.stores).toHaveLength(2)
  })

  it('reads ready only with every requirement met', () => {
    expect(readinessOf(toPwa(RAW))).toBe('open')
  })
})
