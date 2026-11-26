import {
  computed,
  inject,
  ref,
  toValue,
  unref,
  watch,
  type MaybeRef,
  type MaybeRefOrGetter,
  type Ref,
} from 'vue'
import { labelKeys, type LabelDefinition, type LabelSet } from '../components/label/labels'

// The label catalogue per scope: '' is the global labels alone, a project ID
// that project's labels and the global ones. One fetch per scope is shared by
// every component on the page until the catalogue changes.

interface Entry {
  defs: Ref<LabelDefinition[]>
  loading: Ref<boolean>
  pending?: Promise<void>
  loaded: boolean
}

const cache = new Map<string, Entry>()
const version = ref(0)

// Drops every cached scope; components fetch again on next use.
export function invalidateLabelCatalogue() {
  cache.clear()
  version.value++
}

const byName = (a: LabelDefinition, b: LabelDefinition) =>
  a.name.localeCompare(b.name, undefined, { sensitivity: 'base' })

export function useLabelCatalogue(
  projectID?: MaybeRef<string | number | null | undefined>,
  // `when` holds the fetch back until it is true: a list row with no labels
  // has nothing to look up.
  options: { when?: MaybeRefOrGetter<boolean> } = {},
) {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const api = inject<any>('$SystemAPI', null)
  const scope = computed(() => (unref(projectID) ? String(unref(projectID)) : ''))

  const entry = computed<Entry>(() => {
    void version.value
    let e = cache.get(scope.value)
    if (!e) {
      e = { defs: ref([]), loading: ref(false), loaded: false }
      cache.set(scope.value, e)
    }
    return e
  })

  async function load(force = false) {
    const e = entry.value
    if (typeof api?.labelDefinitionList !== 'function' || (e.loaded && !force)) return
    if (e.pending) return e.pending

    const params = scope.value
      ? { projectID: scope.value, includeGlobal: true, limit: 1000 }
      : { globalOnly: true, limit: 1000 }

    e.loading.value = true
    e.pending = api
      .labelDefinitionList(params)
      .then((res: { set?: LabelDefinition[] }) => {
        e.defs.value = [...(res?.set || [])].sort(byName)
        e.loaded = true
      })
      .catch(() => {
        e.defs.value = []
      })
      .finally(() => {
        e.loading.value = false
        e.pending = undefined
      })

    return e.pending
  }

  const wanted = computed(() => options.when === undefined || !!toValue(options.when))
  watch([entry, wanted], () => wanted.value && load(), { immediate: true })

  const definitions = computed(() => entry.value.defs.value)
  const loading = computed(() => entry.value.loading.value)
  const byKey = computed(() => new Map(definitions.value.map(d => [d.key, d])))

  // The catalogue entries for the keys a resource carries, in the catalogue's
  // order; keys with no entry (bookkeeping, unknown) are left out.
  const resolve = (labels: LabelSet): LabelDefinition[] => {
    const keys = new Set(labelKeys(labels))
    return definitions.value.filter(d => keys.has(d.key))
  }

  async function create(input: Partial<LabelDefinition>): Promise<LabelDefinition> {
    const created = await api.labelDefinitionCreate({
      ...input,
      projectID: input.projectID ?? (scope.value || undefined),
    })
    invalidateLabelCatalogue()
    return created
  }

  return { definitions, loading, byKey, resolve, load, create, scope }
}
