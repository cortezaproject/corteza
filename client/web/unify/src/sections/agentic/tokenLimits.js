// Named presets for an agent's token limits. `key` picks the translation under
// `agent.editor.tokenPresets`; `value` is what the agent stores.

// The conversation budget: cost-weighted tokens one conversation may spend in
// all. 0 is the runtime's "no cap", so Unlimited is a preset like any other;
// Extensive is what a new agent starts with.
export const BUDGET_PRESETS = [
  { key: 'unlimited', value: 0 },
  { key: 'light', value: 10000 },
  { key: 'moderate', value: 50000 },
  { key: 'generous', value: 150000 },
  { key: 'extensive', value: 500000 },
]

// The per-reply cap. 0 is not unlimited: it leaves the cap to the model's
// profile on the server, or to the provider where the profile sets none.
export const OUTPUT_TOKEN_PRESETS = [
  { key: 'providerDefault', value: 0 },
  { key: 'short', value: 500 },
  { key: 'standard', value: 2000 },
  { key: 'long', value: 8000 },
]

export const CUSTOM = 'custom'

// The preset a stored value matches, or CUSTOM when it matches none.
export function presetFor(presets, value) {
  return presets.find(p => p.value === value)?.key ?? CUSTOM
}
