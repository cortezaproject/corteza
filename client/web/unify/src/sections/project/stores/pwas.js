import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'
import { toPwa } from '../config/pwa'
import { listAll } from '@/utils/listAll'

// Build › Progressive web apps: each project version's PWAs, keyed by the version.
export const usePwasStore = defineStore('project-pwas', () => {
  const $SystemAPI = inject('$SystemAPI')

  const byVersion = ref({})

  const idOf = project => String(project?.projectID || '')

  const pwasFor = computed(() => project => byVersion.value[idOf(project)] || [])

  async function load(project) {
    const projectID = idOf(project)
    const { set = [] } = await listAll($SystemAPI, 'projectPwaList', {
      projectID,
      limit: 1000,
      sort: 'name',
    })
    byVersion.value[projectID] = set.map(toPwa)
  }

  const put = (project, raw) => {
    const projectID = idOf(project)
    const w = toPwa(raw)
    const list = byVersion.value[projectID] || []
    byVersion.value[projectID] = list.some(x => x.id === w.id)
      ? list.map(x => (x.id === w.id ? w : x))
      : [...list, w]
    return w
  }

  async function create(project, payload) {
    return put(project, await $SystemAPI.projectPwaCreate(payload))
  }

  async function update(project, payload) {
    return put(project, await $SystemAPI.projectPwaUpdate(payload))
  }

  async function remove(project, id) {
    const projectID = idOf(project)
    await $SystemAPI.projectPwaDelete({ projectID, projectPwaID: id })
    byVersion.value[projectID] = (byVersion.value[projectID] || []).filter(w => w.id !== id)
  }

  return { pwasFor, load, create, update, remove }
})
