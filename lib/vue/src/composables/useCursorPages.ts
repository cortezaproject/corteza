import { computed, ref, shallowRef, type Ref } from 'vue'

export interface CursorPage<T> {
  set: T[]
  next?: string
}

// How many reads one page may take to fill when the server says where to go on.
const CURSOR_READS = 10

export interface CursorPageChange {
  page: number
  limit?: number
}

/**
 * First / Previous / Next pages over a list read newest first on a "rows
 * before this one" cursor. A page is the cursor it was read from; Previous
 * and First re-read a cursor already passed. Next shows while the page came
 * back full; a next page that comes back empty leaves the page as it is and
 * switches Next off. A read that fails keeps the page shown and sets
 * `failed` until the next read.
 *
 * A fetch may also answer `{ set, next }`: a server that stopped reading
 * before the page filled says where to go on in `next`. The page is then
 * read on from there, a few reads at most, and Next stays open while a
 * `next` is left.
 *
 * `pagination` and `onPageChange` are CResourceList's `pagination` prop and
 * `page-change` event; `prevPage` and `nextPage` there only say whether the
 * direction is open.
 */
export function useCursorPages<T>(options: {
  fetch: (cursor: string, limit: number) => Promise<T[] | CursorPage<T>>
  cursorOf: (row: T) => string
  limit?: number
}) {
  const rows = shallowRef<T[]>([]) as Ref<T[]>
  const limit = ref(options.limit ?? 20)
  const page = ref(1)
  const hasNext = ref(false)
  const loading = ref(false)
  const failed = ref(false)

  // cursors[i] reads page i + 1; the first page reads from the top.
  let cursors: string[] = ['']
  // Where the server said the page shown goes on from, when it did.
  let after = ''
  let seq = 0

  const read = async (cursor: string) => {
    const mine = ++seq
    loading.value = true
    failed.value = false
    try {
      let set: T[] = []
      let next = cursor
      for (let reads = 0; reads < CURSOR_READS; reads++) {
        const got = await options.fetch(next, limit.value)
        if (mine !== seq) return null
        const answer = Array.isArray(got) ? { set: got } : got
        set = [...set, ...(answer.set || [])]
        next = answer.next || ''
        if (!next || set.length >= limit.value) break
      }
      after = set.length >= limit.value ? '' : next
      return set.slice(0, limit.value)
    } catch {
      if (mine === seq) failed.value = true
      return null
    } finally {
      if (mine === seq) loading.value = false
    }
  }

  const show = (set: T[], at: number) => {
    rows.value = set
    page.value = at
    hasNext.value = set.length >= limit.value || !!after
  }

  const first = async () => {
    cursors = ['']
    const set = await read('')
    if (set) show(set, 1)
  }

  const next = async () => {
    const last = rows.value[rows.value.length - 1]
    if (!hasNext.value || (!last && !after)) return
    const cursor = after || options.cursorOf(last)
    const set = await read(cursor)
    if (!set) return
    if (!set.length) {
      hasNext.value = false
      return
    }
    cursors = [...cursors.slice(0, page.value), cursor]
    show(set, page.value + 1)
  }

  const prev = async () => {
    if (page.value <= 1) return
    const at = page.value - 1
    const set = await read(cursors[at - 1])
    if (set) show(set, at)
  }

  const setLimit = (value: number) => {
    limit.value = value
    return first()
  }

  const pagination = computed(() => ({
    page: page.value,
    limit: limit.value,
    prevPage: page.value > 1 ? 'prev' : '',
    nextPage: hasNext.value ? 'next' : '',
  }))

  const onPageChange = ({ page: to, limit: size }: CursorPageChange) => {
    if (size && size !== limit.value) return setLimit(size)
    if (to <= 1) return first()
    if (to < page.value) return prev()
    if (to > page.value) return next()
  }

  return {
    rows,
    page,
    limit,
    hasNext,
    hasPrev: computed(() => page.value > 1),
    loading,
    failed,
    pagination,
    first,
    next,
    prev,
    setLimit,
    onPageChange,
  }
}
