// What a pill's state means, and the one hue each meaning is drawn in.
export const PILL_MEANINGS = {
  positive: 'green',
  info: 'blue',
  attention: 'amber',
  negative: 'rose',
} as const

export type PillMeaning = keyof typeof PILL_MEANINGS

// A PrimeVue severity, as callers of the lists and nav still pass it, read as
// the meaning a pill draws.
const SEVERITY: Record<string, PillMeaning | 'neutral'> = {
  success: 'positive',
  info: 'info',
  primary: 'info',
  warn: 'attention',
  warning: 'attention',
  danger: 'negative',
  error: 'negative',
}

export const severityMeaning = (severity?: string | null): PillMeaning | 'neutral' =>
  SEVERITY[severity ?? ''] ?? 'neutral'
