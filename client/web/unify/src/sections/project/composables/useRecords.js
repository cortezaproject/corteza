import { computed, inject, ref, unref } from 'vue'
import { listAll } from '@/utils/listAll'

// One project-scoped register on the backend: list, save (create or update
// by whether the record has an id) and delete. `fromApi` maps a row to the
// flat record the views edit, which also keeps the row's canUpdate and
// canDelete; `toPayload` maps it back to the request body.
// `failed` holds while the last load of the list failed; the load still
// rejects, for the caller to report.
export function useRecords(project, { list, create, update, remove, idKey, fromApi, toPayload }) {
  const $SystemAPI = inject('$SystemAPI')

  const items = ref([])
  const loading = ref(false)
  const loaded = ref(false)
  const failed = ref(false)
  const projectID = computed(() => String(unref(project)?.projectID || ''))

  const toRecord = row => ({
    ...fromApi(row),
    canUpdate: !!row?.canUpdate,
    canDelete: !!row?.canDelete,
  })

  async function load() {
    loading.value = true
    failed.value = false
    try {
      const { set = [] } = await listAll($SystemAPI, list, {
        projectID: projectID.value,
        limit: 500,
      })
      items.value = (set || []).map(toRecord)
      loaded.value = true
    } catch (err) {
      failed.value = true
      throw err
    } finally {
      loading.value = false
    }
  }

  // An update carries the stamp of the version the record was read at, its
  // creation time while it was never updated, and the server refuses it once
  // somebody saved since. `overwrite` sends no stamp, so the write goes through.
  async function save(record, { overwrite = false } = {}) {
    const body = { projectID: projectID.value, ...toPayload(record) }
    const stamp = record.updatedAt || record.createdAt
    if (record.id && stamp) body.updatedAt = stamp
    if (overwrite) delete body.updatedAt
    const raw = record.id
      ? await $SystemAPI[update]({ ...body, [idKey]: record.id })
      : await $SystemAPI[create](body)
    const saved = toRecord(raw)
    const at = items.value.findIndex(r => r.id === saved.id)
    if (at < 0) items.value.push(saved)
    else items.value.splice(at, 1, saved)
    return saved
  }

  async function destroy(id) {
    await $SystemAPI[remove]({ projectID: projectID.value, [idKey]: id })
    items.value = items.value.filter(r => r.id !== id)
  }

  const byId = id => items.value.find(r => r.id === String(id)) || null

  return { items, loading, loaded, failed, load, save, destroy, byId }
}
