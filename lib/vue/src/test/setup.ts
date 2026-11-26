import { config, enableAutoUnmount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import PrimeVue from 'primevue/config'
import { PrimeVueComponentsPlugin } from '../plugins/primevue-components'
import { afterEach, beforeEach, vi } from 'vitest'
import { useSteadyClock } from '@planetcrust/human-test-utils/src/clock/index'

// The system clock may step back under a test; see the helper.
useSteadyClock()

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: {} } })

// jsdom has no layout, so a Range reports no geometry at all. The editor asks
// for it whenever it scrolls the caret into view.
const emptyRect = { top: 0, left: 0, bottom: 0, right: 0, width: 0, height: 0, x: 0, y: 0 }
Range.prototype.getClientRects = () => Object.assign([], { item: () => null })
Range.prototype.getBoundingClientRect = () => ({ ...emptyRect, toJSON: () => emptyRect })

// jsdom has no ResizeObserver; PrimeVue's Textarea watches its own size with one.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
globalThis.ResizeObserver ??= ResizeObserverStub as unknown as typeof ResizeObserver

// jsdom has no matchMedia; PrimeVue's Select listens for orientation with it.
window.matchMedia ??= (query: string) =>
  ({
    matches: false,
    media: query,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  }) as unknown as MediaQueryList

config.global.plugins = [i18n, [PrimeVue, { unstyled: true }], PrimeVueComponentsPlugin]

// A component left mounted keeps its timers; the expression editor's linter
// fires 750 ms later into a window the environment has already closed.
enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation(() => {})
  vi.spyOn(console, 'warn').mockImplementation(() => {})
})
