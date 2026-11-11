// Named hues as Tailwind class sets. A hue identifies one thing wherever it
// appears — a card's icon tile, a pill, a nav entry — so the same name always
// renders the same colours. Classes are kept literal so Tailwind's scan of
// lib/vue picks them up.
//
//   solid  filled tile with a white icon
//   lift   `solid` while a `group` ancestor is hovered
//   text   tinted text or icon
//   bg     light tint behind `text`
//   tint   a soft icon tile: a stronger tint and its glyph
//   ring   ring for a tinted surface
//   pill   tint and text of a soft pill
//   border border of an outlined pill
//   stroke plain colour, for SVG and inline styles

export interface Hue {
  solid: string
  lift: string
  text: string
  tint: string
  bg: string
  ring: string
  pill: string
  border: string
  stroke: string
}

export const HUES = {
  violet: {
    solid: 'bg-violet-600 text-white',
    lift: 'group-hover:bg-violet-600 group-hover:text-white',
    text: 'text-violet-600 dark:text-violet-400',
    tint: 'bg-violet-100 text-violet-700 dark:bg-violet-900/50 dark:text-violet-300',
    bg: 'bg-violet-50 dark:bg-violet-950/40',
    ring: 'ring-violet-200 dark:ring-violet-800/60',
    pill: 'bg-violet-50 text-violet-700 dark:bg-violet-950/40 dark:text-violet-300',
    border: 'border-violet-200 dark:border-violet-800/60',
    stroke: '#6d31d6',
  },
  indigo: {
    solid: 'bg-indigo-600 text-white',
    lift: 'group-hover:bg-indigo-600 group-hover:text-white',
    text: 'text-indigo-600 dark:text-indigo-400',
    tint: 'bg-indigo-100 text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-300',
    bg: 'bg-indigo-50 dark:bg-indigo-950/40',
    ring: 'ring-indigo-200 dark:ring-indigo-800/60',
    pill: 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/40 dark:text-indigo-300',
    border: 'border-indigo-200 dark:border-indigo-800/60',
    stroke: '#4f46e5',
  },
  teal: {
    solid: 'bg-teal-600 text-white',
    lift: 'group-hover:bg-teal-600 group-hover:text-white',
    text: 'text-teal-600 dark:text-teal-400',
    tint: 'bg-teal-100 text-teal-700 dark:bg-teal-900/50 dark:text-teal-300',
    bg: 'bg-teal-50 dark:bg-teal-950/40',
    ring: 'ring-teal-200 dark:ring-teal-800/60',
    pill: 'bg-teal-50 text-teal-700 dark:bg-teal-950/40 dark:text-teal-300',
    border: 'border-teal-200 dark:border-teal-800/60',
    stroke: '#0d9488',
  },
  orange: {
    solid: 'bg-orange-500 text-white',
    lift: 'group-hover:bg-orange-500 group-hover:text-white',
    text: 'text-orange-600 dark:text-orange-400',
    tint: 'bg-orange-100 text-orange-700 dark:bg-orange-900/50 dark:text-orange-300',
    bg: 'bg-orange-50 dark:bg-orange-950/40',
    ring: 'ring-orange-200 dark:ring-orange-800/60',
    pill: 'bg-orange-50 text-orange-700 dark:bg-orange-950/40 dark:text-orange-300',
    border: 'border-orange-200 dark:border-orange-800/60',
    stroke: '#e07b2f',
  },
  red: {
    solid: 'bg-red-500 text-white',
    lift: 'group-hover:bg-red-500 group-hover:text-white',
    text: 'text-red-600 dark:text-red-400',
    tint: 'bg-red-100 text-red-700 dark:bg-red-900/50 dark:text-red-300',
    bg: 'bg-red-50 dark:bg-red-950/40',
    ring: 'ring-red-200 dark:ring-red-800/60',
    pill: 'bg-red-50 text-red-700 dark:bg-red-950/40 dark:text-red-300',
    border: 'border-red-200 dark:border-red-800/60',
    stroke: '#e6413a',
  },
  rose: {
    solid: 'bg-rose-700 text-white',
    lift: 'group-hover:bg-rose-700 group-hover:text-white',
    text: 'text-rose-700 dark:text-rose-400',
    tint: 'bg-rose-100 text-rose-700 dark:bg-rose-900/50 dark:text-rose-300',
    bg: 'bg-rose-50 dark:bg-rose-950/40',
    ring: 'ring-rose-200 dark:ring-rose-800/60',
    pill: 'bg-rose-50 text-rose-700 dark:bg-rose-950/40 dark:text-rose-300',
    border: 'border-rose-200 dark:border-rose-800/60',
    stroke: '#c0301f',
  },
  blue: {
    solid: 'bg-blue-600 text-white',
    lift: 'group-hover:bg-blue-600 group-hover:text-white',
    text: 'text-blue-600 dark:text-blue-400',
    tint: 'bg-blue-100 text-blue-700 dark:bg-blue-900/50 dark:text-blue-300',
    bg: 'bg-blue-50 dark:bg-blue-950/40',
    ring: 'ring-blue-200 dark:ring-blue-800/60',
    pill: 'bg-blue-50 text-blue-700 dark:bg-blue-950/40 dark:text-blue-300',
    border: 'border-blue-200 dark:border-blue-800/60',
    stroke: '#1f6feb',
  },
  purple: {
    solid: 'bg-purple-600 text-white',
    lift: 'group-hover:bg-purple-600 group-hover:text-white',
    text: 'text-purple-600 dark:text-purple-400',
    tint: 'bg-purple-100 text-purple-700 dark:bg-purple-900/50 dark:text-purple-300',
    bg: 'bg-purple-50 dark:bg-purple-950/40',
    ring: 'ring-purple-200 dark:ring-purple-800/60',
    pill: 'bg-purple-50 text-purple-700 dark:bg-purple-950/40 dark:text-purple-300',
    border: 'border-purple-200 dark:border-purple-800/60',
    stroke: '#7c3aed',
  },
  emerald: {
    solid: 'bg-emerald-600 text-white',
    lift: 'group-hover:bg-emerald-600 group-hover:text-white',
    text: 'text-emerald-600 dark:text-emerald-400',
    tint: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-300',
    bg: 'bg-emerald-50 dark:bg-emerald-950/40',
    ring: 'ring-emerald-200 dark:ring-emerald-800/60',
    pill: 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300',
    border: 'border-emerald-200 dark:border-emerald-800/60',
    stroke: '#0f9d7a',
  },
  green: {
    solid: 'bg-green-700 text-white',
    lift: 'group-hover:bg-green-700 group-hover:text-white',
    text: 'text-green-700 dark:text-green-400',
    tint: 'bg-green-100 text-green-700 dark:bg-green-900/50 dark:text-green-300',
    bg: 'bg-green-50 dark:bg-green-950/40',
    ring: 'ring-green-200 dark:ring-green-800/60',
    pill: 'bg-green-50 text-green-700 dark:bg-green-950/40 dark:text-green-300',
    border: 'border-green-200 dark:border-green-800/60',
    stroke: '#0f7a4a',
  },
  amber: {
    solid: 'bg-amber-700 text-white',
    lift: 'group-hover:bg-amber-700 group-hover:text-white',
    text: 'text-amber-700 dark:text-amber-400',
    tint: 'bg-amber-100 text-amber-700 dark:bg-amber-900/50 dark:text-amber-300',
    bg: 'bg-amber-50 dark:bg-amber-950/40',
    ring: 'ring-amber-200 dark:ring-amber-800/60',
    pill: 'bg-amber-50 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300',
    border: 'border-amber-200 dark:border-amber-800/60',
    stroke: '#b4530a',
  },
  slate: {
    solid: 'bg-slate-800 text-white dark:bg-slate-600',
    lift: 'group-hover:bg-slate-800 group-hover:text-white dark:group-hover:bg-slate-600',
    text: 'text-slate-700 dark:text-slate-300',
    tint: 'bg-slate-200 text-slate-700 dark:bg-slate-700/60 dark:text-slate-200',
    bg: 'bg-slate-100 dark:bg-slate-800/60',
    ring: 'ring-slate-200 dark:ring-slate-700',
    pill: 'bg-slate-100 text-slate-700 dark:bg-slate-800/60 dark:text-slate-300',
    border: 'border-slate-200 dark:border-slate-700',
    stroke: '#16232e',
  },
  gray: {
    solid: 'bg-gray-500 text-white',
    lift: 'group-hover:bg-gray-500 group-hover:text-white',
    text: 'text-gray-600 dark:text-gray-400',
    tint: 'bg-gray-200 text-gray-700 dark:bg-gray-700/60 dark:text-gray-200',
    bg: 'bg-gray-100 dark:bg-gray-800/60',
    ring: 'ring-gray-200 dark:ring-gray-700',
    pill: 'bg-gray-100 text-gray-700 dark:bg-gray-800/60 dark:text-gray-300',
    border: 'border-gray-200 dark:border-gray-700',
    stroke: '#5e6772',
  },
  // The console's own: no picker offers it.
  fuchsia: {
    solid: 'bg-fuchsia-600 text-white',
    lift: 'group-hover:bg-fuchsia-600 group-hover:text-white',
    text: 'text-fuchsia-600 dark:text-fuchsia-400',
    tint: 'bg-fuchsia-100 text-fuchsia-700 dark:bg-fuchsia-900/50 dark:text-fuchsia-300',
    bg: 'bg-fuchsia-50 dark:bg-fuchsia-950/40',
    ring: 'ring-fuchsia-200 dark:ring-fuchsia-800/60',
    pill: 'bg-fuchsia-50 text-fuchsia-700 dark:bg-fuchsia-950/40 dark:text-fuchsia-300',
    border: 'border-fuchsia-200 dark:border-fuchsia-800/60',
    stroke: '#c026d3',
  },
} satisfies Record<string, Hue>

export type HueName = keyof typeof HUES

// The hues a person can pick for a label, a page tile or a project, in the
// pickers' order; the server holds the same list.
export const HUE_NAMES: HueName[] = [
  'violet',
  'indigo',
  'teal',
  'orange',
  'red',
  'rose',
  'blue',
  'purple',
  'emerald',
  'green',
  'amber',
  'slate',
  'gray',
]

// The colour key: one hue per concern, the same wherever the console groups
// things by what they are about. Green, amber and red are left to states.
export const CONCERN_HUES = {
  access: 'fuchsia',
  ai: 'violet',
  data: 'indigo',
  automation: 'orange',
  interface: 'blue',
  privacy: 'teal',
  risk: 'rose',
  rules: 'emerald',
  providers: 'slate',
  housekeeping: 'gray',
} as const satisfies Record<string, HueName>

export type Concern = keyof typeof CONCERN_HUES

export const isHue = (name: unknown): name is HueName =>
  typeof name === 'string' && Object.prototype.hasOwnProperty.call(HUES, name)

// The named hue, or gray for a name the palette does not hold.
export const hue = (name?: string | null): Hue => (isHue(name) ? HUES[name] : HUES.gray)

// An icon tile in a hue: filled, with a white glyph.
export const tile = (name?: string | null): string => hue(name).solid

// The hues a name is spread over when the thing it names has no colour of its
// own: every pickable hue but the states' and the neutrals.
const NAME_HUES: HueName[] = HUE_NAMES.filter(
  n => !['green', 'amber', 'red', 'slate', 'gray'].includes(n),
)

// The hue fixed to a name, as a connector without a logo is drawn: the same
// name always lands on the same hue.
export const hueForName = (name?: string | null): HueName => {
  const s = name || '?'
  let h = 0
  for (let i = 0; i < s.length; i++) h = (h * 31 + s.charCodeAt(i)) % 9973
  return NAME_HUES[h % NAME_HUES.length]
}
