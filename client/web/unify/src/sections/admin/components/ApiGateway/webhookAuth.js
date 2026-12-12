// The webhookAuth methods that carry settings, each under the param of its name
export const WEBHOOK_AUTH_METHODS = ['hmac', 'bearer', 'query']

const isObject = v => !!v && typeof v === 'object' && !Array.isArray(v)

// The filter's params as the form edits them: the method, HMAC signature on a
// new filter, and a copy of each method's settings
export function webhookAuthFormParams({ params = [], storedParams = {} } = {}) {
  const byLabel = Object.fromEntries(params.map(p => [p.label, p]))

  return ['type', ...WEBHOOK_AUTH_METHODS].map(label => {
    const p = byLabel[label] || {
      label,
      type: label === 'type' ? 'type' : 'object',
      value: storedParams[label],
    }
    if (label === 'type') return { ...p, value: p.value || 'hmac' }
    return { ...p, value: { ...(isObject(p.value) ? p.value : {}) } }
  })
}

// The params to save: the method and the settings of that method only
export function webhookAuthSavedParams(params = []) {
  const type = params.find(p => p.label === 'type')?.value

  return params.map(p =>
    WEBHOOK_AUTH_METHODS.includes(p.label) && p.label !== type ? { ...p, value: undefined } : p,
  )
}
