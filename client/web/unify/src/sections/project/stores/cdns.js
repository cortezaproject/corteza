import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'
import { toCdn, toCdnjs } from '../config/cdns'
import { listAll } from '@/utils/listAll'

// Setup › Content Delivery Networks: each project version's CDNs and its
// cdnjs switch, keyed by the version.
export const useCdnsStore = defineStore('project-cdns', () => {
  const $SystemAPI = inject('$SystemAPI')

  const byVersion = ref({})
  const cdnjsByVersion = ref({})

  const idOf = project => String(project?.projectID || '')

  const cdnsFor = computed(() => project => byVersion.value[idOf(project)] || [])
  const cdnjsFor = computed(
    () => project => cdnjsByVersion.value[idOf(project)] || { on: true, usedBy: [] },
  )

  async function load(project) {
    const projectID = idOf(project)
    const raw = await listAll($SystemAPI, 'projectCdnList', {
      projectID,
      limit: 1000,
      sort: 'name',
    })
    byVersion.value[projectID] = (raw.set || []).map(toCdn)
    cdnjsByVersion.value[projectID] = toCdnjs(raw)
  }

  const put = (project, raw) => {
    const projectID = idOf(project)
    const c = toCdn(raw)
    const list = byVersion.value[projectID] || []
    byVersion.value[projectID] = list.some(x => x.id === c.id)
      ? list.map(x => (x.id === c.id ? c : x))
      : [...list, c]
    return c
  }

  async function create(project, payload) {
    return put(project, await $SystemAPI.projectCdnCreate(payload))
  }

  async function update(project, payload) {
    return put(project, await $SystemAPI.projectCdnUpdate(payload))
  }

  async function remove(project, id) {
    const projectID = idOf(project)
    await $SystemAPI.projectCdnDelete({ projectID, projectCdnID: id })
    byVersion.value[projectID] = (byVersion.value[projectID] || []).filter(c => c.id !== id)
  }

  async function setCdnjs(project, allowed) {
    const projectID = idOf(project)
    const { cdnjs } = await $SystemAPI.projectCdnCdnjs({ projectID, allowed })
    cdnjsByVersion.value[projectID] = { ...cdnjsFor.value(project), on: cdnjs !== false }
  }

  return { cdnsFor, cdnjsFor, load, create, update, remove, setCdnjs }
})
