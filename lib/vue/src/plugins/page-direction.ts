import { readonly, ref } from 'vue'
import { localeDirection, systemLocale } from './primevue-locale'

export type Direction = 'ltr' | 'rtl'

const current = ref<Direction>('ltr')

/**
 * The direction the page runs in: an explicit 'ltr' or 'rtl' setting, else the
 * system locale's. The profile language never decides it.
 */
export function pageDirection(setting?: string): Direction {
  return setting === 'ltr' || setting === 'rtl' ? setting : localeDirection(systemLocale())
}

/** Sets the page's direction on `<html>` and returns it. */
export function applyPageDirection(setting?: string): Direction {
  current.value = pageDirection(setting)
  document.documentElement.dir = current.value
  return current.value
}

/** The direction last applied to the page, for code that has to be told it. */
export function usePageDirection() {
  return readonly(current)
}
