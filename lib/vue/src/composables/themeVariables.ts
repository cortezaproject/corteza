// The instance's palette for a theme: @Human's defaults under what the
// instance saved (ui.studio.themes). No PrimeVue and no Vue, so a page that
// only needs the colours does not carry the component library.
export type Theme = 'light' | 'dark'

export interface SurfacePalette {
  0: string
  50: string
  100: string
  200: string
  300: string
  400: string
  500: string
  600: string
  700: string
  800: string
  900: string
  950: string
}
export interface HumanThemeVariables {
  primary: string
  success: string
  warning: string
  danger: string
  surface: SurfacePalette
  'body-bg': string
  'topbar-bg': string
  'sidebar-bg': string
}

const defaultVariables: {
  light: HumanThemeVariables
  dark: HumanThemeVariables
} = {
  light: {
    primary: '#E56B5B',
    success: '#43AA8B',
    warning: '#E27646',
    danger: '#E54122',
    surface: {
      0: '#ffffff',
      50: '#fafafa',
      100: '#f4f4f5',
      200: '#e4e4e7',
      300: '#d4d4d8',
      400: '#a1a1aa',
      500: '#71717a',
      600: '#52525b',
      700: '#3f3f46',
      800: '#27272a',
      900: '#18181b',
      950: '#09090b',
    },
    'body-bg': '#f4f4f5',
    'sidebar-bg': '#ffffff',
    'topbar-bg': '#f4f4f5',
  },
  dark: {
    primary: '#E56B5B',
    success: '#43AA8B',
    warning: '#E27646',
    danger: '#E54122',
    surface: {
      0: '#ffffff',
      50: '#fafafa',
      100: '#f4f4f5',
      200: '#e4e4e7',
      300: '#d4d4d8',
      400: '#a1a1aa',
      500: '#71717a',
      600: '#52525b',
      700: '#3f3f46',
      800: '#27272a',
      900: '#18181b',
      950: '#09090b',
    },
    'body-bg': '#27272a',
    'sidebar-bg': '#18181b',
    'topbar-bg': '#27272a',
  },
}

let themes: Record<string, any> = {}

export function setThemes(tt: Record<string, any>) {
  themes = tt
}

export function getThemeVariables(theme: Theme) {
  const saved = getSavedThemeVariables(theme)
  return {
    ...defaultVariables[theme],
    ...saved,
  }
}

function getSavedThemeVariables(theme: Theme): Partial<HumanThemeVariables> {
  if (!Array.isArray(themes)) return {}
  const entry = themes.find((t: any) => t.id === theme)
  if (!entry?.values) return {}
  try {
    const parsed = JSON.parse(entry.values)
    // Ensure hex values have # prefix
    const result: Record<string, string> = {}
    for (const [k, v] of Object.entries(parsed)) {
      if (typeof v === 'string') {
        result[k] = v.startsWith('#') ? v : `#${v}`
      }
    }
    return result
  } catch {
    return {}
  }
}
