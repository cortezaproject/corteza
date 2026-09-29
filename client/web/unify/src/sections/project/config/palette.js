// Per-section hue palette. Every stage and section names one of these hues,
// and the same hue identifies it wherever it appears (stage bar, section nav,
// pane header, project card). `solid` is the filled tile with a white icon,
// `bg`/`text` the light tint. Tailwind classes are kept literal so JIT picks
// them up; `stroke` is the plain colour for SVG and inline styles.
export const HUES = {
  violet: {
    solid: 'bg-violet-600 text-white',
    text: 'text-violet-600 dark:text-violet-400',
    bg: 'bg-violet-50 dark:bg-violet-950/40',
    ring: 'ring-violet-200 dark:ring-violet-800/60',
    stroke: '#6d31d6',
  },
  indigo: {
    solid: 'bg-indigo-600 text-white',
    text: 'text-indigo-600 dark:text-indigo-400',
    bg: 'bg-indigo-50 dark:bg-indigo-950/40',
    ring: 'ring-indigo-200 dark:ring-indigo-800/60',
    stroke: '#4f46e5',
  },
  teal: {
    solid: 'bg-teal-600 text-white',
    text: 'text-teal-600 dark:text-teal-400',
    bg: 'bg-teal-50 dark:bg-teal-950/40',
    ring: 'ring-teal-200 dark:ring-teal-800/60',
    stroke: '#0d9488',
  },
  orange: {
    solid: 'bg-orange-500 text-white',
    text: 'text-orange-600 dark:text-orange-400',
    bg: 'bg-orange-50 dark:bg-orange-950/40',
    ring: 'ring-orange-200 dark:ring-orange-800/60',
    stroke: '#e07b2f',
  },
  red: {
    solid: 'bg-red-500 text-white',
    text: 'text-red-600 dark:text-red-400',
    bg: 'bg-red-50 dark:bg-red-950/40',
    ring: 'ring-red-200 dark:ring-red-800/60',
    stroke: '#e6413a',
  },
  rose: {
    solid: 'bg-rose-700 text-white',
    text: 'text-rose-700 dark:text-rose-400',
    bg: 'bg-rose-50 dark:bg-rose-950/40',
    ring: 'ring-rose-200 dark:ring-rose-800/60',
    stroke: '#c0301f',
  },
  blue: {
    solid: 'bg-blue-600 text-white',
    text: 'text-blue-600 dark:text-blue-400',
    bg: 'bg-blue-50 dark:bg-blue-950/40',
    ring: 'ring-blue-200 dark:ring-blue-800/60',
    stroke: '#1f6feb',
  },
  purple: {
    solid: 'bg-purple-600 text-white',
    text: 'text-purple-600 dark:text-purple-400',
    bg: 'bg-purple-50 dark:bg-purple-950/40',
    ring: 'ring-purple-200 dark:ring-purple-800/60',
    stroke: '#7c3aed',
  },
  emerald: {
    solid: 'bg-emerald-600 text-white',
    text: 'text-emerald-600 dark:text-emerald-400',
    bg: 'bg-emerald-50 dark:bg-emerald-950/40',
    ring: 'ring-emerald-200 dark:ring-emerald-800/60',
    stroke: '#0f9d7a',
  },
  green: {
    solid: 'bg-green-700 text-white',
    text: 'text-green-700 dark:text-green-400',
    bg: 'bg-green-50 dark:bg-green-950/40',
    ring: 'ring-green-200 dark:ring-green-800/60',
    stroke: '#0f7a4a',
  },
  amber: {
    solid: 'bg-amber-700 text-white',
    text: 'text-amber-700 dark:text-amber-400',
    bg: 'bg-amber-50 dark:bg-amber-950/40',
    ring: 'ring-amber-200 dark:ring-amber-800/60',
    stroke: '#b4530a',
  },
  slate: {
    solid: 'bg-slate-800 text-white dark:bg-slate-600',
    text: 'text-slate-700 dark:text-slate-300',
    bg: 'bg-slate-100 dark:bg-slate-800/60',
    ring: 'ring-slate-200 dark:ring-slate-700',
    stroke: '#16232e',
  },
  gray: {
    solid: 'bg-gray-500 text-white',
    text: 'text-gray-600 dark:text-gray-400',
    bg: 'bg-gray-100 dark:bg-gray-800/60',
    ring: 'ring-gray-200 dark:ring-gray-700',
    stroke: '#5e6772',
  },
}

export const hue = name => HUES[name] || HUES.gray

export const HUE_NAMES = Object.keys(HUES)
