import { readonly, ref } from 'vue'

const shown = ref(false)

// Whether a topbar is mounted with its tools area (#topbar-tools) drawn; the
// bar leaves the area out when it is narrow. A screen whose only way to
// something sits there reads this to offer another.
export const topbarToolsShown = readonly(shown)

export function setTopbarToolsShown(on: boolean) {
  shown.value = on
}
