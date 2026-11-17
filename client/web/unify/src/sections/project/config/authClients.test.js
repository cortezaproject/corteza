import { describe, expect, it } from 'vitest'
import { resourceKind } from '@planetcrust/human-vue'
import {
  actingUsers,
  authClientPayload,
  clientStatus,
  authClientSnapshot,
  formProblems,
  clientTile,
  toAuthClient,
  toForm,
} from './authClients'

const formChanged = (form, saved) => authClientSnapshot(form) !== authClientSnapshot(saved)

const raw = {
  authClientID: '11',
  handle: 'intake_form',
  meta: { name: 'Intake form', description: 'The public intake form' },
  validGrant: 'authorization_code',
  redirectURI: 'https://a.example/cb  https://b.example/cb',
  scope: 'profile api',
  enabled: true,
  security: { permittedRoles: ['5', '0'], forcedRoles: [], userGroup: '0', impersonateUser: '0' },
  labels: { gdpr: '', 'human/connection-id': '42' },
  canUpdateAuthClient: true,
  updatedAt: '2026-10-30T10:00:00Z',
}

describe('toAuthClient', () => {
  it('reads the redirect URIs as a list and drops unset ids', () => {
    const c = toAuthClient(raw)
    expect(c.redirectURIs).toEqual(['https://a.example/cb', 'https://b.example/cb'])
    expect(c.permittedRoles).toEqual(['5'])
    expect(c.userGroup).toBe('')
    expect(c.impersonateUser).toBe('')
    expect(c.canUpdate).toBe(true)
    expect(c.canDelete).toBe(false)
  })
})

describe('clientStatus', () => {
  const now = new Date('2026-10-30T12:00:00Z')
  it.each([
    [{ enabled: false }, 'disabled'],
    [{ enabled: true, validFrom: '2026-11-01T00:00:00Z' }, 'scheduled'],
    [{ enabled: true, expiresAt: '2026-10-01T00:00:00Z' }, 'expired'],
    [{ enabled: true }, 'enabled'],
  ])('%o is %s', (c, want) => expect(clientStatus(c, now)).toBe(want))
})

describe('the form', () => {
  it('opens clean on a saved client', () => {
    const c = toAuthClient(raw)
    expect(formChanged(toForm(c), toForm(c))).toBe(false)
  })

  it('sees a role added, a URI edited and a date moved', () => {
    const c = toAuthClient(raw)
    const saved = toForm(c)
    expect(formChanged({ ...saved, forcedRoles: ['5'] }, saved)).toBe(true)
    expect(formChanged({ ...saved, redirectURIs: 'https://a.example/cb' }, saved)).toBe(true)
    expect(formChanged({ ...saved, expiresAt: new Date() }, saved)).toBe(true)
  })

  it('sees a label added or taken off, and nothing in an equal copy', () => {
    const saved = toForm(toAuthClient(raw))
    expect(formChanged({ ...saved, labels: { ...saved.labels } }, saved)).toBe(false)
    expect(formChanged({ ...saved, labels: { ...saved.labels, vip: '' } }, saved)).toBe(true)
    expect(formChanged({ ...saved, labels: { 'human/connection-id': '42' } }, saved)).toBe(true)
  })

  it('starts a new client with no tile of its own, and an existing one with its own', () => {
    expect([toForm(null).icon, toForm(null).color]).toEqual(['', ''])
    expect([toForm({ grant: 'client_credentials' }).icon, toForm({}).color]).toEqual(['', ''])
  })

  it("draws a client without a tile of its own in the auth client kind's look", () => {
    const kind = resourceKind('system:auth-client')
    expect(clientTile({ enabled: true })).toEqual({ icon: kind.icon, hue: kind.hue })
    expect(clientTile({ enabled: true, icon: 'pi pi-globe', color: 'teal' })).toEqual({
      icon: 'pi pi-globe',
      hue: 'teal',
    })
    expect(clientTile({ enabled: false }).hue).toBe('gray')
  })

  it('asks for what the grant signs in with', () => {
    const f = toForm(null)
    expect(formProblems(f)).toEqual(['name', 'redirectURIs'])
    expect(formProblems({ ...f, name: 'x', grant: 'client_credentials' })).toEqual([
      'impersonateUser',
    ])
    expect(formProblems({ ...f, name: 'x', redirectURIs: 'https://a/cb' })).toEqual([])
    expect(
      formProblems({
        ...f,
        name: 'x',
        redirectURIs: 'https://a/cb',
        validFrom: new Date('2026-11-02'),
        expiresAt: new Date('2026-11-01'),
      }),
    ).toEqual(['expiresAt'])
  })
})

describe('authClientPayload', () => {
  it('creates on the version shown, signing people in', () => {
    const p = authClientPayload(
      { ...toForm(null), name: ' Intake ', redirectURIs: 'https://a/cb\nhttps://b/cb' },
      { projectID: 7 },
    )
    expect(p.projectID).toBe('7')
    expect(p.clientID).toBeUndefined()
    expect(p.redirectURI).toBe('https://a/cb https://b/cb')
    expect(p.meta.name).toBe('Intake')
    expect(p.security.impersonateUser).toBe('0')
  })

  it('updates a server-to-server client without a redirect URI', () => {
    const c = toAuthClient(raw)
    const p = authClientPayload(
      { ...toForm(c), grant: 'client_credentials', impersonateUser: '9' },
      { client: c },
    )
    expect(p.clientID).toBe('11')
    expect(p.updatedAt).toBe(raw.updatedAt)
    expect(p.projectID).toBeUndefined()
    expect(p.redirectURI).toBe('')
    expect(p.security.impersonateUser).toBe('9')
  })

  it("sends the labels, the platform's own keys included", () => {
    const c = toAuthClient(raw)
    const p = authClientPayload(
      { ...toForm(c), labels: { ...toForm(c).labels, vip: '' } },
      { client: c },
    )
    expect(p.labels).toEqual({ gdpr: '', 'human/connection-id': '42', vip: '' })
    expect(authClientPayload(toForm(null), { projectID: 7 }).labels).toEqual({})
  })
})

describe('the tile', () => {
  it('reads a picked tile, sees it changed, and sends it in the meta', () => {
    const c = toAuthClient({ ...raw, meta: { ...raw.meta, icon: 'pi pi-globe', color: 'teal' } })
    expect([c.icon, c.color]).toEqual(['pi pi-globe', 'teal'])
    const form = toForm(c)
    expect(formChanged(form, toForm(c))).toBe(false)
    form.color = ''
    expect(formChanged(form, toForm(c))).toBe(true)
    const sent = JSON.parse(JSON.stringify(authClientPayload(form, { client: c })))
    expect(sent.meta).toEqual({
      name: 'Intake form',
      description: 'The public intake form',
      icon: 'pi pi-globe',
    })
  })
})

describe('actingUsers', () => {
  it('lists end-users and members once, by name', () => {
    const got = actingUsers(
      [
        { id: '2', name: 'Bea' },
        { id: '1', name: 'Al' },
      ],
      [
        { id: '2', name: 'Bea' },
        { id: '3', name: 'Cy' },
      ],
    )
    expect(got.map(u => u.id)).toEqual(['1', '2', '3'])
  })
})
