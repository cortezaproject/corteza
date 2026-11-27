import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'
import { toExternalForm } from '../config/externalForms'
import { listAll } from '@/utils/listAll'

// Build › External Forms: each project version's forms, keyed by the version.
export const useExternalFormsStore = defineStore('project-external-forms', () => {
  const $SystemAPI = inject('$SystemAPI')

  const byVersion = ref({})

  const idOf = project => String(project?.projectID || '')

  const formsFor = computed(() => project => byVersion.value[idOf(project)] || [])

  async function load(project) {
    const projectID = idOf(project)
    const { set = [] } = await listAll($SystemAPI, 'projectExternalFormList', {
      projectID,
      limit: 1000,
      sort: 'name',
    })
    byVersion.value[projectID] = set.map(toExternalForm)
  }

  const put = (project, raw) => {
    const projectID = idOf(project)
    const f = toExternalForm(raw)
    const list = byVersion.value[projectID] || []
    byVersion.value[projectID] = list.some(x => x.id === f.id)
      ? list.map(x => (x.id === f.id ? f : x))
      : [...list, f]
    return f
  }

  async function create(project, payload) {
    return put(project, await $SystemAPI.projectExternalFormCreate(payload))
  }

  async function update(project, payload) {
    return put(project, await $SystemAPI.projectExternalFormUpdate(payload))
  }

  async function remove(project, id) {
    const projectID = idOf(project)
    await $SystemAPI.projectExternalFormDelete({ projectID, projectExternalFormID: id })
    byVersion.value[projectID] = (byVersion.value[projectID] || []).filter(f => f.id !== id)
  }

  return { formsFor, load, create, update, remove }
})
