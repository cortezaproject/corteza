type Settings = { [key: string]: unknown }

interface UserPatcher {
  userPartialUpdate: (_args: { userID: string }, _extra: { data: unknown[] }) => Promise<unknown>
}

function isPlainObject(v: unknown): v is Settings {
  return !!v && typeof v === 'object' && !Array.isArray(v)
}

function replaceOps(settings: Settings, prefix: string): unknown[] {
  return Object.entries(settings).flatMap(([key, value]) =>
    isPlainObject(value)
      ? replaceOps(value, `${prefix}/${key}`)
      : [{ op: 'replace', path: `${prefix}/${key}`, value }],
  )
}

/**
 * Saves the signed-in person's own settings (their user's meta) and nothing
 * else of their user: one patch operation per setting, applied to the stored
 * user, so their group, labels, name and the rest stay as stored. Nested
 * settings name a path each: `{ onboarding: { wizardClosedAt } }` replaces
 * that one moment.
 */
export function saveOwnSettings(api: UserPatcher, userID: string, settings: Settings) {
  return api.userPartialUpdate({ userID }, { data: replaceOps(settings, '/meta') })
}
