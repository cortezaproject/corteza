import { definePreset, palette, usePreset } from '@primeuix/themes'
import Aura from '@primeuix/themes/aura'
import { computed, ref } from 'vue'

export type Theme = 'light' | 'dark'

/** The theme the preset was last built for. */
export const currentTheme = ref<Theme>('light')

interface SurfacePalette {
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
interface HumanThemeVariables {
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

/** Whether the app is in its dark theme: `currentTheme`, as a boolean. */
export function useIsDark() {
  return computed(() => currentTheme.value === 'dark')
}

export function setThemes(tt: Record<string, any>) {
  themes = tt
}

export function getTheme(theme: Theme) {
  const variables = getThemeVariables(theme)

  currentTheme.value = theme === 'dark' ? 'dark' : 'light'
  document.documentElement.classList.toggle('dark', theme === 'dark')

  return definePreset(Aura, {
    primitive: {
      green: palette(variables['success']),
      red: palette(variables['danger']),
      orange: palette(variables['warning']),
    },
    semantic: {
      primary: palette(variables['primary']),
      colorScheme: {
        light: {
          surface: variables.surface,
          primary: {
            contrastColor: '{surface.50}',
          },
        },
        dark: {
          surface: variables.surface,
          primary: {
            contrastColor: '{surface.50}',
          },
        },
      },
    },
    // An info, success, warning or error message keeps its pale tinted surface
    // and tinted icon, with its text in the ordinary text colour so it stays
    // readable.
    components: {
      message: {
        colorScheme: {
          light: {
            info: { color: '{text.color}' },
            success: { color: '{text.color}' },
            warn: { color: '{text.color}' },
            error: { color: '{text.color}' },
          },
          dark: {
            info: { color: '{text.color}' },
            success: { color: '{text.color}' },
            warn: { color: '{text.color}' },
            error: { color: '{text.color}' },
          },
        },
      },
    },
    css: () => `
      .p-message-info:not(.p-message-simple) .p-message-icon {
        color: var(--p-blue-600);
      }

      .dark .p-message-info:not(.p-message-simple) .p-message-icon {
        color: var(--p-blue-400);
      }

      .p-message-success:not(.p-message-simple) .p-message-icon {
        color: var(--p-green-600);
      }

      .dark .p-message-success:not(.p-message-simple) .p-message-icon {
        color: var(--p-green-400);
      }

      .p-message-warn:not(.p-message-simple) .p-message-icon {
        color: var(--p-yellow-600);
      }

      .dark .p-message-warn:not(.p-message-simple) .p-message-icon {
        color: var(--p-yellow-400);
      }

      .p-message-error:not(.p-message-simple) .p-message-icon {
        color: var(--p-red-600);
      }

      .dark .p-message-error:not(.p-message-simple) .p-message-icon {
        color: var(--p-red-400);
      }

      :root {
        --topbar-height: 3.5rem;
        --topbar-bg: ${variables['topbar-bg']};
        --sidebar-width: 20rem;
        --sidebar-bg: ${variables['sidebar-bg']};
        --right-sidebar-width: 360px;
        --right-sidebar-bottom: calc(58px + 0.75rem);
        --body-bg: ${variables['body-bg']};
        --p-drawer-border-color: #ffffff00;
        --p-overlay-modal-padding: 1rem;
        --p-tabs-tabpanel-padding: 1rem;
        --p-tabs-tab-padding: 0.75rem 1rem !important;
      }

      body {
        background-color: var(--body-bg);
      }

      .body-bg {
        background-color: var(--body-bg);
      }

      .topbar-bg {
        background-color: var(--topbar-bg);
      }

      .sidebar-bg {
        background-color: var(--sidebar-bg);
      }

      .bg-surface {
        background-color: var(--p-content-background);
      }

      /* Collapsible sub-blocks inside a CEditorSection card */
      .p-panel {
        border-radius: var(--p-card-border-radius);
        box-shadow: none;
        .p-panel-header {
          padding: 0.375rem 0.375rem 0.375rem 0.75rem !important;

          .p-panel-title {
            font-size: 1rem;
            font-weight: 600;
          }

          .p-panel-toggle-button {
            color: var(--p-text-muted-color);
          }
        }

        .p-panel-content-wrapper {
          min-width: 0;
        }

        .p-panel-content {
          padding: 0.25rem 0.75rem 0.75rem 0.75rem !important;
        }
      }

      .p-fieldset {
        --p-fieldset-legend-color: var(--p-primary-color);
        --p-fieldset-legend-font-weight: 400;
  
        .p-fieldset-legend {
          color: var(--p-fieldset-legend-color);
        }
      }

      .p-dialog-header {
        padding-bottom: 0.5rem !important;
      }

      /* A resizable header clips its content rather than itself, so the grip
         can straddle the column boundary and be caught from either side */
      .p-datatable-resizable-table > .p-datatable-thead > tr > th.p-datatable-resizable-column {
        overflow: visible;
      }

      .p-datatable-resizable-table
        > .p-datatable-thead
        > tr
        > th.p-datatable-resizable-column
        > .p-datatable-column-header-content {
        overflow: hidden;
      }

      .p-datatable-column-resizer {
        width: 1.25rem !important;
        right: -0.625rem !important;
        z-index: 1;
      }

      /* Frozen headers stay above the grips of columns scrolled under them */
      .p-datatable-thead > tr > th.p-datatable-frozen-column {
        z-index: 2;
      }

      /* Where a column ends: a faint rule that firms up while the header is
         hovered and turns primary on the grip */
      .p-datatable-column-resizer::after {
        content: '';
        position: absolute;
        top: 30%;
        bottom: 30%;
        right: 50%;
        width: 1px;
        border-radius: 1px;
        background: color-mix(in srgb, var(--p-text-muted-color) 35%, transparent);
        transition: top 0.15s, bottom 0.15s, width 0.15s, background-color 0.15s, box-shadow 0.15s;
      }

      .p-datatable-thead:hover .p-datatable-column-resizer::after {
        top: 20%;
        bottom: 20%;
        background: color-mix(in srgb, var(--p-text-muted-color) 60%, transparent);
      }

      .p-datatable-thead .p-datatable-column-resizer:hover::after {
        top: 0;
        bottom: 0;
        width: 2px;
        background: var(--p-primary-color);
        box-shadow: -2px 0 6px color-mix(in srgb, var(--p-primary-color) 35%, transparent);
      }

      .right-sidebar {
        position: fixed;
        top: calc(var(--topbar-height) + 0.75rem);
        right: 0.75rem;
        bottom: var(--right-sidebar-bottom);
        width: var(--right-sidebar-width);
        max-width: 100%;
        z-index: 50;
        background-color: var(--p-content-background);
        border: 1px solid var(--p-content-border-color);
        border-radius: var(--p-border-radius-xl);
        box-shadow: var(--p-overlay-popover-shadow);
        overflow: hidden;
      }
    `,
  })
}

export function useTheme(theme: Theme) {
  usePreset(getTheme(theme))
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
