import { computed, inject, provide, toValue, type InjectionKey, type MaybeRefOrGetter } from 'vue'

// The hue of the screen in view, as its section's navigation draws it: a
// page header with no hue of its own fills its tile with it. The shell
// provides it from the route; empty means none.
export const PAGE_HUE: InjectionKey<MaybeRefOrGetter<string>> = Symbol('pageHue')

export function providePageHue(hue: MaybeRefOrGetter<string>) {
  provide(PAGE_HUE, hue)
}

export function usePageHue() {
  const hue = inject(PAGE_HUE, '')
  return computed(() => toValue(hue) || '')
}
