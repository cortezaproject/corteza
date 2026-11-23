import { ref } from 'vue'
import { exportSelector, resourceSelector } from './transferKinds'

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

  // Opens the export on one module, page or chart of a namespace
  function openExportIn(kind, namespace, handle, name) {
    exportSelect.value = [exportSelector(kind, handle, namespace?.slug || namespace?.namespaceID)]
    exportName.value = name
    exportOpen.value = true
  }

  // Opens the export on everything a list holds that may go into one
  function openExportListed(selectors, name) {
    exportSelect.value = [...selectors]
    exportName.value = name
    exportOpen.value = true
  }

  return {
    importOpen,
    exportOpen,
    exportSelect,
    exportName,
    openExport,
    openExportIn,
    openExportListed,
  }
}
