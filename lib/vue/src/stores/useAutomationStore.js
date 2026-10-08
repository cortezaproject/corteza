import { automation } from '@planetcrust/human-js'
import { defineStore } from 'pinia'
import { inject, ref } from 'vue'

const { NgAutomation } = automation

export const useAutomationStore = defineStore('automation', () => {
  const $AutomationAPI = inject('$AutomationAPI')

  const list = ref([])
  const loading = ref(false)
  const error = ref(null)

  const functions = ref([])
  const triggers = ref([])
  const catalogReady = ref(false)

  async function fetchList(filter = { disabled: 1 }) {
    loading.value = true
    error.value = null
    try {
      const response = await $AutomationAPI.ngAutomationList(filter)
      list.value = (response.set || []).map(item => new NgAutomation(item))
      return list.value
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch automations'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function create(data) {
    loading.value = true
    error.value = null
    try {
      const response = await $AutomationAPI.ngAutomationCreate(data)
      const created = new NgAutomation(response)
      list.value.push(created)
      return created
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to create automation'
      throw e
    } finally {
      loading.value = false
    }
  }

  function updateInList(automation) {
    const idx = list.value.findIndex(a => a.automationID === automation.automationID)
    if (idx >= 0) {
      list.value[idx] = automation
    } else {
      list.value.push(automation)
    }
  }

  function removeFromList(automationID) {
    list.value = list.value.filter(a => a.automationID !== automationID)
  }

  async function remove(automationID) {
    loading.value = true
    error.value = null
    try {
      await $AutomationAPI.ngAutomationDelete({ automationID })
      list.value = list.value.filter(a => a.automationID !== automationID)
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to delete automation'
      throw e
    } finally {
      loading.value = false
    }
  }

  // The construct library per project: a project's TAQs choose from its own
  // configured connections, the ones outside projects from those outside
  // projects (key '0'). `functions` / `triggers` are the catalog of `catalogKey`.
  const catalogs = ref({})
  const catalogKey = ref('')

  const keyOf = projectID => String(projectID || '0')

  const paramsOf = key => (key === '0' ? {} : { projectID: key })

  function cached(key) {
    return catalogs.value[key] || { functions: [], triggers: [] }
  }

  function put(key, part, set) {
    catalogs.value = { ...catalogs.value, [key]: { ...cached(key), [part]: set } }
    if (catalogKey.value === key) {
      if (part === 'functions') functions.value = set
      else triggers.value = set
    }
  }

  async function loadFunctions(projectID = catalogKey.value) {
    const key = keyOf(projectID)
    try {
      const response = await $AutomationAPI.constructLibraryFunctions(paramsOf(key))
      put(key, 'functions', response.set || [])
    } catch (e) {
      console.error('Failed to load functions:', e)
    }
  }

  async function loadTriggers(projectID = catalogKey.value) {
    const key = keyOf(projectID)
    try {
      const response = await $AutomationAPI.constructLibraryTriggers(paramsOf(key))
      put(key, 'triggers', response.set || [])
    } catch (e) {
      console.error('Failed to load triggers:', e)
    }
  }

  // Makes the project's catalog the current one and reads it from the server.
  async function loadCatalog(projectID) {
    const key = keyOf(projectID)
    select(key)
    await Promise.all([loadFunctions(key), loadTriggers(key)])
    if (catalogKey.value === key) catalogReady.value = true
  }

  // Makes the project's catalog the current one, read from the server only
  // when it is not held yet.
  async function ensureCatalog(projectID) {
    const key = keyOf(projectID)
    if (!catalogs.value[key]) return loadCatalog(key)
    select(key)
    catalogReady.value = true
  }

  function select(key) {
    if (catalogKey.value === key) return
    catalogKey.value = key
    catalogReady.value = false
    functions.value = cached(key).functions
    triggers.value = cached(key).triggers
  }

  // Drops every held catalog; the next ensureCatalog reads afresh.
  function clearCatalogs() {
    catalogs.value = {}
  }

  function reset() {
    list.value = []
    loading.value = false
    error.value = null
  }

  return {
    list,
    loading,
    error,
    functions,
    triggers,
    catalogReady,
    catalogKey,

    fetchList,
    create,
    updateInList,
    removeFromList,
    remove,
    loadFunctions,
    loadTriggers,
    loadCatalog,
    ensureCatalog,
    clearCatalogs,
    reset,
  }
})
