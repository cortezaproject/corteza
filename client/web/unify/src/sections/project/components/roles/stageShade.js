// How much a role may do on a stage, as a shade of the success colour: none,
// read only, more than reading, everything. Classes
// stay literal so Tailwind finds them.
export const stageLevel = chip =>
  chip.none ? 0 : chip.full ? 3 : chip.caps.some(c => c !== 'read') ? 2 : 1

export const SHADES = [
  'border-surface bg-surface text-muted-color',
  'border-[color-mix(in_srgb,var(--p-button-success-background)_30%,transparent)] bg-[color-mix(in_srgb,var(--p-button-success-background)_10%,transparent)] text-color',
  'border-[color-mix(in_srgb,var(--p-button-success-background)_55%,transparent)] bg-[color-mix(in_srgb,var(--p-button-success-background)_25%,transparent)] text-color',
  'border-[var(--p-button-success-background)] bg-[var(--p-button-success-background)] text-[var(--p-button-success-color)]',
]

export const shadeOf = chip => SHADES[stageLevel(chip)]
