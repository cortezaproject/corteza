// The four kinds of token a model call is counted in, in the order they stack
// on a chart, with the field each carries in a usage payload.
export const TOKEN_KINDS = [
  { key: 'input', field: 'inputTokens' },
  { key: 'cacheWrite', field: 'cacheWriteTokens' },
  { key: 'cacheRead', field: 'cacheReadTokens' },
  { key: 'output', field: 'outputTokens' },
]

// Colours in stacking order; adjacent pairs clear the dataviz validator's
// colour-vision bands on the light (#ffffff) and dark (#18181b) card surfaces.
//
//   node <dataviz-skill>/scripts/validate_palette.js "#2a78d6,#eb6834,#1baf7a,#eda100" --mode light --surface "#ffffff"
//   node <dataviz-skill>/scripts/validate_palette.js "#3987e5,#d95926,#199e70,#c98500" --mode dark --surface "#18181b"
const COLORS = {
  input: { light: '#2a78d6', dark: '#3987e5' },
  cacheWrite: { light: '#eb6834', dark: '#d95926' },
  cacheRead: { light: '#1baf7a', dark: '#199e70' },
  output: { light: '#eda100', dark: '#c98500' },
}

export function tokenColor(key, dark) {
  const c = COLORS[key]
  return c ? (dark ? c.dark : c.light) : '#94a3b8'
}
