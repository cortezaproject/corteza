import { definePreset, palette, usePreset } from '@primeuix/themes'
import Aura from '@primeuix/themes/aura'
import { computed, ref } from 'vue'

import { TOOLTIP_MAX_WIDTH } from '../directives/tooltip'
import { getThemeVariables, type Theme } from './themeVariables'

export { getThemeVariables, setThemes, type Theme } from './themeVariables'

/** The theme the preset was last built for. */
export const currentTheme = ref<Theme>('light')

/** Whether the app is in its dark theme: `currentTheme`, as a boolean. */
export function useIsDark() {
  return computed(() => currentTheme.value === 'dark')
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
      // Every tooltip is this wide at most; a phone gets the viewport less a
      // gutter each side. Colour, padding, radius and arrow stay Aura's.
      tooltip: {
        root: {
          maxWidth: TOOLTIP_MAX_WIDTH,
        },
      },
      // Every tab row marks its active tab in the primary colour, over a 2px
      // bar of the same colour.
      tabs: {
        tab: {
          hoverColor: '{text.color}',
          activeColor: '{primary.color}',
          activeBorderColor: '{primary.color}',
        },
        activeBar: {
          height: '2px',
          background: '{primary.color}',
        },
      },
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
      /* Aura has no token for a tooltip's line height */
      .p-tooltip-text {
        line-height: 1.4;
      }

      /* A tab row is inset from its card's edges, its tabs a step apart */
      .p-tablist-tab-list {
        padding-inline: 0.5rem;
        gap: 0.25rem;
      }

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
        --right-sidebar-width: 440px;
        --right-sidebar-bottom: 0.75rem;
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

      .p-dialog-header {
        padding-bottom: 0.5rem !important;
      }

      /* Every dialog footer: a divider, then its actions inset alike on all sides */
      .p-dialog-footer {
        border-top: 1px solid var(--p-content-border-color);
        padding: 0.75rem !important;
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
        inset-inline-end: -0.625rem !important;
        z-index: 1;
      }

      /* The last column's grip stays inside the table, or it scrolls it */
      .p-datatable-thead > tr > th:last-child > .p-datatable-column-resizer {
        width: 0.625rem !important;
        inset-inline-end: 0 !important;
      }

      .p-datatable-thead > tr > th:last-child > .p-datatable-column-resizer::after {
        inset-inline-end: 0;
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
        inset-inline-end: 0.75rem;
        bottom: var(--right-sidebar-bottom);
        width: var(--right-sidebar-width);
        max-width: calc(100% - 1.5rem);
        z-index: 50;
        background-color: var(--p-content-background);
        border: 1px solid var(--p-content-border-color);
        border-radius: var(--p-border-radius-xl);
        box-shadow: var(--p-overlay-popover-shadow);
        overflow: hidden;
      }

      /* A drawer's conversation list, flush against its start edge: one card
         with it, the drawer's own border the line between them. */
      .right-sidebar-list {
        background-color: var(--p-content-background);
        border: 1px solid var(--p-content-border-color);
        border-inline-end: 0;
        border-start-start-radius: var(--p-border-radius-xl);
        border-end-start-radius: var(--p-border-radius-xl);
        box-shadow: var(--p-overlay-popover-shadow);
        clip-path: inset(-3rem 0 -3rem -3rem);
      }

      [dir='rtl'] .right-sidebar-list {
        clip-path: inset(-3rem -3rem -3rem 0);
      }

      .right-sidebar.right-sidebar-joined {
        border-start-start-radius: 0;
        border-end-start-radius: 0;
      }

      /* A screen with a bottom toolbar keeps the sidebars clear of it. */
      :root:has([data-bottom-toolbar]) {
        --right-sidebar-bottom: calc(64px + 0.75rem);
      }

      /* On a phone a sidebar is the whole screen, over the topbar. The
         !important overrides the drawn width and offsets set inline. */
      @media (max-width: 639.98px) {
        .right-sidebar {
          inset: 0 !important;
          width: auto !important;
          max-width: none;
          border: 0;
          border-radius: 0;
          box-shadow: none;
        }

        .right-sidebar .resize-handle {
          display: none;
        }
      }
    `,
  })
}

export function useTheme(theme: Theme) {
  usePreset(getTheme(theme))
}
