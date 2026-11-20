import { ref } from 'vue'
import { resourceSelector } from './transferKinds'

// The state a screen holds for the one import and the one export: whether
// each dialog is open, and what the export was asked for and is titled by.
export function useTransfer() {
  const importOpen = ref(false)
  const exportOpen = ref(false)
  const exportSelect = ref([])
  const exportName = ref('')

  // Opens the export on one role, application, template or TAQ
  function openExport(kind, resource, name) {
    exportSelect.value = [resourceSelector[kind](resource)]
    exportName.value = name
    exportOpen.value = true
  }

  return { importOpen, exportOpen, exportSelect, exportName, openExport }
}
