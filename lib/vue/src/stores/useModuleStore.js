import { compose } from '@planetcrust/human-js'
import { defineStore } from 'pinia'
import { computed, inject, reactive, toRef } from 'vue'
import { useNamespaceStore } from './useNamespaceStore'

// How long a namespace's cached modules answer a picker before it reads them
// again in the background.
const MODULES_FRESH_MS = 60_000

export const useModuleStore = defineStore('module', () => {
  const $ComposeAPI = inject('$ComposeAPI')

  const state = reactive({
    loading: false,
    pending: false,
    // Multi-namespace cache: namespaceID -> Module[]. Lets the shared module
    // picker (CInputModule) hold modules for arbitrary namespaces without
    // disturbing the namespace the compose nav/views are looking at.
    byNamespace: {},
    // The "active" namespace whose modules `set` reflects (compose nav/views).
    namespaceID: null,
  })

  // Back-compat: existing consumers read `set` = the active namespace's modules.
  const set = computed(() => state.byNamespace[state.namespaceID] || [])

  // When each namespace's module list was last read in full, by namespaceID.
  const loadedAt = new Map()
  // Module list reads under way, by namespaceID.
  const inflight = new Map()

  // Every cached module by moduleID, across namespaces; the first namespace
  // cached wins where two hold the same ID. Built in the computed, so getByID
  // re-runs when modules are cached and a component rendered before its
  // namespace loaded re-resolves.
  const index = computed(() => {
    const byID = new Map()
    Object.values(state.byNamespace).forEach(list => {
      list.forEach(m => {
        if (!byID.has(m.moduleID)) byID.set(m.moduleID, m)
      })
    })
    return byID
  })

  // moduleID is globally unique, so resolve across every cached namespace —
  // a module loaded by any section/picker is findable everywhere.
  const getByID = computed(() => {
    const byID = index.value
    return ID => byID.get(ID)
  })

  const getByHandle = computed(() => {
    const list = state.byNamespace[state.namespaceID] || []
    return handle => list.find(m => m.handle === handle)
  })

  // A module carries the namespace it belongs to, so a record built from it can
  // answer for its namespace — constraint matching and the scripting context
  // both read it off the record. The namespace comes from its own store; a
  // module cached before that store has it keeps its namespace unset rather
  // than carrying a wrong one.
  function asModule(raw, nsID) {
    const namespaceID = nsID || raw?.namespaceID
    if (!namespaceID) return new compose.Module(raw)

    const namespace = useNamespaceStore().getByID(namespaceID)
    if (!namespace || namespace.namespaceID !== namespaceID) {
      return new compose.Module(raw)
    }

    return new compose.Module(raw, namespace)
  }

  // --- internal cache mutators ---
  function cacheModules(nsID, modules) {
    if (!nsID) return
    const existing = state.byNamespace[nsID] || []
    if (existing.length === 0) {
      state.byNamespace[nsID] = modules.map(m => Object.freeze(m))
      return
    }
    const next = existing.slice()
    modules.forEach(item => {
      const frozen = Object.freeze(item)
      const i = next.findIndex(({ moduleID }) => moduleID === frozen.moduleID)
      if (i > -1) next.splice(i, 1, frozen)
      else next.push(frozen)
    })
    state.byNamespace[nsID] = next
  }

  async function fetchInto(nsID) {
    const { set: moduleSet = [] } = await $ComposeAPI.moduleList({
      namespaceID: nsID,
      sort: 'name ASC',
    })
    if (moduleSet && moduleSet.length > 0) {
      cacheModules(
        nsID,
        moduleSet.map(m => asModule(m, nsID)),
      )
    } else if (!state.byNamespace[nsID]) {
      state.byNamespace[nsID] = []
    }
    loadedAt.set(nsID, Date.now())
    return state.byNamespace[nsID] || []
  }

  // One module list read per namespace at a time; a caller asking while one
  // is under way waits for it.
  function fetchShared(nsID) {
    if (!inflight.has(nsID)) {
      inflight.set(
        nsID,
        fetchInto(nsID).finally(() => inflight.delete(nsID)),
      )
    }
    return inflight.get(nsID)
  }

  // --- namespace-scoped accessors (for the shared module picker) ---
  function modulesFor(namespaceID) {
    return state.byNamespace[namespaceID] || []
  }

  // Ensure a namespace's modules are cached, WITHOUT changing the active ns.
  // Cache-first: a namespace read in full answers from the cache, an empty one
  // included, and is read again in the background once MODULES_FRESH_MS has
  // passed, so a picker shows modules added or renamed since.
  async function loadFor(namespaceID) {
    if (!namespaceID) return []
    if (loadedAt.has(namespaceID)) {
      if (Date.now() - loadedAt.get(namespaceID) >= MODULES_FRESH_MS) {
        fetchShared(namespaceID).catch(error => {
          console.error('Failed to refresh modules:', error)
        })
      }
      return state.byNamespace[namespaceID] || []
    }
    state.loading = true
    state.pending = true
    try {
      return await fetchShared(namespaceID)
    } catch (error) {
      console.error('Failed to load modules:', error)
      throw error
    } finally {
      state.loading = false
      state.pending = false
    }
  }

  // --- actions ---
  async function load({ namespace, namespaceID, clear = false } = {}) {
    const nsID = namespaceID || namespace?.namespaceID
    if (!nsID) {
      console.error('Cannot load modules without namespaceID')
      return Promise.reject(new Error('namespaceID required'))
    }

    if (clear) clearSet()

    // Set as the active namespace (drives `set`/`getByHandle`).
    state.namespaceID = nsID

    state.loading = true
    state.pending = true
    try {
      return await fetchInto(nsID)
    } catch (error) {
      console.error('Failed to load modules:', error)
      throw error
    } finally {
      state.loading = false
      state.pending = false
    }
  }

  async function findByID({ namespaceID, moduleID, force = false } = {}) {
    const cached = force ? null : getByID.value(moduleID)
    if (cached) return asModule(cached, namespaceID)

    state.pending = true
    try {
      const raw = await $ComposeAPI.moduleRead({ namespaceID, moduleID })
      const module = asModule(raw, namespaceID)
      cacheModules(namespaceID || module.namespaceID, [module])
      return asModule(module, namespaceID)
    } catch (error) {
      console.error('Failed to find module:', error)
      throw error
    } finally {
      state.pending = false
    }
  }

  async function create(item) {
    state.pending = true
    try {
      const moduleToCreate = new compose.Module(item)
      const raw = await $ComposeAPI.moduleCreate(moduleToCreate)
      const module = new compose.Module(raw)
      updateSet([module])
      return new compose.Module(module)
    } catch (error) {
      console.error('Failed to create module:', error)
      throw error
    } finally {
      state.pending = false
    }
  }

  async function update(item) {
    state.pending = true
    try {
      const moduleToUpdate = new compose.Module(item)
      const raw = await $ComposeAPI.moduleUpdate(
        Object.assign(moduleToUpdate, {
          confirmConsequences: !!item.confirmConsequences,
          fixUses: !!item.fixUses,
        }),
      )
      const module = new compose.Module(raw)
      updateSet([module])
      return new compose.Module(module)
    } catch (error) {
      console.error('Failed to update module:', error)
      throw error
    } finally {
      state.pending = false
    }
  }

  async function deleteModule(item) {
    state.pending = true
    try {
      await $ComposeAPI.moduleDelete(item)
      removeFromSet([item])
      return true
    } catch (error) {
      console.error('Failed to delete module:', error)
      throw error
    } finally {
      state.pending = false
    }
  }

  function clearSet() {
    state.pending = false
    if (state.namespaceID) {
      delete state.byNamespace[state.namespaceID]
      loadedAt.delete(state.namespaceID)
    }
    state.namespaceID = null
  }

  function updateSet(newSet) {
    const groups = {}
    ;(newSet || []).forEach(m => {
      const ns = m.namespaceID || state.namespaceID
      if (!ns) return
      ;(groups[ns] = groups[ns] || []).push(m)
    })
    Object.entries(groups).forEach(([ns, mods]) => cacheModules(ns, mods))
  }

  function removeFromSet(removedSet) {
    ;(removedSet || []).forEach(removedItem => {
      const ns = removedItem.namespaceID || state.namespaceID
      const list = state.byNamespace[ns]
      if (!list) return
      const i = list.findIndex(({ moduleID }) => moduleID === removedItem.moduleID)
      if (i > -1) {
        const next = list.slice()
        next.splice(i, 1)
        state.byNamespace[ns] = next
      }
    })
  }

  return {
    // state
    loading: toRef(state, 'loading'),
    pending: toRef(state, 'pending'),
    set,
    namespaceID: toRef(state, 'namespaceID'),

    // getters
    getByID,
    getByHandle,

    // actions
    load,
    loadFor,
    modulesFor,
    findByID,
    create,
    update,
    delete: deleteModule,
    clearSet,
    updateSet,
    removeFromSet,
  }
})
