import { ref, watch } from 'vue'

// Whether the query names a record shown in the modal over the page.
export const hasRecordModal = query => !!(query?.recordPageID && query?.recordID)

// The page's own ?edit flag. The record modal shares the query and sets edit for
// the record it shows, so while a modal is open the page keeps the flag it had
// before the modal opened.
export function usePageEditFlag(route) {
  const pageEdit = ref(!hasRecordModal(route.query) && route.query?.edit === '1')

  watch(
    () => [route.query?.edit, hasRecordModal(route.query)],
    ([edit, modal]) => {
      if (!modal) pageEdit.value = edit === '1'
    },
    { flush: 'sync' },
  )

  return pageEdit
}
