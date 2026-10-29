// The organisation's sign-in policy as the current settings carry it: how
// people sign in, the password rules, the second factors offered or required,
// and how long an idle session lasts. Every project reads the same one; it is
// set in Admin › Settings.

// A second factor's standing: not offered, offered, or required of everyone.
const standing = f => (!f?.enabled ? 'off' : f.enforced ? 'required' : 'optional')

export const FACTORS = ['totp', 'emailOTP']

export const authPolicy = settings => {
  const auth = settings?.auth || {}
  const internal = auth.internal || {}
  const external = auth.external || {}
  const rules = internal.passwordConstraints || {}
  const factors = Object.fromEntries(FACTORS.map(k => [k, standing(auth.multiFactor?.[k])]))
  const all = Object.values(factors)
  return {
    password: !!internal.enabled,
    providers: external.enabled
      ? (external.providers || []).filter(p => p.enabled).map(p => p.label || p.handle)
      : [],
    rules: {
      enforced: !!rules.passwordSecurity,
      minLength: Number(rules.minLength) || 0,
      minNumCount: Number(rules.minNumCount) || 0,
      minUpperCase: Number(rules.minUpperCase) || 0,
      minLowerCase: Number(rules.minLowerCase) || 0,
      minSpecialCount: Number(rules.minSpecialCount) || 0,
    },
    factors,
    secondFactor: all.includes('required')
      ? 'required'
      : all.includes('optional')
        ? 'optional'
        : 'off',
    idleSeconds: auth.autoLogout?.enabled ? Number(auth.autoLogout.timeout) || 0 : 0,
  }
}

// An idle period in its largest whole unit, for a plural label.
export const idlePeriod = seconds =>
  seconds % 3600 === 0
    ? { unit: 'hours', count: seconds / 3600 }
    : seconds % 60 === 0
      ? { unit: 'minutes', count: seconds / 60 }
      : { unit: 'seconds', count: seconds }
