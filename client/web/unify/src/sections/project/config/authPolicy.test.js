import { describe, expect, it } from 'vitest'
import {
  authPolicy,
  EMAIL_CODE_SECONDS,
  idlePeriod,
  INVITE_HOURS,
  meetsBaseline,
  methodsOn,
} from './authPolicy'

const settings = {
  auth: {
    internal: {
      enabled: true,
      splitCredentialsCheck: true,
      signup: { enabled: true, emailConfirmationRequired: true },
      passwordReset: { enabled: false },
      sendUserInviteEmail: { Enabled: true, Expires: 0 },
      'profile-avatar': { Enabled: true },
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
      saml: { enabled: true, name: 'Acme IdP' },
    },
    multiFactor: {
      totp: { enabled: true, enforced: true },
      emailOTP: { enabled: true, enforced: false, expires: 300 },
    },
    autoLogout: { enabled: true, timeout: 1800 },
  },
}

describe('the sign-in policy', () => {
  it('reads how people sign in, the password rules, the second factors and the accounts', () => {
    expect(authPolicy(settings)).toEqual({
      password: true,
      providers: ['Google', 'github', 'Acme IdP'],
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
      emailCodeSeconds: 300,
      accounts: {
        signup: true,
        confirmEmail: true,
        passwordReset: false,
        invite: true,
        avatar: true,
        emailFirst: true,
      },
      inviteHours: INVITE_HOURS,
      idleSeconds: 1800,
    })
  })

  it('falls back to the server defaults for the email code and the invitation link', () => {
    const p = authPolicy({ auth: {} })
    expect([p.emailCodeSeconds, p.inviteHours]).toEqual([EMAIL_CODE_SECONDS, INVITE_HOURS])
    expect(Object.values(p.accounts).some(Boolean)).toBe(false)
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

  it('shows no idle period for a timeout under the shortest that runs', () => {
    const idle = timeout => authPolicy({ auth: { autoLogout: { enabled: true, timeout } } })
    expect(idle(0).idleSeconds).toBe(0)
    expect(idle(119).idleSeconds).toBe(0)
    expect(idle(120).idleSeconds).toBe(120)
  })

  it('names an idle period in its largest whole unit', () => {
    expect(idlePeriod(7200)).toEqual({ unit: 'hours', count: 2 })
    expect(idlePeriod(1800)).toEqual({ unit: 'minutes', count: 30 })
    expect(idlePeriod(90)).toEqual({ unit: 'seconds', count: 90 })
  })
})

describe('the sign-in summary', () => {
  const policy = authPolicy(settings)

  it('counts the methods on of the four', () => {
    expect(methodsOn(policy)).toBe(4)
    expect(methodsOn(authPolicy({ auth: { internal: { enabled: true } } }))).toBe(1)
  })

  it('meets the recommended baseline only with checked rules, twelve characters and a required second factor', () => {
    expect(meetsBaseline(policy)).toBe(true)
    const without = (path, value) => {
      const s = structuredClone(settings)
      path.reduce((o, k, i) => (i === path.length - 1 ? (o[k] = value) : o[k]), s.auth)
      return meetsBaseline(authPolicy(s))
    }
    expect(without(['internal', 'passwordConstraints', 'passwordSecurity'], false)).toBe(false)
    expect(without(['internal', 'passwordConstraints', 'minLength'], 11)).toBe(false)
    expect(without(['multiFactor', 'totp', 'enforced'], false)).toBe(false)
  })
})
