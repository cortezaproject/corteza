import axios from 'axios'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { CHANGED_AT_KEY, CHANGED_AT_SORT } from './useChangedAt'
import { labelFilterParam } from '../components/label/labels'

interface PaginationState {
  limit: number
  pageCursor?: string
  prevPage: string
  nextPage: string
  total: number
  page: number
}

interface SortingState {
  sortBy?: string
  sortDesc?: boolean
}

interface FilterState {
  [key: string]: any
}

interface ListParams {
  limit: number
  sort?: string
  pageCursor?: string
  incTotal: boolean
  [key: string]: any
}

interface CancellableResponse<T = any> {
  response: () => Promise<T>
  cancel: () => void
}

// A filter value worth sending: an empty list filters nothing, like an empty
// string
function isSet(value: unknown): boolean {
  if (Array.isArray(value)) return value.length > 0
  return value !== null && value !== undefined && value !== ''
}

export function useResourceList<T = any>(
  apiFn: (_params: ListParams) => CancellableResponse,
  options: {
    filter?: FilterState
    sorting?: SortingState
    pagination?: Partial<PaginationState>
    immediate?: boolean
    // Mirror filter, sorting and paging into the page's URL; off for a list
    // embedded in a dialog or a panel, whose state is its own.
    syncRoute?: boolean
  } = {},
) {
  const route = useRoute()
  const router = useRouter()
  const syncRoute = options.syncRoute !== false

  // Reactive state
  const filter = reactive<FilterState>({ ...options.filter })
  const filterDefaults: Readonly<FilterState> = Object.freeze({ ...options.filter })

  // Lists open alphabetically. Naming `sorting` opts out, and a list whose
  // resource has no sortable `name` must: the server rejects the whole request
  // with "invalid column name: name" rather than ignoring it. `{}` means a
  // resource the server cannot sort at all.
  const sorting = reactive<SortingState>(options.sorting ?? { sortBy: 'name', sortDesc: false })
  const pagination = reactive<PaginationState>({
    limit: 100,
    pageCursor: undefined,
    prevPage: '',
    nextPage: '',
    total: 0,
    page: 1,
    ...options.pagination,
  })

  // Loading and error states - start with loading true to prevent flash of empty state
  const loading = ref(true)
  const error = ref<Error | null>(null)

  // Items state
  const items = ref<T[]>([])

  // Temporary query for handling pageCursor from URL
  let tempQuery: any = undefined

  // Abortable requests
  const abortableRequests: (() => void)[] = []

  // The filter as the latest request sent it
  let sentFilter = ''
  const filterKey = () => JSON.stringify(Object.entries(filter).filter(([, value]) => isSet(value)))

  // Parse query params into state
  const handleQueryParams = (initial = false) => {
    // Pagination
    let {
      limit = pagination.limit,
      pageCursor = pagination.pageCursor,
      prevPage = pagination.prevPage,
      nextPage = pagination.nextPage,
      total = pagination.total,
      page = pagination.page,
      ...r1
    } = route.query

    limit = parseInt(String(limit))
    total = parseInt(String(total))
    page = parseInt(String(page))

    // If we came to the page with a pageCursor in the URL
    if (initial && pageCursor) {
      tempQuery = route.query
      // Fetch replace query to trigger fetch of total number of items
      router.replace({ query: { ...route.query, limit: 1, pageCursor: undefined } })
      return
    }

    /// To prevent extra list fetch, check if pageCursor is defined (not first page)
    const urlCursor = route.query.pageCursor || ''
    const stateCursor = pagination.pageCursor || ''
    const refresh = urlCursor !== stateCursor

    Object.assign(pagination, { limit, pageCursor, prevPage, nextPage, total, page })

    // Sorting
    let { sortBy = sorting.sortBy, sortDesc = sorting.sortDesc, ...r2 } = r1

    sortDesc = sortDesc === true || sortDesc === 'true'

    // Reset pageCursor when sort changes, except on first fetch (so we use the pageCursor from url)
    const urlSortBy = sortBy || ''
    const stateSortBy = sorting.sortBy || ''
    if (!initial && (urlSortBy !== stateSortBy || sortDesc !== sorting.sortDesc)) {
      pagination.pageCursor = ''
      pagination.page = 1
    }
    Object.assign(sorting, { sortBy, sortDesc })

    // Filtering
    // make sure filter fields are of the right type
    const processedFilter: Record<string, any> = {}
    for (const key in r2) {
      const value = r2[key]
      if (typeof filter[key] === 'boolean') {
        processedFilter[key] = value === 'true'
      } else if (Array.isArray(filter[key])) {
        processedFilter[key] = ([] as unknown[]).concat(value ?? []).filter(v => v !== '')
      } else {
        processedFilter[key] = value
      }
    }

    Object.assign(filter, processedFilter)

    // Only refresh if pageCursor actually changed
    if (refresh) {
      fetchItems()
    }
  }

  // Encode list params for API call
  const encodeListParams = (): ListParams => {
    let { sortBy, sortDesc } = sorting
    const { limit, pageCursor } = pagination

    if (sortBy === CHANGED_AT_KEY) {
      sortBy = CHANGED_AT_SORT
    }

    const sort = sortBy ? `${sortBy} ${sortDesc ? 'DESC' : 'ASC'}` : undefined

    const filterParams: Record<string, any> = {}
    for (const [key, value] of Object.entries(filter)) {
      if (isSet(value)) {
        filterParams[key] = value
      }
    }
    // A `labels` filter holds catalogue keys; the API takes them as key=value.
    if (Array.isArray(filterParams.labels)) {
      filterParams.labels = labelFilterParam(filterParams.labels)
    }

    return {
      limit,
      sort: pageCursor ? undefined : sort,
      ...filterParams,
      pageCursor,
      incTotal: !pageCursor || !!tempQuery,
    }
  }

  // Encode route params for URL update
  const encodeRouteParams = () => {
    const { limit, pageCursor, page } = pagination

    return {
      path: route.path,
      query: {
        limit: limit.toString(),
        sortBy: sorting.sortBy || '',
        sortDesc: sorting.sortDesc?.toString() || 'false',
        ...Object.fromEntries(
          Object.entries(filter)
            .filter(([, value]) => isSet(value))
            .map(([key, value]) => [
              key,
              Array.isArray(value)
                ? value.map(String)
                : typeof value === 'boolean'
                  ? value.toString()
                  : String(value),
            ]),
        ),
        page: page.toString(),
        pageCursor: pageCursor || '',
      },
    }
  }

  // Fetch items from API
  const fetchItems = async (updateQuery = true) => {
    abortRequests()

    loading.value = true
    error.value = null

    try {
      sentFilter = filterKey()
      const { response, cancel } = apiFn(encodeListParams())
      abortableRequests.push(cancel)

      // Push new router/params to cause URL change
      if (syncRoute && updateQuery && !tempQuery) {
        router.replace(encodeRouteParams())
      }

      const result = await response()

      if (result.filter?.incTotal) {
        pagination.total = result.filter.total
      }

      // This was a fetch of total number of items
      if (tempQuery) {
        const query = tempQuery
        tempQuery = undefined
        router.replace({ query })
        items.value = []
        return
      }

      pagination.pageCursor = undefined
      pagination.nextPage = result.filter?.nextPage || ''
      pagination.prevPage = result.filter?.prevPage || ''

      loading.value = false
      items.value = result.set || []
    } catch (err) {
      if (!axios.isCancel(err)) {
        error.value = err as Error
        console.error('Failed to fetch items:', err)
        loading.value = false
      }
    }
  }

  // Filter list (reset pagination)
  const filterList = () => {
    // reset pagination when filtering changes
    pagination.pageCursor = ''
    pagination.page = 1

    abortRequests()
    fetchItems()
  }

  // Handle sort changes
  const handleSort = (event: { sortField?: string; sortOrder?: number }) => {
    const { sortField, sortOrder } = event

    if (sortField) {
      // If sorting by the same field, toggle direction
      if (sorting.sortBy === sortField) {
        sorting.sortDesc = !sorting.sortDesc
      } else {
        // A new field starts ascending, except the "last change" column:
        // asking to sort by when something changed means newest first. Due
        // dates are the other way round, so this is not "dates descending".
        sorting.sortBy = sortField
        sorting.sortDesc = sortField === CHANGED_AT_KEY || sortOrder === -1
      }

      filterList()
    }
  }

  // Navigate to a specific page using cursor
  const handlePageChange = ({
    pageCursor,
    page,
    limit,
  }: {
    pageCursor: string
    page: number
    limit?: number
  }) => {
    pagination.pageCursor = pageCursor
    pagination.page = page
    if (limit) pagination.limit = limit
    fetchItems()
  }

  // Abort all pending requests
  const abortRequests = () => {
    abortableRequests.forEach(cancel => cancel())
    abortableRequests.length = 0
  }

  const handleRowClick = ({ data = {} } = {}) => {
    const { namespaceID, slug } = data as { namespaceID?: string; slug?: string }
    router.push({ name: 'namespace.edit', params: { slug: slug || namespaceID } })
  }

  // Debounced watcher on filter changes — auto-search as user types
  let filterDebounceTimer: ReturnType<typeof setTimeout> | null = null
  watch(
    () => ({ ...filter }),
    () => {
      if (filterDebounceTimer) clearTimeout(filterDebounceTimer)
      filterDebounceTimer = setTimeout(() => {
        // A filter read from the address went out with the request that read it
        if (filterKey() !== sentFilter) filterList()
      }, 300)
    },
    { deep: true },
  )

  // Cleanup debounce timer and pending requests
  onBeforeUnmount(() => {
    if (filterDebounceTimer) clearTimeout(filterDebounceTimer)
    abortRequests()
  })

  // Watch for route changes
  watch(
    () => route.fullPath,
    () => syncRoute && handleQueryParams(),
    { immediate: false },
  )

  // Initialize on mount
  const immediate = options.immediate !== false
  onMounted(() => {
    if (!immediate) {
      loading.value = false
      return
    }

    if (syncRoute) handleQueryParams(true)

    fetchItems()
  })

  return {
    // State
    items: computed(() => items.value),
    loading: computed(() => loading.value),
    error: computed(() => error.value),
    filter,
    filterDefaults,
    sorting,
    pagination,

    // Methods
    fetchItems,
    filterList,
    handleSort,
    handlePageChange,
    abortRequests,
    handleRowClick,
  }
}
