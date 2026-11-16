import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createTestPinia } from '@planetcrust/human-test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

vi.mock('@fullcalendar/vue3', () => ({
  default: { name: 'FullCalendar', props: ['options'], template: '<div />' },
}))
vi.mock('@fullcalendar/vue3/skeleton.css', () => ({}))
vi.mock('@fullcalendar/vue3/themes/forma/theme.css', () => ({}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

const system = vi.hoisted(() => ({ locale: 'en-US' }))

vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({
  ...(await importOriginal()),
  systemLocale: () => system.locale,
  useModuleStore: () => ({ getByID: () => null }),
  usePageStore: () => ({ set: [] }),
  useRecordStore: () => ({ setNavigationIDs: () => {} }),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {} }),
  useRouter: () => ({ push: vi.fn() }),
}))

import CalendarBlock from './CalendarBlock.vue'
import { applyPageDirection } from '@planetcrust/human-vue'

vi.stubGlobal(
  'ResizeObserver',
  class {
    observe() {}
    disconnect() {}
  },
)

// Dates and the week's first day follow the system's locale, the direction
// the page's; the profile language picks translations only.

function calendarOptions(locale, preferredLanguage = 'en') {
  system.locale = locale
  try {
    const w = mount(CalendarBlock, {
      props: { block: { options: { feeds: [], header: {} } }, namespace: { namespaceID: 'N1' } },
      global: {
        plugins: [createTestPinia()],
        stubs: { Button: true, ProgressSpinner: true },
        mocks: { $t: k => k },
        provide: {
          $ComposeAPI: null,
          $SystemAPI: null,
          $Auth: { user: { meta: { preferredLanguage } } },
          $eventBus: null,
        },
      },
    })
    return w.getComponent({ name: 'FullCalendar' }).props('options')
  } finally {
    system.locale = 'en-US'
  }
}

describe('CalendarBlock locale', () => {
  it("starts the week on the system locale's first day", () => {
    expect(calendarOptions('sl-SI')).toMatchObject({ locale: 'sl-SI', firstDay: 1 })
    expect(calendarOptions('en-US')).toMatchObject({ locale: 'en-US', firstDay: 0 })
  })

  it('ignores the profile language for dates and direction', () => {
    expect(calendarOptions('sl-SI', 'ar')).toMatchObject({ locale: 'sl-SI', direction: 'ltr' })
  })

  it('runs right to left once the page does, whatever the profile language', () => {
    applyPageDirection('rtl')
    try {
      expect(calendarOptions('ar-EG', 'en').direction).toBe('rtl')
    } finally {
      applyPageDirection('ltr')
    }
  })
})
