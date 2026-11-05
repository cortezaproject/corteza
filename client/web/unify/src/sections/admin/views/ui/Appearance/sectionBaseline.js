import { computed, ref } from 'vue'

// What an Appearance section last loaded or saved, against which its current
// values read as changed. `values` returns the settings the section writes.
export function useSectionBaseline(values) {
  const baseline = ref(null)
  const snapshot = () => JSON.stringify(values())
  const settle = () => {
    baseline.value = snapshot()
  }
  const dirty = computed(() => baseline.value !== null && snapshot() !== baseline.value)
  return { dirty, saved: settle, settle }
}
