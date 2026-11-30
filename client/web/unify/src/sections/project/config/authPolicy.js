import { idleTimeoutSeconds } from '@planetcrust/human-vue'

// The organisation's sign-in policy as the current settings carry it: how
// people sign in, the password rules, the second factors offered or required,
// what accounts may do, and how long an idle session lasts. Every project
// reads the same one; it is set in Admin › Security.

// How long an email code and an invitation link last when the settings leave
// it unset, as the server reads it: seconds for the code, hours for the link.
export const EMAIL_CODE_SECONDS = 60
export const INVITE_HOURS = 72

// A second factor's standing: not offered, offered, or required of everyone.
const standing = f => (!f?.enabled ? 'off' : f.enforced ? 'required' : 'optional')

export const FACTORS = ['totp', 'emailOTP']

export const authPolicy = settings => {
  const auth = settings?.auth || {}
  const internal = auth.internal || {}
  const external = auth.external || {}
  const rules = internal.passwordConstraints || {}
  const invite = internal.sendUserInviteEmail || {}
  const factors = Object.fromEntries(FACTORS.map(k => [k, standing(auth.multiFactor?.[k])]))
  const all = Object.values(factors)
  const providers = external.enabled
    ? [
        ...(external.providers || []).filter(p => p.enabled).map(p => p.label || p.handle),
        ...(external.saml?.enabled ? [external.saml.name || 'SAML'] : []),
      ]
    : []
  return {
    password: !!internal.enabled,
    providers,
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
    emailCodeSeconds: Number(auth.multiFactor?.emailOTP?.expires) || EMAIL_CODE_SECONDS,
    accounts: {
      signup: !!internal.signup?.enabled,
      confirmEmail: !!internal.signup?.emailConfirmationRequired,
      passwordReset: !!internal.passwordReset?.enabled,
      invite: !!invite.Enabled,
      avatar: !!internal['profile-avatar']?.Enabled,
      emailFirst: !!internal.splitCredentialsCheck,
    },
    inviteHours: Number(invite.Expires) || INVITE_HOURS,
    idleSeconds: idleTimeoutSeconds(auth.autoLogout),
  }
}

// The sign-in methods on, of the four: email and password, single sign-on
// through a provider, and each second factor offered.
export const methodsOn = p =>
  [p.password, p.providers.length > 0, ...FACTORS.map(k => p.factors[k] !== 'off')].filter(Boolean)
    .length

// The password rules that set a least count of some kind of character.
export const CLASSES = ['minNumCount', 'minUpperCase', 'minLowerCase', 'minSpecialCount']

// The recommended baseline: password rules checked, twelve characters at least,
// and a second factor required of everyone.
export const meetsBaseline = p =>
  p.rules.enforced && p.rules.minLength >= 12 && p.secondFactor === 'required'

// An idle period in its largest whole unit, for a plural label.
export const idlePeriod = seconds =>
  seconds % 3600 === 0
    ? { unit: 'hours', count: seconds / 3600 }
    : seconds % 60 === 0
      ? { unit: 'minutes', count: seconds / 60 }
      : { unit: 'seconds', count: seconds }
