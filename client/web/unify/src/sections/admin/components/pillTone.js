// The pill tone for a status that used to be a PrimeVue Tag severity, so a
// state reads in the same colour it always had.
const TONES = {
  success: 'green',
  danger: 'red',
  warn: 'amber',
  info: 'blue',
  secondary: 'slate',
  contrast: 'slate',
}

export function pillTone(severity) {
  return TONES[severity] || 'slate'
}
