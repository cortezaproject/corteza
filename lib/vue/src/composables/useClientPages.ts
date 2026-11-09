import { computed, ref, toValue, watch, type MaybeRefOrGetter } from 'vue'

export interface ClientPageChange {
  page: number
  limit?: number
}

/**
 * First / Previous / Next pages over a list already held in the browser.
 * `rows` is the current page's slice of `list`; `pagination` and
 * `onPageChange` are CPagerBar's `pagination` prop and `page-change` event,
 * the total included. `visible` is true while the list holds more items than
 * the smallest page (`limit`), the one case a pager has anything to do.
 * A change to what `resetOn` returns (a search, a filter) goes back to page 1;
 * a list that shrinks under the page shows its new last page.
 */
export function useClientPages<T>(
  list: MaybeRefOrGetter<T[]>,
  options: { limit?: number; resetOn?: () => unknown } = {},
) {
  const smallest = options.limit ?? 20
  const limit = ref(smallest)
  const page = ref(1)

  const total = computed(() => toValue(list).length)
  const pageCount = computed(() => Math.max(1, Math.ceil(total.value / limit.value)))
  const at = computed(() => Math.min(page.value, pageCount.value))

  const rows = computed(() =>
    toValue(list).slice((at.value - 1) * limit.value, at.value * limit.value),
  )

  const pagination = computed(() => ({
    page: at.value,
    limit: limit.value,
    total: total.value,
    prevPage: at.value > 1 ? String(at.value - 1) : '',
    nextPage: at.value < pageCount.value ? String(at.value + 1) : '',
  }))

  const visible = computed(() => total.value > smallest)

  const onPageChange = ({ page: to, limit: size }: ClientPageChange) => {
    if (size && size !== limit.value) {
      limit.value = size
      page.value = 1
      return
    }
    page.value = Math.min(Math.max(1, to), pageCount.value)
  }

  watch(pageCount, n => {
    if (page.value > n) page.value = n
  })
  if (options.resetOn) watch(options.resetOn, () => (page.value = 1), { deep: true })

  return { rows, page: at, limit, total, pagination, visible, onPageChange }
}
