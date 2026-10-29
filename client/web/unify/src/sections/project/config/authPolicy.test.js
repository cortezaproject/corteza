import { describe, expect, it } from 'vitest'
import { authPolicy, idlePeriod } from './authPolicy'

const settings = {
  auth: {
    internal: {
      enabled: true,
      passwordConstraints: {
        passwordSecurity: true,
        minLength: 12,
        minNumCount: 1,
        minSpecialCount: 1,
      },
    },
    external: {
      enabled: true,
      providers: [
        { handle: 'google', label: 'Google', enabled: true },
        { handle: 'github', label: '', enabled: true },
        { handle: 'okta', label: 'Okta', enabled: false },
      ],
    },
    multiFactor: {
      totp: { enabled: true, enforced: true },
      emailOTP: { enabled: true, enforced: false },
    },
    autoLogout: { enabled: true, timeout: 1800 },
  },
}

describe('the sign-in policy', () => {
  it('reads how people sign in, the password rules and the second factors', () => {
    expect(authPolicy(settings)).toEqual({
      password: true,
      providers: ['Google', 'github'],
      rules: {
        enforced: true,
        minLength: 12,
        minNumCount: 1,
        minUpperCase: 0,
        minLowerCase: 0,
        minSpecialCount: 1,
      },
      factors: { totp: 'required', emailOTP: 'optional' },
      secondFactor: 'required',
      idleSeconds: 1800,
    })
  })

  it('requires a second factor of everyone only when one is enforced', () => {
    const mf = multiFactor => authPolicy({ auth: { multiFactor } }).secondFactor
    expect(mf({ totp: { enabled: true }, emailOTP: { enabled: true } })).toBe('optional')
    expect(mf({ totp: { enabled: false, enforced: true } })).toBe('off')
    expect(mf(undefined)).toBe('off')
  })

  it('lists no provider while external sign-in is off, and no idle period while auto-logout is', () => {
    const p = authPolicy({
      auth: {
        external: { enabled: false, providers: [{ handle: 'google', enabled: true }] },
        autoLogout: { enabled: false, timeout: 600 },
      },
    })
    expect([p.providers, p.idleSeconds, p.password]).toEqual([[], 0, false])
  })

  it('names an idle period in its largest whole unit', () => {
    expect(idlePeriod(7200)).toEqual({ unit: 'hours', count: 2 })
    expect(idlePeriod(1800)).toEqual({ unit: 'minutes', count: 30 })
    expect(idlePeriod(90)).toEqual({ unit: 'seconds', count: 90 })
  })
})
